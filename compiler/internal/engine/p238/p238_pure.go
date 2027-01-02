package p238

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p237"
	"unsafe"
)

func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, e, g, n, p, Q, R, S, T, h, U, V, q int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, r, i, ah, ai, aj int32
	var j, ak, al, s, am, an, ao, ap, aq, ar, as, at int32
	var c, d, t, au, av, aw, ax, ay, az, aA, aB, u, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, v, aL, aM, aN, aO, w, aP, x, aQ, aR, aS int64
	var aT, y, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, z, A, a5 int64
	var a6, a7, a8, a9, B, ba, bb, k, bc, bd, be, bf, bg, bh, C, bi int64
	var bj, bk, l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, D, f, E, F, G, H, bD, bE int64
	var o, I, J, K, bF, bG, bH, L, bI, bJ, bK float64
	_ = Z
	N = m.G0
	b = N - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	n = e + g
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(d)
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = o
	p = base.I32_wrap_i64(d)
	if uint32(p) < 3 {
		goto h
	}
	Fn10056(m, g)
	a = m.M
h:
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(t+-1) {
		goto i
	}
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto c
	}
j:
	if p&-129 != 67 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = Fn10113(m, S+5919, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	K = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = K
	Fn9120(m, b+832, 2)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(b)+832))
	h = e + base.I32_trunc_sat_f64_u(bF)
	U = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = K
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(V)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if q != 0 {
		goto l
	}
	W = Fn10115(m, 721440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(W)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+688, b+80, 2475816, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2912
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	F = 4694444540663169024
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	H = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	Fn9118(m, b+672, b+480, b+464, b+448, b+432)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	Fn10015(m, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9120(m, b+848, 2)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
i:
	if t == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	Q = Fn10003(m, b+528)
	a = m.M
	if Q != 0 {
		goto j
	}
	goto c
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto b
k:
	Z = base.B2i32(d == 0)
	if d == 0 {
		goto q
	}
	if d != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
q:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
r:
	w = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aP
	if base.I32_wrap_i64(w) != 0 {
		goto s
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto t
	}
s:
	if d == 0 {
		goto u
	}
	if d != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto g
	}
u:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
v:
	y = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aU
	if base.I32_wrap_i64(y) != 0 {
		goto e
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto e
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	Fn10157(m, b+688, b+400, 392, 5483976)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ad == 0 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	Fn9166(m, b+784, b+384, 268376, b+368, 5484048, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
t:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn8736(m, b+688, b+352, b+336)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	Fn10157(m, b+848, b+320, 268376, 5484120)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if a9&4294967167 != 67 {
		goto w
	}
	B = 37
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	L = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = L
	i = e + r
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	bI = *(*float64)(unsafe.Add(a, uint32(i)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bI
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bb
	Fn9120(m, b+768, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	Fn9876(m, b+752, b+272, b+256, b+240, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = Fn10113(m, ai+5920, g)
	a = m.M
	Fn9120(m, b+736, 2)
	a = m.M
	bK = *(*float64)(unsafe.Add(a, uint32(b)+736))
	j = e + base.I32_trunc_sat_f64_u(bK)
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = base.F64_convert_i32_u(aj)
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(al)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if s != 0 {
		goto x
	}
	am = Fn10115(m, 721520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(am)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	Fn9394(m, b+688, b+208, 2475888, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
y:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	bn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	Fn9876(m, b+720, b+176, b+160, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto z
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto m
n:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto b
f:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	Fn10157(m, b+832, b+512, 392, 5483832)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aO
	goto r
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	Fn10157(m, b+800, b+496, 268376, 5483904)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	goto v
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto A
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	Fn10004(m, l0, b+304, b+288)
	a = m.M
	goto b
x:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto y
z:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
A:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto b
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, B, d, i, ah, j, k, ai, C, D, E, aj, ak int32
	var l, al, am, F, an, ao, G, n, H, o, p, I, J, e, ap, aq int32
	var ar, K, as, at, au, av, aw, ax, q, ay, az, r, aA, aB, aC, aD int32
	var L, aE, aF, aG, aH, aI int32
	var g, aJ, aK, aL, aM, s, aN, aO, aP, N, aQ, aR, O, P, Q, aS int64
	var aT, aU, aV, aW, aX, t, R, f, aY, u, S, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, h, bd, T, U, be, bf, v int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, V, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, W int64
	var bO, bP, bQ, w, x, bR, bS, X, y, z, Y, c, bT, Z, bU, A float64
	var aa, ab, bV, ac, ad float64
	ae = m.G0
	b = ae - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+576)) < 131073 {
		goto i
	}
	Fn8678(m, b+576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	B = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto u
	}
	i = B
v:
	if i == 0 {
		j = B
		goto w
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ah
w:
	if j == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(k)>>16) != j {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	C = d + ai
	D = k & 65535
	E = D << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	bP = *(*float64)(unsafe.Add(a, uint32(C+E+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bP
x:
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	if s == 0 {
		goto k
	}
	if s != 7 {
		goto y
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto k
	}
y:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	Fn10157(m, b+496, b+432, 262456, 2994864)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	w = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = w
	l = base.I32_wrap_i64(N)
	if l != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(w))))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(al)
A:
	x = *(*float64)(unsafe.Add(a, uint32(b)+560))
	O = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if O != 1 {
		goto B
	}
	if base.F64_ne(x, float64(0)) != 0 {
		X = x
		goto l
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2624
	return
a:
	return
u:
	i = base.I32_trunc_sat_f64_u(bO)
	goto v
j:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	Fn9162(m, b+496, b+448, 245536, 2994792)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto x
k:
	Fn10017(m, 42, 96968)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	Fn9872(m, b+560, b+416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto A
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if base.F64_ge(y, float64(0)) == 0 {
		goto b
	}
	G = base.I32_trunc_sat_f64_u(w)
	n = d + G
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = base.I32_wrap_i64(t)
	o = -129
	p = 67
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = base.I32_wrap_i64(R)
	c = y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c
	if l != 72 {
		goto D
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	e = base.I32_trunc_sat_f64_u(c)
E:
	if 2147483646 < uint32(e) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ap) <= uint32(e) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aq) <= uint32(e) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ar+e<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	h = 1
	A = base.F64_reinterpret_i64(f)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	Fn10157(m, b+496, b+240, 128040, 2994936)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn10157(m, b+496, b+224, 128016, 2995008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	aa = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if v != 1 {
		goto G
	}
	if R != 1 {
		goto c
	}
	if base.F64_eq(aa, Y) != 0 {
		goto f
	}
c:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+512))
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if V != 1 {
		goto H
	}
	if t != 1 {
		goto d
	}
	if base.F64_eq(ab, z) != 0 {
		goto g
	}
d:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if bx != 1 {
		goto r
	}
	if t != 1 {
		goto r
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+512))
	L = base.F64_lt(bV, z)
I:
	if L != 0 {
		goto b
	}
	ac = base.F64_add(c, float64(-1))
	if base.F64_ge(ac, float64(0)) != 0 {
		c = ac
		goto n
	}
	goto b
l:
	y = base.F64_add(X, float64(-1))
	goto m
B:
	F = base.I32_wrap_i64(O)
	switch F + -1 {
	case 0:
		goto J
	default:
	case 3:
		goto s
	}
K:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn9067(m, b+496, b+368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = bS
	goto l
s:
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	Fn9070(m, b+496, 1, b+400, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	bR = *(*float64)(unsafe.Add(a, uint32(b)+560))
	y = bR
	goto m
J:
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto b
	}
	if F != 4 {
		goto K
	}
	goto s
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = bc
	A = bU
	goto q
D:
	if l&o != p {
		goto L
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	Fn9060(m, b+496, b+320, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto M
	}
	J = 0
N:
	e = J
	goto E
M:
	J = -1
	goto N
p:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	Fn9878(m, b+496, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(G)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	Fn9424(m, b+496, b+256, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
F:
	if f&4398046511104 == 0 {
		goto O
	}
	K = b + 496
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+496))
	u = aY
	Z = bT
P:
	if base.I32_wrap_i64(u) != 0 {
		h = u
		A = Z
		goto q
	}
	goto e
O:
	u = int64(uint64(f)>>43) & 255
	Z = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto P
L:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	Fn9878(m, b+496, b+352, b+336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
t:
	ad = base.F64_add(c, float64(-1))
	if base.F64_ge(ad, float64(0)) != 0 {
		c = ad
		goto n
	}
	goto b
f:
	if base.I32_wrap_i64(h) == 0 {
		goto C
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn9166(m, b+496, b+144, 262472, b+128, 2995080, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	goto t
G:
	q = base.I32_wrap_i64(v)
	if q&-129 != 67 {
		goto Q
	}
	if I&o == p {
		goto R
	}
Q:
	if q != I {
		goto c
	}
	if q != 4 {
		goto S
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	ay = Fn10146(m, b+208, b+192)
	a = m.M
	if ay == 0 {
		goto f
	}
	goto c
S:
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(Y) {
		goto f
	}
	goto c
R:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	az = Fn10130(m, b+176, b+160)
	a = m.M
	if az == 0 {
		goto c
	}
	goto f
g:
	if base.I32_wrap_i64(h) == 0 {
		goto T
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn9166(m, b+496, b+48, 262552, b+32, 2995152, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	goto t
H:
	r = base.I32_wrap_i64(V)
	if r&-129 != 67 {
		goto U
	}
	if H&o == p {
		goto V
	}
U:
	if r != H {
		goto d
	}
	if r != 4 {
		goto W
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	aA = Fn10146(m, b+112, b+96)
	a = m.M
	if aA == 0 {
		goto g
	}
	goto d
W:
	if base.I32_trunc_sat_f64_u(ab) == base.I32_trunc_sat_f64_u(z) {
		goto g
	}
	goto d
V:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	aB = Fn10130(m, b+80, b+64)
	a = m.M
	if aB == 0 {
		goto d
	}
	goto g
r:
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	aC = Fn10149(m, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = base.B2i32(aC == -1)
	goto I
T:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, e, q, f, r, g, s, t, d int32
	var c, u, v, w, x, y, z, A, B, C, D, h, i, E, F, j int64
	var G, H, k int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn10157(m, b+208, b+128, 139696, 5079264)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	e = Fn10129(m, b+112, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
	if e == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+192, b+96, 607976, 5079336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	f = Fn10129(m, b+80, 654424, 15)
	a = m.M
	if f != 0 {
		d = f
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn10157(m, b+176, b+64, 607976, 5079408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	i = 4694023358990254080
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	g = Fn10151(m, b+48, b+32)
	a = m.M
	if g != 2 {
		d = g
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	k = 4694023358990254080
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	s = Fn9093(m, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
d:
	m.G0 = b + 2272
	return
a:
	return
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var W, a, X, Y, Z, aa, l, ab, ac, ad, ae, af, ag, ah, g, ai int32
	var aj, ak, al, am, an, ao, ap, h, n, i, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC int32
	var c, o, d, p, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, q, r int64
	var aN, aO, s, aP, aQ, aR, aS, t, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, u, v, a5, a6, w, x, y, a7, a8, a9, ba, bb int64
	var e, z, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, bo int64
	var bp, bq, A, B, br, bs, C, bt, bu, bv, bw, D, E, bx, by, F int64
	var bz, bA, k, bB, G, H, bC, bD, I, J, bE, bF int64
	var bG, K, L, N, O, bH, bI, bJ, bK, f, P, Q, R, S, T, U float64
	var V float64
	W = m.G0
	a = W - 2832
	m.G0 = a
	if 33030144 <= uint32(a+768) {
		goto h
	}
	X = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(X-(a+768)) < 131073 {
		goto h
	}
	Fn8678(m, a+768)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = o
	d = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d
	if d == c {
		goto f
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(b, _consts[0]))
	p = d
	l = Z
p:
	if p != 7 {
		goto q
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+704))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto f
	}
q:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aE
	Fn10157(m, a+720, a+528, 97528, 4146792)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aI
	Fn10157(m, a+656, a+512, 430904, 4146864)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aK
	if l&1 == 0 {
		goto i
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aM
	Fn10157(m, a+2816, a+496, 103912, 4146936)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	aN = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aO
	Fn9881(m, a+624, a+480, a+464)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(s+-1) {
		goto r
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+624))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto g
	}
j:
	t = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(t+-1) {
		goto s
	}
	N = *(*float64)(unsafe.Add(b, uint32(l3)))
	O = float64(0)
	g = base.F64_gt(N, O) | base.F64_lt(N, O)
k:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_s(g)
	ai = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ai == 0 {
		goto t
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aY
	Fn10004(m, l0, a+400, a+384)
	b = m.M
d:
	m.G0 = a + 2832
	return
a:
	return
c:
	aC = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aC == 0 {
		goto u
	}
	I = 2
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	bE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bF
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto d
b:
	aB = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aB == 0 {
		goto v
	}
	G = 2
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bD
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto d
f:
	Fn10017(m, 42, 96968)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto f
i:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a2
	Fn8719(m, a+2816, a+368)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	if base.F64_eq(bH, float64(0)) != 0 {
		goto e
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a4
	Fn10157(m, a+2816, a+352, 130592, 4147008)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	al = *(*int32)(unsafe.Add(b, uint32(a)+680))
	if al != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 1
	bI = *(*float64)(unsafe.Add(b, uint32(a)+672))
	am = *(*int32)(unsafe.Add(b, uint32(aa+base.I32_trunc_sat_f64_u(bI))))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(am)
	h = a + 640
l:
	bK = *(*float64)(unsafe.Add(b, uint32(h)))
	e = 1
	f = base.F64_add(bK, float64(-1))
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = f
	P = *(*float64)(unsafe.Add(b, uint32(a)+720))
	z = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if z != 1 {
		goto z
	}
	if e != 1 {
		goto c
	}
	if base.F64_ne(P, f) != 0 {
		goto c
	}
e:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bl
	Fn10157(m, a+736, a+208, 428544, 4146576)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = j
	bm = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bm
	if 1 < uint64(j+-1) {
		goto A
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+736))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto m
	}
	goto b
g:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aS
	ag = Fn10129(m, a+432, 98456, 11)
	b = m.M
	if ag == 0 {
		goto i
	}
	goto j
r:
	if s == 0 {
		goto g
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aQ
	af = Fn10003(m, a+448)
	b = m.M
	if af != 0 {
		goto j
	}
	goto g
s:
	if base.B2i32(t == 0) != 0 {
		g = 0
		goto k
	}
	aT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aU
	ah = Fn10003(m, a+416)
	b = m.M
	g = ah
	goto k
t:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a0
	goto d
x:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a6
	Fn9872(m, a+640, a+336)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+648))
	if base.I32_wrap_i64(w) != 4 {
		goto B
	}
	x = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = y
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = y
	Fn9070(m, a+2816, 1, a+304, a+288)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	e = a9
	f = bJ
	goto y
B:
	if w == 1 {
		h = a + 640
		goto l
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bb
	Fn9067(m, a+2816, a+320)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = a + 2816
	goto l
z:
	n = base.I32_wrap_i64(e)
	i = base.I32_wrap_i64(z)
	if i&-129 != 67 {
		goto C
	}
	if n&-129 == 67 {
		goto D
	}
C:
	if i != n {
		goto c
	}
	if i != 4 {
		goto E
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bf
	aq = Fn10146(m, a+272, a+256)
	b = m.M
	if aq != 0 {
		goto c
	}
	goto e
E:
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(f) {
		goto c
	}
	goto e
D:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bj
	ar = Fn10130(m, a+240, a+224)
	b = m.M
	if ar != 0 {
		goto e
	}
	goto c
m:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bq
	Fn10157(m, a+2816, a+176, 106808, 4146648)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	br = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bs
	Fn9881(m, a+576, a+160, a+144)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(C+-1) {
		goto F
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+576))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto b
	}
n:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bw
	Fn10157(m, a+2816, a+112, 100760, 4146720)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	bx = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = by
	Fn9881(m, a+560, a+96, a+80)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(F+-1) {
		goto G
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+560))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto b
	}
o:
	k = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k
	bB = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bB
	if base.B2i32(k == 0) == 0 {
		p = k
		l = 1
		goto p
	}
	goto w
A:
	if j == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bo
	at = Fn10003(m, a+192)
	b = m.M
	if at == 0 {
		goto b
	}
	goto m
F:
	if C == 0 {
		goto n
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bu
	aw = Fn10003(m, a+128)
	b = m.M
	if aw != 0 {
		goto b
	}
	goto n
G:
	if F == 0 {
		goto o
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bA
	az = Fn10003(m, a+64)
	b = m.M
	if az != 0 {
		goto b
	}
	goto o
v:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto d
u:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, al, am, v, p, w, an, ao, ap, aq, x, e, y, ar, as int32
	var at, au, q, av, z, aw, f, g, ax, d, A, ay, az, aA, aB, aC int32
	var aD, h, i, aE, aF, aG, B, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var c, C, D, aQ, j, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var E, a2, a3, a4, a5, k, a6, a7, a8, a9, ba, F, bb, bc, bd, G int64
	var be, H, I, bf, bg, bh, bi, J, bj, bk, bl, bm, bn, bo, bp, bq int64
	var K, L, N, O, P, Q, br, r, bs, bt, R, S, T, U, bu, s int64
	var V, W, bv, bw, bx, by, X, bz, Y, Z, l, bA, bB, bC, bD, bE int64
	var bF, bG, aa, bH, bI, ab, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var t int64
	var b9, ca, cb, cc, cd, ac, ad, ce, cf, ae, af, n, cg, ag, o, ch float64
	var ah, ci, ai, aj, cj, ck, u float64
	ak = m.G0
	b = ak - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+960)) < 131073 {
		goto d
	}
	Fn8678(m, b+960)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	c = 0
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
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(C)
	if v != 6 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	w = p + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(w)+400)))
	b9 = *(*float64)(unsafe.Add(a, uint32(w)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	Fn10157(m, b+912, b+192, 509688, 4409520)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	aR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn9870(m, b+880, b+176, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn10157(m, b+816, b+128, 511240, 4409592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn10157(m, b+864, b+112, 511200, 4409664)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	x = 3
	Fn9120(m, b+848, x)
	a = m.M
	cd = *(*float64)(unsafe.Add(a, uint32(b)+848))
	e = p + base.I32_trunc_sat_f64_u(cd)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ca
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cb
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cc
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if y != 0 {
		goto q
	}
	ar = Fn10115(m, 514040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ar)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	Fn9394(m, b+816, b+96, 2311584, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn9876(m, b+784, b+64, b+48, b+32, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(F+-1) {
		goto s
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ad = float64(0)
	q = base.F64_gt(ac, ad) | base.F64_lt(ac, ad)
e:
	t = 2
	u = base.F64_convert_i32_s(q)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 3008
	return
a:
	return
b:
	Fn10017(m, 42, 243456)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bd&4294967167 == 67 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	z = av + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(z)+416)))
	ce = *(*float64)(unsafe.Add(a, uint32(z)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	Fn10157(m, b+928, b+656, 6328, 4409736)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	f = b + 752
	g = b + 640
	ax = m.G0
	d = ax - 48
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A == 6 {
		goto u
	}
	if A != 33 {
		goto v
	}
	bf = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	Fn8721(m, d+32, d+16)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	Fn8779(m, f, d)
	a = m.M
g:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(J+-1) {
		goto w
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+752))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto h
	}
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(y)
	goto r
s:
	if base.B2i32(F == 0) != 0 {
		q = 0
		goto e
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	au = Fn10003(m, b)
	a = m.M
	q = au
	goto e
t:
	if v&-129 == 67 {
		goto x
	}
	aa = C & 4294967295
y:
	if base.I32_wrap_i64(aa) != 9 {
		goto z
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	Fn8778(m, b+672, b+320)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ab+-1) {
		goto A
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto c
	}
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	Fn8800(m, b+944, b+224, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
B:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+944))
	t = b8
	u = ck
	goto f
u:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*float64)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(cf))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(aA)>>4) & 1)
	goto g
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+896, 4)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	Fn10157(m, b+880, b+608, 376, 4409808)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9306(m, b+816, b+592, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = 4692575439615426560
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	h = b + 560
	N = *(*int64)(unsafe.Add(a, uint32(h)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto j
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto C
	}
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	if 18444492273895866367 < uint64(P) {
		goto D
	}
	Q = P
E:
	r = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	bs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	i = b + 544
	R = *(*int64)(unsafe.Add(a, uint32(i)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto l
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto F
	}
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	if 18444492273895866367 < uint64(T) {
		goto G
	}
	U = T
H:
	s = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	Fn9895(m, b+736, b+528, b+512, b+496, 2, b+720)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	Fn10015(m, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if J == 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	aB = Fn10003(m, b+624)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto h
n:
	r = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto k
j:
	cg = *(*float64)(unsafe.Add(a, uint32(h)))
	ag = cg
	goto n
C:
	n = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_ge(n, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		ag = n
		goto n
	}
I:
	br = Fn9997(m, n)
	a = m.M
	r = br
	goto k
D:
	Q = 9221120237041090560
	goto E
o:
	s = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto m
l:
	ch = *(*float64)(unsafe.Add(a, uint32(i)))
	ah = ch
	goto o
F:
	o = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_ge(o, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		ah = o
		goto o
	}
J:
	bu = Fn9997(m, o)
	a = m.M
	s = bu
	goto m
G:
	U = 9221120237041090560
	goto H
x:
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aG + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(B)+240)))
	ci = *(*float64)(unsafe.Add(a, uint32(B)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	Fn10157(m, b+928, b+464, 6328, 4409880)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	Fn9876(m, b+816, b+448, b+432, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bF
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aa = bG
	goto y
z:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	Fn10157(m, b+848, b+384, 97168, 6249264)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b2
	Fn9870(m, b+816, b+368, b+352, b+336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+816))
	t = b3
	u = cj
	goto f
c:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn10157(m, b+912, b+288, 97168, 4409952)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	Fn9870(m, b+944, b+272, b+256, b+240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto B
A:
	if ab == 0 {
		goto i
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	aJ = Fn10003(m, b+304)
	a = m.M
	if aJ == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, e, f, c, ai, aj, ak, l, al, am, an, n, o int32
	var ao, ap, aq, p, ar, as, at, q, r, au, av, aw, ax, ay, s, az int32
	var j, aA, k, aB, t, d, aC, aD, u, aE, aF, aG, aH, v, aI, w int32
	var g, x, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var h, y, z, aR, aS, A, B, aT, aU, C, D, aV, aW, E, F, aX int64
	var aY, G, H, aZ, a0, I, J, a1, a2, K, L, a3, a4, N, a5, O int64
	var a6, a7, a8, P, Q, a9, ba, bb, bc, R, S, bd, be, bf, T, U int64
	var bg, bh, bi, bj, bk, bl, V, W, bm, bn, bo, bp, bq, br, bs, X int64
	var Y, Z, i, aa, ab, ac, bt, bu, bv, bw, ad, ae, bx, by int64
	var bz, bA, bB, bC, bD float64
	af = m.G0
	b = af - 3008
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+896)) < 131073 {
		goto f
	}
	Fn8678(m, b+896)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e|128 != 195 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(l4)))
	c = f + base.I32_trunc_sat_f64_u(bz)
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ai + -4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	case 5:
		goto l
	case 12:
		goto m
	}
a:
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bo&4294967167 != 67 {
		goto n
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bq
o:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 4693898426981548032
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4681425292198150144
	Fn10143(m, b+864, 3, b+576)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	aa = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn9118(m, b+2992, b+64, b+48, b+32, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	Fn10015(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	m.G0 = b + 3008
	return
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto p
	}
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
r:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	W = 4693811153246093312
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	aM = Fn10130(m, b+240, b+224)
	a = m.M
	if aM != 0 {
		goto d
	}
	goto a
g:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	Fn10112(m, k, 0, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+k))) = 1
	w = 4
	Fn9120(m, b+832, w)
	a = m.M
	bD = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = f + base.I32_trunc_sat_f64_u(bD)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	R = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693897396189396992
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = R
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if x != 0 {
		goto s
	}
	aJ = Fn10115(m, 657840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aJ)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn9394(m, b+2992, b+432, 2412456, b+416)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
t:
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	Fn9876(m, b+2992, b+400, b+384, b+368, b+352)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto d
u:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	goto g
h:
	if e != 195 {
		goto v
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = aG
w:
	if v != 114 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	Q = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Q
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	aI = Fn10130(m, b+560, b+544)
	a = m.M
	if aI != 0 {
		goto d
	}
	goto a
l:
	if e != 195 {
		goto x
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = ax
y:
	if s != 60 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	L = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	az = Fn10130(m, b+528, b+512)
	a = m.M
	if az == 0 {
		goto a
	}
	j = f + l1
	bA = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bA
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	Fn10157(m, b+864, b+496, 487464, 4906608)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	k = Fn10106(m, 0, 2)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))))
	t = 3
	Fn9120(m, b+848, t)
	a = m.M
	bC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	d = f + base.I32_trunc_sat_f64_u(bC)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aB)
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aC)
	aD = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	if u != 0 {
		goto u
	}
	aE = Fn10115(m, 657800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aE)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	Fn9394(m, b+2992, b+480, 2412384, b+464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto g
z:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	J = 4693863036451028992
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	aw = Fn10130(m, b+336, b+320)
	a = m.M
	if aw != 0 {
		goto d
	}
	goto a
e:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto q
	}
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto c
j:
	if e != 195 {
		goto A
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = as
B:
	r = q & 65535
	if r == 102 {
		goto z
	}
	if r != 109 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	F = 4693897258750443520
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = F
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	au = Fn10130(m, b+304, b+288)
	a = m.M
	if au == 0 {
		goto a
	}
	goto e
m:
	if e != 195 {
		goto C
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = ap
D:
	if p != 109 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	D = 4693897052592013312
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	ar = Fn10130(m, b+272, b+256)
	a = m.M
	if ar != 0 {
		goto e
	}
	goto a
k:
	if e != 195 {
		goto E
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = am
F:
	o = n & 65535
	if o == 99 {
		goto r
	}
	if o != 109 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = A
	B = 4693634338032451584
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = B
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ao = Fn10130(m, b+176, b+160)
	a = m.M
	if ao != 0 {
		goto e
	}
	goto a
i:
	if e != 195 {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = aj
H:
	if l != 115 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	z = 4693896915153059840
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	al = Fn10130(m, b+144, b+128)
	a = m.M
	if al != 0 {
		goto e
	}
	goto a
G:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ak
	goto H
E:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = an
	goto F
C:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aq
	goto D
A:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = at
	goto B
x:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = ay
	goto y
v:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = aH
	goto w
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto t
n:
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	Fn9072(m, b+2992, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, x, c, e, as, f, r, at, y, z, A, au, av int32
	var aw, B, g, ax, h, s, ay, C, D, E, az, aA, aB, aC, F, i int32
	var aD, j, t, aE, G, H, I, aF, aG, aH, J, k, aI, l, u, aJ int32
	var K, L, N, aK, aL, O, n, aM, o, v, aN, P, Q, R, aO, aP int32
	var aQ, aR, S, p, aS, q, w, aT, T, U, V, aU, aV, aW int32
	var d, aX, aY, aZ, a0, W, X, a1, a2, a3, a4, Y, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, Z, aa, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, ab, ac, ad, ae, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, af, ag, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ah, ai int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aj, ak int64
	var al, am, bZ, b0, b1, b2 int64
	var b3, b4, an, ao, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce float64
	ap = m.G0
	b = ap - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto l
	}
	e = x
m:
	if e == 0 {
		f = x
		goto n
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = as
n:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + at
	z = r & 65535
	A = z << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aY
	b4 = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b4
o:
	W = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	Fn9870(m, b+528, b+464, b+448, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(Y+-1) {
		goto p
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto d
	}
e:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	J = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto q
	}
	k = J
r:
	if k == 0 {
		l = J
		goto s
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aI
s:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[13])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aJ
	L = u & 65535
	N = L << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	ca = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ca
t:
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	Fn9870(m, b+560, b+208, b+192, b+176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	O = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH == 7 {
		goto u
	}
	n = O
v:
	if n == 0 {
		o = O
		goto w
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aM
w:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[14])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aN
	Q = v & 65535
	R = Q << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	cc = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cc
x:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	Fn9870(m, b+544, b+144, b+128, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aQ == 0 {
		goto y
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	Fn9166(m, b+592, b+96, 133880, b+80, 3367176, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	S = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto z
	}
	p = S
A:
	if p == 0 {
		q = S
		goto B
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aS
B:
	if q == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(w)>>16) != q {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	T = c + aT
	U = w & 65535
	V = U << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	ce = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ce
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	am = 4681771638360899584
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
C:
	m.G0 = b + 2688
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(b3)
	goto m
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	Fn9162(m, b+544, b+480, 292464, 3366744)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto o
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	B = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto D
	}
	g = B
E:
	if g == 0 {
		h = B
		goto F
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ax
F:
	if h == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(s)>>16) != h {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + ay
	D = s & 65535
	E = D << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	b6 = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b6
G:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	Fn9870(m, b+608, b+384, b+368, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aB == 0 {
		goto H
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	Fn9166(m, b+592, b+336, 129200, b+320, 3366888, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	F = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto I
	}
	i = F
J:
	if i == 0 {
		j = F
		goto K
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aD
K:
	if j == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(t)>>16) != j {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aE
	H = t & 65535
	I = H << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	b8 = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b8
L:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	ae = 4681736453988810752
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn9876(m, l0, b+288, b+272, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto C
p:
	if Y == 0 {
		goto e
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	aw = Fn10003(m, b+416)
	a = m.M
	if aw == 0 {
		goto e
	}
	goto d
D:
	g = base.I32_trunc_sat_f64_u(b5)
	goto E
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	Fn9162(m, b+544, b+400, 269176, 3366816)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
H:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	i = base.I32_trunc_sat_f64_u(b7)
	goto J
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	Fn9162(m, b+544, b+304, 245008, 3366960)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto L
q:
	k = base.I32_trunc_sat_f64_u(b9)
	goto r
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	Fn9162(m, b+544, b+224, 269176, 3367032)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto t
u:
	n = base.I32_trunc_sat_f64_u(cb)
	goto v
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn9162(m, b+544, b+160, 292488, 3367104)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto x
z:
	p = base.I32_trunc_sat_f64_u(cd)
	goto A
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn9162(m, b+544, b+64, 245008, 3367248)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, z, e, f, az, g, t, aA, A, B, C int32
	var aB, D, h, aC, i, u, aD, E, F, G, aE, aF, aG, H, c, j int32
	var aH, k, v, aI, I, J, K, aJ, aK, aL, L, l, aM, n, w, aN int32
	var N, O, P, aO, Q, o, aP, p, x, aQ, R, S, T, aR, aS, aT int32
	var U, q, aU, r, y, aV, V, W, X, aW, aX int32
	var d, Y, Z, aY, aZ, aa, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, ab, ac, bc, bd, s, ad, ae, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, af, ag, ah, ai, bs, bt, aj, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, ak, al, bG, bH, am, an int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ao, ap, bS, bT int64
	var aq, ar, bU, bV, bW, bX, bY, bZ, as, at, b0, b1, b2, b3, b4, b5 float64
	au = m.G0
	b = au - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	Z = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	Fn9906(m, b+560, b+432, b+416)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(aa+-1) {
		goto o
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto c
	}
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto p
	}
	j = H
q:
	if j == 0 {
		k = H
		goto r
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aH
r:
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[18])))
	if int32(uint32(v)>>16) != k {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aI
	J = v & 65535
	K = J << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	bZ = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bZ
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	ai = 4636807660098813952
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	Fn9870(m, b+480, b+224, b+208, b+192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(aj+-1) {
		goto t
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+480))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto f
	}
g:
	U = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 7 {
		goto u
	}
	q = U
v:
	if q == 0 {
		r = U
		goto w
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aU
w:
	if r == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[19])))
	if int32(uint32(y)>>16) != r {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	V = c + aV
	W = y & 65535
	X = W << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	b5 = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = b5
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	Fn9881(m, l0, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	m.G0 = b + 2736
	return
a:
	return
c:
	z = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto x
	}
	f = z
y:
	if f == 0 {
		g = z
		goto z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = az
z:
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(t)>>16) != g {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	A = e + aA
	B = t & 65535
	C = B << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	bV = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bV
A:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	D = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto B
	}
	h = D
C:
	if h == 0 {
		i = D
		goto D
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aC
D:
	if i == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(u)>>16) != i {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	E = e + aD
	F = u & 65535
	G = F << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	bX = *(*float64)(unsafe.Add(a, uint32(E+G+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bX
E:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	Fn9881(m, b+608, b+352, b+336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	Fn9933(m, b+672, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto j
o:
	if aa == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	ay = Fn10003(m, b+400)
	a = m.M
	if ay == 0 {
		goto d
	}
	goto c
x:
	f = base.I32_trunc_sat_f64_u(bU)
	goto y
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	Fn9162(m, b+528, b+384, 291136, 3455592)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto A
B:
	h = base.I32_trunc_sat_f64_u(bW)
	goto C
l:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	Fn9162(m, b+528, b+368, 244960, 3455664)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
p:
	j = base.I32_trunc_sat_f64_u(bY)
	goto q
e:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn9162(m, b+528, b+240, 267832, 3455736)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
f:
	L = 0
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto F
	}
	l = L
G:
	if l == 0 {
		n = L
		goto H
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aM
H:
	if n == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(w)>>16) != n {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aN
	O = w & 65535
	P = O << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	b1 = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = b1
I:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	Q = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto J
	}
	o = Q
K:
	if o == 0 {
		p = Q
		goto L
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aP
L:
	if p == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[23])))
	if int32(uint32(x)>>16) != p {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + aQ
	S = x & 65535
	T = S << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bD
	b3 = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = b3
M:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	Fn9881(m, b+576, b+128, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	an = 4683277419535138816
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto j
t:
	if aj == 0 {
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	aL = Fn10003(m, b+176)
	a = m.M
	if aL == 0 {
		goto g
	}
	goto f
F:
	l = base.I32_trunc_sat_f64_u(b0)
	goto G
m:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	Fn9162(m, b+528, b+160, 294152, 3455808)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto I
J:
	o = base.I32_trunc_sat_f64_u(b2)
	goto K
n:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	Fn9162(m, b+528, b+144, 244960, 3455880)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto M
u:
	q = base.I32_trunc_sat_f64_u(b4)
	goto v
h:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn9162(m, b+528, b+32, 293736, 3455952)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, aA, I, aB, aC, aD, J, aE, aF, aG, K int32
	var L, A, N, e, o, aH, f, p, O, aI, P, aJ, aK, q, l, Q int32
	var aL, r, aM, R, S, aN, T, U, B, s, aO, aP, aQ, aR, c, V int32
	var aS, t, u, aT, W, X, aU int32
	var g, Y, aV, aW, Z, aa, aX, aY, ab, aZ, a0, ac, ad, a1, a2, C int64
	var a3, ae, af, a4, a5, a6, a7, a8, a9, ag, ah, ba, bb, D, bc, ai int64
	var aj, bd, be, bf, bg, bh, bi, E, bj, bk, bl, bm, bn, bo, ak, bp int64
	var F, bq, br, bs, bt, bu, bv, al, bw, v, bx, by, am, bz, an, w int64
	var bA, x, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, ao, h, bL, bM, ap, i, bN, bO, j, y, d, k, n, bP float64
	var aq, z, ar, as, at, G, H, au float64
	av = m.G0
	b = av - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	Fn9878(m, b+720, b+480, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if base.I32_wrap_i64(Z) != 4 {
		goto e
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	ab = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	Fn9070(m, b+704, 3, b+432, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	h = bJ
f:
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	Fn9878(m, b+640, b+400, b+384)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	if base.I32_wrap_i64(C) != 4 {
		goto g
	}
	ae = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	Fn9070(m, b+640, 3, b+352, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	bL = *(*float64)(unsafe.Add(a, uint32(b)+704))
	i = bL
h:
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn9878(m, b+640, b+320, b+304)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	if base.I32_wrap_i64(D) != 4 {
		goto i
	}
	ai = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn9070(m, b+640, 3, b+272, b+256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bg
	bN = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = bN
j:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	L = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	e = Fn10049(m, N, 72)
	a = m.M
	o = A + e
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	Fn10109(m, e, L, b+240)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	Fn10109(m, e, 1, b+224)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	Fn10109(m, e, 2, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(e)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	Fn8762(m, b+640, b+192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	y = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = Fn10049(m, N, 72)
	a = m.M
	p = A + f
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + 16
	O = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	Fn10109(m, f, O, b+176)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	Fn10109(m, f, 1, b+160)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	Fn10109(m, f, 2, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(f)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	Fn8761(m, b+640, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+640))
	k = base.F64_sub(d, y)
	P = base.F64_eq(d, y)
	if P != 0 {
		n = float64(0)
		goto b
	}
	if base.F64_ne(h, d) != 0 {
		goto k
	}
	n = base.F64_div(base.F64_sub(i, j), k)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = n
	aq = n
l:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_mul(aq, float64(60))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	q = Fn10049(m, aK, 72)
	a = m.M
	l = A + q
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn10109(m, q, Q, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4645040803167600640
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(q)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	Fn8762(m, b+640, b+80)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+640))
	an = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if an&-129 != 67 {
		goto m
	}
	r = -32
n:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	if aM != base.I32_trunc_sat_f64_u(z) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = 0
o:
	R = r + 4
	if R != 0 {
		r = R
		goto n
	}
m:
	ar = float64(0)
	S = base.F64_lt(z, ar)
	if S != 0 {
		goto p
	}
	w = an
q:
	as = base.F64_add(y, d)
	at = base.F64_mul(as, float64(0.5))
	if P != 0 {
		G = ar
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	if base.F64_le(at, float64(0.5)) == 0 {
		goto r
	}
	G = base.F64_div(k, as)
d:
	if S != 0 {
		goto s
	}
	H = z
t:
	aN = 3
	T = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[28]))))
	B = T * 12
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	aO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	if uint32(aO) <= uint32(s) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29]))) = s + U
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	aQ = 72
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(s)>>4)))) = uint8(aQ)
	c = s
v:
	V = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aS + c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if w&-129 != 67 {
		goto w
	}
	u = -32
x:
	aT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	if aT != base.I32_trunc_sat_f64_u(H) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))) = 0
y:
	W = u + 4
	if W != 0 {
		u = W
		goto x
	}
w:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	bA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	X = 0
	Fn10112(m, c, X, b+64)
	a = m.M
	au = float64(100)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_mul(G, au)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_mul(at, au)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(c)
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == X {
		goto z
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn10004(m, l0, b+16, b)
	a = m.M
A:
	m.G0 = b + 2784
	return
a:
	return
e:
	if Z == 1 {
		I = b + 720
		goto B
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	Fn9067(m, b+640, b+448)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	I = b + 640
B:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	bK = *(*float64)(unsafe.Add(a, uint32(I)))
	ao = base.F64_div(bK, float64(255))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ao
	h = ao
	goto f
g:
	if C == 1 {
		J = b + 720
		goto C
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	Fn9067(m, b+640, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	J = b + 640
C:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	bM = *(*float64)(unsafe.Add(a, uint32(J)))
	ap = base.F64_div(bM, float64(255))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ap
	i = ap
	goto h
i:
	if D == 1 {
		K = b + 720
		goto D
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bi
	Fn9067(m, b+640, b+288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = b + 640
D:
	bO = *(*float64)(unsafe.Add(a, uint32(K)))
	j = base.F64_div(bO, float64(255))
	goto j
E:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn9067(m, b+640, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aq = bP
	goto l
k:
	if base.F64_ne(i, d) == 0 {
		n = base.F64_add(base.F64_div(base.F64_sub(j, h), k), float64(2))
		goto b
	}
	if base.F64_ne(j, d) != 0 {
		goto E
	}
	n = base.F64_add(base.F64_div(base.F64_sub(h, i), k), float64(4))
	goto b
p:
	w = 1
	goto q
r:
	G = base.F64_div(k, base.F64_sub(base.F64_sub(float64(2), d), y))
	goto d
s:
	H = base.F64_add(z, float64(360))
	goto t
u:
	aR = Fn10019(m, U, 72)
	a = m.M
	c = aR
	goto v
z:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto A
}
func Fn4872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Q, b, R, S, T, d, e, o, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, j, i, q, aj, r, f, s, ak, al int32
	var k, am, t, an, ao, ap, aq int32
	var c, ar, as, at, au, av, aw, ax, u, ay, az, aA, aB, v, aC, w int64
	var x, aD, aE, aF, aG, aH, aI, y, g, z, A, aJ, aK, l, B, C int64
	var aL, aM, aN, aO, D, aP, E, h, F, G, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, H, a0, a1, a2, a3, a4, a5, a6, I, a7, a8, a9 int64
	var ba, J, bb, bc, bd, K, n, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs int64
	var bt, p, L, N, O, bu, bv, bw, P, bx, by, bz float64
	Q = m.G0
	b = Q - 3008
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+944)) < 131073 {
		goto d
	}
	Fn8678(m, b+944)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	c = 0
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
	T = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if T != 0 {
		goto g
	}
	Fn9120(m, b+2992, 2)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = ar
	*(*float64)(unsafe.Add(a, uint32(l7))) = bt
g:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	p = *(*float64)(unsafe.Add(a, uint32(e)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto h
	}
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 1 {
		goto b
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	j = Fn10049(m, ai, 72)
	a = m.M
	i = d + j
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn10109(m, j, q, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(j)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn8761(m, l6, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a2
	bw = *(*float64)(unsafe.Add(a, uint32(l6)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	r = 2
	Fn9120(m, b+2992, r)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	P = *(*float64)(unsafe.Add(a, uint32(b)+896))
	f = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bw
	bx = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bx
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if s != 0 {
		goto i
	}
	ak = Fn10115(m, 316400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ak)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	Fn9394(m, b+2992, b+160, 2226912, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+904))
	Fn9120(m, b+880, 2)
	a = m.M
	by = *(*float64)(unsafe.Add(a, uint32(b)+880))
	k = d + base.I32_trunc_sat_f64_u(by)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = P
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(am)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if t != 0 {
		goto k
	}
	an = Fn10115(m, 316432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(an)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	bb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	Fn9394(m, b+2992, b+128, 2226984, b+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
l:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	bz = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = K
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	be = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	Fn9933(m, b+2992, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bm
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 3008
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(l1)
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+240)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(e)+232)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4689176849173970944
	au = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	av = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	Fn10157(m, b+928, b+592, 316032, 3659856)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	Fn10157(m, b+896, b+576, 316360, 3659928)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(u+-1) {
		goto o
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+896))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
f:
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	A = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	Fn9118(m, b+848, b+448, b+432, b+416, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = l
	B = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	C = 4689178910758273024
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn9183(m, b+2992, b+384, b+368, b+352, -2059810993)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	Fn10157(m, b+2992, b+336, 97312, 3660144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bv
	D = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	Fn10157(m, b+864, b+320, 97328, 3660216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	G = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	Fn9118(m, b+832, b+304, b+288, b+272, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	Fn9870(m, b+2992, b+240, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
h:
	if o&255 == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	U = Fn10003(m, b+608)
	a = m.M
	if U != 0 {
		goto c
	}
	goto b
e:
	aA = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	Fn10157(m, b+2992, b+544, 316032, 3660000)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bu
	v = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	aC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	Fn10157(m, b+864, b+528, 316360, 3660072)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	x = 4689178910758273024
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	Fn9876(m, b+2992, b+512, b+496, b+480, b+464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
o:
	if u == 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	Y = Fn10003(m, b+560)
	a = m.M
	if Y == 0 {
		goto f
	}
	goto e
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto l
m:
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto n
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, aq, A, c, h, ar, i, r, as, B, C, D, at, E int32
	var au, F, f, av, j, s, aw, G, H, I, J, ax, K, k, ay, l int32
	var t, az, L, N, O, aA, aB, aC, P, g, aD, n, u, aE, Q, R int32
	var S, T, aF, aG, U, e, aH, o, v, aI, V, W, X, Y, aJ, aK int32
	var aL, p, w, aM, Z, aa, ab, ac, aN, ad, aO, aP, aQ, aR, aS, aT int32
	var aU, aV int32
	var d, aW, aX, aY, aZ, a0, x, a1, a2, a3, ae, a4, a5, a6, a7, a8 int64
	var a9, q, ba, bb, bc, bd, be, af, bf, bg, bh, ag, bi, bj, bk, bl int64
	var bm, bn, ah, bo, bp, bq, br, bs, bt, bu, bv, y, bw, bx, by, bz int64
	var bA, bB, bC, ai, bD, bE, aj, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, ak, al, b8, b9, z, ca, cb, cc, am, an float64
	ao = m.G0
	b = ao - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	d = 0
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
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aW == 7 {
		goto s
	}
	h = A
t:
	if h == 0 {
		i = A
		goto u
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ar
u:
	if i == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(r)>>16) != i {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + as
	C = r & 65535
	D = C << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	E = B + D + r&65528 + 8
	x = aX
v:
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto w
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.I32_trunc_sat_f64_u(b4) == 0 {
		goto f
	}
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	Fn9120(m, b+480, 2)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if au == 0 {
		goto x
	}
	F = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 7 {
		goto y
	}
	f = F
z:
	if f == 0 {
		j = F
		goto A
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	j = av
A:
	if j == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(s)>>16) != j {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	G = c + aw
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = b6
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(I) {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
f:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(q) == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	K = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ba == 7 {
		goto C
	}
	k = K
D:
	if k == 0 {
		l = K
		goto E
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
E:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[38])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + az
	N = t & 65535
	O = N << 3
	*(*int64)(unsafe.Add(a, uint32(L+O+t&65528)+8)) = 0
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))) = uint8(aA)
F:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(af+-1) {
		goto G
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
b:
	ad = c + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	cc = *(*float64)(unsafe.Add(a, uint32(ad)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cc
	if ai != 6 {
		goto H
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	Fn8778(m, b+416, b+112)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(aj+-1) {
		goto I
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+416))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto c
	}
k:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn9881(m, b+464, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	m.G0 = b + 2592
	return
a:
	return
s:
	h = base.I32_trunc_sat_f64_u(b3)
	goto t
e:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	Fn9162(m, b+2576, b+400, 429368, 4194744)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	E = b + 2576
	x = a0
	goto v
B:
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
y:
	f = base.I32_trunc_sat_f64_u(b5)
	goto z
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn9166(m, b+2576, b+384, 429368, b+368, 4194816, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
C:
	k = base.I32_trunc_sat_f64_u(b7)
	goto D
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	Fn9166(m, b+2576, b+352, 454912, b+336, 4194888, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto F
j:
	P = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bh == 7 {
		goto J
	}
	g = P
K:
	if g == 0 {
		n = P
		goto L
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	n = aD
L:
	if n == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[39])))
	if int32(uint32(u)>>16) != n {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + aE
	R = u & 65535
	S = 3
	T = R << (uint(S) % 32)
	b9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(Q+T+u&65528)+8)) = b9
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < uint32(S) {
		goto n
	}
	Fn10056(m, g)
	a = m.M
n:
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	Fn10157(m, b+496, b+272, 245536, 4195032)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q
	U = 0
	if q == 7 {
		goto M
	}
	e = U
N:
	if e == 0 {
		o = U
		goto O
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	o = aH
O:
	if o == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[40])))
	if int32(uint32(v)>>16) != o {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	aI = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	V = c + aI
	W = v & 65535
	X = 3
	Y = W << (uint(X) % 32)
	ca = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(V+Y+v&65528)+8)) = ca
	*(*uint8)(unsafe.Add(a, uint32(V+W+Y&524224))) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < uint32(X) {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	Fn10157(m, b+2576, b+224, 455032, 4195176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = z
	if e != 0 {
		goto P
	}
	p = 0
Q:
	if p == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[41])))
	if int32(uint32(w)>>16) != p {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Z = c + aM
	aa = w & 65535
	ab = 3
	ac = aa << (uint(ab) % 32)
	cb = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(Z+ac+w&65528)+8)) = cb
	*(*uint8)(unsafe.Add(a, uint32(Z+aa+ac&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(ab) {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bC
	goto b
G:
	if af == 0 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	aC = Fn10003(m, b+320)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto j
J:
	g = base.I32_trunc_sat_f64_u(b8)
	goto K
m:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	Fn9166(m, b+2576, b+304, 263232, b+288, 4194960, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto n
M:
	e = base.I32_trunc_sat_f64_u(z)
	goto N
o:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn9166(m, b+2576, b+256, 245536, b+240, 4195104, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto p
P:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	p = aL
	goto Q
q:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	Fn9166(m, b+2576, b+208, 455032, b+192, 4195248, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto r
H:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	Fn10157(m, b+432, b+176, 96720, 6237168)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	Fn9870(m, b+2576, b+160, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
c:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	Fn10157(m, b+448, b+80, 96720, 4196544)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn9870(m, b+464, b+64, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto l
I:
	if aj == 0 {
		goto k
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	aO = Fn10003(m, b+96)
	a = m.M
	if aO == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, w, c, h, ao, i, p, ap, x, y, z, aq, A int32
	var ar, q, r, B, s, e, C, as, at, D, au, av, aw, ax, E, ay int32
	var az, j, aA, aB, F, aC, t, aD, aE, aF, aG, G, k, aH, l, u int32
	var aI, H, I, J, aJ, aK, K, aL, n, aM, L, aN, aO, aP int32
	var d, aQ, aR, aS, aT, N, aU, O, P, aV, aW, aX, aY, f, aZ, a0 int64
	var a1, a2, g, Q, R, a3, a4, a5, S, v, a6, T, a7, a8, U, o int64
	var V, W, X, a9, ba, Y, bb, bc, bd, be, bf, Z, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aa, ab, bu, bv, ac, bw int64
	var bx, ad, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ae int64
	var bL, bM, bN, bO, af, ag, bP, ah, ai, aj, ak, bQ, bR, bS, bT, bU float64
	al = m.G0
	b = al - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+608)) < 131073 {
		goto h
	}
	Fn8678(m, b+608)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto p
	}
	h = w
q:
	if h == 0 {
		i = w
		goto r
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
r:
	if i == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[42])))
	if int32(uint32(p)>>16) != i {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + ap
	y = p & 65535
	z = y << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	bM = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bM
s:
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	A = 0
	bN = *(*float64)(unsafe.Add(a, uint32(b)+576))
	P = N & 4294967295
	if P == 72 {
		q = A
		goto t
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	Fn9115(m, b+560, b+384)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	Fn10116(m, b+368)
	a = m.M
	bO = *(*float64)(unsafe.Add(a, uint32(b)+560))
	q = base.I32_trunc_sat_f64_u(bO)
t:
	r = c + q
	B = base.I32_trunc_sat_f64_u(bN)
	s = c + B
	e = A
b:
	if P != 72 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if C <= e {
		goto c
	}
	if uint32(C) <= uint32(e) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(as) <= uint32(e) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+at+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	if base.I32_wrap_i64(v) != 0 {
		U = v
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(B)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	Fn9424(m, b+528, b+320, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	U = a8
w:
	j = e + 1
	o = U
x:
	bP = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	Fn10157(m, b+480, b+304, 266736, 3074136)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	Fn9886(m, b+432, b+288, b+272)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(Y+-1) {
		goto y
	}
	F = 1
	ah = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != F {
		e = j
		goto b
	}
	t = F
j:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bd != 0 {
		goto z
	}
	if q == 0 {
		goto A
	}
z:
	Fn10117(m)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	Fn9116(m, b+480, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
A:
	if t != 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(Z+-1) {
		goto B
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto l
	}
m:
	G = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto C
	}
	k = G
D:
	if k == 0 {
		l = G
		goto E
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aH
E:
	if l == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(u)>>16) != l {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aI
	I = u & 65535
	J = I << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bR = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bR
F:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn10157(m, b+480, b+128, 245448, 3074352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	K = c + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(K)+144)))
	bS = *(*float64)(unsafe.Add(a, uint32(K)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	Fn10157(m, b+512, b+112, 235888, 3074424)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l3)))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+496, 2)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+496))
	n = c + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bT
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aM)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if L != 0 {
		goto G
	}
	aN = Fn10115(m, 266944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aN)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	Fn9394(m, b+480, b+96, 2213376, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
H:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn9933(m, b+480, b+64, b+48, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 2656
	return
a:
	return
p:
	h = base.I32_trunc_sat_f64_u(bL)
	goto q
i:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	Fn9162(m, b+480, b+400, 97064, 3074064)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto s
c:
	t = 0
	goto j
I:
	t = 1
	goto j
d:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	goto e
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	Fn9207(m, b+480, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(av) < 3 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aw) <= 2 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+ax)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(R+-1) {
		goto K
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto c
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	j = e
	o = a5
	goto x
v:
	if f&4398046511104 != 0 {
		D = b + 480
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
f:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	goto g
J:
	if g&4398046511104 != 0 {
		E = b + 448
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
K:
	if R == 0 {
		goto o
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	ay = Fn10003(m, b+336)
	a = m.M
	if ay != 0 {
		goto c
	}
	goto o
y:
	if Y == 0 {
		e = j
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	aC = Fn10003(m, b+256)
	a = m.M
	if aC == 0 {
		e = j
		goto b
	}
	goto I
l:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	Fn10157(m, b+576, b+208, 266776, 3074208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	Fn9901(m, b+480, b+192, b+176, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
B:
	if Z == 0 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	aE = Fn10003(m, b+224)
	a = m.M
	if aE == 0 {
		goto m
	}
	goto l
C:
	k = base.I32_trunc_sat_f64_u(bQ)
	goto D
n:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	Fn9162(m, b+480, b+144, 221424, 3074280)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(L)
	goto H
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, g, d, W, e, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, h, f, i int32
	var as, at, au int32
	var c, j, k, l, n, av, aw, ax, ay, az, aA, o, aB, aC, p, q int64
	var r, s, t, aD, aE, aF, aG, aH, u, v, w, x, aI, aJ, aK, aL int64
	var aM, aN, y, z, A, aO, aP, aQ, aR, aS, B, aT, aU, aV, aW, C int64
	var D, E, aX, aY, aZ, F, a0, a1, a2, a3, a4, a5, G, a6, a7, a8 int64
	var a9, H, ba, bb, I, bc, bd, be, bf, J, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, K int64
	var bp, bq, br, bs, L, N, O, bt, bu, bv, bw, P, Q, R, S, bx float64
	var by, bz, bA, bB, bC, bD float64
	T = m.G0
	b = T - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+880)) < 131073 {
		goto e
	}
	Fn8678(m, b+880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	e = g + W
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))))
	bp = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	bq = *(*float64)(unsafe.Add(a, uint32(d)+40))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bq
	br = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = br
	bs = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	av = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	ay = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	Fn9933(m, b+800, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	L = base.F64_convert_i32_u(l1)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if Y != 6 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	Fn8778(m, b+608, b+416)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(o+-1) {
		goto i
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+608))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = L
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	bw = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	Fn9870(m, b+768, b+304, b+288, b+272)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aS
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(B+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
b:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2944
	return
a:
	return
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	Fn10157(m, b+2928, b+496, 96720, 6325368)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bu
	w = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bv = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	Fn9876(m, b+784, b+480, b+464, b+448, b+432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
f:
	p = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	Fn10157(m, b+736, b+384, 96720, 6130464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	bt = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bt
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	aF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	Fn9876(m, b+768, b+368, b+352, b+336, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
i:
	if o == 0 {
		goto g
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	Z = Fn10003(m, b+400)
	a = m.M
	if Z == 0 {
		goto g
	}
	goto f
c:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	Fn10157(m, b+2928, b+240, 143416, 6130536)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Fn9920(m, b+752, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = Fn10113(m, ai+8229, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aj)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	aX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn5872(m, b+2928, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(F+-1) {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto d
	}
	goto b
l:
	if B == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	af = Fn10003(m, b+256)
	a = m.M
	if af != 0 {
		goto b
	}
	goto c
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	Fn10157(m, b+2928, b+160, 143416, 6130896)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = L
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn10157(m, b+720, b+144, 183536, 6130968)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn10157(m, b+2928, b+128, 111736, 6131040)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = by
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn10157(m, b+2928, b+112, 183536, 6131112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bB = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bB
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	Fn10157(m, b+656, b+96, 268120, 6131184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn10157(m, b+2928, b+80, 3152, 6131256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	h = 2
	Fn9120(m, b+640, h)
	a = m.M
	bD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = g + base.I32_trunc_sat_f64_u(bD)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bf)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bC
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bA
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if i != 0 {
		goto n
	}
	as = Fn10115(m, 896944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(as)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9394(m, b+2928, b+64, 2615064, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
o:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	Fn9901(m, b+2928, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
m:
	if F == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	al = Fn10003(m, b+176)
	a = m.M
	if al != 0 {
		goto b
	}
	goto d
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto o
}
func Fn6865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, av, aw, ax, ay, q, az, aA, j, r, aB, aC, D, aD, l int64
	var aE, aF, aG, aH, aI, aJ, E, aK, aL, aM, aN, aO, aP, aQ, F, d int64
	var G, H, aR, aS, aT, aU, I, aV, J, K, n, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, L, a4, a5, a6, a7, a8, a9, ba, bb, bc, N, e, O int64
	var P, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, Q int64
	var bp, b, R, s, t, bq, S, br, T, bs, o, bt, bu, u, bv, U int32
	var bw, bx, V, by, bz, bA, bB, W, v, X, bC, Y, Z, aa, bD, w int32
	var bE, bF, x, f, bG, y, z, bH, bI, bJ, ab, ac, ad, bK, bL, ae int32
	var bM, bN, bO, bP, af, A, ag, bQ, ah, ai, aj, bR, B, bS, bT, ak int32
	var p, bU, al, C, bV, bW, bX, am, an, bY, g, h, k, bZ, ao, b0 int32
	var ap, aq, b1, b2 int32
	var b3, b4, b5, ar, as, b6, b7, b8, b9, at, au float64
	_ = bu
	c = 0
	bp = m.G0
	b = bp - 496
	m.G0 = b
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
	R = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if R != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= t {
		goto o
	}
	q = -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	u = t
h:
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	if u < 2 {
		r = -2251799813685248
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+bv)+176))
	if 18444492273895866367 < uint64(j) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	V = bx + s
	b3 = *(*float64)(unsafe.Add(a, uint32(V)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = b3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(V)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+432, b+256, 6328, 4470720)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	Fn9870(m, b+352, b+240, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn9115(m, b+416, b+192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bB != 1 {
		x = bw
		f = s
		goto r
	}
	W = s
s:
	v = l1 + 64
t:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = X
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bC == X {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aK == 38 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
w:
	w = v
x:
	aL = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	bE = *(*int32)(unsafe.Add(a, _consts[52]))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bF == 1 {
		goto t
	}
	x = bE
	f = W
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn9150(m, b+384, b+176, b+160, x)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	z = y + base.I32_trunc_sat_f64_u(b5)
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bH) < 3 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 2 < uint32(bI) {
		goto z
	}
y:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(H+-1) {
		goto A
	}
	ac = 1
	ar = *(*float64)(unsafe.Add(a, uint32(b)+320))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == ac {
		goto k
	}
	g = f
	h = ac
b:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = h
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bm
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if k == 0 {
		goto e
	}
	bZ = 0
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	if ao == bZ {
		goto e
	}
	if uint32(k) < uint32(ao) {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[54]))
	ap = int32(uint32(k) >> 5)
	aq = b0 + ap&134217472 + ap&224
	bn = *(*int64)(unsafe.Add(a, uint32(aq)))
	bo = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if bn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(bo^-1) == 0 {
		goto e
	}
B:
	b1 = *(*int32)(unsafe.Add(a, _consts[55]))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(k)>>9)))) = uint8(b2)
e:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
f:
	m.G0 = b + 496
	return
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	Fn9150(m, b+368, b+32, b+16, ak)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	C = al + base.I32_trunc_sat_f64_u(b9)
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bV) < 3 {
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 2 < uint32(bW) {
		goto D
	}
C:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(P+-1) {
		goto E
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+272))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto g
	}
	g = p
	h = 2
	goto b
m:
	A = l1 + 64
F:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ag
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bQ == ag {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if a4 == 38 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
I:
	B = A
J:
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	bS = *(*int32)(unsafe.Add(a, _consts[52]))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bT == 2 {
		goto F
	}
	ak = bS
	p = af
	goto l
n:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	T = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	switch R + -1 {
	case 0:
		W = T
		goto s
	case 1:
		af = T
		goto m
	default:
	}
	bs = m.G0
	o = bs - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(o))) = 33554836
	bt = *(*int32)(unsafe.Add(a, _consts[56]))
	bu = Fn9991(m, bt, 33554854, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	i = *(*int64)(unsafe.Add(a, uint32(l1+bq)+168))
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
		u = t
		goto h
	}
	if i&4398046511104 == 0 {
		q = i
		goto p
	}
	S = b + 368
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	u = br
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
q:
	if j&4398046511104 == 0 {
		r = j
		goto i
	}
	U = b + 368
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	goto j
a:
	return
u:
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bD
	goto w
v:
	b4 = *(*float64)(unsafe.Add(a, uint32(v)))
	Y = base.I32_trunc_sat_f64_u(b4)
	if Y != 0 {
		goto K
	}
	Z = 2
L:
	*(*int32)(unsafe.Add(a, _consts[52])) = Z
	if Y != 0 {
		goto M
	}
	aa = l1 + 48
N:
	w = aa
	goto x
K:
	Z = 1
	goto L
M:
	aa = v
	goto N
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = *(*int64)(unsafe.Add(a, uint32(y+bJ)+16))
	if d == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		ab = b + 320
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
k:
	if x != 2 {
		goto O
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto f
A:
	ad = 1
	if H == 0 {
		g = f
		h = ad
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	bK = Fn10003(m, b+144)
	a = m.M
	if bK == 0 {
		g = f
		h = ad
		goto b
	}
	goto k
O:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if bL != 7 {
		goto P
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(b6) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto f
	}
P:
	ae = y + f
	b7 = *(*float64)(unsafe.Add(a, uint32(ae)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = b7
	I = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	Fn10157(m, b+368, b+128, 455464, 4470792)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	Fn9876(m, b+304, b+112, b+96, b+80, b+64)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn9115(m, b+368, b+48)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bP != 2 {
		ak = 0
		p = f
		goto l
	}
	af = f
	goto m
G:
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bR
	goto I
H:
	b8 = *(*float64)(unsafe.Add(a, uint32(A)))
	ah = base.I32_trunc_sat_f64_u(b8)
	if ah != 0 {
		goto Q
	}
	ai = 2
R:
	*(*int32)(unsafe.Add(a, _consts[52])) = ai
	if ah != 0 {
		goto S
	}
	aj = l1 + 48
T:
	B = aj
	goto J
Q:
	ai = 1
	goto R
S:
	aj = A
	goto T
D:
	bX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = *(*int64)(unsafe.Add(a, uint32(al+bX)+16))
	if e == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		am = b + 272
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto f
E:
	an = 2
	if P == 0 {
		g = p
		h = an
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bY = Fn10003(m, b)
	a = m.M
	if bY == 0 {
		g = p
		h = an
		goto b
	}
	goto g
	goto g
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var L, b, N, O, e, d, P, Q, k, R, S, l, T, U, V, W int32
	var X, Y, Z, aa, n, o, ab, g, ac, h, ad, ae, af, ag, ah, ai int32
	var p, q, aj, ak int32
	var c, r, al, am, an, ao, ap, aq, ar, as, at, s, t, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, u, v, i, w, aH, aI int64
	var aJ, aK, j, aL, aM, aN, x, aO, aP, aQ, y, aR, aS, aT, z, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, A, a3, a4, a5, a6, a7, a8, a9 int64
	var B, ba, bb, bc, bd, be, C, D, bf, bg, bh, bi, bj, bk, bl, bm int64
	var E, bn, bo, bp, F, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var f, bz, bA, bB, G, H, I, J, K, bC, bD, bE, bF float64
	L = m.G0
	b = L - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+976)) < 131073 {
		goto d
	}
	Fn8678(m, b+976)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	bz = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	Fn10157(m, b+912, b+640, 179528, 5296344)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	Fn9876(m, b+960, b+624, b+608, b+592, b+576)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if s == 0 {
		goto c
	}
	if s != 7 {
		goto g
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	bB = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bB
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	k = Fn10151(m, b+560, b+544)
	a = m.M
	if k != 2 {
		l = k
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	R = Fn9093(m, b+528, b+512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
h:
	if l != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if T == 0 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	Fn9166(m, b+944, b+496, 128032, b+480, 5296416, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	Fn10157(m, b+704, b+464, 482320, 5296488)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	Fn10157(m, b+928, b+448, 696800, 5296560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if i == 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if i != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto b
	}
j:
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(w+-1) {
		goto k
	}
	H = *(*float64)(unsafe.Add(a, uint32(l6)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
b:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
l:
	m.G0 = b + 3024
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	Fn10157(m, b+704, b+416, 631184, 5296632)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	if 1 < uint64(j+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+944))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	bC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	Fn10157(m, b+704, b+384, 183224, 5296704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	n = 0
	o = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+o))) = n
	bD = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(o)
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	Fn10157(m, b+832, b+368, 179232, 5296776)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	Fn10157(m, b+800, b+352, 641632, 5297496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = Fn10106(m, 0, 2)
	a = m.M
	bE = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bE
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	Fn10157(m, b+768, b+336, 188392, 5297568)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	Fn9870(m, b+688, b+320, b+304, b+288)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	Fn10112(m, h, 0, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	Fn6970(m, b+672, l1, b+256, b+240, b+224, float64(2), float64(3))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	Fn10112(m, g, 0, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(g)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	ba = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	Fn9870(m, b+720, b+192, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	bf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	Fn9933(m, b+896, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	bF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	bn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	Fn10157(m, b+704, b+64, 179528, 5297640)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+q))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(q)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto l
k:
	if w == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	X = Fn10003(m, b+432)
	a = m.M
	if X == 0 {
		goto b
	}
	goto e
m:
	if j == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	Z = Fn10003(m, b+400)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto f
	goto f
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, w, ai, aj, ak, h, x, n, y, al, am, o, an int32
	var ao, z, A, d, ap, aq, ar, B, as, at, au, av, p, aw, C, k int32
	var ax, ay, az, D, l, E, F, q, aA, aB, i, G, H, aC, aD, aE int32
	var I, J, K, L, N, aF, O, P, aG, aH, aI, aJ, aK, aL, aM int32
	var g, Q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, r, R int64
	var aZ, a0, S, a1, a2, T, e, a3, s, U, a4, a5, t, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, V, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, W, bR, X int64
	var bS, Y, Z, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aa int64
	var b5, b6, b7, b8, c, b9, j, ca, ab, cb, u, cc, cd, ce, f, cf float64
	var cg, ac, v, ad, ae float64
	af = m.G0
	b = af - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+656)) < 131073 {
		goto f
	}
	Fn8678(m, b+656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(b5))))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ai)
	h = w
p:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(b6)
	n = h + x
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = base.I32_wrap_i64(Q)
q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aS != 1 {
		goto g
	}
	if aR != 1 {
		goto g
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(b8, b7) != 0 {
		goto h
	}
r:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b4
	Fn9873(m, b+560, b+448, b+432, b+416)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 2704
		return
	}
a:
	return
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	Fn9872(m, b+624, b+496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ak
	goto p
s:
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
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	c = *(*float64)(unsafe.Add(a, uint32(b)+640))
	r = *(*int64)(unsafe.Add(a, uint32(b)+648))
	o = base.I32_wrap_i64(r)
	if o != 4 {
		goto t
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	Fn9070(m, b+608, 1, b+384, b+368)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
u:
	T = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if y != 72 {
		goto v
	}
	if T != 1 {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto i
	}
	d = base.I32_trunc_sat_f64_u(j)
w:
	if 2147483646 < uint32(d) {
		goto j
	}
	if base.F64_ne(j, base.F64_convert_i32_u(d)) != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ap) <= uint32(d) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aq) <= uint32(d) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+ar+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	t = 1
	u = base.F64_reinterpret_i64(e)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = u
e:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	if o != 1 {
		goto y
	}
	p = base.I32_wrap_i64(V)
	if p == 72 {
		goto z
	}
	if p == 81 {
		goto A
	}
	if p != 0 {
		goto B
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
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	al = Fn10149(m, b+480, b+464)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		goto r
	}
	goto h
t:
	if r == 1 {
		z = b + 640
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	Fn9067(m, b+560, b+400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = b + 560
C:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	b9 = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(b9, float64(-1))
	goto u
d:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn9878(m, b+560, b+320, b+304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	goto e
v:
	if y&-129 != 67 {
		goto d
	}
	if T != 1 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	Fn9060(m, b+560, b+352, b+336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	goto e
i:
	if base.F64_gt(j, float64(0)) != 0 {
		goto D
	}
	A = 0
E:
	d = A
	goto w
D:
	A = -1
	goto E
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn9878(m, b+592, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(x)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	Fn9424(m, b+560, b+256, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+560))
	t = a5
	u = cb
	goto k
x:
	if e&4398046511104 == 0 {
		goto F
	}
	B = b + 560
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+560))
	s = a3
	ab = ca
G:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		u = ab
		goto k
	}
	goto c
F:
	s = int64(uint64(e)>>43) & 255
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto G
b:
	if o == 1 {
		X = r
		goto H
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn9067(m, b+560, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	X = W & 4294967295
H:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_wrap_i64(X) != 4 {
		goto I
	}
	Y = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9085(m, b+528, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn9070(m, b+560, 1, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bY
J:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ae
	goto q
y:
	if V == 0 {
		goto s
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn9292(m, b+560, b+240, b+224, b+208)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
B:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn9292(m, b+560, b+96, b+80, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
A:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bu != 1 {
		goto K
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	f = cd
L:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	l = base.I32_trunc_sat_f64_u(c)
M:
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto b
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+624))
	E = h + base.I32_trunc_sat_f64_u(cf)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		N = F
		goto N
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	q = b + 176
	aA = 0
	aB = m.G0
	i = aB - 16
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(q)))
	H = G + base.I32_trunc_sat_f64_u(cg)
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aC-aD+G)))
	if aE&2147483647 == 2147483646 {
		L = aA
		goto O
	}
	bB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bC
	I = Fn9061(m, i)
	a = m.M
	J = 0
	if J < I {
		goto P
	}
	K = J
Q:
	L = K
O:
	m.G0 = i + 16
	N = L
N:
	if uint32(N) <= uint32(l) {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
S:
	*(*uint8)(unsafe.Add(a, uint32(h+aF+l)+4)) = uint8(P)
	goto b
z:
	cc = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	k = base.I32_trunc_sat_f64_u(c)
T:
	if 2147483646 < uint32(k) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto n
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	Fn10112(m, base.I32_trunc_sat_f64_u(cc), k, b+112)
	a = m.M
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	C = 0
V:
	k = C
	goto T
U:
	C = -1
	goto V
n:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	Fn9292(m, b+560, b+160, b+144, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
K:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ay != 1 {
		goto W
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
X:
	ce = *(*float64)(unsafe.Add(a, uint32(b)+560))
	f = ce
	goto L
W:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	Fn9062(m, b+560, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto X
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Y
	}
	D = 0
Z:
	l = D
	goto M
Y:
	D = -1
	goto Z
P:
	K = I
	goto Q
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		O = 0
		goto aa
	}
	ac = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ac)), f)
	if base.F64_lt(v, float64(0)) != 0 {
		goto ab
	}
	ad = v
ac:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
aa:
	P = O
	goto S
ab:
	ad = base.F64_add(v, ac)
	goto ac
I:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(ae, float64(-1))
	goto J
}
func Fn7534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var N, b, O, P, l, f, d, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, q, ak, al, r, am int32
	var s, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var c, t, u, v, w, aB, aC, x, e, aD, aE, aF, aG, aH, n, aI int64
	var y, g, aJ, o, h, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, z, A, i, aY, aZ, a0, a1, a2, a3, a4, a5, a6, j int64
	var a7, a8, a9, ba, bb, bc, bd, be, B, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, k, bx, by, bz, bA int64
	var bB, bC, C, p, bD, D, bE, bF, bG, bH, bI, E int64
	var bJ, bK, F, bL, G, H, I, J, bM, bN, K, L, bO, bP float64
	N = m.G0
	b = N - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 4)
	a = m.M
	d = l + f
	bJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bJ
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto m
	}
	Fn10056(m, f)
	a = m.M
m:
	bK = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bK
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto n
	}
	Fn10056(m, f)
	a = m.M
n:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = w
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	Fn9878(m, b+864, b+592, b+576)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[59]))
	if R != 0 {
		F = float64(87744)
		goto o
	}
	S = Fn9340(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(S)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = F
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	Fn9128(m, b+880, b+560, b+544, b+528, b+512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if V != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(b)+880))
	W = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(bL))))
	G = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = G
	I = G
q:
	if base.F64_eq(I, float64(0)) != 0 {
		goto e
	}
f:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aj)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	i = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	aY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	if i == A {
		goto r
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = base.I32_trunc_sat_f64_u(bN)
	if i != 7 {
		goto g
	}
	if q != 0 {
		goto g
	}
r:
	Fn10017(m, 42, 97192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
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
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2944
	return
e:
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	if Y != 0 {
		J = float64(87832)
		goto s
	}
	Z = Fn9365(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	J = base.F64_convert_i32_u(Z)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = J
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn9043(m, b+848, b+128, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if o == 0 {
		goto i
	}
	if o != 7 {
		goto t
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto i
	}
t:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = Fn10113(m, ac+4071, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ad)
	if base.I32_wrap_i64(o) != 32 {
		goto u
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	aK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn8768(m, b+816, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto w
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
x:
	if base.I32_wrap_i64(n) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto f
	}
	goto e
p:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	Fn9872(m, b+704, b+496)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
	H = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if n != 1 {
		goto x
	}
	I = H
	goto q
i:
	Fn10017(m, 42, 97192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn10157(m, b+800, b+96, 54560, 6244080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn9870(m, b+816, b+80, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
w:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto b
g:
	al = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	am = Fn10113(m, r+4072, al)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(am)
	s = base.I32_wrap_i64(i)
	if s == 81 {
		goto y
	}
	if s != 72 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l+q)+12))
	if an == 0 {
		goto A
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	Fn10157(m, b+800, b+336, 97256, 4336872)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	Fn9870(m, b+816, b+320, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
B:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bc
j:
	bO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	C = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bO
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto C
	}
	Fn10056(m, f)
	a = m.M
C:
	p = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	if p == 0 {
		goto h
	}
	if p != 7 {
		goto D
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto h
	}
D:
	ax = Fn10113(m, r+4073, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ax)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn9892(m, b+704, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto E
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto b
k:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	goto j
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	Fn9106(m, b+816, b+384, b+368, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto k
z:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn10157(m, b+784, b+224, 97256, 6244152)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	Fn9870(m, b+832, b+208, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
y:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	Fn8778(m, b+624, b+480)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(B+-1) {
		goto F
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+624))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto l
	}
	goto c
A:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	Fn8733(m, b+816, b+272, b+256, b+240)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto B
l:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	Fn10157(m, b+800, b+448, 97256, 4336944)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	Fn9870(m, b+816, b+432, b+416, b+400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto k
F:
	if B == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	ar = Fn10003(m, b+464)
	a = m.M
	if ar == 0 {
		goto c
	}
	goto l
E:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
}
func Fn7641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Z, b, aa, ab, h, e, d, j, ac, ad, k, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, l, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay int32
	var c, n, o, p, q, r, i, az, aA, aB, aC, s, t, aD, aE, aF int64
	var aG, f, aH, aI, aJ, aK, aL, aM, aN, aO, u, aP, aQ, aR, aS, aT int64
	var aU, v, w, aV, aW, aX, aY, aZ, a0, a1, a2, x, y, a3, a4, a5 int64
	var a6, g, a7, a8, a9, ba, bb, bc, z, A, B, C, D, E, bd, be int64
	var F, bf, bg, G, bh, bi, bj, bk, H, bl, bm, I, J, K, L, N int64
	var O, bn, bo, P, Q, R, S, bp, bq, br, bs, bt, bu, T, bv, bw int64
	var U, bx, by int64
	var bz, bA, bB, bC, bD, bE, V, W, bF, X, Y float64
	Z = m.G0
	b = Z - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+880)) < 131073 {
		goto e
	}
	Fn8678(m, b+880)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 5)
	a = m.M
	d = h + e
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bz
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	bA = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bA
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	bB = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bB
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	bC = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = bC
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	bD = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bD
	r = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto f
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = base.I32_trunc_sat_f64_u(bE)
	if i != 7 {
		goto q
	}
	if j == 0 {
		goto f
	}
q:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = Fn10113(m, ac+5086, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ad)
	k = base.I32_wrap_i64(i)
	if k == 81 {
		goto r
	}
	if k != 72 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+j)+12))
	if ae == 0 {
		goto t
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn10157(m, b+816, b+448, 97256, 4515432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	Fn9870(m, l0, b+432, b+416, b+400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
u:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aM
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if l == 81 {
		goto v
	}
	if l != 72 {
		goto w
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ap = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bF))+12))
	if ap == 0 {
		goto x
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn10157(m, b+800, b+144, 97264, 4515576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	bd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	Fn9870(m, b+832, b+128, b+112, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
h:
	m.G0 = b + 2928
	return
a:
	return
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	goto g
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	Fn9106(m, l0, b+496, b+480, b+464)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
f:
	Fn10017(m, 42, 97192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	Fn10157(m, b+784, b+336, 97256, 6257688)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	Fn9870(m, b+848, b+320, b+304, b+288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
r:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	Fn8778(m, b+736, b+592)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(u+-1) {
		goto z
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+736))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto j
	}
	goto b
t:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	Fn8733(m, l0, b+384, b+368, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto u
j:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	Fn10157(m, b+816, b+560, 97256, 4515504)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	Fn9870(m, l0, b+544, b+528, b+512)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto i
z:
	if u == 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	ai = Fn10003(m, b+576)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto j
k:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto h
c:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	bv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9179(m, b+832, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn10157(m, b+768, b+48, 97264, 6257760)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9870(m, b+624, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto h
v:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	Fn8778(m, b+672, b+272)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(H+-1) {
		goto A
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
	goto c
x:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9192(m, b+832, b+80, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto y
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	Fn10157(m, b+800, b+240, 97264, 4515648)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	Fn9870(m, b+832, b+224, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
A:
	if H == 0 {
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	at = Fn10003(m, b+256)
	a = m.M
	if at == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, o, i, ap, aq, ar, as, at, au int32
	var av, aw, t, p, u, e, v, ax, ay, f, j, az, c, w, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI int32
	var d, k, x, y, z, A, aJ, aK, aL, aM, l, B, C, D, E, aN int64
	var aO, aP, aQ, F, aR, G, aS, aT, aU, aV, aW, H, I, J, K, aX int64
	var aY, aZ, a0, n, a1, a2, a3, L, N, a4, a5, a6, a7, q, a8, a9 int64
	var ba, bb, bc, bd, O, be, bf, bg, bh, bi, bj, bk, bl, bm, P, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, Q, R, S, T, bx, r, U int64
	var V, W, X, by, s, Y, Z, bz, bA, bB, bC, bD, bE, bF, bG int64
	var aa, bH, bI, ab, ac, ad, ae, bJ, af, bK, g, bL, ag, ah, h float64
	ai = m.G0
	b = ai - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+832)) < 131073 {
		goto e
	}
	Fn8678(m, b+832)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	x = 4692712191374131200
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	y = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	Fn9329(m, b+800, b+512, b+496)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = 4691251765054537728
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	Fn9898(m, b+784, b+480, b+464, b+448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	B = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	C = 4692712466252038144
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	Fn9329(m, b+768, b+432, b+416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn9898(m, l4, b+400, b+384, b+368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	aa = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aa
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	i = o + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bH = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn10157(m, b+592, b+352, 521016, 4452360)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aS
	if base.I32_wrap_i64(G) != 9 {
		goto n
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	Fn9603(m, b+592, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a1
	if 1 < uint64(n+-1) {
		goto p
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto f
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a8
	if 1 < uint64(q+-1) {
		goto q
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4692702708086341632
	t = 195
	af = float64(521488)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aa
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bb
	bK = *(*float64)(unsafe.Add(a, uint32(i)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bK
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	p = 2
	Fn9120(m, b+752, p)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	u = base.I32_trunc_sat_f64_u(g)
	e = o + u
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = af
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	if v != 0 {
		goto s
	}
	ax = Fn10115(m, 522072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ax)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	Fn9394(m, b+592, b+176, 2317776, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
t:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	f = b + 544
	j = b + 144
	az = m.G0
	c = az - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 6 {
		goto u
	}
	if w != 33 {
		goto v
	}
	bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk
	Fn8721(m, c+32, c+16)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	Fn8779(m, f, c)
	a = m.M
i:
	m.G0 = c + 48
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(P+-1) {
		goto w
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	Fn10157(m, b+736, b+336, 45176, 6252216)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	Fn9870(m, b+592, b+320, b+304, b+288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
f:
	L = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn9878(m, b+592, b+224, b+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	goto b
p:
	if n == 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	at = Fn10003(m, b+240)
	a = m.M
	if at == 0 {
		goto b
	}
	goto f
g:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+792)))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	t = aw
	af = bJ
	goto r
q:
	if q == 0 {
		goto h
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	av = Fn10003(m, b+192)
	a = m.M
	if av == 0 {
		goto h
	}
	goto g
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(bL))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(aC)>>4) & 1)
	goto i
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto i
j:
	Fn9120(m, b+592, 2)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	Fn10157(m, b+720, b+112, 376, 4452432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn9306(m, b+592, b+96, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	R = Q + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	S = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(S) {
		goto y
	}
	T = S
z:
	r = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+760))
	V = U + -1
	if 3 < uint64(V) {
		goto d
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	W = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(W) {
		goto B
	}
	X = W
C:
	s = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9895(m, b+704, b+64, b+48, b+32, 2, b+528)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto D
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn10004(m, l0, b+16, b)
	a = m.M
E:
	m.G0 = b + 2880
	return
w:
	if P == 0 {
		goto k
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	aD = Fn10003(m, b+128)
	a = m.M
	if aD == 0 {
		goto k
	}
	goto j
c:
	r = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
x:
	if base.F64_ge(h, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	bx = Fn9997(m, h)
	a = m.M
	r = bx
	goto l
y:
	T = 9221120237041090560
	goto z
d:
	s = U<<43 | base.I64_extend_i32_u(u) | -2251799813685248
	goto m
A:
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
G:
	by = Fn9997(m, g)
	a = m.M
	s = by
	goto m
B:
	X = 9221120237041090560
	goto C
D:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto E
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, g, s, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, t, ar, k, l, u, n, d, v, as, at, w, au, av int32
	var aw, ax, x, y, ay, az, aA, h, i, aB, aC, aD, aE int32
	var c, z, aF, aG, j, aH, aI, A, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, B, aS, aT, aU, aV, C, aW, aX, aY, D, E, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, o, bb, bc, F, G, bd, be, H int64
	var bf, I, J, bg, bh, K, L, e, bi, bj, f, N, O, bk, bl, bm int64
	var bn, bo, P, Q, bp, R, bq, br, bs, bt, bu, bv, p, q, bw, bx int64
	var by, bz, bA, bB, S int64
	var bC, T, bD, U, V, W, X, r, Y, bE, bF, Z, aa float64
	ab = m.G0
	b = ab - 2720
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+656)) < 131073 {
		goto k
	}
	Fn8678(m, b+656)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
k:
	c = 0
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
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == c {
		goto l
	}
	if z != 7 {
		goto o
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto l
	}
o:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	Fn10157(m, b+2704, b+448, 263232, 4193808)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	T = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	Fn10157(m, b+624, b+432, 214592, 4193880)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	s = g + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	bD = *(*float64)(unsafe.Add(a, uint32(s)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bD
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	Fn10157(m, b+608, b+416, 106752, 4193952)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	Fn9870(m, b+528, b+400, b+384, b+368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(B+-1) {
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+528))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto d
	}
b:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	Fn10157(m, b+2704, b+208, 136208, 4194168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = r
	if 1 < uint64(o+-1) {
		goto q
	}
	Y = float64(0)
	if base.F64_gt(r, Y)|base.F64_lt(r, Y) == 1 {
		goto m
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto r
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
s:
	m.G0 = b + 2720
	return
a:
	return
l:
	Fn10017(m, 42, 96968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	Fn10157(m, b+592, b+336, 130528, 4194024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(C+-1) {
		goto t
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+592))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto n
	}
	goto b
p:
	if B == 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	ai = Fn10003(m, b+352)
	a = m.M
	if ai != 0 {
		goto b
	}
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	Fn10157(m, b+576, b+304, 430240, 4194096)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	E = 4683710627116482560
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Fn9900(m, b+544, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	Fn9870(m, b+2704, b+256, b+240, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
t:
	if C == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	ak = Fn10003(m, b+320)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto n
m:
	F = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn9900(m, b+2704, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	t = 0
	J = H & 4294967295
	if J == 72 {
		k = t
		goto u
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	Fn9115(m, b+2704, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn10116(m, b+128)
	a = m.M
	bE = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = base.I32_trunc_sat_f64_u(bE)
u:
	l = g + k
	bF = *(*float64)(unsafe.Add(a, uint32(b)+624))
	u = base.I32_trunc_sat_f64_u(bF)
	n = g + u
	d = t
v:
	if J != 72 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v <= d {
		goto e
	}
	if uint32(v) <= uint32(d) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(as) <= uint32(d) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+at+d<<3)))
	if e == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	if base.I32_wrap_i64(Q) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(u)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	Fn9424(m, b+2704, b+64, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
y:
	h = b + 576
	i = d + 1
h:
	bt = *(*int64)(unsafe.Add(a, uint32(h)))
	bu = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	Fn10157(m, b+2704, b+48, 430240, 4194240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	Fn9870(m, b+2704, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = i
	goto v
q:
	if o == 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	ap = Fn10003(m, b+192)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto m
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = P
	goto g
e:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bm != 0 {
		goto z
	}
	if k == 0 {
		goto c
	}
z:
	Fn10117(m)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9116(m, b+2704, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
w:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	Fn9207(m, b+560, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(av) < 3 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aw) <= 2 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+ax)+16))
	if f == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(f) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(O+-1) {
		goto B
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		h = b + 560
		i = d
		goto h
	}
	goto e
x:
	if e&4398046511104 != 0 {
		w = b + 2704
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	goto j
A:
	if f&4398046511104 != 0 {
		x = b + 464
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto j
B:
	y = b + 560
	if O == 0 {
		h = y
		i = d
		goto h
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	ay = Fn10003(m, b+96)
	a = m.M
	if ay == 0 {
		h = y
		i = d
		goto h
	}
	goto e
r:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto s
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var u, bn, bo, eq, er, es, bp, bq, et, eu, ev, ew, br, bs, ex, ey int64
	var bt, bu, bv, bw, bx, ez, eA, by, eB, eC, bz, bA, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, bB, bC, bD, bE, bF, eL, eM, bG, bH, eN, eO, bI int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, bJ, bK, bL, bM, bN, eY, bO int64
	var eZ, bP, bQ, e0, bR, e1, bS, bT, e2, e3, e4, e5, e6, e7, am, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, bU, bV int64
	var bW, bX int64
	var fn, b, bY, fo, fp, fq, I, v, bZ, C, J, D, fr, b0, b1, b2 int32
	var b3, b4, an, ao, b5, b6, K, fs, ft, fu, L, w, b7, E, N, F int32
	var fv, b8, b9, ca, cb, cc, ap, aq, cd, ce, O, fw, fx, fy, cf, fz int32
	var fA, x, cg, fB, fC, y, fD, fE, ch, fF, fG, ci, fH, cj, fI, fJ int32
	var ck, fK, fL, cl, fM, cm, cn, fN, fO, fP, co, cp, ar, fQ, P, as int32
	var at, cq, Q, cr, au, G, cs, av, aw, ct, cu, R, ax, cv, cw, cx int32
	var cy, cz, ay, az, fR, cA, cB, k, l, fS, g, cC, cD, cE, cF, aA int32
	var cG, cH, fT, fU, fV, h, cI, aB, cJ, fW, fX, S, fY, cK, fZ, f0 int32
	var aC, cL, T, H, cM, cN, cO, cP, cQ, aD, aE, cR, cS, cT, cU, cV int32
	var cW, aF, cX, f1, U, cY, cZ, f2, V, c0, n, c1, o, f3, i, c2 int32
	var c3, c4, c5, aG, c6, c7, f4, f5, f6, p, c8, c9, da, db, dc, aH int32
	var dd, de, df, dg, f7, W, aI, dh, z, aJ, di, f8, aK, aL, aM, aN int32
	var aO, dj, aP, aQ, f9, dk, dl, dm, dn, ga, aR, aS, do, aT, dp, aU int32
	var dq, gb, aV, aW, aX, aY, aZ, dr, a0, gc, q, r, gd, j, ds, dt int32
	var du, dv, a1, dw, dx, ge, gf, gg, s, dy, dz, a2, dA, dB, dC, dD int32
	var dE, t, dF, a3, a4, X, Y, Z, gh, gi, a5, gj, gk, a6, aa, a7 int32
	var ab, a8, a9, ba, ac, ad, ae, gl, gm, bb, gn, gp, bc, dG, dH, af int32
	var dI, dJ, dK, ag, dL, ah, dM, dN, dO, dP, bd, dQ, be, bf, gq, dR int32
	var dS, dT, bg, dU, dV, bh, gr, ai, gs, dW, gt, gu, dX, bi, dY, dZ int32
	var bj, gv, aj, gw, d0, gx int32
	var gy, d1, gz, ak, d2, d3, gA, al, d4, d5, A, gB, gC, gD, gE, gF float64
	var gG, d6, d7, d8, d9, bk, ea, eb, ec, ed, d, e, ee, c, gH, gI float64
	var gJ, gK, gL, gM, gN, ef, eg, gO, gP, gQ, gR, gS, gT, eh, f, ei float64
	var ej, ek, el, bl, B, em, en, eo, ep, bm float64
	u = 0
	fn = m.G0
	b = fn - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	bY = l1 + -3
	if 1 < uint32(bY) {
		goto O
	}
	if base.F64_eq(l3, float64(0)) != 0 {
		goto P
	}
O:
	Fn9011(m, b+304, l1, l2, l3)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(bn) == 0 {
		goto Q
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*float64)(unsafe.Add(a, uint32(l0))) = gy
a:
	m.G0 = b + 320
	return
j:
	B = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto k
	}
	bj = base.I32_trunc_sat_f64_s(B)
R:
	em = float64(0)
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = gv + bi
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	switch gw {
	case 0:
		bm = em
		goto l
	case 1:
		en = em
		goto m
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj
	bm = base.F64_add(base.F64_convert_i32_u(bi), float64(2.251799813685248e+15))
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = bm
	goto a
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	dX = 0
V:
	bi = dX
	goto j
P:
	Fn10017(m, 45, 6616)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if 1 < uint32(bY) {
		goto W
	}
	if l1 == 4 {
		goto X
	}
	d1 = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d1
	bo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	eq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = eq
	Fn9012(m, l0, l2, l3, b)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto b
	}
	goto a
W:
	switch l1 + -5 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	}
	if base.F64_ge(l2, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
ae:
	if base.F64_ge(l3, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(l3, float64(-2.251799813685248e+15)))
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = l2
	if base.F64_lt(base.F64_abs(l2), float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	cj = base.F64_lt(l2, float64(0))
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(cj)
	if base.F64_lt(base.F64_abs(l3), float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	cm = base.F64_lt(l3, float64(0))
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(cm)
	switch l1 + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
an:
	ec = base.F64_convert_i32_u(x)
	ed = base.F64_convert_i32_u(y)
	cL = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(T+x)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(T+y)+4))
	if H == cM {
		goto ao
	}
	if uint32(H) < uint32(cM) {
		goto ap
	}
	cN = 1
aq:
	cX = cN
ar:
	if cX <= -1 {
		goto as
	}
	d = ed
	e = ec
at:
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = base.I32_trunc_sat_f64_u(e)
	cY = *(*int32)(unsafe.Add(a, uint32(f1+U)+4))
	cZ = cY + 1
	ee = base.F64_convert_i32_s(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ee
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	eP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	Fn9015(m, b+224, b+96)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if 1 < l1 {
		goto au
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	V = base.F64_gt(c, float64(-1)) & base.F64_lt(c, float64(4.294967296e+09))
	c0 = 32
	n = b + c0
	c1 = 16
	o = b + c1
	f3 = m.G0
	i = f3 - c0
	m.G0 = i
	eU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(i))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eX
	c2 = Fn10151(m, i+c1, i)
	a = m.M
	if c2 != 2 {
		p = c2
		goto c
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	if bJ != 2 {
		bK = bJ
		goto av
	}
	gH = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gH))
	bK = 1
av:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(o)+8)))
	if bL != 2 {
		bM = bL
		goto aw
	}
	gI = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gI))
	bM = 1
aw:
	c3 = base.I32_wrap_i64(bM)
	c4 = base.I32_wrap_i64(bK)
	if c4&-129 != 67 {
		goto o
	}
	if c3 != 1 {
		goto o
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_eq(gJ, float64(0)) != 0 {
		goto ax
	}
	p = 0
c:
	m.G0 = i + 32
	if p == 0 {
		goto ay
	}
	if V == 0 {
		goto az
	}
	c9 = base.I32_trunc_sat_f64_u(c)
aA:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aB
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		db = U
		goto aC
	}
aB:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aD
	}
	da = 0
aE:
	db = da
aC:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	dn = base.I32_trunc_sat_f64_u(d)
aF:
	ga = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = aR + c9
	do = aR + db
	aT = *(*int32)(unsafe.Add(a, uint32(do)+4))
	dp = aT + 2
	if uint32(dp) < 3 {
		a0 = ga
		goto aG
	}
	aU = 8
	dq = aR + dn
	gb = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	aV = aS + aU
	aW = dq + aU
	aX = do + aU
	aY = 0
	bQ = 0
aH:
	if uint32(gb+2) <= uint32(aY+2) {
		bR = 0
		goto aI
	}
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	bR = e0
aI:
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	bS = bQ + e1 + bR
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(bS)
	aZ = 4
	bT = int64(uint64(bS) >> 32)
	dr = aY + 1
	if aT != dr {
		aV = aV + aZ
		aW = aW + aZ
		aX = aX + aZ
		aY = dr
		bQ = bT
		goto aH
	}
	a0 = base.I32_wrap_i64(bT)
aG:
	*(*int32)(unsafe.Add(a, uint32(aS+dp<<2))) = a0
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aT + a0
	if V == 0 {
		goto n
	}
aJ:
	bi = base.I32_trunc_sat_f64_u(c)
	goto j
X:
	d1 = float64(1)
	goto Y
b:
	return
ac:
	Fn10017(m, 42, 6736)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if base.F64_lt(l3, float64(2.251799813685248e+15)) != 0 {
		d5 = l3
		goto aK
	}
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	L = fu + base.I32_trunc_sat_f64_u(base.F64_add(l3, float64(-2.251799813685248e+15)))
	w = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b7 = 2
	E = L + 4 + w<<(uint(b7)%32)
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if w != b7 {
		goto aL
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(E+-4))))
	al = base.F64_convert_i64_u(base.I64_extend_i32_u(N)<<32 | ev)
q:
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if fw != 0 {
		goto aM
	}
	d4 = al
aN:
	d5 = d4
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_neg(d5)
	if base.F64_ne(l2, float64(0)) != 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aa:
	if base.F64_lt(l3, float64(2.251799813685248e+15)) != 0 {
		d3 = l3
		goto aP
	}
	fq = *(*int32)(unsafe.Add(a, _consts[0]))
	I = fq + base.I32_trunc_sat_f64_u(base.F64_add(l3, float64(-2.251799813685248e+15)))
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bZ = 2
	C = I + 4 + v<<(uint(bZ)%32)
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if v != bZ {
		goto aQ
	}
	er = int64(*(*uint32)(unsafe.Add(a, uint32(C+-4))))
	ak = base.F64_convert_i64_u(base.I64_extend_i32_u(J)<<32 | er)
r:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if fs != 0 {
		goto aR
	}
	d2 = ak
aS:
	d3 = d2
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d3
	if base.F64_ne(l2, float64(0)) != 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
Z:
	Fn9086(m, l0, l2, l3)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	goto a
aQ:
	if !(3 <= uint32(v)) {
		ak = base.F64_convert_i32_u(J)
		goto r
	}
	es = int64(*(*uint32)(unsafe.Add(a, uint32(C+-4))))
	bp = base.I64_extend_i32_u(J)<<32 | es
	D = base.I32_clz(J)
	if D != 0 {
		goto aU
	}
	fr = *(*int32)(unsafe.Add(a, uint32(C+-8)))
	b1 = fr
	bq = bp
aV:
	b2 = b1 << (uint(D) % 32)
	b3 = base.B2i32(b2 != 0)
	if b2 != 0 {
		K = b3
		goto f
	}
	b4 = 3
	if v == b4 {
		K = b3
		goto f
	}
	an = I + 8
	ao = b4
aW:
	b5 = *(*int32)(unsafe.Add(a, uint32(an)))
	b6 = base.B2i32(b5 != 0)
	if b5 != 0 {
		K = b6
		goto f
	}
	if base.B2i32(uint32(v+-1) <= uint32(ao)) == 0 {
		an = an + 4
		ao = ao + 1
		goto aW
	}
	K = b6
f:
	gz = Fn8859(m, base.F64_convert_i64_u(bq|base.I64_extend_i32_u(K)), v<<5-D+-64)
	a = m.M
	ak = gz
	goto r
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(C+-8)))
	b1 = b0
	bq = bp<<(uint(base.I64_extend_i32_u(D))%64) | base.I64_extend_i32_u(int32(uint32(b0)>>(uint(32-D)%32)))
	goto aV
aR:
	d2 = base.F64_neg(ak)
	goto aS
aT:
	et = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eu
	Fn9087(m, l0, l2, b+176)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	goto a
aL:
	if !(3 <= uint32(w)) {
		al = base.F64_convert_i32_u(N)
		goto q
	}
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(E+-4))))
	br = base.I64_extend_i32_u(N)<<32 | ew
	F = base.I32_clz(N)
	if F != 0 {
		goto aX
	}
	fv = *(*int32)(unsafe.Add(a, uint32(E+-8)))
	b9 = fv
	bs = br
aY:
	ca = b9 << (uint(F) % 32)
	cb = base.B2i32(ca != 0)
	if ca != 0 {
		O = cb
		goto g
	}
	cc = 3
	if w == cc {
		O = cb
		goto g
	}
	ap = L + 8
	aq = cc
aZ:
	cd = *(*int32)(unsafe.Add(a, uint32(ap)))
	ce = base.B2i32(cd != 0)
	if cd != 0 {
		O = ce
		goto g
	}
	if base.B2i32(uint32(w+-1) <= uint32(aq)) == 0 {
		ap = ap + 4
		aq = aq + 1
		goto aZ
	}
	O = ce
g:
	gA = Fn8859(m, base.F64_convert_i64_u(bs|base.I64_extend_i32_u(O)), w<<5-F+-64)
	a = m.M
	al = gA
	goto q
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(E+-8)))
	b9 = b8
	bs = br<<(uint(base.I64_extend_i32_u(F))%64) | base.I64_extend_i32_u(int32(uint32(b8)>>(uint(32-F)%32)))
	goto aY
aM:
	d4 = base.F64_neg(al)
	goto aN
aO:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ey
	Fn9087(m, l0, l2, b+192)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	goto a
ad:
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(l2))
	cf = Fn10145(m, base.F64_lt(l2, float64(0)), bt)
	a = m.M
	if bt != 0 {
		goto a0
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fA+cf)+4)) = fz
a0:
	x = cf
	goto ae
af:
	bu = base.I64_trunc_sat_f64_u(base.F64_abs(l3))
	cg = Fn10145(m, base.F64_lt(l3, float64(0)), bu)
	a = m.M
	if bu != 0 {
		goto a1
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fC+cg)+4)) = fB
a1:
	y = cg
	goto ag
ah:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_ge(l2, float64(2.251799813685248e+15)) == fD {
		goto a2
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
a3:
	fH = *(*int32)(unsafe.Add(a, uint32(fE+ci)))
	cj = base.B2i32(fH != 0)
	goto ai
a2:
	bv = base.I64_trunc_sat_f64_u(base.F64_abs(l2))
	ch = Fn10145(m, base.F64_lt(l2, float64(0)), bv)
	a = m.M
	if bv != 0 {
		goto a4
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fG+ch)+4)) = fF
a4:
	ci = ch
	goto a3
aj:
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_ge(l3, float64(2.251799813685248e+15)) == fI {
		goto a5
	}
	cl = base.I32_trunc_sat_f64_u(base.F64_add(l3, float64(-2.251799813685248e+15)))
a6:
	fM = *(*int32)(unsafe.Add(a, uint32(fJ+cl)))
	cm = base.B2i32(fM != 0)
	goto ak
a5:
	bw = base.I64_trunc_sat_f64_u(base.F64_abs(l3))
	ck = Fn10145(m, base.F64_lt(l3, float64(0)), bw)
	a = m.M
	if bw != 0 {
		goto a7
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fL+ck)+4)) = fK
a7:
	cl = ck
	goto a6
al:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bF+-1) {
		goto a8
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+256))
	eb = float64(0)
	aC = base.F64_gt(ea, eb) | base.F64_lt(ea, eb) ^ 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(aC)
	goto an
am:
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(cn+y)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(cn+x)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(fN + fO)
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	ez = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ez
	Fn9015(m, b+224, b+144)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	co = base.F64_gt(A, float64(-1)) & base.F64_lt(A, float64(4.294967296e+09))
	if co != 1 {
		goto a9
	}
	ar = base.I32_trunc_sat_f64_u(A)
ba:
	fQ = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	as = P + ar
	at = as + 8
	cq = P + y
	Q = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	cr = P + x
	au = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	G = Q + au
	cs = G << 2
	if cs == fQ {
		goto bb
	}
	base.MemoryFill(m, at, int32(0), cs)
bb:
	if au == 0 {
		goto bc
	}
	av = 0
	aw = at
bd:
	ct = av << 2
	cu = 0
	if Q == cu {
		cy = cu
		goto be
	}
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(cr+ct+8))))
	R = aw
	ax = cq + 8
	by = 0
	cv = Q
bf:
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	bz = by + eB + eC*eA
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(bz)
	bA = int64(uint64(bz) >> 32)
	cw = 4
	cx = cv + -1
	if cx != 0 {
		R = R + cw
		ax = ax + cw
		by = bA
		cv = cx
		goto bf
	}
	cy = base.I32_wrap_i64(bA)
be:
	*(*int32)(unsafe.Add(a, uint32(at+ct+Q<<2))) = cy
	cz = av + 1
	if cz != au {
		av = cz
		aw = aw + 4
		goto bd
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = G
	if G == 0 {
		goto t
	}
	ay = ar + G<<2 + P + 4
	az = G + -1
bg:
	fR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fR != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = az
	cA = -1
	cB = az + cA
	if cB != cA {
		ay = ay + -4
		az = cB
		goto bg
	}
t:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eG
	k = b + 128
	l = b + 112
	fS = m.G0
	g = fS - 32
	m.G0 = g
	eH = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eK
	cC = Fn10151(m, g+16, g)
	a = m.M
	if cC != 2 {
		h = cC
		goto d
	}
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	if bB != 2 {
		bC = bB
		goto bh
	}
	gB = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gB))
	bC = 1
bh:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	if bD != 2 {
		bE = bD
		goto bi
	}
	gC = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gC))
	bE = 1
bi:
	cD = base.I32_wrap_i64(bE)
	cE = base.I32_wrap_i64(bC)
	if cE&-129 != 67 {
		goto u
	}
	if cD != 1 {
		goto u
	}
	gD = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_eq(gD, float64(0)) != 0 {
		goto bj
	}
	h = 0
d:
	m.G0 = g + 32
	if co == 0 {
		goto bk
	}
	aB = base.I32_trunc_sat_f64_u(A)
bl:
	cJ = 0
	fW = base.B2i32(h == cJ)
	d6 = float64(0)
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	S = fX + aB
	fY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	switch fY {
	case 0:
		bk = d6
		goto v
	case 1:
		d7 = d6
		goto w
	case 2:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(S))) = fW
	bk = base.F64_add(base.F64_convert_i32_u(aB), float64(2.251799813685248e+15))
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = bk
	goto a
a9:
	if base.F64_gt(A, float64(0)) != 0 {
		goto bo
	}
	cp = 0
bp:
	ar = cp
	goto ba
bo:
	cp = -1
	goto bp
x:
	h = 1
	goto d
y:
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+cH)))
	h = base.B2i32(fV == fT)
	goto d
u:
	aA = 0
	if cE != 1 {
		h = aA
		goto d
	}
	if cD&-129 != 67 {
		h = aA
		goto d
	}
	gF = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_ne(gF, float64(0)) != 0 {
		h = aA
		goto d
	}
	gG = *(*float64)(unsafe.Add(a, uint32(l)))
	cG = base.I32_trunc_sat_f64_u(gG)
	if cG == 0 {
		goto x
	}
	cH = cG
	goto y
bj:
	gE = *(*float64)(unsafe.Add(a, uint32(k)))
	cF = base.I32_trunc_sat_f64_u(gE)
	if cF != 0 {
		cH = cF
		goto y
	}
	goto x
bk:
	if base.F64_gt(A, float64(0)) != 0 {
		goto bq
	}
	cI = 0
br:
	aB = cI
	goto bl
bq:
	cI = -1
	goto br
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	d8 = base.F64_add(d7, base.F64_convert_i32_u(fZ))
	if h == cJ {
		goto bs
	}
	d9 = d8
bt:
	bk = d9
	goto v
bm:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 524287 < uint32(cK) {
		goto bn
	}
	d7 = base.F64_mul(base.F64_convert_i32_u(cK), float64(4.294967296e+09))
	goto w
bs:
	d9 = base.F64_neg(d8)
	goto bt
a8:
	if base.B2i32(bF == 0) != 0 {
		aC = 1
		goto s
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	f0 = Fn10003(m, b+160)
	a = m.M
	aC = base.B2i32(f0 == 0)
	goto s
as:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	eN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eO
	d = ec
	e = ed
	goto at
ao:
	if uint32(H+1) < 2 {
		aF = cL
		goto h
	}
	cO = 2
	cP = H << (uint(cO) % 32)
	cQ = 4
	aD = y + cP + T + cQ
	aE = x + cP + T + cQ
	cR = H + cO
bu:
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cS != cT {
		goto bv
	}
	cU = -4
	cV = cR + -1
	if uint32(cV) < 3 {
		aF = cL
		goto h
	}
	aD = aD + cU
	aE = aE + cU
	cR = cV
	goto bu
ap:
	cN = -1
	goto aq
h:
	cX = aF
	goto ar
bv:
	if uint32(cS) < uint32(cT) {
		goto bw
	}
	cW = 1
bx:
	aF = cW
	goto h
bw:
	cW = -1
	goto bx
au:
	switch l1 + -6 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fi
	q = b + 64
	r = b + 48
	gd = m.G0
	j = gd - 32
	m.G0 = j
	fj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fm
	ds = Fn10151(m, j+16, j)
	a = m.M
	if ds != 2 {
		s = ds
		goto e
	}
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(q)+8)))
	if bU != 2 {
		bV = bU
		goto bA
	}
	gO = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gO))
	bV = 1
bA:
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(r)+8)))
	if bW != 2 {
		bX = bW
		goto bB
	}
	gP = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gP))
	bX = 1
bB:
	dt = base.I32_wrap_i64(bX)
	du = base.I32_wrap_i64(bV)
	if du&-129 != 67 {
		goto z
	}
	if dt != 1 {
		goto z
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_eq(gQ, float64(0)) != 0 {
		goto bC
	}
	s = 0
e:
	m.G0 = j + 32
	if s != 0 {
		goto bD
	}
	eh = float64(1)
bE:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = eh
A:
	dy = base.F64_gt(c, float64(-1)) & base.F64_lt(c, float64(4.294967296e+09))
	if dy != 1 {
		goto bF
	}
	a2 = base.I32_trunc_sat_f64_u(c)
bG:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto bH
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		dB = U
		goto bI
	}
bH:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bJ
	}
	dA = 0
bK:
	dB = dA
bI:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto B
	}
	dD = base.I32_trunc_sat_f64_u(d)
bL:
	if -2 < cY {
		t = cZ
		goto bM
	}
	if base.F64_gt(ee, float64(0)) != 0 {
		goto bN
	}
	dE = 0
bO:
	t = dE
bM:
	f = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto C
	}
	a3 = base.I32_trunc_sat_f64_u(f)
bP:
	a4 = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + dD
	Z = X + dB
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gh == a4 {
		a5 = a4
		goto bQ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a5 = base.B2i32(gi != 0)
bQ:
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gj == 0 {
		a6 = a4
		goto bR
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a6 = base.B2i32(gk != 0)
bR:
	aa = X + a2
	if t != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = t
bT:
	if dy == 0 {
		goto bU
	}
	bg = base.I32_trunc_sat_f64_u(c)
bV:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bh = base.I32_trunc_sat_f64_s(f)
bW:
	ei = float64(0)
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = gr + bg
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	switch gs {
	case 0:
		bl = ei
		goto E
	case 1:
		ej = ei
		goto F
	case 2:
		goto bX
	default:
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bh
	bl = base.F64_add(base.F64_convert_i32_u(bg), float64(2.251799813685248e+15))
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = bl
	goto a
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bZ
	}
	dm = 0
b0:
	dn = dm
	goto aF
ay:
	if V == 0 {
		goto b1
	}
	aH = base.I32_trunc_sat_f64_u(c)
b2:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto b3
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		de = U
		goto b4
	}
b3:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b5
	}
	dd = 0
b6:
	de = dd
b4:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto G
	}
	dg = base.I32_trunc_sat_f64_u(d)
b7:
	f7 = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = W + aH
	dh = W + de
	z = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if uint32(z+2) < 3 {
		goto b8
	}
	aJ = 8
	di = W + dg
	f8 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aK = dh + aJ
	aL = di + aJ
	aM = f7
	aN = aI + aJ
	bN = 0
b9:
	if uint32(f8+2) <= uint32(aM+2) {
		bO = 0
		goto ca
	}
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(aL))))
	bO = eY
ca:
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	bP = eZ - bO + bN
	*(*uint32)(unsafe.Add(a, uint32(aN))) = uint32(bP)
	aO = 4
	dj = aM + 1
	if z != dj {
		aK = aK + aO
		aL = aL + aO
		aM = dj
		aN = aN + aO
		bN = bP >> 32
		goto b9
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = z
	if z == 0 {
		goto H
	}
	aP = z + -1
	aQ = aH + z<<2 + W + 4
cb:
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f9 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aP
	dk = -1
	dl = aP + dk
	if dl != dk {
		aP = dl
		aQ = aQ + -4
		goto cb
	}
H:
	if V != 0 {
		goto aJ
	}
	goto n
I:
	p = 1
	goto c
J:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+c7)))
	p = base.B2i32(f6 == f4)
	goto c
o:
	aG = 0
	if c4 != 1 {
		p = aG
		goto c
	}
	if c3&-129 != 67 {
		p = aG
		goto c
	}
	gL = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_ne(gL, float64(0)) != 0 {
		p = aG
		goto c
	}
	gM = *(*float64)(unsafe.Add(a, uint32(o)))
	c6 = base.I32_trunc_sat_f64_u(gM)
	if c6 == 0 {
		goto I
	}
	c7 = c6
	goto J
ax:
	gK = *(*float64)(unsafe.Add(a, uint32(n)))
	c5 = base.I32_trunc_sat_f64_u(gK)
	if c5 != 0 {
		c7 = c5
		goto J
	}
	goto I
az:
	if base.F64_gt(c, float64(0)) != 0 {
		goto cc
	}
	c8 = 0
cd:
	c9 = c8
	goto aA
cc:
	c8 = -1
	goto cd
aD:
	da = -1
	goto aE
b1:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ce
	}
	dc = 0
cf:
	aH = dc
	goto b2
ce:
	dc = -1
	goto cf
b5:
	dd = -1
	goto b6
G:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cg
	}
	df = 0
ch:
	dg = df
	goto b7
cg:
	df = -1
	goto ch
bZ:
	dm = -1
	goto b0
bz:
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e8
	if 1 < uint64(am+-1) {
		goto ci
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+272))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) != 1 {
		goto i
	}
K:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fe
	goto A
by:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e3
	gN = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_eq(gN, float64(0)) != 0 {
		goto cj
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e5
cj:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e7
	goto A
i:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	goto K
ci:
	if am == 0 {
		goto i
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	gc = Fn10003(m, b+80)
	a = m.M
	if gc != 0 {
		goto K
	}
	goto i
L:
	s = 1
	goto e
M:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+dx)))
	s = base.B2i32(gg == ge)
	goto e
z:
	a1 = 0
	if du != 1 {
		s = a1
		goto e
	}
	if dt&-129 != 67 {
		s = a1
		goto e
	}
	gS = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_ne(gS, float64(0)) != 0 {
		s = a1
		goto e
	}
	gT = *(*float64)(unsafe.Add(a, uint32(r)))
	dw = base.I32_trunc_sat_f64_u(gT)
	if dw == 0 {
		goto L
	}
	dx = dw
	goto M
bC:
	gR = *(*float64)(unsafe.Add(a, uint32(q)))
	dv = base.I32_trunc_sat_f64_u(gR)
	if dv != 0 {
		dx = dv
		goto M
	}
	goto L
bD:
	eh = float64(0)
	goto bE
bF:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ck
	}
	dz = 0
