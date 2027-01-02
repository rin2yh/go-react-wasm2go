package p237

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p236"
	"unsafe"
)

func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, f, d, aj, e, c, g, ak, al, am, an, q int32
	var h, ao, r, ap, aq, ar, as, at, au, av, aw, ax, ay, az, s, t int32
	var aA, u, v, aB, w, x, aC, y, z, aD, A, B, aE, C, D, aF int32
	var E, F, aG, aH int32
	var G, H, aI, aJ, aK, I, J, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, K, aW, aX, aY, aZ, a0, L, a1, a2, a3, a4, a5, N, a6 int64
	var a7, a8, a9, ba, O, bb, bc, bd, be, bf, P, bg, bh, bi, Q, i int64
	var bj, R, S, j, bk, T, U, k, bl, V, W, l, bm, X, Y, n int64
	var bn, Z, aa, o, bo, ab, ac, p, bp, ad, ae int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF float64
	var bG, bH, bI, bJ float64
	af = m.G0
	b = af - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ag-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	ai = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 12)
	a = m.M
	aj = Fn10113(m, f+3499, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	g = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(aj)
	Fn10056(m, d)
	a = m.M
	ak = Fn10113(m, f+3501, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(ak)
	Fn10056(m, d)
	a = m.M
	al = Fn10113(m, f+3502, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(al)
	Fn10056(m, d)
	a = m.M
	am = Fn10113(m, f+3503, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(am)
	Fn10056(m, d)
	a = m.M
	an = Fn10113(m, f+3504, ai)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(an)
	Fn10056(m, d)
	a = m.M
	q = 2
	Fn9120(m, b+672, q)
	a = m.M
	bq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	h = e + base.I32_trunc_sat_f64_u(bq)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ao)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if r != 0 {
		goto c
	}
	ap = Fn10115(m, 454736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ap)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	Fn9394(m, b+688, b+480, 2269752, b+464)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	J = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn9304(m, b+688, b+448, b+432, b+416)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	br = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = br
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as == 0 {
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	Fn9166(m, b+608, b+400, 454760, b+384, 4054848, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	bs = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bs
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	Fn9166(m, b+608, b+368, 454872, b+352, 4055136, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	bt = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bt
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	Fn9166(m, b+608, b+336, 454896, b+320, 4055568, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	bu = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bu
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	Fn9166(m, b+608, b+304, 454936, b+288, 4056432, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	bv = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bv
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	Fn9166(m, b+608, b+272, 454992, b+256, 4057944, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	ay = Fn10113(m, f+3498, d)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ay)
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Fn9166(m, b+688, b+240, 435272, b+224, 4058808, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(s)
	t = e + s
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(t)+2400)))
	bw = *(*float64)(unsafe.Add(a, uint32(t)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	Fn9881(m, b+608, b+208, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+608))
	R = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bx
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(u)
	v = e + u
	S = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1888)))
	by = *(*float64)(unsafe.Add(a, uint32(v)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	Fn9881(m, b+608, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+608))
	T = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bz
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(w)
	x = e + w
	U = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2416)))
	bA = *(*float64)(unsafe.Add(a, uint32(x)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	Fn9881(m, b+608, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+608))
	V = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = bB
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(y)
	z = e + y
	W = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2432)))
	bC = *(*float64)(unsafe.Add(a, uint32(z)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	bm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn9881(m, b+608, b+112, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	X = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bD
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(A)
	B = e + A
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(B)+576)))
	bE = *(*float64)(unsafe.Add(a, uint32(B)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	Fn9881(m, b+608, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+608))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bF
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(C)
	D = e + C
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(D)+2448)))
	bG = *(*float64)(unsafe.Add(a, uint32(D)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	Fn9881(m, b+608, b+48, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bH
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(E)
	F = e + E
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1776)))
	bI = *(*float64)(unsafe.Add(a, uint32(F)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn9881(m, b+608, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bJ
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 2752
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto d
e:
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
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Z, b, aa, ab, ac, h, x, l, ad, ae, af, ag, ah, y, d, z int32
	var p, ai, aj, ak, A, al, am, an, ao, q, B, C, e, D, r, ap int32
	var aq, ar, E, as, at, au, av, F, s, aw, ax, ay, az, aA, aB int32
	var c, aC, G, H, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, aM, u int64
	var f, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, I, J, a3, K, a4, a5, a6, j, g, a7, a8, v, L, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, n, N, O, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, P int64
	var bD, Q, bE, bF, R, S, bG, bH, bI, bJ, bK, bL, T, U int64
	var bM, bN, bO, w, bP, k, bQ, i, bR, bS, bT, V, bU, o, W, X float64
	var Y, bV float64
	_ = ad
	Z = m.G0
	b = Z - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+608)) < 131073 {
		goto k
	}
	Fn8678(m, b+608)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if aC != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bM = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bM, float64(1))
t:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	x = h + l1
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ad = base.B2i32(l != 72)
u:
	if l != 72 {
		goto v
	}
	bN = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bN))))
	w = base.F64_convert_i32_u(ae)
	t = 1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aI != 1 {
		goto l
	}
	if t != 1 {
		goto l
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_lt(bP, w) != 0 {
		goto m
	}
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto x
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn10004(m, l0, b+16, b)
	a = m.M
y:
	m.G0 = b + 2672
	return
a:
	return
s:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	Fn9558(m, b+592, b+448, b+432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
v:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn9872(m, b+2656, b+416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	w = bO
	t = aH
	goto w
c:
	if base.I32_wrap_i64(j) == 1 {
		Q = j
		goto z
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	Fn9067(m, b+2656, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	Q = P & 4294967295
z:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	if base.I32_wrap_i64(Q) != 4 {
		goto A
	}
	R = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9085(m, b+480, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	Fn9070(m, b+2656, 0, b+48, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
B:
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l6))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	goto u
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if l != 72 {
		goto C
	}
	if u != 1 {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto n
	}
	d = base.I32_trunc_sat_f64_u(k)
D:
	if 2147483646 < uint32(d) {
		goto o
	}
	if base.F64_ne(k, base.F64_convert_i32_u(d)) != 0 {
		goto o
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = base.I32_trunc_sat_f64_u(bQ)
	p = h + z
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ai) <= uint32(d) {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aj) <= uint32(d) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+ak+d<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	if base.I32_wrap_i64(J) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(z)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	Fn9424(m, b+560, b+272, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
F:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	j = 1
i:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	i = *(*float64)(unsafe.Add(a, uint32(x)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(x)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = base.I64_extend_i32_u(q) & 255
	B = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if B != 72 {
		goto G
	}
	if q&255 != 1 {
		goto j
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(i)
H:
	if 2147483646 < uint32(e) {
		goto q
	}
	if base.F64_ne(i, base.F64_convert_i32_u(e)) != 0 {
		goto q
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+576))
	D = base.I32_trunc_sat_f64_u(bR)
	r = h + D
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ap) <= uint32(e) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aq) <= uint32(e) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+ar+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bS = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = base.F64_reinterpret_i64(g)
	O = a7
	Y = bS
J:
	if O != 1 {
		goto b
	}
	if base.F64_eq(X, Y) != 0 {
		goto c
	}
	goto b
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	ag = Fn10149(m, b+400, b+384)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto b
	}
	goto m
g:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = I
	goto h
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	Fn9878(m, b+2656, b+336, b+320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	j = u
	goto i
C:
	if l&-129 != 67 {
		goto f
	}
	if u != 1 {
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn9060(m, b+2656, b+368, b+352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	j = 1
	goto i
n:
	if base.F64_gt(k, float64(0)) != 0 {
		goto K
	}
	y = 0
L:
	d = y
	goto D
K:
	y = -1
	goto L
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn9878(m, b+576, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = 1
	goto i
E:
	if f&4398046511104 != 0 {
		A = b + 2656
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
M:
	F = base.I32_wrap_i64(N)
	s = base.I32_wrap_i64(n)
	if s&-129 != 67 {
		goto N
	}
	if F&-129 == 67 {
		goto O
	}
N:
	if s != F {
		goto b
	}
	if s != 4 {
		goto P
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	aw = Fn10146(m, b+144, b+128)
	a = m.M
	if aw == 0 {
		goto c
	}
	goto b
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l5)))
	if n != 1 {
		goto M
	}
	X = o
	O = N
	Y = W
	goto J
e:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	o = bU
	n = bm
	goto r
j:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn9878(m, b+2656, b+224, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
G:
	if B&-129 != 67 {
		goto j
	}
	if q&255 != 1 {
		goto j
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	Fn9060(m, b+2656, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
p:
	if base.F64_gt(i, float64(0)) != 0 {
		goto Q
	}
	C = 0
R:
	e = C
	goto H
Q:
	C = -1
	goto R
q:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn9878(m, b+2656, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(D)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn9424(m, b+2656, b+160, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
I:
	if g&4398046511104 == 0 {
		goto S
	}
	E = b + 2656
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	V = bT
	v = a8
T:
	if base.I32_wrap_i64(v) != 0 {
		o = V
		n = v
		goto r
	}
	goto d
S:
	V = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	v = int64(uint64(g)>>43) & 255
	goto T
P:
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(W) {
		goto c
	}
	goto b
O:
	br = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	ax = Fn10130(m, b+112, b+96)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto c
x:
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto y
A:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bV = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bV, float64(1))
	goto B
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, u, d, f, ae, g, n, af, v, w, x, ag, ah int32
	var ai, e, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, y int32
	var h, aw, i, o, ax, z, A, B, ay, az, aA int32
	var c, aB, aC, aD, aE, p, q, C, D, aF, aG, E, aH, aI, aJ, aK int64
	var aL, aM, F, aN, aO, G, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, r, bd int64
	var be, bf, H, j, bg, bh, bi, I, J, k, K, bj, L, bk, bl, N int64
	var l, bm, bn, bo, O, bp, bq, br, bs, P, Q, bt, bu, bv, bw, s int64
	var t, R, S, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, T, U, V, W, bL, bM, X, Y, bN, Z, aa, bO float64
	var bP float64
	ab = m.G0
	b = ab - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+832)) < 131073 {
		goto g
	}
	Fn8678(m, b+832)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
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
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aB == 7 {
		goto n
	}
	f = u
o:
	if f == 0 {
		g = u
		goto p
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ae
p:
	if g == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(n)>>16) != g {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + af
	w = n & 65535
	x = w << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	bI = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
q:
	p = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	C = 4683526458918830080
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	Fn9870(m, b+816, b+560, b+544, b+528)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if E == 0 {
		goto i
	}
	if E != 7 {
		goto r
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto i
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto s
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	Fn10004(m, l0, b+512, b+496)
	a = m.M
b:
	m.G0 = b + 2880
	return
a:
	return
n:
	f = base.I32_trunc_sat_f64_u(bH)
	goto o
h:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	Fn9162(m, b+720, b+576, 434584, 4049880)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
i:
	e = d + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	bK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bK
	if F != 6 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	Fn8778(m, b+688, b+416)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(G+-1) {
		goto u
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+688))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto j
	}
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	Fn9881(m, b+768, b+320, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bc
w:
	r = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	if 1 < uint64(r+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+784))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
l:
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	bM = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bM
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	Fn9870(m, b+656, b+240, b+224, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(L+-1) {
		goto y
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto d
	}
e:
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	Fn10157(m, b+720, b+112, 127912, 4050024)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
f:
	y = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bt == 7 {
		goto z
	}
	h = y
A:
	if h == 0 {
		i = y
		goto B
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aw
B:
	if i == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[5])))
	if int32(uint32(o)>>16) != i {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	z = d + ax
	A = o & 65535
	B = A << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	bP = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bP
C:
	s = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	R = 4683526458918830080
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	Fn9876(m, b+720, b+80, b+64, b+48, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto D
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto b
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	Fn10157(m, b+736, b+480, 96720, 6228168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn9870(m, b+784, b+464, b+448, b+432)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	Fn10157(m, b+752, b+384, 96720, 4049952)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn9870(m, b+768, b+368, b+352, b+336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
u:
	if G == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	aj = Fn10003(m, b+400)
	a = m.M
	if aj == 0 {
		goto k
	}
	goto j
c:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	bL = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn9881(m, b+720, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	goto l
x:
	if r == 0 {
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	ap = Fn10003(m, b+288)
	a = m.M
	if ap != 0 {
		goto l
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	bN = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bN
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	Fn9870(m, b+624, b+176, b+160, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(O+-1) {
		goto E
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto e
	}
	goto f
y:
	if L == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	as = Fn10003(m, b+192)
	a = m.M
	if as != 0 {
		goto e
	}
	goto d
E:
	if O == 0 {
		goto f
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	au = Fn10003(m, b+128)
	a = m.M
	if au == 0 {
		goto f
	}
	goto e
z:
	h = base.I32_trunc_sat_f64_u(bO)
	goto A
m:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	Fn9162(m, b+720, b+96, 434568, 4050096)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto C
D:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto b
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, al, r, d, e, am, f, l, an, s, t, u, ao, v int32
	var g, ap, h, n, aq, w, x, y, ar, as, at, au, av, o, z, A int32
	var p, B, aw, ax, ay, az, aA, aB, i, j, C, aC, aD, k, q, aE int32
	var D, E, F, aF, aG, aH, aI, aJ, aK int32
	var c, aL, aM, aN, aO, G, H, aP, aQ, aR, aS, aT, aU, I, J, K int64
	var aV, aW, L, aX, N, O, P, aY, aZ, a0, a1, a2, a3, a4, Q, R int64
	var a5, a6, a7, a8, a9, ba, S, bb, bc, T, U, V, W, bd, be, bf int64
	var bg, bh, bi, bj, bk, X, bl, bm, bn, bo, bp, bq, br, bs, Y, Z int64
	var aa, bt, bu, ab, bv, ac, ad, ae, bw, bx, by, bz, bA, bB, af, ag int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, ah, ai, bU, bV float64
	aj = m.G0
	b = aj - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ak-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = am
j:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(l)>>16) != f {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	s = d + an
	t = l & 65535
	u = t << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	bP = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bP
k:
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	v = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ap
n:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[7])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	w = d + aq
	x = n & 65535
	y = x << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	bR = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bR
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+696)))
	if K == 1 {
		N = K
		goto p
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	Fn9067(m, b+560, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	N = L & 4294967295
p:
	if base.I32_wrap_i64(N) != 4 {
		goto q
	}
	O = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Fn9085(m, b+544, b+400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	Fn9070(m, b+560, 1, b+384, b+368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	Fn9870(m, b+656, b+352, b+336, b+320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	z = Fn10106(m, o, 2)
	a = m.M
	A = d + z
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(z)
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto s
	}
	p = o
t:
	B = d + p
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	Fn10157(m, b+672, b+304, 214592, 4157304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(S+-1) {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto e
	}
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aK == 0 {
		goto w
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn10004(m, l0, b+16, b)
	a = m.M
x:
	m.G0 = b + 2752
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bO)
	goto i
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	Fn9162(m, b+560, b+448, 130592, 4157160)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(bQ)
	goto m
d:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	Fn9162(m, b+560, b+432, 455704, 4157232)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bS = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(bS, float64(-1))
	goto r
s:
	p = base.I32_trunc_sat_f64_u(bT)
	goto t
e:
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if az == 0 {
		goto y
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	V = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn9303(m, b+608, b+272, b+256, -378767545)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn9870(m, b+640, b+240, b+224, b+208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
z:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	if p != 0 {
		goto A
	}
	k = 0
B:
	if k == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+4157376+k<<2&28)))
	if int32(uint32(q)>>16) != k {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = d + aE
	E = q & 65535
	F = E << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	bU = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bU
C:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+696)))
	if aa == 1 {
		ac = aa
		goto D
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn9067(m, b+560, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	ac = ab & 4294967295
D:
	if base.I32_wrap_i64(ac) != 4 {
		goto E
	}
	ad = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9085(m, b+480, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	Fn9070(m, b+560, 1, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
F:
	af = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn9870(m, b+560, b+64, b+48, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	goto u
v:
	if S == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	ay = Fn10003(m, b+288)
	a = m.M
	if ay == 0 {
		goto f
	}
	goto e
y:
	i = Fn10049(m, aw, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	Fn10109(m, i, C, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(i)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn9301(m, b+560, b+176, b+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	k = aD
	goto B
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	Fn9162(m, b+560, b+144, 455704, 4157376)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(bV, float64(-1))
	goto F
w:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto x
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, b, at, au, z, c, e, av, f, r, aw, A, B, C, ax, ay int32
	var az, aA, D, g, aB, h, s, aC, E, F, G, aD, aE, aF, aG, aH int32
	var H, i, aI, j, t, aJ, I, J, K, aK, aL, aM, aN, L, k, aO int32
	var l, u, aP, N, O, P, aQ, aR, aS, aT, aU, aV, aW, Q, n, aX int32
	var o, v, aY, R, S, T, aZ, a0, a1, U, p, a2, q, w, a3, V int32
	var W, X, a4, a5 int32
	var d, a6, a7, a8, a9, Y, Z, ba, bb, aa, ab, bc, bd, ac, be, bf int64
	var bg, bh, bi, bj, bk, bl, ad, ae, bm, bn, bo, bp, bq, br, bs, bt int64
	var af, ag, bu, bv, ah, bw, bx, by, bz, bA, bB, bC, bD, ai, aj, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, ak, al, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, x, y, am, an, bW, bX, bY, bZ int64
	var b0, b1, ao, ap, b2, b3, b4, b5, aq, ar, b6, b7, b8, b9, ca, cb float64
	as = m.G0
	b = as - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(at-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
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
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto o
	}
	e = z
p:
	if e == 0 {
		f = z
		goto q
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = av
q:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + aw
	B = r & 65535
	C = B << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a7
	b1 = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = b1
r:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	Fn9881(m, b+592, b+416, b+400)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	ab = 4639200197400854528
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	Fn9906(m, b+480, b+384, b+368)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(ac+-1) {
		goto s
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto d
	}
e:
	H = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto t
	}
	i = H
u:
	if i == 0 {
		j = H
		goto v
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aI
v:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aJ
	J = t & 65535
	K = J << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = br
	b5 = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = b5
w:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn10157(m, b+560, b+256, 97528, 3257736)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	Fn1473(m, b+2656, b+240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(ah+-1) {
		goto x
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto g
	}
h:
	Q = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto y
	}
	n = Q
z:
	if n == 0 {
		o = Q
		goto A
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aX
A:
	if o == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[11])))
	if int32(uint32(v)>>16) != o {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aY
	S = v & 65535
	T = S << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bL
	b9 = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = b9
B:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn9881(m, b+2656, b+112, b+96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
j:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn9907(m, b+2656, b+80)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	U = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto C
	}
	p = U
D:
	if p == 0 {
		q = U
		goto E
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a2
E:
	if q == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(w)>>16) != q {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + a3
	W = w & 65535
	X = W << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bT
	cb = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cb
l:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	am = 4681955256802738176
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(b0)
	goto p
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	Fn9162(m, b+2656, b+432, 244960, 3257376)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
d:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	D = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto F
	}
	g = D
G:
	if g == 0 {
		h = D
		goto H
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aB
H:
	if h == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(s)>>16) != h {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aC
	F = s & 65535
	G = F << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bj
	b3 = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = b3
I:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn10157(m, b+544, b+320, 3152, 3257520)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aF == 0 {
		goto J
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	Fn9166(m, b+2656, b+304, 368, b+288, 3257592, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto j
s:
	if ac == 0 {
		goto e
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	aA = Fn10003(m, b+352)
	a = m.M
	if aA == 0 {
		goto e
	}
	goto d
F:
	g = base.I32_trunc_sat_f64_u(b2)
	goto G
m:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	Fn9162(m, b+2656, b+336, 245536, 3257448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto I
J:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = base.I32_trunc_sat_f64_u(b4)
	goto u
f:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	Fn9162(m, b+2656, b+272, 245536, 3257664)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto w
g:
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bz
	L = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto K
	}
	k = L
L:
	if k == 0 {
		l = L
		goto M
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aO
M:
	if l == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[14])))
	if int32(uint32(u)>>16) != l {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aP
	O = u & 65535
	P = O << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bB
	b7 = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = b7
N:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn10157(m, b+512, b+192, 97528, 3257880)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	Fn1474(m, b+496, aS, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aU == 0 {
		goto O
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	Fn9166(m, b+2656, b+160, 368, b+144, 3257952, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto j
x:
	if ah == 0 {
		goto h
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	aN = Fn10003(m, b+224)
	a = m.M
	if aN == 0 {
		goto h
	}
	goto g
K:
	k = base.I32_trunc_sat_f64_u(b6)
	goto L
n:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn9162(m, b+2656, b+208, 245536, 3257808)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto N
O:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n = base.I32_trunc_sat_f64_u(b8)
	goto z
i:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	Fn9162(m, b+2656, b+128, 227976, 3258024)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto B
C:
	p = base.I32_trunc_sat_f64_u(ca)
	goto D
k:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	Fn9162(m, b+2656, b+64, 245008, 3258096)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, x, c, f, aA, g, r, aB, y, z, A, aC, aD int32
	var B, h, aE, i, s, aF, C, D, E, aG, aH, aI, F, j, aJ, k int32
	var t, aK, G, H, I, aL, aM, aN, aO, aP, aQ, aR, J, l, aS, n int32
	var u, aT, K, L, N, aU, aV, O, aW, P, o, aX, p, v, aY, Q int32
	var R, S, aZ, a0, q, a1, a2, T, a3, a4, a5 int32
	var d, a6, a7, a8, a9, U, V, W, ba, bb, bc, bd, X, Y, Z, aa int64
	var be, bf, bg, bh, bi, bj, ab, ac, ad, ae, af, bk, bl, ag, ah, bm int64
	var bn, ai, bo, bp, aj, bq, br, bs, bt, bu, bv, bw, bx, ak, by, bz int64
	var bA, bB, bC, al, am, an, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP int64
	var bQ, bR, ao, ap, bS, bT, bU, bV, aq, ar, w, as, at, au, av, aw float64
	var bW, bX, bY, bZ, b0, b1, e float64
	ax = m.G0
	b = ax - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ay-(b+560)) < 131073 {
		goto e
	}
	Fn8678(m, b+560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto m
	}
	f = x
n:
	if f == 0 {
		g = x
		goto o
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aA
o:
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[15])))
	if int32(uint32(r)>>16) != g {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + aB
	z = r & 65535
	A = z << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a7
	bR = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bR
p:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	Fn10157(m, b+528, b+352, 97528, 3527952)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+528))
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if W != 1 {
		goto q
	}
	if base.F64_eq(ao, float64(110)) != 0 {
		goto g
	}
	e = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2624
	return
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(bQ)
	goto n
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	Fn9162(m, b+2608, b+368, 245536, 3527880)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto p
g:
	B = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto r
	}
	h = B
s:
	if h == 0 {
		i = B
		goto t
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aE
t:
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[16])))
	if int32(uint32(s)>>16) != i {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + aF
	D = s & 65535
	E = D << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bb
	bT = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bT
u:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Fn10157(m, b+2608, b+320, 263592, 3528096)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	Fn9907(m, b+2608, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto v
	}
	j = F
w:
	if j == 0 {
		k = F
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aJ
x:
	if k == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[17])))
	if int32(uint32(t)>>16) != k {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + aK
	H = t & 65535
	I = H << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bh
	bV = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bV
y:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+2608, b+272, 97528, 3528240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn1472(m, b+2608, b+256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(af+-1) {
		goto z
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto c
	}
d:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(aj+-1) {
		goto A
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+512))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto j
	}
B:
	e = float64(1)
	goto b
q:
	ap = float64(0)
	if base.I32_wrap_i64(W) != 1 {
		e = ap
		goto b
	}
	if base.I32_trunc_sat_f64_u(ao) != 110 {
		e = ap
		goto b
	}
	goto g
r:
	h = base.I32_trunc_sat_f64_u(bS)
	goto s
h:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	Fn9162(m, b+2608, b+336, 245536, 3528024)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
v:
	j = base.I32_trunc_sat_f64_u(bU)
	goto w
i:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	Fn9162(m, b+2608, b+288, 245536, 3528168)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
c:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn9906(m, b+416, b+224, b+208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(ai+-1) {
		goto C
	}
	w = float64(0)
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(as, w)|base.F64_lt(as, w) == 1 {
		goto d
	}
	e = w
	goto b
z:
	if af == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	aO = Fn10003(m, b+240)
	a = m.M
	if aO != 0 {
		goto d
	}
	goto c
C:
	at = float64(0)
	if ai == 0 {
		e = at
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	aQ = Fn10003(m, b+192)
	a = m.M
	if aQ == 0 {
		e = at
		goto b
	}
	goto d
j:
	J = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto D
	}
	l = J
E:
	if l == 0 {
		n = J
		goto F
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aS
F:
	if n == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[18])))
	if int32(uint32(u)>>16) != n {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aT
	L = u & 65535
	N = L << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bt
	bX = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bX
G:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	aV = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	O = c + aV
	bY = *(*float64)(unsafe.Add(a, uint32(O)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bY
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(O)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	Fn10157(m, b+480, b+144, 235656, 3528384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	P = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto H
	}
	o = P
I:
	if o == 0 {
		p = P
		goto J
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aX
J:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[19])))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Q = c + aY
	R = v & 65535
	S = R << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bA
	b0 = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = b0
K:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn10157(m, b+448, b+112, 245552, 3528528)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9120(m, b+432, 2)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = c + base.I32_trunc_sat_f64_u(b1)
	a1 = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4685135594186080256
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a2)
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if T != 0 {
		goto L
	}
	a3 = Fn10115(m, 307576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(a3)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	bD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	Fn9394(m, b+2608, b+96, 2223888, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
M:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	Fn9933(m, b+2608, b+64, b+48, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto B
A:
	aw = float64(1)
	if aj == 0 {
		e = aw
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	aR = Fn10003(m, b+176)
	a = m.M
	if aR == 0 {
		e = aw
		goto b
	}
	goto j
D:
	l = base.I32_trunc_sat_f64_u(bW)
	goto E
k:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	Fn9162(m, b+2608, b+160, 245448, 3528312)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto G
H:
	o = base.I32_trunc_sat_f64_u(bZ)
	goto I
l:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	Fn9162(m, b+2608, b+128, 245536, 3528456)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(T)
	goto M
}
func Fn1507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, aD, aE, G, c, g, aF, h, v, aG, H, I, J, aH, K int32
	var i, aI, j, w, aJ, L, N, O, aK, aL, aM, aN, P, aO, aP, aQ int32
	var Q, k, aR, l, x, aS, R, S, T, aT, aU, U, V, y, n, aV int32
	var aW, aX, aY, e, W, aZ, o, X, Y, f, a0, Z, a1, a2, a3, a4 int32
	var aa, p, a5, q, z, a6, ab, ac, ad, a7, a8, ae, r, a9, s, A int32
	var ba, af, ag, ah, bb, bc int32
	var d, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, ai, aj, bn, ak, bo int64
	var bp, al, bq, br, bs, bt, bu, am, bv, bw, bx, by, bz, bA, an, ao int64
	var bB, bC, ap, bD, bE, bF, bG, bH, aq, bI, bJ, bK, bL, bM, ar, bN int64
	var bO, bP, bQ, bR, bS, B, C, as, t, at, bT, bU, bV, bW, bX, bY int64
	var D, E, au, u, av, bZ, b0, aw int64
	var b1, b2, b3, b4, b5, F, b6, ax, ay, az, b7, b8, b9, aA, aB, ca float64
	var cb, cc, cd float64
	aC = m.G0
	b = aC - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto l
	}
	g = G
m:
	if g == 0 {
		h = G
		goto n
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aF
n:
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(v)>>16) != h {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	H = c + aG
	I = v & 65535
	J = I << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	b2 = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b2
o:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	K = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bj == 7 {
		goto p
	}
	i = K
q:
	if i == 0 {
		j = K
		goto r
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aI
r:
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[22])))
	if int32(uint32(w)>>16) != j {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aJ
	N = w & 65535
	O = N << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	b4 = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b4
s:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	Fn10157(m, b+560, b+352, 125312, 3035544)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bn != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(b5, float64(1))
u:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aN != 195 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bq != 1 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ge(F, float64(0)) == 0 {
		goto c
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	P = c + base.I32_trunc_sat_f64_u(b6)
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.F64_lt(F, base.F64_convert_i32_s(aO)) == 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(F))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	ax = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ax
	az = ax
v:
	if base.F64_eq(az, float64(64)) != 0 {
		goto g
	}
b:
	ae = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto w
	}
	r = ae
x:
	if r == 0 {
		s = ae
		goto y
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a9
y:
	if s == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[23])))
	if int32(uint32(A)>>16) != s {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	af = c + ba
	ag = A & 65535
	ah = ag << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	cd = *(*float64)(unsafe.Add(a, uint32(af+ah+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cd
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	au = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9876(m, b+512, b+48, b+32, b+16, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
z:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 2656
	return
a:
	return
l:
	g = base.I32_trunc_sat_f64_u(b1)
	goto m
e:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	Fn9162(m, b+512, b+384, 45304, 3035400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(b3)
	goto q
f:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	Fn9162(m, b+512, b+368, 245536, 3035472)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto s
t:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	Fn9558(m, b+544, b+336, b+320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto u
g:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	Q = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto A
	}
	k = Q
B:
	if k == 0 {
		l = Q
		goto C
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aR
C:
	if l == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[24])))
	if int32(uint32(x)>>16) != l {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aS
	S = x & 65535
	T = S << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	b8 = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b8
D:
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	aU = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[25]))))
	y = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	if uint32(aV) <= uint32(n) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26]))) = n + V
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	aX = 72
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(n)>>4)))) = uint8(aX)
	e = n
F:
	W = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aZ + e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	X = c + e
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = -536561674111000
	Y = 2
	Fn9120(m, b+512, Y)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = c + base.I32_trunc_sat_f64_u(b9)
	a0 = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4687737038697398272
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688306173403725824
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if Z != 0 {
		goto G
	}
	a1 = Fn10115(m, 265672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(a1)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	bD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	Fn9394(m, b+512, b+256, 2211792, b+240)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
H:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn10112(m, e, 1, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(e)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	Fn9870(m, b+464, b+208, b+192, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(ar+-1) {
		goto I
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto b
	}
J:
	aa = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto K
	}
	p = aa
L:
	if p == 0 {
		q = aa
		goto M
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a5
M:
	if q == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(z)>>16) != q {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ab = c + a6
	ac = z & 65535
	ad = ac << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	cb = *(*float64)(unsafe.Add(a, uint32(ab+ad+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cb
N:
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	as = 4630544841867001856
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	at = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn9876(m, b+512, b+128, b+112, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto z
O:
	if base.I32_wrap_i64(am) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ay) != 64 {
		goto b
	}
	goto g
c:
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	Fn9869(m, b+528, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+528))
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if am != 1 {
		goto O
	}
	az = ay
	goto v
A:
	k = base.I32_trunc_sat_f64_u(b7)
	goto B
j:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	Fn9162(m, b+512, b+272, 245184, 3035616)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto D
E:
	aY = Fn10019(m, V, 72)
	a = m.M
	e = aY
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto H
I:
	if ar == 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	a4 = Fn10003(m, b+160)
	a = m.M
	if a4 == 0 {
		goto b
	}
	goto J
K:
	p = base.I32_trunc_sat_f64_u(ca)
	goto L
k:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	Fn9162(m, b+512, b+144, 265416, 3035688)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto N
w:
	r = base.I32_trunc_sat_f64_u(cc)
	goto x
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn9162(m, b+512, b+64, 265416, 3035760)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, al, r, d, e, am, f, l, an, s, t, u, ao, v int32
	var g, ap, h, n, aq, w, x, y, ar, as, at, au, av, o, z, A int32
	var p, B, aw, ax, ay, az, aA, aB, i, j, C, aC, aD, k, q, aE int32
	var D, E, F, aF, aG, aH, aI, aJ, aK int32
	var c, aL, aM, aN, aO, G, H, aP, aQ, aR, aS, aT, aU, I, J, K int64
	var aV, aW, L, aX, N, O, P, aY, aZ, a0, a1, a2, a3, a4, Q, R int64
	var a5, a6, a7, a8, a9, ba, S, bb, bc, T, U, V, W, bd, be, bf int64
	var bg, bh, bi, bj, bk, X, bl, bm, bn, bo, bp, bq, br, bs, Y, Z int64
	var aa, bt, bu, ab, bv, ac, ad, ae, bw, bx, by, bz, bA, bB, af, ag int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, ah, ai, bU, bV float64
	aj = m.G0
	b = aj - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ak-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = am
j:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(l)>>16) != f {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	s = d + an
	t = l & 65535
	u = t << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	bP = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bP
k:
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	v = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ap
n:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	w = d + aq
	x = n & 65535
	y = x << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	bR = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bR
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+696)))
	if K == 1 {
		N = K
		goto p
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	Fn9067(m, b+560, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	N = L & 4294967295
p:
	if base.I32_wrap_i64(N) != 4 {
		goto q
	}
	O = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Fn9085(m, b+544, b+400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	Fn9070(m, b+560, 0, b+384, b+368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	Fn9870(m, b+656, b+352, b+336, b+320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	z = Fn10106(m, o, 2)
	a = m.M
	A = d + z
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(z)
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto s
	}
	p = o
t:
	B = d + p
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	Fn10157(m, b+672, b+304, 214592, 4156944)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(S+-1) {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto e
	}
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aK == 0 {
		goto w
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn10004(m, l0, b+16, b)
	a = m.M
x:
	m.G0 = b + 2752
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bO)
	goto i
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	Fn9162(m, b+560, b+448, 130592, 4156800)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(bQ)
	goto m
d:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	Fn9162(m, b+560, b+432, 455704, 4156872)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bS = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(bS, float64(1))
	goto r
s:
	p = base.I32_trunc_sat_f64_u(bT)
	goto t
e:
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if az == 0 {
		goto y
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	V = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn9303(m, b+608, b+272, b+256, -378767545)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn9870(m, b+640, b+240, b+224, b+208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
z:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	if p != 0 {
		goto A
	}
	k = 0
B:
	if k == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+4157016+k<<2&28)))
	if int32(uint32(q)>>16) != k {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = d + aE
	E = q & 65535
	F = E << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	bU = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bU
C:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+696)))
	if aa == 1 {
		ac = aa
		goto D
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn9067(m, b+560, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	ac = ab & 4294967295
D:
	if base.I32_wrap_i64(ac) != 4 {
		goto E
	}
	ad = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9085(m, b+480, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	Fn9070(m, b+560, 0, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
F:
	af = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn9870(m, b+560, b+64, b+48, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	goto u
v:
	if S == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	ay = Fn10003(m, b+288)
	a = m.M
	if ay == 0 {
		goto f
	}
	goto e
y:
	i = Fn10049(m, aw, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	Fn10109(m, i, C, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(i)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn9301(m, b+560, b+176, b+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	k = aD
	goto B
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	Fn9162(m, b+560, b+144, 455704, 4157016)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(bV, float64(1))
	goto F
w:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto x
}
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, o, p, i, e, X, Y, Z, aa, c, q, ab int32
	var f, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, r, ao, ap int32
	var s, aq, ar, as, at, t, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var g, aE, aF, aG, aH, j, u, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, v, d, aY, aZ, a0, a1, a2, a3, a4 int64
	var w, a5, a6, x, k, a7, a8, a9, ba, bb, l, n, bc, bd, be, bf int64
	var bg, bh, h, bi, bj, bk, bl, bm, bn, y, z, A, B, bo, bp, bq int64
	var br, bs, bt, C, D, bu, bv, bw, bx, by, bz, bA, bB, E, bC, bD int64
	var F, G, H, I, bE, bF, bG, bH, bI, bJ, bK, bL, J, K, bM, bN int64
	var bO, bP, bQ, bR, L, N, bS, bT, bU, bV, bW, bX int64
	var O, P, Q, bY, R, S float64
	T = m.G0
	b = T - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(U-(b+1056)) < 131073 {
		goto e
	}
	Fn8678(m, b+1056)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	W = 6
	o = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[25]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if uint32(X) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = e + p
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(e)>>4)))) = uint8(Z)
	c = e
i:
	q = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	f = ab + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	Fn10157(m, b+1040, b+688, 593144, 4652160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	Fn10112(m, c, 0, b+672)
	a = m.M
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	u = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	Fn10112(m, c, 1, b+656)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	Fn10157(m, b+1024, b+640, 183536, 4652592)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	Fn5512(m, b+896, l1, b+624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	Fn10112(m, c, 2, b+608)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aP
	Fn10157(m, b+1008, b+592, 183536, 4654104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	Fn2151(m, b+880, l1, b+576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	Fn10112(m, c, 3, b+560)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	Fn10157(m, l0, b+544, 183536, 4654968)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	Fn10157(m, b+992, b+528, 97528, 4655040)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn10113(m, aj+7339, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ak)
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	Fn6145(m, b+864, b+512, l1, b+496, b+480, b+464)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	Fn10112(m, c, 4, b+448)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	Fn10157(m, b+960, b+432, 593160, 4655112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(w+-1) {
		goto j
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+960))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto b
	}
	x = j
k:
	k = x
	Q = float64(622904)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	Fn10112(m, c, 5, b+400)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(c)
	r = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn10113(m, ao+7333, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ap)
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(s+c)+12))
	if aq == r {
		goto m
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	Fn10157(m, b+816, b+384, 129848, 4655184)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	Fn9870(m, b+816, b+368, b+352, b+336)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bh
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if t == 81 {
		goto o
	}
	if t != 72 {
		goto p
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	au = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(bY))+12))
	if au == 0 {
		goto q
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+944, b+144, 97264, 4655256)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	bo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	Fn9870(m, b+816, b+128, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bt
r:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
f:
	m.G0 = b + 3104
	return
a:
	return
h:
	aa = Fn10019(m, p, 72)
	a = m.M
	c = aa
	goto i
b:
	k = 7
	Q = float64(0)
	goto l
j:
	if w == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	an = Fn10003(m, b+416)
	a = m.M
	if an == 0 {
		goto b
	}
	x = 195
	goto k
m:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	Fn8724(m, b+816, b+320, b+304, b+288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bn
	goto n
g:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto f
c:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn9179(m, b+816, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bV
	goto g
p:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	Fn10157(m, b+928, b+48, 97264, 6266904)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	bM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn9870(m, b+816, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto f
o:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	Fn8778(m, b+752, b+272)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(E+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+752))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto d
	}
	goto c
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9192(m, b+816, b+80, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bx
	goto r
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	Fn10157(m, b+944, b+240, 97264, 4655328)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	Fn9870(m, b+816, b+224, b+208, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bJ
	goto g
s:
	if E == 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	ay = Fn10003(m, b+256)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, v, e, w, x, ad, ae, y, z, j, af, ag, ah int32
	var ai, aj, ak, al, am, an, k, l, A, ao, B, f, C, p, ap, aq int32
	var ar, D, as, at, au, av, aw, ax, n, ay, E, F, h, az, G, aA int32
	var aB int32
	var c, H, aC, aD, aE, i, aF, aG, I, J, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, K, aS, aT, aU, q, r, L, N, O, P, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4, a5, a6, a7, g, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var R, S, bq, T, br, bs, bt, bu, bv, U, bw, bx, by, bz, V, bA int64
	var s, bB, bC, bD, bE, bF, bG, bH, bI, bJ, t, bK, bL, W, bM, bN int64
	var bO int64
	var X, bP, o, d, bQ, Y, Z, bR, bS, bT, bU, bV, u, bW float64
	_ = af
	aa = m.G0
	b = aa - 2800
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ab-(b+720)) < 131073 {
		goto f
	}
	Fn8678(m, b+720)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn10106(m, v, 2)
	a = m.M
	x = e + w
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	X = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = X
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	Fn9878(m, b+688, b+448, b+432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	y = b + 576
	z = b + 544
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = base.B2i32(j != 72)
	i = aE
	o = bP
	d = float64(1)
k:
	if j != 72 {
		goto l
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bQ))))
	Z = base.F64_convert_i32_u(ag)
m:
	if base.F64_lt(d, Z) != 0 {
		goto g
	}
n:
	if i&-129 != 67 {
		goto o
	}
	n = -32
p:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if ay != base.I32_trunc_sat_f64_u(o) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = 0
q:
	E = n + 4
	if E != 0 {
		n = E
		goto p
	}
o:
	F = 2
	Fn9120(m, b+2784, F)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	bW = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = e + base.I32_trunc_sat_f64_u(bW)
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = X
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if G != 0 {
		goto r
	}
	aA = Fn10115(m, 318064)
	a = m.M
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aA)
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	Fn9394(m, b+2784, b+368, 2228568, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
s:
	m.G0 = b + 2800
	return
a:
	return
g:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL&4294967167 != 67 {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aN
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	K = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = K
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(z))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_add(d, float64(-1))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(y))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	Fn10143(m, b+672, 5, b+528)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if al == 0 {
		goto v
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	O = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Fn9303(m, b+640, b+320, b+304, -378767545)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	Fn9870(m, l0, b+288, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
w:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d
	if j != 72 {
		goto x
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(f) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto i
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(bR)
	p = e + C
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ap) <= uint32(f) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aq) <= uint32(f) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+ar+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	if base.I32_wrap_i64(S) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(C)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn9424(m, b+624, b+96, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
A:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
d:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bu != 1 {
		goto j
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bv != 1 {
		goto j
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	bS = *(*float64)(unsafe.Add(a, uint32(l0)))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_add(bS, bT)
	s = U
B:
	if i&4294967167 != 67 {
		goto C
	}
	if s&4294967167 != 67 {
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn10122(m, b+2784, b+16, b)
	a = m.M
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	t = bJ
	u = bV
E:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = u
	i = t
	o = u
	d = base.F64_add(d, float64(1))
	goto k
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	ai = Fn10149(m, b+400, b+384)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto n
	}
	goto g
l:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn9872(m, b+2784, b+416)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = Y
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = J
	if I != J {
		goto F
	}
	Z = Y
	goto m
t:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	Fn9072(m, b+2784, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto u
v:
	k = Fn10049(m, ae, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	Fn10109(m, k, A, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(k)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	Fn9301(m, b+2784, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = R
	goto c
x:
	if j&-129 != 67 {
		goto G
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	Fn9060(m, b+2784, b+160, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	goto d
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto H
	}
	B = 0
I:
	f = B
	goto y
H:
	B = -1
	goto I
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	Fn9878(m, b+2784, b+128, b+112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bd
	goto d
z:
	if g&4398046511104 != 0 {
		D = b + 2784
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
G:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	Fn9878(m, b+2784, b+192, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	goto d
j:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	Fn9558(m, b+2784, b+80, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	s = V
	goto B
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn9559(m, b+2784, b+48, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto D
C:
	if i != 1 {
		goto e
	}
	if s != 1 {
		goto e
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+624))
	t = 1
	u = base.F64_add(o, bU)
	goto E
r:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(G)
	goto s
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ac, b, ad, ae, e, h, d, n, o, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, p, ap, q, r, aq, ar, as, at, au, s, t, av, aw int32
	var u, v, ax, ay, az, aA, aB, aC int32
	var c, w, x, y, i, aD, aE, aF, z, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, j, aP, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, aZ, B int64
	var a0, a1, a2, a3, a4, C, D, E, F, G, a5, a6, a7, H, I, J int64
	var a8, a9, ba, k, bb, bc, bd, be, bf, bg, K, l, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, L, f, N, O, P, Q, bu int64
	var bv, R, g, S, T, U, V, bw, bx int64
	var by, bz, bA, W, X, bB, Y, Z, bC, aa, ab, bD, bE float64
	ac = m.G0
	b = ac - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ad-(b+1024)) < 131073 {
		goto d
	}
	Fn8678(m, b+1024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 2)
	a = m.M
	d = e + h
	by = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = by
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto h
	}
	Fn10056(m, h)
	a = m.M
h:
	bz = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bz
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto i
	}
	Fn10056(m, h)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(n)
	o = e + n
	y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))))
	bA = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bA
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	Fn9870(m, b+912, b+624, b+608, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(z+-1) {
		goto j
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+912))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto e
	}
f:
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	T = 4694604725763440640
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	V = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9118(m, b+880, b+64, b+48, b+32, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn10015(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	Fn10157(m, b+1008, b+560, 721928, 5510328)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	Fn10157(m, b+992, b+544, 722080, 5510400)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	Fn10157(m, b+976, b+528, 248688, 5510472)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aO
	j = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	bB = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if 1 < uint64(j+-1) {
		goto k
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto g
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(B+-1) {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto c
	}
m:
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	O = 4694605206799777792
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	Q = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	Fn9118(m, b+800, b+432, b+416, b+400, b+384)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	Fn10015(m, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if z == 0 {
		goto f
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	ag = Fn10003(m, b+576)
	a = m.M
	if ag == 0 {
		goto f
	}
	goto e
g:
	if base.I32_wrap_i64(j) != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bB))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(al)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 0
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if aV != A {
		goto p
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+992))
	p = base.F64_gt(bC, float64(0))
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(p)
	goto b
k:
	if j == 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	ak = Fn10003(m, b+512)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto g
n:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	Fn9872(m, b+3072, b+496)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aU
	goto o
p:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
	an = Fn10149(m, b+480, b+464)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = base.B2i32(an == 1)
	goto q
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(q)
	r = e + q
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[39]))))
	bD = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	Fn10157(m, b+3072, b+352, 721928, 5510544)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	Fn10157(m, b+944, b+336, 722080, 5510616)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9120(m, b+928, 2)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn10113(m, as+5937, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(at)
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	F = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = F
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn9217(m, b+3072, b+320, b+304, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+t))) = s
	H = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(t)
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	Fn9432(m, b+3072, b+272, b+256, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	bb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	Fn9876(m, b+960, b+224, b+208, b+192, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(u)
	v = e + u
	K = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3168)))
	bE = *(*float64)(unsafe.Add(a, uint32(v)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	bh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn9876(m, b+3072, b+160, b+144, b+128, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn10004(m, l0, b+96, b+80)
	a = m.M
s:
	m.G0 = b + 3088
	return
l:
	if B == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	ap = Fn10003(m, b+448)
	a = m.M
	if ap != 0 {
		goto m
	}
	goto c
r:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto s
}
func Fn2322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, ai, aj, ak, q, k, e, z, A, al, r, B, C, am, s int64
	var D, an, E, F, t, ao, ap, aq, ar, as, at, G, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, H int64
	var u, aN, aO, I, J, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY int64
	var K, aZ, a0, a1, a2, L, N, a3, a4, a5, a6, O, P, Q, R, a7 int64
	var a8, a9, ba, n, bb, bc, bd, be, bf int64
	var bg, b, S, o, bh, bi, T, bj, bk, p, bl, bm, bn, g, bo, U int32
	var V, bp, bq, br, W, v, X, bs, Y, Z, aa, bt, w, bu, bv, x int32
	var y, bw, bx, by, bz, bA, bB, h, bC, ab, bD, ac, ad, bE, bF, ae int32
	var bG, bH, af, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, d, i, j, bW, bX, ag, ah, bY float64
	_ = bm
	c = 0
	bg = m.G0
	b = bg - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if S != 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= bh {
		goto n
	}
	q = -2251799813685248
o:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	k = int64(uint64(q)>>43) & 255
g:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(o)
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	g = bn + o
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*float64)(unsafe.Add(a, uint32(g)+24))
	j = *(*float64)(unsafe.Add(a, uint32(g)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	switch V + -1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
r:
	r = base.I64_extend_i32_u(V)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
h:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	switch U + -1 {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
u:
	s = base.I64_extend_i32_u(U)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
i:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	D = k + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	E = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(E) {
		goto w
	}
	F = E
x:
	t = F
j:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	Fn9927(m, b+608, 2, bp+4358, b+424, bo, b+408, b+392, 3, b+488)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	br = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if br != 1 {
		x = 0
		y = o
		goto y
	}
	W = o
z:
	v = l1 + 64
A:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = X
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bs == X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	au = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if au == 38 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
D:
	w = v
E:
	av = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	bu = *(*int32)(unsafe.Add(a, _consts[42]))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bv == 1 {
		goto A
	}
	x = bu
	y = W
y:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	bw = Fn9956(m, b+376, b+360, x)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	by = Fn9958(m, b+344)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(bA)+148)) = by
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn9957(m, b+576, b+328)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bw == 0 {
		goto F
	}
	if x != 2 {
		goto G
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
k:
	m.G0 = b + 640
	return
m:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	if S != 1 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	W = bj
	goto z
n:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+bi)+168))
	if !(18444492273895866367 < uint64(f)) {
		d = base.F64_reinterpret_i64(f)
		k = 1
		goto g
	}
	if f&4398046511104 == 0 {
		q = f
		goto o
	}
	T = b + 560
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = bV
	k = ai
	goto g
H:
	bk = m.G0
	p = bk - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(p))) = 33554836
	bl = *(*int32)(unsafe.Add(a, _consts[41]))
	bm = Fn9991(m, bl, 33554854, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto r
	}
I:
	al = Fn9997(m, j)
	a = m.M
	r = al
	goto h
p:
	z = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(z) {
		goto J
	}
	A = z
K:
	r = A
	goto h
J:
	A = 9221120237041090560
	goto K
t:
	if base.F64_ge(i, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto u
	}
L:
	am = Fn9997(m, i)
	a = m.M
	s = am
	goto i
s:
	B = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(B) {
		goto M
	}
	C = B
N:
	s = C
	goto i
M:
	C = 9221120237041090560
	goto N
c:
	t = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	an = Fn9997(m, d)
	a = m.M
	t = an
	goto j
w:
	F = 9221120237041090560
	goto x
a:
	return
B:
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = bt
	goto D
C:
	bW = *(*float64)(unsafe.Add(a, uint32(v)))
	Y = base.I32_trunc_sat_f64_u(bW)
	if Y != 0 {
		goto P
	}
	Z = 2
Q:
	*(*int32)(unsafe.Add(a, _consts[42])) = Z
	if Y != 0 {
		goto R
	}
	aa = l1 + 48
S:
	w = aa
	goto E
P:
	Z = 1
	goto Q
R:
	aa = v
	goto S
G:
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if u == 0 {
		goto l
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ae = base.I32_trunc_sat_f64_u(bX)
	if u != 7 {
		goto T
	}
	if ae == 0 {
		goto l
	}
T:
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = Fn10113(m, bG+4354, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bH)
	af = base.I32_wrap_i64(u)
	if af == 81 {
		goto U
	}
	if af != 72 {
		goto V
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+ae)+12))
	if bK == bI {
		goto W
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	Fn10157(m, b+560, b+168, 97256, 4386336)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	Fn9870(m, b+560, b+152, b+136, b+120)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*float64)(unsafe.Add(a, uint32(l0))) = bY
	goto k
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aK
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = y
	h = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h == 0 {
		goto d
	}
	bC = 0
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	if ab == bC {
		goto d
	}
	if uint32(h) < uint32(ab) {
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = int32(uint32(h) >> 5)
	ad = bD + ac&134217472 + ac&224
	aL = *(*int64)(unsafe.Add(a, uint32(ad)))
	aM = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aM^-1) == 0 {
		goto d
	}
X:
	bE = *(*int32)(unsafe.Add(a, _consts[46]))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+int32(uint32(h)>>9)))) = uint8(bF)
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto k
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	Fn9106(m, b+560, b+216, b+200, b+184)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	Fn10157(m, b+560, b+56, 97256, 6247824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn9870(m, b+560, b+40, b+24, b+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
U:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	Fn8778(m, b+456, b+312)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if 1 < uint64(K+-1) {
		goto Y
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+456))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto f
	}
	goto e
W:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	Fn8733(m, b+560, b+104, b+88, b+72)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn10157(m, b+560, b+280, 97256, 4386408)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn9870(m, b+560, b+264, b+248, b+232)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
Y:
	if K == 0 {
		goto e
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	bO = Fn10003(m, b+296)
	a = m.M
	if bO == 0 {
		goto e
	}
	goto f
	goto f
}
func Fn2531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, u, e, l, aj, n, s, ak, v, w, x int32
	var y, al, c, am, an, ao, ap, aq, ar, z, A, as, at, au, av, aw int32
	var d, B, ax, ay, C, D, f, E, t, F, az, aA, aB, aC, G, g int64
	var H, I, aD, aE, aF, aG, J, h, K, L, aH, aI, aJ, aK, aL, N int64
	var O, i, P, aM, o, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, Q int64
	var R, j, S, T, U, p, aX, aY, aZ, a0, a1, a2, a3, a4, q, V int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, W, X, k, Y, Z, aa, r int64
	var be, bf, bg, bh, bi, bj, bk, bl int64
	var ab, ac, ad, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by float64
	ae = m.G0
	b = ae - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(af-(b+1104)) < 131073 {
		goto c
	}
	Fn8678(m, b+1104)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto g
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 863504)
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
	C = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = C
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	Fn9121(m, b+1088, b+688, b+672, b+656)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if base.I32_wrap_i64(t) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = ad
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == 7 {
		goto i
	}
	l = u
j:
	if l == 0 {
		n = u
		goto k
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aj
k:
	if n == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[47])))
	if int32(uint32(s)>>16) != n {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ak = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	v = e + ak
	w = s & 65535
	x = 3
	y = w << (uint(x) % 32)
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(v+y+s&65528)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(x) {
		goto b
	}
	Fn10056(m, l)
	a = m.M
b:
	c = e + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	bn = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bn
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	Fn9933(m, b+3168, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = J
	bp = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bp
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = L
	bq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	Fn9933(m, b+3168, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	br = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = br
	N = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aM
	bs = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	Fn9121(m, b+1040, b+448, b+432, b+416)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	Fn9933(m, b+3168, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aV
	bt = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bt
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aW
	bu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bu
	Q = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Fn9121(m, b+3168, b+320, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn9933(m, b+3168, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a3
	bv = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bv
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a4
	bw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bw
	z = 0
	A = Fn10106(m, z, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+A))) = z
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn9933(m, b+3168, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bc
	bx = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bx
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bd
	by = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = by
	W = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = X
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn9121(m, b+3168, b+112, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aa
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	be = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9933(m, b+3168, b+64, b+48, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	m.G0 = b + 3184
	return
g:
	if B == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	ah = Fn10003(m, b+704)
	a = m.M
	if ah == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = base.I32_trunc_sat_f64_u(ad)
	goto j
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	Fn9166(m, b+3168, b+640, 861256, b+624, 5870760, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, z, c, g, an, h, p, ao, A, B, C, ap, aq int32
	var D, i, ar, j, q, as, E, F, G, at, au, av, aw, f, e, H int32
	var ax, k, r, ay, I, J, K, az, aA, aB, aC, l, s, aD, L, N int32
	var O, aE, aF, aG, aH, aI, n, t, aJ, P, Q, R, aK, aL, aM, aN int32
	var aO, o, u, aP, S, T, U, aQ, aR, aS, aT int32
	var d, aU, aV, aW, aX, V, W, aY, aZ, a0, a1, a2, a3, X, Y, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, Z, aa, ab, ac, bg int64
	var bh, ad, bi, bj, bk, bl, bm, bn, bo, v, w, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, ae, af, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, x, y, ag, ah, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, ai, aj, bZ, b0, b1 float64
	ak = m.G0
	b = ak - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(al-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU == 7 {
		goto l
	}
	g = z
m:
	if g == 0 {
		h = z
		goto n
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = an
n:
	if h == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[60])))
	if int32(uint32(p)>>16) != h {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + ao
	B = p & 65535
	C = B << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	bU = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bU
o:
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	Fn10157(m, b+576, b+416, 262944, 3258888)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aZ
	D = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto p
	}
	i = D
q:
	if i == 0 {
		j = D
		goto r
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ar
r:
	if j == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(q)>>16) != j {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + as
	F = q & 65535
	G = F << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	bW = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bW
s:
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	Fn9881(m, l0, b+384, b+368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	Fn10157(m, b+592, b+352, 97528, 3259032)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	aw = Fn10129(m, b+336, 104976, 17)
	a = m.M
	if aw != 0 {
		goto b
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba == 7 {
		goto t
	}
	f = 0
u:
	e = c + f
v:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	H = 0
	if f == H {
		k = H
		goto w
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	k = ax
w:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+3259104+k<<2&28)))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = c + ay
	J = r & 65535
	K = J << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	bY = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bY
x:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	ac = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	Fn9870(m, b+480, b+304, b+288, b+272)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(ad+-1) {
		goto y
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto g
	}
b:
	m.G0 = b + 2672
	return
a:
	return
l:
	g = base.I32_trunc_sat_f64_u(bT)
	goto m
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	Fn9162(m, b+496, b+432, 245536, 3258816)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(bV)
	goto q
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	Fn9162(m, b+496, b+400, 289056, 3258960)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto s
t:
	f = base.I32_trunc_sat_f64_u(bX)
	goto u
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	Fn9162(m, b+496, b+320, 264544, 3259104)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto x
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	if f != 0 {
		goto B
	}
	l = 0
C:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+3259176+l<<2&28)))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = c + aD
	N = s & 65535
	O = N << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bZ = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bZ
D:
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	Fn9870(m, b+560, b+224, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aG == 0 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9166(m, b+544, b+176, 111656, b+160, 3259248, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	if f != 0 {
		goto E
	}
	n = 0
F:
	if n == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3259320+n<<2&28)))
	if int32(uint32(t)>>16) != n {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = c + aJ
	Q = t & 65535
	R = Q << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	b0 = *(*float64)(unsafe.Add(a, uint32(P+R+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b0
G:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn9881(m, b+512, b+128, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aM == 0 {
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	Fn9166(m, b+496, b+96, 111688, b+80, 3259392, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	if f != 0 {
		goto H
	}
	o = 0
I:
	if o == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+3259464+o<<2&28)))
	if int32(uint32(u)>>16) != o {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = c + aP
	T = u & 65535
	U = T << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
	b1 = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b1
k:
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	ah = 4681956906070179840
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	Fn9876(m, b+496, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto v
y:
	if ad == 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	aB = Fn10003(m, b+256)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto g
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	l = aC
	goto C
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	Fn9162(m, b+496, b+240, 269176, 3259176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto D
E:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	n = aI
	goto F
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	Fn9162(m, b+496, b+144, 289032, 3259320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
H:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	o = aO
	goto I
j:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn9162(m, b+496, b+64, 245008, 3259464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, A, c, e, aw, f, r, ax, B, C, D, ay, az int32
	var E, g, aA, h, s, aB, F, G, H, aC, aD, aE, I, i, aF, j int32
	var t, aG, J, K, L, aH, aI, N, aJ, aK, aL, aM, k, O, aN, aO int32
	var l, aP, n, u, aQ, P, Q, R, aR, aS, aT, S, o, aU, p, v int32
	var aV, T, U, V, aW, aX, aY int32
	var d, aZ, a0, a1, a2, W, X, a3, a4, a5, a6, a7, a8, Y, Z, aa int64
	var ab, ac, ad, a9, ba, bb, bc, bd, be, w, x, ae, af, bf, bg, ag int64
	var bh, ah, ai, aj, ak, bi, bj, bk, bl, bm, bn, bo, bp, q, al, am int64
	var an, ao, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ap, aq, bA, bB int64
	var bC, bD, bE, bF, bG, bH, y, z, ar, as, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW float64
	at = m.G0
	b = at - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(au-(b+800)) < 131073 {
		goto b
	}
	Fn8678(m, b+800)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto i
	}
	e = A
j:
	if e == 0 {
		f = A
		goto k
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aw
k:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + ax
	C = r & 65535
	D = C << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	bN = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	Fn9881(m, b+784, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto m
	}
	g = E
n:
	if g == 0 {
		h = E
		goto o
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
o:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[63])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + aB
	G = s & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	bP = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bP
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	Fn10157(m, b+736, b+464, 214544, 3541200)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	Fn9870(m, b+672, b+448, b+432, b+416)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	I = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto q
	}
	i = I
r:
	if i == 0 {
		j = I
		goto s
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
s:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[64])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aG
	K = t & 65535
	L = K << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	bR = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bR
t:
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	ae = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	Fn9870(m, b+672, b+384, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = c + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	bS = *(*float64)(unsafe.Add(a, uint32(N)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	Fn10157(m, b+672, b+336, 376, 3541344)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	Fn8763(m, b+624, b+320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = 4688808650217619456
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	Fn9218(m, b+720, b+304, b+288, b+272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+792))
	k = 0
	O = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+O))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(O)
	if aM == k {
		goto u
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn9166(m, b+688, b+256, 127048, b+240, 3541416, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	ao = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	bq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn9924(m, b+672, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto v
	}
	l = 0
w:
	if l == 0 {
		n = k
		goto x
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aP
x:
	if n == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[65])))
	if int32(uint32(u)>>16) != n {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aQ
	Q = u & 65535
	R = Q << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	bU = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bU
y:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+752, b+112, 214584, 3541560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	Fn9881(m, b+672, b+96, b+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto z
	}
	o = S
A:
	if o == 0 {
		p = S
		goto B
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aU
B:
	if p == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[66])))
	if int32(uint32(v)>>16) != p {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + aV
	U = v & 65535
	V = U << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	bW = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bW
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	ar = 4681489613628375040
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		m.G0 = b + 2848
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bM)
	goto j
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	Fn9162(m, b+672, b+528, 244960, 3541056)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bO)
	goto n
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	Fn9162(m, b+672, b+480, 268120, 3541128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bQ)
	goto r
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	Fn9162(m, b+672, b+400, 268080, 3541272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto t
u:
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
	l = base.I32_trunc_sat_f64_u(bT)
	goto w
f:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	Fn9162(m, b+672, b+128, 268120, 3541488)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto y
z:
	o = base.I32_trunc_sat_f64_u(bV)
	goto A
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	Fn9162(m, b+672, b+64, 245008, 3541632)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, e, d, c, ae, n, af, ag, ah, o, ai, f, aj int32
	var ak, al, p, am, an, ao, ap, q, aq, ar, as, r, s, at, au, av int32
	var aw, ax, ay, az, l, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var g, t, u, v, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, w, h, x, y, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var z, i, A, B, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, C, j int64
	var D, E, bi, bj, bk, bl, bm, bn, bo, bp, F, G, H, k, I, J int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, K, bz, bA, L, N, O, P int64
	var Q, R, S, T, U, bB, bC, V, W, bD, bE, bF, bG, X int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, aa, bP float64
	ab = m.G0
	b = ab - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+864)) < 131073 {
		goto b
	}
	Fn8678(m, b+864)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 4)
	a = m.M
	c = e + d
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bH
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bI
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	n = e + ae
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))))
	bJ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	aK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	Fn10157(m, b+816, b+608, 127168, 5595720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	Fn9876(m, b+800, b+592, b+576, b+560, b+544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	o = e + ah
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	bK = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bK
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	Fn10157(m, b+800, b+528, 721928, 5595792)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn10113(m, f+6265, d)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	x = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	Fn9933(m, b+800, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	p = e + al
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	bL = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bL
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	Fn10157(m, b+800, b+432, 721928, 5596224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a7
	an = Fn10113(m, f+6267, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	A = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(an)
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	Fn9933(m, b+800, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + ap
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	bM = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bM
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	Fn10157(m, b+800, b+336, 721928, 5596656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	ar = Fn10113(m, f+6269, d)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	D = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	Fn9933(m, b+800, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(r)
	s = e + r
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[69]))))
	bN = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn10157(m, b+672, b+240, 721928, 5597376)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	au = Fn10113(m, f+6272, d)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	I = 4683978083319939072
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(au)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn9933(m, b+672, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	Fn10157(m, b+848, b+144, 149184, 5598528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if ax != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	bO = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ay = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bO))))
	Y = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Y
	aa = Y
g:
	l = base.F64_eq(aa, float64(1))
c:
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(l)
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	Fn10157(m, b+672, b+112, 149184, 5598600)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn9878(m, b+672, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn10157(m, b+672, b+64, 721928, 5598672)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn10157(m, b+800, b+48, 455464, 5598744)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+800))
	U = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bP
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	Fn10157(m, b+672, b+32, 721928, 5598816)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	aG = Fn10113(m, f+6276, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aH != 0 {
		goto i
	}
	Fn10017(m, 42, 96824)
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
j:
	if base.I32_wrap_i64(K) != 1 {
		l = 0
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(Z) == 1)
	goto c
f:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	Fn9872(m, b+832, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+832))
	K = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if K != 1 {
		goto j
	}
	aa = Z
	goto g
i:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn9166(m, b+672, b+16, 244040, b, 5600328, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2912
	return
}
func Fn4379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	R = *(*int32)(unsafe.Add(a, _consts[3]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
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
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if s != 0 {
		goto i
	}
	ak = Fn10115(m, 553600)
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
	Fn9394(m, b+2992, b+160, 2333976, b+144)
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
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if t != 0 {
		goto k
	}
	an = Fn10115(m, 553632)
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
	Fn9394(m, b+2992, b+128, 2334048, b+112)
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
	au = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	av = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	Fn10157(m, b+928, b+592, 316032, 4487568)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	Fn10157(m, b+896, b+576, 316360, 4487640)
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
	aN = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	Fn10157(m, b+2992, b+336, 97312, 4487856)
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
	Fn10157(m, b+864, b+320, 97328, 4487928)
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
	aA = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	Fn10157(m, b+2992, b+544, 316032, 4487712)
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
	Fn10157(m, b+864, b+528, 316360, 4487784)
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
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, B, c, l, an, n, s, ao, C, D, E, ap, aq int32
	var ar, as, at, au, av, t, F, G, f, H, u, aw, ax, ay, I, az int32
	var aA, aB, aC, J, o, aD, p, v, aE, K, L, N, aF, O, P, g int32
	var Q, w, aG, aH, aI, R, aJ, aK, aL, aM, aN, aO int32
	var j, aP, aQ, aR, aS, S, T, aT, aU, U, aV, aW, V, aX, aY, W int64
	var X, Y, aZ, a0, a1, a2, h, a3, x, Z, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, k, bi, bj, bk, bl, aa, bm, i int64
	var bn, y, ab, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, q, r, bC, bD, bE, bF, bG, bH, bI, ac, bJ, bK, bL, bM int64
	var bN, bO, ad, ae, bP, bQ, bR, z, d, bS, bT, af, bU, e, bV, bW float64
	var bX, bY, ag, bZ, A, ah, ai, aj float64
	ak = m.G0
	b = ak - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(al-(b+608)) < 131073 {
		goto i
	}
	Fn8678(m, b+608)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aP == 7 {
		goto u
	}
	l = B
v:
	if l == 0 {
		n = B
		goto w
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = an
w:
	if n == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[75])))
	if int32(uint32(s)>>16) != n {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	C = c + ao
	D = s & 65535
	E = D << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	bO = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bO
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	Fn9900(m, b+592, b+416, b+400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(U+-1) {
		goto y
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto k
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
z:
	m.G0 = b + 2656
	return
a:
	return
u:
	l = base.I32_trunc_sat_f64_u(bN)
	goto v
j:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	Fn9162(m, b+528, b+432, 450064, 3987456)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto x
k:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	if V != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	bP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	as = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bP))))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(as)
	t = b + 576
l:
	bR = *(*float64)(unsafe.Add(a, uint32(t)))
	z = base.F64_add(bR, float64(-1))
B:
	if base.F64_ge(z, float64(0)) == 0 {
		goto b
	}
	F = base.I32_wrap_i64(V)
	d = z
C:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = d
	if F != 72 {
		goto D
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(d)
E:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+592))
	H = base.I32_trunc_sat_f64_u(bS)
	u = c + H
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aw) <= uint32(f) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ax) <= uint32(f) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+ay+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	k = 1
	e = base.F64_reinterpret_i64(h)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	J = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto G
	}
	o = J
H:
	if o == 0 {
		p = J
		goto I
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aD
I:
	if p == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+3987528+p<<2&28)))
	if int32(uint32(v)>>16) != p {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	K = c + aE
	L = v & 65535
	N = L << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bW = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bW
J:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	O = base.I32_wrap_i64(aa)
	if O != 72 {
		goto K
	}
	if k != 1 {
		goto g
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_u(e)
L:
	if 2147483646 < uint32(g) {
		goto r
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto r
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Q = base.I32_trunc_sat_f64_u(bX)
	w = c + Q
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aG) <= uint32(g) {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aH) <= uint32(g) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+aI+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto M
	}
	q = 1
	A = base.F64_reinterpret_i64(i)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = A
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	Fn9876(m, b+464, b+64, b+48, b+32, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(ac+-1) {
		goto N
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto h
	}
t:
	aj = base.F64_add(d, float64(-1))
	if base.F64_ge(aj, float64(0)) != 0 {
		d = aj
		goto C
	}
	goto b
y:
	if U == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	ar = Fn10003(m, b+384)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto k
A:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	Fn9872(m, b+576, b+368)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if base.I32_wrap_i64(W) != 4 {
		goto O
	}
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Fn9070(m, b+528, 1, b+336, b+320)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	z = bQ
	goto B
O:
	if W == 1 {
		t = b + 576
		goto l
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	Fn9067(m, b+528, b+352)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = b + 528
	goto l
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+528))
	k = bh
	e = bU
	goto o
D:
	if F&-129 != 67 {
		goto P
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	Fn9060(m, b+528, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	G = 0
R:
	f = G
	goto E
Q:
	G = -1
	goto R
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	Fn9878(m, b+528, b+240, b+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(H)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	Fn9424(m, b+528, b+208, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
F:
	if h&4398046511104 == 0 {
		goto S
	}
	I = b + 528
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+528))
	x = a3
	af = bT
T:
	if base.I32_wrap_i64(x) != 0 {
		k = x
		e = af
		goto o
	}
	goto c
S:
	x = int64(uint64(h)>>43) & 255
	af = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto T
P:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	Fn9878(m, b+528, b+304, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
G:
	o = base.I32_trunc_sat_f64_u(bV)
	goto H
p:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	Fn9162(m, b+528, b+192, 448304, 3987528)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto J
f:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	q = bB
	A = bZ
	goto s
g:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	Fn9878(m, b+528, b+144, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
K:
	if O&-129 != 67 {
		goto g
	}
	if k != 1 {
		goto g
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9060(m, b+528, b+176, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
q:
	if base.F64_gt(e, float64(0)) != 0 {
		goto U
	}
	P = 0
V:
	g = P
	goto L
U:
	P = -1
	goto V
r:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn9878(m, b+528, b+112, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(Q)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	Fn9424(m, b+528, b+80, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
M:
	if i&4398046511104 == 0 {
		goto W
	}
	R = b + 528
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	y = bn
	ag = bY
X:
	if base.I32_wrap_i64(y) != 0 {
		q = y
		A = ag
		goto s
	}
	goto d
W:
	y = int64(uint64(i)>>43) & 255
	ag = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto X
h:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto z
N:
	if ac == 0 {
		goto t
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	aO = Fn10003(m, b)
	a = m.M
	if aO == 0 {
		goto t
	}
	goto h
	goto h
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, an, n, ao, f, e, ap, aq, ar, o, as, at int32
	var au, p, av, aw, ax, ay, q, az, aA, aB, r, aC, aD, s, aE, aF int32
	var aG, aH, t, aI, aJ, aK, u, aL, aM, aN, v, aO, aP, aQ, aR, w int32
	var x, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0 int32
	var y, a1, a2, z, a3, a4, a5, a6, a7, a8, A, B, a9, ba, C, D int64
	var bb, bc, E, bd, be, F, bf, bg, G, H, bh, bi, I, J, bj, bk int64
	var K, L, bl, bm, N, O, bn, bo, P, bp, bq, br, Q, bs, bt, R int64
	var S, bu, bv, T, U, bw, bx, V, by, bz, W, bA, bB, bC, bD, bE int64
	var X, bF, bG, Y, bH, Z, aa, g, bI, bJ, bK, bL, ab, bM, bN, bO int64
	var bP int64
	var j, ac, ad, d, bQ, ae, af, ag, ah, bR, h, k, bS, l, ai, c float64
	aj = m.G0
	b = aj - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ak-(b+736)) < 131073 {
		goto g
	}
	Fn8678(m, b+736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
g:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	Fn5375(m, b+2784, b+496)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(z+-1) {
		goto q
	}
	j = float64(0)
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_gt(ac, j)|base.F64_lt(ac, j) != 1 {
		c = j
		goto a
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	n = *(*int32)(unsafe.Add(a, _consts[1]))
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	Fn10157(m, b+2784, b+464, 97528, 3983568)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ad
	d = float64(0)
	f = base.I32_wrap_i64(A)
	if f|128 != 195 {
		c = d
		goto a
	}
	e = n + base.I32_trunc_sat_f64_u(ad)
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ap + -10 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		c = d
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 11:
		goto z
	case 15:
		goto A
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2800
	return
b:
	return
d:
	c = float64(0)
	goto a
q:
	if z == 0 {
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	an = Fn10003(m, b+480)
	a = m.M
	if an == 0 {
		goto d
	}
	goto r
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aY != 7 {
		goto B
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto c
	}
B:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn5374(m, b+2784, l1, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(ab+-1) {
		goto C
	}
	l = float64(0)
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_gt(ai, l)|base.F64_lt(ai, l) == 1 {
		c = l
		goto a
	}
c:
	if base.I32_wrap_i64(g) != 0 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		c = k
		goto a
	}
D:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = h
	goto s
h:
	bR = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = aa
	h = bR
	k = ah
	goto e
i:
	aa = Z
	ah = float64(0)
	goto h
j:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	Fn10157(m, b+2784, b+336, 141216, 3983712)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bH
	Z = Y
	goto i
k:
	g = 0
	h = float64(0)
	k = ag
	goto e
f:
	ag = base.F64_convert_i32_u(i)
	goto k
E:
	if base.I32_wrap_i64(X) != 1 {
		i = 0
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(ae) == 60)
	goto f
l:
	i = base.F64_eq(af, float64(60))
	goto f
m:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	Fn9869(m, b+2784, b+144, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	X = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if X != 1 {
		goto E
	}
	af = ae
	goto l
w:
	if f != 195 {
		goto F
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	w = aQ
G:
	x = w & 65535
	switch x + -84 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if x != 65 {
		c = d
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	R = 4681471471686516736
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	aS = Fn10130(m, b+400, b+384)
	a = m.M
	if aS == 0 {
		c = d
		goto a
	}
	goto j
n:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	Fn10157(m, b+672, b+256, 131176, 3983640)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aa = br
	ah = float64(0)
	goto h
y:
	if f != 195 {
		goto J
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	v = aM
K:
	if v != 76 {
		c = d
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	P = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	aO = Fn10130(m, b+320, b+304)
	a = m.M
	if aO == 0 {
		c = d
		goto a
	}
	goto n
x:
	if f != 195 {
		goto L
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	u = aJ
M:
	if u != 66 {
		c = d
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	N = 4681477519000469504
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	aL = Fn10130(m, b+288, b+272)
	a = m.M
	if aL == 0 {
		c = d
		goto a
	}
	goto n
A:
	if f != 195 {
		goto N
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	t = aG
O:
	if t != 84 {
		c = d
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	K = 4681786481767874560
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	aI = Fn10130(m, b+240, b+224)
	a = m.M
	if aI == 0 {
		goto d
	}
	g = 0
	h = float64(0)
	k = float64(1)
	goto e
o:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD != 195 {
		goto m
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = n + base.I32_trunc_sat_f64_u(bQ)
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if aE < 1 {
		goto m
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	af = base.F64_convert_i32_u(aF)
	goto l
z:
	if f != 195 {
		goto P
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	r = aA
Q:
	if r != 84 {
		c = d
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	I = 4681754595930669056
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	aC = Fn10130(m, b+208, b+192)
	a = m.M
	if aC == 0 {
		c = d
		goto a
	}
	goto o
v:
	if f != 195 {
		goto R
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	q = ax
S:
	if q != 84 {
		c = d
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	G = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	az = Fn10130(m, b+176, b+160)
	a = m.M
	if az == 0 {
		c = d
		goto a
	}
	goto o
p:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	aw = Fn10129(m, b+48, 127440, 1)
	a = m.M
	ag = base.F64_convert_i32_s(aw)
	goto k
u:
	if f != 195 {
		goto T
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = at
U:
	if p != 74 {
		c = d
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	E = 4681768339826016256
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	av = Fn10130(m, b+112, b+96)
	a = m.M
	if av == 0 {
		c = d
		goto a
	}
	goto p
t:
	if f != 195 {
		goto V
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = aq
W:
	if o != 74 {
		c = d
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	C = 4681761193000435712
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	as = Fn10130(m, b+80, b+64)
	a = m.M
	if as == 0 {
		c = d
		goto a
	}
	goto p
V:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	o = ar
	goto W
T:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = au
	goto U
R:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	q = ay
	goto S
P:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	r = aB
	goto Q
N:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	t = aH
	goto O
L:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	u = aK
	goto M
J:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	v = aN
	goto K
F:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	w = aR
	goto G
H:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	V = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	aU = Fn10130(m, b+448, b+432)
	a = m.M
	if aU == 0 {
		c = d
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	Fn10157(m, b+2784, b+416, 133880, 3983784)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
	Z = W
	goto i
I:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	T = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	aT = Fn10130(m, b+368, b+352)
	a = m.M
	if aT == 0 {
		c = d
		goto a
	}
	goto j
C:
	if ab == 0 {
		goto c
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	a0 = Fn10003(m, b)
	a = m.M
	if a0 != 0 {
		c = d
		goto a
	}
	goto c
	goto c
}
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, d, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ int32
	var c, h, aK, aL, i, aM, aN, j, k, aO, aP, aQ, aR, aS, aT, l int64
	var aU, aV, aW, aX, aY, n, o, aZ, a0, p, q, a1, a2, a3, a4, r int64
	var a5, a6, a7, a8, e, a9, s, t, ba, bb, u, v, w, x, bc, bd int64
	var y, be, bf, z, A, bg, bh, B, C, D, E, bi, bj, F, bk, bl int64
	var G, H, bm, bn, bo, bp, I, bq, br, J, K, bs, bt, f, bu, bv int64
	var bw, L, N, bx, by, bz, bA, bB, bC int64
	var O, bD, P, bE, Q, R, bF, S, T, U, V, W, X, Y, bG, Z float64
	var aa float64
	ab = m.G0
	b = ab - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+784)) < 131073 {
		goto g
	}
	Fn8678(m, b+784)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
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
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if h == 72 {
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	Fn9872(m, b+2848, b+544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if i == 1 {
		goto s
	}
	if base.I32_wrap_i64(i) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto d
	}
h:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	Fn9872(m, b+2848, b+528)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = k
	if j != k {
		goto t
	}
	if base.F64_gt(P, float64(0)) == 0 {
		goto e
	}
u:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	Fn9872(m, b+768, b+480)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4611686018427387904
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if aU != l {
		goto w
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_le(bE, float64(2)) != 0 {
		goto i
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 2864
	return
a:
	return
j:
	if h != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(bF))))
	S = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = S
	U = S
y:
	if base.F64_eq(U, float64(1)) != 0 {
		goto k
	}
l:
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	Fn9878(m, b+2848, b+320, b+304)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	Fn10157(m, b+2848, b+288, 104176, 5396856)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	Fn9881(m, b+608, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(F+-1) {
		goto z
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+608))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
r:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(bD))))
	if g == af {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(g)
	goto v
s:
	if base.F64_ne(O, float64(0)) != 0 {
		goto h
	}
	goto d
t:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	ai = Fn10149(m, b+512, b+496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 1 {
		goto e
	}
	goto u
i:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	Fn9878(m, b+2848, b+432, b+416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	Fn10157(m, b+752, b+400, 214592, 5396640)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	Fn10157(m, b+736, b+384, 127912, 5396712)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	Fn7450(m, b+2848, b, b+368)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(r+-1) {
		goto A
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto f
	}
	goto j
w:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	al = Fn10149(m, b+464, b+448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 < al {
		goto e
	}
	goto i
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	if r == 0 {
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	ar = Fn10003(m, b+352)
	a = m.M
	if ar != 0 {
		goto j
	}
	goto f
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn9878(m, b+2848, b+80, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn10157(m, b+2848, b+48, 106976, 5396784)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn9881(m, b+640, b+32, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(y+-1) {
		goto B
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+640))
	W = float64(0)
	d = base.F64_gt(V, W) | base.F64_lt(V, W) ^ 1
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	goto b
C:
	if base.I32_wrap_i64(e) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(T) != 1 {
		goto l
	}
	goto k
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	Fn9872(m, b+2848, b+336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	T = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if e != 1 {
		goto C
	}
	U = T
	goto y
B:
	if base.B2i32(y == 0) != 0 {
		d = 1
		goto o
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	ay = Fn10003(m, b)
	a = m.M
	d = base.B2i32(ay == 0)
	goto o
m:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Fn9878(m, b+720, b+224, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	Fn10157(m, b+704, b+192, 214592, 5396928)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if I == 0 {
		goto p
	}
	if I != 7 {
		goto D
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto p
	}
D:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	Fn10157(m, b+688, b+176, 368, 5397000)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	J = 4691199125935357952
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn9889(m, b+2848, b+160, b+144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bu
	if 1 < uint64(f+-1) {
		goto E
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto c
	}
q:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto b
z:
	if F == 0 {
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	aC = Fn10003(m, b+240)
	a = m.M
	if aC == 0 {
		goto n
	}
	goto m
p:
	Fn10017(m, 42, 96968)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 4693974705600724992
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9889(m, b+2848, b+112, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	goto q
E:
	if f == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	aH = Fn10003(m, b+128)
	a = m.M
	if aH != 0 {
		goto q
	}
	goto c
	goto c
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, F, e, g, az, h, t, aA, G, H, I int32
	var aB, aC, aD, aE, aF, J, f, i, aG, j, u, aH, K, L, N, aI int32
	var aJ, aK, aL, c, O, k, aM, l, v, aN, P, Q, R, aO, aP, S int32
	var n, aQ, o, w, aR, T, U, V, aS, aT, W, p, aU, q, x, aV int32
	var X, Y, Z, aW, aX, aa, r, aY, s, y, aZ, ab, ac, ad, a0, a1 int32
	var a2, a3 int32
	var d, ae, af, a4, a5, ag, a6, a7, a8, a9, ba, bb, bc, bd, ah, ai int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, aj, ak, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, z, A, bA, bB, bC, bD, bE, bF int64
	var bG, bH, al, bI, am, bJ, bK, an, bL, bM, bN, bO, bP, bQ, B, C int64
	var ao, ap, bR, bS, bT, bU, bV, bW, bX, bY, D, E, aq, ar, bZ, b0 int64
	var b1, b2 int64
	var as, at, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce float64
	au = m.G0
	b = au - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(av-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	ae = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	Fn9906(m, b+544, b+448, b+432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ag+-1) {
		goto l
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+544))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto c
	}
d:
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto m
	}
	i = J
n:
	if i == 0 {
		j = J
		goto o
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = aG
o:
	if j == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[76])))
	if int32(uint32(u)>>16) != j {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	K = f + aH
	L = u & 65535
	N = L << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	b6 = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b6
p:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	Fn9881(m, b+560, b+304, b+288)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto q
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	Fn9166(m, b+608, b+272, 133880, b+256, 3261912, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = f
r:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	O = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto s
	}
	k = O
t:
	if k == 0 {
		l = O
		goto u
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aM
u:
	if l == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[77])))
	if int32(uint32(v)>>16) != l {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + aN
	Q = v & 65535
	R = Q << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	b8 = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b8
v:
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	Fn9870(m, b+512, b+224, b+208, b+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE == 7 {
		goto w
	}
	n = S
x:
	if n == 0 {
		o = S
		goto y
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aQ
y:
	if o == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[78])))
	if int32(uint32(w)>>16) != o {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + aR
	U = w & 65535
	V = U << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	ca = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ca
z:
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	if base.I32_wrap_i64(al) == 0 {
		goto A
	}
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn9166(m, b+592, b+160, 263568, b+144, 3262128, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	W = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto B
	}
	p = W
C:
	if p == 0 {
		q = W
		goto D
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aU
D:
	if q == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[79])))
	if int32(uint32(x)>>16) != q {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + aV
	Y = x & 65535
	Z = Y << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	cc = *(*float64)(unsafe.Add(a, uint32(X+Z+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cc
E:
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	ao = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn9870(m, b+512, b+112, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	aa = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto F
	}
	r = aa
G:
	if r == 0 {
		s = aa
		goto H
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = aY
H:
	if s == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[80])))
	if int32(uint32(y)>>16) != s {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ab = c + aZ
	ac = y & 65535
	ad = ac << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	ce = *(*float64)(unsafe.Add(a, uint32(ab+ad+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ce
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	aq = 4681905229023674368
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
A:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba == 7 {
		goto I
	}
	g = F
J:
	if g == 0 {
		h = F
		goto K
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = az
K:
	if h == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[81])))
	if int32(uint32(t)>>16) != h {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	G = e + aA
	H = t & 65535
	I = H << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	b4 = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b4
L:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn9881(m, b+576, b+384, b+368)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aD == 0 {
		goto M
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	Fn9166(m, b+512, b+352, 133880, b+336, 3261768, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = e
	goto r
l:
	if ag == 0 {
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	ay = Fn10003(m, b+416)
	a = m.M
	if ay == 0 {
		goto d
	}
	goto c
I:
	g = base.I32_trunc_sat_f64_u(b3)
	goto J
k:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	Fn9162(m, b+512, b+400, 289192, 3261696)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto L
M:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = base.I32_trunc_sat_f64_u(b5)
	goto n
e:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	Fn9162(m, b+512, b+320, 277096, 3261840)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto p
s:
	k = base.I32_trunc_sat_f64_u(b7)
	goto t
f:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	Fn9162(m, b+512, b+240, 289144, 3261984)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto v
w:
	n = base.I32_trunc_sat_f64_u(b9)
	goto x
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	Fn9162(m, b+512, b+176, 245536, 3262056)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto z
B:
	p = base.I32_trunc_sat_f64_u(cb)
	goto C
h:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	Fn9162(m, b+512, b+128, 268080, 3262200)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto E
F:
	r = base.I32_trunc_sat_f64_u(cd)
	goto G
i:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn9162(m, b+512, b+64, 245008, 3262272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, ao, ap, d, c, aq, ar, e, as, l, u, at, A int32
	var B, C, D, au, av, aw, n, v, ax, E, F, G, H, ay, az, aA int32
	var aB, aC, w, I, aD, aE, k, aF, o, x, aG, J, K, L, N, aH int32
	var aI, aJ, aK int32
	var p, O, aL, aM, P, f, Q, R, aN, aO, aP, aQ, S, T, g, U int64
	var q, V, aR, aS, aT, aU, W, X, h, Y, y, aV, aW, aX, aY, aZ int64
	var a0, Z, aa, i, ab, a1, r, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, ac, ad, j, ae, af, ag, s, bc, bd, be, bf, bg, bh, bi, bj int64
	var t, ah, bk, bl, bm, bn, bo, bp, bq, br, ai, bs, bt, bu, bv, bw int64
	var bx int64
	var aj, ak, by, bz, z, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ float64
	al = m.G0
	b = al - 3040
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(am-(b+960)) < 131073 {
		goto c
	}
	Fn8678(m, b+960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(O+-1) {
		goto k
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 882896)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ap = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	by = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = by
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	bz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	Fn9933(m, b+3024, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = S
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	Fn8869(m, b+944, b+512, b+496, b+480)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if base.I32_wrap_i64(q) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = z
	if q == 7 {
		goto m
	}
	e = 0
n:
	if e == 0 {
		l = ap
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	l = as
o:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[84])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+952))
	at = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	A = d + at
	B = u & 65535
	C = 3
	D = B << (uint(C) % 32)
	bA = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(A+D+u&65528)+8)) = bA
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < uint32(C) {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	W = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	Fn8869(m, b+3024, b+432, b+416, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = z
	if e != 0 {
		goto p
	}
	n = 0
q:
	if n == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[85])))
	if int32(uint32(v)>>16) != n {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	E = d + ax
	F = v & 65535
	G = 3
	H = F << (uint(G) % 32)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(E+H+v&65528)+8)) = bB
	*(*uint8)(unsafe.Add(a, uint32(E+F+H&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(G) {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a0
	bC = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bC
	Z = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	bD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	Fn8869(m, b+896, b+352, b+336, b+320)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	Fn9933(m, b+3024, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	bE = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bE
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bb
	bF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bF
	ac = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn8869(m, b+3024, b+224, b+208, b+192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	bc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9933(m, b+3024, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bi
	bG = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bG
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	bH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bH
	w = 0
	I = Fn10106(m, w, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+I))) = w
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	Fn9933(m, b+3024, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto r
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if br == 7 {
		goto s
	}
	k = 0
t:
	if k == 0 {
		o = w
		goto u
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	o = aF
u:
	if o == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[92])))
	if int32(uint32(x)>>16) != o {
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	J = d + aG
	K = x & 65535
	L = 3
	N = K << (uint(L) % 32)
	bJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(J+N+x&65528)+8)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(J+K+N&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(L) {
		goto b
	}
	Fn10056(m, k)
	a = m.M
b:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 3040
	return
k:
	if O == 0 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	ao = Fn10003(m, b+608)
	a = m.M
	if ao == 0 {
		goto e
	}
	goto d
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = base.I32_trunc_sat_f64_u(z)
	goto n
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	Fn9166(m, b+3024, b+464, 873336, b+448, 5997408, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
p:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	n = aw
	goto q
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	Fn9166(m, b+3024, b+384, 878728, b+368, 5997480, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
s:
	k = base.I32_trunc_sat_f64_u(bI)
	goto t
j:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn9166(m, b+3024, b+16, 874088, b, 5997552, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, aj, ak, l, al, u, am, an, ao, ap, aq int32
	var e, d, v, f, ar, g, n, as, w, x, y, at, au, av, aw, ax int32
	var ay, z, h, az, i, o, aA, A, B, C, aB, aC, aD, p, D, aE int32
	var aF, aG, aH, aI, aJ, q, E, aK, aL, aM, aN int32
	var c, F, G, aO, aP, H, aQ, aR, aS, aT, aU, aV, I, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, J, K, a6, a7, j, L, a8, a9, ba int64
	var bb, r, s, bc, bd, be, bf, bg, bh, bi, bj, N, bk, bl, bm, O int64
	var P, bn, bo, bp, bq, br, bs, bt, bu, Q, R, S, T, bv, bw, U int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, V, W int64
	var bL, bM int64
	var t, X, Y, Z, aa, bN, bO, bP, ab, bQ, bR, ac, ad, k float64
	ae = m.G0
	b = ae - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(af-(b+768)) < 131073 {
		goto e
	}
	Fn8678(m, b+768)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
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
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	G = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	Fn9906(m, b+640, b+480, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(H+-1) {
		goto l
	}
	t = float64(0)
	X = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(X, t)|base.F64_lt(X, t) == 1 {
		goto f
	}
	k = t
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2816
	return
a:
	return
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	Fn10157(m, b+736, b+432, 146936, 3452208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(I+-1) {
		goto n
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto c
	}
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	Fn10157(m, b+608, b+368, 146680, 3452352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	ap = Fn10129(m, b+352, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(ap)
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	Fn10157(m, b+608, b+336, 146936, 3452424)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	if j == 0 {
		goto h
	}
	if j != 7 {
		goto o
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto h
	}
o:
	e = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+v))) = e
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto p
	}
	f = e
q:
	if f == 0 {
		g = e
		goto r
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ar
r:
	if g == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[93])))
	if int32(uint32(n)>>16) != g {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	w = d + as
	x = n & 65535
	y = x << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	bP = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bP
s:
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	ab = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ab
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn9870(m, b+576, b+304, b+288, b+272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn9212(m, b+608, b+256, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ab
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	Fn9899(m, b+608, b+224, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if ax == 0 {
		goto t
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = O
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Fn9166(m, b+608, b+192, 46288, b+176, 3452568, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	z = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br == 7 {
		goto u
	}
	h = z
v:
	if h == 0 {
		i = z
		goto w
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = az
w:
	if i == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[94])))
	if int32(uint32(o)>>16) != i {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	A = d + aA
	B = o & 65535
	C = B << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	bR = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bR
x:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	T = 4688824455697268736
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	Fn9870(m, b+528, b+144, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(U+-1) {
		goto y
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto d
	}
k:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	q = 0
	E = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+E))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(E)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aK == q {
		goto m
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn9166(m, b+608, b+48, 146384, b+32, 3452784, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
z:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9166(m, b+608, b+16, 146776, b, 3452856, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = float64(1)
	goto b
l:
	Y = float64(0)
	if H == 0 {
		k = Y
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	ai = Fn10003(m, b+448)
	a = m.M
	if ai == 0 {
		k = Y
		goto b
	}
	goto f
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	l = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al+u))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(u)
	am = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if am == l {
		goto B
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	Fn9166(m, b+688, b+400, 146936, b+384, 3452280, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
n:
	if I == 0 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	ak = Fn10003(m, b+416)
	a = m.M
	if ak != 0 {
		goto g
	}
	goto c
p:
	f = base.I32_trunc_sat_f64_u(bO)
	goto q
i:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	Fn9162(m, b+608, b+320, 280072, 3452496)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto s
u:
	h = base.I32_trunc_sat_f64_u(bQ)
	goto v
j:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn9162(m, b+608, b+160, 245184, 3452640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto x
d:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bA
	p = 0
	D = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(D)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aE == p {
		goto A
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	Fn9166(m, b+608, b+80, 146424, b+64, 3452712, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto z
y:
	if U == 0 {
		goto k
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	aD = Fn10003(m, b+96)
	a = m.M
	if aD == 0 {
		goto k
	}
	goto d
	goto d
}
func Fn9364(m *base.Module) int32 {
	b := m.M
	var ak, a, f, g, al, am, d, c, h, i, j, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, k int32
	var l, n, o, p, q, aG, r, s, t, u, aH, aI, v, w, x, e int64
	var y, aJ, aK, z, A, B, C, aL, aM, D, E, F, G, aN, aO, H int64
	var I, J, K, aP, aQ, L, N, O, P, aR, aS, Q, R, S, T, aT int64
	var aU, U, V, W, X, aV, aW, Y, Z, aa, ab, aX, aY, ac, ad, ae int64
	var af, aZ, a0, ag, ah, a1, a2, ai, aj, a3, a4, a5, a6 int64
	_ = aC
	ak = m.G0
	a = ak - 1072
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[95]))
	if f != 0 {
		k = f
		goto b
	}
	g = 0
	al = *(*int32)(unsafe.Add(b, _consts[1]))
	am = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
	d = Fn10049(m, am, 7)
	b = m.M
	c = al + d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(g)
	h = d + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[95])) = d
	an = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(an)
	*(*int32)(unsafe.Add(b, uint32(c))) = 1048576
	ao = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(ao)
	l = 4680889280279609344
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = l
	n = 4678997020768206848
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(d)
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aG
	Fn9338(m, a+1008, a+608, a+592, a+576, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	r = 4679000319303090176
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = s
	t = 4680890379791237120
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = u
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aI
	Fn9338(m, a+1008, a+560, a+544, a+528, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = 4658270127073001472
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = w
	x = 4680888180767981568
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = x
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e
	y = 4680888730523795456
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aK
	Fn9341(m, a+1008, a+512, a+496, a+480, a+464, 3)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 4679009115396112384
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = A
	B = 4680889830035423232
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aM
	Fn9338(m, a+1008, a+448, a+432, a+416, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	F = 4680891479302864896
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = G
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aO
	Fn9338(m, a+1008, a+400, a+384, a+368, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 4679021210024017920
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = I
	J = 4680890929547051008
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = K
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aQ
	Fn9338(m, a+1008, a+352, a+336, a+320, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = N
	O = 4680892029058678784
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = P
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aS
	Fn9338(m, a+1008, a+304, a+288, a+272, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = 4679033304651923456
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = R
	S = 4680885981744726016
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aU
	Fn9338(m, a+1008, a+256, a+240, a+224, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = 4679036603186806784
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	W = 4680886531500539904
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aW
	Fn9338(m, a+1008, a+208, a+192, a+176, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Y = 4679039901721690112
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Z
	aa = 4680887081256353792
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ab
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aY
	Fn9338(m, a+1008, a+160, a+144, a+128, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ac = 4679043200256573440
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ad
	ae = 4680887631012167680
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a0
	Fn9338(m, a+1008, a+112, a+96, a+80, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ag
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	Fn9306(m, a+1008, a+64, a+48)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4635329916471083008
	aB = *(*int32)(unsafe.Add(b, _consts[97]))
	if aB != 0 {
		goto e
	}
	aC = Fn9363(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ai
	aj = 4680771632535437312
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aj
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a6
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ai
	Fn9338(m, a+1008, a+32, a+16, a, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, _consts[95]))
	k = aF
b:
	m.G0 = a + 1072
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9378(m *base.Module) int32 {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var c, d, e, f, g, aF, aG, aH, aI, h, i, aJ, aK, aL, aM, j int64
	var k, aN, aO, aP, aQ, l, n, aR, aS, aT, aU, o, p, aV, aW, aX int64
	var aY, q, r, aZ, a0, a1, a2, s, t, a3, a4, a5, a6, u, v, a7 int64
	var a8, a9, ba, w, x, bb, bc, bd, be, y, z, bf, bg, bh, bi, A int64
	var B, bj, bk, bl, bm, C, D, bn, bo, bp, bq, E, F, br, bs, bt int64
	var bu, G, H, bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, bD int64
	var bE, bF, bG, N, O, P, Q, bH, bI, R, bJ, bK, bL, bM, bN int64
	S = m.G0
	a = S - 1248
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	T = *(*int32)(unsafe.Add(b, _consts[98]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = 1
	d = 4680776030581948416
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	Fn9295(m, a+1232, a+864)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	g = 4679292789396078592
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	V = 0
	aH = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	Fn9136(m, a+1184, a+848, a+832, a+816, V)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 4679294438663520256
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	X = 0
	aL = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn9136(m, a+1184, a+800, a+784, a+768, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 4679295538175148032
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	Z = 0
	aP = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn9136(m, a+1184, a+752, a+736, a+720, Z)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 4679297187442589696
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	ab = 0
	aT = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, _consts[106]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn9136(m, a+1184, a+704, a+688, a+672, ab)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 4679298286954217472
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	ad = 0
	aX = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn9136(m, a+1184, a+656, a+640, a+624, ad)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 4679301035733286912
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	af = 0
	a1 = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn9136(m, a+1184, a+608, a+592, a+576, af)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 4679302135244914688
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	ah = 0
	a5 = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[112]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn9136(m, a+1184, a+560, a+544, a+528, ah)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 4679303234756542464
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	aj = 0
	a9 = *(*int64)(unsafe.Add(b, _consts[113]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[114]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	Fn9136(m, a+1184, a+512, a+496, a+480, aj)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 4679304334268170240
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	al = 0
	bd = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn9136(m, a+1184, a+464, a+448, a+432, al)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 4679305433779798016
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	an = 0
	bh = *(*int64)(unsafe.Add(b, _consts[117]))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[118]))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	Fn9136(m, a+1184, a+416, a+400, a+384, an)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4679306533291425792
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	ap = 0
	bl = *(*int64)(unsafe.Add(b, _consts[119]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	bm = *(*int64)(unsafe.Add(b, _consts[120]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	Fn9136(m, a+1184, a+368, a+352, a+336, ap)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 4679307632803053568
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bo
	ar = 0
	bp = *(*int64)(unsafe.Add(b, _consts[121]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bq
	Fn9136(m, a+1184, a+320, a+304, a+288, ar)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 4679310381582123008
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bs
	at = 0
	bt = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	Fn9136(m, a+1184, a+272, a+256, a+240, at)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 4679313130361192448
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	av = 0
	bx = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	Fn9136(m, a+1184, a+224, a+208, a+192, av)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 4679315879140261888
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	ax = 0
	bB = *(*int64)(unsafe.Add(b, _consts[127]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[128]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	Fn9136(m, a+1184, a+176, a+160, a+144, ax)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 4679318627919331328
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	az = 0
	bF = *(*int64)(unsafe.Add(b, _consts[129]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn9136(m, a+1184, a+128, a+112, a+96, az)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4679319727430959104
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = 4681280706419097600
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	Fn9136(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4645322278144311296
	aC = Fn9379(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aC)
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn9136(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1248
	return 87888
a:
	return 0
}
