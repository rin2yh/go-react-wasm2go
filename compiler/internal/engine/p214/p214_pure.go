package p214

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p213"
	"unsafe"
)

func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, au, f, e, av, j, d, r, aw, s, k, ax, t int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var l, n, a4, a5, a6, a7, a8, a9, o, ba, bb, bc, bd, be, bf, u int32
	var bg, bh, bi int32
	var c, bj, bk, v, bl, bm, bn, w, x, bo, bp, bq, br, bs, bt, bu int64
	var bv, y, bw, bx, by, bz, bA, z, bB, bC, bD, bE, bF, A, bG, bH int64
	var bI, bJ, bK, B, C, D, bL, E, bM, bN, bO, F, bP, bQ, G, H int64
	var I, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, J, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, K, ca, L, cb, cc, cd, ce, cf, N, p, O int64
	var P, Q, cg, R, ch, ci, S, T, U, cj, V, ck, cl, W, X, g int64
	var Y, Z, aa, ab, h, ac, ad, ae int64
	var cm, af, ag, ah, cn, ai, aj, ak, al, am, an, ao, q, co, cp, ap float64
	var i, aq, cq, cr float64
	ar = m.G0
	b = ar - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(as-(b+1152)) < 131073 {
		goto c
	}
	Fn8678(m, b+1152)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	c = 0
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
	au = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, au, 8)
	a = m.M
	av = Fn10113(m, f+4426, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + j
	r = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(av)
	Fn10056(m, e)
	a = m.M
	aw = Fn10113(m, f+4423, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(aw)
	Fn10056(m, e)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bk
	s = 2
	Fn9120(m, b+1120, s)
	a = m.M
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	k = j + base.I32_trunc_sat_f64_u(cm)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ax)
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if t != 0 {
		goto f
	}
	ay = Fn10115(m, 509616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ay)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	Fn9394(m, b+896, b+672, 2309064, b+656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = x
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	Fn9304(m, b+896, b+640, b+624, b+608)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn10113(m, f+4419, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto h
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	Fn9166(m, b+1136, b+592, 509640, b+576, 4392744, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn10113(m, f+4421, e)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aE)
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	Fn9166(m, b+896, b+560, 509688, b+544, 4392816, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bA
	aG = Fn10113(m, f+4418, e)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aG)
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	Fn9166(m, b+896, b+528, 509736, b+512, 4392888, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bF
	aI = Fn10113(m, f+4417, e)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aI)
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	Fn9166(m, b+896, b+496, 509760, b+480, 4393032, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bK
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	if aK != 0 {
		af = float64(87792)
		goto i
	}
	aL = Fn9354(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = base.F64_convert_i32_u(aL)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = af
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	C = 4681382961000480768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	Fn9303(m, b+896, b+464, b+448, 1865583036)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bM
	if base.I32_wrap_i64(E) != 6 {
		goto j
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	Fn8778(m, b+848, b+352)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(F+-1) {
		goto k
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto d
	}
e:
	a0 = Fn9339(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(a0)
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn10157(m, b+992, b+240, 2904, 2309424)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	l = Fn10049(m, a3, 72)
	a = m.M
	n = j + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	Fn9302(m, b+896, b+224, b+208, b+192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
l:
	ai = *(*float64)(unsafe.Add(a, uint32(b)+896))
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ai
	aj = ai
	p = N
m:
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = aj
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a5 != 0 {
		ak = float64(87784)
		goto o
	}
	a6 = Fn9337(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = base.F64_convert_i32_u(a6)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ak
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = O
	P = 4692505895504969728
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	Fn9303(m, b+816, b+176, b+160, -723495549)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(R+-1) {
		goto p
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+816))
	am = float64(0)
	o = base.F64_gt(al, am) | base.F64_lt(al, am)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	an = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = an
	if o == 0 {
		aq = an
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	if ba != 0 {
		ao = float64(87784)
		goto s
	}
	bb = Fn9337(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = base.F64_convert_i32_u(bb)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ao
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = S
	T = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	Fn9305(m, b+1040, b+128, b+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = float64(0)
	V = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if V == 0 {
		i = q
		goto b
	}
	if V != 7 {
		goto t
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(co) == 0 {
		i = q
		goto b
	}
t:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	Fn10157(m, b+1008, b+96, 3136, 4393248)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bf != 2 {
		i = q
		goto b
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(cp) == 1 {
		goto u
	}
	ap = float64(0)
v:
	i = ap
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aq = i
r:
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4692506307821830144
	bg = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aq
	Fn10056(m, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4692507132455550976
	Fn10056(m, e)
	a = m.M
	W = 4680779878872645632
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = X
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn8872(m, b+896, b+80, b+64, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cq
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto w
	}
	Fn10056(m, e)
	a = m.M
w:
	aa = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9127(m, b+896, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cr
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto x
	}
	Fn10056(m, e)
	a = m.M
x:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 3200
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto g
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	Fn10157(m, b+976, b+432, 207472, 6248184)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b1
	aV = Fn9339(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aV)
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	Fn10157(m, b+928, b+416, 2904, 4393176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	Fn9870(m, b+1024, b+400, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aj = cn
	p = b9
	goto m
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	Fn10157(m, b+992, b+320, 207472, 4393104)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9339(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aQ)
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	bR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	Fn10157(m, b+960, b+304, 2904, 2309352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	Fn9870(m, b+896, b+288, b+272, b+256)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto l
k:
	if F == 0 {
		goto e
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	aO = Fn10003(m, b+336)
	a = m.M
	if aO == 0 {
		goto e
	}
	goto d
p:
	if base.B2i32(R == 0) != 0 {
		i = float64(0)
		goto b
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	a9 = Fn10003(m, b+144)
	a = m.M
	o = a9
	goto q
u:
	ap = float64(1)
	goto v
}
func Fn1555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, aL, A, e, d, f, aM, g, q, aN, B, C, D, aO int32
	var aP, aQ, aR, aS, E, h, aT, i, r, aU, F, G, H, aV, I, aW int32
	var aX, J, j, aY, k, s, aZ, K, L, N, a0, a1, a2, O, a3, P int32
	var l, a4, n, t, a5, Q, R, S, a6, a7, a8, a9, ba, T, bb, bc int32
	var bd, be, U, o, bf, p, u, bg, V, W, X, bh, Y, bi, bj, v int32
	var bk int32
	var c, Z, bl, bm, bn, aa, ab, bo, bp, ac, bq, br, ad, bs, ae, bt int64
	var af, bu, bv, bw, bx, w, ag, ah, by, bz, bA, bB, bC, ai, bD, bE int64
	var aj, bF, bG, bH, bI, bJ, ak, bK, al, bL, bM, bN, am, an, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ao, b1, b2, b3, ap int64
	var aq, b4, b5, b6, b7, ar, as, b8, b9, ca, cb, cc, cd, at, ce, cf int64
	var cg, ch, au, ci, x, cj, ck, y, cl, cm, av, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, aw int64
	var ax, cy, ay, az, cz, cA, aA, aB, cB, cC, cD, aC, aD, aE, cE, cF float64
	var aF, cG, cH, cI, cJ, cK, aG, cL, cM, aH, cN, z, aI float64
	aJ = m.G0
	b = aJ - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aK-(b+1008)) < 131073 {
		goto c
	}
	Fn8678(m, b+1008)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	c = 0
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
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	ax = *(*float64)(unsafe.Add(a, uint32(d)+72))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ax
	if Z == 7 {
		goto m
	}
	f = A
n:
	if f == 0 {
		g = A
		goto o
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aM
o:
	if g == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(q)>>16) != g {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	B = e + aN
	C = q & 65535
	D = C << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bl
	cy = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cy
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	bo = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	Fn9881(m, b+704, b+608, b+592)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ac+-1) {
		goto q
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+704))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto e
	}
f:
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = at
	aG = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aG
	U = 0
	if at == 7 {
		goto r
	}
	o = U
s:
	if o == 0 {
		p = U
		goto t
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bf
t:
	if p == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(u)>>16) != p {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	V = e + bg
	W = u & 65535
	X = W << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	Y = V + X + u&65528 + 8
	au = ce
u:
	cL = *(*float64)(unsafe.Add(a, uint32(Y)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ci
	cM = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cL
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	aH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aH
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	cN = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	Fn10157(m, b+3056, b+112, 124360, 3578136)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	y = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = z
	if 1 < uint64(y+-1) {
		goto v
	}
	aI = float64(0)
	v = base.F64_gt(z, aI) | base.F64_lt(z, aI)
h:
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(v)
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	Fn9924(m, b+3056, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
w:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 3072
	return
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(ax)
	goto n
d:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	Fn9162(m, b+3056, b+624, 305016, 3577560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
e:
	cz = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cz
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	Fn9907(m, b+3056, b+560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cA
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	bt = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	Fn9907(m, b+3056, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = af
	aA = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aA
	E = 0
	if af == 7 {
		goto x
	}
	h = E
y:
	if h == 0 {
		i = E
		goto z
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aT
z:
	aB = base.F64_convert_i32_u(l1)
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(r)>>16) != i {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	F = e + aU
	G = r & 65535
	H = G << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	I = F + H + r&65528 + 8
	w = bu
A:
	cB = *(*float64)(unsafe.Add(a, uint32(I)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cB
	cD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = w
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	by = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	bz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	Fn9876(m, b+688, b+512, b+496, b+480, b+464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ai+-1) {
		goto B
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto j
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	T = e + ba
	cH = *(*float64)(unsafe.Add(a, uint32(T)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b0
	cI = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cI
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ao
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	Fn10157(m, b+912, b+272, 376, 3577992)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	Fn8763(m, b+656, b+256)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aq = 4688815109848432640
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	Fn9218(m, b+896, b+240, b+224, b+208)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cJ
	cK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cK
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = as
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	Fn9876(m, b+3056, b+192, b+176, b+160, b+144)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto w
q:
	if ac == 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	aQ = Fn10003(m, b+576)
	a = m.M
	if aQ == 0 {
		goto f
	}
	goto e
x:
	h = base.I32_trunc_sat_f64_u(aA)
	goto y
i:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	Fn9162(m, b+3056, b+528, 309200, 3577632)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	I = b + 3056
	w = bx
	goto A
j:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aB
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	aE = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aE
	J = 0
	if aj == 7 {
		goto C
	}
	j = J
D:
	if j == 0 {
		k = J
		goto E
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = aY
E:
	if k == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(s)>>16) != k {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	K = e + aZ
	L = s & 65535
	N = L << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bF
	cE = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cE
F:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e+a1)))
	O = e + a2
	cF = *(*float64)(unsafe.Add(a, uint32(O)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cF
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	Fn10157(m, b+768, b+416, 302792, 3577776)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(d)+72))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aF
	P = 0
	if al == 7 {
		goto G
	}
	l = P
H:
	if l == 0 {
		n = P
		goto I
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = a4
I:
	if n == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[11])))
	if int32(uint32(t)>>16) != n {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	Q = e + a5
	R = t & 65535
	S = R << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bL
	cG = *(*float64)(unsafe.Add(a, uint32(Q+S+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cG
J:
	am = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	Fn10157(m, b+736, b+384, 263688, 3577920)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	Fn9881(m, b+720, b+368, b+352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	Fn9876(m, b+3056, b+336, b+320, b+304, b+288)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
B:
	if ai == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	aX = Fn10003(m, b+448)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto j
C:
	j = base.I32_trunc_sat_f64_u(aE)
	goto D
k:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	Fn9162(m, b+3056, b+432, 245448, 3577704)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto F
G:
	l = base.I32_trunc_sat_f64_u(aF)
	goto H
l:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	Fn9162(m, b+672, b+400, 245536, 3577848)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto J
r:
	o = base.I32_trunc_sat_f64_u(aG)
	goto s
g:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	Fn9162(m, b+3056, b+128, 295232, 3578064)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	Y = b + 3056
	au = ch
	goto u
v:
	if base.B2i32(y == 0) != 0 {
		v = 0
		goto h
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	bj = Fn10003(m, b+96)
	a = m.M
	v = bj
	goto h
}
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, e, p, g, n, aF, aG, E, aH, aI, aJ, aK, F int32
	var v, d, G, aL, aM, H, aN, aO, w, aP, aQ, aR, I, aS, f, o int32
	var aT, J, aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, a3, L, N, O int32
	var a4, P, Q, a5, R, S, T, a6, a7, q, U, l, a8, V, a9, ba int32
	var bb, bc int32
	var c, W, X, bd, be, r, Y, bf, bg, bh, Z, aa, bi, bj, bk, bl int64
	var i, bm, x, ab, bn, bo, y, bp, bq, z, j, ac, ad, br, bs, k int64
	var ae, bt, bu, af, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR int64
	var A, bS, bT, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, s int64
	var am, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ao, ce, cf, cg, t int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, ap, aq, cv, cw, cx, ar, cy, B, C, cz, as, at, h, cA, au float64
	var av, cB, D, aw, ax, cC, cD, ay, az, aA, aB, cE, u, cF, cG float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+960)) < 131073 {
		goto k
	}
	Fn8678(m, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	g = e + p
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(W)
	n = base.I32_wrap_i64(W)
	if uint32(n) < 3 {
		goto u
	}
	Fn10056(m, p)
	a = m.M
u:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto l
	}
m:
	if n != 6 {
		goto d
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	E = e + aG
	cv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn9870(m, b+928, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if aa == 72 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn10116(m, b+592)
	a = m.M
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	F = base.I32_trunc_sat_f64_u(cw)
	v = e + F
	d = aJ
b:
	if aa != 72 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= d {
		goto f
	}
	if uint32(G) <= uint32(d) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= uint32(d) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aM+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	y = 1
	B = base.F64_reinterpret_i64(i)
o:
	k = y
	f = d + 1
	h = B
g:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	o = base.I32_wrap_i64(k)
	if uint32(o) < 3 {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	J = e + aT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	cA = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cA
	if ae != 6 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn8778(m, b+736, b+432)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9870(m, b+3008, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	if 1 < uint64(A+-1) {
		goto C
	}
	aw = float64(0)
	if base.F64_gt(D, aw)|base.F64_lt(D, aw) == 1 {
		d = f
		goto b
	}
s:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if k != 1 {
		goto D
	}
	if al != 1 {
		goto c
	}
	if base.F64_eq(h, ax) != 0 {
		d = f
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = e + a3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	cC = *(*float64)(unsafe.Add(a, uint32(L)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cC
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	N = Fn10114(m, p, 1)
	a = m.M
	O = e + N
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = h
	a4 = Fn10113(m, aK+7, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = e + P
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
	am = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9876(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = float64(0)
	R = base.F64_gt(ay, az) | base.F64_lt(ay, az)
	if R != 0 {
		goto t
	}
	if R != 0 {
		goto F
	}
	aA = float64(1)
G:
	u = aA
	q = 2
h:
	U = 2
	Fn9120(m, b+800, U)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cF)
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(a4)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if V != 0 {
		goto H
	}
	a9 = Fn10115(m, 96728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn9394(m, b+3008, b+96, 2099184, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9933(m, b+3008, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		d = f
		goto b
	}
a:
	return
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3024
	return
l:
	if n == 6 {
		goto n
	}
	if base.B2i32(2 < uint32(n&-5))&base.B2i32(n&-129 != 67) == 0 {
		goto d
	}
	goto n
v:
	if X == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aF = Fn10003(m, b+672)
	a = m.M
	if aF == 0 {
		goto m
	}
	goto l
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cp != 0 {
		goto J
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	Fn9116(m, b+3008, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
x:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9207(m, b+3008, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = e + base.I32_trunc_sat_f64_u(cz)
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aR)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ad+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+752))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		k = z
		f = d
		h = C
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(F)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9424(m, b+3008, b+528, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	y = bo
	B = cy
	goto o
y:
	if i&4398046511104 == 0 {
		goto M
	}
	H = b + 3008
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bm
	ar = cx
N:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = ar
		goto o
	}
	goto e
M:
	x = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
i:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	goto j
K:
	if j&4398046511104 != 0 {
		I = b + 752
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	if ad == 0 {
		k = z
		f = d
		h = C
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aS = Fn10003(m, b+560)
	a = m.M
	if aS != 0 {
		goto f
	}
	k = z
	f = d
	h = C
	goto g
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn10157(m, b+3008, b+512, 96720, 6191016)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+848, b+400, 96720, 2621832)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
B:
	if af == 0 {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	aU = Fn10003(m, b+416)
	a = m.M
	if aU == 0 {
		goto q
	}
	goto p
C:
	if A == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	a0 = Fn10003(m, b+272)
	a = m.M
	if a0 != 0 {
		d = f
		goto b
	}
	goto s
D:
	K = base.I32_wrap_i64(al)
	if o&-129 != 67 {
		goto O
	}
	if K&-129 == 67 {
		goto P
	}
O:
	if o != K {
		goto c
	}
	if o != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	a1 = Fn10146(m, b+256, b+240)
	a = m.M
	if a1 == 0 {
		d = f
		goto b
	}
	goto c
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	a2 = Fn10130(m, b+224, b+208)
	a = m.M
	if a2 != 0 {
		d = f
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ax) {
		d = f
		goto b
	}
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn10157(m, b+3008, b+112, 3104, 2621904)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3016)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	u = cE
	q = a7
	goto h
E:
	S = 2
	if base.B2i32(an == 0) == 0 {
		goto R
	}
	u = float64(1)
	q = S
	goto h
F:
	aA = float64(0)
	goto G
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	T = Fn10003(m, b+128)
	a = m.M
	if T != 0 {
		goto t
	}
	if T != 0 {
		goto S
	}
	aB = float64(1)
T:
	u = aB
	q = S
	goto h
S:
	aB = float64(0)
	goto T
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(V)
	goto I
}
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, e, p, g, n, aF, aG, E, aH, aI, aJ, aK, F int32
	var v, d, G, aL, aM, H, aN, aO, w, aP, aQ, aR, I, aS, f, o int32
	var aT, J, aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, a3, L, N, O int32
	var a4, P, Q, a5, R, S, T, a6, a7, q, U, l, a8, V, a9, ba int32
	var bb, bc int32
	var c, W, X, bd, be, r, Y, bf, bg, bh, Z, aa, bi, bj, bk, bl int64
	var i, bm, x, ab, bn, bo, y, bp, bq, z, j, ac, ad, br, bs, k int64
	var ae, bt, bu, af, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR int64
	var A, bS, bT, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, s int64
	var am, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ao, ce, cf, cg, t int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, ap, aq, cv, cw, cx, ar, cy, B, C, cz, as, at, h, cA, au float64
	var av, cB, D, aw, ax, cC, cD, ay, az, aA, aB, cE, u, cF, cG float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+960)) < 131073 {
		goto k
	}
	Fn8678(m, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	g = e + p
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(W)
	n = base.I32_wrap_i64(W)
	if uint32(n) < 3 {
		goto u
	}
	Fn10056(m, p)
	a = m.M
u:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto l
	}
m:
	if n != 6 {
		goto d
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	E = e + aG
	cv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn9870(m, b+928, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if aa == 72 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn10116(m, b+592)
	a = m.M
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	F = base.I32_trunc_sat_f64_u(cw)
	v = e + F
	d = aJ
b:
	if aa != 72 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= d {
		goto f
	}
	if uint32(G) <= uint32(d) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= uint32(d) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aM+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	y = 1
	B = base.F64_reinterpret_i64(i)
o:
	k = y
	f = d + 1
	h = B
g:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	o = base.I32_wrap_i64(k)
	if uint32(o) < 3 {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	J = e + aT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	cA = *(*float64)(unsafe.Add(a, uint32(J)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cA
	if ae != 6 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn8778(m, b+736, b+432)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9870(m, b+3008, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	if 1 < uint64(A+-1) {
		goto C
	}
	aw = float64(0)
	if base.F64_gt(D, aw)|base.F64_lt(D, aw) == 1 {
		d = f
		goto b
	}
s:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if k != 1 {
		goto D
	}
	if al != 1 {
		goto c
	}
	if base.F64_eq(h, ax) != 0 {
		d = f
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = e + a3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	cC = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cC
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	N = Fn10114(m, p, 1)
	a = m.M
	O = e + N
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = h
	a4 = Fn10113(m, aK+4713, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = e + P
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
	am = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9876(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = float64(0)
	R = base.F64_gt(ay, az) | base.F64_lt(ay, az)
	if R != 0 {
		goto t
	}
	if R != 0 {
		goto F
	}
	aA = float64(1)
G:
	u = aA
	q = 2
h:
	U = 2
	Fn9120(m, b+800, U)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cF)
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(a4)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if V != 0 {
		goto H
	}
	a9 = Fn10115(m, 536112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn9394(m, b+3008, b+96, 2325696, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9933(m, b+3008, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		d = f
		goto b
	}
a:
	return
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3024
	return
l:
	if n == 6 {
		goto n
	}
	if base.B2i32(2 < uint32(n&-5))&base.B2i32(n&-129 != 67) == 0 {
		goto d
	}
	goto n
v:
	if X == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aF = Fn10003(m, b+672)
	a = m.M
	if aF == 0 {
		goto m
	}
	goto l
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cp != 0 {
		goto J
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	Fn9116(m, b+3008, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
x:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9207(m, b+3008, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = e + base.I32_trunc_sat_f64_u(cz)
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aR)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ad+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+752))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		k = z
		f = d
		h = C
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(F)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9424(m, b+3008, b+528, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	y = bo
	B = cy
	goto o
y:
	if i&4398046511104 == 0 {
		goto M
	}
	H = b + 3008
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bm
	ar = cx
N:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = ar
		goto o
	}
	goto e
M:
	x = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
i:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	goto j
K:
	if j&4398046511104 != 0 {
		I = b + 752
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	if ad == 0 {
		k = z
		f = d
		h = C
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aS = Fn10003(m, b+560)
	a = m.M
	if aS != 0 {
		goto f
	}
	k = z
	f = d
	h = C
	goto g
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn10157(m, b+3008, b+512, 96720, 6252936)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+848, b+400, 96720, 4459272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
B:
	if af == 0 {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	aU = Fn10003(m, b+416)
	a = m.M
	if aU == 0 {
		goto q
	}
	goto p
C:
	if A == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	a0 = Fn10003(m, b+272)
	a = m.M
	if a0 != 0 {
		d = f
		goto b
	}
	goto s
D:
	K = base.I32_wrap_i64(al)
	if o&-129 != 67 {
		goto O
	}
	if K&-129 == 67 {
		goto P
	}
O:
	if o != K {
		goto c
	}
	if o != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	a1 = Fn10146(m, b+256, b+240)
	a = m.M
	if a1 == 0 {
		d = f
		goto b
	}
	goto c
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	a2 = Fn10130(m, b+224, b+208)
	a = m.M
	if a2 != 0 {
		d = f
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ax) {
		d = f
		goto b
	}
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn10157(m, b+3008, b+112, 3104, 4459344)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3016)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	u = cE
	q = a7
	goto h
E:
	S = 2
	if base.B2i32(an == 0) == 0 {
		goto R
	}
	u = float64(1)
	q = S
	goto h
F:
	aA = float64(0)
	goto G
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	T = Fn10003(m, b+128)
	a = m.M
	if T != 0 {
		goto t
	}
	if T != 0 {
		goto S
	}
	aB = float64(1)
T:
	u = aB
	q = S
	goto h
S:
	aB = float64(0)
	goto T
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(V)
	goto I
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, e, p, g, n, aF, aG, E, aH, aI, aJ, aK, F int32
	var v, d, G, aL, aM, H, aN, aO, w, aP, aQ, aR, I, aS, f, o int32
	var aT, J, aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, a3, L, N, O int32
	var a4, P, Q, a5, R, S, T, a6, a7, q, U, l, a8, V, a9, ba int32
	var bb, bc int32
	var c, W, X, bd, be, r, Y, bf, bg, bh, Z, aa, bi, bj, bk, bl int64
	var i, bm, x, ab, bn, bo, y, bp, bq, z, j, ac, ad, br, bs, k int64
	var ae, bt, bu, af, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR int64
	var A, bS, bT, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, s int64
	var am, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ao, ce, cf, cg, t int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, ap, aq, cv, cw, cx, ar, cy, B, C, cz, as, at, h, cA, au float64
	var av, cB, D, aw, ax, cC, cD, ay, az, aA, aB, cE, u, cF, cG float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+960)) < 131073 {
		goto k
	}
	Fn8678(m, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	g = e + p
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(W)
	n = base.I32_wrap_i64(W)
	if uint32(n) < 3 {
		goto u
	}
	Fn10056(m, p)
	a = m.M
u:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto l
	}
m:
	if n != 6 {
		goto d
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	E = e + aG
	cv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn9870(m, b+928, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if aa == 72 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn10116(m, b+592)
	a = m.M
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	F = base.I32_trunc_sat_f64_u(cw)
	v = e + F
	d = aJ
b:
	if aa != 72 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= d {
		goto f
	}
	if uint32(G) <= uint32(d) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= uint32(d) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aM+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	y = 1
	B = base.F64_reinterpret_i64(i)
o:
	k = y
	f = d + 1
	h = B
g:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	o = base.I32_wrap_i64(k)
	if uint32(o) < 3 {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	J = e + aT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	cA = *(*float64)(unsafe.Add(a, uint32(J)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cA
	if ae != 6 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn8778(m, b+736, b+432)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9870(m, b+3008, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	if 1 < uint64(A+-1) {
		goto C
	}
	aw = float64(0)
	if base.F64_gt(D, aw)|base.F64_lt(D, aw) == 1 {
		d = f
		goto b
	}
s:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if k != 1 {
		goto D
	}
	if al != 1 {
		goto c
	}
	if base.F64_eq(h, ax) != 0 {
		d = f
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = e + a3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	cC = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cC
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	N = Fn10114(m, p, 1)
	a = m.M
	O = e + N
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = h
	a4 = Fn10113(m, aK+2872, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = e + P
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
	am = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9876(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = float64(0)
	R = base.F64_gt(ay, az) | base.F64_lt(ay, az)
	if R != 0 {
		goto t
	}
	if R != 0 {
		goto F
	}
	aA = float64(1)
G:
	u = aA
	q = 2
h:
	U = 2
	Fn9120(m, b+800, U)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cF)
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(a4)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if V != 0 {
		goto H
	}
	a9 = Fn10115(m, 439520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn9394(m, b+3008, b+96, 2258952, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9933(m, b+3008, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		d = f
		goto b
	}
a:
	return
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3024
	return
l:
	if n == 6 {
		goto n
	}
	if base.B2i32(2 < uint32(n&-5))&base.B2i32(n&-129 != 67) == 0 {
		goto d
	}
	goto n
v:
	if X == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aF = Fn10003(m, b+672)
	a = m.M
	if aF == 0 {
		goto m
	}
	goto l
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cp != 0 {
		goto J
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	Fn9116(m, b+3008, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
x:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9207(m, b+3008, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = e + base.I32_trunc_sat_f64_u(cz)
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aR)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ad+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+752))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		k = z
		f = d
		h = C
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(F)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9424(m, b+3008, b+528, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	y = bo
	B = cy
	goto o
y:
	if i&4398046511104 == 0 {
		goto M
	}
	H = b + 3008
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bm
	ar = cx
N:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = ar
		goto o
	}
	goto e
M:
	x = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
i:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	goto j
K:
	if j&4398046511104 != 0 {
		I = b + 752
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	if ad == 0 {
		k = z
		f = d
		h = C
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aS = Fn10003(m, b+560)
	a = m.M
	if aS != 0 {
		goto f
	}
	k = z
	f = d
	h = C
	goto g
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn10157(m, b+3008, b+512, 96720, 6216864)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+848, b+400, 96720, 3764472)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
B:
	if af == 0 {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	aU = Fn10003(m, b+416)
	a = m.M
	if aU == 0 {
		goto q
	}
	goto p
C:
	if A == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	a0 = Fn10003(m, b+272)
	a = m.M
	if a0 != 0 {
		d = f
		goto b
	}
	goto s
D:
	K = base.I32_wrap_i64(al)
	if o&-129 != 67 {
		goto O
	}
	if K&-129 == 67 {
		goto P
	}
O:
	if o != K {
		goto c
	}
	if o != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	a1 = Fn10146(m, b+256, b+240)
	a = m.M
	if a1 == 0 {
		d = f
		goto b
	}
	goto c
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	a2 = Fn10130(m, b+224, b+208)
	a = m.M
	if a2 != 0 {
		d = f
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ax) {
		d = f
		goto b
	}
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn10157(m, b+3008, b+112, 3104, 3764544)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3016)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	u = cE
	q = a7
	goto h
E:
	S = 2
	if base.B2i32(an == 0) == 0 {
		goto R
	}
	u = float64(1)
	q = S
	goto h
F:
	aA = float64(0)
	goto G
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	T = Fn10003(m, b+128)
	a = m.M
	if T != 0 {
		goto t
	}
	if T != 0 {
		goto S
	}
	aB = float64(1)
T:
	u = aB
	q = S
	goto h
S:
	aB = float64(0)
	goto T
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(V)
	goto I
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, e, p, g, n, aF, aG, E, aH, aI, aJ, aK, F int32
	var v, d, G, aL, aM, H, aN, aO, w, aP, aQ, aR, I, aS, f, o int32
	var aT, J, aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, a3, L, N, O int32
	var a4, P, Q, a5, R, S, T, a6, a7, q, U, l, a8, V, a9, ba int32
	var bb, bc int32
	var c, W, X, bd, be, r, Y, bf, bg, bh, Z, aa, bi, bj, bk, bl int64
	var i, bm, x, ab, bn, bo, y, bp, bq, z, j, ac, ad, br, bs, k int64
	var ae, bt, bu, af, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR int64
	var A, bS, bT, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, s int64
	var am, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ao, ce, cf, cg, t int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, ap, aq, cv, cw, cx, ar, cy, B, C, cz, as, at, h, cA, au float64
	var av, cB, D, aw, ax, cC, cD, ay, az, aA, aB, cE, u, cF, cG float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+960)) < 131073 {
		goto k
	}
	Fn8678(m, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	g = e + p
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(W)
	n = base.I32_wrap_i64(W)
	if uint32(n) < 3 {
		goto u
	}
	Fn10056(m, p)
	a = m.M
u:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto l
	}
m:
	if n != 6 {
		goto d
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	E = e + aG
	cv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn9870(m, b+928, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if aa == 72 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn10116(m, b+592)
	a = m.M
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	F = base.I32_trunc_sat_f64_u(cw)
	v = e + F
	d = aJ
b:
	if aa != 72 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= d {
		goto f
	}
	if uint32(G) <= uint32(d) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= uint32(d) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aM+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	y = 1
	B = base.F64_reinterpret_i64(i)
o:
	k = y
	f = d + 1
	h = B
g:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	o = base.I32_wrap_i64(k)
	if uint32(o) < 3 {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	J = e + aT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	cA = *(*float64)(unsafe.Add(a, uint32(J)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cA
	if ae != 6 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn8778(m, b+736, b+432)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9870(m, b+3008, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	if 1 < uint64(A+-1) {
		goto C
	}
	aw = float64(0)
	if base.F64_gt(D, aw)|base.F64_lt(D, aw) == 1 {
		d = f
		goto b
	}
s:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if k != 1 {
		goto D
	}
	if al != 1 {
		goto c
	}
	if base.F64_eq(h, ax) != 0 {
		d = f
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = e + a3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	cC = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cC
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	N = Fn10114(m, p, 1)
	a = m.M
	O = e + N
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = h
	a4 = Fn10113(m, aK+2799, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = e + P
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
	am = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9876(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = float64(0)
	R = base.F64_gt(ay, az) | base.F64_lt(ay, az)
	if R != 0 {
		goto t
	}
	if R != 0 {
		goto F
	}
	aA = float64(1)
G:
	u = aA
	q = 2
h:
	U = 2
	Fn9120(m, b+800, U)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cF)
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(a4)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if V != 0 {
		goto H
	}
	a9 = Fn10115(m, 437528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn9394(m, b+3008, b+96, 2257584, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9933(m, b+3008, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		d = f
		goto b
	}
a:
	return
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3024
	return
l:
	if n == 6 {
		goto n
	}
	if base.B2i32(2 < uint32(n&-5))&base.B2i32(n&-129 != 67) == 0 {
		goto d
	}
	goto n
v:
	if X == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aF = Fn10003(m, b+672)
	a = m.M
	if aF == 0 {
		goto m
	}
	goto l
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cp != 0 {
		goto J
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	Fn9116(m, b+3008, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
x:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9207(m, b+3008, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = e + base.I32_trunc_sat_f64_u(cz)
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aR)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ad+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+752))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		k = z
		f = d
		h = C
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(F)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9424(m, b+3008, b+528, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	y = bo
	B = cy
	goto o
y:
	if i&4398046511104 == 0 {
		goto M
	}
	H = b + 3008
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bm
	ar = cx
N:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = ar
		goto o
	}
	goto e
M:
	x = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
i:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	goto j
K:
	if j&4398046511104 != 0 {
		I = b + 752
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	if ad == 0 {
		k = z
		f = d
		h = C
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aS = Fn10003(m, b+560)
	a = m.M
	if aS != 0 {
		goto f
	}
	k = z
	f = d
	h = C
	goto g
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn10157(m, b+3008, b+512, 96720, 6215928)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+848, b+400, 96720, 3755112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
B:
	if af == 0 {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	aU = Fn10003(m, b+416)
	a = m.M
	if aU == 0 {
		goto q
	}
	goto p
C:
	if A == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	a0 = Fn10003(m, b+272)
	a = m.M
	if a0 != 0 {
		d = f
		goto b
	}
	goto s
D:
	K = base.I32_wrap_i64(al)
	if o&-129 != 67 {
		goto O
	}
	if K&-129 == 67 {
		goto P
	}
O:
	if o != K {
		goto c
	}
	if o != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	a1 = Fn10146(m, b+256, b+240)
	a = m.M
	if a1 == 0 {
		d = f
		goto b
	}
	goto c
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	a2 = Fn10130(m, b+224, b+208)
	a = m.M
	if a2 != 0 {
		d = f
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ax) {
		d = f
		goto b
	}
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn10157(m, b+3008, b+112, 3104, 3755184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3016)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	u = cE
	q = a7
	goto h
E:
	S = 2
	if base.B2i32(an == 0) == 0 {
		goto R
	}
	u = float64(1)
	q = S
	goto h
F:
	aA = float64(0)
	goto G
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	T = Fn10003(m, b+128)
	a = m.M
	if T != 0 {
		goto t
	}
	if T != 0 {
		goto S
	}
	aB = float64(1)
T:
	u = aB
	q = S
	goto h
S:
	aB = float64(0)
	goto T
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(V)
	goto I
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aL, b, aM, aN, aO, O, c, f, aP, g, u, aQ, P, Q, R, aR int32
	var aS, aT, aU, S, h, aV, i, v, aW, T, U, V, aX, aY, aZ, a0 int32
	var a1, W, X, Y, a2, Z, j, a3, k, w, a4, aa, ab, ac, a5, a6 int32
	var a7, a8, a9, ad, l, ba, n, x, bb, ae, af, ag, bc, bd, ah, o int32
	var be, p, y, bf, ai, aj, ak, bg, bh, al, q, bi, r, z, bj, am int32
	var an, ao, bk, bl, bm, ap, s, bn, t, A, bo, aq, ar, as, bp, bq int32
	var br int32
	var d, bs, bt, bu, bv, bw, bx, B, C, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, D, E, at, bM, bN, F, bO, au, bP int64
	var bQ, av, bR, bS, bT, bU, bV, bW, bX, bY, bZ, G, H, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, I, J, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, K int64
	var L, aw, ax, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ay, az, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, aA, aB, aC, aD, cO, cP int64
	var cQ, cR, cS, cT, aE, aF, aG, aH, aI, e, aJ, N, aK, cU, cV, cW float64
	var cX, cY, cZ, c0, c1, c2, c3 float64
	aL = m.G0
	b = aL - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aM-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	if aO != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto n
	}
	f = O
o:
	if f == 0 {
		g = O
		goto p
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aP
p:
	if g == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != g {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	P = c + aQ
	Q = u & 65535
	R = Q << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bv
	cR = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cR
q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bD
	Fn9876(m, b+672, b+624, b+608, b+592, b+576)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT == 0 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	Fn9166(m, b+768, b+560, 135192, b+544, 3350112, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto s
	}
	h = S
t:
	if h == 0 {
		i = S
		goto u
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aV
u:
	if i == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(v)>>16) != i {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	T = c + aW
	U = v & 65535
	V = U << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	cT = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cT
v:
	D = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	Fn10157(m, b+736, b+512, 214544, 3350256)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(at+-1) {
		goto w
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l9)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto b
	}
x:
	aG = float64(594)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aG
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	au = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if uint64(F) < uint64(au+-1) {
		goto z
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l7)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto c
	}
A:
	W = 32
B:
	e = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
D:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(W | Y)
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	Fn9870(m, b+672, b+464, b+448, b+432)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Z = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto E
	}
	j = Z
F:
	if j == 0 {
		k = Z
		goto G
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a3
G:
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[18])))
	if int32(uint32(w)>>16) != k {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aa = c + a4
	ab = w & 65535
	ac = ab << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	cV = *(*float64)(unsafe.Add(a, uint32(aa+ac+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cV
H:
	G = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	Fn10157(m, b+672, b+400, 214544, 3350400)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	Fn10157(m, b+720, b+384, 135192, 3350472)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	Fn2212(m, b+704, b+368, b+352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	Fn9870(m, b+672, b+336, b+320, b+304)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cf
	ad = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto I
	}
	l = ad
J:
	if l == 0 {
		n = ad
		goto K
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ba
K:
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(x)>>16) != n {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ae = c + bb
	af = x & 65535
	ag = af << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	cX = *(*float64)(unsafe.Add(a, uint32(ae+ag+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cX
L:
	I = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	Fn9876(m, b+672, b+272, b+256, b+240, b+224)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	ah = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto M
	}
	o = ah
N:
	if o == 0 {
		p = ah
		goto O
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = be
O:
	if p == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[20])))
	if int32(uint32(y)>>16) != p {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ai = c + bf
	aj = y & 65535
	ak = aj << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	cZ = *(*float64)(unsafe.Add(a, uint32(ai+ak+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cZ
P:
	K = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn9933(m, l0, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto Q
	}
	q = al
R:
	if q == 0 {
		r = al
		goto S
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bi
S:
	if r == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[21])))
	if int32(uint32(z)>>16) != r {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	am = c + bj
	an = z & 65535
	ao = an << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	c1 = *(*float64)(unsafe.Add(a, uint32(am+ao+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c1
T:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn10157(m, b+752, b+96, 214584, 3350760)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	Fn9881(m, b+672, b+80, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ap = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto U
	}
	s = ap
V:
	if s == 0 {
		t = ap
		goto W
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bn
W:
	if t == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[22])))
	if int32(uint32(A)>>16) != t {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aq = c + bo
	ar = A & 65535
	as = ar << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cL
	c3 = *(*float64)(unsafe.Add(a, uint32(aq+as+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c3
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn10157(m, b+672, b+32, 214584, 3350904)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	cO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	Fn9881(m, b+672, b+16, b)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		m.G0 = b + 2832
		return
	}
a:
	return
n:
	f = base.I32_trunc_sat_f64_u(cQ)
	goto o
e:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bx
	Fn9162(m, b+672, b+640, 244592, 3350040)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto q
r:
	Fn10017(m, 42, 96824)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h = base.I32_trunc_sat_f64_u(cS)
	goto t
f:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	Fn9162(m, b+672, b+528, 268120, 3350184)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto v
b:
	aG = float64(530)
	goto y
w:
	if at == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	aZ = Fn10003(m, b+496)
	a = m.M
	if aZ != 0 {
		goto x
	}
	goto b
c:
	W = 0
	goto B
z:
	if au == 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	a1 = Fn10003(m, b+480)
	a = m.M
	if a1 != 0 {
		goto A
	}
	goto c
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		X = 0
		goto X
	}
	aJ = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aJ)), e)
	if base.F64_lt(N, float64(0)) != 0 {
		goto Y
	}
	aK = N
Z:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
X:
	Y = X
	goto D
Y:
	aK = base.F64_add(N, aJ)
	goto Z
E:
	j = base.I32_trunc_sat_f64_u(cU)
	goto F
g:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	Fn9162(m, b+672, b+416, 268136, 3350328)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto H
I:
	l = base.I32_trunc_sat_f64_u(cW)
	goto J
h:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
	Fn9162(m, b+672, b+288, 280832, 3350544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto L
M:
	o = base.I32_trunc_sat_f64_u(cY)
	goto N
i:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cv
	Fn9162(m, b+672, b+208, 279552, 3350616)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto P
Q:
	q = base.I32_trunc_sat_f64_u(c0)
	goto R
j:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	Fn9162(m, b+672, b+112, 268136, 3350688)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto T
U:
	s = base.I32_trunc_sat_f64_u(c2)
	goto V
k:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	Fn9162(m, b+672, b+48, 268120, 3350832)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, e, p, g, n, aF, aG, E, aH, aI, aJ, aK, F int32
	var v, d, G, aL, aM, H, aN, aO, w, aP, aQ, aR, I, aS, f, o int32
	var aT, J, aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, a3, L, N, O int32
	var a4, P, Q, a5, R, S, T, a6, a7, q, U, l, a8, V, a9, ba int32
	var bb, bc int32
	var c, W, X, bd, be, r, Y, bf, bg, bh, Z, aa, bi, bj, bk, bl int64
	var i, bm, x, ab, bn, bo, y, bp, bq, z, j, ac, ad, br, bs, k int64
	var ae, bt, bu, af, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR int64
	var A, bS, bT, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, s int64
	var am, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ao, ce, cf, cg, t int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, ap, aq, cv, cw, cx, ar, cy, B, C, cz, as, at, h, cA, au float64
	var av, cB, D, aw, ax, cC, cD, ay, az, aA, aB, cE, u, cF, cG float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+960)) < 131073 {
		goto k
	}
	Fn8678(m, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	g = e + p
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(W)
	n = base.I32_wrap_i64(W)
	if uint32(n) < 3 {
		goto u
	}
	Fn10056(m, p)
	a = m.M
u:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto l
	}
m:
	if n != 6 {
		goto d
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	E = e + aG
	cv = *(*float64)(unsafe.Add(a, uint32(E)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(E)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn9870(m, b+928, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if aa == 72 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn10116(m, b+592)
	a = m.M
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	F = base.I32_trunc_sat_f64_u(cw)
	v = e + F
	d = aJ
b:
	if aa != 72 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= d {
		goto f
	}
	if uint32(G) <= uint32(d) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= uint32(d) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aM+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	y = 1
	B = base.F64_reinterpret_i64(i)
o:
	k = y
	f = d + 1
	h = B
g:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	o = base.I32_wrap_i64(k)
	if uint32(o) < 3 {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	J = e + aT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	cA = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cA
	if ae != 6 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn8778(m, b+736, b+432)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9870(m, b+3008, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	if 1 < uint64(A+-1) {
		goto C
	}
	aw = float64(0)
	if base.F64_gt(D, aw)|base.F64_lt(D, aw) == 1 {
		d = f
		goto b
	}
s:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if k != 1 {
		goto D
	}
	if al != 1 {
		goto c
	}
	if base.F64_eq(h, ax) != 0 {
		d = f
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = e + a3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	cC = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cC
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	N = Fn10114(m, p, 1)
	a = m.M
	O = e + N
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = h
	a4 = Fn10113(m, aK+4839, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = e + P
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
	am = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9876(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = float64(0)
	R = base.F64_gt(ay, az) | base.F64_lt(ay, az)
	if R != 0 {
		goto t
	}
	if R != 0 {
		goto F
	}
	aA = float64(1)
G:
	u = aA
	q = 2
h:
	U = 2
	Fn9120(m, b+800, U)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cF)
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(a4)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if V != 0 {
		goto H
	}
	a9 = Fn10115(m, 540128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn9394(m, b+3008, b+96, 2330880, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9933(m, b+3008, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		d = f
		goto b
	}
a:
	return
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3024
	return
l:
	if n == 6 {
		goto n
	}
	if base.B2i32(2 < uint32(n&-5))&base.B2i32(n&-129 != 67) == 0 {
		goto d
	}
	goto n
v:
	if X == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aF = Fn10003(m, b+672)
	a = m.M
	if aF == 0 {
		goto m
	}
	goto l
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cp != 0 {
		goto J
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	Fn9116(m, b+3008, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
x:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9207(m, b+3008, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = e + base.I32_trunc_sat_f64_u(cz)
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aR)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ad+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+752))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		k = z
		f = d
		h = C
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(F)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9424(m, b+3008, b+528, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	y = bo
	B = cy
	goto o
y:
	if i&4398046511104 == 0 {
		goto M
	}
	H = b + 3008
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bm
	ar = cx
N:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = ar
		goto o
	}
	goto e
M:
	x = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
i:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	goto j
K:
	if j&4398046511104 != 0 {
		I = b + 752
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	if ad == 0 {
		k = z
		f = d
		h = C
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aS = Fn10003(m, b+560)
	a = m.M
	if aS != 0 {
		goto f
	}
	k = z
	f = d
	h = C
	goto g
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn10157(m, b+3008, b+512, 96720, 6254160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+848, b+400, 96720, 4477992)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
B:
	if af == 0 {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	aU = Fn10003(m, b+416)
	a = m.M
	if aU == 0 {
		goto q
	}
	goto p
C:
	if A == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	a0 = Fn10003(m, b+272)
	a = m.M
	if a0 != 0 {
		d = f
		goto b
	}
	goto s
D:
	K = base.I32_wrap_i64(al)
	if o&-129 != 67 {
		goto O
	}
	if K&-129 == 67 {
		goto P
	}
O:
	if o != K {
		goto c
	}
	if o != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	a1 = Fn10146(m, b+256, b+240)
	a = m.M
	if a1 == 0 {
		d = f
		goto b
	}
	goto c
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	a2 = Fn10130(m, b+224, b+208)
	a = m.M
	if a2 != 0 {
		d = f
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ax) {
		d = f
		goto b
	}
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn10157(m, b+3008, b+112, 3104, 4478064)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3016)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	u = cE
	q = a7
	goto h
E:
	S = 2
	if base.B2i32(an == 0) == 0 {
		goto R
	}
	u = float64(1)
	q = S
	goto h
F:
	aA = float64(0)
	goto G
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	T = Fn10003(m, b+128)
	a = m.M
	if T != 0 {
		goto t
	}
	if T != 0 {
		goto S
	}
	aB = float64(1)
T:
	u = aB
	q = S
	goto h
S:
	aB = float64(0)
	goto T
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(V)
	goto I
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, L, c, d, aW, e, v, aX, N, O, P, aY, Q int32
	var aZ, R, f, a0, g, w, a1, S, T, U, a2, a3, V, h, a4, i int32
	var x, a5, W, X, Y, a6, Z, a7, aa, j, a8, k, y, a9, ab, ac int32
	var ad, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, ae, l, bm int32
	var n, z, bn, af, ag, ah, bo, bp, ai, o, bq, p, A, br, aj, ak int32
	var al, bs, am, bt, an, q, bu, r, B, bv, ao, ap, aq, bw, bx, ar int32
	var s, by, t, C, bz, as, at, au, bA, av, bB, bC, bD int32
	var u, bE, bF, bG, bH, bI, bJ, bK, D, aw, ax, ay, az, bL, bM, bN int64
	var bO, bP, bQ, bR, aA, aB, bS, bT, bU, bV, bW, bX, bY, bZ, b0, E int64
	var aC, aD, b1, b2, b3, b4, b5, b6, b7, aE, aF, b8, b9, aG, ca, cb int64
	var aH, aI, aJ, cc, cd, ce, F, cf, cg, ch, ci, cj, ck, G, cl, cm int64
	var cn, co, cp, cq, aK, aL, cr, cs, ct, cu, cv, cw, cx, cy, cz, H int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, aM, aN, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, I, cS, cT, cU, cV, cW, cX, cY, aO int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aP, J, aQ, c9, aR, K float64
	var aS, da, db, dc, dd, de, df, dg, dh float64
	aT = m.G0
	b = aT - 2736
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aU-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bF
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto o
	}
	d = L
p:
	if d == 0 {
		e = L
		goto q
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aW
q:
	if e == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[24])))
	if int32(uint32(v)>>16) != e {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	N = c + aX
	O = v & 65535
	P = O << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	Q = N + P + v&65528 + 8
	D = bH
r:
	c0 = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	aw = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	az = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	Fn9876(m, b+2720, b+544, b+528, b+512, b+496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto s
	}
	f = R
t:
	if f == 0 {
		g = R
		goto u
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a0
u:
	if g == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[25])))
	if int32(uint32(w)>>16) != g {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	S = c + a1
	T = w & 65535
	U = T << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bP
	c2 = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = c2
v:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
	Fn9881(m, b+2720, b+464, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	V = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto w
	}
	h = V
x:
	if h == 0 {
		i = V
		goto y
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a4
y:
	if i == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(x)>>16) != i {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	W = c + a5
	X = x & 65535
	Y = X << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	Z = W + Y + x&65528 + 8
	E = bX
z:
	c4 = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	aC = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	Fn9870(m, b+2720, b+416, b+400, b+384)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto A
	}
	j = aa
B:
	if j == 0 {
		k = aa
		goto C
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a8
C:
	if k == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(y)>>16) != k {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ab = c + a9
	ac = y & 65535
	ad = ac << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b5
	c6 = *(*float64)(unsafe.Add(a, uint32(ab+ad+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = c6
D:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn9881(m, b+2720, b+352, b+336)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aG == 0 {
		goto j
	}
	if aG != 7 {
		goto E
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		goto j
	}
E:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	Fn10157(m, b+656, b+320, 127048, 3807456)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	Fn10157(m, b+2720, b+304, 127048, 3807528)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	if base.I32_wrap_i64(aJ) != 72 {
		goto F
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	be = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c8))))
	J = base.F64_convert_i32_u(be)
G:
	aQ = float64(0)
	if base.F64_gt(J, aQ)|base.F64_lt(J, aQ) != 1 {
		goto b
	}
c:
	ae = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto H
	}
	l = ae
I:
	if l == 0 {
		n = ae
		goto J
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bm
J:
	if n == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[28])))
	if int32(uint32(z)>>16) != n {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	af = c + bn
	ag = z & 65535
	ah = ag << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = co
	db = *(*float64)(unsafe.Add(a, uint32(af+ah+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = db
K:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	Fn9881(m, b+2720, b+192, b+176)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
d:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cu
	ai = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto L
	}
	o = ai
M:
	if o == 0 {
		p = ai
		goto N
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bq
N:
	if p == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[29])))
	if int32(uint32(A)>>16) != p {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aj = c + br
	ak = A & 65535
	al = ak << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	am = aj + al + A&65528 + 8
	H = cw
O:
	dd = *(*float64)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	cA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	Fn9870(m, b+2720, b+144, b+128, b+112)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	an = 0
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto P
	}
	q = an
Q:
	if q == 0 {
		r = an
		goto R
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bu
R:
	if r == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[30])))
	if int32(uint32(B)>>16) != r {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ao = c + bv
	ap = B & 65535
	aq = ap << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cG
	df = *(*float64)(unsafe.Add(a, uint32(ao+aq+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = df
S:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	Fn9881(m, b+2720, b+80, b+64)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cM
	ar = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cN == 7 {
		goto T
	}
	s = ar
U:
	if s == 0 {
		t = ar
		goto V
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = by
V:
	if t == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[31])))
	if int32(uint32(C)>>16) != t {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + bz
	at = C & 65535
	au = at << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	av = as + au + C&65528 + 8
	I = cO
W:
	dh = *(*float64)(unsafe.Add(a, uint32(av)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	cS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn9870(m, b+2720, b+32, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bC == 0 {
		goto X
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
Y:
	m.G0 = b + 2736
	return
a:
	return
o:
	d = base.I32_trunc_sat_f64_u(cZ)
	goto p
f:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	Fn9162(m, b+2720, b+560, 444072, 3807168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	Q = b + 2720
	D = bK
	goto r
s:
	f = base.I32_trunc_sat_f64_u(c1)
	goto t
g:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bR
	Fn9162(m, b+2720, b+480, 444040, 3807240)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto v
w:
	h = base.I32_trunc_sat_f64_u(c3)
	goto x
h:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	Fn9162(m, b+2720, b+432, 444056, 3807312)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	Z = b + 2720
	E = b0
	goto z
A:
	j = base.I32_trunc_sat_f64_u(c5)
	goto B
i:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b7
	Fn9162(m, b+2720, b+368, 444304, 3807384)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto D
j:
	Fn10017(m, 42, 96968)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	Fn10157(m, b+640, b+256, 132024, 3807600)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bi != 72 {
		goto Z
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bj = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c9))))
	K = base.F64_convert_i32_u(bj)
aa:
	aS = float64(0)
	if base.F64_gt(K, aS)|base.F64_lt(K, aS) == 1 {
		goto c
	}
	goto d
ab:
	if F == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	bg = Fn10003(m, b+272)
	a = m.M
	if bg != 0 {
		goto c
	}
	goto b
F:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	Fn9872(m, b+2720, b+288)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = aP
	if 1 < uint64(F+-1) {
		goto ab
	}
	J = aP
	goto G
ac:
	if G == 0 {
		goto d
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	bl = Fn10003(m, b+224)
	a = m.M
	if bl == 0 {
		goto d
	}
	goto c
Z:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ck
	Fn9872(m, b+2720, b+240)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	G = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = aR
	if 1 < uint64(G+-1) {
		goto ac
	}
	K = aR
	goto aa
H:
	l = base.I32_trunc_sat_f64_u(da)
	goto I
k:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	Fn9162(m, b+2720, b+208, 444216, 3807672)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto K
L:
	o = base.I32_trunc_sat_f64_u(dc)
	goto M
l:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cy
	Fn9162(m, b+2720, b+160, 443768, 3807744)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	am = b + 2720
	H = cz
	goto O
P:
	q = base.I32_trunc_sat_f64_u(de)
	goto Q
m:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	Fn9162(m, b+2720, b+96, 444320, 3807816)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto S
T:
	s = base.I32_trunc_sat_f64_u(dg)
	goto U
n:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	Fn9162(m, b+2720, b+48, 444336, 3807888)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	av = b + 2720
	I = cR
	goto W
X:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto Y
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ai, a, aj, ak, al, am, an, e, h, r, n, d, s, ao, ap, t int32
	var aq, o, ar, as, at, u, au, av, aw, i, ax, ay, az, aA, j, aB int32
	var v, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV int32
	var c, w, x, y, z, A, aW, aX, aY, aZ, f, a0, a1, a2, a3, g int64
	var B, C, a4, a5, a6, a7, a8, D, E, a9, F, ba, p, q, G, H int64
	var I, bb, bc, k, bd, be, bf, bg, bh, bi, J, bj, bk, bl, bm, K int64
	var bn, bo, bp, l, bq, br, bs, bt, bu, bv, bw, bx, L, N, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, O, bO int64
	var bP, P, Q, bQ, bR, bS, bT, bU, bV, R, S, T, U, V, W, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, X, Y, Z, aa, ab, ac, b6 int64
	var b7, b8, b9, ca, cb int64
	var cc, ad, cd, ae, af, ce, cf, cg, ch, ci, cj, ag, ah float64
	ai = m.G0
	a = ai - 3152
	m.G0 = a
	if 33030144 <= uint32(a+1104) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(aj-(a+1104)) < 131073 {
		goto j
	}
	Fn8678(m, a+1104)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = w
	x = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = x
	y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	Fn9121(m, l0, a+720, a+704, a+688)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = z
	cc = *(*float64)(unsafe.Add(b, uint32(l3)))
	A = int64(*(*uint32)(unsafe.Add(b, uint32(l3)+8)))
	if A == 72 {
		goto l
	}
	aW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aX
	Fn9115(m, a+1088, a+672)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aZ
	Fn10116(m, a+656)
	b = m.M
l:
	an = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	h = e + l1
	r = base.I32_trunc_sat_f64_u(cc)
	n = e + r
	ad = base.F64_convert_i32_u(l1)
	d = an
b:
	if A != 72 {
		goto m
	}
	s = *(*int32)(unsafe.Add(b, uint32(n)))
	if s <= d {
		goto c
	}
	if uint32(s) <= uint32(d) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(ao) <= uint32(d) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(b, uint32(n)+4))
	f = *(*int64)(unsafe.Add(b, uint32(e+ap+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
e:
	E = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = E
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a9
	if base.I32_wrap_i64(E) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(r)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = F
	ba = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ba
	Fn9424(m, a+1056, a+592, d)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
o:
	i = d + 1
f:
	p = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = p
	Fn10157(m, a+848, a+576, 674072, 5106552)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = G
	ay = Fn10129(m, a+560, 130592, 3)
	b = m.M
	if ay != 0 {
		d = i
		goto b
	}
	I = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = ad
	bb = int64(*(*uint8)(unsafe.Add(b, uint32(h)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bb
	cf = *(*float64)(unsafe.Add(b, uint32(h)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = cf
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = ad
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(h)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bc
	cg = *(*float64)(unsafe.Add(b, uint32(h)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = cg
	Fn9120(m, a+960, 2)
	b = m.M
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	bd = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bi
	Fn9876(m, a+944, a+544, a+528, a+512, a+496)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(b, uint32(h)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = ch
	J = int64(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = J
	bj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = J
	Fn5533(m, a+848, l1, a+480, a+464)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ci = *(*float64)(unsafe.Add(b, uint32(a)+848))
	bm = *(*int64)(unsafe.Add(b, uint32(a)+856))
	Fn9120(m, a+912, 2)
	b = m.M
	cj = *(*float64)(unsafe.Add(b, uint32(a)+912))
	j = e + base.I32_trunc_sat_f64_u(cj)
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(bm)
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = ci
	aB = 1
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aB)
	v = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[34])))
	if v != 0 {
		goto p
	}
	aC = Fn10115(m, 674712)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(aC)
	K = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = K
	bn = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bp
	Fn9394(m, a+848, a+448, 2430168, a+432)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
q:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = l
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	bs = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bv
	Fn9876(m, a+1024, a+416, a+400, a+384, a+368)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bx
	Fn10157(m, a+848, a+352, 594416, 5106624)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = L
	Fn10157(m, a+1008, a+336, 183536, 5106696)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bB
	Fn10157(m, a+976, a+320, 430152, 5106840)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bD
	Fn5526(m, a+848, l1, a+304)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bF
	aJ = *(*int32)(unsafe.Add(b, uint32(a)+1000))
	if aJ == 0 {
		goto r
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bJ
	Fn9166(m, a+848, a+288, 368, a+272, 5106912, 1)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bN
	Fn8778(m, a+752, a+256)
	b = m.M
	O = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(O+-1) {
		goto s
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+752))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto g
	}
k:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b5
	Fn10157(m, a+848, a+80, 594416, 5107200)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Fn10157(m, a+848, a+64, 183536, 5107272)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	Fn10157(m, a+848, a+48, 111736, 5107344)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ac
	b6 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b9
	Fn8759(m, a+848, a+32, a+16, a)
	b = m.M
	aV = m.ExcPending
	if aV == 0 {
		ca = *(*int64)(unsafe.Add(b, uint32(a)+856))
		*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ca
		cb = *(*int64)(unsafe.Add(b, uint32(a)+848))
		*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cb
		d = i
		goto b
	}
a:
	return
d:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	goto e
c:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if a6 != 0 {
		goto t
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		goto u
	}
t:
	Fn10117(m)
	b = m.M
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a8
	Fn9116(m, a+848, a+608)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	m.G0 = a + 3152
	return
m:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a1
	Fn9207(m, a+848, a+640)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a3
	cd = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	o = e + base.I32_trunc_sat_f64_u(cd)
	ar = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(ar) < 3 {
		goto h
	}
	as = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(as) <= 2 {
		goto h
	}
	at = *(*int32)(unsafe.Add(b, uint32(o)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+at)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g
i:
	C = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(C+-1) {
		goto w
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+816))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		i = d
		goto f
	}
	goto c
n:
	if f&4398046511104 != 0 {
		t = a + 848
		*(*int64)(unsafe.Add(b, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
h:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = B
	goto i
v:
	if g&4398046511104 != 0 {
		u = a + 816
		*(*int64)(unsafe.Add(b, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
w:
	if C == 0 {
		i = d
		goto f
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a5
	au = Fn10003(m, a+624)
	b = m.M
	if au == 0 {
		i = d
		goto f
	}
	goto c
p:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(v)
	goto q
r:
	Fn10017(m, 42, 96824)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Q
	bQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	Fn9303(m, a+992, a+224, a+208, 1512546099)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bV
	Fn10157(m, a+848, a+192, 594416, 5106984)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = R
	Fn10157(m, a+848, a+176, 183536, 5107056)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = T
	Fn10157(m, a+848, a+160, 111736, 5107128)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = W
	bW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bZ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bY
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b1
	Fn9876(m, a+848, a+144, a+128, a+112, a+96)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b3
	d = i
	goto b
s:
	if O == 0 {
		goto k
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bP
	aL = Fn10003(m, a+240)
	b = m.M
	if aL == 0 {
		goto k
	}
	goto g
	goto g
}
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, p, ai, aj, ak, al, am, d, k int32
	var an, q, h, ao, ap, r, aq, ar, as, s, i, at, t, au, av, aw int32
	var ax, u, e, ay, az, v, aA, aB, w, f, aC, x, aD, aE, aF, aG int32
	var aH, aI, l, n, y, aJ, aK, aL, aM, aN, aO, z, g, A, B, aP int32
	var aQ, aR, aS, aT, aU, aV int32
	var c, C, aW, aX, D, E, F, G, aY, aZ, j, H, I, J, a0, a1 int64
	var a2, K, a3, a4, a5, a6, a7, a8, a9, ba, bb, L, bc, bd, be, bf int64
	var bg, o, bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, O, by, bz, bA, bB, P, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, Q, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, R, S, b4, b5, b6, T, U, b7, b8 int64
	var b9, ca, V, cb, cc, cd, ce, cf, cg, ch, W int64
	var ci, cj, ck, cl, cm, cn, co, X, cp, Y, cq, cr, Z, cs, ct, aa float64
	var cu, cv, cw, cx, cy float64
	ab = m.G0
	b = ab - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+1008)) < 131073 {
		goto b
	}
	Fn8678(m, b+1008)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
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
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == c {
		goto c
	}
	if C != 7 {
		goto f
	}
	ci = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ci) == 0 {
		goto c
	}
f:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	Fn10157(m, b+976, b+656, 622144, 4755768)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	Fn10157(m, b+3104, b+640, 139696, 4755840)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	ag = Fn10129(m, b+624, 5712, 6)
	a = m.M
	if ag == 0 {
		goto g
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	Fn10157(m, b+3104, b+608, 622176, 4755912)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	if j == 0 {
		goto d
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	p = base.I32_trunc_sat_f64_u(cj)
	if j != 7 {
		goto h
	}
	if p == 0 {
		goto d
	}
h:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	Fn3492(m, b+3104, l1, b+592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	Fn10157(m, b+944, b+576, 128032, 4755984)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cm = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Fn10157(m, b+928, b+560, 128032, 4756056)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	Fn10157(m, b+3104, b+544, 621792, 4642224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	Fn2987(m, b+3088, l1, b+528, b+512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = d + l1
	co = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))))
	q = 5
	Fn9120(m, b+784, q)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+784))
	h = d + base.I32_trunc_sat_f64_u(X)
	ao = 49922
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(ao)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cn
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = co
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if r != 0 {
		goto i
	}
	aq = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(aq)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	Fn9394(m, b+3072, b+496, 2378112, b+480)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Y = cp
j:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bg
	cq = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cq
	Fn9120(m, b+896, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	Fn9876(m, b+3104, b+464, b+448, b+432, b+416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	s = 2
	Fn9120(m, b+880, s)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+880))
	i = d + base.I32_trunc_sat_f64_u(Z)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693349152203997184
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if t != 0 {
		goto k
	}
	au = Fn10115(m, 634360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(au)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	Fn9394(m, b+3104, b+400, 2386536, b+384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	Fn10157(m, b+3104, b+368, 3152, 4756128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	cs = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	Fn10157(m, b+3104, b+352, 128032, 4756200)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	u = 5
	Fn9120(m, b+864, u)
	a = m.M
	aa = *(*float64)(unsafe.Add(a, uint32(b)+864))
	e = d + base.I32_trunc_sat_f64_u(aa)
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ay)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ct
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if v != 0 {
		goto m
	}
	aA = Fn10115(m, 634392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aA)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bA
	Fn9394(m, b+3104, b+336, 2386608, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
n:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	w = 5
	Fn9120(m, b+848, w)
	a = m.M
	cu = *(*float64)(unsafe.Add(a, uint32(b)+848))
	f = d + base.I32_trunc_sat_f64_u(cu)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bf)
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cm
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ck
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = Y
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if x != 0 {
		goto o
	}
	aD = Fn10115(m, 634448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aD)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	Fn9394(m, b+3104, b+304, 2386680, b+288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
p:
	if base.I32_wrap_i64(j) != 72 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	if aF == 0 {
		goto r
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	Fn10157(m, b+832, b+208, 111680, 4756272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn9870(m, b+3104, b+192, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b3
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn3492(m, b+3104, l1, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	Fn10157(m, b+3104, b+80, 622144, 4756344)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn10157(m, b+3104, b+64, 128032, 4756416)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	z = 5
	Fn9120(m, b+3104, z)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b9
	cx = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g = d + base.I32_trunc_sat_f64_u(cx)
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(A)
	ca = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4686656218767294464
	cy = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cy
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cv
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693384474015039488
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cw
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if B != 0 {
		goto s
	}
	aP = Fn10115(m, 634504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aP)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	Fn9394(m, b+3104, b+48, 2386752, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if aR == 0 {
		goto u
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn9166(m, b+3104, b+16, 622144, b, 4756488, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 3120
	return
a:
	return
u:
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
	Fn10017(m, 42, 97192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	Y = X
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto p
q:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	Fn10157(m, b+816, b+272, 111680, 6272088)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	Fn9870(m, b+3104, b+256, b+240, b+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
r:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	l = Fn10049(m, aI, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	Fn10109(m, l, y, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	Fn9301(m, b+3104, b+128, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	goto t
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, r, ai, aj, ak, s, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, t, ax, ay, az, u, aA, aB, aC, v int32
	var aD, aE, aF, w, aG, aH, aI, aJ, aK, aL int32
	var c, x, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, y, z, aX int64
	var aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, A, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, j, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, k, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, l, d, bH, bI, bJ, bK, B, bL, bM, C, D, bN, bO, E, bP int64
	var g, bQ, bR, bS, bT, bU, bV, bW, F, bX, bY, bZ, b0, b1, b2, b3 int64
	var n, b4, b5, b6, b7, b8, b9, ca, G, H, cb, cc, cd, ce, cf, cg int64
	var o, ch, ci, cj, ck, cl, cm, cn, I, J, co, cp, cq, cr, p, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, h, K, L, N, O, P, Q, R, S, cI, q, e, T float64
	var U, cJ, i, V, W, X, Y, Z, aa, ab, ac float64
	ad = m.G0
	b = ad - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ae-(b+880)) < 131073 {
		goto m
	}
	Fn8678(m, b+880)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == c {
		goto n
	}
	if x != 7 {
		goto v
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto n
	}
v:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	Fn10157(m, b+2928, b+736, 430920, 4098912)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cG
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	Fn10157(m, b+832, b+720, 130592, 4098984)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	r = Fn10129(m, b+704, 143416, 12)
	a = m.M
	if r != 0 {
		goto w
	}
	f = 2
	h = base.F64_convert_i32_u(r)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	if 1 < uint64(f+-1) {
		goto y
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+832))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto b
	}
	d = f
	e = h
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	if 1 < uint64(d+-1) {
		goto z
	}
	T = float64(0)
	if base.F64_gt(e, T)|base.F64_lt(e, T) != 1 {
		goto c
	}
	g = d
	i = e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	if 1 < uint64(g+-1) {
		goto A
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+816))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto e
	}
p:
	n = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b4
	if 1 < uint64(n+-1) {
		goto B
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto f
	}
q:
	o = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	if 1 < uint64(o+-1) {
		goto C
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto g
	}
r:
	m.G0 = b + 2944
	return
a:
	return
n:
	Fn10017(m, 42, 96968)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	Fn10157(m, b+2928, b+688, 111328, 4099056)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	Fn9881(m, b+2928, b+672, b+656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	f = aZ
	h = cH
	goto x
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	s = Fn10129(m, b+624, 127048, 4)
	a = m.M
	if s != 0 {
		goto D
	}
	l = 2
	q = base.F64_convert_i32_u(s)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = q
	d = l
	e = q
	goto o
y:
	if f == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	ak = Fn10003(m, b+640)
	a = m.M
	if ak != 0 {
		d = f
		e = h
		goto o
	}
	goto b
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a5
	Fn10157(m, b+816, b+608, 98624, 4099128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	Fn9881(m, b+800, b+592, b+576)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(A+-1) {
		goto F
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+800))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto h
	}
s:
	j = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	if 1 < uint64(j+-1) {
		goto G
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto i
	}
t:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bv
	if 1 < uint64(k+-1) {
		goto H
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto j
	}
u:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+784))
	l = bG
	q = cI
	goto E
h:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn10157(m, l0, b+544, 106808, 4099200)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	Fn9881(m, b+2928, b+528, b+512)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bj
	goto s
F:
	if A == 0 {
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	an = Fn10003(m, b+560)
	a = m.M
	if an != 0 {
		goto s
	}
	goto h
i:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	Fn10157(m, b+784, b+480, 107416, 4099272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	Fn9881(m, b+2928, b+464, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto t
G:
	if j == 0 {
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	aq = Fn10003(m, b+496)
	a = m.M
	if aq != 0 {
		goto t
	}
	goto i
j:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	Fn10157(m, b+768, b+416, 109336, 4099344)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	Fn9881(m, b+2928, b+400, b+384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	goto u
H:
	if k == 0 {
		goto j
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	at = Fn10003(m, b+432)
	a = m.M
	if at != 0 {
		goto u
	}
	goto j
c:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	B = 2
	t = Fn10129(m, b+352, 127032, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	U = base.F64_convert_i32_s(t)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = U
	if t == 0 {
		g = B
		i = U
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	Fn10157(m, b+2928, b+336, 107552, 4099416)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9881(m, b+2928, b+320, b+304)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = E
	i = cJ
	goto d
z:
	if d == 0 {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	aw = Fn10003(m, b+368)
	a = m.M
	if aw != 0 {
		g = d
		i = e
		goto d
	}
	goto c
e:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	u = Fn10129(m, b+272, 127168, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(u)
	if u == 0 {
		goto I
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	Fn10157(m, b+2928, b+256, 103864, 4099488)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	F = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	Fn9881(m, b+2928, b+240, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b1
I:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	goto p
A:
	if g == 0 {
		goto e
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	az = Fn10003(m, b+288)
	a = m.M
	if az != 0 {
		goto p
	}
	goto e
f:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	v = Fn10129(m, b+192, 146776, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(v)
	if v == 0 {
		goto J
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ca
	Fn10157(m, b+2928, b+176, 101584, 4099560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cc
	Fn9881(m, b+2928, b+160, b+144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
J:
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cg
	goto q
B:
	if n == 0 {
		goto f
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	aC = Fn10003(m, b+208)
	a = m.M
	if aC != 0 {
		goto q
	}
	goto f
g:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	w = Fn10129(m, b+112, 127048, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(w)
	if w == 0 {
		goto K
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	Fn10157(m, b+2928, b+96, 105512, 4099632)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	Fn9881(m, b+2928, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
K:
	p = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	if 1 < uint64(p+-1) {
		goto L
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto k
	}
l:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto r
C:
	if o == 0 {
		goto g
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
	aF = Fn10003(m, b+128)
	a = m.M
	if aF != 0 {
		goto r
	}
	goto g
k:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	Fn10157(m, b+752, b+32, 111328, 4099704)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn9881(m, b+2928, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	goto l
L:
	if p == 0 {
		goto l
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	aI = Fn10003(m, b+48)
	a = m.M
	if aI == 0 {
		goto l
	}
	goto k
	goto k
}
func Fn7306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, e, p, g, n, aF, aG, E, aH, aI, aJ, aK, F int32
	var v, d, G, aL, aM, H, aN, aO, w, aP, aQ, aR, I, aS, f, o int32
	var aT, J, aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, a3, L, N, O int32
	var a4, P, Q, a5, R, S, T, a6, a7, q, U, l, a8, V, a9, ba int32
	var bb, bc int32
	var c, W, X, bd, be, r, Y, bf, bg, bh, Z, aa, bi, bj, bk, bl int64
	var i, bm, x, ab, bn, bo, y, bp, bq, z, j, ac, ad, br, bs, k int64
	var ae, bt, bu, af, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR int64
	var A, bS, bT, al, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, s int64
	var am, b5, b6, b7, b8, b9, an, ca, cb, cc, cd, ao, ce, cf, cg, t int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, ap, aq, cv, cw, cx, ar, cy, B, C, cz, as, at, h, cA, au float64
	var av, cB, D, aw, ax, cC, cD, ay, az, aA, aB, cE, u, cF, cG float64
	aC = m.G0
	b = aC - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD-(b+960)) < 131073 {
		goto k
	}
	Fn8678(m, b+960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	g = e + p
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(W)
	n = base.I32_wrap_i64(W)
	if uint32(n) < 3 {
		goto u
	}
	Fn10056(m, p)
	a = m.M
u:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto l
	}
m:
	if n != 6 {
		goto d
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	E = e + aG
	cv = *(*float64)(unsafe.Add(a, uint32(E)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cv
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(E)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	Fn9870(m, b+928, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	if aa == 72 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn10116(m, b+592)
	a = m.M
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	F = base.I32_trunc_sat_f64_u(cw)
	v = e + F
	d = aJ
b:
	if aa != 72 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= d {
		goto f
	}
	if uint32(G) <= uint32(d) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aL) <= uint32(d) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aM+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	y = 1
	B = base.F64_reinterpret_i64(i)
o:
	k = y
	f = d + 1
	h = B
g:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	o = base.I32_wrap_i64(k)
	if uint32(o) < 3 {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	J = e + aT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	cA = *(*float64)(unsafe.Add(a, uint32(J)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cA
	if ae != 6 {
		goto A
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn8778(m, b+736, b+432)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto B
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn9870(m, b+3008, b+320, b+304, b+288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A
	if 1 < uint64(A+-1) {
		goto C
	}
	aw = float64(0)
	if base.F64_gt(D, aw)|base.F64_lt(D, aw) == 1 {
		d = f
		goto b
	}
s:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if k != 1 {
		goto D
	}
	if al != 1 {
		goto c
	}
	if base.F64_eq(h, ax) != 0 {
		d = f
		goto b
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = e + a3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	cC = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cC
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	N = Fn10114(m, p, 1)
	a = m.M
	O = e + N
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = h
	a4 = Fn10113(m, aK+2737, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = e + P
	cD = *(*float64)(unsafe.Add(a, uint32(Q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
	am = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9876(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = float64(0)
	R = base.F64_gt(ay, az) | base.F64_lt(ay, az)
	if R != 0 {
		goto t
	}
	if R != 0 {
		goto F
	}
	aA = float64(1)
G:
	u = aA
	q = 2
h:
	U = 2
	Fn9120(m, b+800, U)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = e + base.I32_trunc_sat_f64_u(cF)
	a8 = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(a4)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if V != 0 {
		goto H
	}
	a9 = Fn10115(m, 435880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn9394(m, b+3008, b+96, 2256648, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9933(m, b+3008, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		d = f
		goto b
	}
a:
	return
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3024
	return
l:
	if n == 6 {
		goto n
	}
	if base.B2i32(2 < uint32(n&-5))&base.B2i32(n&-129 != 67) == 0 {
		goto d
	}
	goto n
v:
	if X == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	aF = Fn10003(m, b+672)
	a = m.M
	if aF == 0 {
		goto m
	}
	goto l
f:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cp != 0 {
		goto J
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
J:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	Fn9116(m, b+3008, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
x:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn9207(m, b+3008, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	C = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = e + base.I32_trunc_sat_f64_u(cz)
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aR)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ad+-1) {
		goto L
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+752))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		k = z
		f = d
		h = C
		goto g
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(F)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9424(m, b+3008, b+528, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	y = bo
	B = cy
	goto o
y:
	if i&4398046511104 == 0 {
		goto M
	}
	H = b + 3008
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bm
	ar = cx
N:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = ar
		goto o
	}
	goto e
M:
	x = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
i:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	goto j
K:
	if j&4398046511104 != 0 {
		I = b + 752
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	if ad == 0 {
		k = z
		f = d
		h = C
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aS = Fn10003(m, b+560)
	a = m.M
	if aS != 0 {
		goto f
	}
	k = z
	f = d
	h = C
	goto g
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn10157(m, b+3008, b+512, 96720, 6215064)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	Fn9876(m, b+3008, b+496, b+480, b+464, b+448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	Fn10157(m, b+848, b+400, 96720, 3744744)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn9876(m, b+3008, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
B:
	if af == 0 {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	aU = Fn10003(m, b+416)
	a = m.M
	if aU == 0 {
		goto q
	}
	goto p
C:
	if A == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	a0 = Fn10003(m, b+272)
	a = m.M
	if a0 != 0 {
		d = f
		goto b
	}
	goto s
D:
	K = base.I32_wrap_i64(al)
	if o&-129 != 67 {
		goto O
	}
	if K&-129 == 67 {
		goto P
	}
O:
	if o != K {
		goto c
	}
	if o != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	a1 = Fn10146(m, b+256, b+240)
	a = m.M
	if a1 == 0 {
		d = f
		goto b
	}
	goto c
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	a2 = Fn10130(m, b+224, b+208)
	a = m.M
	if a2 != 0 {
		d = f
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ax) {
		d = f
		goto b
	}
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	Fn10157(m, b+3008, b+112, 3104, 3744816)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3016)))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	u = cE
	q = a7
	goto h
E:
	S = 2
	if base.B2i32(an == 0) == 0 {
		goto R
	}
	u = float64(1)
	q = S
	goto h
F:
	aA = float64(0)
	goto G
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	T = Fn10003(m, b+128)
	a = m.M
	if T != 0 {
		goto t
	}
	if T != 0 {
		goto S
	}
	aB = float64(1)
T:
	u = aB
	q = S
	goto h
S:
	aB = float64(0)
	goto T
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(V)
	goto I
}
func Fn7595(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var at, a, au, av, d, aw, c, ax, ay, az, aA, e, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg int32
	var f, bh float64
	var g, bi, h, i, bj, bk, bl, bm, j, k, l, bn, bo, bp, n, o int64
	var p, bq, br, bs, q, r, s, bt, bu, bv, t, u, v, bw, bx, by int64
	var w, x, y, bz, bA, bB, z, A, B, bC, bD, bE, C, D, E, bF int64
	var bG, bH, F, G, H, bI, bJ, bK, I, J, K, bL, bM, bN, L, N int64
	var O, bO, bP, bQ, P, Q, R, bR, bS, bT, S, T, U, bU, bV, bW int64
	var V, W, X, bX, bY, bZ, Y, Z, aa, b0, b1, b2, ab, ac, ad, b3 int64
	var b4, b5, ae, af, ag, b6, b7, b8, ah, ai, aj, b9, ca, cb, ak, al int64
	var am, cc, cd, ce, an, ao, ap, cf, cg, ch, aq, ar, as, ci, cj, ck int64
	var cl int64
	at = m.G0
	a = at - 3776
	m.G0 = a
	if 33030144 <= uint32(a+1728) {
		goto b
	}
	au = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(au-(a+1728)) < 131073 {
		goto b
	}
	Fn8678(m, a+1728)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	d = Fn10114(m, l1, 1)
	b = m.M
	aw = 0
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	ax = Fn10113(m, c+3673, aw)
	b = m.M
	f = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = g
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bi
	Fn10157(m, a+1696, a+1008, 376, 4168968)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + aA
	aB = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, d)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = h
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bm
	Fn9136(m, a+1664, a+992, a+976, a+960, az)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn10113(m, c+3674, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(aD)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = j
	k = 4691556742092292096
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = l
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bp
	Fn9216(m, a+1664, a+944, a+928, a+912)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn10113(m, c+3675, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(aF)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = n
	o = 4691556742092292096
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = p
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bs
	Fn9431(m, a+1664, a+896, a+880, a+864)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn10113(m, c+3676, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(aH)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = q
	r = 4691703389455646720
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = s
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bv
	Fn9216(m, a+1664, a+848, a+832, a+816)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn10113(m, c+3677, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(aJ)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = t
	u = 4691703389455646720
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = v
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = by
	Fn9431(m, a+1664, a+800, a+784, a+768)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn10113(m, c+3678, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(aL)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = w
	x = 4691119273903390720
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = y
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bB
	Fn9216(m, a+1664, a+752, a+736, a+720)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn10113(m, c+3679, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(aN)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = z
	A = 4691119273903390720
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = B
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bE
	Fn9431(m, a+1664, a+704, a+688, a+672)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn10113(m, c+3680, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(aP)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = C
	D = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = E
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	Fn9430(m, a+1664, a+656, a+640, a+624)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn10113(m, c+3681, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(aR)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = F
	G = 4691704488967274496
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = H
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bK
	Fn9430(m, a+1664, a+608, a+592, a+576)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, c+3682, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(aT)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = I
	J = 4691209433856868352
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = K
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bN
	Fn9430(m, a+1664, a+560, a+544, a+528)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn10113(m, c+3683, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(aV)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = L
	N = 4691209708734775296
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = O
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bQ
	Fn9430(m, a+1664, a+512, a+496, a+480)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn10113(m, c+3684, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(aX)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = P
	Q = 4691704763845181440
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = R
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bT
	Fn9430(m, a+1664, a+464, a+448, a+432)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn10113(m, c+3685, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(aZ)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = S
	T = 4691557016970199040
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = U
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bW
	Fn9430(m, a+1664, a+416, a+400, a+384)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn10113(m, c+3686, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(a1)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = V
	W = 4686714492883566592
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = X
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bZ
	Fn9430(m, a+1664, a+368, a+352, a+336)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn10113(m, c+3687, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(a3)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Y
	Z = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aa
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b2
	Fn9430(m, a+1664, a+320, a+304, a+288)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn10113(m, c+3688, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(a5)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ab
	ac = 4691705038723088384
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ad
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b5
	Fn9430(m, a+1664, a+272, a+256, a+240)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn10113(m, c+3689, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(a7)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ae
	af = 4691573784522522624
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b8
	Fn9430(m, a+1664, a+224, a+208, a+192)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn10113(m, c+3690, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(a9)
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ah
	ai = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aj
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cb
	Fn9430(m, a+1664, a+176, a+160, a+144)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn10113(m, c+3691, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(bb)
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ak
	al = 4691588215612637184
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ce
	Fn9216(m, a+1664, a+128, a+112, a+96)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn10113(m, c+3692, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(bd)
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = an
	ao = 4691588215612637184
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ap
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ch
	Fn9431(m, a+1664, a+80, a+64, a+48)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn10113(m, c+3693, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(bf)
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aq
	ar = 4691531453324853248
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a))) = ck
	Fn9216(m, a+1664, a+32, a+16, a)
	b = m.M
	bg = m.ExcPending
	if bg == 0 {
		cl = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cl
		bh = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = bh
		m.G0 = a + 3776
		return
	}
a:
	return
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var ak, a, al, am, an, e, x, ao, ap, aq, y, l, d, z, ar, as int32
	var A, at, n, au, av, aw, B, ax, ay, az, aA, j, aB, C, D, f int32
	var E, o, aC, aD, aE, F, aF, aG, aH, aI, aJ, aK, aL, aM, aN, G int32
	var p, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var c, a0, a1, a2, a3, a4, a5, a6, H, I, a7, a8, a9, ba, g, bb int64
	var bc, bd, be, h, J, K, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, L, N, bq, O, br, P, q, bs, Q, R, bt, bu, bv, bw, bx int64
	var i, by, r, S, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, s, T, bO, bP, bQ, bR, t, bS, bT, bU, bV, bW, bX int64
	var bY, u, U, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, V int64
	var W, cb, cc, cd, ce, cf, cg, ch, X, Y, ci, cj, ck, cl, Z, aa int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, ab, ac, cz, cA, cB, k, cC, ad, cD, v, ae, af, ag float64
	var ah, w, ai, aj, cE, cF, cG float64
	ak = m.G0
	a = ak - 2944
	m.G0 = a
	if 33030144 <= uint32(a+880) {
		goto o
	}
	al = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(al-(a+880)) < 131073 {
		goto o
	}
	Fn8678(m, a+880)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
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
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	an = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	x = e + l1
	cw = *(*float64)(unsafe.Add(b, uint32(x)+8))
	a0 = int64(*(*uint8)(unsafe.Add(b, uint32(x)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a0
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = cw
	a1 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a2
	Fn10157(m, a+816, a+640, 97528, 4034112)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a6
	Fn9878(m, a+848, a+624, a+608)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = H
	cx = *(*float64)(unsafe.Add(b, uint32(l6)))
	I = int64(*(*uint32)(unsafe.Add(b, uint32(l6)+8)))
	if I == 72 {
		goto v
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a8
	Fn9115(m, a+832, a+592)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ba
	Fn10116(m, a+576)
	b = m.M
v:
	y = base.I32_trunc_sat_f64_u(cx)
	l = e + y
	d = an
g:
	if I != 72 {
		goto w
	}
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	if z <= d {
		goto h
	}
	if uint32(z) <= uint32(d) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(ar) <= uint32(d) {
		goto i
	}
	as = *(*int32)(unsafe.Add(b, uint32(l)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+as+d<<3)))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = g
j:
	N = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bq
	if base.I32_wrap_i64(N) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(y)
	O = 72
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = O
	br = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = br
	Fn9424(m, a+784, a+480, d)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
y:
	j = d + 1
k:
	P = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = P
	q = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = q
	cA = *(*float64)(unsafe.Add(b, uint32(a)+800))
	bs = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if bs != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	cB = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_add(cB, float64(1))
A:
	C = base.I32_wrap_i64(q)
	if C != 72 {
		goto B
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if bx != 1 {
		goto l
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(k)
C:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	E = base.I32_trunc_sat_f64_u(cA)
	o = e + E
	aC = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aC) <= uint32(f) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aD) <= uint32(f) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(o)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+aE+f<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto D
	}
	v = base.F64_reinterpret_i64(i)
	s = 1
r:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = v
	T = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if 1 < uint64(T+-1) {
		goto E
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+864))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
F:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bR
	Fn10157(m, a+2928, a+304, 430920, 4034184)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = t
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bS
	if 1 < uint64(t+-1) {
		goto G
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+784))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto s
	}
b:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ch
	Fn10157(m, a+2928, a+112, 453312, 4034544)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Y
	ci = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn9879(m, a+736, a+96, a+80)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cl
	Fn10157(m, a+2928, a+64, 453312, 4034616)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aa
	cm = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	Fn9879(m, a+720, a+48, a+32)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if co != 1 {
		goto t
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if cp != 1 {
		goto t
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+736))
	cG = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.F64_gt(cF, cG) == 0 {
		d = j
		goto g
	}
c:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cv
	d = j
	goto g
a:
	return
i:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = L
	goto j
h:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if bh != 0 {
		goto H
	}
	cz = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		goto I
	}
H:
	Fn10117(m)
	b = m.M
	bi = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bj
	Fn9116(m, a+2928, a+528)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
I:
	az = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if az == 0 {
		goto J
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bn
	Fn10004(m, l0, a+512, a+496)
	b = m.M
K:
	m.G0 = a + 2944
	return
w:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	Fn9207(m, a+2928, a+560)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = be
	cy = *(*float64)(unsafe.Add(b, uint32(a)+832))
	n = e + base.I32_trunc_sat_f64_u(cy)
	au = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(au) < 3 {
		goto m
	}
	av = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(av) <= 2 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(b, uint32(n)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+aw)+16))
	if h == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = h
n:
	K = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if 1 < uint64(K+-1) {
		goto M
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+688))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		j = d
		goto k
	}
	goto h
x:
	if g&4398046511104 != 0 {
		A = a + 2928
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
m:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = J
	goto n
L:
	if h&4398046511104 != 0 {
		B = a + 688
		*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto n
M:
	if K == 0 {
		j = d
		goto k
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bg
	ax = Fn10003(m, a+544)
	b = m.M
	if ax == 0 {
		j = d
		goto k
	}
	goto h
J:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bp
	goto K
z:
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = R
	bt = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	bu = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bt
	Fn9558(m, a+2928, a+464, a+448)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bw
	goto A
e:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	cD = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	v = cD
	s = bN
	goto r
l:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bM
	Fn9878(m, a+2928, a+400, a+384)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
B:
	if C&-129 != 67 {
		goto l
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if bE != 1 {
		goto l
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bI
	Fn9060(m, a+2928, a+432, a+416)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
p:
	if base.F64_gt(k, float64(0)) != 0 {
		goto N
	}
	D = 0
O:
	f = D
	goto C
N:
	D = -1
	goto O
q:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bD
	Fn9878(m, a+2928, a+368, a+352)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(E)
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	bz = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bz
	Fn9424(m, a+2928, a+336, f)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
D:
	if i&4398046511104 == 0 {
		goto P
	}
	F = a + 2928
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	by = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	cC = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	ad = cC
	r = by
Q:
	if base.I32_wrap_i64(r) != 0 {
		v = ad
		s = r
		goto r
	}
	goto d
P:
	ad = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	r = int64(uint64(i)>>43) & 255
	goto Q
E:
	if T == 0 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bP
	aJ = Fn10003(m, a+320)
	b = m.M
	if aJ == 0 {
		goto c
	}
	goto F
s:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bW
	Fn10157(m, a+2928, a+272, 430920, 4034256)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bY
	w = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	u = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	Fn10157(m, a+752, a+256, 430920, 4034328)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = w
	U = *(*int64)(unsafe.Add(b, uint32(a)+760))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if u != 1 {
		goto R
	}
	if U != 1 {
		goto b
	}
	if base.F64_eq(w, ai) != 0 {
		goto f
	}
	goto b
G:
	if t == 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bU
	aL = Fn10003(m, a+288)
	b = m.M
	if aL == 0 {
		goto b
	}
	goto s
f:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b8
	Fn10157(m, a+2928, a+176, 130592, 4034400)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ca
	aj = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	V = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	Fn10157(m, a+2928, a+160, 130592, 4034472)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = W
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = V
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = aj
	if V != 1 {
		goto u
	}
	if W != 1 {
		goto u
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.F64_lt(aj, cE) != 0 {
		goto c
	}
	goto b
R:
	G = base.I32_wrap_i64(U)
	p = base.I32_wrap_i64(u)
	if p&-129 != 67 {
		goto S
	}
	if G&-129 == 67 {
		goto T
	}
S:
	if p != G {
		goto b
	}
	if p != 4 {
		goto U
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b2
	aO = Fn10146(m, a+240, a+224)
	b = m.M
	if aO == 0 {
		goto f
	}
	goto b
T:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b6
	aP = Fn10130(m, a+208, a+192)
	b = m.M
	if aP == 0 {
		goto b
	}
	goto f
U:
	if base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(ai) {
		goto f
	}
	goto b
u:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cf
	aS = Fn10149(m, a+144, a+128)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto c
	}
	goto b
t:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a))) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ct
	aY = Fn10149(m, a+16, a)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 1 {
		d = j
		goto g
	}
	goto c
	goto c
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, ac, d, o, s, ad, ae, t, g, af, h, p, ag int32
	var u, v, w, ah, ai, aj, ak, x, i, al, j, q, am, y, z, A int32
	var an, ao, ap, aq, ar, as, at, au, B, av, aw, C, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, D, e, aM, E, aN int32
	var aO, aP, aQ, F, f, aR, G, aS, aT int32
	var c, H, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, I, ba, bb, r, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, J, K, bv, bw, k, bx, L int64
	var N, by, bz, bA, bB, bC, bD, l, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var O, bM, bN, P, Q, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, R, S, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, T, cl, cm, cn, co, cp, cq, cr int64
	var n, cs, ct, cu, cv, cw, cx, cy, cz, cA, U, cB, cC, cD, cE, cF int64
	var cG, cH, cI, V, W, cJ, cK, cL, cM, X, Y, cN, cO, cP, cQ, cR float64
	var cS float64
	Z = m.G0
	b = Z - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+1008)) < 131073 {
		goto e
	}
	Fn8678(m, b+1008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	ac = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn10114(m, ac, 1)
	a = m.M
	s = d + o
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = cG
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto n
	}
	Fn10056(m, o)
	a = m.M
n:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	Fn10157(m, b+992, b+736, 139696, 6160200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	ae = Fn10129(m, b+720, 608024, 4)
	a = m.M
	if ae == 0 {
		goto b
	}
	t = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto o
	}
	g = t
p:
	if g == 0 {
		h = t
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = af
q:
	if h == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(p)>>16) != h {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + ag
	v = p & 65535
	w = v << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	cI = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cI
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	Fn10157(m, b+960, b+688, 111736, 6160344)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	Fn9886(m, b+832, b+672, b+656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(I+-1) {
		goto s
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+832))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto g
	}
b:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	Fn10157(m, b+848, b+528, 139696, 6160560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	at = Fn10129(m, b+512, 285544, 3)
	a = m.M
	if at == 0 {
		goto t
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	Fn10157(m, b+976, b+496, 623672, 6160632)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	bx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bx
	if k == 0 {
		goto h
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	B = base.I32_trunc_sat_f64_u(cM)
	if k != 7 {
		goto u
	}
	if B == 0 {
		goto h
	}
u:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn10113(m, av+8337, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aw)
	C = base.I32_wrap_i64(k)
	if C == 81 {
		goto v
	}
	if C != 72 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	if ax == 0 {
		goto x
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	Fn10157(m, b+880, b+336, 97256, 6160704)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	Fn9870(m, b+912, b+320, b+304, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
y:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bJ
i:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
	F = 2
	Fn9120(m, b+896, F)
	a = m.M
	cR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	f = d + base.I32_trunc_sat_f64_u(cR)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688649221031591936
	cS = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cS
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cA)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if G != 0 {
		goto z
	}
	aS = Fn10115(m, 898168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aS)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	Fn9394(m, b+848, b+160, 2616360, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
A:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
c:
	m.G0 = b + 3056
	return
a:
	return
o:
	g = base.I32_trunc_sat_f64_u(cH)
	goto p
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	Fn9162(m, b+848, b+704, 897736, 6160272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
g:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bc
	if r == 0 {
		goto j
	}
	if r != 7 {
		goto B
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto j
	}
B:
	x = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto C
	}
	i = x
D:
	if i == 0 {
		j = x
		goto E
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = al
E:
	if j == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[43])))
	if int32(uint32(q)>>16) != j {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	y = d + am
	z = q & 65535
	A = z << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = be
	cL = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cL
F:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	Fn10157(m, b+912, b+608, 111736, 6160488)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	Fn9900(m, b+896, b+592, b+576)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	Fn9900(m, l0, b+560, b+544)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
s:
	if I == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bb
	ak = Fn10003(m, b+640)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto g
j:
	Fn10017(m, 42, 97192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	i = base.I32_trunc_sat_f64_u(cK)
	goto D
k:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	Fn9162(m, b+848, b+624, 897736, 6160416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto F
l:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cx
	goto i
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
	cs = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	Fn9106(m, b+912, b+384, b+368, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto l
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b3
	Fn10157(m, b+848, b+128, 139696, 6160848)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	aH = Fn10129(m, b+112, 135696, 8)
	a = m.M
	if aH == 0 {
		goto G
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	Fn10157(m, b+976, b+96, 509808, 6160920)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn10157(m, b+944, b+80, 607976, 6160992)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10157(m, b+912, b+64, 5712, 6161064)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn9900(m, b+896, b+48, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	D = 4
	Fn9120(m, b+880, D)
	a = m.M
	cN = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = d + base.I32_trunc_sat_f64_u(cN)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683902491895529472
	cO = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cO
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ci)
	cP = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cP
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cj)
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cQ
	ck = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ck)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if E != 0 {
		goto H
	}
	aN = Fn10115(m, 898200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aN)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	Fn9394(m, b+848, b+16, 2616432, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
I:
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
	goto c
w:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	Fn10157(m, b+864, b+224, 97256, 6327888)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	Fn9870(m, b+928, b+208, b+192, b+176)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	Fn8778(m, b+800, b+480)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(O+-1) {
		goto J
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto m
	}
	goto d
x:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
	bE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	Fn8733(m, b+912, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Fn10157(m, b+880, b+448, 97256, 6160776)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	Fn9870(m, b+912, b+432, b+416, b+400)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto l
J:
	if O == 0 {
		goto d
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	aB = Fn10003(m, b+464)
	a = m.M
	if aB == 0 {
		goto d
	}
	goto m
G:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto c
H:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(E)
	goto I
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto A
}
func Fn8373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, aV, aW, aX, L, c, h, aY, i, x, aZ, N, O, P, a0 int32
	var a1, a2, a3, a4, Q, j, a5, k, y, a6, R, S, T, a7, a8, U int32
	var l, a9, n, z, ba, V, W, X, bb, bc, Y, o, bd, p, A, be int32
	var Z, aa, ab, bf, ac, q, bg, r, B, bh, ad, ae, af, bi, bj, bk int32
	var ag, s, bl, t, C, bm, ah, ai, aj, bn, bo, bp, ak, e, bq, u int32
	var D, br, al, am, an, ao, bs, ap, v, bt, w, E, bu, aq, ar, as int32
	var bv, bw, bx, by int32
	var d, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, F, G, at, au, bJ int64
	var bK, H, bL, bM, bN, bO, av, bP, bQ, bR, bS, bT, bU, aw, ax, bV int64
	var bW, bX, bY, bZ, b0, ay, az, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, aA, aB, aC, aD, cf, cg, aE, aF, aG, aH, aI int64
	var ch, I, aJ, aK, aL, ci, J, K, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, aM, aN, ct, cu, cv, aO, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, aP, aQ, cI, cJ, cK, cL, cM, cN, aR int64
	var cO, cP, cQ, aS, aT, cR, cS, cT, cU, cV, cW, cX, f, cY, g, cZ float64
	var c0, c1, c2, c3, c4 float64
	aU = m.G0
	b = aU - 2736
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aV-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	Fn10157(m, b+640, b+464, 130624, 3910200)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bF == 7 {
		goto r
	}
	h = L
s:
	if h == 0 {
		i = L
		goto t
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aY
t:
	if i == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[45])))
	if int32(uint32(x)>>16) != i {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + aZ
	O = x & 65535
	P = O << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bG
	cP = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cP
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	at = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	Fn9870(m, b+2720, b+432, b+416, b+400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if base.I32_wrap_i64(H) != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(a2)
w:
	av = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(av+-1) {
		goto x
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto g
	}
b:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	ap = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto y
	}
	v = ap
z:
	if v == 0 {
		w = ap
		goto A
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bt
A:
	if w == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[46])))
	if int32(uint32(E)>>16) != w {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aq = c + bu
	ar = E & 65535
	as = ar << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cF
	c4 = *(*float64)(unsafe.Add(a, uint32(aq+as+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = c4
B:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	Fn9870(m, b+2720, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == 0 {
		goto C
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
D:
	m.G0 = b + 2736
	return
a:
	return
r:
	h = base.I32_trunc_sat_f64_u(cO)
	goto s
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	Fn9162(m, b+2720, b+448, 444056, 3910272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto u
v:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	Fn9872(m, b+2720, b+384)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	goto w
E:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto F
	}
	j = Q
G:
	if j == 0 {
		k = Q
		goto H
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a5
H:
	if k == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[47])))
	if int32(uint32(y)>>16) != k {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + a6
	S = y & 65535
	T = S << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bS
	cS = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cS
I:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	Fn9881(m, b+592, b+336, b+320)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	U = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto J
	}
	l = U
K:
	if l == 0 {
		n = U
		goto L
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a9
L:
	if n == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[48])))
	if int32(uint32(z)>>16) != n {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + ba
	W = z & 65535
	X = W << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bY
	cU = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cU
M:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	Fn9881(m, b+2720, b+288, b+272)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b4
	Y = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto N
	}
	o = Y
O:
	if o == 0 {
		p = Y
		goto P
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bd
P:
	if p == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[49])))
	if int32(uint32(A)>>16) != p {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + be
	aa = A & 65535
	ab = aa << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b6
	cW = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cW
Q:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	ac = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto R
	}
	q = ac
S:
	if q == 0 {
		r = ac
		goto T
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bg
T:
	f = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if r == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[50])))
	if int32(uint32(B)>>16) != r {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ad = c + bh
	ae = B & 65535
	af = ae << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cc
	cY = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cY
U:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	Fn9870(m, b+2720, b+224, b+208, b+192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	g = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	aG = H + -1
	if 3 < uint64(aG) {
		goto c
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto V
	}
	aH = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aH) {
		goto W
	}
	aI = aH
X:
	I = aI
m:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	aJ = aF + -1
	if 3 < uint64(aJ) {
		goto d
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Y
	}
	aK = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aK) {
		goto Z
	}
	aL = aK
aa:
	J = aL
n:
	K = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	cj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	Fn9895(m, b+2720, b+176, b+160, b+144, 6, b+480)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ag = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto ab
	}
	s = ag
ac:
	if s == 0 {
		t = ag
		goto ad
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bl
ad:
	if t == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[51])))
	if int32(uint32(C)>>16) != t {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ah = c + bm
	ai = C & 65535
	aj = ai << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cq
	c0 = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = c0
ae:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	Fn9881(m, b+2720, b+112, b+96)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp == 0 {
		goto E
	}
	ak = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto af
	}
	e = ak
ag:
	if e == 0 {
		u = ak
		goto ah
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	u = bq
ah:
	if u == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[52])))
	if int32(uint32(D)>>16) != u {
		goto p
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	br = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	al = c + br
	am = D & 65535
	an = 3
	ao = am << (uint(an) % 32)
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(al+ao+D&65528)+8)) = c2
	*(*uint8)(unsafe.Add(a, uint32(al+am+ao&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(an) {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cB
	goto b
x:
	if av == 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	a4 = Fn10003(m, b+368)
	a = m.M
	if a4 == 0 {
		goto b
	}
	goto g
F:
	j = base.I32_trunc_sat_f64_u(cR)
	goto G
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	Fn9162(m, b+2720, b+352, 444096, 3910344)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto I
J:
	l = base.I32_trunc_sat_f64_u(cT)
	goto K
j:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	Fn9162(m, b+2720, b+304, 444040, 3910416)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto M
N:
	o = base.I32_trunc_sat_f64_u(cV)
	goto O
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	Fn9162(m, b+2720, b+256, 444120, 3910488)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto Q
R:
	q = base.I32_trunc_sat_f64_u(cX)
	goto S
l:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	Fn9162(m, b+2720, b+240, 444136, 3910560)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto U
c:
	I = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
V:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
ai:
	ch = Fn9997(m, f)
	a = m.M
	I = ch
	goto m
W:
	aI = 9221120237041090560
	goto X
d:
	J = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
Y:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
aj:
	ci = Fn9997(m, g)
	a = m.M
	J = ci
	goto n
Z:
	aL = 9221120237041090560
	goto aa
ab:
	s = base.I32_trunc_sat_f64_u(cZ)
	goto ac
o:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	Fn9162(m, b+2720, b+128, 444040, 3910632)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ae
af:
	e = base.I32_trunc_sat_f64_u(c1)
	goto ag
p:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	Fn9166(m, b+2720, b+80, 444168, b+64, 3910704, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto q
y:
	v = base.I32_trunc_sat_f64_u(c3)
	goto z
h:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	Fn9162(m, b+2720, b+48, 444336, 3910776)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto B
C:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto D
}
func Fn8998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, bu, b, aD, w, W, X, Y, aq, bv, bw, d, g, c, bx, by int32
	var bz, aE, aF, ar, x, aG, Z, bA, bB, aH, bC, aa, bD, bE, aI, bF int32
	var aJ, aK, bG, bH, aL, as, at, P, aM, bI, bJ, aN, bK, aO, bL, aP int32
	var aQ, o, e, h, i, aR, bM, bN, bO, aS, bP, bQ, aT, aU, bR, bS int32
	var aV, au, av, Q, aW, bT, bU, aX, bV, aY, bW, aZ, a0, D, E, F int32
	var G, a1, bX, bY, bZ, ab, ac, ad, ae, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, af, ag, ah, R, b9, ca, a2, a3, a4, a5, cb, cc, a6, a7 int32
	var aw, a8, a9, cd, ax, ce, cf, cg, ch, ci int32
	var ba, j, p, ay, cj, ck, bb, f, bc, az, cl, y, cm, t, k, q float64
	var aA, cn, S, H, I, ai, T, aj, ak, bd, be, co, cp, cq float64
	var bf, l, r, u, cr, cs, z, bg, ct, aB, A, cu, B, C, cv, v int64
	var n, s, aC, J, cw, U, bh, K, cx, cy, L, N, cz, cA, al, V int64
	var cB, cC, bi, bj, am, cD, cE, cF, cG, cH, cI, bk, bl, bm, bn, cJ int64
	var cK, an, ao, bo, bp, bq, br, ap, bs, bt, cL, cM, cN int64
	_, _, _, _, _, _, _, _ = bF, bH, bI, bQ, bS, bT, bY, b1
	O = 0
	ba = float64(0)
	bf = 0
	bu = m.G0
	b = bu - 688
	m.G0 = b
	aD = -1
	j = ba
	l = bf
	p = ba
	r = bf
	w = O
	W = O
	X = O
	Y = O
	aq = O
r:
	switch aD + -1 {
	case 0:
		k = j
		n = l
		q = p
		s = r
		o = w
		e = W
		h = X
		i = Y
		aR = aq
		goto h
	case 1:
		H = j
		L = l
		I = p
		N = r
		D = w
		E = W
		F = X
		G = Y
		a1 = aq
		goto i
	default:
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = Y
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cs
	Fn8997(m, b+560, b+248)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = float64(0)
	bw = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = base.I32_trunc_sat_f64_u(cj)
	c = d + g
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx == bw {
		f = ay
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by == 0 {
		f = ay
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+bz)))
	if z == 0 {
		f = ay
		goto b
	}
	if 18444492273895866367 < uint64(z) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	f = base.F64_reinterpret_i64(z)
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	x = w
	aG = base.I32_trunc_sat_f64_s(f)
t:
	switch aG {
	case 0:
		bc = float64(3)
		goto u
	default:
	case 3:
		bd = j
		bq = l
		be = p
		br = r
		a2 = x
		a3 = c
		a4 = d
		a5 = g
		goto k
	}
	bc = float64(2)
u:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	ct = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	Fn10112(m, g, 0, b+232)
	a = m.M
	az = float64(0)
	aB = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(Z) < 3 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bA) < 3 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+bB)+16))
	if A == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(A) {
		goto v
	}
	y = base.F64_reinterpret_i64(A)
	B = 1
	aa = Z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = y
	if uint32(aa) < 6 {
		t = az
		v = aB
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bD) < 6 {
		t = az
		v = aB
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int64)(unsafe.Add(a, uint32(d+bE)+40))
	if C == 0 {
		t = az
		v = aB
		goto c
	}
	if 18444492273895866367 < uint64(C) {
		goto w
	}
	t = base.F64_reinterpret_i64(C)
	v = 1
c:
	bF = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[53]))
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = t
	bG = *(*int32)(unsafe.Add(a, _consts[54]))
	if aJ < bG {
		aO = aK
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	bH = 0
	aL = *(*int32)(unsafe.Add(a, _consts[53]))
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	if aL <= as {
		aM = as
		goto x
	}
	at = as
y:
	if at != 0 {
		goto z
	}
	P = 8
A:
	if P < aL {
		at = P
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = P
	aM = P
x:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[55]))
	aN = Fn8674(m, bJ, aM*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = aN
	if aN != 0 {
		goto B
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	cq = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cq))
	m.G0 = b + 688
	return
a:
	cc = int32(m.ExcTag)
	cL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cc == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
k:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn8993(m, b+304, b+24, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto C
g:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ca + -1
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn10112(m, R, b9, b+40)
	a = m.M
	bd = aj
	bq = an
	be = ak
	br = ao
	a2 = af
	a3 = ag
	a4 = ah
	a5 = R
	goto k
m:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = b7 + -1
	bk = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn10112(m, i, b6, b+216)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cK
	Fn10015(m, b+200)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto m
G:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = b2 + -1
	bi = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = G
	cD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	b3 = Fn10154(m, b+136, b+120)
	a = m.M
	if b3 != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = G
	cF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	Fn8983(m, b+384, b+104)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = G
	cH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	Fn10015(m, b+88)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto m
n:
	if base.I32_wrap_i64(V) != 0 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		aj = ai
		an = al
		ak = T
		ao = V
		af = ab
		ag = ac
		ah = ad
		R = ae
		goto g
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ae
	cB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	Fn9116(m, b+368, b+56)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aj = ai
	an = al
	ak = T
	ao = V
	af = ab
	ag = ac
	ah = ad
	R = ae
	goto g
i:
	if a1 != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = G
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	Fn9116(m, b+432, b+72)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bZ + -1
	ai = H
	al = L
	T = I
	V = N
	ab = D
	ac = E
	ad = F
	ae = G
	goto n
h:
	if aR != 0 {
		goto F
	}
	aA = float64(0)
	aC = 0
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bM) < 7 {
		S = aA
		U = aC
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bN) < 7 {
		S = aA
		U = aC
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int64)(unsafe.Add(a, uint32(h+bO)+48))
	if J == 0 {
		S = aA
		U = aC
		goto d
	}
	if uint64(J) <= 18444492273895866367 {
		goto o
	}
	if J&4398046511104 == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i
	aS = b + 496
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+496))
	S = cn
	U = cw
d:
	if U != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto K
	}
o:
	bh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i
	cx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn8999(m, b+448, b+184, b+168, b+152)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aj = k
	an = n
	ak = q
	ao = s
	af = o
	ag = e
	ah = h
	R = i
	goto g
s:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+656)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
		aE = b + 544
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		ck = *(*float64)(unsafe.Add(a, uint32(b)+544))
		f = ck
		goto b
	}
	bb = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bb
	f = bb
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
	if base.F64_lt(f, float64(0)) != 0 {
		goto L
	}
	aF = 2147483647
M:
	if base.F64_ne(f, f) != 0 {
		goto N
	}
	ar = aF
O:
	x = ar
	aG = ar
	goto t
L:
	aF = -2147483648
	goto M
N:
	ar = 0
	goto O
e:
	y = float64(0)
	B = 0
	aa = Z
	goto f
v:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+656)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
		aH = b + 528
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		bC = *(*int32)(unsafe.Add(a, uint32(c)))
		cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cl = *(*float64)(unsafe.Add(a, uint32(b)+528))
		y = cl
		B = cu
		aa = bC
		goto f
	}
	y = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	B = int64(uint64(A)>>43) & 255
	aa = Z
	goto f
w:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+640)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+684)) = g
		aI = b + 512
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		cv = *(*int64)(unsafe.Add(a, uint32(b)+520))
		cm = *(*float64)(unsafe.Add(a, uint32(b)+512))
		t = cm
		v = cv
		goto c
	}
	t = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	v = int64(uint64(C)>>43) & 255
	goto c
l:
	bL = *(*int32)(unsafe.Add(a, _consts[55]))
	aP = bL + aO*164 + -164
	aQ = b + 268
	if aQ == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	k = t
	n = v
	q = y
	s = B
	o = x
	e = c
	h = d
	i = g
	aR = 0
	goto h
B:
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
	aO = bK
	goto l
z:
	P = at << 1
	goto A
P:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if base.I32_wrap_i64(n) != 0 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		ai = k
		al = n
		T = q
		V = s
		ab = o
		ac = e
		ad = h
		ae = i
		goto n
	}
Q:
	bQ = 0
	aT = *(*int32)(unsafe.Add(a, _consts[53]))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = aU
	bR = *(*int32)(unsafe.Add(a, _consts[54]))
	if aT < bR {
		aY = aU
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i
	bS = 0
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	if aV <= au {
		aW = au
		goto R
	}
	av = au
S:
	if av != 0 {
		goto T
	}
	Q = 8
U:
	if Q < aV {
		av = Q
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = Q
	aW = Q
R:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[55]))
	aX = Fn8674(m, bU, aW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = aX
	if aX != 0 {
		goto V
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	S = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	U = int64(uint64(J)>>43) & 255
	goto d
p:
	bW = *(*int32)(unsafe.Add(a, _consts[55]))
	aZ = bW + aY*164 + -164
	a0 = b + 268
	if a0 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	H = k
	L = n
	I = q
	N = s
	D = o
	E = e
	F = h
	G = i
	a1 = 0
	goto i
V:
	bV = *(*int32)(unsafe.Add(a, _consts[53]))
	aY = bV
	goto p
T:
	Q = av << 1
	goto U
W:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a6 = int32(cL)
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = b + 268
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if a9 == 0 {
		goto q
	}
	if a8 == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cd == a8 {
		goto X
	}
	ax = 0
Y:
	if ax != 0 {
		ce = *(*int32)(unsafe.Add(a, uint32(b)+684))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+680))
		cg = *(*int32)(unsafe.Add(a, uint32(b)+676))
		ch = *(*int32)(unsafe.Add(a, uint32(b)+672))
		cM = *(*int64)(unsafe.Add(a, uint32(b)+664))
		co = *(*float64)(unsafe.Add(a, uint32(b)+656))
		cN = *(*int64)(unsafe.Add(a, uint32(b)+648))
		cp = *(*float64)(unsafe.Add(a, uint32(b)+640))
		aD = ax
		j = cp
		l = cN
		p = co
		r = cM
		w = ch
		W = cg
		X = cf
		Y = ce
		aq = a7
		goto r
	}
	Fn66(m, aw, a7)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ax = a9
	goto Y
}
func Fn9187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, aa, J, f, aW, aX, aY, aZ, ab, ac, ad, ae, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi int64
	var af, bj, bk, bl, w, bm, bn, bo, bp, bq, ag, br, bs, bt, bu, ah int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, ai, bE, bF, bG, l, aj, bH int64
	var bI, bJ, ak, bK, bL, bM, al, bN, bO, bP, am, bQ, bR, bS, bT, an int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, K, b3, b4, b5 int64
	var b6, b, b7, L, b8, b9, ca, cb, g, r, cc, N, ao, ap, cd, aq int32
	var x, ce, y, z, ar, s, as, at, t, O, cf, P, Q, cg, au, av int32
	var ch, aw, o, R, ci, cj, ck, ax, cl, cm, ay, az, cn, aA, A, aB int32
	var aC, aD, co, aE, B, cp, C, D, aF, u, aG, aH, v, S, cq, T int32
	var U, cr, aI, aJ, cs, ct, cu, cv, cw, cx, cy, aK, cz, V, p, h int32
	var cA, cB, cC, aL, q, cD, cE, cF, aM, cG, cH, cI, cJ, cK, aN, W int32
	var cL, E, c, cM, cN, F, cO, G, i, cP, aO, cQ, H, cR, I, j float64
	var X, Y, aP, aQ, aR, aS, cS, n, cT, Z, aT, aU, aV, e float64
	d = 0
	b6 = m.G0
	b = b6 - 784
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 != 0 {
		goto G
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3))) = aa
G:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto p
	}
	if J != 7 {
		goto H
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto p
	}
H:
	L = base.I32_wrap_i64(J)
	if uint32(L+-1) < 2 {
		goto q
	}
	if L == 195 {
		goto q
	}
	if L != 67 {
		goto I
	}
q:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	Fn8968(m, b+576, b+496, b+480, b+464)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
J:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	Fn9188(m, b+752, b+448)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ca != 6 {
		goto K
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	if ad == 72 {
		goto L
	}
	if base.F64_gt(E, float64(0)) == 0 {
		e = float64(1)
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	r = base.I32_wrap_i64(ad)
	c = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	Fn9189(m, b+752, b+432, b+416)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(cM, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	if 80 < r {
		goto N
	}
	if r == 67 {
		goto r
	}
	if base.B2i32(r == 72) == 0 {
		goto s
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	o = base.I32_trunc_sat_f64_u(c)
O:
	if 2147483646 < uint32(o) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto u
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+720))
	R = g + base.I32_trunc_sat_f64_u(cP)
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ci) <= uint32(o) {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cj) <= uint32(o) {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+ck+o<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
g:
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
Q:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
h:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	Fn9933(m, b+656, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ai+-1) {
		goto R
	}
	Y = float64(0)
	aP = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(aP, Y)|base.F64_lt(aP, Y) == 1 {
		goto e
	}
	e = Y
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 784
	return
L:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cS = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aK = base.I32_trunc_sat_f64_u(cS)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aK)
	if base.F64_gt(E, float64(0)) == 0 {
		goto v
	}
	cz = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	p = V + aK
	h = cz
	n = float64(0)
S:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cA) <= uint32(h) {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cB) <= uint32(h) {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bG = *(*int64)(unsafe.Add(a, uint32(V+cC+h<<3)))
	if bG == 0 {
		goto i
	}
	if -1 < h {
		q = h
		goto T
	}
	if base.F64_gt(n, float64(0)) != 0 {
		goto U
	}
	aL = 0
V:
	q = aL
T:
	if 2147483646 < uint32(q) {
		goto w
	}
	if base.F64_ne(n, base.F64_convert_i32_u(q)) != 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cD) <= uint32(q) {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cE) <= uint32(q) {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(V+cF+q<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = l
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
X:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = n
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	Fn9933(m, b+752, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	if 1 < uint64(K+-1) {
		goto Z
	}
	Z = float64(0)
	aT = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(aT, Z)|base.F64_lt(aT, Z) == 1 {
		goto l
	}
	e = Z
	goto b
p:
	Fn10017(m, 42, 4816)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	goto J
a:
	return
K:
	Fn10017(m, 42, 51560)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = float64(1)
	aS = base.F64_add(c, aR)
	if base.F64_lt(aS, E) != 0 {
		c = aS
		goto M
	}
	e = aR
	goto b
f:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	goto g
s:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	Fn9290(m, b+608, b+304, b+288)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto h
aa:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto x
	}
	A = base.I32_trunc_sat_f64_u(c)
ab:
	af = 0
	aO = float64(0)
	if base.F64_ne(c, base.F64_convert_i32_u(A)) != 0 {
		w = af
		X = aO
		goto y
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aB = g + base.I32_trunc_sat_f64_u(cQ)
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != -1 {
		aJ = aC
		goto ac
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	aD = b + 400
	H = float64(0)
	co = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*float64)(unsafe.Add(a, uint32(aD)))
	B = aE + base.I32_trunc_sat_f64_u(cR)
	cp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(aE+(cp-C)+-4)))
	if D < co {
		j = H
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < aF {
		U = aF
		goto z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	u = base.I32_wrap_i64(bl)
	if 83 <= u {
		goto ad
	}
	v = 1
m:
	S = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < S {
		goto ae
	}
	if D < C {
		j = H
		goto c
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(v)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto A
	}
	T = base.I32_trunc_sat_f64_s(I)
af:
	if T < 0 {
		j = H
		goto c
	}
	U = T
z:
	j = base.F64_convert_i32_u(U)
c:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aI = base.I32_trunc_sat_f64_s(j)
ag:
	aJ = aI
ac:
	if uint32(aJ) <= uint32(A) {
		w = af
		X = aO
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g+cs+A)+4)))
	w = 1
	X = base.F64_convert_i32_u(ct)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	goto h
n:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	goto h
ah:
	if a5 != 195 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(c, base.F64_convert_i32_u(N))))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(cm<<3 + 704)
	goto n
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aj
	}
	aw = 0
ak:
	o = aw
	goto O
r:
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+720))
	N = base.I32_trunc_sat_f64_u(cN)
	ao = *(*int32)(unsafe.Add(a, uint32(g+N)))
	if ao != -1 {
		av = ao
		goto al
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
	ap = b + 384
	F = float64(0)
	cd = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*float64)(unsafe.Add(a, uint32(ap)))
	x = aq + base.I32_trunc_sat_f64_u(cO)
	ce = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = *(*int32)(unsafe.Add(a, uint32(aq+(ce-y)+-4)))
	if z < cd {
		i = F
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < ar {
		Q = ar
		goto C
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	s = base.I32_wrap_i64(a8)
	if 83 <= s {
		goto am
	}
	t = 1
o:
	O = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < O {
		goto an
	}
	if z < y {
		i = F
		goto d
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(t)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto D
	}
	P = base.I32_trunc_sat_f64_s(G)
ao:
	if P < 0 {
		i = F
		goto d
	}
	Q = P
C:
	i = base.F64_convert_i32_u(Q)
d:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto E
	}
	au = base.I32_trunc_sat_f64_s(i)
ap:
	av = au
al:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	if base.F64_ge(c, base.F64_convert_i32_s(av)) != 0 {
		goto F
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		goto ah
	}
F:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	Fn9290(m, b+752, b+368, b+352)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto n
N:
	if r == 81 {
		goto aa
	}
	if base.B2i32(r == 195) == 0 {
		goto s
	}
	goto r
am:
	if !(85 <= uint32(s)) {
		t = 2
		goto o
	}
	if !(87 <= uint32(s)) {
		t = 4
		goto o
	}
	if s == 90 {
		goto aq
	}
	as = 8
ar:
	if s == 89 {
		goto as
	}
	at = as
at:
	t = at
	goto o
aq:
	as = 4
	goto ar
as:
	at = 2
	goto at
D:
	cf = Fn10005(m, G)
	a = m.M
	P = cf
	goto ao
an:
	if O*t+y <= z {
		Q = O
		goto C
	}
	i = F
	goto d
E:
	cg = Fn10005(m, i)
	a = m.M
	au = cg
	goto ap
aj:
	aw = -1
	goto ak
u:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	Fn9290(m, b+592, b+336, b+320)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto Q
P:
	if k&4398046511104 != 0 {
		ax = b + 752
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
ai:
	ay = Fn10049(m, cb, 67)
	a = m.M
	az = g + ay
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(N))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ay)
	goto n
x:
	if base.F64_gt(c, float64(0)) != 0 {
		goto au
	}
	aA = 0
av:
	A = aA
	goto ab
au:
	aA = -1
	goto av
ad:
	if !(85 <= uint32(u)) {
		v = 2
		goto m
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto m
	}
	if u == 90 {
		goto aw
	}
	aG = 8
ax:
	if u == 89 {
		goto ay
	}
	aH = aG
az:
	v = aH
	goto m
aw:
	aG = 4
	goto ax
ay:
	aH = 2
	goto az
A:
	cq = Fn10005(m, I)
	a = m.M
	T = cq
	goto af
ae:
	if S*v+C <= D {
		U = S
		goto z
	}
	j = H
	goto c
B:
	cr = Fn10005(m, j)
	a = m.M
	aI = cr
	goto ag
R:
	aQ = float64(0)
	if ai == 0 {
		e = aQ
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	cw = Fn10003(m, b+192)
	a = m.M
	if cw == 0 {
		e = aQ
		goto b
	}
	goto e
v:
	e = float64(1)
	goto b
l:
	aN = h + 1
	if aN < h {
		goto aA
	}
	W = aN
aB:
	aV = base.F64_convert_i32_s(W)
	if base.F64_gt(E, aV) != 0 {
		h = W
		n = aV
		goto S
	}
	goto v
j:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	goto k
i:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = n
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	bM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	Fn9189(m, b+752, b+144, b+128)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(cT, float64(0)) != 0 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = n
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	bP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	Fn9290(m, b+688, b+112, b+96)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto Y
U:
	aL = -1
	goto V
w:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	Fn9290(m, b+672, b+176, b+160)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto X
W:
	if l&4398046511104 != 0 {
		aM = b + 752
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
Z:
	aU = float64(0)
	if K == 0 {
		e = aU
		goto b
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	cK = Fn10003(m, b)
	a = m.M
	if cK == 0 {
		e = aU
		goto b
	}
	goto l
aA:
	W = 2147483647
	goto aB
}