cl:
	a2 = dz
	goto bG
ck:
	dz = -1
	goto cl
bJ:
	dA = -1
	goto bK
B:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cm
	}
	dC = 0
cn:
	dD = dC
	goto bL
cm:
	dC = -1
	goto cn
bN:
	dE = -1
	goto bO
C:
	if base.F64_gt(f, float64(0)) != 0 {
		goto co
	}
	dF = 0
cp:
	a3 = dF
	goto bP
co:
	dF = -1
	goto cp
bS:
	a7 = 8
	ab = 0
	a8 = aa + a7
	a9 = Z + a7
	ba = Y + a7
	ac = a3
	ad = a6
	ae = a5
cq:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(gl) <= uint32(ab) {
		bb = 0
		goto cr
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = gm
cr:
	gn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(gn) <= uint32(ab) {
		bc = 0
		goto cs
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = gp
cs:
	if a5 == 0 {
		af = bb
		dI = ae
		goto ct
	}
	dG = 0
	dH = ae + (bb ^ -1)
	af = dH
	dI = base.B2i32(ae != dG) & base.B2i32(dH == dG)
ct:
	if a6 == 0 {
		ag = bc
		dL = ad
		goto cu
	}
	dJ = 0
	dK = ad + (bc ^ -1)
	ag = dK
	dL = base.B2i32(ad != dJ) & base.B2i32(dK == dJ)
cu:
	switch l1 + -6 {
	case 0:
		goto cv
	case 1:
		goto cw
	default:
	}
	ah = ag ^ af
N:
	if a3 == 0 {
		dO = ah
		dP = ac
		goto cx
	}
	dM = 0
	dN = ac + (ah ^ -1)
	dO = dN
	dP = base.B2i32(ac != dM) & base.B2i32(dN == dM)
cx:
	*(*int32)(unsafe.Add(a, uint32(a8))) = dO
	bd = 4
	dQ = ab + 1
	if t != dQ {
		ab = dQ
		a8 = a8 + bd
		a9 = a9 + bd
		ba = ba + bd
		ac = dP
		ad = dL
		ae = dI
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = t
	be = t + -1
	bf = a2 + t<<2 + X + 4
cy:
	gq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gq != 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = be
	dR = -1
	dS = be + dR
	if dS != dR {
		be = dS
		bf = bf + -4
		goto cy
	}
cz:
	goto bT
cw:
	ah = ag | af
	goto N
cv:
	ah = ag & af
	goto N
bU:
	if base.F64_gt(c, float64(0)) != 0 {
		goto cA
	}
	dT = 0
cB:
	bg = dT
	goto bV
cA:
	dT = -1
	goto cB
D:
	if base.F64_lt(f, float64(0)) != 0 {
		goto cC
	}
	dU = 2147483647
cD:
	if base.F64_ne(f, f) != 0 {
		goto cE
	}
	dV = dU
cF:
	bh = dV
	goto bW
cC:
	dU = -2147483648
	goto cD
cE:
	dV = 0
	goto cF
F:
	gt = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ek = base.F64_add(ej, base.F64_convert_i32_u(gt))
	if bh != 0 {
		goto cG
	}
	el = ek
cH:
	bl = el
	goto E
bX:
	dW = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if 524287 < uint32(dW) {
		goto bY
	}
	ej = base.F64_mul(base.F64_convert_i32_u(dW), float64(4.294967296e+09))
	goto F
cG:
	el = base.F64_neg(ek)
	goto cH
U:
	dX = -1
	goto V
k:
	if base.F64_lt(B, float64(0)) != 0 {
		goto cI
	}
	dY = 2147483647
cJ:
	if base.F64_ne(B, B) != 0 {
		goto cK
	}
	dZ = dY
cL:
	bj = dZ
	goto R
cI:
	dY = -2147483648
	goto cJ
cK:
	dZ = 0
	goto cL
m:
	gx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eo = base.F64_add(en, base.F64_convert_i32_u(gx))
	if bj != 0 {
		goto cM
	}
	ep = eo
cN:
	bm = ep
	goto l
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 524287 < uint32(d0) {
		goto T
	}
	en = base.F64_mul(base.F64_convert_i32_u(d0), float64(4.294967296e+09))
	goto m
cM:
	ep = base.F64_neg(eo)
	goto cN
}
func Fn9093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, am, b, e, p, q, d, r, s, an, ao, t, j, u, v, w int32
	var x, k, y, z, l, ap, aq, ar, as, at, au, av, aw, ax, ay, A int32
	var az, n, aA, aB, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, aL, o int32
	var aM, aN, B, aO, aP, aQ, aR, aS, aT, c int32
	var f, C, D, E, F, G, H, I, aU, aV, J, aW, aX, K, L, N int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, O, P, a6, a7, Q, R, a8, a9 int64
	var ba, bb, bc, bd, S, T, be, bf, U, V, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, i, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, W, bO, bP int64
	var bQ, bR, X, bS, bT, bU, bV, bW, bX, bY, bZ, Y, b0, b1, b2, Z int64
	var b3, b4, b5 int64
	var b6, b7, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al float64
	g = 0
	f = 0
	am = m.G0
	b = am - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = base.I32_wrap_i64(C)
	D = 4294967295
	E = C & D
	F = 7
	b6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = base.I32_trunc_sat_f64_u(b6)
	q = base.B2i32(e == g) | base.B2i32(E == F)&base.B2i32(p == g)
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(G)
	H = G & D
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(b7)
	s = base.B2i32(d == g) | base.B2i32(H == F)&base.B2i32(r == g)
	if s != 0 {
		goto j
	}
	if q == 0 {
		goto k
	}
j:
	c = q & s
a:
	m.G0 = b + 832
	return c
k:
	if e != 2 {
		goto l
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(I+-1) {
		goto m
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l0)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto e
	}
n:
	al = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = al
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	aS = Fn9093(m, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	c = aS
	goto a
l:
	if d != 2 {
		goto p
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(J+-1) {
		goto q
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto f
	}
r:
	ak = float64(1)
s:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ak
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	aQ = Fn9093(m, b+64, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	c = aQ
	goto a
e:
	al = float64(0)
	goto o
m:
	if I == 0 {
		goto e
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	an = Fn10003(m, b+32)
	a = m.M
	if an != 0 {
		goto n
	}
	goto e
p:
	t = -129
	j = d & t
	u = 67
	v = 5
	K = 7
	w = 0
	x = base.B2i32(j != u) & (base.B2i32(v < d) & (base.B2i32(H != K) | base.B2i32(r != w)))
	k = e & t
	y = base.B2i32(k != u) & (base.B2i32(v < e) & (base.B2i32(E != K) | base.B2i32(p != w)))
	if y != 1 {
		goto g
	}
	if x == 0 {
		goto g
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if N != 1 {
		goto t
	}
	if L != 1 {
		goto c
	}
	if base.F64_ne(ae, af) != 0 {
		goto c
	}
d:
	c = 1
	goto a
f:
	ak = float64(0)
	goto s
q:
	if J == 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	ao = Fn10003(m, b+80)
	a = m.M
	if ao != 0 {
		goto r
	}
	goto f
g:
	if y == 0 {
		goto u
	}
	if e != 10 {
		goto v
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	P = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn9293(m, b+800, b+208, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
w:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	at = Fn9093(m, b+176, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	c = at
	goto a
c:
	c = 0
	goto a
t:
	z = base.I32_wrap_i64(L)
	l = base.I32_wrap_i64(N)
	if l&-129 != 67 {
		goto x
	}
	if z&-129 == 67 {
		goto y
	}
x:
	if l != z {
		goto c
	}
	if l != 4 {
		goto z
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	ap = Fn10146(m, b+144, b+128)
	a = m.M
	if ap == 0 {
		goto d
	}
	goto c
y:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	aq = Fn10130(m, b+112, b+96)
	a = m.M
	if aq != 0 {
		goto d
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(ae) == base.I32_trunc_sat_f64_u(af) {
		goto d
	}
	goto c
u:
	if x == 0 {
		goto A
	}
	if d != 10 {
		goto B
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	T = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	Fn9293(m, b+784, b+304, b+288)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
C:
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	ax = Fn9093(m, b+272, b+256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = ax
	goto a
v:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	R = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn9293(m, b+800, b+240, b+224)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto w
	}
b:
	return 0
A:
	A = 67
	if base.B2i32(k == A)&base.B2i32(j == A) != 0 {
		goto D
	}
	if e != d {
		goto E
	}
D:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	az = Fn10154(m, b+368, b+352)
	a = m.M
	c = base.B2i32(az != 0)
	goto a
B:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	V = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	Fn9293(m, b+784, b+336, b+320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto C
E:
	if k != 67 {
		goto F
	}
	n = 0
	switch d + -1 {
	case 0:
		goto G
	default:
		c = n
		goto a
	case 3:
		goto H
	}
F:
	if j != 67 {
		goto I
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	aF = Fn9093(m, b+528, b+512)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	c = aF
	goto a
H:
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	Fn9425(m, b+768, b+496)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	aD = Fn10154(m, b+480, b+464)
	a = m.M
	if aD != 0 {
		c = n
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	aE = Fn10154(m, b+448, b+432)
	a = m.M
	if aE != 0 {
		goto d
	}
	c = n
	goto a
G:
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	Fn9638(m, b+752, b+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	aB = Fn10154(m, b+400, b+384)
	a = m.M
	c = base.B2i32(aB != 0)
	goto a
I:
	if e != 1 {
		goto h
	}
	if d != 4 {
		goto h
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	aH = Fn9093(m, b+560, b+544)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	goto a
h:
	h = 0
	if e != 4 {
		c = h
		goto a
	}
	if d != 1 {
		c = h
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
K:
	W = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(W+-1) {
		goto L
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ah = float64(0)
	o = base.F64_gt(ag, ah) | base.F64_lt(ag, ah) ^ 1
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	Fn8863(m, b+704, b+640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(X+-1) {
		goto M
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aj = float64(0)
	B = base.F64_gt(ai, aj) | base.F64_lt(ai, aj) ^ 1
N:
	if o|B != 0 {
		c = h
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bV
	Fn9065(m, b+688, b+608)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	aP = Fn10154(m, b+592, b+576)
	a = m.M
	c = base.B2i32(aP != 0)
	goto a
J:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bN
	Fn8709(m, b+720, b+672)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto K
L:
	if base.B2i32(W == 0) != 0 {
		o = 1
		goto i
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	aL = Fn10003(m, b+656)
	a = m.M
	o = base.B2i32(aL == 0)
	goto i
M:
	if X == 0 {
		c = h
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	aN = Fn10003(m, b+624)
	a = m.M
	B = base.B2i32(aN == 0)
	goto N
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c1, c, b, q, aU, aV, x, aW, aX, aY, ag, aZ, r, ah, a0, a1 int32
	var a2, a3, a4, ai, y, aj, a5, a6, a7, a8, ak, P, z, a9, ba, bb int32
	var al, am, bc, bd, be, bf, bg, an, Q, bh, bi, c2, bj, R, ao, c3 int32
	var bk, ap, bl, bm, A, bn, bo, S, bp, j, c4, c5, bq, c6, c7, c8 int32
	var br, bs, c9, da, bt, aq, T, db, dc, B, C, dd, bu, U, ar, s int32
	var de, df, dg, dh, di, D, dj, dk, dl, bv, as, at, dm, bw, dn, bx int32
	var do, au, by, av, bz, bA, bB, dp, bC, bD, V, aw, bE, dq, ax, dr int32
	var ds, dt, du, dv, bF, bG, bH, bI, bJ, bK, bL, h, k, f, ay, az int32
	var bM, bN, bO, g, l, W, X, dw, n, t, dx, Y, E, bP, aA, bQ int32
	var dy, dz, bR, bS, aB, bT, dA, aC, F, bU, aD, dB, dC, dD, dE, dF int32
	var dG, dH, bV, bW, dI, i, Z, bX, aE, aF, dJ, dK, dL, dM, dN, dO int32
	var bY, bZ, b0, dP, dQ, d, dR, b1, dS, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, u, dT, dU, G, aa, cb, cc, aG, dV, cd, dW, ce, cf, cg int32
	var ch, aH, H, o, ab, aI, I, ac, aJ, aK, ad, ci, dX, dY, dZ, d0 int32
	var d1, cj, ck, d2, cl, d3, d4, cm, v, J, d5, aL, cn, d6, co, cp int32
	var d7, d8, cq, cr, cs, ae, aM, p, af, ct, aN, aO, d9, ea, eb, ec int32
	var ed, ee, cu, cv, cw, ef, eg, e, eh, cx, ei, cy, cz, ej, ek, el int32
	var aP, aQ, w, aR, em, en, cA, cB, cC, cD, eo, cE, cF, cG, cH, ep int32
	var cI, cJ, cK, cL, cM, cN, K, cO, cP, cQ, eq int32
	var er, es, cR, L, et, eu, cS, cT, ev, ew, ex, ey, N, cU, ez, eA int64
	var eB, eC, aS, cV, cW, eD, eE, eF, eG, O, cX, eH, eI, eJ, cY, eK int64
	var eL, eM, eN, eO int64
	var eP, eQ, eR, aT, eS, eT, eU, cZ, eV, eW, eX, c0, eY, eZ, e0 float64
	_, _, _ = c9, dk, dt
	c1 = m.G0
	c = c1 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	q = b + l3
	aU = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if aU != 0 {
		j = aU
		goto w
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = es
	aV = c + 96
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = x + l3
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	if aX != 0 {
		bp = aX
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aY == 5 {
		S = 0
		goto k
	}
	eP = *(*float64)(unsafe.Add(a, uint32(aV)))
	ag = base.I32_trunc_sat_f64_u(eP)
	aZ = 2147483647
	if uint32(ag) < uint32(aZ) {
		goto y
	}
	r = aZ
z:
	ah = *(*int32)(unsafe.Add(a, uint32(x+ag)))
	if aY != 67 {
		goto A
	}
	a0 = 1
	a1 = ah << (uint(a0) % 32)
	if a0 <= a1 {
		goto B
	}
	A = 374761393
g:
	bn = (int32(uint32(A)>>15) ^ A) * -2048144777
	bo = (int32(uint32(bn)>>13) ^ bn) * -1028477379
	S = int32(uint32(bo)>>16) ^ bo
k:
	*(*int32)(unsafe.Add(a, uint32(aW)+64)) = S
	bp = S
x:
	j = bp
w:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch c4 + -6 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
b:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eO
	Fn8772(m, l0, c+16, c, j, l3)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto l
	}
a:
	m.G0 = c + 128
	return
y:
	r = ag
	goto z
A:
	an = r + ah
	if ah < 4 {
		R = r
		ao = 374761393
		goto E
	}
	Q = r
	bh = 374761393
F:
	bi = Q + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(x+4+Q)))
	bj = base.I32_rotl(c2*-1028477379+bh, int32(17)) * 668265263
	if Q+8 <= an {
		Q = bi
		bh = bj
		goto F
	}
	R = bi
	ao = bj
E:
	if an == R {
		ap = ao
		goto G
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x+R)+4))
	bk = -1
	ap = base.I32_rotl(c3&int32(int64(bk<<(uint((an-R)<<3)%32))^int64(bk))*-1028477379+ao, int32(17)) * 668265263
G:
	bl = (int32(uint32(ap)>>15) ^ ap) * -2048144777
	bm = (int32(uint32(bl)>>13) ^ bl) * -1028477379
	S = int32(uint32(bm)>>16) ^ bm
	goto k
B:
	a2 = r + a1
	a3 = 0
	a4 = a3
	ai = a3
	y = r + 2
	aj = 374761393
H:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(x+y+2))))
	a6 = int32(int64(a5&255<<(uint(ai)%32)) | int64(a4))
	a7 = ai + 8
	if a7 != 32 {
		ak = a6
		P = a7
		z = aj
		goto I
	}
	a8 = 0
	ak = a8
	P = a8
	z = base.I32_rotl(a6*-1028477379+aj, int32(17)) * 668265263
I:
	a9 = int32(uint32(a5) >> 8)
	if a9 == 0 {
		al = ak
		am = P
		goto J
	}
	ba = int32(int64(a9<<(uint(P)%32)) | int64(ak))
	bb = P + 8
	if bb == 32 {
		goto K
	}
	al = ba
	am = bb
J:
	if a2 <= y {
		goto L
	}
	be = al
	bf = am
	bg = z
M:
	a4 = be
	ai = bf
	y = y + 2
	aj = bg
	goto H
L:
	if am == 0 {
		A = z
		goto g
	}
	A = base.I32_rotl(al*-1028477379+z, int32(17)) * 668265263
	goto g
K:
	bc = base.I32_rotl(ba*-1028477379+z, int32(17)) * 668265263
	bd = 0
	if y < a2 {
		be = bd
		bf = bd
		bg = bc
		goto M
	}
	A = bc
	goto g
m:
	if h == 0 {
		goto b
	}
	k = b + h
	f = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if f == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bK != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(q+f<<2&28)))
	if int32(uint32(az)>>16) != f {
		goto n
	}
	bM = b + ay
	bN = az & 65535
	bO = bN << 3
	et = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eT = *(*float64)(unsafe.Add(a, uint32(bM+bO+az&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eT
	goto a
D:
	eS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = base.I32_trunc_sat_f64_u(eS)
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto N
	}
	bJ = bI
O:
	bK = 1
	bL = 0
	h = bJ
	goto m
C:
	c5 = 0
	bq = *(*int32)(unsafe.Add(a, _consts[62]))
	if bq == c5 {
		goto b
	}
	c6 = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if c7&64 == c6 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+bq)))
	if c8 == 0 {
		goto b
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, _consts[64]))
	if br != 0 {
		bx = br
		goto P
	}
	bs = c + 112
	c9 = 0
	da = m.G0
	bt = 16
	aq = da - bt
	m.G0 = aq
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	db = *(*int32)(unsafe.Add(a, _consts[62]))
	dc = *(*int32)(unsafe.Add(a, uint32(T+db)))
	B = bt
Q:
	if B*3 < dc<<3+8 {
		B = B << 1
		goto Q
	}
	C = B << 2
	if uint32(C) < 8193 {
		goto R
	}
	dd = Fn10019(m, C, 0)
	a = m.M
	D = dd
h:
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = D
	if C == dj {
		goto S
	}
	base.MemoryFill(m, T+D, int32(0), C)
S:
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = B
	dl = *(*int32)(unsafe.Add(a, _consts[62]))
	bv = *(*int32)(unsafe.Add(a, uint32(T+dl)))
	if bv < 1 {
		goto T
	}
	as = 0
	at = 8
U:
	dm = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9038(m, aq, at+dm, as)
	a = m.M
	bw = as + 1
	if bv != bw {
		as = bw
		at = at + 16
		goto U
	}
T:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(bs))) = cR
	m.G0 = aq + 16
	dn = *(*int32)(unsafe.Add(a, _consts[64]))
	bx = dn
P:
	do = *(*int32)(unsafe.Add(a, _consts[65]))
	au = base.I32_trunc_sat_f64_u(eQ)
	by = 2147483647
	if uint32(au) < uint32(by) {
		goto V
	}
	av = by
W:
	bz = (int32(uint32(av)>>16) ^ av) * 2146121005
	bA = (do + -1) & (int32(uint32(bz)>>15) ^ bz ^ 6)
	bB = *(*int32)(unsafe.Add(a, uint32(b+bx+bA<<2)))
	if bB == 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, _consts[62]))
	bC = bB
	bD = bA
	V = dp
X:
	aw = b + V + bC<<4
	L = *(*int64)(unsafe.Add(a, uint32(aw+-8)))
	if 18444492273895866367 < uint64(L) {
		goto Y
	}
	aT = base.F64_reinterpret_i64(L)
	ax = V
o:
	if base.I32_trunc_sat_f64_u(aT) != au {
		goto p
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	if dr&255 != 6 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	bK = 0
	bL = 65536
	h = ds
	goto m
R:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>3))+uint32(_consts[66]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[28]))))
	ar = bu * 12
	s = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30])))
	if uint32(de) <= uint32(s) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29]))) = s + U
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[31]))
	dh = 254
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(s)>>4)))) = uint8(dh)
	if U == df {
		D = s
		goto h
	}
	base.MemoryFill(m, T+s, int32(0), U)
	D = s
	goto h
