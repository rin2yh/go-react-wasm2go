package p226

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p225"
	"unsafe"
)

func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, p, i, e, l, V, s, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, j, t, u, ai, aj, ak, d, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, v, f, aA, aB int32
	var w, aC, aD, aE, aF, q, aG, aH, aI, x, g, aJ, aK, y, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var c, z, a0, a1, a2, A, B, a3, a4, a5, a6, k, h, n, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var C, o, bp, D, bq, br, E, bs, bt, F, bu, bv, bw, bx, by, bz int64
	var bA, G, bB, bC, bD, bE, bF, bG, bH, bI, bJ, H, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, I, J, bT, bU, bV, bW, bX, bY, bZ, r, b0 int64
	var b1, b2, K, b3, b4, L, b5, b6, b7, b8, b9, ca, cb, N int64
	var cc, cd, ce, cf, O, P, cg, ch, Q, R, ci float64
	S = m.G0
	b = S - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(T-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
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
	p = 2
	i = Fn10114(m, l1, p)
	a = m.M
	Fn9120(m, b+800, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(V)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	if s != 0 {
		goto d
	}
	W = Fn10115(m, 220848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(W)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	Fn9394(m, b+816, b+544, 2199336, b+528)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	B = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	Fn9304(m, b+816, b+512, b+496, b+480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	if base.I32_wrap_i64(h) == 0 {
		goto f
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	Fn9166(m, b+736, b+464, 133880, b+448, 2950656, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aa == 0 {
		goto g
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	Fn9166(m, b+720, b+432, 134064, b+416, 2950728, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if ac == 0 {
		goto h
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn9166(m, b+704, b+400, 220904, b+384, 2950800, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ae == 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	Fn9166(m, b+688, b+368, 220888, b+352, 2950872, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ag == 0 {
		goto j
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	Fn9166(m, b+608, b+336, 220872, b+320, 2950944, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	j = e + i
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(t)
	u = e + t
	C = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	cd = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cd
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	bp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	Fn9881(m, b+672, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if D == 0 {
		goto c
	}
	if D != 7 {
		goto k
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		goto c
	}
k:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	Fn10157(m, b+816, b+272, 199736, 2951016)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+816))
	E = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = cf
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto l
	}
	Fn10056(m, i)
	a = m.M
l:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
	ak = 0
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	al = Fn10113(m, d+1275, ak)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(al)
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	Fn1607(m, b+784, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if an == 0 {
		goto m
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	Fn9166(m, b+768, b+240, 220904, b+224, 2951232, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bA
	ap = Fn10113(m, d+1276, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ap)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	Fn1607(m, b+784, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if ar == 0 {
		goto n
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn9166(m, b+608, b+192, 220872, b+176, 2951304, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bJ
	at = Fn10113(m, d+1277, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(at)
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn1607(m, b+784, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if av == 0 {
		goto o
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	Fn9166(m, b+608, b+144, 220888, b+128, 2951376, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bS
	ax = Fn10113(m, d+1278, 0)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	O = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = O
	ay = Fn10113(m, d+1279, i)
	a = m.M
	az = Fn10113(m, d+1280, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	P = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = P
	v = 3
	Fn9120(m, b+752, v)
	a = m.M
	cg = *(*float64)(unsafe.Add(a, uint32(b)+752))
	f = e + base.I32_trunc_sat_f64_u(cg)
	aA = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aA)
	aB = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = P
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if w != 0 {
		goto p
	}
	aC = Fn10115(m, 221144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aC)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	bT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	Fn9394(m, b+608, b+112, 2199480, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aE == 0 {
		goto r
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	Fn9166(m, b+608, b+80, 133880, b+64, 2951952, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	ch = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = ch
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto s
	}
	Fn10056(m, i)
	a = m.M
s:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b2
	q = 0
	aG = Fn10113(m, d+1281, q)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	Q = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Q
	aH = Fn10113(m, d+1282, q)
	a = m.M
	aI = Fn10113(m, d+1283, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	R = base.F64_convert_i32_u(aI)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = R
	x = 3
	Fn9120(m, b+608, x)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	ci = *(*float64)(unsafe.Add(a, uint32(b)+752))
	g = e + base.I32_trunc_sat_f64_u(ci)
	aJ = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aJ)
	aK = 1542
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aK)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(aH)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = R
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if y != 0 {
		goto t
	}
	aL = Fn10115(m, 221184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aL)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	Fn9394(m, b+608, b+48, 2199552, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
u:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aN == 0 {
		goto v
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	Fn9166(m, b+608, b+16, 134064, b, 2952096, 1)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
		m.G0 = b + 2880
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(s)
	goto e
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(w)
	goto q
t:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(y)
	goto u
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) {
	a := m.M
	var Z, b, aa, ab, ac, e, ad, ae, af, ag, l, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE int32
	var c, n, aF, aG, aH, aI, aJ, aK, aL, o, aM, aN, p, f, aO, aP int64
	var aQ, aR, aS, aT, aU, q, aV, aW, g, r, s, aX, aY, t, u, v int64
	var aZ, a0, w, x, a1, a2, y, z, a3, a4, A, B, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, bl, bm, C int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, D, E, bx, by, F, bz int64
	var bA, G, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, H, I int64
	var bN, bO, J, bP, bQ, K, L, bR, bS, N, O, bT, bU, P, Q, bV int64
	var bW, R int64
	var bX, S, T, bY, U, V, j, W, X, i, bZ, b0, b1, b2, k, Y float64
	var d float64
	_ = ah
	Z = m.G0
	b = Z - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+1216)) < 131073 {
		goto g
	}
	Fn8678(m, b+1216)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ac + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	bX = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aL
	Fn9933(m, b+1104, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(o+-1) {
		goto n
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto e
	}
c:
	d = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 3264
	return
a:
	return
e:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	bY = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bY
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	Fn9933(m, b+1072, b+720, b+704, b+688, b+672, b+656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(q+-1) {
		goto o
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto c
	}
h:
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g != 1 {
		goto p
	}
	W = float64(1)
	if base.F64_eq(j, float64(238)) != 0 {
		d = W
		goto b
	}
	if base.F64_ne(j, float64(145)) != 0 {
		goto f
	}
	d = W
	goto b
n:
	if o == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aN
	ae = Fn10003(m, b+736)
	a = m.M
	if ae != 0 {
		goto c
	}
	goto e
o:
	if q == 0 {
		goto h
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	ag = Fn10003(m, b+640)
	a = m.M
	if ag != 0 {
		goto c
	}
	goto h
f:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	s = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	i = float64(1)
	ai = Fn10154(m, b+624, b+608)
	a = m.M
	if ai != 0 {
		d = i
		goto b
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = t
	u = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = v
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	aj = Fn10154(m, b+592, b+576)
	a = m.M
	if aj != 0 {
		goto i
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = w
	x = 4637229872563879936
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = x
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	ak = Fn10154(m, b+560, b+544)
	a = m.M
	if ak != 0 {
		goto i
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	z = 4639692778610098176
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	al = Fn10154(m, b+480, b+464)
	a = m.M
	if al != 0 {
		goto q
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	B = 4641276075354095616
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = B
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	am = Fn10154(m, b+448, b+432)
	a = m.M
	if am == 0 {
		goto j
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4619567317775286272
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	be = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	ap = Fn10154(m, b+416, b+400)
	a = m.M
	if ap != 0 {
		goto d
	}
	if base.F64_ne(l5, float64(2)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4619567317775286272
s:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = C
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if bo != 1 {
		goto k
	}
	if C != 1 {
		goto k
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(b1, b2) == 0 {
		goto l
	}
	d = i
	goto b
p:
	l = base.I32_trunc_sat_f64_u(j)
	X = float64(1)
	ah = base.B2i32(base.I32_wrap_i64(g) != 1)
	if base.I32_wrap_i64(g) != 1 {
		goto t
	}
	if l == 238 {
		d = X
		goto b
	}
t:
	if base.I32_wrap_i64(g) != 1 {
		goto f
	}
	if l == 145 {
		d = X
		goto b
	}
	goto f
i:
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a7
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bZ
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	Fn10157(m, b+1168, b+528, 131160, 3787656)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	Fn9900(m, b+1184, b+512, b+496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
d:
	d = float64(0)
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	b0 = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b0
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	Fn10157(m, b+1120, b+384, 131160, 3787728)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	Fn9900(m, b+1200, b+368, b+352)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
l:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	au = Fn10154(m, b+304, b+288)
	a = m.M
	if au == 0 {
		goto m
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	E = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	av = Fn10154(m, b+272, b+256)
	a = m.M
	if av == 0 {
		goto m
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	G = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	aw = Fn10154(m, b+240, b+224)
	a = m.M
	if aw == 0 {
		goto u
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn10157(m, b+912, b+208, 127160, 3787800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bE
v:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	az = Fn10154(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	k = base.F64_convert_i32_s(az)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = k
	Y = float64(0)
	if base.F64_gt(k, Y)|base.F64_lt(k, Y) != 0 {
		d = i
		goto b
	}
m:
	if base.F64_ne(l5, float64(1)) != 0 {
		goto d
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	I = 4637229872563879936
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = I
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aA = Fn10154(m, b+144, b+128)
	a = m.M
	if aA == 0 {
		goto d
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aB = Fn10154(m, b+112, b+96)
	a = m.M
	if aB == 0 {
		goto w
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aC = Fn10154(m, b+80, b+64)
	a = m.M
	if aC == 0 {
		goto c
	}
w:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	aD = Fn10154(m, b+48, b+32)
	a = m.M
	if aD == 0 {
		goto d
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	aE = Fn10154(m, b+16, b)
	a = m.M
	if aE == 0 {
		goto c
	}
	goto d
k:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	as = Fn10149(m, b+336, b+320)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 1 {
		d = i
		goto b
	}
	goto l
u:
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	Fn10157(m, b+912, b+192, 131176, 3787872)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bI
	goto v
}
func Fn1887(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ak, a, al, am, d, c, an, ao, ap, aq, e, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var f, a1 float64
	var g, a2, h, i, a3, a4, a5, a6, j, k, l, a7, a8, a9, n, o int64
	var p, ba, bb, bc, q, r, s, bd, be, bf, t, u, v, bg, bh, bi int64
	var w, x, y, bj, bk, bl, z, A, B, bm, bn, bo, C, D, E, bp int64
	var bq, br, F, G, H, bs, bt, bu, I, J, K, bv, bw, bx, L, N int64
	var O, by, bz, bA, P, Q, R, bB, bC, bD, S, T, U, bE, bF, bG int64
	var V, W, X, bH, bI, bJ, Y, Z, aa, bK, bL, bM, ab, ac, ad, bN int64
	var bO, bP, ae, af, ag, bQ, bR, bS, ah, ai, aj, bT, bU, bV, bW int64
	ak = m.G0
	a = ak - 3536
	m.G0 = a
	if 33030144 <= uint32(a+1488) {
		goto b
	}
	al = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(al-(a+1488)) < 131073 {
		goto b
	}
	Fn8678(m, a+1488)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	c = Fn10114(m, l1, 1)
	b = m.M
	an = Fn10113(m, d+8008, c)
	b = m.M
	f = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = g
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = a2
	Fn10157(m, a+1456, a+864, 376, 6060048)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(b, _consts[0]))
	e = c + aq
	ar = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(ar)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, c)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = h
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a6
	Fn9136(m, a+1424, a+848, a+832, a+816, ap)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn10113(m, d+8009, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(at)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = j
	k = 4688387674703134720
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a9
	Fn9430(m, a+1424, a+800, a+784, a+768)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn10113(m, d+8010, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(av)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = n
	o = 4681880490012049408
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = p
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bc
	Fn9216(m, a+1424, a+752, a+736, a+720)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn10113(m, d+8011, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(ax)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = q
	r = 4693789644049874944
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = s
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bf
	Fn9430(m, a+1424, a+704, a+688, a+672)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn10113(m, d+8012, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(az)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = t
	u = 4691882197534113792
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = v
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bi
	Fn9430(m, a+1424, a+656, a+640, a+624)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn10113(m, d+8013, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(aB)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = w
	x = 4684039930849001472
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = y
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bl
	Fn9430(m, a+1424, a+608, a+592, a+576)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn10113(m, d+8014, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(aD)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = z
	A = 4687832421331107840
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = B
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bo
	Fn9430(m, a+1424, a+560, a+544, a+528)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn10113(m, d+8015, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(aF)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = C
	D = 4693916775081836544
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = E
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = br
	Fn9430(m, a+1424, a+512, a+496, a+480)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn10113(m, d+8016, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(aH)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = F
	G = 4691230187138842624
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = H
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bu
	Fn9430(m, a+1424, a+464, a+448, a+432)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn10113(m, d+8017, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(aJ)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = I
	J = 4693913820144336896
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = K
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bx
	Fn9430(m, a+1424, a+416, a+400, a+384)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn10113(m, d+8018, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(aL)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = L
	N = 4693863036451028992
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	by = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bA
	Fn9430(m, a+1424, a+368, a+352, a+336)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn10113(m, d+8019, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(aN)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = P
	Q = 4695883663944974336
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = R
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bD
	Fn9430(m, a+1424, a+320, a+304, a+288)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn10113(m, d+8020, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(aP)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = S
	T = 4693897258750443520
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = U
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bG
	Fn9430(m, a+1424, a+272, a+256, a+240)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn10113(m, d+8021, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(aR)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = V
	W = 4686844785011458048
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = X
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bJ
	Fn9430(m, a+1424, a+224, a+208, a+192)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, d+8022, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(aT)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Y
	Z = 4686691403139383296
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aa
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bM
	Fn9430(m, a+1424, a+176, a+160, a+144)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn10113(m, d+8023, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(aV)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ab
	ac = 4691573784522522624
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bP
	Fn9430(m, a+1424, a+128, a+112, a+96)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn10113(m, d+8025, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(aX)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ae
	af = 4693908047708291072
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ag
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bS
	Fn9430(m, a+1424, a+80, a+64, a+48)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn10113(m, d+8026, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aZ)
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ah
	ai = 4693796309839118336
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bV
	Fn9430(m, a+1424, a+32, a+16, a)
	b = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		bW = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bW
		a1 = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = a1
		m.G0 = a + 3536
		return
	}
a:
	return
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, A, c, e, aG, f, t, aH, B, C, D, aI, aJ int32
	var aK, E, g, aL, h, u, aM, F, G, H, aN, I, aO, J, i, aP int32
	var j, v, aQ, K, L, N, aR, aS, aT, aU, O, k, aV, l, w, aW int32
	var P, Q, R, aX, aY, aZ, a0, a1, a2, S, n, a3, o, x, a4, T int32
	var U, V, a5, a6, a7, a8, W, p, a9, q, y, ba, X, Y, Z, bb int32
	var bc, aa, r, bd, s, z, be, ab, ac, ad, bf, bg, bh int32
	var d, bi, bj, bk, bl, ae, af, ag, bm, bn, bo, bp, bq, br, bs, bt int64
	var ah, ai, aj, bu, bv, bw, bx, by, ak, al, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, am, an, bN, bO, ao, bP, bQ, ap int64
	var aq, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ar, as, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, at, au, cb, cc, cd, ce, cf, cg, av int64
	var aw, ax, ay, ch, ci, cj, ck int64
	var cl, cm, az, aA, cn, co, cp, cq, cr, cs, ct, aB, aC, cu, cv, cw float64
	var cx, cy, cz float64
	aD = m.G0
	b = aD - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto o
	}
	e = A
p:
	if e == 0 {
		f = A
		goto q
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aG
q:
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != f {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + aH
	C = t & 65535
	D = C << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	cm = *(*float64)(unsafe.Add(a, uint32(B+D+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cm
r:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	Fn10157(m, b+672, b+464, 267656, 3403896)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ag+-1) {
		goto s
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto b
	}
e:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	Fn9907(m, b+544, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 7 {
		goto t
	}
	k = O
u:
	if k == 0 {
		l = O
		goto v
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aV
v:
	if l == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(w)>>16) != l {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + aW
	Q = w & 65535
	R = Q << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	ct = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ct
w:
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	Fn9881(m, b+528, b+272, b+256)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ao+-1) {
		goto x
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto g
	}
h:
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	S = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto y
	}
	n = S
z:
	if n == 0 {
		o = S
		goto A
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a3
A:
	if o == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != o {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + a4
	U = x & 65535
	V = U << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	cv = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cv
B:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	Fn9881(m, b+640, b+176, b+160)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a7 == 0 {
		goto C
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	Fn9166(m, b+624, b+144, 141216, b+128, 3404472, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto D
	}
	p = W
E:
	if p == 0 {
		q = W
		goto F
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a9
F:
	if q == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[9])))
	if int32(uint32(y)>>16) != q {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + ba
	Y = y & 65535
	Z = Y << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b8
	cx = *(*float64)(unsafe.Add(a, uint32(X+Z+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cx
G:
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	Fn9881(m, b+544, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
H:
	aa = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto I
	}
	r = aa
J:
	if r == 0 {
		s = aa
		goto K
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bd
K:
	if s == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(z)>>16) != s {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ab = c + be
	ac = z & 65535
	ad = ac << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ce
	cz = *(*float64)(unsafe.Add(a, uint32(ab+ad+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cz
l:
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = 4681567678953947136
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		m.G0 = b + 2752
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(cl)
	goto p
d:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	Fn9162(m, b+544, b+480, 268136, 3403824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto r
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	E = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto L
	}
	g = E
M:
	if g == 0 {
		h = E
		goto N
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aL
N:
	if h == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[11])))
	if int32(uint32(u)>>16) != h {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + aM
	G = u & 65535
	H = G << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	co = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = co
O:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	I = c + l1
	cp = *(*float64)(unsafe.Add(a, uint32(I)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cp
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(I)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	Fn10157(m, b+592, b+416, 235128, 3404040)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	J = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto P
	}
	i = J
Q:
	if i == 0 {
		j = J
		goto R
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
R:
	if j == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(v)>>16) != j {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aQ
	L = v & 65535
	N = L << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	cr = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cr
S:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	Fn10157(m, b+560, b+384, 262944, 3404184)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+544, b+368, b+352, b+336, b+320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
s:
	if ag == 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	aK = Fn10003(m, b+448)
	a = m.M
	if aK != 0 {
		goto e
	}
	goto b
L:
	g = base.I32_trunc_sat_f64_u(cn)
	goto M
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	Fn9162(m, b+544, b+432, 245448, 3403968)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto O
P:
	i = base.I32_trunc_sat_f64_u(cq)
	goto Q
n:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	Fn9162(m, b+544, b+400, 245536, 3404112)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto S
t:
	k = base.I32_trunc_sat_f64_u(cs)
	goto u
f:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	Fn9162(m, b+544, b+288, 268040, 3404256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto w
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 0 {
		goto T
	}
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	Fn9166(m, b+544, b+224, 141216, b+208, 3404328, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	goto H
x:
	if ao == 0 {
		goto h
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	aZ = Fn10003(m, b+240)
	a = m.M
	if aZ == 0 {
		goto h
	}
	goto g
T:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n = base.I32_trunc_sat_f64_u(cu)
	goto z
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	Fn9162(m, b+544, b+192, 277096, 3404400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto B
D:
	p = base.I32_trunc_sat_f64_u(cw)
	goto E
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn9162(m, b+544, b+112, 268064, 3404544)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto G
I:
	r = base.I32_trunc_sat_f64_u(cy)
	goto J
k:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	Fn9162(m, b+544, b+64, 245008, 3404616)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, h, c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, k, q, e, al, am, r, an, ao, ap, aq, ar, as, at int32
	var au, l, s, f, av, aw, t, ax, ay, az, i, j, u, v, aA, aB int32
	var aC, aD, aE, aF, aG, n, w, g, aH, aI, x, aJ, aK, aL int32
	var d, y, aM, aN, aO, aP, aQ, aR, aS, aT, aU, z, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, A, a3, a4, a5, a6, a7, B, a8, C, a9, ba, D int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, E, bk, bl, bm, bn, F, bo int64
	var bp, o, bq, br, G, bs, bt, bu, bv, bw, H, bx, by, bz, bA, bB int64
	var I, bC, bD, bE, bF, bG, J, bH, K, bI, bJ, L, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, N int64
	var bT, O, P, bU, bV, bW, bX, bY, bZ, Q, R, b0, b1, b2, b3, b4 float64
	var b5, p, S, b6, b7, b8, b9, ca, cb, T, U, cc float64
	V = m.G0
	b = V - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(W-(b+880)) < 131073 {
		goto d
	}
	Fn8678(m, b+880)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	aM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	Fn10157(m, b+832, b+560, 667232, 5580744)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	Fn10157(m, b+816, b+544, 3152, 5580816)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	Fn9870(m, b+640, b+528, b+512, b+496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(z+-1) {
		goto h
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+640))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2944
	return
a:
	return
c:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	Fn10157(m, b+864, b+464, 710344, 5580888)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ad != 72 {
		goto i
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ae = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bU))+12))
	if ae == 0 {
		goto j
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	Fn10157(m, b+2928, b+288, 111680, 5580960)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a2
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	Fn10157(m, b+2928, b+272, 444352, 5581032)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	Fn10157(m, b+2928, b+256, 3152, 5581104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	Fn10157(m, b+736, b+240, 721672, 5581176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(C+-1) {
		goto k
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+736))
	R = float64(0)
	k = base.F64_gt(Q, R) | base.F64_lt(Q, R) ^ 1
e:
	q = 5
	Fn9120(m, b+720, q)
	a = m.M
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	e = h + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ai)
	al = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a7)
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bX
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bY
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if r != 0 {
		goto l
	}
	an = Fn10115(m, 752680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(an)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	bb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn9394(m, b+2928, b+208, 2497488, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	Fn9870(m, b+2928, b+176, b+160, b+144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
h:
	if z == 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	ab = Fn10003(m, b+480)
	a = m.M
	if ab != 0 {
		goto b
	}
	goto c
i:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	Fn10157(m, b+720, b+448, 111680, 6303120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b7
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	bC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	Fn10157(m, b+2928, b+432, 444352, 6303192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	Fn10157(m, b+2928, b+416, 3152, 6303264)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ca
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cb = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	Fn10157(m, b+672, b+400, 721672, 6303336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(K+-1) {
		goto n
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+672))
	U = float64(0)
	n = base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1
f:
	w = 5
	Fn9120(m, b+656, w)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+656))
	g = h + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aE)
	aH = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bG)
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = b9
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cb
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if x != 0 {
		goto o
	}
	aJ = Fn10115(m, 907880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aJ)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	Fn9394(m, b+2928, b+368, 5581464, b+352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
p:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	Fn9870(m, b+848, b+336, b+320, b+304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
j:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	Fn10157(m, b+800, b+128, 444352, 5581248)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn10157(m, b+784, b+112, 3152, 5581320)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = b3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Fn10157(m, b+2928, b+96, 721672, 5581392)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = p
	if 1 < uint64(o+-1) {
		goto q
	}
	S = float64(0)
	l = base.F64_gt(p, S) | base.F64_lt(p, S) ^ 1
g:
	s = 5
	Fn9120(m, b+752, s)
	a = m.M
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	f = h + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(as)
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bp)
	aw = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = b5
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = b4
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if t != 0 {
		goto r
	}
	ax = Fn10115(m, 752736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ax)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	Fn9394(m, b+2928, b+64, 2497560, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
s:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	i = Fn10049(m, az, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	Fn10109(m, i, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(i)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	Fn9301(m, b+2928, b+u, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(C == 0) != 0 {
		k = 1
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	ak = Fn10003(m, b+224)
	a = m.M
	k = base.B2i32(ak == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto m
q:
	if base.B2i32(o == 0) != 0 {
		l = 1
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	au = Fn10003(m, b+80)
	a = m.M
	l = base.B2i32(au == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto s
n:
	if base.B2i32(K == 0) != 0 {
		n = 1
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	aG = Fn10003(m, b+384)
	a = m.M
	n = base.B2i32(aG == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto p
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, aF, d, I, r, J, aG, aH, aI, aJ, aK, s, K, L int32
	var N, O, k, aL, n, t, aM, P, Q, R, aN, S, T, f, U, u int32
	var aO, aP, aQ, V, aR, aS, aT, aU, aV, aW, aX, W, o, aY, p, v int32
	var aZ, X, Y, Z, a0, aa, ab, g, ac, w, a1, a2, a3, ad, a4, a5 int32
	var a6, a7, a8, a9, ba int32
	var c, ae, af, ag, ah, ai, bb, bc, x, y, bd, be, bf, bg, bh, bi int64
	var bj, bk, aj, ak, bl, bm, al, bn, bo, bp, bq, br, bs, bt, am, bu int64
	var h, bv, z, an, bw, bx, A, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, bQ, bR, bS, bT, B, bU int64
	var bV, bW, bX, ap, bY, i, bZ, C, aq, b0, b1, D, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ar, ck int64
	var cl, cm, cn, co, as, cp, cq int64
	var cr, cs, at, E, ct, cu, q, cv, l, au, F, av, aw, j, cw, e float64
	var cx, cy, ax, cz, G, ay, az, cA, cB, cC, cD, aA, cE, H, aB, cF float64
	var aC float64
	aD = m.G0
	b = aD - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+624)) < 131073 {
		goto g
	}
	Fn8678(m, b+624)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cr = *(*float64)(unsafe.Add(a, uint32(l4)))
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ag = ae
	I = base.B2i32(ae == 1)
	at = cr
	E = cs
	ah = af
	ai = af
u:
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto v
	}
	r = 0
w:
	J = d + r
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = at
	x = ah
	y = ai
x:
	if ag != 1 {
		goto h
	}
	if y != 1 {
		goto h
	}
	if base.F64_le(E, q) != 0 {
		goto i
	}
y:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
z:
	m.G0 = b + 2688
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	goto z
v:
	r = base.I32_trunc_sat_f64_u(ct)
	goto w
B:
	W = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto C
	}
	o = W
D:
	if o == 0 {
		p = W
		goto E
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = aY
E:
	if p == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+3991488+p<<2&28)))
	if int32(uint32(v)>>16) != p {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	X = d + aZ
	Y = v & 65535
	Z = Y << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bV
	cB = *(*float64)(unsafe.Add(a, uint32(X+Z+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cB
F:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	aa = base.I32_wrap_i64(ap)
	if aa != 72 {
		goto G
	}
	if -1 < k {
		g = k
		goto H
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto I
	}
	ab = 0
J:
	g = ab
H:
	if 2147483646 < uint32(g) {
		goto k
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto k
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ac = base.I32_trunc_sat_f64_u(cC)
	w = d + ac
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a1) <= uint32(g) {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a2) <= uint32(g) {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a3+g<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	D = 1
	H = base.F64_reinterpret_i64(i)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = H
d:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn10157(m, b+2672, b+32, 128016, 3991560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = aB
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck != 1 {
		goto m
	}
	if ar != 1 {
		goto m
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(cF, aB) != 0 {
		goto e
	}
L:
	goto A
i:
	if base.B2i32(x == 1)&I != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(q, E)
	s = b + 608
n:
	l = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	aw = base.F64_convert_i32_s(L >> 1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aw
	j = aw
P:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto o
	}
	k = base.I32_trunc_sat_f64_s(j)
Q:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	if r != 0 {
		goto R
	}
	n = 0
S:
	if n == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+3991344+n<<2&28)))
	if int32(uint32(t)>>16) != n {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	P = d + aM
	Q = t & 65535
	R = Q << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = br
	cw = *(*float64)(unsafe.Add(a, uint32(P+R+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cw
T:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = am
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	e = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = e
	S = base.I32_wrap_i64(am)
	if S != 72 {
		goto U
	}
	if -1 < k {
		f = k
		goto V
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto W
	}
	T = 0
X:
	f = T
V:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+592))
	U = base.I32_trunc_sat_f64_u(cx)
	u = d + U
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aO) <= uint32(f) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aP) <= uint32(f) {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aQ+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto Y
	}
	A = 1
	G = base.F64_reinterpret_i64(h)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = G
f:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	Fn10157(m, b+2672, b+208, 128016, 3991416)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ay
	if bc != 1 {
		goto s
	}
	if ao != 1 {
		goto s
	}
	if base.F64_lt(cu, ay) != 0 {
		goto t
	}
Z:
	goto B
h:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	aG = Fn10149(m, b+448, b+432)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 < aG {
		goto y
	}
	goto i
M:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn9558(m, b+608, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_wrap_i64(aj) != 4 {
		goto aa
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn9070(m, b+592, 10, b+368, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+592))
	j = cv
	goto P
aa:
	if aj == 1 {
		s = b + 608
		goto n
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn9067(m, b+2672, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = b + 2672
	goto n
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		K = 0
		goto ab
	}
	au = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), au)), l)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ac
	}
	av = F
ad:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
ab:
	L = K
	goto O
ac:
	av = base.F64_add(F, au)
	goto ad
o:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ae
	}
	N = 2147483647
af:
	if base.F64_ne(j, j) != 0 {
		goto ag
	}
	O = N
ah:
	k = O
	goto Q
ae:
	N = -2147483648
	goto af
ag:
	O = 0
	goto ah
R:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	n = aL
	goto S
p:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn9162(m, b+2672, b+336, 448304, 3991344)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto T
U:
	if S&-129 != 67 {
		goto ai
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9060(m, b+2672, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	goto f
W:
	T = -1
	goto X
q:
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	Fn9878(m, b+560, b+256, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(U)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	Fn9424(m, b+2672, b+224, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	A = bx
	G = cz
	goto r
Y:
	if h&4398046511104 == 0 {
		goto aj
	}
	V = b + 2672
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	z = bv
	ax = cy
ak:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		G = ax
		goto r
	}
	goto c
aj:
	z = int64(uint64(h)>>43) & 255
	ax = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto ak
ai:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	Fn9878(m, b+2672, b+320, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	goto f
t:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	az = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = az
	q = az
	x = B
	y = B
	goto x
s:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	aW = Fn10149(m, b+192, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != -1 {
		goto Z
	}
	goto t
C:
	o = base.I32_trunc_sat_f64_u(cA)
	goto D
j:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	Fn9162(m, b+2672, b+160, 448304, 3991488)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto F
G:
	if aa&-129 != 67 {
		goto al
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	Fn9060(m, b+2672, b+112, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	goto d
I:
	ab = -1
	goto J
k:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	Fn9878(m, b+512, b+80, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ac)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	Fn9424(m, b+2672, b+48, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	D = b1
	H = cE
	goto l
K:
	if i&4398046511104 == 0 {
		goto am
	}
	ad = b + 2672
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	C = bZ
	aA = cD
an:
	if base.I32_wrap_i64(C) != 0 {
		D = C
		H = aA
		goto l
	}
	goto b
am:
	C = int64(uint64(i)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto an
al:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	Fn9878(m, b+2672, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	goto d
e:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = as
	aC = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l3))) = aC
	ag = as
	I = 1
	at = q
	E = aC
	ah = x
	ai = y
	goto u
m:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	a9 = Fn10149(m, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 1 {
		goto L
	}
	goto e
	goto e
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, aF, d, I, r, J, aG, aH, aI, aJ, aK, s, K, L int32
	var N, O, k, aL, n, t, aM, P, Q, R, aN, S, T, f, U, u int32
	var aO, aP, aQ, V, aR, aS, aT, aU, aV, aW, aX, W, o, aY, p, v int32
	var aZ, X, Y, Z, a0, aa, ab, g, ac, w, a1, a2, a3, ad, a4, a5 int32
	var a6, a7, a8, a9, ba int32
	var c, ae, af, ag, ah, ai, bb, bc, x, y, bd, be, bf, bg, bh, bi int64
	var bj, bk, aj, ak, bl, bm, al, bn, bo, bp, bq, br, bs, bt, am, bu int64
	var h, bv, z, an, bw, bx, A, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, bQ, bR, bS, bT, B, bU int64
	var bV, bW, bX, ap, bY, i, bZ, C, aq, b0, b1, D, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ar, ck int64
	var cl, cm, cn, co, as, cp, cq int64
	var cr, cs, at, E, ct, cu, q, cv, l, au, F, av, aw, j, cw, e float64
	var cx, cy, ax, cz, G, ay, az, cA, cB, cC, cD, aA, cE, H, aB, cF float64
	var aC float64
	aD = m.G0
	b = aD - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+624)) < 131073 {
		goto g
	}
	Fn8678(m, b+624)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cr = *(*float64)(unsafe.Add(a, uint32(l4)))
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ag = ae
	I = base.B2i32(ae == 1)
	at = cr
	E = cs
	ah = af
	ai = af
u:
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto v
	}
	r = 0
w:
	J = d + r
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = at
	x = ah
	y = ai
x:
	if ag != 1 {
		goto h
	}
	if y != 1 {
		goto h
	}
	if base.F64_le(E, q) != 0 {
		goto i
	}
y:
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
z:
	m.G0 = b + 2688
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	goto z
v:
	r = base.I32_trunc_sat_f64_u(ct)
	goto w
B:
	W = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto C
	}
	o = W
D:
	if o == 0 {
		p = W
		goto E
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = aY
E:
	if p == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+3991776+p<<2&28)))
	if int32(uint32(v)>>16) != p {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	X = d + aZ
	Y = v & 65535
	Z = Y << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bV
	cB = *(*float64)(unsafe.Add(a, uint32(X+Z+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cB
F:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	aa = base.I32_wrap_i64(ap)
	if aa != 72 {
		goto G
	}
	if -1 < k {
		g = k
		goto H
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto I
	}
	ab = 0
J:
	g = ab
H:
	if 2147483646 < uint32(g) {
		goto k
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto k
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ac = base.I32_trunc_sat_f64_u(cC)
	w = d + ac
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a1) <= uint32(g) {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a2) <= uint32(g) {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a3+g<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	D = 1
	H = base.F64_reinterpret_i64(i)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = H
d:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn10157(m, b+2672, b+32, 128040, 3991848)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = aB
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck != 1 {
		goto m
	}
	if ar != 1 {
		goto m
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(cF, aB) != 0 {
		goto e
	}
L:
	goto A
i:
	if base.B2i32(x == 1)&I != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(q, E)
	s = b + 608
n:
	l = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	aw = base.F64_convert_i32_s(L >> 1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aw
	j = aw
P:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto o
	}
	k = base.I32_trunc_sat_f64_s(j)
Q:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	if r != 0 {
		goto R
	}
	n = 0
S:
	if n == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+3991632+n<<2&28)))
	if int32(uint32(t)>>16) != n {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	P = d + aM
	Q = t & 65535
	R = Q << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = br
	cw = *(*float64)(unsafe.Add(a, uint32(P+R+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cw
T:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = am
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	e = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = e
	S = base.I32_wrap_i64(am)
	if S != 72 {
		goto U
	}
	if -1 < k {
		f = k
		goto V
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto W
	}
	T = 0
X:
	f = T
V:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+592))
	U = base.I32_trunc_sat_f64_u(cx)
	u = d + U
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aO) <= uint32(f) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aP) <= uint32(f) {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aQ+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto Y
	}
	A = 1
	G = base.F64_reinterpret_i64(h)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = G
f:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	Fn10157(m, b+2672, b+208, 128040, 3991704)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ay
	if bc != 1 {
		goto s
	}
	if ao != 1 {
		goto s
	}
	if base.F64_lt(cu, ay) != 0 {
		goto t
	}
Z:
	goto B
h:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	aG = Fn10149(m, b+448, b+432)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 < aG {
		goto y
	}
	goto i
M:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn9558(m, b+608, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_wrap_i64(aj) != 4 {
		goto aa
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn9070(m, b+592, 10, b+368, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+592))
	j = cv
	goto P
aa:
	if aj == 1 {
		s = b + 608
		goto n
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn9067(m, b+2672, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = b + 2672
	goto n
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		K = 0
		goto ab
	}
	au = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), au)), l)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ac
	}
	av = F
ad:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
ab:
	L = K
	goto O
ac:
	av = base.F64_add(F, au)
	goto ad
o:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ae
	}
	N = 2147483647
af:
	if base.F64_ne(j, j) != 0 {
		goto ag
	}
	O = N
ah:
	k = O
	goto Q
ae:
	N = -2147483648
	goto af
ag:
	O = 0
	goto ah
R:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	n = aL
	goto S
p:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn9162(m, b+2672, b+336, 448304, 3991632)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto T
U:
	if S&-129 != 67 {
		goto ai
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9060(m, b+2672, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	goto f
W:
	T = -1
	goto X
q:
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	Fn9878(m, b+560, b+256, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(U)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	Fn9424(m, b+2672, b+224, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	A = bx
	G = cz
	goto r
Y:
	if h&4398046511104 == 0 {
		goto aj
	}
	V = b + 2672
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	z = bv
	ax = cy
ak:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		G = ax
		goto r
	}
	goto c
aj:
	z = int64(uint64(h)>>43) & 255
	ax = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto ak
ai:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	Fn9878(m, b+2672, b+320, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	goto f
t:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	az = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = az
	q = az
	x = B
	y = B
	goto x
s:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	aW = Fn10149(m, b+192, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != -1 {
		goto Z
	}
	goto t
C:
	o = base.I32_trunc_sat_f64_u(cA)
	goto D
j:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	Fn9162(m, b+2672, b+160, 448304, 3991776)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto F
G:
	if aa&-129 != 67 {
		goto al
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	Fn9060(m, b+2672, b+112, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	goto d
I:
	ab = -1
	goto J
k:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	Fn9878(m, b+512, b+80, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ac)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	Fn9424(m, b+2672, b+48, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	D = b1
	H = cE
	goto l
K:
	if i&4398046511104 == 0 {
		goto am
	}
	ad = b + 2672
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	C = bZ
	aA = cD
an:
	if base.I32_wrap_i64(C) != 0 {
		D = C
		H = aA
		goto l
	}
	goto b
am:
	C = int64(uint64(i)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto an
al:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	Fn9878(m, b+2672, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	goto d
e:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = as
	aC = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l3))) = aC
	ag = as
	I = 1
	at = q
	E = aC
	ah = x
	ai = y
	goto u
m:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	a9 = Fn10149(m, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 1 {
		goto L
	}
	goto e
	goto e
}
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var ak, a, al, am, j, d, an, ao, ap, aq, ar, as, at, au, x, n int32
	var y, z, t, k, A, u, av, aw, B, ax, ay, C, D, e, az, aA int32
	var aB, E, aC, aD, aE, aF, o, F, G, H, aG, aH, aI, aJ, aK int32
	var c, I, aL, aM, aN, aO, aP, J, aQ, aR, aS, aT, aU, K, p, aV int64
	var aW, aX, L, aY, aZ, a0, a1, N, O, P, f, Q, R, S, a2, a3 int64
	var a4, a5, a6, a7, g, T, U, a8, V, a9, W, q, ba, bb, bc, v int64
	var bd, h, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, X int64
	var w, br, Y, bs, bt, Z, r, aa, s, bu, bv, bw, bx, by, bz, bA int64
	var bB, ab, ac, ad, i, ae, af, ag, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL int64
	var bM, ah, ai, bN, bO, bP, bQ, bR, l, bS, bT, aj, bU float64
	ak = m.G0
	a = ak - 3152
	m.G0 = a
	if 33030144 <= uint32(a+1088) {
		goto j
	}
	al = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(al-(a+1088)) < 131073 {
		goto j
	}
	Fn8678(m, a+1088)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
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
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	I = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	bM = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	aM = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aP
	Fn9876(m, a+1072, a+608, a+592, a+576, a+560)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(J+-1) {
		goto n
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto k
	}
c:
	aK = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aK == 0 {
		goto o
	}
	bG = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bJ
	Fn10004(m, l0, a+16, a)
	b = m.M
p:
	m.G0 = a + 3152
	return
a:
	return
k:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aT
	Fn10157(m, a+3136, a+528, 368, 4390728)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if aU&4294967167 == 67 {
		goto q
	}
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	bN = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = K
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aX
	Fn9870(m, a+3136, a+512, a+496, a+480)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	L = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = bO
	if L&4294967167 != 67 {
		goto r
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aZ
s:
	N = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = P
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4692471810644508672
	Fn10143(m, a+1008, 3, a+864)
	b = m.M
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	S = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a3
	Fn9118(m, a+848, a+448, a+432, a+416, a+400)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a5
	Fn10015(m, a+384)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if J == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aR
	ao = Fn10003(m, a+544)
	b = m.M
	if ao == 0 {
		goto c
	}
	goto k
q:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a7
	Fn9551(m, a+3136, a+368)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	x = base.I32_trunc_sat_f64_u(bP)
	n = j + x
	y = *(*int32)(unsafe.Add(b, uint32(n)))
	if y < 1 {
		goto c
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	z = base.I32_trunc_sat_f64_u(bQ)
	t = j + z
	k = 0
	A = y
	u = j
t:
	if uint32(A) <= uint32(k) {
		goto d
	}
	av = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(av) <= uint32(k) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(b, uint32(n)+4))
	g = *(*int64)(unsafe.Add(b, uint32(u+aw)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = g
e:
	U = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = U
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a8
	if base.I32_wrap_i64(U) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(x)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = V
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a9
	Fn9424(m, a+1040, a+352, k)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
v:
	W = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	bR = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = bR
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bc
	v = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	l = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = v
	Fn9876(m, a+992, a+336, a+320, a+304, a+288)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+1080))
	if C != 72 {
		goto w
	}
	if v != 1 {
		goto f
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(l)
x:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(l, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(az) <= uint32(e) {
		goto g
	}
	aA = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(aA) <= uint32(e) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(b, uint32(t)+4))
	h = *(*int64)(unsafe.Add(b, uint32(j+aB+e<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = h
h:
	w = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = w
	br = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = br
	if base.I32_wrap_i64(w) != 0 {
		Z = w
		goto z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(z)
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Y
	bs = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bs
	Fn9424(m, a+1024, a+176, e)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	Z = bt
z:
	bT = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	r = Z
	aj = bT
A:
	if r == 0 {
		goto b
	}
	o = base.I32_wrap_i64(r)
	if o == 2 {
		goto b
	}
	F = 0
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != F) == F {
		goto b
	}
	if o == 1 {
		goto b
	}
	if o == 195 {
		goto b
	}
	if o != 67 {
		goto B
	}
b:
	G = k + 1
	H = *(*int32)(unsafe.Add(b, uint32(n)))
	if H <= G {
		goto c
	}
	k = G
	A = H
	u = u + 8
	goto t
r:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a1
	Fn9072(m, a+912, a+464)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
B:
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	bU = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = bU
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	bu = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bw
	Fn9870(m, a+1008, a+160, a+144, a+128)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if bx&4294967167 != 67 {
		goto C
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bz
D:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ad
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = 4692472772717182976
	Fn10143(m, a+960, 3, a+688)
	b = m.M
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i
	af = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i
	ag = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	bC = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bD
	Fn9118(m, a+672, a+96, a+80, a+64, a+48)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bF
	Fn10015(m, a+32)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = T
	goto e
u:
	if g&4398046511104 != 0 {
		B = a + 3136
		*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = X
	goto h
i:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	bS = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	r = bq
	aj = bS
	goto A
f:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bp
	Fn9878(m, a+3136, a+240, a+224)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
w:
	if C&-129 != 67 {
		goto f
	}
	if v != 1 {
		goto f
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bl
	Fn9060(m, a+3136, a+272, a+256)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
l:
	if base.F64_gt(l, float64(0)) != 0 {
		goto E
	}
	D = 0
F:
	e = D
	goto x
E:
	D = -1
	goto F
m:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bh
	Fn9878(m, a+3136, a+208, a+192)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
y:
	if h&4398046511104 != 0 {
		E = a + 3136
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
C:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bB
	Fn9072(m, a+3136, a+112)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto D
o:
	bK = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bL
	goto p
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, b, aE, aF, D, d, l, aG, n, s, aH, E, F, G, aI, aJ int32
	var aK, aL, aM, aN, H, I, e, J, t, aO, aP, aQ, K, aR, aS, aT int32
	var aU, o, aV, aW, u, aX, L, p, aY, aZ, N, q, O, P, v, a0 int32
	var a1, h, Q, R, a2, a3, a4, S, T, U, V, W, a5, X, Y, a6 int32
	var a7, a8, a9, ba int32
	var c, bb, bc, bd, be, bf, bg, w, x, bh, bi, bj, bk, Z, bl, bm int64
	var aa, ab, ac, bn, bo, bp, bq, br, bs, bt, bu, bv, ad, f, bw, bx int64
	var by, bz, y, bA, bB, bC, bD, bE, bF, z, bG, bH, bI, bJ, bK, bL int64
	var ae, af, bM, ag, bN, bO, bP, ah, bQ, bR, bS, bT, ai, bU, aj, A int64
	var ak, al, am, bV, bW, bX, bY, bZ, an, ao, ap, b0, b1, b2, b3, aq int64
	var ar, b4, b5, b6, b7, b8, b9, as, at, ca, cb, cc, cd, ce, cf, cg int64
	var ch, B, ci, cj, ck, au int64
	var cl, cm, cn, r, av, co, i, cp, aw, ax, cq, j, cr, ay, g, k float64
	var cs, ct, az, C, aA, aB, aC float64
	aD = m.G0
	b = aD - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+768)) < 131073 {
		goto i
	}
	Fn8678(m, b+768)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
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
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
	D = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto s
	}
	l = D
t:
	if l == 0 {
		n = D
		goto u
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aG
u:
	if n == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(s)>>16) != n {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	E = d + aH
	F = s & 65535
	G = F << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = be
	cm = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = cm
v:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	Fn9870(m, b+752, b+496, b+480, b+464)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if base.B2i32(Z == 0) == 0 {
		goto w
	}
	r = float64(1)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	av = float64(0)
	if base.F64_gt(r, av)|base.F64_lt(r, av) != 0 {
		goto y
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	Fn10157(m, b+672, b+448, 268120, 3738840)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	Fn10157(m, b+2816, b+432, 430632, 3738912)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = co
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn9870(m, b+2816, b+416, b+400, b+384)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
y:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	Fn10157(m, b+720, b+368, 433496, 3739056)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if H != 72 {
		goto z
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad != 1 {
		z = ad
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(i)
A:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(i, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+720))
	J = base.I32_trunc_sat_f64_u(cp)
	t = d + J
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aO) <= uint32(e) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aP) <= uint32(e) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+aQ+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	if base.I32_wrap_i64(af) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(J)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	bN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	Fn9424(m, b+688, b+256, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
C:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	o = 1
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ah+-1) {
		goto D
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto n
	}
b:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	Fn10157(m, b+736, b+16, 317016, 3738984)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	if 1 < uint64(B+-1) {
		goto E
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto k
	}
g:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 2832
	return
a:
	return
s:
	l = base.I32_trunc_sat_f64_u(cl)
	goto t
j:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	Fn9162(m, b+2816, b+512, 433120, 3738768)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto v
w:
	cn = *(*float64)(unsafe.Add(a, uint32(b)+752))
	r = base.F64_convert_i32_u(base.B2i32(Z == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cn) == 0))
	goto x
F:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ae
	goto e
c:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	Fn9878(m, b+2816, b+320, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	o = base.B2i32(base.I32_wrap_i64(z) == 1)
	goto f
z:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&-129 != 67 {
		z = y
		goto c
	}
	if y != 1 {
		z = y
		goto c
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	Fn9060(m, b+2816, b+352, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	o = 1
	goto f
l:
	if base.F64_gt(i, float64(0)) != 0 {
		goto G
	}
	I = 0
H:
	e = I
	goto A
G:
	I = -1
	goto H
m:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	Fn9878(m, b+704, b+288, b+272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = 1
	goto f
B:
	if f&4398046511104 != 0 {
		K = b + 2816
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
n:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bT
	Fn10157(m, b+2816, b+224, 433496, 3739128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ai
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bU
	aj = ai & 4294967295
	if o == 0 {
		goto I
	}
	u = base.I32_wrap_i64(aj)
	if u == 72 {
		goto J
	}
	if u == 81 {
		goto K
	}
	if u != 0 {
		goto L
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ah == 0 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	aV = Fn10003(m, b+240)
	a = m.M
	if aV == 0 {
		goto b
	}
	goto n
I:
	if aj == 0 {
		goto F
	}
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	Fn9292(m, b+640, b+208, b+192, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	goto b
h:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b9
	goto b
L:
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	Fn9292(m, b+656, b+64, b+48, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
K:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ao
	Fn9062(m, b+560, b+160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto o
	}
	q = base.I32_trunc_sat_f64_u(k)
M:
	if base.F64_ne(k, base.F64_convert_i32_u(q)) != 0 {
		goto p
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+688))
	O = d + base.I32_trunc_sat_f64_u(cs)
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != -1 {
		W = P
		goto N
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	v = b + 144
	a0 = 0
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = *(*float64)(unsafe.Add(a, uint32(v)))
	R = Q + base.I32_trunc_sat_f64_u(ct)
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2-a3+Q)))
	if a4&2147483647 == 2147483646 {
		V = a0
		goto O
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(h))) = b3
	S = Fn9061(m, h)
	a = m.M
	T = 0
	if T < S {
		goto P
	}
	U = T
Q:
	V = U
O:
	m.G0 = h + 16
	W = V
N:
	if uint32(W) <= uint32(q) {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
S:
	*(*uint8)(unsafe.Add(a, uint32(d+a5+q)+4)) = uint8(Y)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
	goto h
J:
	cq = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto q
	}
	p = base.I32_trunc_sat_f64_u(j)
T:
	if 2147483646 < uint32(p) {
		goto r
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto r
	}
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn10112(m, base.I32_trunc_sat_f64_u(cq), p, b+80)
	a = m.M
	an = A
	ay = float64(0)
U:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ay
	goto h
q:
	if base.F64_gt(j, float64(0)) != 0 {
		goto V
	}
	L = 0
W:
	p = L
	goto T
V:
	L = -1
	goto W
r:
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn9292(m, b+2816, b+128, b+112, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	an = bZ
	ay = cr
	goto U
o:
	if base.F64_gt(k, float64(0)) != 0 {
		goto X
	}
	N = 0
Y:
	q = N
	goto M
X:
	N = -1
	goto Y
P:
	U = S
	goto Q
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		X = 0
		goto Z
	}
	az = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), az)), g)
	if base.F64_lt(C, float64(0)) != 0 {
		goto aa
	}
	aA = C
ab:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
Z:
	Y = X
	goto S
aa:
	aA = base.F64_add(C, az)
	goto ab
E:
	if B == 0 {
		goto g
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	a9 = Fn10003(m, b)
	a = m.M
	if a9 != 0 {
		goto k
	}
	goto g
	goto g
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, al, am, an, ao, p, ap, i, g, q int32
	var j, k, d, r, aq, ar, s, as, at, au, av, t, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN int32
	var c, u, aO, aP, aQ, aR, aS, aT, aU, aV, v, w, x, y, aW, aX int64
	var aY, aZ, z, A, a0, a1, a2, a3, B, C, a4, a5, D, E, a6, F int64
	var a7, a8, G, H, e, a9, ba, bb, bc, f, I, J, bd, be, bf, bg int64
	var bh, bi, bj, l, bk, bl, bm, bn, bo, bp, bq, K, L, br, bs, bt int64
	var bu, bv, bw, N, O, bx, by, bz, bA, P, Q, bB, bC, bD, bE, bF int64
	var bG, n, o, R, S, bH, bI, T, U, V, bJ, W, bK, X, Y, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, Z, aa, bX, bY int64
	var bZ, b0, b1, ab, ac, ad, ae float64
	af = m.G0
	b = af - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ag-(b+848)) < 131073 {
		goto j
	}
	Fn8678(m, b+848)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u == c {
		goto k
	}
	if u != 7 {
		goto l
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bZ) == 0 {
		goto k
	}
l:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	Fn10157(m, b+816, b+624, 162888, 3931224)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aQ
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	Fn10157(m, b+800, b+608, 241168, 3931296)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	Fn9870(m, b+704, b+592, b+576, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	Fn10157(m, b+704, b+544, 444304, 3931368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	Fn9881(m, b+704, b+528, b+512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	Fn10157(m, b+704, b+496, 444216, 3931440)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	Fn9881(m, b+704, b+480, b+464)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a6
	p = 0
	F = E & 4294967295
	if F == 72 {
		i = p
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	Fn9115(m, b+704, b+448)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	Fn10116(m, b+432)
	a = m.M
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = base.I32_trunc_sat_f64_u(b0)
m:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	q = base.I32_trunc_sat_f64_u(b1)
	j = g + q
	k = g + i
	d = p
n:
	if F != 72 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r <= d {
		goto b
	}
	if uint32(r) <= uint32(d) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aq) <= uint32(d) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+ar+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	if base.I32_wrap_i64(V) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(q)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	Fn9424(m, b+752, b+112, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
q:
	h = d + 1
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	Fn10157(m, b+736, b+96, 443768, 3931512)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	Fn9870(m, b+704, b+80, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	Fn10157(m, b+704, b+32, 444216, 3931584)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn9881(m, b+704, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		d = h
		goto n
	}
a:
	return
k:
	Fn10017(m, 42, 96968)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	goto d
b:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bf != 0 {
		goto r
	}
	if i == 0 {
		goto s
	}
r:
	Fn10117(m)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	Fn9116(m, b+704, b+384)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
s:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn10157(m, b+704, b+368, 162944, 3931656)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	if 1 < uint64(l+-1) {
		goto t
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto f
	}
g:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	Fn10157(m, b+704, b+224, 444320, 3931872)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	Fn9881(m, b+704, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	Fn10157(m, b+704, b+176, 241168, 3931944)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	R = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	Fn9870(m, b+704, b+160, b+144, b+128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2896
	return
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	Fn9207(m, b+704, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bc
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(at) < 3 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(au) <= 2 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+av)+16))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(J+-1) {
		goto v
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		h = d
		goto e
	}
	goto b
p:
	if e&4398046511104 != 0 {
		s = b + 704
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
h:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = I
	goto i
u:
	if f&4398046511104 != 0 {
		t = b + 672
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
v:
	if J == 0 {
		h = d
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	aw = Fn10003(m, b+400)
	a = m.M
	if aw == 0 {
		h = d
		goto e
	}
	goto b
f:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	Fn10157(m, b+784, b+336, 241168, 3931728)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	L = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	br = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	Fn9870(m, b+704, b+320, b+304, b+288)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	Fn10157(m, b+704, b+272, 444216, 3931800)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	Fn9881(m, b+704, b+256, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
t:
	if l == 0 {
		goto g
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	az = Fn10003(m, b+352)
	a = m.M
	if az == 0 {
		goto g
	}
	goto f
	goto f
}
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ac, b, ad, ae, af, i, e, c, ag, ah, ai, aj, j, ak, al, k int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, l, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG int32
	var d, n, o, p, q, r, s, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, t, aR, aS, u, f, aT, aU, aV, aW, aX, v, w, aY, aZ, a0 int64
	var a1, g, a2, a3, a4, a5, a6, a7, a8, a9, x, ba, bb, bc, bd, be int64
	var bf, y, z, bg, bh, bi, bj, bk, bl, bm, bn, A, B, bo, bp, bq int64
	var br, h, bs, bt, bu, bv, bw, bx, C, D, E, F, G, H, by, bz int64
	var I, bA, bB, J, bC, bD, bE, bF, K, bG, bH, L, N, O, P, Q int64
	var R, bI, bJ, S, T, U, V, bK, bL, bM, bN, bO, bP, W, bQ, bR int64
	var X, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, Y, Z, b5, aa, ab float64
	ac = m.G0
	b = ac - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ad-(b+960)) < 131073 {
		goto e
	}
	Fn8678(m, b+960)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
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
	af = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, af, 8)
	a = m.M
	c = i + e
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bU
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bV
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	bW = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bW
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bX
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	bY = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bY
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	bZ = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bZ
	s = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto s
	}
	Fn10056(m, e)
	a = m.M
s:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	Fn10157(m, b+928, b+656, 444304, 4514064)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if aL != 1 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if aM != 1 {
		goto f
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(b1, b0)
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aS
	Fn10157(m, b+944, b+608, 587320, 4514136)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = b3
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aT
	if f == 0 {
		goto h
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = base.I32_trunc_sat_f64_u(b4)
	if f != 7 {
		goto u
	}
	if j == 0 {
		goto h
	}
u:
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = Fn10113(m, ak+5084, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(al)
	k = base.I32_wrap_i64(f)
	if k == 81 {
		goto v
	}
	if k != 72 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(i+j)+12))
	if am == 0 {
		goto x
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	Fn10157(m, b+880, b+448, 97256, 4515000)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	Fn9870(m, l0, b+432, b+416, b+400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
y:
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a7
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if l == 81 {
		goto z
	}
	if l != 72 {
		goto A
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ax = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(b5))+12))
	if ax == 0 {
		goto B
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn10157(m, b+864, b+144, 97264, 4515144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	Fn9870(m, b+896, b+128, b+112, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
C:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
j:
	m.G0 = b + 3008
	return
a:
	return
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	Fn9558(m, b+816, b+640, b+624)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	t = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = b2
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
	goto g
k:
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bx
	goto i
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	Fn9106(m, l0, b+496, b+480, b+464)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto k
h:
	Fn10017(m, 42, 97192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn10157(m, b+848, b+336, 97256, 6257544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	Fn9870(m, b+912, b+320, b+304, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto i
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	Fn8778(m, b+784, b+592)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(x+-1) {
		goto D
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto l
	}
	goto b
x:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	Fn8733(m, l0, b+384, b+368, b+352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto y
l:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	Fn10157(m, b+880, b+560, 97256, 4515072)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	Fn9870(m, l0, b+544, b+528, b+512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto k
D:
	if x == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bb
	aq = Fn10003(m, b+576)
	a = m.M
	if aq == 0 {
		goto b
	}
	goto l
m:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto j
c:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9179(m, b+896, b+176, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
A:
	S = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn10157(m, b+832, b+48, 97264, 6257616)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	Fn9870(m, b+816, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto j
z:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	Fn8778(m, b+720, b+272)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(K+-1) {
		goto E
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto d
	}
	goto c
B:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	bA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9192(m, b+896, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto C
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	Fn10157(m, b+864, b+240, 97264, 4515216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	Fn9870(m, b+896, b+224, b+208, b+192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
E:
	if K == 0 {
		goto c
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	aB = Fn10003(m, b+256)
	a = m.M
	if aB == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, at, c, A, au, av, aw, ax, d, ay, e, p, az int32
	var B, C, D, aA, aB, aC, aD, aE, E, f, aF, g, q, aG, F, G int32
	var H, aH, aI, aJ, aK, I, h, aL, i, r, aM, J, K, L, aN, aO int32
	var aP, aQ, N, j, aR, k, s, aS, O, P, Q, aT, aU, aV, aW, R int32
	var l, aX, n, t, aY, S, T, U, aZ, a0, a1, a2, a3 int32
	var o, V, a4, a5, a6, W, X, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, u, v, Y, Z, bp, bq, aa int64
	var br, bs, ab, ac, bt, bu, bv, bw, bx, by, bz, bA, ad, ae, bB, bC int64
	var bD, bE, af, ag, bF, bG, ah, bH, bI, bJ, bK, bL, bM, bN, bO, w int64
	var x, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ai int64
	var aj, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, y, z, ak, al, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, am, an, cs, ct, ao, ap, cu, cv, cw, cx, cy, cz float64
	aq = m.G0
	b = aq - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+880)) < 131073 {
		goto c
	}
	Fn8678(m, b+880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	at = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = c + l1
	cp = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cp
	V = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	Fn10157(m, b+816, b+608, 376, 3191640)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	Fn8763(m, b+752, b+592)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	X = 4688553700958928896
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn9218(m, b+800, b+576, b+560, b+544)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	Fn9876(m, b+864, b+528, b+512, b+496, b+480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto m
	}
	d = 0
n:
	if d == 0 {
		e = at
		goto o
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ay
o:
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[18])))
	if int32(uint32(p)>>16) != e {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	B = c + az
	C = p & 65535
	D = C << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bm
	cr = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cr
p:
	u = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	Y = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn9870(m, b+704, b+448, b+432, b+416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(aa+-1) {
		goto q
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+704))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
b:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	ag = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn9906(m, b+656, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ah+-1) {
		goto r
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto f
	}
g:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
s:
	m.G0 = b + 2928
	return
a:
	return
m:
	d = base.I32_trunc_sat_f64_u(cq)
	goto n
d:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn9162(m, b+720, b+464, 264544, 3191712)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
t:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aD == 0 {
		goto v
	}
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	Fn9166(m, b+720, b+384, 128088, b+368, 3191784, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bw
	E = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto w
	}
	f = E
x:
	if f == 0 {
		g = E
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aF
y:
	if g == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != g {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aG
	G = q & 65535
	H = G << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	ct = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ct
z:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	Fn9870(m, b+720, b+336, b+320, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
q:
	if aa == 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	aC = Fn10003(m, b+400)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto e
w:
	f = base.I32_trunc_sat_f64_u(cs)
	goto x
h:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	Fn9162(m, b+720, b+352, 245744, 3191856)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto z
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	I = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto A
	}
	h = I
B:
	if h == 0 {
		i = I
		goto C
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aL
C:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[20])))
	if int32(uint32(r)>>16) != i {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	J = c + aM
	K = r & 65535
	L = K << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	cv = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cv
D:
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	Fn9870(m, b+768, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aP == 0 {
		goto u
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	Fn9166(m, b+848, b+176, 133880, b+160, 3192000, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bY
	N = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto E
	}
	j = N
F:
	if j == 0 {
		k = N
		goto G
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aR
G:
	if k == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(s)>>16) != k {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + aS
	P = s & 65535
	Q = P << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	cx = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cx
H:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn9881(m, b+720, b+128, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	aV = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aV == 0 {
		goto t
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	Fn9166(m, b+720, b+96, 127912, b+80, 3192144, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	R = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto I
	}
	l = R
J:
	if l == 0 {
		n = R
		goto K
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aX
K:
	if n == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(t)>>16) != n {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aY
	T = t & 65535
	U = T << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	cz = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cz
l:
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
	ak = 4681758444221366272
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto s
r:
	if ah == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	aK = Fn10003(m, b+256)
	a = m.M
	if aK == 0 {
		goto g
	}
	goto f
A:
	h = base.I32_trunc_sat_f64_u(cu)
	goto B
i:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	Fn9162(m, b+720, b+240, 269176, 3191928)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto D
E:
	j = base.I32_trunc_sat_f64_u(cw)
	goto F
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	Fn9162(m, b+720, b+144, 277704, 3192072)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto H
I:
	l = base.I32_trunc_sat_f64_u(cy)
	goto J
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9162(m, b+720, b+64, 245008, 3192216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, at, c, A, au, av, aw, ax, d, ay, e, p, az int32
	var B, C, D, aA, aB, aC, aD, aE, E, f, aF, g, q, aG, F, G int32
	var H, aH, aI, aJ, aK, I, h, aL, i, r, aM, J, K, L, aN, aO int32
	var aP, aQ, N, j, aR, k, s, aS, O, P, Q, aT, aU, aV, aW, R int32
	var l, aX, n, t, aY, S, T, U, aZ, a0, a1, a2, a3 int32
	var o, V, a4, a5, a6, W, X, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, u, v, Y, Z, bp, bq, aa int64
	var br, bs, ab, ac, bt, bu, bv, bw, bx, by, bz, bA, ad, ae, bB, bC int64
	var bD, bE, af, ag, bF, bG, ah, bH, bI, bJ, bK, bL, bM, bN, bO, w int64
	var x, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ai int64
	var aj, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, y, z, ak, al, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, am, an, cs, ct, ao, ap, cu, cv, cw, cx, cy, cz float64
	aq = m.G0
	b = aq - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+880)) < 131073 {
		goto c
	}
	Fn8678(m, b+880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	at = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = c + l1
	cp = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cp
	V = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	Fn10157(m, b+816, b+608, 376, 3584040)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	Fn8763(m, b+752, b+592)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	X = 4688553700958928896
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn9218(m, b+800, b+576, b+560, b+544)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	Fn9876(m, b+864, b+528, b+512, b+496, b+480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto m
	}
	d = 0
n:
	if d == 0 {
		e = at
		goto o
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ay
o:
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(p)>>16) != e {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	B = c + az
	C = p & 65535
	D = C << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bm
	cr = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cr
p:
	u = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	Y = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn9870(m, b+704, b+448, b+432, b+416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(aa+-1) {
		goto q
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+704))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
b:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	ag = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn9906(m, b+656, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ah+-1) {
		goto r
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto f
	}
g:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
s:
	m.G0 = b + 2928
	return
a:
	return
m:
	d = base.I32_trunc_sat_f64_u(cq)
	goto n
d:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn9162(m, b+720, b+464, 264544, 3584112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
t:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aD == 0 {
		goto v
	}
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	Fn9166(m, b+720, b+384, 128088, b+368, 3584184, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bw
	E = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto w
	}
	f = E
x:
	if f == 0 {
		g = E
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aF
y:
	if g == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[24])))
	if int32(uint32(q)>>16) != g {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aG
	G = q & 65535
	H = G << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	ct = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ct
z:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	Fn9870(m, b+720, b+336, b+320, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
q:
	if aa == 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	aC = Fn10003(m, b+400)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto e
w:
	f = base.I32_trunc_sat_f64_u(cs)
	goto x
h:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	Fn9162(m, b+720, b+352, 245744, 3584256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto z
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	I = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto A
	}
	h = I
B:
	if h == 0 {
		i = I
		goto C
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aL
C:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[25])))
	if int32(uint32(r)>>16) != i {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	J = c + aM
	K = r & 65535
	L = K << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	cv = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cv
D:
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	Fn9870(m, b+768, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aP == 0 {
		goto u
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	Fn9166(m, b+848, b+176, 133880, b+160, 3584400, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bY
	N = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto E
	}
	j = N
F:
	if j == 0 {
		k = N
		goto G
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aR
G:
	if k == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(s)>>16) != k {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + aS
	P = s & 65535
	Q = P << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	cx = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cx
H:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn9881(m, b+720, b+128, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	aV = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aV == 0 {
		goto t
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	Fn9166(m, b+720, b+96, 127912, b+80, 3584544, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	R = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto I
	}
	l = R
J:
	if l == 0 {
		n = R
		goto K
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aX
K:
	if n == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[27])))
	if int32(uint32(t)>>16) != n {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aY
	T = t & 65535
	U = T << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	cz = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cz
l:
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
	ak = 4689050267897823232
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto s
r:
	if ah == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	aK = Fn10003(m, b+256)
	a = m.M
	if aK == 0 {
		goto g
	}
	goto f
A:
	h = base.I32_trunc_sat_f64_u(cu)
	goto B
i:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	Fn9162(m, b+720, b+240, 269176, 3584328)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto D
E:
	j = base.I32_trunc_sat_f64_u(cw)
	goto F
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	Fn9162(m, b+720, b+144, 305744, 3584472)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto H
I:
	l = base.I32_trunc_sat_f64_u(cy)
	goto J
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9162(m, b+720, b+64, 245008, 3584616)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, g, i, ag, ah, ai, w, p, x, d, y int32
	var aj, ak, z, al, am, q, an, ao, ap, A, aq, h, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var c, B, C, D, j, E, F, aG, aH, aI, aJ, aK, aL, G, H, aM int64
	var aN, aO, aP, e, aQ, r, I, aR, aS, s, aT, aU, t, f, J, K int64
	var aV, aW, k, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, l, a7, a8 int64
	var a9, ba, bb, bc, bd, be, L, bf, bg, bh, bi, bj, bk, N, O, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, n, bA int64
	var bB, bC, bD, bE, bF, bG, P, bH, bI, Q, bJ, bK, R, S, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5 int64
	var b6, b7, b8, b9, ca, T, cb, u, v, cc, U, V, o, W, X, cd float64
	var ce, Y, Z, aa, cf float64
	ab = m.G0
	b = ab - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+1088)) < 131073 {
		goto j
	}
	Fn8678(m, b+1088)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	C = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	Fn9121(m, l0, b+704, b+688, b+672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = g + l1
	b6 = *(*float64)(unsafe.Add(a, uint32(i)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = b6
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = E
	b7 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = b7
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	Fn9876(m, b+1040, b+656, b+640, b+624, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	Fn9921(m, b+1024, b+592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	H = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1032)))
	if H == 72 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	Fn9115(m, b+1008, b+576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	Fn10116(m, b+560)
	a = m.M
o:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	w = base.I32_trunc_sat_f64_u(b8)
	p = g + w
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = af
k:
	if H != 72 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y <= d {
		goto c
	}
	if uint32(y) <= uint32(d) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aj) <= uint32(d) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+ak+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	u = base.F64_reinterpret_i64(e)
	s = 1
l:
	h = d + 1
	o = u
	k = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = o
	if x == 81 {
		goto r
	}
	if x != 72 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(b9))+12))
	if ar == 0 {
		goto t
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn10157(m, b+928, b+336, 296120, 5909496)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	Fn9870(m, b+960, b+320, b+304, b+288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Y = ce
	P = bG
u:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = Y
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn8778(m, b+736, b+160)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(Q+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto f
	}
m:
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	Fn8759(m, b+832, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		d = h
		goto k
	}
a:
	return
c:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if b3 != 0 {
		goto w
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(cf) == 0 {
		goto x
	}
w:
	Fn10117(m)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b5
	Fn9116(m, b+832, b+512)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
x:
	m.G0 = b + 3136
	return
p:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	Fn9207(m, b+832, b+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+840))
	v = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	q = g + base.I32_trunc_sat_f64_u(cc)
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(an) < 3 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ao) <= 2 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+ap)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(K+-1) {
		goto z
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+800))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		h = d
		o = v
		k = t
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(w)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	Fn9424(m, b+832, b+496, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+832))
	u = cb
	s = aS
	goto l
q:
	if e&4398046511104 == 0 {
		goto A
	}
	z = b + 832
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+832))
	T = ca
	r = aQ
B:
	if base.I32_wrap_i64(r) != 0 {
		u = T
		s = r
		goto l
	}
	goto b
A:
	T = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	r = int64(uint64(e)>>43) & 255
	goto B
g:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = J
	goto h
y:
	if f&4398046511104 != 0 {
		A = b + 800
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
z:
	if K == 0 {
		h = d
		o = v
		k = t
		goto d
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aq = Fn10003(m, b+528)
	a = m.M
	if aq != 0 {
		goto c
	}
	h = d
	o = v
	k = t
	goto d
i:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	Fn9626(m, b+832, b+384, b+368, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bF
	goto e
s:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	Fn10157(m, b+912, b+224, 296120, 6316368)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	Fn9870(m, b+832, b+208, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Y = cd
	P = bz
	goto u
r:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	Fn8778(m, b+768, b+480)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(L+-1) {
		goto C
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+768))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto n
	}
	goto i
t:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	Fn8725(m, b+832, b+272, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bc
	goto e
n:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn10157(m, b+832, b+448, 296120, 5909568)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn9870(m, b+832, b+432, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bq
	goto e
C:
	if L == 0 {
		goto i
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	av = Fn10003(m, b+464)
	a = m.M
	if av == 0 {
		goto i
	}
	goto n
f:
	R = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9303(m, b+944, b+128, b+112, 1512546099)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn9876(m, b+832, b+96, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = h
	goto k
v:
	if Q == 0 {
		goto m
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	aB = Fn10003(m, b+144)
	a = m.M
	if aB == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn5738(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var an, a, ao, ap, aq, ar, as, i, t, l, d, u, at, au, v, av int32
	var n, aw, ax, ay, w, az, aA, aB, e, j, aC, x, aD, aE, y, o int32
	var aF, aG, aH, z, aI, aJ, aK, A, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ int32
	var c, a0, a1, B, C, a2, a3, a4, a5, f, a6, a7, a8, a9, g, D int64
	var E, ba, bb, bc, bd, be, F, G, H, bf, I, bg, bh, p, J, K int64
	var bi, bj, L, N, q, O, bk, bl, bm, bn, bo, k, h, r, P, bp int64
	var bq, Q, R, S, br, bs, bt, bu, T, U, bv, V, bw, bx, by, s int64
	var bz, W, X, bA, bB, bC, bD, Y, Z, aa, ab, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, ac, ad, bO, bP, bQ, bR, ae, bS, bT, bU, bV int64
	var af, bW, ag, ah, bX, bY, bZ, b0 int64
	var b1, b2, ai, aj, b3, b4, b5, b6, b7, ak, b8, al, am float64
	an = m.G0
	a = an - 2832
	m.G0 = a
	if 33030144 <= uint32(a+784) {
		goto m
	}
	ao = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(ao-(a+784)) < 131073 {
		goto m
	}
	Fn8678(m, a+784)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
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
	a0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a1
	Fn10157(m, a+768, a+480, 622128, 4647984)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = B
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+768))
	C = int64(*(*uint32)(unsafe.Add(b, uint32(a)+776)))
	if C == 72 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a3
	Fn9115(m, a+752, a+464)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a5
	Fn10116(m, a+448)
	b = m.M
q:
	as = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	t = base.I32_trunc_sat_f64_u(b1)
	l = i + t
	d = as
b:
	if C != 72 {
		goto r
	}
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	if u <= d {
		goto d
	}
	if uint32(u) <= uint32(d) {
		goto e
	}
	at = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(at) <= uint32(d) {
		goto e
	}
	au = *(*int32)(unsafe.Add(b, uint32(l)+4))
	f = *(*int64)(unsafe.Add(b, uint32(i+au+d<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
f:
	H = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = H
	bf = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bf
	if base.I32_wrap_i64(H) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(t)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = I
	bg = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bg
	Fn9424(m, a+720, a+384, d)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
t:
	e = d + 1
g:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bh
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = p
	J = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = J
	j = base.I32_wrap_i64(J)
	if uint32(j+-80) < 12 {
		r = p
		goto n
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+736))
	K = 0
	if j == 72 {
		k = K
		goto h
	}
	if j == 195 {
		k = K
		goto h
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bj
	Fn9115(m, a+608, a+368)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = L
	Fn10116(m, a+352)
	b = m.M
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+720))
	x = base.I32_trunc_sat_f64_u(b5)
	q = *(*int64)(unsafe.Add(b, uint32(a)+728))
	O = q & 4294967295
	if O != 0 {
		goto u
	}
	if x == 0 {
		k = q
		goto h
	}
u:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bl
	Fn8912(m, a+608, a+320)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bn
	Fn9207(m, a+608, a+304)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+616))
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+608))
	ak = b6
	A = base.B2i32(O == 0) | base.B2i32(x != 0)
	W = bo
	X = q
v:
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = W
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = ak
	if X != 0 {
		goto w
	}
	if A == 0 {
		goto x
	}
w:
	Fn10117(m)
	b = m.M
	bA = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bB
	Fn9116(m, a+608, a+224)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
x:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bD
	Fn10157(m, a+608, a+208, 622144, 4648056)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Fn10157(m, a+608, a+192, 139696, 4648128)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aa
	aO = Fn10129(m, a+176, 123720, 3)
	b = m.M
	if aO == 0 {
		d = e
		goto b
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bF
	Fn10157(m, a+656, a+160, 622144, 4648200)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bH
	Fn10157(m, a+640, a+144, 134776, 4648272)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(a)+648))
	if aR != 7 {
		goto y
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+640))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		d = e
		goto b
	}
y:
	bI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bJ
	Fn10157(m, a+608, a+128, 622128, 4648344)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bN
	Fn10157(m, a+608, a+112, 622144, 4648416)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ac
	Fn10157(m, a+624, a+96, 134776, 4648488)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bR
	Fn9886(m, a+512, a+80, a+64)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(ae+-1) {
		goto z
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+512))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		d = e
		goto b
	}
o:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bV
	Fn10157(m, a+608, a+32, 622144, 4648560)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = af
	bW = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bW
	if base.I32_wrap_i64(af) == 0 {
		goto p
	}
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ag
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ah
	bX = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bY
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	Fn9166(m, a+608, a+16, 134776, a, 4648632, 1)
	b = m.M
	aY = m.ExcPending
	if aY == 0 {
		bZ = *(*int64)(unsafe.Add(b, uint32(a)+616))
		*(*int64)(unsafe.Add(b, uint32(a)+648)) = bZ
		b0 = *(*int64)(unsafe.Add(b, uint32(a)+608))
		*(*int64)(unsafe.Add(b, uint32(a)+640)) = b0
		d = e
		goto b
	}
a:
	return
p:
	Fn10017(m, 42, 96824)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = G
	goto f
d:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if bc != 0 {
		goto A
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto B
	}
A:
	Fn10117(m)
	b = m.M
	bd = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = be
	Fn9116(m, a+608, a+400)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
B:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(l0))) = F
	m.G0 = a + 2832
	return
r:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a7
	Fn9207(m, a+608, a+432)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a9
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+752))
	n = i + base.I32_trunc_sat_f64_u(b2)
	aw = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(aw) < 3 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(ax) <= 2 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(b, uint32(n)+4))
	g = *(*int64)(unsafe.Add(b, uint32(i+ay)+16))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g
j:
	E = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(E+-1) {
		goto D
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+576))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		e = d
		goto g
	}
	goto d
s:
	if f&4398046511104 != 0 {
		v = a + 608
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
i:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = D
	goto j
C:
	if g&4398046511104 != 0 {
		w = a + 576
		*(*int64)(unsafe.Add(b, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
D:
	if E == 0 {
		e = d
		goto g
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bb
	az = Fn10003(m, a+416)
	b = m.M
	if az == 0 {
		e = d
		goto g
	}
	goto d
k:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+696))
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+688))
	ak = b7
	A = 0
	W = bz
	X = s
	goto v
c:
	U = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = U
	bv = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bv
	if base.I32_wrap_i64(U) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(y)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = V
	bw = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bw
	Fn9424(m, a+672, a+336, 1)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
E:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = by
	s = k
	goto k
l:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = T
	goto c
n:
	if j&-129 != 67 {
		goto F
	}
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	bp = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bq
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	Fn9060(m, a+688, a+256, a+240)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = r
	goto k
h:
	if j != 72 {
		r = k
		goto n
	}
	y = base.I32_trunc_sat_f64_u(b4)
	o = i + y
	aF = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aF) < 2 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aG) <= 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(b, uint32(o)+4))
	h = *(*int64)(unsafe.Add(b, uint32(i+aH)+8))
	if h == 0 {
		goto l
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+608)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		z = a + 608
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
F:
	R = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = S
	br = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = S
	Fn9878(m, a+608, a+288, a+272)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bu
	s = r
	goto k
z:
	if ae == 0 {
		goto o
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bT
	aW = Fn10003(m, a+48)
	b = m.M
	if aW != 0 {
		d = e
		goto b
	}
	goto o
	goto p
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, aD, aE, e, c, J, aF, aG, f, aH, g, s, aI, K, L int32
	var N, aJ, aK, aL, t, O, h, aM, i, u, aN, P, Q, R, aO, aP int32
	var aQ, S, j, aR, k, v, aS, T, U, V, aT, aU, aV, aW, W, l int32
	var aX, n, w, aY, X, Y, Z, aZ, a0, aa, o, a1, p, x, a2, ab int32
	var ac, ad, a3, a4, ae, q, a5, r, y, a6, af, ag, ah, a7, a8, a9 int32
	var d, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, z, A, bm int64
	var bn, bo, bp, bq, br, ai, bs, bt, bu, bv, bw, bx, by, bz, aj, ak int64
	var al, am, bA, bB, B, bC, bD, bE, bF, bG, bH, bI, bJ, bK, an, ao int64
	var bL, bM, bN, bO, bP, bQ, ap, bR, bS, aq, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, C, D, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, E, F int64
	var ar, as, cb, cc, cd, ce, cf, cg, ch, ci, G, H, cj, ck, cl, cm int64
	var cn, co, at, au, I, av, cp, cq, aw, ax, cr, cs, ay, az, aA, aB float64
	var ct, cu, cv, cw, cx, cy float64
	aC = m.G0
	b = aC - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aD-(b+624)) < 131073 {
		goto e
	}
	Fn8678(m, b+624)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	e = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+J))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(J)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aF == e {
		goto p
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	Fn9166(m, b+576, b+480, 146936, b+464, 3472080, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto q
	}
	f = 0
r:
	if f == 0 {
		g = e
		goto s
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aH
s:
	if g == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(s)>>16) != g {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + aI
	L = s & 65535
	N = L << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	co = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = co
t:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn9876(m, b+560, b+432, b+416, b+400, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ai+-1) {
		goto u
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+560))
	au = float64(0)
	t = base.F64_gt(at, au) | base.F64_lt(at, au) ^ 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	I = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	av = float64(0)
	if base.F64_gt(I, av)|base.F64_lt(I, av) != 0 {
		goto v
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	O = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto w
	}
	h = O
x:
	if h == 0 {
		i = O
		goto y
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aM
y:
	if i == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[31])))
	if int32(uint32(u)>>16) != i {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + aN
	Q = u & 65535
	R = Q << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	cq = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cq
z:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	am = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	Fn9870(m, b+608, b+336, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
v:
	B = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	if 1 < uint64(B+-1) {
		goto A
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto i
	}
c:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ap+-1) {
		goto B
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+544))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto j
	}
b:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	aa = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 7 {
		goto C
	}
	o = aa
D:
	if o == 0 {
		p = aa
		goto E
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a1
E:
	if p == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[32])))
	if int32(uint32(x)>>16) != p {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + a2
	ac = x & 65535
	ad = ac << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	cw = *(*float64)(unsafe.Add(a, uint32(ab+ad+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cw
F:
	E = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	ar = 4636666922610458624
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn9870(m, b+528, b+96, b+80, b+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	ae = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf == 7 {
		goto G
	}
	q = ae
H:
	if q == 0 {
		r = ae
		goto I
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a5
I:
	if r == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[33])))
	if int32(uint32(y)>>16) != r {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + a6
	ag = y & 65535
	ah = ag << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cg
	cy = *(*float64)(unsafe.Add(a, uint32(af+ah+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cy
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
p:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = base.I32_trunc_sat_f64_u(cn)
	goto r
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	Fn9162(m, b+528, b+448, 296264, 3472152)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto t
u:
	if base.B2i32(ai == 0) != 0 {
		t = 1
		goto g
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	aL = Fn10003(m, b+368)
	a = m.M
	t = base.B2i32(aL == 0)
	goto g
w:
	h = base.I32_trunc_sat_f64_u(cp)
	goto x
h:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	Fn9162(m, b+528, b+352, 264544, 3472224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
i:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	S = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH == 7 {
		goto J
	}
	j = S
K:
	if j == 0 {
		k = S
		goto L
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aR
L:
	if k == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[34])))
	if int32(uint32(v)>>16) != k {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + aS
	U = v & 65535
	V = U << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	cs = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cs
M:
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	Fn9870(m, b+528, b+256, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bQ
	goto c
A:
	if B == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	aQ = Fn10003(m, b+288)
	a = m.M
	if aQ == 0 {
		goto c
	}
	goto i
J:
	j = base.I32_trunc_sat_f64_u(cr)
	goto K
n:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	Fn9162(m, b+528, b+272, 296304, 3472296)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto M
j:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aq+-1) {
		goto N
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto d
	}
	goto b
B:
	if ap == 0 {
		goto b
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	aV = Fn10003(m, b+208)
	a = m.M
	if aV == 0 {
		goto b
	}
	goto j
d:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	W = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto O
	}
	l = W
P:
	if l == 0 {
		n = W
		goto Q
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aX
Q:
	if n == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[35])))
	if int32(uint32(w)>>16) != n {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + aY
	Y = w & 65535
	Z = Y << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	cu = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cu
R:
	C = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	Fn9870(m, b+528, b+160, b+144, b+128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
N:
	if aq == 0 {
		goto d
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	aW = Fn10003(m, b+192)
	a = m.M
	if aW != 0 {
		goto b
	}
	goto d
O:
	l = base.I32_trunc_sat_f64_u(ct)
	goto P
o:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	Fn9162(m, b+528, b+176, 296344, 3472368)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
C:
	o = base.I32_trunc_sat_f64_u(cv)
	goto D
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn9162(m, b+528, b+112, 267928, 3472440)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto F
G:
	q = base.I32_trunc_sat_f64_u(cx)
	goto H
l:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn9162(m, b+528, b+48, 296184, 3472512)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, at, A, e, g, au, h, t, av, B, C, D, aw int32
	var ax, ay, az, aA, E, F, i, aB, j, u, aC, G, H, I, aD, aE int32
	var aF, aG, aH, aI, k, l, J, aJ, aK, aL, aM, aN, K, d, n, aO int32
	var o, v, aP, L, N, O, aQ, aR, aS, aT, P, p, aU, q, w, aV int32
	var Q, R, S, aW, T, r, aX, s, x, aY, U, V, W, aZ, a0, a1 int32
	var c, X, a2, a3, a4, a5, a6, a7, a8, a9, Y, Z, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, f, aa, bk, bl, bm, bn, ab, ac, ad, ae int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, af, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ag, ah int64
	var bR, bS, ai, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aj int64
	var ak, b5, b6, al, am, b7, b8, b9, ca, cb, cc, cd, ce int64
	var an, ao, cf, cg, ch, ci, cj, ck, cl, y, ap, cm, cn, co, cp, z float64
	aq = m.G0
	b = aq - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+784)) < 131073 {
		goto c
	}
	Fn8678(m, b+784)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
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
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(X+-1) {
		goto p
	}
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto d
	}
e:
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto q
	}
	n = K
r:
	if n == 0 {
		o = K
		goto s
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aO
s:
	if o == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[36])))
	if int32(uint32(v)>>16) != o {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	L = d + aP
	N = v & 65535
	O = N << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bO
	cl = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cl
t:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn10157(m, b+736, b+176, 97528, 3480216)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	Fn7716(m, b+2832, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(ai+-1) {
		goto u
	}
	y = float64(0)
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_gt(ap, y)|base.F64_lt(ap, y) == 1 {
		goto g
	}
	z = y
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2848
	return
a:
	return
i:
	z = float64(0)
	goto h
b:
	z = float64(1)
	goto h
d:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto v
	}
	g = A
w:
	if g == 0 {
		h = A
		goto x
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = au
x:
	if h == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(t)>>16) != h {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	B = e + av
	C = t & 65535
	D = C << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a7
	cg = *(*float64)(unsafe.Add(a, uint32(B+D+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cg
y:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	Fn9870(m, b+768, b+544, b+528, b+512)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if ay == 0 {
		goto z
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	Fn9166(m, b+752, b+496, 147544, b+480, 3479856, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	Fn10157(m, b+2832, b+464, 146936, 3479928)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aa
	if f == 0 {
		goto k
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+736))
	E = base.I32_trunc_sat_f64_u(ch)
	if f != 7 {
		goto A
	}
	if E == 0 {
		goto k
	}
A:
	F = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto B
	}
	i = F
C:
	if i == 0 {
		j = F
		goto D
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = aB
D:
	if j == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(u)>>16) != j {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	G = e + aC
	H = u & 65535
	I = H << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bl
	cj = *(*float64)(unsafe.Add(a, uint32(G+I+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cj
E:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = 4681920072430649344
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bo
	Fn9876(m, b+704, b+432, b+416, b+400, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) != 72 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+E)+12))
	if aF == 0 {
		goto G
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn10157(m, b+656, b+304, 111680, 3480072)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	Fn9870(m, b+672, b+288, b+272, b+256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
p:
	if X == 0 {
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	at = Fn10003(m, b+576)
	a = m.M
	if at == 0 {
		goto e
	}
	goto d
v:
	g = base.I32_trunc_sat_f64_u(cf)
	goto w
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	Fn9162(m, b+2832, b+560, 244376, 3479784)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto y
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	i = base.I32_trunc_sat_f64_u(ci)
	goto C
l:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	Fn9162(m, b+2832, b+448, 280672, 3480000)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto E
F:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn10157(m, b+640, b+368, 111680, 6206784)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	Fn9870(m, b+688, b+352, b+336, b+320)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
G:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	k = Fn10049(m, aI, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	bA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	Fn10109(m, k, J, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(k)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	Fn9301(m, b+672, b+224, b+208)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
q:
	n = base.I32_trunc_sat_f64_u(ck)
	goto r
f:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	Fn9162(m, b+2832, b+192, 245536, 3480144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
g:
	P = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto H
	}
	p = P
I:
	if p == 0 {
		q = P
		goto J
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = aU
J:
	if q == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[39])))
	if int32(uint32(w)>>16) != q {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	Q = d + aV
	R = w & 65535
	S = R << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bW
	cn = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cn
K:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b0
	T = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto L
	}
	r = T
M:
	if r == 0 {
		s = T
		goto N
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = aX
N:
	if s == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[40])))
	if int32(uint32(x)>>16) != s {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	U = d + aY
	V = x & 65535
	W = V << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b2
	cp = *(*float64)(unsafe.Add(a, uint32(U+W+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cp
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	Fn9881(m, b+672, b+96, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	am = 4681920072430649344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9933(m, b+2832, b+64, b+48, b+32, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
u:
	if ai == 0 {
		goto i
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	aT = Fn10003(m, b+144)
	a = m.M
	if aT == 0 {
		goto i
	}
	goto g
H:
	p = base.I32_trunc_sat_f64_u(cm)
	goto I
m:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	Fn9162(m, b+2832, b+128, 280640, 3480288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto K
L:
	r = base.I32_trunc_sat_f64_u(co)
	goto M
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	Fn9162(m, b+2832, b+112, 244960, 3480360)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, y, c, f, ap, g, r, aq, z, A, B, ar, as int32
	var C, h, at, i, s, au, D, E, F, av, aw, e, ax, ay, az, aA int32
	var aB, aC, G, j, aD, k, t, aE, H, I, J, aF, aG, aH, l, aI int32
	var K, aJ, aK, aL, L, n, aM, o, u, aN, N, O, P, aO, aP, aQ int32
	var Q, p, aR, q, v, aS, R, S, T, aT, aU, aV, aW int32
	var d, aX, aY, aZ, a0, w, a1, a2, a3, a4, a5, a6, a7, a8, a9, U int64
	var V, ba, bb, bc, bd, be, bf, bg, bh, bi, W, bj, bk, bl, bm, X int64
	var bn, bo, x, bp, bq, br, bs, bt, bu, bv, bw, bx, Y, Z, aa, by int64
	var bz, bA, bB, bC, bD, ab, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, ac, ad, bV, bW, ae, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, af, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, ag, ah, cm, ai, aj, cn, co, cp, cq, cr float64
	var cs, ct, ak, al, cu, cv, cw float64
	am = m.G0
	b = am - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(an-(b+704)) < 131073 {
		goto e
	}
	Fn8678(m, b+704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto o
	}
	f = y
p:
	if f == 0 {
		g = y
		goto q
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ap
q:
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[41])))
	if int32(uint32(r)>>16) != g {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + aq
	A = r & 65535
	B = A << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aY
	ch = *(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ch
r:
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	if w == 0 {
		goto g
	}
	if w != 7 {
		goto s
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(ci) == 0 {
		goto g
	}
s:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	Fn10157(m, b+656, b+480, 262944, 3292800)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	C = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto t
	}
	h = C
u:
	if h == 0 {
		i = C
		goto v
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = at
v:
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[42])))
	if int32(uint32(s)>>16) != i {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + au
	E = s & 65535
	F = E << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	ck = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ck
w:
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	Fn9881(m, l0, b+448, b+432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	e = c + l1
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	cl = *(*float64)(unsafe.Add(a, uint32(e)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cl
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	Fn10157(m, b+624, b+416, 97528, 3292944)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	Fn9886(m, b+640, b+400, b+384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(W+-1) {
		goto x
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto i
	}
b:
	L = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto y
	}
	n = L
z:
	if n == 0 {
		o = L
		goto A
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aM
A:
	if o == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(u)>>16) != o {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	N = c + aN
	O = u & 65535
	P = O << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	ct = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ct
B:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	Fn9881(m, b+512, b+128, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ae+-1) {
		goto C
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+512))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto d
	}
k:
	m.G0 = b + 2752
	return
a:
	return
o:
	f = base.I32_trunc_sat_f64_u(cg)
	goto p
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn9162(m, b+544, b+496, 245536, 3292728)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto r
g:
	Fn10017(m, 42, 96968)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(cj)
	goto u
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	Fn9162(m, b+544, b+464, 279880, 3292872)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto w
i:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	Fn10157(m, b+688, b+352, 207456, 3293016)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if X == 0 {
		goto c
	}
	if X != 7 {
		goto D
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto c
	}
D:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	Fn10157(m, b+544, b+336, 244688, 3293088)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	bp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	if 1 < uint64(x+-1) {
		goto E
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto c
	}
	goto b
x:
	if W == 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	az = Fn10003(m, b+368)
	a = m.M
	if az == 0 {
		goto b
	}
	goto i
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	G = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto F
	}
	j = G
G:
	if j == 0 {
		k = G
		goto H
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aD
H:
	if k == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[44])))
	if int32(uint32(t)>>16) != k {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + aE
	I = t & 65535
	J = I << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	co = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = co
I:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	cp = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cp
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	Fn10157(m, b+592, b+288, 241728, 3293232)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn10157(m, b+544, b+272, 97528, 3293304)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	Fn9120(m, b+560, 2)
	a = m.M
	cr = *(*float64)(unsafe.Add(a, uint32(b)+560))
	l = c + base.I32_trunc_sat_f64_u(cr)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cq
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aI)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if K != 0 {
		goto J
	}
	aJ = Fn10115(m, 290512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aJ)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	Fn9394(m, b+544, b+256, 2219136, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
K:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	Fn9933(m, b+544, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
E:
	if x == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	aC = Fn10003(m, b+320)
	a = m.M
	if aC != 0 {
		goto b
	}
	goto c
F:
	j = base.I32_trunc_sat_f64_u(cn)
	goto G
l:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	Fn9162(m, b+544, b+304, 245448, 3293160)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(K)
	goto K
y:
	n = base.I32_trunc_sat_f64_u(cs)
	goto z
j:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	Fn9162(m, b+544, b+144, 290536, 3293376)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto B
d:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b0
	Q = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto L
	}
	p = Q
M:
	if p == 0 {
		q = Q
		goto N
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aR
N:
	if q == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(v)>>16) != q {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	R = c + aS
	S = v & 65535
	T = S << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	cv = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cv
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	cw = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	Fn10157(m, b+576, b+64, 241704, 3293520)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	Fn9876(m, b+544, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
C:
	if ae == 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	aQ = Fn10003(m, b+96)
	a = m.M
	if aQ != 0 {
		goto k
	}
	goto d
L:
	p = base.I32_trunc_sat_f64_u(cu)
	goto M
m:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	Fn9162(m, b+544, b+80, 245448, 3293448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn8848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bP, bQ, b, bR, bS, x, o, ao, ap, Z, bT, aq, y, ar, as, bU int32
	var bV, bW, at, au, av, z, bX, aa, c, g, A, B, aw, d, ax, ay int32
	var p, bY, bZ, b0, az, b1, aA, O, b2, b3, aB, q, b4, b5, b6, aC int32
	var b7, aD, aE, aF, aG, e, b8, C, aH, r, b9, ca, cb, aI, cc, aJ int32
	var aK, cd, aL, aM, ab, ce, aN, D, aO, s, cf, cg, ch, aP, ci, aQ int32
	var P, cj, aR, t, ck, cl, cm, aS, cn, aT, aU, co, aV, aW, cp, cq int32
	var cr, E, h, aX, aY, ac, cs, aZ, F, a0, a1, ct, cu, cv, a2, a3 int32
	var a4, G, cw, ad, cx, cy, cz, Q, R, cA, a5, a6, a7, a8, cB, cC int32
	var ae, cD, a9, ba, cE, cF, cG, bb, bc, bd, cH, be, S, bf, bg, T int32
	var cI, cJ, af, cK, U, V, cL, cM, W, cN, cO, bh, ag, bi, cP, H int32
	var u, bj, bk, ah, cQ, bl, I, bm, bn, cR, cS, cT, bo, bp, bq, J int32
	var br, X, cU, cV int32
	var v, cW, i, bs, cX, cY, cZ, bt, c0, c1, j, bu, c2, c3, c4, c5 int64
	var c6, bv, c7, c8, k, bw, c9, da, db, dc, dd, bx, de, df, by, dg int64
	var dh, di, bz, bA, dj, l, bB, dk, dl, dm, dn, do, bC, dp, dq, n int64
	var bD, dr, ds, dt, du, dv, bE, dw, dx, bF, dy, dz, dA, bG, dB, dC int64
	var dD, bH, dE, dF int64
	var dG, K, ai, bI, bJ, dH, f, aj, dI, w, ak, Y, dJ, bK, al, dK float64
	var dL, dM, L, am, bL, bM, dN, dO, dP, dQ, dR, dS, dT, N, an, bN float64
	var bO, dU float64
	_, _, _, _, _, _, _, _ = bU, bV, b3, ct, cu, cz, cR, cS
	bP = 0
	v = 0
	bQ = m.G0
	b = bQ - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	bR = 8
	bS = m.G0
	x = bS - 16
	m.G0 = x
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	ao = o + 1
	ap = ao * 24
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	if Z < ap {
		goto D
	}
	dG = *(*float64)(unsafe.Add(a, _consts[49]))
	bJ = dG
E:
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ao
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	at = o*24 + base.I32_trunc_sat_f64_u(bJ)
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto F
	}
	av = au
G:
	z = bW + av
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bR)
	m.G0 = x + 16
	bX = 0
	aa = Fn10106(m, bX, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aa)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = c + base.I32_trunc_sat_f64_u(dH)
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A < 1 {
		goto n
	}
	B = c + aa
	f = base.F64_convert_i32_s(l1)
	aw = 0
	d = aw
	ax = aw
o:
	aj = base.F64_convert_i32_s(d)
	if -1 < d {
		p = d
		goto H
	}
	if base.F64_gt(aj, float64(0)) != 0 {
		goto I
	}
	ay = 0
J:
	p = ay
H:
	if 2147483646 < uint32(p) {
		goto p
	}
	if base.F64_ne(aj, base.F64_convert_i32_u(p)) != 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bY) <= uint32(p) {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bZ) <= uint32(p) {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+b0+p<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
d:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c1
L:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	dI = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aA = base.I32_trunc_sat_f64_u(dI)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aA)
	O = c + aA
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if base.F64_eq(base.F64_convert_i32_u(b2), f) != 0 {
		goto M
	}
	b3 = base.B2i32(-1 < l1)
	if -1 < l1 {
		q = l1
		goto N
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto O
	}
	aB = 0
P:
	q = aB
N:
	if 2147483646 < uint32(q) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(b4) <= uint32(q) {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(b5) <= uint32(q) {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+b6+q<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
f:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
R:
	w = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_s(w)
S:
	ak = base.F64_convert_i32_s(e)
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b8 == 0 {
		goto T
	}
	Y = float64(0)
	C = 0
U:
	if -1 < C {
		r = C
		goto V
	}
	if base.F64_gt(Y, float64(0)) != 0 {
		goto W
	}
	aH = 0
X:
	r = aH
V:
	if 2147483646 < uint32(r) {
		goto s
	}
	if base.F64_ne(Y, base.F64_convert_i32_u(r)) != 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(b9) <= uint32(r) {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ca) <= uint32(r) {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cb+r<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
h:
	de = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ak
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	dg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	di = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aJ = Fn10151(m, b+160, b+144)
	a = m.M
	if aJ != 2 {
		aL = aJ
		goto aa
	}
	if bz == 2 {
		goto i
	}
	if bz&4294967167 != 67 {
		goto i
	}
	if e != 0 {
		goto i
	}
	aK = base.I32_trunc_sat_f64_u(dJ)
	if aK == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	aL = base.B2i32(cd == 0)
aa:
	if aL != 0 {
		goto t
	}
i:
	aM = C + 1
	if aM < C {
		goto ab
	}
	ab = aM
ac:
	bK = base.F64_convert_i32_s(ab)
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(bK, base.F64_convert_i32_u(ce)) != 0 {
		Y = bK
		C = ab
		goto U
	}
T:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ak
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	Fn10120(m, b+432, aa, b+128)
	a = m.M
	aN = Fn10106(m, 0, 4)
	a = m.M
	if A <= d {
		goto ad
	}
	D = d
ae:
	al = base.F64_convert_i32_s(D)
	if -1 < D {
		s = D
		goto af
	}
	if base.F64_gt(al, float64(0)) != 0 {
		goto ag
	}
	aO = 0
ah:
	s = aO
af:
	if 2147483646 < uint32(s) {
		goto u
	}
	if base.F64_ne(al, base.F64_convert_i32_u(s)) != 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cf) <= uint32(s) {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cg) <= uint32(s) {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+ch+s<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
k:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	dK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aQ = base.I32_trunc_sat_f64_u(dK)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aQ)
	P = c + aQ
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.F64_gt(base.F64_convert_i32_u(cj), f) == 0 {
		goto b
	}
	if -1 < l1 {
		t = l1
		goto ak
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto al
	}
	aR = 0
am:
	t = aR
ak:
	if 2147483646 < uint32(t) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(t)) != 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ck) <= uint32(t) {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cl) <= uint32(t) {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+cm+t<<3)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
m:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dx
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ak
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bF
	dy = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	dA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	dL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aT = Fn10151(m, b+48, b+32)
	a = m.M
	if aT != 2 {
		aV = aT
		goto ap
	}
	if bG == 2 {
		goto b
	}
	if bG&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	aU = base.I32_trunc_sat_f64_u(dL)
	if aU == 0 {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	aV = base.B2i32(co == 0)
ap:
	if aV == 0 {
		goto b
	}
aq:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dC
	Fn10120(m, b+432, aN, b+16)
	a = m.M
b:
	aW = D + 1
	if A != aW {
		D = aW
		goto ae
	}
ad:
	cp = 9
	cq = 0
	cr = m.G0
	E = cr - 16
	m.G0 = E
	h = *(*int32)(unsafe.Add(a, _consts[47]))
	aX = h + 1
	aY = aX * 24
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	if ac < aY {
		goto ar
	}
	dM = *(*float64)(unsafe.Add(a, _consts[49]))
	bM = dM
as:
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = aX
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = h*24 + base.I32_trunc_sat_f64_u(bM)
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto at
	}
	a4 = a3
au:
	G = cv + a4
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cp)
	m.G0 = E + 16
	cw = m.G0
	ad = cw - 16
	m.G0 = ad
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if cx&2 != 0 {
		goto av
	}
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = cy
aw:
	cH = 0
	be = Fn8843(m, 1, cH)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(bd+be*24+base.I32_trunc_sat_f64_u(dQ))+4)) = e
	S = be
ax:
	m.G0 = ad + 16
	bf = c + h*24
	dR = *(*float64)(unsafe.Add(a, _consts[49]))
	bg = base.I32_trunc_sat_f64_u(dR)
	T = bf + bg
	cI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cI != -1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = S
az:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aN)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	dE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	af = Fn8848(m, b, l1+1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, _consts[49]))
	U = base.I32_trunc_sat_f64_u(dS)
	V = bf + U
	cL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if cL != -1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = af
aB:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = af
	W = c + o*24 + U
	cN = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cN != -1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
aD:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = h
t:
	bh = d + 1
	if bh < d {
		goto aE
	}
	ag = bh
aF:
	if ag < A {
		d = ag
		goto o
	}
	if ax&1 == 0 {
		goto n
	}
aG:
	bi = 0
	cP = m.G0
	H = cP - 16
	m.G0 = H
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	bj = u + 1
	bk = bj * 24
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	if ah < bk {
		goto aH
	}
	dT = *(*float64)(unsafe.Add(a, _consts[49]))
	bO = dT
aI:
	cS = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = bj
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = u*24 + base.I32_trunc_sat_f64_u(bO)
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto aJ
	}
	bq = bp
aK:
	J = cT + bq
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bi)
	m.G0 = H + 16
	dU = *(*float64)(unsafe.Add(a, _consts[49]))
	br = base.I32_trunc_sat_f64_u(dU)
	X = c + o*24 + br
	cU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if cU != -1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = u
aM:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = u
n:
	m.G0 = b + 448
	return o
D:
	if Z != 0 {
		goto aN
	}
	K = float64(8192)
aO:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aq = base.I32_trunc_sat_f64_s(K)
aP:
	y = aq
aQ:
	if y < ap {
		y = y << 1
		goto aQ
	}
	Fn8829(m, x, y)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(x)))
	bI = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto x
	}
	ar = o * 24
	if ar == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, as+base.I32_trunc_sat_f64_u(ai), as+base.I32_trunc_sat_f64_u(bI), ar)
x:
	*(*int64)(unsafe.Add(a, _consts[51])) = cW
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[49])) = ai
	*(*int32)(unsafe.Add(a, _consts[48])) = y
	bJ = ai
	goto E
w:
	bT = Fn10005(m, K)
	a = m.M
	aq = bT
	goto aP
aN:
	K = base.F64_convert_i32_s(Z)
	goto aO
F:
	av = at
	goto G
I:
	ay = -1
	goto J
c:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	goto d
p:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aj
	cX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	Fn9290(m, b+368, b+256, b+240)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto L
K:
	if i&4398046511104 != 0 {
		az = b + 432
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
a:
	return 0
e:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	goto f
M:
	aD = 1
	aE = d + aD
	if aE < A {
		d = aE
		ax = aD
		goto o
	}
	goto aG
O:
	aB = -1
	goto P
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	Fn9290(m, b+432, b+224, b+208)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	goto R
Q:
	if j&4398046511104 != 0 {
		aC = b + 432
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
r:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aR
	}
	aF = 2147483647
aS:
	if base.F64_ne(w, w) != 0 {
		goto aT
	}
	aG = aF
aU:
	e = aG
	goto S
aR:
	aF = -2147483648
	goto aS
aT:
	aG = 0
	goto aU
W:
	aH = -1
	goto X
g:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	goto h
s:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Y
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	db = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = db
	Fn9290(m, b+432, b+192, b+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	goto Z
Y:
	if k&4398046511104 != 0 {
		aI = b + 432
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
ab:
	ab = 2147483647
	goto ac
ag:
	aO = -1
	goto ah
j:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	goto k
u:
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = al
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l0)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	Fn9290(m, b+432, b+112, b+96)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = do
	goto aj
ai:
	if l&4398046511104 != 0 {
		aP = b + 432
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
al:
	aR = -1
	goto am
l:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
	goto m
v:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	dr = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	dt = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	Fn9290(m, b+432, b+80, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	goto ao
an:
	if n&4398046511104 != 0 {
		aS = b + 432
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
ar:
	if ac != 0 {
		goto aV
	}
	L = float64(8192)
aW:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aZ = base.I32_trunc_sat_f64_s(L)
aX:
	F = aZ
aY:
	if F < aY {
		F = F << 1
		goto aY
	}
	Fn8829(m, E, F)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(E)+8))
	am = *(*float64)(unsafe.Add(a, uint32(E)))
	bL = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bL, float64(0)) != 0 {
		goto z
	}
	a0 = h * 24
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a1+base.I32_trunc_sat_f64_u(am), a1+base.I32_trunc_sat_f64_u(bL), a0)
z:
	*(*int64)(unsafe.Add(a, _consts[51])) = dD
	ct = 0
	*(*float64)(unsafe.Add(a, _consts[49])) = am
	*(*int32)(unsafe.Add(a, _consts[48])) = F
	bM = am
	goto as
y:
	cs = Fn10005(m, L)
	a = m.M
	aZ = cs
	goto aX
aV:
	L = base.F64_convert_i32_s(ac)
	goto aW
at:
	a4 = a2
	goto au
av:
	cz = 0
	Q = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn8835(m, ad, 1)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = *(*int32)(unsafe.Add(a, _consts[52]))
	dN = *(*float64)(unsafe.Add(a, _consts[53]))
	a5 = cA<<3 + base.I32_trunc_sat_f64_u(dN)
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto aZ
	}
	a7 = a6
a0:
	a8 = R + a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a8))) = e
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[52]))
	ae = 1
	*(*int32)(unsafe.Add(a, _consts[52])) = cC + ae
	cD = *(*int32)(unsafe.Add(a, _consts[50]))
	a9 = Fn9247(m, Q, ae, base.B2i32(cD&144 == cB))
	a = m.M
	if ae < a9 {
		goto A
	}
	dO = *(*float64)(unsafe.Add(a, _consts[53]))
	ba = R + base.I32_trunc_sat_f64_u(dO) + Q<<3
	cE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cE != e {
		goto A
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if cF == e {
		goto a1
	}
A:
	cG = 0
	bb = Fn8843(m, 2, cG)
	a = m.M
	dP = *(*float64)(unsafe.Add(a, _consts[49]))
	bc = R + bb*24 + base.I32_trunc_sat_f64_u(dP)
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = Q
	S = bb
	goto ax
aZ:
	a7 = a5
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[52])) = Q
	bd = R
	goto aw
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cJ*24+bg)+16)) = S
	goto az
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cM*24+U)+16)) = af
	goto aB
aC:
	cO = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cO*24+U)+16)) = h
	goto aD
aE:
	ag = 2147483647
	goto aF
aH:
	if ah != 0 {
		goto a2
	}
	N = float64(8192)
a3:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bl = base.I32_trunc_sat_f64_s(N)
a4:
	I = bl
a5:
	if I < bk {
		I = I << 1
		goto a5
	}
	Fn8829(m, H, I)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(H)+8))
	an = *(*float64)(unsafe.Add(a, uint32(H)))
	bN = *(*float64)(unsafe.Add(a, _consts[49]))
	if base.F64_eq(bN, float64(0)) != 0 {
		goto C
	}
	bm = u * 24
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bn+base.I32_trunc_sat_f64_u(an), bn+base.I32_trunc_sat_f64_u(bN), bm)
C:
	*(*int64)(unsafe.Add(a, _consts[51])) = dF
	cR = 0
	*(*float64)(unsafe.Add(a, _consts[49])) = an
	*(*int32)(unsafe.Add(a, _consts[48])) = I
	bO = an
	goto aI
B:
	cQ = Fn10005(m, N)
	a = m.M
	bl = cQ
	goto a4
a2:
	N = base.F64_convert_i32_s(ah)
	goto a3
aJ:
	bq = bo
	goto aK
aL:
	cV = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cV*24+br)+16)) = u
	goto aM
}
func Fn9242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, ba, b, E, am, c, u, bb, R, bc, F, an, v, bd, be, bf int32
	var ao, bg, ap, S, bh, h, aq, i, ar, e, bi, bj, as, bk, bl, G int32
	var bm, bn, bo, at, bp, au, j, bq, br, av, aw, T, d, w, bs, bt int32
	var bu, ax, bv, bw, bx, ay, az, by, J, bz, aA, U, aB, aC, aD, bA int32
	var aE, H, bB, bC, bD, aF, bE, bF, bG, aG, bH, bI, aH, bJ, K, bK int32
	var aI, V, aJ, aK, aL, bL, aM, bM, aN, aO, W int32
	var L, X, Y, k, aP, bN, bO, bP, bQ, l, bR, Z, n, aQ, bS, bT int64
	var bU, bV, o, bW, bX, bY, x, aR, bZ, b0, b1, aa, p, b2, f, q int64
	var aS, y, aT, b3, aU, ab, r, b4, z, s, aV, b5, b6, b7, aW, b8 int64
	var b9, ca, cb, aX, cc, cd, N, ce, I, cf, aY, aZ, a0, cg, ch, a1 int64
	var ci, cj, ck, a2 int64
	var cl, cm, O, ac, cn, A, a3, ad, ae, co, B, af, cp, C, a4, a5 float64
	var t, ag, cq, g, a6, ah, ai, aj, cr, D, a7, cs, P, a8, ak, al float64
	var a9 float64
	_, _, _, _ = by, bz, bJ, bK
	Q = 0
	L = 0
	ba = m.G0
	b = ba - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	cl = *(*float64)(unsafe.Add(a, _consts[54]))
	E = base.I32_trunc_sat_f64_u(cl)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(E)
	cm = *(*float64)(unsafe.Add(a, _consts[55]))
	am = base.I32_trunc_sat_f64_u(cm)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(am)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = c + am
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn10106(m, Q, bb)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(R)
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if bc == Q {
		goto B
	}
	F = Q
	O = float64(0)
C:
	if -1 < F {
		v = F
		goto D
	}
	if base.F64_gt(O, float64(0)) != 0 {
		goto E
	}
	an = 0
F:
	v = an
D:
	if 2147483646 < uint32(v) {
		goto m
	}
	if base.F64_ne(O, base.F64_convert_i32_u(v)) != 0 {
		goto m
	}
	ac = float64(0)
	Y = 0
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bd) <= uint32(v) {
		A = ac
		l = Y
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(be) <= uint32(v) {
		A = ac
		l = Y
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bf+v<<3)))
	if k == 0 {
		A = ac
		l = Y
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto G
	}
	A = base.F64_reinterpret_i64(k)
	l = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	bR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	Fn10120(m, b+528, R, b+288)
	a = m.M
	ap = F + 1
	if ap < F {
		goto H
	}
	S = ap
I:
	a3 = base.F64_convert_i32_s(S)
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(a3, base.F64_convert_i32_u(bh)) != 0 {
		F = S
		O = a3
		goto C
	}
B:
	h = c + E
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq == 0 {
		goto n
	}
	i = c + R
	ar = aq
	ad = float64(0)
	e = 0
J:
	if e == 2147483647 {
		goto o
	}
	if base.F64_ne(ad, base.F64_convert_i32_u(e)) != 0 {
		goto o
	}
	ae = float64(0)
	Z = 0
	if uint32(ar) <= uint32(e) {
		B = ae
		o = Z
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bi) <= uint32(e) {
		B = ae
		o = Z
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bj+e<<3)))
	if n == 0 {
		B = ae
		o = Z
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto K
	}
	B = base.F64_reinterpret_i64(n)
	o = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bl = Fn10130(m, b+240, b+224)
	a = m.M
	if bl == 0 {
		goto a
	}
	G = e + 2
	if G == 2147483647 {
		goto L
	}
	af = float64(0)
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bm) <= uint32(G) {
		C = af
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bn) <= uint32(G) {
		C = af
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+bo+G<<3)))
	if x == 0 {
		C = af
		goto f
	}
	if 18444492273895866367 < uint64(x) {
		goto M
	}
	C = base.F64_reinterpret_i64(x)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	au = base.I32_trunc_sat_f64_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(au)
	j = c + au
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = base.F64_convert_i32_u(bq)
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = base.F64_convert_i32_u(br)
	if base.F64_lt(a4, a5) != 0 {
		goto N
	}
	t = a5
O:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto p
	}
	T = base.I32_trunc_sat_f64_s(t)
P:
	if T < 2 {
		goto b
	}
	d = 0
	w = c
Q:
	ag = float64(0)
	aa = 0
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bs) <= uint32(d) {
		g = ag
		f = aa
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bt) <= uint32(d) {
		g = ag
		f = aa
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = *(*int64)(unsafe.Add(a, uint32(w+bu)))
	if p == 0 {
		g = ag
		f = aa
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto R
	}
	g = base.F64_reinterpret_i64(p)
	f = 1
g:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bv) <= uint32(d) {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bw) <= uint32(d) {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int64)(unsafe.Add(a, uint32(w+bx)))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	az = Fn10151(m, b+176, b+160)
	a = m.M
	if az != 2 {
		aE = az
		goto q
	}
	by = base.B2i32(base.I32_wrap_i64(y) == 2)
	if base.I32_wrap_i64(y) == 2 {
		goto T
	}
	ah = a6
U:
	J = base.I32_wrap_i64(f)
	bz = base.B2i32(J == 2)
	if J == 2 {
		goto V
	}
	ai = g
W:
	if base.I32_wrap_i64(y) == 2 {
		goto X
	}
	aU = y
Y:
	aA = base.I32_wrap_i64(aU)
	if J == 2 {
		goto Z
	}
	U = J
aa:
	if U&-129 != 67 {
		goto r
	}
	if aA != 1 {
		goto r
	}
	if base.F64_ne(ah, float64(0)) != 0 {
		goto b
	}
	aB = base.I32_trunc_sat_f64_u(ai)
	if aB != 0 {
		aD = aB
		goto s
	}
t:
	H = d + 1
	if d == 2147483646 {
		goto ab
	}
	aj = float64(0)
	ab = 0
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bB) <= uint32(H) {
		D = aj
		z = ab
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bC) <= uint32(H) {
		D = aj
		z = ab
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int64)(unsafe.Add(a, uint32(w+bD+8)))
	if r == 0 {
		D = aj
		z = ab
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto ac
	}
	D = base.F64_reinterpret_i64(r)
	z = 1
h:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) <= uint32(H) {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bF) <= uint32(H) {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int64)(unsafe.Add(a, uint32(w+bG+8)))
	if s == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(s) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
l:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	P = D
	N = z
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	ce = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	cf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aH = Fn10151(m, b+80, b+64)
	a = m.M
	if aH != 2 {
		aM = aH
		goto u
	}
	bJ = base.B2i32(base.I32_wrap_i64(I) == 2)
	if base.I32_wrap_i64(I) == 2 {
		goto af
	}
	ak = a8
ag:
	K = base.I32_wrap_i64(N)
	bK = base.B2i32(K == 2)
	if K == 2 {
		goto ah
	}
	al = P
ai:
	if base.I32_wrap_i64(I) == 2 {
		goto aj
	}
	aY = I
ak:
	aI = base.I32_wrap_i64(aY)
	if K == 2 {
		goto al
	}
	V = K
am:
	if V&-129 != 67 {
		goto v
	}
	if aI != 1 {
		goto v
	}
	if base.F64_ne(ak, float64(0)) != 0 {
		goto a
	}
	aJ = base.I32_trunc_sat_f64_u(al)
	if aJ != 0 {
		aL = aJ
		goto w
	}
x:
	if d+3 < T {
		d = d + 2
		w = w + 16
		goto Q
	}
b:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = 4676363690419683328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn9243(m, b, b+48)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	an = -1
	goto F
y:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+528))
	A = cn
	l = bQ
	goto d
m:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = O
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	bN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	bP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	Fn9290(m, b+528, b+320, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	goto y
G:
	if k&4398046511104 != 0 {
		ao = b + 528
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto y
	}
	A = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto d
c:
	return
H:
	S = 2147483647
	goto I
n:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	W = b + 528
	Fn10120(m, W, E, b+32)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(l2)
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	ci = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	Fn10120(m, W, E, b+16)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	Fn10120(m, W, E, b)
	a = m.M
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	m.G0 = b + 544
	return
z:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	co = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = co
	o = bV
	goto e
o:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ad
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	bS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	bU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	Fn9290(m, b+528, b+272, b+256)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	goto z
K:
	if n&4398046511104 != 0 {
		as = b + 528
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto z
	}
	B = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto e
a:
	aN = e + 3
	a9 = base.F64_convert_i32_u(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(a9, base.F64_convert_i32_u(aO)) != 0 {
		ar = aO
		ad = a9
		e = aN
		goto J
	}
	goto n
A:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+528))
	C = cp
	goto f
L:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	Fn9290(m, b+528, b+208, b+192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	goto A
M:
	if x&4398046511104 != 0 {
		at = b + 528
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto A
	}
	C = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto f
p:
	if base.F64_lt(t, float64(0)) != 0 {
		goto an
	}
	av = 2147483647
ao:
	if base.F64_ne(t, t) != 0 {
		goto ap
	}
	aw = av
aq:
	T = aw
	goto P
N:
	t = a4
	goto O
an:
	av = -2147483648
	goto ao
ap:
	aw = 0
	goto aq
R:
	if p&4398046511104 != 0 {
		ax = b + 528
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		b2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cq = *(*float64)(unsafe.Add(a, uint32(b)+528))
		g = cq
		f = b2
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	f = int64(uint64(p)>>43) & 255
	goto g
i:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	goto j
S:
	if q&4398046511104 != 0 {
		ay = b + 528
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
q:
	if aE == 0 {
		goto b
	}
	goto t
T:
	ah = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a6))
	goto U
V:
	ai = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	goto W
X:
	aU = 1
	goto Y
s:
	bA = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	aE = base.B2i32(bA == 0)
	goto q
r:
	if U != 1 {
		goto b
	}
	if aA&-129 != 67 {
		goto b
	}
	if base.F64_ne(ai, float64(0)) != 0 {
		goto b
	}
	aC = base.I32_trunc_sat_f64_u(ah)
	if aC == 0 {
		goto t
	}
	aD = aC
	goto s
Z:
	U = 1
	goto aa
k:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	goto l
ab:
	a7 = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a7
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	Fn9290(m, b+528, b+144, b+128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn9290(m, b+432, b+112, b+96)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	P = cs
	N = cb
	goto ae
ac:
	if r&4398046511104 != 0 {
		aF = b + 528
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		b4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cr = *(*float64)(unsafe.Add(a, uint32(b)+528))
		D = cr
		z = b4
		goto h
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	z = int64(uint64(r)>>43) & 255
	goto h
ad:
	if s&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto l
u:
	if aM == 0 {
		goto a
	}
	goto x
af:
	ak = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a8))
	goto ag
ah:
	al = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(P))
	goto ai
aj:
	aY = 1
	goto ak
w:
	bL = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	aM = base.B2i32(bL == 0)
	goto u
v:
	if V != 1 {
		goto a
	}
	if aI&-129 != 67 {
		goto a
	}
	if base.F64_ne(al, float64(0)) != 0 {
		goto a
	}
	aK = base.I32_trunc_sat_f64_u(ak)
	if aK == 0 {
		goto x
	}
	aL = aK
	goto w
al:
	V = 1
	goto am
}
func Fn9732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, h, l, aj, ak, al, am, an int32
	var v, e, w, p, ao, ap, aq, x, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, q, aB, y, n, aC, aD, aE, z, o, A, B, r, aF, aG int32
	var i, C, D, aH, aI, aJ, E, F, G, H, I, aK, J, K, aL, aM int32
	var aN int32
	var c, aO, aP, L, aQ, aR, s, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, f, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, N, O, bm, P, bn, bo, bp, bq, br, bs int64
	var t, bt, bu, bv, bw, bx, by, bz, bA, Q, R, bB, bC, bD, bE, bF int64
	var bG, bH, S, T, bI, bJ, bK, bL, bM, bN, bO, bP, U, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var V, W, d, cj, ck, cl, X, Y, cm, cn, j, co, cp, g, k, cq float64
	var cr, Z, u, aa float64
	_, _, _ = ae, af, aj
	ab = m.G0
	b = ab - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+848)) < 131073 {
		goto h
	}
	Fn8678(m, b+848)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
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
	ae = 8
	aO = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aO
	af = 0
	aP = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	aQ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	Fn9870(m, l0, b+592, b+576, b+560)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	if 1 < uint64(s+-1) {
		goto q
	}
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn9644(m, b+816, b+528, b+512)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(b)+824))
	aj = base.B2i32(l != 72)
	d = float64(0)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d
	if l != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	cj = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ak = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(cj))))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ak)
t:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if a1 != 1 {
		goto u
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_lt(d, ck) != 0 {
		goto j
	}
v:
	m.G0 = b + 2896
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4697495960308154368
	goto i
q:
	if s == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	ah = Fn10003(m, b+544)
	a = m.M
	if ah != 0 {
		goto i
	}
	goto c
w:
	Fn10017(m, 42, 1103040)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn9872(m, b+800, b+496)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto t
j:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d
	if l != 72 {
		goto x
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	w = base.I32_trunc_sat_f64_u(cl)
	p = h + w
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ao) <= uint32(e) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ap) <= uint32(e) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+aq+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
	if base.I32_wrap_i64(O) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(w)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	Fn9424(m, b+736, b+352, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
A:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bp
f:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bs
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	if 1 < uint64(t+-1) {
		goto B
	}
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto g
	}
m:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	Fn9879(m, b+720, b+320, b+304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bA
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	Fn9874(m, b+656, b+288, b+272, b+256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bH != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	cm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_add(cm, float64(1))
D:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	Fn9877(m, b+704, b+208, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aA != 1 {
		goto E
	}
	q = base.I32_wrap_i64(U)
	if q == 72 {
		goto F
	}
	if q == 81 {
		goto G
	}
	if q != 0 {
		goto H
	}
	Fn10017(m, 42, 1103040)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	am = Fn10149(m, b+480, b+464)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		goto v
	}
	goto j
d:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	goto e
x:
	if l&-129 != 67 {
		goto I
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	Fn9060(m, b+656, b+416, b+400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bf
	goto f
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto J
	}
	v = 0
K:
	e = v
	goto y
J:
	v = -1
	goto K
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	Fn9878(m, b+752, b+384, b+368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
z:
	if f&4398046511104 != 0 {
		x = b + 656
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
I:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	Fn9878(m, b+656, b+448, b+432)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bl
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4697488298086498304
	goto m
B:
	if t == 0 {
		goto g
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	av = Fn10003(m, b+336)
	a = m.M
	if av != 0 {
		goto m
	}
	goto g
C:
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn9558(m, b+656, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	goto D
b:
	d = base.F64_add(d, float64(1))
	goto r
E:
	if U == 0 {
		goto w
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	Fn9292(m, b+656, b+176, b+160, b+144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
H:
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn9292(m, b+656, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
G:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bY != 1 {
		goto L
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+704))
	g = co
M:
	k = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto n
	}
	o = base.I32_trunc_sat_f64_u(k)
N:
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto b
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	A = h + base.I32_trunc_sat_f64_u(cq)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != -1 {
		I = B
		goto O
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	r = b + 112
	aF = 0
	aG = m.G0
	i = aG - 16
	m.G0 = i
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*float64)(unsafe.Add(a, uint32(r)))
	D = C + base.I32_trunc_sat_f64_u(cr)
	aH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH-aI+C)))
	if aJ&2147483647 == 2147483646 {
		H = aF
		goto P
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(i))) = b6
	E = Fn9061(m, i)
	a = m.M
	F = 0
	if F < E {
		goto Q
	}
	G = F
R:
	H = G
P:
	m.G0 = i + 16
	I = H
O:
	if uint32(I) <= uint32(o) {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
T:
	*(*uint8)(unsafe.Add(a, uint32(h+aK+o)+4)) = uint8(K)
	goto b
F:
	cn = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto o
	}
	n = base.I32_trunc_sat_f64_u(j)
U:
	if 2147483646 < uint32(n) {
		goto p
	}
	if base.F64_ne(j, base.F64_convert_i32_u(n)) != 0 {
		goto p
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	Fn10112(m, base.I32_trunc_sat_f64_u(cn), n, b+48)
	a = m.M
	goto b
o:
	if base.F64_gt(j, float64(0)) != 0 {
		goto V
	}
	y = 0
W:
	n = y
	goto U
V:
	y = -1
	goto W
p:
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	Fn9292(m, b+656, b+96, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if aD != 1 {
		goto X
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b0
Y:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	g = cp
	goto M
X:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	Fn9062(m, b+656, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto Y
n:
	if base.F64_gt(k, float64(0)) != 0 {
		goto Z
	}
	z = 0
aa:
	o = z
	goto N
Z:
	z = -1
	goto aa
Q:
	G = E
	goto R
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		J = 0
		goto ab
	}
	Z = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Z)), g)
	if base.F64_lt(u, float64(0)) != 0 {
		goto ac
	}
	aa = u
ad:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
ab:
	K = J
	goto T
ac:
	aa = base.F64_add(u, Z)
	goto ad
}
func Fn9783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, ad, ae, af, r, ag, ah, j, ai, aj, ak, al, am int32
	var s, t, d, u, an, ao, ap, aq, ar, as, at, k, au, av, aw, ax int32
	var v, w, e, ay, x, az, aA, h int32
	var c, aB, aC, y, aD, aE, aF, aG, z, A, aH, aI, aJ, B, aK, aL int64
	var aM, aN, C, D, aO, aP, aQ, aR, E, F, aS, aT, G, f, H, I int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, J, a4, a5, a6, a7, a8 int64
	var l, i, a9, ba, bb, bc, bd, be, bf, bg, n, K, L, N, bh, bi int64
	var bj, bk, bl, bm, O, P, bn, bo, Q, R, S, T, g, U, bp, bq int64
	var o, br, bs, V, bt, bu, bv, bw, bx int64
	var W, X, Y, by, bz, bA, bB, bC, Z, p, bD, q, bE float64
	aa = m.G0
	b = aa - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+928)) < 131073 {
		goto f
	}
	Fn8678(m, b+928)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	c = 0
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
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	Fn9780(m, b+2976, b+560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(y+-1) {
		goto m
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto g
	}
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn9768(m, b+848, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aq != 7 {
		goto i
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bC) != 0 {
		goto i
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	K = l
	p = float64(0)
n:
	if base.I32_trunc_sat_f64_u(p) != 0 {
		o = K
		q = p
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k < 6 {
		goto c
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bD) == 0) != 0 {
		goto c
	}
	if k|128 == 195 {
		goto c
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	N = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9293(m, b+2976, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
o:
	O = 4697902470372786176
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9233(m, b+2976, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	S = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn9122(m, b+640, b+64, b+48, b+32, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn10015(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 2992
	return
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	Fn9726(m, b+912, b+528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+912))
	r = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if r == 0 {
		goto p
	}
	if r != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto d
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j < 6 {
		goto e
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(by) == 0) != 0 {
		goto e
	}
	if j|128 == 195 {
		goto e
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	D = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	Fn9293(m, b+896, b+448, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
q:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	F = 4697902470372786176
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	aS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn9233(m, b+880, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	I = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	aU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn9122(m, b+768, b+384, b+368, b+352, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	Fn10015(m, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if y == 0 {
		goto h
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	ae = Fn10003(m, b+544)
	a = m.M
	if ae == 0 {
		goto h
	}
	goto g
l:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn9782(m, b+896, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	s = 2
	Fn9120(m, b+864, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = t + base.I32_trunc_sat_f64_u(bz)
	bA = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bA
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a2)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bB
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a3)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	if u != 0 {
		goto r
	}
	an = Fn10115(m, 1199528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(an)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	Fn9394(m, b+2976, b+288, 6332208, b+272)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = b + 864
	goto b
d:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = A
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	Fn9878(m, b+832, b+512, b+496)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 4697866804964360192
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	B = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = B
	if aJ&4294967167 != B {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	ah = Fn10130(m, b+480, b+464)
	a = m.M
	if ah == 0 {
		goto l
	}
	goto k
p:
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto k
	}
	goto d
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	h = b + 864
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = q
	v = 2
	Fn9120(m, b+2976, v)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bs
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = w + base.I32_trunc_sat_f64_u(bE)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = q
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	if x != 0 {
		goto s
	}
	az = Fn10115(m, 1199560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(az)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	Fn9394(m, b+2976, b+160, 6332280, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = b + 880
	goto b
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn9881(m, b+880, b+240, b+224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn10157(m, b+864, b+208, 1140672, 6348848)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	Fn9878(m, b+896, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+896))
	n = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(n) != 0 {
		o = n
		q = Z
		goto j
	}
	K = n
	p = Z
	goto n
c:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bm
	goto o
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	h = b + 880
	goto b
}