Z:
	di = Fn10019(m, U, 0)
	a = m.M
	D = di
	goto h
V:
	av = au
	goto W
Y:
	if L&4398046511104 != 0 {
		bE = c + 112
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dq = *(*int32)(unsafe.Add(a, _consts[62]))
		eR = *(*float64)(unsafe.Add(a, uint32(c)+112))
		aT = eR
		ax = dq
		goto o
	}
	aT = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ax = V
	goto o
p:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[64]))
	dv = *(*int32)(unsafe.Add(a, _consts[65]))
	bF = (dv + -1) & (bD + 1)
	bG = *(*int32)(unsafe.Add(a, uint32(b+du+bF<<2)))
	if bG != 0 {
		bC = bG
		bD = bF
		V = ax
		goto X
	}
	goto b
N:
	bJ = bH
	goto O
n:
	g = bL | f
	l = l3 + 32
	W = l
aa:
	X = b + W
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if dw == g {
		goto ab
	}
	if !(l3+48 <= W) {
		W = W + 16
		goto aa
	}
c:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if b5 == b4 {
		goto e
	}
	b6 = 15
	b7 = g<<(uint(b6)%32) ^ j
	b8 = (int32(uint32(b7)>>(uint(b6)%32)) ^ b7) * -2048144777
	b9 = (int32(uint32(b8)>>13) ^ b8) * -1028477379
	ca = b5 + (int32(uint32(b9)>>16)^b9)&4095*20
	u = b + ca
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if dT != g {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dU != base.I32_trunc_sat_f64_u(eW) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if G != -3 {
		goto ac
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(q+f<<2&28))) = aa | f<<16
	cb = b + ay
	cc = aa << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(aa+cb+cc&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	eX = *(*float64)(unsafe.Add(a, uint32(cb+cc+aa&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eX
	goto a
ab:
	n = *(*int32)(unsafe.Add(a, uint32(X+4)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dx = base.B2i32(n == t)
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	E = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if E < 65536 {
		goto i
	}
	if Y != -1 {
		goto i
	}
	bP = 0
	if dx|base.B2i32(t == bP) == bP {
		goto i
	}
	aA = E & 65535
	bQ = b + n
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bQ)+6)))
	if int32(uint32(E)>>16) != dy {
		bT = aA
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = b + dz
	bS = aA << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(bR+aA+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	eU = *(*float64)(unsafe.Add(a, uint32(bR+bS+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eU
	goto a
r:
	Z = b + n
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if bX != 0 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aF = i * 20
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aE+aF+16))))
	if dJ&1 == 0 {
		goto ae
	}
	bY = aE
	bZ = aF + 8
af:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	b0 = *(*int32)(unsafe.Add(a, uint32(b+bZ+bY)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(b0)
	if b0 != 0 {
		goto ag
	}
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto a
s:
	dI = *(*int32)(unsafe.Add(a, uint32(bV+bW*F)))
	if dI != j {
		goto c
	}
	i = F
	goto r
ah:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32(dF) <= uint32(F) {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, _consts[68]))
	dH = *(*int32)(unsafe.Add(a, uint32(b+dG+aC&65535*24)+8))
	bV = b + dH + 8
	bW = 12
	goto s
ai:
	dD = *(*int32)(unsafe.Add(a, _consts[69]))
	if Y != dD {
		goto c
	}
	if t == 0 {
		goto aj
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b+t)+4)))
	if dE&16 == 0 {
		goto c
	}
aj:
	if n != 0 {
		i = aB
		goto r
	}
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	goto a
t:
	aD = b + bU
	if aC&65535 != 0 {
		goto ah
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dB <= F {
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bV = b + dC
	bW = 20
	goto s
q:
	if n == t {
		goto ak
	}
	if t != 0 {
		goto c
	}
ak:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(b+n)+6)))
	aC = dA
	F = bT
	bU = n
	goto t
i:
	aB = E & 65535
	if -1 < Y {
		goto ai
	}
	if Y == -2 {
		aC = f
		F = aB
		bU = h
		goto t
	}
	bT = aB
	goto q
al:
	dS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	b2 = b + dS
	b3 = i << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(b2+i+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eV = *(*float64)(unsafe.Add(a, uint32(b2+b3+i&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eV
	goto a
ae:
	dQ = m.G0
	d = dQ - 48
	m.G0 = d
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = dR + (aE + aF)
	cZ = *(*float64)(unsafe.Add(a, uint32(b1)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(b1)+17)))
	if N != 58 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = N
	cU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(d))) = cU
	Fn10127(m, d+32, d)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eA
an:
	m.G0 = d + 48
	goto a
ad:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[68]))
	dM = *(*int32)(unsafe.Add(a, uint32(b+dL+bX*24)+8))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b+dM+i*12+16))))
	if dN&1 == dK {
		goto al
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bY = dO
	bZ = i<<3 + i&65528 + 8
	goto af
ag:
	ev = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ey
	Fn9881(m, l0, c+80, c+64)
	a = m.M
	dP = m.ExcPending
	if dP == 0 {
		goto a
	}
l:
	return
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = cZ
	goto an
e:
	ej = *(*int32)(unsafe.Add(a, _consts[68]))
	ek = *(*int32)(unsafe.Add(a, uint32(b+ej+f*24)+8))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aP = b4
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(q+aP)))
	if aQ == 0 {
		goto f
	}
	w = aQ & 65535
	if uint32(el) <= uint32(w) {
		goto f
	}
	aR = b + ek + 8 + w*12
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	if em != j {
		goto f
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if en&1 != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cA != base.I32_trunc_sat_f64_u(eZ) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q+f<<2&28))) = w | f<<16
	cB = c + 112
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[67]))
	if cD == cC {
		goto aq
	}
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = cD
	cJ = eo
ar:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(cB))) = cY
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = cY
	cK = 15
	cL = j ^ g<<(uint(cK)%32)
	cM = (int32(uint32(cL)>>(uint(cK)%32)) ^ cL) * -2048144777
	cN = (int32(uint32(cM)>>13) ^ cM) * -1028477379
	K = cJ + cI + (int32(uint32(cN)>>16)^cN)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(K))) = g
ap:
	cO = b + ay
	cP = w << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(cO+w+cP&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e0 = *(*float64)(unsafe.Add(a, uint32(cO+cP+aQ&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e0
	goto a
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aG != 0 {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, _consts[69]))
	if G != dV {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b+cd)+4)))
	ce = 0
	if (int32(uint32(dW)>>4)|base.B2i32(cd == ce))&1 == ce {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if cf != 0 {
		goto as
	}
	cg = l
at:
	if cf != g {
		goto au
	}
	ch = l
av:
	aH = b + ch
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = G
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto a
j:
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(o+h)+8))
	aI = o + ca
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if -1 < aJ {
		goto aw
	}
	if aJ == -2 {
		aK = h
		goto u
	}
	if ac != ab {
		goto ax
	}
	aK = ac
u:
	ad = o + aK
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if ci != 0 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dX <= I {
		v = H
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cj = o + dY
	ck = 20
az:
	d2 = *(*int32)(unsafe.Add(a, uint32(cj+ck*I)))
	if d2 == j {
		goto aA
	}
	cl = 0
aB:
	J = cl
aC:
	if J == 0 {
		goto e
	}
	if G != -2 {
		goto aD
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[68]))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aL != 0 {
		goto aE
	}
	cn = k + 12
aF:
	d6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = J + -1
	if aL != 0 {
		goto aG
	}
	cp = 20
aH:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+co*cp+16))))
	if d7&1 != 0 {
		aM = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q+f<<2&28))) = co | f<<16
	aM = h
v:
	if J != -1 {
		goto aI
	}
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
	goto a
as:
	cg = l3 + 48
	goto at
au:
	ch = cg
	goto av
d:
	J = v
	goto aC
aw:
	d3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if aJ != d3 {
		v = H
		goto d
	}
	if ab == 0 {
		goto aJ
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ab)+4)))
	if d4&16 == 0 {
		v = H
		goto d
	}
aJ:
	if ac != 0 {
		goto aK
	}
	cm = -1
aL:
	v = cm
	goto d
ax:
	if ab != 0 {
		v = H
		goto d
	}
	aK = ac
	goto u
ay:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if uint32(dZ) <= uint32(I) {
		v = H
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[68]))
	d1 = *(*int32)(unsafe.Add(a, uint32(o+d0+ci*24)+8))
	cj = o + d1 + 8
	ck = 12
	goto az
aA:
	cl = I + 1
	goto aB
aK:
	cm = I + 1
	goto aL
aD:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if cq != 0 {
		goto aM
	}
	cr = l
aN:
	if cq != g {
		goto aO
	}
	cs = l
aP:
	ae = b + cs
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	aM = aG
	goto v
aE:
	cn = b + d5 + aL*24 + 8
	goto aF
aG:
	cp = 12
	goto aH
aM:
	cr = l3 + 48
	goto aN
aO:
	cs = cr
	goto aP
aI:
	p = J + -1
	af = b + aM
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	if ct != 0 {
		goto aQ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aO = p * 20
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aN+aO+16))))
	if d9&1 == 0 {
		goto aR
	}
	cu = aO + 8
	cv = aN
aS:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cw = *(*int32)(unsafe.Add(a, uint32(b+cu+cv)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cw)
	if cw != 0 {
		goto aT
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int64)(unsafe.Add(a, uint32(l0))) = cW
	goto a
aU:
	ei = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cy = b + ei
	cz = p << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cy+p+cz&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eY = *(*float64)(unsafe.Add(a, uint32(cy+cz+p&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eY
	goto a
aR:
	eg = m.G0
	e = eg - 48
	m.G0 = e
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = eh + (aN + aO)
	c0 = *(*float64)(unsafe.Add(a, uint32(cx)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+17)))
	if O != 58 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = O
	cX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cX
	*(*int64)(unsafe.Add(a, uint32(e))) = cX
	Fn10127(m, e+32, e)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aW:
	m.G0 = e + 48
	goto a
aQ:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[68]))
	ec = *(*int32)(unsafe.Add(a, uint32(b+eb+ct*24)+8))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b+ec+p*12+16))))
	if ed&1 == ea {
		goto aU
	}
	ee = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cu = p<<3 + p&-8 + 8
	cv = ee
	goto aS
aT:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eG
	Fn9881(m, l0, c+48, c+32)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto l
	}
	goto a
aV:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c0
	goto aW
f:
	cQ = aP + 4
	if cQ != 32 {
		aP = cQ
		goto ao
	}
	goto b
aq:
	cE = 0
	cF = 81920
	cG = Fn10019(m, cF, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[67])) = cG
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cG+cH, cE, cF)
	ep = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = ep
	cJ = cH
	goto ar
}
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bd, be, b, n, bf, bg, Z, bh, bi, C, aa, bj, bk, ab, ac, ad int32
	var ae, bl, af, o, bm, p, q, ag, i, ah, ai, j, D, bn, E, F int32
	var bo, aj, ak, bp, bq, G, al, br, am, an, ao, ap, r, aq, ar, bs int32
	var as, at, H, s, bt, bu, bv, bw, t, au, av, I, J, aw, bx, ax int32
	var by, bz, K, ay, bA, az, aA, d, aB, bB, e, k, bC, bD, bE, L int32
	var bF, aC, N, u, bG, bH, aD, bI, bJ, bK, bL, aE, aF, O, v, bM int32
	var bN, bO, aG, bP, f, l, bQ, bR, bS, P, bT, aH, Q, w, bU, bV int32
	var aI, bW, bX, bY, bZ, x, b0, b1, R, aJ, b2 int32
	var S, y, b3, T, U, aK, g, aL, b4, z, aM, b5, b6, aN, b7, b8 int64
	var b9, V, aO, ca, cb, aP, aQ, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, W, co, cp, cq, aR, cr, cs, aS, aT, ct, cu, cv, cw int64
	var cx, cy, cz, cA, aU, cB, cC, aV, aW, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, aX, cL, cM, cN, cO, aY, cP, cQ, aZ, cR, cS, a0, a1, cT, cU int64
	var cV, cW, cX, cY int64
	var cZ, c0, c1, c2, X, a2, a3, c3, c4, c5, c6, Y, A, c7, B, c float64
	var a4, h, a5, a6, c8, c9, da, a7, a8, a9, db, dc, ba, bb, bc, dd float64
	var de float64
	_, _, _, _, _, _ = bD, bI, bL, bR, bW, bZ
	bd = 0
	S = 0
	be = m.G0
	b = be - 576
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	bf = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(cZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bf)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	bg = Fn10148(m, b+432, b+416)
	a = m.M
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if bg != 1 {
		goto C
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if T != 0 {
		goto k
	}
	if U&4294967295 != 5 {
		goto k
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	g = *(*int64)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(c0))))
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
l:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b4
	if base.I32_wrap_i64(aL) != 0 {
		goto m
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(c1) != 0 {
		goto m
	}
	V = 195
	X = float64(5000)
E:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aO+-1) {
		goto F
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
g:
	m.G0 = b + 576
	return
o:
	if uint32(d) < 8193 {
		goto G
	}
	aB = 67
	bB = m.G0
	e = bB - 32
	m.G0 = e
	k = d
p:
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	if bC != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto p
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto I
	}
	az = 2147483647
J:
	if base.F64_ne(h, h) != 0 {
		goto K
	}
	aA = az
L:
	d = aA
	goto o
r:
	an = b + 560
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = ao + am
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = r << 1
	ar = aq + 6
	if uint32(ar) < 8193 {
		goto M
	}
	bs = Fn10019(m, ar, 67)
	a = m.M
	t = bs
s:
	au = ao + t
	*(*int32)(unsafe.Add(a, uint32(au))) = r
	if r == 0 {
		goto N
	}
	av = 4
	I = au + av
	J = ap + av
	aw = r
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bx)
	ax = aw + -1
	if ax != 0 {
		I = I + 2
		J = J + 1
		aw = ax
		goto O
	}
N:
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(t)
	da = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a7 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(da))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aU+-1) {
		goto P
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto t
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = a7
	goto g
u:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aR+-1) {
		goto Q
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto v
	}
d:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	goto g
C:
	if T != 0 {
		am = bd
		goto r
	}
	goto u
k:
	if U&4294967167 != 67 {
		goto R
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = U
	Y = c5
S:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = Y
	if T == 0 {
		goto u
	}
	ab = base.I32_trunc_sat_f64_u(Y)
	if base.I32_wrap_i64(W) == 195 {
		am = ab
		goto r
	}
	ac = n + ab
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		ak = ad
		goto T
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cp
	ae = b + 384
	A = float64(0)
	bl = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(ae)))
	o = af + base.I32_trunc_sat_f64_u(c7)
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(af+(bm-p)+-4)))
	if q < bl {
		c = A
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < ag {
		F = ag
		goto w
	}
	cq = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	i = base.I32_wrap_i64(cq)
	if 83 <= i {
		goto U
	}
	j = 1
h:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < D {
		goto V
	}
	if q < p {
		c = A
		goto f
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(j)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto x
	}
	E = base.I32_trunc_sat_f64_s(B)
W:
	if E < 0 {
		c = A
		goto f
	}
	F = E
w:
	c = base.F64_convert_i32_u(F)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aj = base.I32_trunc_sat_f64_s(c)
X:
	ak = aj
T:
	a4 = base.F64_convert_i32_s(ak)
	h = base.F64_add(base.F64_add(a4, a4), float64(4))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	d = base.I32_trunc_sat_f64_s(h)
	goto o
D:
	if g&4398046511104 != 0 {
		Z = b + 528
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
m:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	aM = 4662237165026017280
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	Fn9234(m, b+544, b+128, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	aN = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	Fn9234(m, b+448, b+96, b+80)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	V = b9
	X = c2
	goto E
n:
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c3) == 87880 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = X
	aP = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9303(m, b+560, b+48, b+32, 132808088)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if C&-129 == 67 {
		goto b
	}
	if C < 6 {
		goto b
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aa = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c4) != aa) == aa {
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn9306(m, b+528, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
F:
	if aO == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	bh = Fn10003(m, b+64)
	a = m.M
	if bh == 0 {
		goto b
	}
	goto n
a:
	return
R:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ci&4294967167 != 67 {
		goto Y
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
Z:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	W = cn
	Y = c6
	goto S
Y:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cm
	Fn9072(m, b+560, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto Z
U:
	if !(85 <= uint32(i)) {
		j = 2
		goto h
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto h
	}
	if i == 90 {
		goto aa
	}
	ah = 8
ab:
	if i == 89 {
		goto ac
	}
	ai = ah
ad:
	j = ai
	goto h
aa:
	ah = 4
	goto ab
ac:
	ai = 2
	goto ad
x:
	bn = Fn10005(m, B)
	a = m.M
	E = bn
	goto W
V:
	if D*j+p <= q {
		F = D
		goto w
	}
	c = A
	goto f
y:
	bo = Fn10005(m, c)
	a = m.M
	aj = bo
	goto X
v:
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c8) == 87880 {
		goto d
	}
	aS = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn9303(m, b+560, b+192, b+176, 132808088)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if G&-129 == 67 {
		goto d
	}
	if G < 6 {
		goto d
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	al = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c9) != al) == al {
		goto d
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	Fn9306(m, b+528, b+160, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
Q:
	if aR == 0 {
		goto d
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cs
	bp = Fn10003(m, b+208)
	a = m.M
	if bp == 0 {
		goto d
	}
	goto v
M:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+13)>>3))+uint32(_consts[66]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[28]))))
	H = as * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	bt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	if !(uint32(bt) <= uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29]))) = s + at
		bu = *(*int32)(unsafe.Add(a, _consts[31]))
		bv = 67
		*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(s)>>4)))) = uint8(bv)
		t = s
		goto s
	}
	bw = Fn10019(m, at, 67)
	a = m.M
	t = bw
	goto s
t:
	db = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(db) == 87880 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a7
	aV = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	Fn9303(m, b+560, b+272, b+256, 132808088)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if K&-129 == 67 {
		goto c
	}
	if K < 6 {
		goto c
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ay = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dc) != ay) == ay {
		goto c
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cI
	Fn9306(m, b+528, b+240, b+224)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
P:
	if aU == 0 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	by = Fn10003(m, b+288)
	a = m.M
	if by == 0 {
		goto c
	}
	goto t
I:
	az = -2147483648
	goto J
K:
	aA = 0
	goto L
i:
	if d == 0 {
		goto ae
	}
	base.MemoryCopy(m, n+x, ac, d)
ae:
	ba = base.F64_convert_i32_u(x)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aZ+-1) {
		goto af
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	goto g
G:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[66]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[28]))))
	O = aE * 12
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	if uint32(bM) <= uint32(v) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29]))) = v + aF
	bN = *(*int32)(unsafe.Add(a, _consts[31]))
	bO = 67
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(v)>>4)))) = uint8(bO)
	x = v
	goto i
ah:
	x = aD
	goto i
ai:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	cM = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(cM) >> 20)
	bK = *(*int32)(unsafe.Add(a, _consts[56]))
	bL = Fn9991(m, bK, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = e + 32
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29]))) = u + aC
	bH = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(u)>>4)))) = uint8(aB)
	aD = u
	goto z
H:
	bD = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[72]))
	cK = *(*int64)(unsafe.Add(a, _consts[73]))
	aX = cJ + cK
	cL = Fn10050(m)
	a = m.M
	if aX < cL {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, aX)
	a = m.M
ak:
	if !(uint32(k) < 8193) {
		bE = Fn10052(m, k, aB)
		a = m.M
		aD = bE
		goto z
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[66]))))
	bF = Fn10048(m, L)
	a = m.M
	if bF == 0 {
		goto ai
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[28]))))
	N = L * 12
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	bG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	if uint32(bG) <= uint32(u) {
		k = aC
		goto p
	}
	goto aj
ag:
	aG = 67
	bP = m.G0
	f = bP - 32
	m.G0 = f
	l = aF
A:
	bQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if bQ != 0 {
		goto al
	}
	Fn10023(m)
	a = m.M
	goto A
am:
	x = aI
	goto i
an:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	cQ = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cQ) >> 20)
	bY = *(*int32)(unsafe.Add(a, _consts[56]))
	bZ = Fn9991(m, bY, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = f + 32
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29]))) = w + aH
	bV = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(w)>>4)))) = uint8(aG)
	aI = w
	goto B
al:
	bR = 0
	cN = *(*int64)(unsafe.Add(a, _consts[72]))
	cO = *(*int64)(unsafe.Add(a, _consts[73]))
	aY = cN + cO
	cP = Fn10050(m)
	a = m.M
	if aY < cP {
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn10051(m, aY)
	a = m.M
ap:
	if !(uint32(l) < 8193) {
		bS = Fn10052(m, l, aG)
		a = m.M
		aI = bS
		goto B
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[66]))))
	bT = Fn10048(m, P)
	a = m.M
	if bT == 0 {
		goto an
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[28]))))
	Q = P * 12
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[30])))
	if uint32(bU) <= uint32(w) {
		l = aH
		goto A
	}
	goto ao
j:
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dd) == 87880 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ba
	a0 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	Fn9303(m, b+560, b+352, b+336, 132808088)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if R&-129 == 67 {
		goto e
	}
	if R < 6 {
		goto e
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aJ = 0
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(de) != aJ) == aJ {
		goto e
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cY
	Fn9306(m, b+528, b+320, b+304)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto e
af:
	if aZ == 0 {
		goto e
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cS
	b0 = Fn10003(m, b+368)
	a = m.M
	if b0 == 0 {
		goto e
	}
	goto j
	goto j
}
func Fn9265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, P, aO, aP, g, aQ, aR, D, E, aS, r, F, aT, c, G, H float64
	var aU, s, Q, aV, I, aW, d, aX, aY, aZ, R float64
	var v, S, w, T, U, a0, a1, x, V, J, j, W, a2, a3, a4, a5 int64
	var k, t, X, a6, a7, a8, K, l, Y, a9, ba, bb, bc, n, bd, be int64
	var o, Z, bf, bg, bh, aa, bi, bj, bk, bl, ab, ac, u, ad, bm, ae int64
	var af int64
	var bn, b, y, bo, ag, ah, ai, aj, bp, bq, br, ak, bs, bt, al, am int32
	var an, f, ao, bu, bv, ap, bw, bx, by, bz, bA, bB, bC, bD, bE, aq int32
	var ar, e, p, as, q, at, h, bF, bG, au, bH, z, bI, bJ, bK, av int32
	var bL, aw, ax, L, ay, N, az, i, A, aA, bM, bN, aB, bO, bP, O int32
	var bQ, bR, bS, aC, bT, aD, aE, B, bU, bV, aF, aG, bW, bX, bY, aH int32
	var aI, aJ, aK, bZ, aL, b0, aM, aN, b1 int32
	_, _, _ = bo, bB, bZ
	C = float64(0)
	v = 0
	bn = m.G0
	b = bn - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[74])) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = base.B2i32(y == 67)
	if y == 67 {
		goto q
	}
	P = C
r:
	*(*float64)(unsafe.Add(a, _consts[75])) = P
	if y == 67 {
		goto s
	}
	ag = 195
t:
	*(*int32)(unsafe.Add(a, _consts[76])) = ag
	if y == 67 {
		goto u
	}
	S = 195
v:
	*(*int64)(unsafe.Add(a, _consts[77])) = S
	aO = *(*float64)(unsafe.Add(a, uint32(l0)))
	ah = base.I32_trunc_sat_f64_u(aO)
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(ah)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aP = *(*float64)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	ai = Fn10151(m, b+240, b+224)
	a = m.M
	if ai != 2 {
		ak = ai
		goto w
	}
	if U == 2 {
		goto h
	}
	if U&4294967167 != 67 {
		goto h
	}
	aj = base.I32_trunc_sat_f64_u(aP)
	if aj == 0 {
		g = C
		goto i
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+aj)))
	ak = base.B2i32(br == bp)
w:
	if ak != 0 {
		g = C
		goto i
	}
h:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+ah)))
	g = base.F64_convert_i32_s(bt)
i:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto j
	}
	an = base.I32_trunc_sat_f64_s(g)
x:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = an
	*(*int32)(unsafe.Add(a, _consts[80])) = l1
	*(*int32)(unsafe.Add(a, _consts[81])) = f
	*(*int32)(unsafe.Add(a, _consts[82])) = f
	*(*int32)(unsafe.Add(a, _consts[83])) = f
	*(*int32)(unsafe.Add(a, _consts[84])) = f
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	ao = 8
	bu = Fn10106(m, f, ao)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, _consts[86])) = x
	*(*float64)(unsafe.Add(a, _consts[87])) = base.F64_convert_i32_u(bu)
	bv = Fn10106(m, f, ao)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[88])) = x
	*(*float64)(unsafe.Add(a, _consts[89])) = base.F64_convert_i32_u(bv)
	ap = 4
	bw = Fn10106(m, f, ap)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[90])) = x
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(bw)
	bx = Fn10106(m, f, ap)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[92])) = x
	*(*float64)(unsafe.Add(a, _consts[93])) = base.F64_convert_i32_u(bx)
	Fn9266(m, b+416)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn8844(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[81]))
	bD = *(*int32)(unsafe.Add(a, _consts[79]))
	if bC < bD {
		goto y
	}
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	bE = 0
	aQ = *(*float64)(unsafe.Add(a, _consts[91]))
	aq = base.I32_trunc_sat_f64_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aq)
	aR = *(*float64)(unsafe.Add(a, _consts[87]))
	ar = base.I32_trunc_sat_f64_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ar)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = e + aq
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if as == bE {
		goto z
	}
	q = e + ar
	at = as
	D = float64(0)
	h = 0
A:
	if base.F64_ne(D, base.F64_convert_i32_u(h)) != 0 {
		goto B
	}
	E = float64(0)
	J = 0
	if uint32(at) <= uint32(h) {
		r = E
		k = J
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bF) <= uint32(h) {
		r = E
		k = J
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bG+h<<3)))
	if j == 0 {
		r = E
		k = J
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto C
	}
	r = base.F64_reinterpret_i64(j)
	k = 1
b:
	z = h | 1
	if h == 2147483646 {
		goto D
	}
	F = float64(0)
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bI) <= uint32(z) {
		c = F
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bJ) <= uint32(z) {
		c = F
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+bK+z<<3)))
	if t == 0 {
		c = F
		goto c
	}
	if 18444492273895866367 < uint64(t) {
		goto E
	}
	c = base.F64_reinterpret_i64(t)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	L = base.I32_trunc_sat_f64_s(c)
F:
	ay = 0
	N = Fn10106(m, ay, 2)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == ay {
		goto G
	}
	i = 0
	G = float64(0)
	A = e
	aA = az
H:
	if i == 2147483647 {
		goto l
	}
	if base.F64_ne(G, base.F64_convert_i32_u(i)) != 0 {
		goto l
	}
	H = float64(0)
	K = 0
	if uint32(aA) <= uint32(i) {
		s = H
		n = K
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bM) <= uint32(i) {
		s = H
		n = K
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(A+bN)))
	if l == 0 {
		s = H
		n = K
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	s = base.F64_reinterpret_i64(l)
	n = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bP = Fn10130(m, b+112, b+96)
	a = m.M
	if bP == 0 {
		goto J
	}
	O = i + 1
	if i == 2147483646 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bQ) <= uint32(O) {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bR) <= uint32(O) {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	o = *(*int64)(unsafe.Add(a, uint32(A+bS+8)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
g:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
M:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn10120(m, b+416, N, b+48)
	a = m.M
J:
	aD = i + 3
	Q = base.F64_convert_i32_u(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(Q, base.F64_convert_i32_u(aE)) != 0 {
		i = aD
		G = Q
		A = A + 24
		aA = aE
		goto H
	}
G:
	B = e + N
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	switch bU {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	bZ = 0
	aY = *(*float64)(unsafe.Add(a, _consts[94]))
	aZ = *(*float64)(unsafe.Add(a, _consts[93]))
	aL = base.I32_trunc_sat_f64_u(aZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(e+aL)))
	*(*int32)(unsafe.Add(a, uint32(e+L*24+base.I32_trunc_sat_f64_u(aY))+4)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(N)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	Fn10120(m, b+416, aL, b+16)
	a = m.M
P:
	aM = h + 2
	R = base.F64_convert_i32_u(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(R, base.F64_convert_i32_u(aN)) != 0 {
		at = aN
		D = R
		h = aM
		goto A
	}
z:
	m.G0 = b + 432
	return bz
q:
	P = float64(1)
	goto r
s:
	ag = 67
	goto t
u:
	S = 67
	goto v
j:
	if base.F64_lt(g, float64(0)) != 0 {
		goto Q
	}
	al = 2147483647
R:
	if base.F64_ne(g, g) != 0 {
		goto S
	}
	am = al
T:
	an = am
	goto x
Q:
	al = -2147483648
	goto R
S:
	am = 0
	goto T
a:
	return 0
y:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = 4676420865024327680
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9243(m, b, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = aS
	k = a5
	goto b
B:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = D
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn9290(m, b+416, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto m
C:
	if j&4398046511104 != 0 {
		au = b + 416
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	k = int64(uint64(j)>>43) & 255
	goto b
n:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = aT
	goto c
D:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(z)
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn9290(m, b+416, b+176, b+160)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto n
E:
	if t&4398046511104 != 0 {
		av = b + 416
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto n
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto c
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto U
	}
	aw = 2147483647
V:
	if base.F64_ne(c, c) != 0 {
		goto W
	}
	ax = aw
X:
	L = ax
	goto F
U:
	aw = -2147483648
	goto V
W:
	ax = 0
	goto X
o:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = aU
	n = bc
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = G
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	bb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn9290(m, b+416, b+144, b+128)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
I:
	if l&4398046511104 != 0 {
		aB = b + 416
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	s = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	n = int64(uint64(l)>>43) & 255
	goto d
f:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	goto g
K:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(O)
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn9290(m, b+352, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto M
L:
	if o&4398046511104 != 0 {
		aC = b + 416
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
O:
	aF = e + L*24
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[94]))
	*(*uint8)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(aV))+1)) = uint8(aG)
	I = float64(0)
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if bW == aG {
		d = I
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bX == 0 {
		d = I
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+bY)))
	if u == 0 {
		d = I
		goto e
	}
	if 18444492273895866367 < uint64(u) {
		goto Y
	}
	d = base.F64_reinterpret_i64(u)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aK = base.I32_trunc_sat_f64_s(d)
Z:
	aX = *(*float64)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(aX))+4)) = aK + 1
	goto P
N:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = 4676425263070838784
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn9243(m, b, b+32)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if u&4398046511104 != 0 {
		aH = b + 416
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
		d = aW
		goto e
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto e
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aa
	}
	aI = 2147483647
ab:
	if base.F64_ne(d, d) != 0 {
		goto ac
	}
	aJ = aI
ad:
	aK = aJ
	goto Z
aa:
	aI = -2147483648
	goto ab
ac:
	aJ = 0
	goto ad
}
func Fn9803(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var V, a, W, X, Y, Z, aa, ab, ac, ad, j, r, g, h, ae, af int32
	var ag, ah, ai, s, e, aj, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var at, au, k, av, aw int32
	var c, u, v, ax, ay, l, az, aA, aB, w, x, aC, aD, aE, aF, y int64
	var aG, aH, z, n, aI, aJ, A, aK, aL, B, aM, aN, aO, aP, C, D int64
	var E, F, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f, a0, o, G int64
	var a1, a2, p, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, H, i, I, bl, bm, bn, J, K, L, N, O int64
	var P, bo, bp, bq, br, bs, bt, Q, R, bu, bv int64
	var bw, bx, by, bz, d, bA, bB, bC, S, bD, q, bE, T, U, bF float64
	_ = ae
	V = m.G0
	a = V - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto f
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(W-(a+816)) < 131073 {
		goto f
	}
	Fn8678(m, a+816)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	c = 0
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
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	v = 4697522692184604672
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = v
	ax = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	Fn9879(m, a+800, a+512, a+496)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = l
	az = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = az
	if l == 1 {
		goto o
	}
	if base.I32_wrap_i64(l) == 1 {
		goto g
	}
p:
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = w
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = x
	aC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aF
	Fn9874(m, a+768, a+480, a+464, a+448)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = y
	aG = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aH
	z = 4697529495412801536
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = y
	Fn9879(m, a+752, a+432, a+416)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = n
	aI = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aI
	if n == 1 {
		goto r
	}
	if base.I32_wrap_i64(n) == 1 {
		goto h
	}
s:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if aJ != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	by = *(*float64)(unsafe.Add(b, uint32(a)+752))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_add(by, float64(1))
u:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aP
	Fn9877(m, a+624, a+368, a+352)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	Fn9644(m, a+736, a+336, a+320)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	bz = *(*float64)(unsafe.Add(b, uint32(a)+736))
	r = base.I32_trunc_sat_f64_u(bz)
	g = j + r
	h = *(*int32)(unsafe.Add(b, uint32(a)+744))
	ae = base.B2i32(h != 72)
	d = float64(1)
v:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = d
	if h != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	af = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(af)
x:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if aU != 1 {
		goto i
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if aV != 1 {
		goto i
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+784))
	bB = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if base.F64_lt(bA, bB) != 0 {
		goto j
	}
c:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = d
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	bl = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	bn = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bn
	Fn9874(m, a+624, a+128, a+112, a+96)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = K
	L = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	Fn9799(m, a+720, a+80, a+64)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+728))
	if k < 6 {
		goto d
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bF) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	O = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	bo = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Fn9293(m, a+624, a+48, a+32)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = br
y:
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Q
	R = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	bu = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bv
	Fn9233(m, l0, a+16, a)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
z:
	m.G0 = a + 2864
	return
a:
	return
g:
	aA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aB
	goto q
o:
	bw = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.F64_ne(bw, float64(-1)) != 0 {
		goto p
	}
	goto g
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto z
r:
	bx = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.F64_ne(bx, float64(-1)) != 0 {
		goto s
	}
	goto h
t:
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = A
	aK = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aL
	B = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	Fn9558(m, a+784, a+400, a+384)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aR
	Fn9872(m, a+624, a+304)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aT
	goto x
j:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = d
	if h != 72 {
		goto A
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(d)
B:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(aj) <= uint32(e) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if uint32(ak) <= uint32(e) {
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(g)+4))
	f = *(*int64)(unsafe.Add(b, uint32(j+al+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	p = 1
	q = base.F64_reinterpret_i64(f)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = q
e:
	aq = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if aq != 72 {
		goto D
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+704))
	ar = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(bE))))
	U = base.F64_convert_i32_u(ar)
E:
	if base.F64_eq(U, float64(1)) != 0 {
		goto c
	}
n:
	d = base.F64_add(d, float64(1))
	goto v
i:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	ah = Fn10149(m, a+288, a+272)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
	goto j
A:
	if h&-129 != 67 {
		goto F
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ba
	Fn9060(m, a+624, a+224, a+208)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bc
	goto e
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto G
	}
	s = 0
H:
	e = s
	goto B
G:
	s = -1
	goto H
l:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a6
	Fn9878(m, a+704, a+192, a+176)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
b:
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(r)
	G = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a1
	Fn9424(m, a+624, a+160, e)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	bD = *(*float64)(unsafe.Add(b, uint32(a)+624))
	p = a2
	q = bD
	goto m
C:
	if f&4398046511104 == 0 {
		goto I
	}
	t = a + 624
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	bC = *(*float64)(unsafe.Add(b, uint32(a)+624))
	o = a0
	S = bC
J:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		q = S
		goto m
	}
	goto b
I:
	o = int64(uint64(f)>>43) & 255
	S = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto J
F:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bg
	Fn9878(m, a+624, a+256, a+240)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bi
	goto e
K:
	if base.I32_wrap_i64(H) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(T) == 1 {
		goto c
	}
	goto n
D:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bk
	Fn9872(m, a+624, a+144)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+624))
	H = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if H != 1 {
		goto K
	}
	U = T
	goto E
d:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bt
	goto y
}
