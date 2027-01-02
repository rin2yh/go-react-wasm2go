package p223

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p222"
	"unsafe"
)

func Fn142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, Y, Z, aa, e, p, f, g, ab, d, q, ac, ad, ae, af int32
	var ag, ah, r, ai, h, aj, i, l, ak, s, t, u, al, v, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, w, j int32
	var k, x, aC, aD, aE, aF, aG int32
	var c, n, aH, aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ, aR, aS, z int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, A, B, a1, a2, a3, a4, a5, a6 int64
	var C, D, o, a7, a8, a9, E, ba, bb, bc, bd, be, bf, F, G, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, H, I, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, J int64
	var K, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, L, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, N, O, cj, ck, cl, cm, cn, co, cp, cq, P int64
	var Q int64
	var R, S, cr, cs, T, U, ct, cu, cv, cw, V, W float64
	X = m.G0
	b = X - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+960)) < 131073 {
		goto c
	}
	Fn8678(m, b+960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	if 1 < uint64(n+-1) {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto b
	}
d:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = e + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	cr = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	f = b + 784
	g = b + 696
	ab = m.G0
	d = ab - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 6 {
		goto l
	}
	if q != 33 {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn8721(m, d+32, d+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn8779(m, f, d)
	a = m.M
e:
	m.G0 = d + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(z+-1) {
		goto n
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+784))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	goto d
k:
	if n == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	aa = Fn10003(m, b+712)
	a = m.M
	if aa != 0 {
		goto d
	}
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*float64)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(cs))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ae)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, b+896, 2)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	Fn10157(m, b+880, b+664, 376, 4358832)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	Fn9306(m, b+768, b+648, b+632)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = -2251799813685248
	A = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	r = 0
	Fn9895(m, b+928, b+616, b+600, b+584, r, b+760)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 7 {
		goto o
	}
	h = 0
p:
	if h == 0 {
		i = r
		goto q
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aj
q:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	s = e + ak
	t = l & 65535
	u = t << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	cu = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cu
r:
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	o = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+928))
	v = base.I32_trunc_sat_f64_u(cv)
	am = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if an != 7 {
		goto t
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto u
	}
t:
	if base.B2i32(o == 0)|base.B2i32(o == 7)&base.B2i32(v == 0) != 0 {
		goto v
	}
	if a7 != 6 {
		goto w
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	Fn8778(m, b+744, b+440)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if 1 < uint64(E+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+744))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto i
	}
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	Fn10157(m, b+768, b+296, 3152, 4359120)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	Fn9876(m, b+768, b+280, b+264, b+248, b+232)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
y:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
z:
	if o&4294967295 != 72 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+v)+12))
	if az == 0 {
		goto B
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn10157(m, b+848, b+152, 111680, 4359192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	Fn9870(m, b+768, b+136, b+120, b+104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
C:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cg
D:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	Fn10157(m, b+768, b+40, 487968, 4359264)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = P
	goto s
n:
	if z == 0 {
		goto g
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	af = Fn10003(m, b+680)
	a = m.M
	if af == 0 {
		goto g
	}
	goto f
o:
	h = base.I32_trunc_sat_f64_u(ct)
	goto p
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	Fn9162(m, b+768, b+568, 151160, 4358904)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
v:
	Fn10017(m, 42, 97192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto E
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
F:
	m.G0 = b + 3008
	return
w:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	Fn10157(m, b+816, b+552, 96720, 6245664)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	Fn10157(m, b+800, b+536, 3152, 6245736)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	Fn9933(m, b+944, b+520, b+504, b+488, b+472, b+456)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
i:
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn10157(m, b+768, b+408, 96720, 4358976)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	Fn10157(m, b+832, b+392, 3152, 4359048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn9933(m, b+912, b+376, b+360, b+344, b+328, b+312)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto y
x:
	if E == 0 {
		goto j
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	ao = Fn10003(m, b+424)
	a = m.M
	if ao == 0 {
		goto j
	}
	goto i
E:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto F
A:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	Fn10157(m, b+768, b+216, 111680, 6245808)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	Fn9870(m, b+768, b+200, b+184, b+168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = co
	goto D
B:
	w = 72
	j = Fn10049(m, am, w)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn10109(m, j, x, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(j)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	Fn9301(m, b+768, b+w, b+56)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
	goto C
}
func Fn201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, r, q, d, g, an, ao, s, ap, aq, t, k, ar int32
	var u, as, at, v, h, au, av, w, aw, ax, x, l, ay, y, az, aA int32
	var z, i, aB, aC, A, aD, aE, B, n, aF, C, aG, aH, D, j, aI int32
	var aJ, E, aK, aL, F, o, aM, G, aN, aO, H, f, I, aP, aQ, p int32
	var aR, aS, aT, aU, J, c, aV, K, aW, aX, L, aY, aZ, a0, a1 int32
	var e, N, a2, a3, a4, a5, O, a6, a7, a8, a9, P, Q, ba, bb, bc int64
	var bd, R, be, bf, bg, bh, S, bi, bj, bk, bl, T, bm, bn, bo, bp int64
	var U, bq, br, bs, bt, V, bu, bv, bw, bx, W, by, bz, bA, X, bB int64
	var bC, Y, Z, bD, bE, bF, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, bG, bH float64
	ak = m.G0
	b = ak - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	r = 3
	q = Fn10114(m, l1, r)
	a = m.M
	Fn9120(m, b+624, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+624))
	g = d + base.I32_trunc_sat_f64_u(ab)
	an = 67
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(an)
	ao = 17219
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695233577695051776
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695233715134005248
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4695233921292435456
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if s != 0 {
		goto c
	}
	ap = Fn10115(m, 813384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ap)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	Fn9394(m, b+464, b+304, 2524056, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = 2
	Fn9120(m, b+608, t)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a5)
	ar = 67
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695234471048249344
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = ab
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if u != 0 {
		goto e
	}
	as = Fn10115(m, 813440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(as)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn9394(m, b+464, b+272, 2524128, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	v = 3
	Fn9120(m, b+592, v)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = d + base.I32_trunc_sat_f64_u(ad)
	au = 67
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(au)
	av = 17219
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(av)
	P = 4694814320167485440
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4695234883365109760
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = P
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if w != 0 {
		goto g
	}
	aw = Fn10115(m, 813488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aw)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	Fn9394(m, b+464, b+240, 2524200, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	x = 2
	Fn9120(m, b+576, x)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = d + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bd)
	ay = 67
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695234471048249344
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ad
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if y != 0 {
		goto i
	}
	az = Fn10115(m, 813528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(az)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	Fn9394(m, b+464, b+208, 2524272, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	z = 3
	Fn9120(m, b+560, z)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+560))
	i = d + base.I32_trunc_sat_f64_u(af)
	aB = 67
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aB)
	aC = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694812464741613568
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695235639279353856
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4695235845437784064
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if A != 0 {
		goto k
	}
	aD = Fn10115(m, 813608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aD)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn9394(m, b+464, b+176, 2524344, b+160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
l:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	B = 2
	Fn9120(m, b+544, B)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = d + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bl)
	aF = 67
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4695234471048249344
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = af
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if C != 0 {
		goto m
	}
	aG = Fn10115(m, 813648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aG)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	Fn9394(m, b+464, b+144, 2524416, b+128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
n:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	D = 3
	Fn9120(m, b+528, D)
	a = m.M
	ah = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = d + base.I32_trunc_sat_f64_u(ah)
	aI = 67
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aI)
	aJ = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694812464741613568
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695235639279353856
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4695235845437784064
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if E != 0 {
		goto o
	}
	aK = Fn10115(m, 813680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aK)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	Fn9394(m, b+464, b+112, 2524488, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
p:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	F = 2
	Fn9120(m, b+512, F)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+512))
	o = d + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bt)
	aM = 67
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 4695234471048249344
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ah
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if G != 0 {
		goto q
	}
	aN = Fn10115(m, 813720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aN)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn9394(m, b+464, b+80, 2524560, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	H = 4
	Fn9120(m, b+496, H)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ac
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ag
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ai
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if I != 0 {
		goto s
	}
	aP = Fn10115(m, 813752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(aP)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	Fn9394(m, b+464, b+48, 2524632, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
t:
	p = d + q
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = aj
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto u
	}
	Fn10056(m, q)
	a = m.M
u:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = Fn10113(m, aS+6640, aR)
	a = m.M
	aU = 6
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = base.F64_convert_i32_u(aT)
	Fn10056(m, q)
	a = m.M
	J = 28
	Fn9120(m, b+464, J)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	bG = *(*float64)(unsafe.Add(a, uint32(b)+624))
	c = d + base.I32_trunc_sat_f64_u(bG)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695238113180516352
	Y = 4695237975741562880
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695238388058423296
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432116925
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	aV = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695238525497376768
	K = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694816862788124672
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695238869094760448
	aW = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695239075253190656
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695239418850574336
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695239625009004544
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695239831167434752
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695240106045341696
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695240380923248640
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695240861959585792
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695241342995922944
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695241617873829888
	aX = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(aX)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = Y
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(J)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if L != 0 {
		goto v
	}
	aY = Fn10115(m, 814288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aY)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	Fn9394(m, b+464, b+16, 2524704, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
w:
	bH = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(p)+48)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = bH
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto x
	}
	Fn10056(m, q)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	a1 = Fn10113(m, a0+6641, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a1)
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(y)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(A)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(C)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(E)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(G)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(I)
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(L)
	goto w
}
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, al, t, am, C, an, ao, ap, aq, D, u, E, p int32
	var q, F, ar, as, at, au, av, G, f, H, v, aw, ax, ay, I, az int32
	var aA, aB, aC, aD, J, K, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM int32
	var c, L, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, l, aZ int64
	var a0, a1, x, a2, a3, a4, a5, g, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, N, y, bj, O, bk, bl, P, n, bm, bn, bo int64
	var bp, z, bq, br, bs, bt, Q, bu, bv, bw, bx, by, R, h, S, bz int64
	var bA, bB, T, bC, bD, bE, U, V, r, bF, bG, i, W, X, Y, bH int64
	var bI, bJ, bK, Z, bL, bM, bN, bO, bP, bQ int64
	var aa, ab, bR, ac, ad, d, o, bS, bT, A, bU, bV, bW, s, ae, af float64
	var B, ag, bX, bY, j, k, bZ, e, ah float64
	_ = ar
	ai = m.G0
	b = ai - 2880
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+816)) < 131073 {
		goto i
	}
	Fn8678(m, b+816)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(L+-1) {
		goto r
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto d
	}
s:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	Fn8719(m, b+2864, b+464)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.F64_eq(bR, float64(0)) != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	p = ap
	q = aq
u:
	F = q + l1
	ac = base.F64_convert_i32_u(l1)
	ar = base.B2i32(p != 72)
	ad = float64(0)
	d = ad
	l = 0
	o = ad
v:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d
	if p != 72 {
		goto w
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(bS))))
	x = 1
	A = base.F64_convert_i32_u(as)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = x
	if x != 1 {
		goto y
	}
	if base.F64_lt(d, A) != 0 {
		goto j
	}
z:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bO
	Fn10004(m, l0, b+384, b+368)
	a = m.M
e:
	m.G0 = b + 2880
	return
a:
	return
d:
	t = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am+C))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(C)
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == t {
		goto B
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto e
r:
	if L == 0 {
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	al = Fn10003(m, b+480)
	a = m.M
	if al != 0 {
		goto s
	}
	goto d
B:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto e
t:
	D = 0
	u = Fn10106(m, D, 2)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	Fn10109(m, u, D, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(u)
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u+E))) = 1
	p = 72
	q = E
	goto u
w:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	Fn9872(m, b+2864, b+432)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	x = a1
	A = bT
	goto x
j:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d
	if p != 72 {
		goto C
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = base.I32_trunc_sat_f64_u(bU)
	v = q + H
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aw) <= uint32(f) {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ax) <= uint32(f) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+ay+f<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bj
	if base.I32_wrap_i64(y) != 0 {
		P = y
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(H)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	Fn9424(m, b+752, b+256, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	P = bl
F:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	n = P
	s = bW
G:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	if 1 < uint64(n+-1) {
		goto H
	}
	ae = float64(0)
	if base.F64_gt(s, ae)|base.F64_lt(s, ae) == 1 {
		goto m
	}
	h = l
	j = o
	k = float64(455896)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = k
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	aI = Fn10003(m, b+144)
	a = m.M
	if aI == 0 {
		Z = h
		ah = j
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	Fn8719(m, b+2864, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.F64_eq(bZ, float64(0)) != 0 {
		goto I
	}
	e = float64(128576)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = e
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bE
	U = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4691578045130080256
	bF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4691578732324847616
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4691578320007987200
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	Fn10143(m, b+736, 7, b+560)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	Y = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn9118(m, b+544, b+96, b+80, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	Fn10015(m, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	au = Fn10149(m, b+416, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != -1 {
		goto z
	}
	goto j
f:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = N
	goto g
h:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	n = bi
	s = bV
	goto G
C:
	if p&-129 != 67 {
		goto J
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	Fn9060(m, b+2864, b+320, b+304)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	G = 0
L:
	f = G
	goto D
K:
	G = -1
	goto L
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn9878(m, b+2864, b+288, b+272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
E:
	if g&4398046511104 != 0 {
		I = b + 2864
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
J:
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	Fn9878(m, b+2864, b+352, b+336)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
n:
	d = base.F64_add(d, float64(1))
	l = Z
	o = ah
	goto v
m:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	J = base.I32_wrap_i64(n)
	K = base.B2i32(uint32(J&-5) < 3) | base.B2i32(J&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(K)
	if K == 0 {
		goto M
	}
	h = l
	j = o
	k = float64(455920)
	goto c
H:
	af = float64(455896)
	if n == 0 {
		h = l
		j = o
		k = af
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	aD = Fn10003(m, b+240)
	a = m.M
	if aD == 0 {
		h = l
		j = o
		k = af
		goto c
	}
	goto m
M:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	Fn10157(m, b+2864, b+224, 97528, 4071552)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = B
	if 1 < uint64(z+-1) {
		goto N
	}
	ag = float64(0)
	if base.F64_gt(B, ag)|base.F64_lt(B, ag) == 1 {
		goto o
	}
p:
	h = l
	j = o
	k = float64(455952)
	goto c
o:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bt
	bX = *(*float64)(unsafe.Add(a, uint32(F)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bX
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(F)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn10157(m, b+704, b+192, 6328, 4071624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn9164(m, b+2864, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 37
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.F64_ne(bY, float64(0)) != 0 {
		goto O
	}
	Z = R
	ah = ac
	goto n
N:
	if z == 0 {
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	aF = Fn10003(m, b+208)
	a = m.M
	if aF == 0 {
		goto p
	}
	goto o
O:
	h = R
	j = ac
	k = float64(455976)
	goto c
I:
	w = base.I32_wrap_i64(n)
	switch w {
	case 0:
		goto P
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto Q
	case 3:
		goto q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	default:
	}
	if w == 67 {
		goto U
	}
	if w != 195 {
		goto q
	}
U:
	e = float64(2856)
	goto b
Q:
	e = float64(96584)
	goto b
q:
	e = float64(111656)
	goto b
R:
	e = float64(96632)
	goto b
S:
	e = float64(96616)
	goto b
T:
	e = float64(96600)
	goto b
P:
	e = float64(536)
	goto b
A:
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto e
}
func Fn1056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, b, aB, aC, H, c, t, I, e, aD, f, u, aE, J, K, L int32
	var aF, aG, N, g, aH, h, v, aI, O, P, Q, aJ, aK, R, i, aL int32
	var j, w, aM, S, T, U, aN, aO, V, k, aP, l, x, aQ, W, X int32
	var Y, aR, aS, aT, aU, Z, n, aV, o, y, aW, aa, ab, ac, aX, aY int32
	var aZ, a0, a1, a2, a3, p, a4, q, z, a5, ad, ae, af, a6, a7, a8 int32
	var a9, ag, r, ba, s, A, bb, ah, ai, aj, bc, bd, be, bf, bg int32
	var d, ak, bh, bi, bj, bk, al, am, bl, bm, bn, bo, bp, bq, br, bs int64
	var B, C, an, ao, bt, bu, bv, bw, bx, by, ap, aq, bz, bA, bB, bC int64
	var bD, bE, bF, bG, ar, as, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, at, au, av, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, D, E, aw, ax, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, F, G, ay, az, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG float64
	aA = m.G0
	b = aA - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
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
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn10114(m, H, 1)
	a = m.M
	I = c + t
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(I)+8)) = cs
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto k
	}
	Fn10056(m, t)
	a = m.M
k:
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto l
	}
	e = 0
m:
	if e == 0 {
		f = H
		goto n
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aD
n:
	if f == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != f {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	J = c + aE
	K = u & 65535
	L = K << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	cu = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cu
o:
	al = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	Fn9881(m, b+704, b+496, b+480)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bo
	N = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto p
	}
	g = N
q:
	if g == 0 {
		h = N
		goto r
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aH
r:
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(v)>>16) != h {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	O = c + aI
	P = v & 65535
	Q = P << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	cw = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cw
s:
	B = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	an = 4637863191261478912
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	Fn9870(m, b+576, b+448, b+432, b+416)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv == 7 {
		goto t
	}
	i = R
u:
	if i == 0 {
		j = R
		goto v
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aL
v:
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(w)>>16) != j {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	S = c + aM
	T = w & 65535
	U = T << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	cy = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cy
w:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	Fn9881(m, b+640, b+384, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	V = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD == 7 {
		goto x
	}
	k = V
y:
	if k == 0 {
		l = V
		goto z
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aP
z:
	if l == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(x)>>16) != l {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	W = c + aQ
	X = x & 65535
	Y = X << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	cA = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cA
A:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	Fn9881(m, b+656, b+336, b+320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aT == 0 {
		goto B
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	Fn9166(m, b+624, b+304, 368, b+288, 3521616, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bO
	Z = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto C
	}
	n = Z
D:
	if n == 0 {
		o = Z
		goto E
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aV
E:
	if o == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(y)>>16) != o {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aa = c + aW
	ab = y & 65535
	ac = ab << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	cC = *(*float64)(unsafe.Add(a, uint32(aa+ac+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cC
F:
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	a0 = Fn10113(m, aZ+2269, t)
	a = m.M
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	bT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(a0)
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	bX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	Fn9870(m, b+592, b+256, b+240, b+224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if a2 == 0 {
		goto G
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	Fn9166(m, b+576, b+208, 177168, b+192, 3521832, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 7 {
		goto H
	}
	p = 0
I:
	if p == 0 {
		q = aY
		goto J
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a4
J:
	if q == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[21])))
	if int32(uint32(z)>>16) != q {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + a5
	ae = z & 65535
	af = ae << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	cE = *(*float64)(unsafe.Add(a, uint32(ad+af+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cE
K:
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = E
	aw = 4682320844418973696
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn9876(m, b+608, b+160, b+144, b+128, b+112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if a8 == 0 {
		goto L
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	Fn9166(m, b+576, b+96, 172984, b+80, 3521976, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	ag = 0
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ck == 7 {
		goto M
	}
	r = ag
N:
	if r == 0 {
		s = ag
		goto O
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ba
O:
	if s == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[22])))
	if int32(uint32(A)>>16) != s {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ah = c + bb
	ai = A & 65535
	aj = ai << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cl
	cG = *(*float64)(unsafe.Add(a, uint32(ah+aj+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cG
j:
	F = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	ay = 4682228485442240512
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		m.G0 = b + 2768
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(ct)
	goto m
c:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	Fn9162(m, b+576, b+512, 244960, 3521328)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(cv)
	goto q
d:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	Fn9162(m, b+576, b+464, 267928, 3521400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(cx)
	goto u
e:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	Fn9162(m, b+576, b+400, 244960, 3521472)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(cz)
	goto y
f:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	Fn9162(m, b+576, b+352, 305848, 3521544)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto A
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = base.I32_trunc_sat_f64_u(cB)
	goto D
g:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	Fn9162(m, b+576, b+272, 305048, 3521688)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto F
H:
	p = base.I32_trunc_sat_f64_u(cD)
	goto I
h:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	Fn9162(m, b+576, b+176, 245008, 3521904)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto K
M:
	r = base.I32_trunc_sat_f64_u(cF)
	goto N
i:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	Fn9162(m, b+576, b+64, 245008, 3522048)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var Z, a, aa, ab, t, d, e, ac, f, n, ad, u, v, w, ae, x int32
	var g, af, h, o, ag, y, z, A, ah, ai, aj, ak, al, p, am, an int32
	var ao, B, q, ap, aq, ar, as, at, au, i, av, aw, ax, ay, r, az int32
	var aA, aB, s, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var c, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, C, aW, aX, aY, D int64
	var E, aZ, a0, F, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, j, G, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, H, I, k, bA, bB, bC, bD int64
	var bE, J, K, L, N, bF, bG, bH, bI, bJ, O, P, bK, bL, bM, bN int64
	var bO, bP, l, Q, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, R int64
	var S, T, U, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, V, cc, cd, W, X, Y, ce float64
	Z = m.G0
	a = Z - 3072
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aa-(a+1024)) < 131073 {
		goto b
	}
	Fn8678(m, a+1024)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	c = 0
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
	t = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	b5 = *(*float64)(unsafe.Add(b, uint32(l2)))
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aM == 7 {
		goto h
	}
	e = t
i:
	if e == 0 {
		f = t
		goto j
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(d+e)+6)))
	f = ac
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d+e)+12))
	u = d + ad
	v = n & 65535
	w = v << 3
	aN = int64(*(*uint8)(unsafe.Add(b, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aN
	b6 = *(*float64)(unsafe.Add(b, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = b6
k:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aR
	x = 0
	b7 = *(*float64)(unsafe.Add(b, uint32(l2)))
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aS == 7 {
		goto l
	}
	g = x
m:
	if g == 0 {
		h = x
		goto n
	}
	af = int32(*(*uint16)(unsafe.Add(b, uint32(d+g)+6)))
	h = af
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d+g)+12))
	y = d + ag
	z = o & 65535
	A = z << 3
	aT = int64(*(*uint8)(unsafe.Add(b, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aT
	b8 = *(*float64)(unsafe.Add(b, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = b8
o:
	C = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = C
	aW = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aW
	if base.I32_wrap_i64(C) != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+976))
	ai = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(b9))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(ai)
	p = a + 960
e:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 1
	ca = *(*float64)(unsafe.Add(b, uint32(p)))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_add(ca, float64(-1))
q:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a6
	Fn9878(m, a+1008, a+576, a+560)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a8
	Fn10157(m, a+992, a+544, 97528, 4246008)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ba
	ao = Fn10129(m, a+528, 102696, 19)
	b = m.M
	if ao == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bc
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(l1)
	B = d + l1
	bd = int64(*(*uint8)(unsafe.Add(b, uint32(B)+64)))
	cb = *(*float64)(unsafe.Add(b, uint32(B)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bd
	q = Fn10106(m, 0, 2)
	b = m.M
	be = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bf
	Fn10157(m, a+912, a+512, 133880, 4246080)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bh
	Fn10112(m, q, 0, a+496)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+q))) = 1
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = j
	G = 72
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(q)
	bi = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	bk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bl = *(*int64)(unsafe.Add(b, uint32(l3)))
	bm = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bk
	Fn9876(m, a+880, a+480, a+464, a+448, a+432)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(a)+984))
	if ar == 0 {
		goto s
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bq
	Fn9166(m, a+864, a+416, 133880, a+400, 4246152, 1)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b4
	m.G0 = a + 3072
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(b5)
	goto i
c:
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aP
	Fn9162(m, a+800, a+672, 469752, 4245864)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(b7)
	goto m
d:
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	Fn9162(m, a+800, a+656, 469752, 4245936)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto o
p:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aY
	Fn9872(m, a+960, a+640)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if base.I32_wrap_i64(D) != 4 {
		goto t
	}
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = E
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	F = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = E
	Fn9070(m, a+944, 1, a+608, a+592)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
t:
	if D == 1 {
		p = a + 960
		goto e
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a2
	Fn9067(m, a+800, a+624)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = a + 800
	goto e
u:
	Fn10017(m, 42, 96824)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	br = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bs
	Fn10157(m, a+976, a+384, 97528, 4246224)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bu
	au = Fn10129(m, a+368, 99680, 19)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	V = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = V
	i = d + l1
	bv = int64(*(*uint8)(unsafe.Add(b, uint32(i)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bv
	cc = *(*float64)(unsafe.Add(b, uint32(i)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = cc
	if au == 0 {
		goto v
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bx
	Fn10157(m, a+928, a+352, 143416, 4246296)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if aw != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cd = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ax = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cd))))
	W = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = W
	Y = W
x:
	r = base.F64_eq(Y, float64(1))
g:
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(r)
	I = 2
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = k
	bA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = I
	bC = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bC
	Fn9870(m, a+800, a+320, a+304, a+288)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bE
	Fn10157(m, a+800, a+272, 143416, 4246368)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = K
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = L
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	Fn9878(m, a+800, a+256, a+240)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = V
	bH = int64(*(*uint8)(unsafe.Add(b, uint32(i)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bH
	ce = *(*float64)(unsafe.Add(b, uint32(i)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = ce
	s = Fn10106(m, 0, 2)
	b = m.M
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bJ
	Fn10157(m, a+880, a+224, 143416, 4246440)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = O
	bK = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bL
	Fn9878(m, a+864, a+208, a+192)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bN
	Fn10157(m, a+848, a+176, 127168, 4246512)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bP
	Fn10112(m, s, 0, a+160)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+s))) = 1
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = l
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(s)
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	bS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bT = *(*int64)(unsafe.Add(b, uint32(l3)))
	bU = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bS
	Fn9876(m, a+816, a+144, a+128, a+112, a+96)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if aG == 0 {
		goto u
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bY
	Fn9166(m, a+800, a+80, 127168, a+64, 4246584, 1)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
v:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b0
	Fn10157(m, a+928, a+48, 469960, 4246656)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = 4691817601225981952
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = U
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b2
	Fn9870(m, a+800, a+32, a+16, a)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
y:
	if base.I32_wrap_i64(H) != 1 {
		r = 0
		goto g
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(X) == 1)
	goto g
w:
	by = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bz
	Fn9872(m, a+912, a+336)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+912))
	H = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if H != 1 {
		goto y
	}
	Y = X
	goto x
}
func Fn2201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, ac, ad, ae, af, ag, j, ah, k, ai, aj int32
	var ak, al, am, an, ao, ap, aq, l, ar, n, as, at, au, av, o, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP int32
	var c, aQ, aR, aS, aT, p, aU, aV, aW, aX, q, aY, aZ, r, a0, a1 int64
	var a2, s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, u, bd, be int64
	var bf, bg, h, bh, bi, bj, v, w, x, bk, y, bl, bm, bn, z, g int64
	var bo, bp, bq, A, br, bs, bt, bu, B, C, bv, bw, bx, by, d, bz int64
	var bA, bB, bC, bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, D, E, e int64
	var F, bM, bN, bO, bP, bQ, G, H, I, f, J, K, L, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, N, O, b8, P, b9, Q, R, ca, S, cb, T, U, V, W float64
	_ = aB
	X = m.G0
	b = X - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+1104)) < 131073 {
		goto f
	}
	Fn8678(m, b+1104)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	c = 0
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
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	Fn10157(m, b+1088, b+688, 710344, 5603352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if ab != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(b7))))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(ad)
n:
	p = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(p+-1) {
		goto o
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto g
	}
b:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	Fn10157(m, b+960, b+544, 710344, 5603568)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a8
	if base.I32_wrap_i64(t) != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	an = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(b9))))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(an)
q:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(u+-1) {
		goto r
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	o = av + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[25]))))
	cb = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cb
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	Fn9870(m, b+896, b+400, b+384, b+368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(A+-1) {
		goto s
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto d
	}
i:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	m.G0 = b + 3152
	return
a:
	return
m:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aT
	Fn9872(m, b+1072, b+672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
j:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	Fn10157(m, b+960, b+192, 433376, 5604648)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if aN == 0 {
		goto t
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	Fn9166(m, b+960, b+176, 3152, b+160, 5604720, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto i
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aX
	Fn10157(m, b+1056, b+640, 710344, 5603424)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if q == 0 {
		goto l
	}
	if q != 7 {
		goto u
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto l
	}
u:
	j = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+k))) = j
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aZ
	Fn10157(m, b+1040, b+624, 710344, 5603496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = P
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	Fn9212(m, b+960, b+608, b+592)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = P
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	Fn9899(m, b+960, b+576, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	if p == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	af = Fn10003(m, b+656)
	a = m.M
	if af == 0 {
		goto b
	}
	goto g
p:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	Fn9872(m, b+960, b+528)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bc
	goto q
h:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	Fn10157(m, b+960, b+496, 710344, 5603640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	bh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bh
	if h == 0 {
		goto k
	}
	if h != 7 {
		goto v
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto k
	}
v:
	l = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar+n))) = l
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	Fn10157(m, b+960, b+480, 710344, 5603712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = S
	v = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	bk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bk
	Fn9212(m, b+960, b+464, b+448)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = S
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	Fn9899(m, b+960, b+432, b+416)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
r:
	if u == 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	ap = Fn10003(m, b+512)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto h
d:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	Fn10157(m, b+960, b+336, 3152, 5604360)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = B
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	Fn10157(m, b+960, b+320, 3152, 5604432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = by
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = Fn10113(m, aA+6285, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn2202(m, b+1024, b+304, l1, b+288, b+272, b+256, b+240)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn10157(m, b+960, b+224, 468040, 5604504)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	bH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bH
	if 1 < uint64(i+-1) {
		goto w
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto e
	}
	goto j
s:
	if A == 0 {
		goto d
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	ax = Fn10003(m, b+352)
	a = m.M
	if ax != 0 {
		goto i
	}
	goto d
e:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	Fn10157(m, b+960, b+144, 755752, 5604576)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = E
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn8818(m, b+960, b+128, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	bM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bM
	if F&4294967167 != 67 {
		goto x
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bO
y:
	G = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4694740927766331392
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	Fn10143(m, b+992, 3, b+768)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	L = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	bR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9118(m, b+752, b+64, b+48, b+32, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	Fn10015(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if i == 0 {
		goto e
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	aE = Fn10003(m, b+208)
	a = m.M
	if aE != 0 {
		goto j
	}
	goto e
x:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	Fn9072(m, b+960, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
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
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, Y, Z, aa, e, p, f, g, ab, d, q, ac, ad, ae, af int32
	var ag, ah, r, ai, h, aj, i, l, ak, s, t, u, al, v, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, w, j int32
	var k, x, aC, aD, aE, aF, aG int32
	var c, n, aH, aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ, aR, aS, z int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, A, B, a1, a2, a3, a4, a5, a6 int64
	var C, D, o, a7, a8, a9, E, ba, bb, bc, bd, be, bf, F, G, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, H, I, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, J int64
	var K, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, L, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, N, O, cj, ck, cl, cm, cn, co, cp, cq, P int64
	var Q int64
	var R, S, cr, cs, T, U, ct, cu, cv, cw, V, W float64
	X = m.G0
	b = X - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+960)) < 131073 {
		goto c
	}
	Fn8678(m, b+960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	if 1 < uint64(n+-1) {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto b
	}
d:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = e + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	cr = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aO
	f = b + 784
	g = b + 696
	ab = m.G0
	d = ab - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 6 {
		goto l
	}
	if q != 33 {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn8721(m, d+32, d+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn8779(m, f, d)
	a = m.M
e:
	m.G0 = d + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(z+-1) {
		goto n
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+784))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	goto d
k:
	if n == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	aa = Fn10003(m, b+712)
	a = m.M
	if aa != 0 {
		goto d
	}
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*float64)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(cs))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ae)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, b+896, 2)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	Fn10157(m, b+880, b+664, 376, 4358184)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	Fn9306(m, b+768, b+648, b+632)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = -2251799813685248
	A = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	r = 0
	Fn9895(m, b+928, b+616, b+600, b+584, r, b+760)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 7 {
		goto o
	}
	h = 0
p:
	if h == 0 {
		i = r
		goto q
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aj
q:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[27])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	s = e + ak
	t = l & 65535
	u = t << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	cu = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cu
r:
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	o = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+928))
	v = base.I32_trunc_sat_f64_u(cv)
	am = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if an != 7 {
		goto t
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto u
	}
t:
	if base.B2i32(o == 0)|base.B2i32(o == 7)&base.B2i32(v == 0) != 0 {
		goto v
	}
	if a7 != 6 {
		goto w
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	Fn8778(m, b+744, b+440)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if 1 < uint64(E+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+744))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto i
	}
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	Fn10157(m, b+768, b+296, 3152, 4358472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	Fn9876(m, b+768, b+280, b+264, b+248, b+232)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
y:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
z:
	if o&4294967295 != 72 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+v)+12))
	if az == 0 {
		goto B
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	Fn10157(m, b+848, b+152, 111680, 4358544)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	Fn9870(m, b+768, b+136, b+120, b+104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
C:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cg
D:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	Fn10157(m, b+768, b+40, 5336, 4358616)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = P
	goto s
n:
	if z == 0 {
		goto g
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	af = Fn10003(m, b+680)
	a = m.M
	if af == 0 {
		goto g
	}
	goto f
o:
	h = base.I32_trunc_sat_f64_u(ct)
	goto p
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	Fn9162(m, b+768, b+568, 487888, 4358256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
v:
	Fn10017(m, 42, 97192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto E
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
F:
	m.G0 = b + 3008
	return
w:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	Fn10157(m, b+816, b+552, 96720, 6245448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	Fn10157(m, b+800, b+536, 3152, 6245520)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	Fn9933(m, b+944, b+520, b+504, b+488, b+472, b+456)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
i:
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn10157(m, b+768, b+408, 96720, 4358328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	Fn10157(m, b+832, b+392, 3152, 4358400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn9933(m, b+912, b+376, b+360, b+344, b+328, b+312)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto y
x:
	if E == 0 {
		goto j
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	ao = Fn10003(m, b+424)
	a = m.M
	if ao == 0 {
		goto j
	}
	goto i
E:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto F
A:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	Fn10157(m, b+768, b+216, 111680, 6245592)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	Fn9870(m, b+768, b+200, b+184, b+168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = co
	goto D
B:
	w = 72
	j = Fn10049(m, am, w)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn10109(m, j, x, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(j)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	Fn9301(m, b+768, b+w, b+56)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
	goto C
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, r, q, d, g, am, an, s, ao, ap, t, k, aq int32
	var u, ar, as, v, h, at, au, w, av, aw, x, l, ax, y, ay, az int32
	var z, i, aA, aB, A, aC, aD, B, n, aE, C, aF, aG, D, j, aH int32
	var aI, E, aJ, aK, F, o, aL, G, aM, aN, H, f, I, aO, aP, p int32
	var aQ, aR, aS, aT, J, c, aU, K, aV, aW, L, aX, aY, aZ, a0 int32
	var e, N, a1, a2, a3, a4, O, a5, a6, a7, a8, P, a9, ba, bb, bc int64
	var Q, bd, be, bf, bg, R, bh, bi, bj, bk, S, bl, bm, bn, bo, T int64
	var bp, bq, br, bs, U, bt, bu, bv, bw, V, bx, by, bz, W, bA, bB int64
	var X, Y, bC, bD, bE, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, bF, bG float64
	aj = m.G0
	b = aj - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	r = 3
	q = Fn10114(m, l1, r)
	a = m.M
	Fn9120(m, b+624, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+624))
	g = d + base.I32_trunc_sat_f64_u(aa)
	am = 67
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(am)
	an = 17219
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694810952913125376
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694811090352078848
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694811296510509056
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if s != 0 {
		goto c
	}
	ao = Fn10115(m, 764208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	Fn9394(m, b+464, b+304, 2509080, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = 2
	Fn9120(m, b+608, t)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = d + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a4)
	aq = 67
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694812052424753152
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aa
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if u != 0 {
		goto e
	}
	ar = Fn10115(m, 764264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ar)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	Fn9394(m, b+464, b+272, 2509152, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	v = 3
	Fn9120(m, b+592, v)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = d + base.I32_trunc_sat_f64_u(ac)
	at = 67
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(at)
	au = 17219
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694812464741613568
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694812670900043776
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4694812877058473984
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if w != 0 {
		goto g
	}
	av = Fn10115(m, 764368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(av)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn9394(m, b+464, b+240, 2509224, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	x = 2
	Fn9120(m, b+576, x)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = d + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bc)
	ax = 67
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694812052424753152
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ac
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if y != 0 {
		goto i
	}
	ay = Fn10115(m, 764408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ay)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	Fn9394(m, b+464, b+208, 2509296, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	z = 3
	Fn9120(m, b+560, z)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+560))
	i = d + base.I32_trunc_sat_f64_u(ae)
	aA = 67
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aA)
	aB = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694812464741613568
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694812670900043776
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4694812877058473984
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if A != 0 {
		goto k
	}
	aC = Fn10115(m, 764440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aC)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	Fn9394(m, b+464, b+176, 2509368, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	B = 2
	Fn9120(m, b+544, B)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = d + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bk)
	aE = 67
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4694812052424753152
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = ae
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if C != 0 {
		goto m
	}
	aF = Fn10115(m, 764480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aF)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	Fn9394(m, b+464, b+144, 2509440, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
n:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	D = 3
	Fn9120(m, b+528, D)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = d + base.I32_trunc_sat_f64_u(ag)
	aH = 67
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aH)
	aI = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694814320167485440
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694814457606438912
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4694814595045392384
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if E != 0 {
		goto o
	}
	aJ = Fn10115(m, 764560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aJ)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn9394(m, b+464, b+112, 2509512, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
p:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	F = 2
	Fn9120(m, b+512, F)
	a = m.M
	ah = *(*float64)(unsafe.Add(a, uint32(b)+512))
	o = d + base.I32_trunc_sat_f64_u(ah)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bs)
	aL = 67
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 4694812052424753152
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ag
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if G != 0 {
		goto q
	}
	aM = Fn10115(m, 764600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aM)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	bt = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	Fn9394(m, b+464, b+80, 2509584, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
r:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	H = 4
	Fn9120(m, b+496, H)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = d + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ad
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = af
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ah
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if I != 0 {
		goto s
	}
	aO = Fn10115(m, 764632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(aO)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	Fn9394(m, b+464, b+48, 2509656, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	p = d + q
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = ai
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto u
	}
	Fn10056(m, q)
	a = m.M
u:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	aS = Fn10113(m, aR+6483, aQ)
	a = m.M
	aT = 6
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = base.F64_convert_i32_u(aS)
	Fn10056(m, q)
	a = m.M
	J = 28
	Fn9120(m, b+464, J)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	bF = *(*float64)(unsafe.Add(a, uint32(b)+624))
	c = d + base.I32_trunc_sat_f64_u(bF)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694816175593357312
	X = 4694816038154403840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694816450471264256
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432116925
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	aU = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694816587910217728
	K = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694816862788124672
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694817068946554880
	aV = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694817275104985088
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694817618702368768
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694817824860798976
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694818031019229184
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694818305897136128
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694818580775043072
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694818993091903488
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694819474128240640
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694819680286670848
	aW = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = X
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(J)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if L != 0 {
		goto v
	}
	aX = Fn10115(m, 765168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aX)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn9394(m, b+464, b+16, 2509728, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
w:
	bG = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(p)+48)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = bG
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto x
	}
	Fn10056(m, q)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	a0 = Fn10113(m, aZ+6484, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a0)
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(y)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(A)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(C)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(E)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(G)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(I)
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(L)
	goto w
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aj, a, ak, al, r, e, h, am, i, k, an, s, t, u, ao, ap int32
	var aq, ar, as, at, au, av, aw, l, v, w, f, x, n, ax, ay, az int32
	var y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, z, aL, aM, aN int32
	var aO, aP, aQ int32
	var c, aR, aS, aT, aU, A, B, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, C, a5, a6, o, a7, D, E, a8, a9, ba, bb, bc, bd, g, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, F, G, bw, H, bx, by, bz, I, J, j, K, bA, bB, L, N int64
	var O, bC, bD, P, Q, bE, bF, R, S, bG, bH, bI, bJ, T, U, V int64
	var bK, bL, W, bM, bN, bO, bP, bQ, bR, bS, bT, X, bU, Y, bV, bW int64
	var bX, bY, bZ, b0, Z, aa, b1, b2, ab, ac, b3, b4, b5, b6, b7, b8 int64
	var ad int64
	var b9, ca, cb, cc, cd, ae, p, d, ce, af, ag, q, cf, ah, cg, ch float64
	var ai float64
	aj = m.G0
	a = aj - 2800
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ak-(a+736)) < 131073 {
		goto i
	}
	Fn8678(m, a+736)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	c = 0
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
	r = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	b9 = *(*float64)(unsafe.Add(b, uint32(l1)))
	aR = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if aR == 7 {
		goto q
	}
	h = r
r:
	if h == 0 {
		i = r
		goto s
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(e+h)+6)))
	i = am
s:
	if i == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(e+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(k)>>16) != i {
		goto j
	}
	an = *(*int32)(unsafe.Add(b, uint32(e+h)+12))
	s = e + an
	t = k & 65535
	u = t << 3
	aS = int64(*(*uint8)(unsafe.Add(b, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aS
	ca = *(*float64)(unsafe.Add(b, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = ca
t:
	A = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = A
	aV = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aW
	Fn9881(m, a+2784, a+560, a+544)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, _consts[39]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[40]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aY
	Fn10157(m, a+720, a+528, 48232, 4368912)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a0
	Fn10157(m, a+688, a+512, 488616, 4368984)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a4
	Fn9881(m, a+704, a+496, a+480)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if C != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	cb = *(*float64)(unsafe.Add(b, uint32(l2)))
	at = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(cb))))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(at)
	l = a + 720
k:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 1
	cd = *(*float64)(unsafe.Add(b, uint32(l)))
	ae = base.F64_add(cd, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = ae
	p = ae
v:
	if base.F64_ge(p, float64(0)) == 0 {
		goto w
	}
	v = base.I32_wrap_i64(C)
	d = p
x:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = d
	if v != 72 {
		goto y
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(d)
z:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	ce = *(*float64)(unsafe.Add(b, uint32(l2)))
	x = base.I32_trunc_sat_f64_u(ce)
	n = e + x
	ax = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(ax) <= uint32(f) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(ay) <= uint32(f) {
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(n)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+az+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = g
d:
	G = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = G
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bw
	if base.I32_wrap_i64(G) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(x)
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = H
	bx = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bx
	Fn9424(m, a+656, a+304, f)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
B:
	by = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bz
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = I
	Fn10157(m, a+2784, a+288, 450568, 4369056)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = j
	K = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = j
	if 1 < uint64(j+-1) {
		goto C
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+720))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto f
	}
n:
	q = *(*float64)(unsafe.Add(b, uint32(a)+688))
	L = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if L != 1 {
		goto D
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto o
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+712))
	if base.I32_wrap_i64(N) == 4 {
		goto b
	}
	W = N
	ah = q
E:
	if W == 1 {
		z = a + 704
		goto F
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bN
	Fn9067(m, a+592, a+240)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = a + 592
F:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	cg = *(*float64)(unsafe.Add(b, uint32(z)))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_sub(ah, cg)
G:
	X = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = X
	bU = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = 0
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = Y
	if X != Y {
		goto H
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.F64_gt(ch, float64(0)) != 0 {
		goto g
	}
h:
	ai = base.F64_add(d, float64(-1))
	if base.F64_ge(ai, float64(0)) != 0 {
		d = ai
		goto x
	}
w:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(b, uint32(l0))) = ad
	m.G0 = a + 2800
	return
a:
	return
q:
	h = base.I32_trunc_sat_f64_u(b9)
	goto r
j:
	aT = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aU
	Fn9162(m, a+2784, a+576, 313664, 4368840)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto t
u:
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a6
	Fn9872(m, a+2784, a+464)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = o
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a7
	if base.I32_wrap_i64(o) != 4 {
		goto I
	}
	D = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = D
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = E
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = E
	Fn9070(m, a+2784, 1, a+432, a+416)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bb
	cc = *(*float64)(unsafe.Add(b, uint32(a)+688))
	p = cc
	goto v
I:
	if o == 1 {
		l = a + 720
		goto k
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bd
	Fn9067(m, a+2784, a+448)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = a + 2784
	goto k
c:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = F
	goto d
y:
	if v&-129 != 67 {
		goto J
	}
	bk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bn
	Fn9060(m, a+2784, a+368, a+352)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bp
	goto e
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	w = 0
L:
	f = w
	goto z
K:
	w = -1
	goto L
m:
	be = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bh
	Fn9878(m, a+2784, a+336, a+320)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bj
	goto e
A:
	if g&4398046511104 != 0 {
		y = a + 2784
		*(*int64)(unsafe.Add(b, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
J:
	bq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bt
	Fn9878(m, a+2784, a+400, a+384)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bv
	goto e
f:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = 0
	goto n
C:
	if j == 0 {
		goto f
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bB
	aF = Fn10003(m, a+272)
	b = m.M
	if aF != 0 {
		goto n
	}
	goto f
b:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bR
	Fn9070(m, a+2784, 1, a+224, a+208)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bT
	goto G
p:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bL
	Fn9067(m, a+2784, a+256)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	W = V
	ah = cf
	goto E
M:
	U = *(*int64)(unsafe.Add(b, uint32(a)+712))
	if base.I32_wrap_i64(U) == 4 {
		goto b
	}
	V = U
	goto p
N:
	if O == 4 {
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+712))
	if T&4294967295 != 4 {
		V = T
		goto p
	}
	goto b
o:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bD
	Fn10157(m, a+2784, a+64, 488624, 4369128)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = P
	bE = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bF
	Fn10157(m, a+2784, a+48, 265936, 4369200)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = S
	bG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn9901(m, a+2784, a+32, a+16, a)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto h
D:
	O = L & 4294967295
	if O != 1 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto M
	}
	goto o
g:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b0
	Fn10157(m, a+2784, a+160, 488624, 4369272)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b2
	Fn10157(m, a+2784, a+144, 265936, 4369344)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ac
	b3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b8
	Fn9931(m, a+2784, a+128, a+112, a+96, a+80)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto h
H:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bY
	aM = Fn10149(m, a+192, a+176)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 1 {
		goto h
	}
	goto g
	goto g
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ac, a, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, f, r, aC, i, aD int32
	var aE, s, d, aF, aG, t, aH, aI, u, e, aJ, aK, v, aL, aM, aN int32
	var aO, aP, aQ int32
	var c, w, x, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, y, z, a7, a8, j, a9, ba, k, bb, bc, bd, A, B int64
	var be, bf, bg, bh, bi, bj, C, D, bk, bl, E, F, bm, bn, G, H int64
	var bo, bp, bq, br, l, n, I, J, bs, bt, K, L, bu, bv, bw, bx int64
	var by, bz, N, bA, O, P, Q, bB, bC, R, S, g, o, T, bD, bE int64
	var bF, bG, bH, U, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, V, W, h, bV, bW, bX, bY, X int64
	var Y, Z, aa, bZ, b0, ab, p, q, b1, b2 float64
	ac = m.G0
	a = ac - 3072
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ad-(a+1024)) < 131073 {
		goto c
	}
	Fn8678(m, a+1024)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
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
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = w
	x = 4683934102854828032
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = x
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = x
	Fn9900(m, a+1008, a+720, a+704)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aU
	Fn10157(m, a+992, a+688, 214592, 5460288)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aW
	Fn10157(m, a+976, a+672, 97528, 5460360)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aY
	ai = Fn10129(m, a+656, 102208, 10)
	b = m.M
	if ai == 0 {
		goto g
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a0
	Fn10157(m, a+944, a+640, 214592, 5460432)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a2
	Fn10157(m, a+928, a+624, 368, 5460504)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	y = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = z
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	Fn9900(m, a+816, a+576, a+560)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if j == 0 {
		goto d
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+816))
	if j != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto d
	}
i:
	a9 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ba
	Fn10157(m, a+816, a+544, 713336, 5460720)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	bb = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bb
	if 1 < uint64(k+-1) {
		goto j
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto e
	}
b:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = G
	H = 4684309586075713536
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = H
	bo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = G
	Fn9900(m, a+912, a+400, a+384)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = br
	Fn10157(m, a+816, a+368, 268120, 5461080)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	Fn10157(m, a+816, a+352, 433120, 5461152)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = I
	bs = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bt
	Fn10157(m, a+816, a+336, 214592, 5461224)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = K
	Fn10157(m, a+880, a+320, 368, 5461296)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bz
	Fn9870(m, a+896, a+304, a+288, a+272)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	r = f + l1
	N = int64(*(*uint8)(unsafe.Add(b, uint32(r)+1120)))
	bZ = *(*float64)(unsafe.Add(b, uint32(r)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = N
	bA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bA
	Fn10157(m, a+816, a+256, 487464, 5461368)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = O
	Q = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if base.B2i32(Q == 0) == 0 {
		goto k
	}
	ab = float64(0)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = ab
	i = Fn10106(m, 0, 2)
	b = m.M
	bB = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bC
	Fn10157(m, a+816, a+240, 214592, 5461440)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	Fn10157(m, a+816, a+224, 128032, 5461512)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if g == 0 {
		goto m
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+816))
	if g != 7 {
		o = g
		q = p
		goto f
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		o = g
		q = p
		goto f
	}
m:
	o = 7
	q = float64(0)
f:
	s = 3
	Fn9120(m, a+864, s)
	b = m.M
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+864))
	d = f + base.I32_trunc_sat_f64_u(b1)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(o)
	aF = 195
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(aF)
	aG = 7
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(aG)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[41])))
	if t != 0 {
		goto n
	}
	aH = Fn10115(m, 713488)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(aH)
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	bD = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bF
	Fn9394(m, a+816, a+208, 2471784, a+192)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
o:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bH
	Fn10112(m, i, 0, a+176)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+i))) = 1
	u = 3
	Fn9120(m, a+848, u)
	b = m.M
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+848))
	e = f + base.I32_trunc_sat_f64_u(b2)
	aJ = 195
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(aJ)
	aK = 18439
	*(*uint16)(unsafe.Add(b, uint32(e)+17)) = uint16(aK)
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4694375546308526080
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(e)+40)) = base.F64_convert_i32_u(i)
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[42])))
	if v != 0 {
		goto p
	}
	aL = Fn10115(m, 713528)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(aL)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	bI = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bK
	Fn9394(m, a+816, a+160, 2471856, a+144)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
q:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bS
	Fn9876(m, a+816, a+128, a+112, a+96, a+80)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = Y
	bT = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bU
	Fn10157(m, a+816, a+64, 431176, 5461584)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	bV = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	bX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bY
	Fn9876(m, a+816, a+48, a+32, a+16, a)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(l0))) = X
	m.G0 = a + 3072
	return
a:
	return
g:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a4
	Fn10157(m, a+944, a+608, 214592, 5460576)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a6
	Fn10157(m, a+928, a+592, 3152, 5460648)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
r:
	Fn10017(m, 42, 96824)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if aq == 0 {
		goto r
	}
	A = 2
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = A
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = B
	be = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	bf = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = be
	Fn9166(m, a+816, a+512, 713336, a+496, 5460792, 1)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bj
	Fn10157(m, a+816, a+480, 134064, 5460864)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = C
	Fn10157(m, a+960, a+464, 268120, 5460936)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bl
	Fn10157(m, a+816, a+448, 434616, 5461008)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	bm = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bn
	Fn9881(m, a+816, a+432, a+416)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
j:
	if k == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bd
	ap = Fn10003(m, a+528)
	b = m.M
	if ap == 0 {
		goto b
	}
	goto e
k:
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+896))
	ab = base.F64_convert_i32_u(base.B2i32(Q != 7) | base.B2i32(base.I32_trunc_sat_f64_u(b0) != 0))
	goto l
n:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(t)
	goto o
p:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(v)
	goto q
}
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, ab, h, d, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, k, q, e, an, ao, ap, r, aq, ar, as, at, au, av, aw int32
	var ax, l, s, f, ay, az, aA, t, aB, aC, aD, i, j, u, v, aE int32
	var aF, aG, aH, aI, aJ, aK, n, w, g, aL, aM, aN, x, aO, aP, aQ int32
	var c, aR, aS, y, aT, aU, aV, aW, aX, z, aY, aZ, a0, a1, A, a2 int64
	var B, C, D, a3, a4, a5, a6, a7, E, a8, F, a9, ba, G, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, H, bk, bl, bm, bn, I, bo, bp, o int64
	var bq, br, J, bs, bt, bu, bv, bw, K, bx, by, bz, bA, bB, L, bC int64
	var bD, bE, bF, bG, N, bH, O, bI, bJ, P, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, Q int64
	var bT, R, S, bU, bV, bW, bX, bY, bZ, T, U, b0, b1, b2, b3, b4 float64
	var b5, p, V, b6, b7, b8, b9, ca, cb, W, X, cc float64
	Y = m.G0
	b = Y - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	Fn10157(m, b+848, b+544, 3152, 5552520)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	Fn10157(m, b+816, b+528, 142880, 5552592)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	Fn9903(m, b+624, b+512, b+496)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(z+-1) {
		goto h
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+624))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2928
	return
a:
	return
c:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	Fn10157(m, b+2912, b+464, 710344, 5552664)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	if base.I32_wrap_i64(A) != 72 {
		goto i
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bU))+12))
	if ag == 0 {
		goto j
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	Fn10157(m, b+800, b+288, 111680, 5552736)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	Fn10157(m, b+2912, b+272, 142880, 5552808)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	Fn10157(m, b+2912, b+256, 3152, 5552880)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	bY = *(*float64)(unsafe.Add(a, uint32(d)+40))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bZ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	Fn10157(m, b+720, b+240, 721672, 5552952)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(F+-1) {
		goto k
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+720))
	U = float64(0)
	k = base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1
e:
	q = 7
	Fn9120(m, b+704, q)
	a = m.M
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	e = h + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(ak)
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(an)
	ao = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a7)
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694485360032350208
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bW
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bX
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = bY
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if r != 0 {
		goto l
	}
	aq = Fn10115(m, 750544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aq)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn9394(m, b+2912, b+208, 2494896, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	Fn9870(m, b+832, b+176, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	if z == 0 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	ae = Fn10003(m, b+480)
	a = m.M
	if ae != 0 {
		goto b
	}
	goto c
i:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	Fn10157(m, b+704, b+448, 111680, 6298440)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	Fn10157(m, b+2912, b+432, 142880, 6298512)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	Fn10157(m, b+2912, b+416, 3152, 6298584)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ca = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ca
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	bH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	Fn10157(m, b+656, b+400, 721672, 6298656)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(O+-1) {
		goto n
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+656))
	X = float64(0)
	n = base.F64_gt(W, X) | base.F64_lt(W, X) ^ 1
f:
	w = 7
	Fn9120(m, b+640, w)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = h + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aI)
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aL)
	aM = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aM)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bG)
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694485360032350208
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = b8
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = b9
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = cb
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if x != 0 {
		goto o
	}
	aO = Fn10115(m, 907152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aO)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	Fn9394(m, b+2912, b+368, 5553240, b+352)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	Fn9870(m, b+2912, b+336, b+320, b+304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	b1 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	Fn10157(m, b+784, b+128, 142880, 5553024)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Fn10157(m, b+768, b+112, 3152, 5553096)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	b4 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn10157(m, b+2912, b+96, 721672, 5553168)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = p
	if 1 < uint64(o+-1) {
		goto q
	}
	V = float64(0)
	l = base.F64_gt(p, V) | base.F64_lt(p, V) ^ 1
g:
	s = 7
	Fn9120(m, b+736, s)
	a = m.M
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = h + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(av)
	ay = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ay)
	az = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(az)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bp)
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4694485360032350208
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = b2
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = b5
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = b4
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	if t != 0 {
		goto r
	}
	aB = Fn10115(m, 750616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aB)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	Fn9394(m, b+2912, b+64, 2494968, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
s:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = Fn10049(m, aD, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	Fn10109(m, i, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(i)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	Fn9301(m, b+832, b+u, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(F == 0) != 0 {
		k = 1
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	am = Fn10003(m, b+224)
	a = m.M
	k = base.B2i32(am == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto m
q:
	if base.B2i32(o == 0) != 0 {
		l = 1
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	ax = Fn10003(m, b+80)
	a = m.M
	l = base.B2i32(ax == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto s
n:
	if base.B2i32(O == 0) != 0 {
		n = 1
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	aK = Fn10003(m, b+384)
	a = m.M
	n = base.B2i32(aK == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto p
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, u, d, e, am, f, p, an, v, w, x int32
	var ao, y, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, z, g, aG, h, q, aH, A, B, C, aI, aJ, aK, aL int32
	var aM, D, i, aN, j, r, aO, E, F, G, aP, aQ, H, k, aR, l int32
	var s, aS, I, J, K, aT, aU, aV, aW int32
	var c, L, N, aX, aY, aZ, a0, a1, a2, O, a3, P, Q, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, n, be, bf, bg, bh, bi, bj, bk, bl int64
	var R, bm, bn, S, T, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, o, bI, bJ, bK, bL, bM, bN int64
	var t, bO, bP, U, V, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, W int64
	var X, b0, b1, Y, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, Z, aa, cj, ck, ab int64
	var cl, cm, cn, ac, ad, ae, co, cp, af, ag, cq, cr, cs float64
	ah = m.G0
	b = ah - 2944
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto o
	}
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	Fn9166(m, b+848, b+624, 593160, b+608, 6120312, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto p
	}
	e = u
q:
	if e == 0 {
		f = u
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = am
r:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	v = d + an
	w = p & 65535
	x = w << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a0
	cm = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = cm
s:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a3
	y = base.I32_wrap_i64(O)
	if y == 81 {
		goto t
	}
	if y != 72 {
		goto u
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ap = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cn))+12))
	if ap == 0 {
		goto v
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Fn10157(m, b+768, b+400, 296120, 6120456)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	Fn10157(m, b+752, b+384, 183536, 6120528)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	Fn9870(m, b+800, b+368, b+352, b+336)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
w:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if t == 0 {
		goto g
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if t != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto g
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ae
y:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bR
	z = 0
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bS == 7 {
		goto z
	}
	g = z
A:
	if g == 0 {
		h = z
		goto B
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aG
B:
	if h == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(q)>>16) != h {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	A = d + aH
	B = q & 65535
	C = B << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bT
	cp = *(*float64)(unsafe.Add(a, uint32(A+C+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = cp
C:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	Fn10157(m, b+2928, b+144, 111736, 6121032)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn9886(m, b+640, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(Y+-1) {
		goto D
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto b
	}
i:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2944
	return
a:
	return
j:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	goto f
c:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	Fn10157(m, b+784, b+464, 183536, 6120816)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	Fn9626(m, b+800, b+448, b+432, b+416)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto j
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = base.I32_trunc_sat_f64_u(cl)
	goto q
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	Fn9162(m, b+2928, b+592, 895464, 6120384)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
u:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	Fn10157(m, b+736, b+256, 296120, 6324072)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	Fn10157(m, b+720, b+240, 183536, 6324144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	Fn9870(m, b+816, b+224, b+208, b+192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
t:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	Fn8778(m, b+672, b+576)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(R+-1) {
		goto E
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto k
	}
	goto c
v:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	Fn10157(m, b+784, b+320, 183536, 6120600)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	Fn8725(m, b+800, b+304, b+288, b+272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto w
k:
	S = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	Fn10157(m, b+768, b+544, 296120, 6120672)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	Fn10157(m, b+752, b+528, 183536, 6120744)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	Fn9870(m, b+800, b+512, b+496, b+480)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
E:
	if R == 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	av = Fn10003(m, b+560)
	a = m.M
	if av == 0 {
		goto c
	}
	goto k
g:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Fn10157(m, b+2928, b+176, 183536, 6120888)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	goto y
z:
	g = base.I32_trunc_sat_f64_u(co)
	goto A
h:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	Fn9162(m, b+2928, b+160, 593160, 6120960)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto C
F:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4607182418800017408
	D = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 7 {
		goto G
	}
	i = D
H:
	if i == 0 {
		j = D
		goto I
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aN
I:
	if j == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(r)>>16) != j {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	E = d + aO
	F = r & 65535
	G = F << 3
	*(*int64)(unsafe.Add(a, uint32(E+G+r&65528)+8)) = 4607182418800017408
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))) = uint8(aP)
J:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	H = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto K
	}
	k = H
L:
	if k == 0 {
		l = H
		goto M
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aR
M:
	if l == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[49])))
	if int32(uint32(s)>>16) != l {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	I = d + aS
	J = s & 65535
	K = J << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cc
	cs = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = cs
n:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	Fn10157(m, b+2928, b+32, 111736, 6121248)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aa
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9887(m, b+2928, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto i
D:
	if Y == 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	aL = Fn10003(m, b+96)
	a = m.M
	if aL != 0 {
		goto i
	}
	goto b
G:
	i = base.I32_trunc_sat_f64_u(cq)
	goto H
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	Fn9166(m, b+2928, b+80, 895448, b+64, 6121104, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto J
K:
	k = base.I32_trunc_sat_f64_u(cr)
	goto L
m:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	Fn9162(m, b+2928, b+48, 593160, 6121176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, ay, e, z, o, c, A, az, aA, B int32
	var aB, p, aC, aD, aE, C, aF, aG, D, k, aH, l, q, aI, E, F int32
	var G, aJ, aK, aL, f, j, aM, H, aN, aO, I, r, aP, aQ, aR, J int32
	var aS, aT, aU, K, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var d, a6, a7, a8, a9, L, N, ba, bb, bc, bd, g, be, bf, bg, bh int64
	var h, O, P, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, Q, R int64
	var bt, bu, bv, bw, bx, by, S, T, U, bz, V, bA, bB, s, W, X int64
	var bC, bD, Y, Z, t, aa, bE, bF, bG, bH, bI, n, i, bJ, u, ab int64
	var bK, bL, v, w, ac, bM, bN, ad, ae, af, bO, bP, bQ, bR, x, bS int64
	var ag, ah, bT, bU, bV, bW, ai, aj, ak, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, al, b7, b8, b9, ca, am, an, cb, cc int64
	var cd, ce, ao, ap, cf, cg, ch, ci, cj, ck, cl, aq, cm, y, cn, ar float64
	var co, cp, cq float64
	as = m.G0
	b = as - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+816)) < 131073 {
		goto l
	}
	Fn8678(m, b+816)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	Fn10157(m, b+784, b+528, 268120, 6026568)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	Fn10157(m, b+768, b+512, 143416, 6026640)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	cd = *(*float64)(unsafe.Add(a, uint32(b)+768))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if N == 72 {
		goto p
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	Fn9115(m, b+752, b+496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bd
	Fn10116(m, b+480)
	a = m.M
p:
	ay = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	z = base.I32_trunc_sat_f64_u(cd)
	o = e + z
	c = ay
b:
	if N != 72 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A <= c {
		goto d
	}
	if uint32(A) <= uint32(c) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(az) <= uint32(c) {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aA+c<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	if base.I32_wrap_i64(U) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(z)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	Fn9424(m, b+720, b+336, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
s:
	f = c + 1
g:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	j = base.I32_wrap_i64(W)
	if uint32(j+-80) < 12 {
		w = s
		goto m
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+736))
	X = 0
	if j == 72 {
		n = X
		goto h
	}
	if j == 195 {
		n = X
		goto h
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	Fn9115(m, b+624, b+320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Fn10116(m, b+304)
	a = m.M
	cj = *(*float64)(unsafe.Add(a, uint32(b)+720))
	H = base.I32_trunc_sat_f64_u(cj)
	t = *(*int64)(unsafe.Add(a, uint32(b)+728))
	aa = t & 4294967295
	if aa != 0 {
		goto t
	}
	if H == 0 {
		n = t
		goto h
	}
t:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn8912(m, b+624, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	Fn9207(m, b+624, b+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = ck
	K = base.B2i32(aa == 0) | base.B2i32(H != 0)
	ag = bI
	ah = t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ar
	if ah != 0 {
		goto v
	}
	if K == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	Fn9116(m, b+624, b+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
w:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	Fn10157(m, b+624, b+160, 183536, 6026712)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn10157(m, b+624, b+144, 368, 6026784)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if ak == 0 {
		goto x
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if ak != 7 {
		c = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(co) != 0 {
		c = f
		goto b
	}
x:
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	Fn10157(m, b+672, b+128, 626656, 6026856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	Fn10157(m, b+656, b+112, 183536, 6026928)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	Fn10157(m, b+640, b+96, 593888, 6027000)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn9900(m, b+800, b+80, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if al == 0 {
		c = f
		goto b
	}
	if al != 7 {
		goto y
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		c = f
		goto b
	}
y:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	Fn10157(m, b+624, b+48, 885016, 6027072)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if a3 != 2 {
		c = f
		goto b
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cq) != 1 {
		c = f
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	Fn10157(m, b+624, b+32, 183536, 6027144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn5685(m, b+624, l1, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		c = f
		goto b
	}
a:
	return
e:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	goto f
d:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bk != 0 {
		goto z
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(cf) == 0 {
		goto A
	}
z:
	Fn10117(m)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	Fn9116(m, b+624, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
A:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bo
	D = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto B
	}
	k = D
C:
	if k == 0 {
		l = D
		goto D
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = aH
D:
	if l == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(q)>>16) != l {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	E = e + aI
	F = q & 65535
	G = F << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	ch = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ch
E:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	Fn9876(m, b+624, b+400, b+384, b+368, b+352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2864
	return
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	Fn9207(m, b+624, b+464)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bh
	ce = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = e + base.I32_trunc_sat_f64_u(ce)
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aC) < 3 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aD) <= 2 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aE)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
j:
	P = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(P+-1) {
		goto G
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		f = c
		goto g
	}
	goto d
r:
	if g&4398046511104 != 0 {
		B = b + 624
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
i:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	goto j
F:
	if h&4398046511104 != 0 {
		C = b + 592
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
G:
	if P == 0 {
		f = c
		goto g
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	aF = Fn10003(m, b+448)
	a = m.M
	if aF == 0 {
		f = c
		goto g
	}
	goto d
B:
	k = base.I32_trunc_sat_f64_u(cg)
	goto C
n:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	Fn9162(m, b+624, b+416, 872224, 6027216)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto E
k:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ar = cn
	K = 0
	ag = bS
	ah = x
	goto u
m:
	if j&-129 != 67 {
		goto H
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn9060(m, b+688, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = w
	goto k
h:
	if j != 72 {
		w = n
		goto m
	}
	I = base.I32_trunc_sat_f64_u(ci)
	r = e + I
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aP) < 2 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aQ) < 2 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aR)+8))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	y = base.F64_reinterpret_i64(i)
	v = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = y
	x = n
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(I)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	Fn9424(m, b+624, b+288, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	cm = *(*float64)(unsafe.Add(a, uint32(b)+624))
	y = cm
	v = bL
	goto o
I:
	if i&4398046511104 == 0 {
		goto J
	}
	J = b + 624
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aq = cl
	u = bJ
K:
	if base.I32_wrap_i64(u) != 0 {
		y = aq
		v = u
		goto o
	}
	goto c
J:
	aq = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	u = int64(uint64(i)>>43) & 255
	goto K
H:
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn9878(m, b+624, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	x = w
	goto k
}
func Fn7177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, b, aL, aM, H, c, h, aN, i, s, aO, I, J, K, aP, aQ int32
	var aR, L, j, aS, k, t, aT, N, O, P, aU, aV, aW, aX, aY, aZ int32
	var Q, l, a0, n, u, a1, R, S, T, a2, a3, U, a4, a5, V, o int32
	var a6, p, v, a7, W, X, Y, a8, Z, a9, ba, bb, aa, ab, ac, bc int32
	var ad, ae, af, bd, be, ag, q, bf, r, w, bg, ah, ai, aj, bh, bi int32
	var bj int32
	var d, bk, bl, bm, bn, ak, al, am, bo, bp, bq, br, bs, bt, bu, bv int64
	var an, ao, bw, bx, x, ap, by, bz, bA, g, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, y, bR, bS, bT, bU, bV int64
	var bW, bX, bY, aq, ar, bZ, b0, b1, b2, as, at, au, b3, b4, b5, z int64
	var b6, av, b7, b8, b9, ca, cb, cc, cd, ce, A, cf, cg, ch, ci, cj int64
	var ck, B, C, cl, cm, cn, co, cp, cq, aw int64
	var cr, cs, ax, ay, ct, cu, az, cv, cw, D, aA, aB, cx, cy, aC, aD float64
	var cz, cA, cB, cC, e, aE, E, aF, f, aG, F, aH, aI, G, aJ, cD float64
	var cE float64
	aK = m.G0
	b = aK - 2656
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+592)) < 131073 {
		goto e
	}
	Fn8678(m, b+592)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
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
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bk == 7 {
		goto r
	}
	h = H
s:
	if h == 0 {
		i = H
		goto t
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aN
t:
	if i == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(s)>>16) != i {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aO
	J = s & 65535
	K = J << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bl
	cs = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cs
u:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	Fn10157(m, b+560, b+400, 440760, 3907752)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(am+-1) {
		goto v
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto g
	}
c:
	Q = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l3)))
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bN == 7 {
		goto w
	}
	l = Q
x:
	if l == 0 {
		n = Q
		goto y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a0
y:
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[52])))
	if int32(uint32(u)>>16) != n {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + a1
	S = u & 65535
	T = S << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bO
	cy = *(*float64)(unsafe.Add(a, uint32(R+T+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cy
z:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	if 1 < uint64(y+-1) {
		goto A
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto i
	}
j:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bW
	Fn10157(m, b+544, b+208, 368, 3908184)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bY
B:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	a5 = Fn10129(m, b+192, 248488, 2)
	a = m.M
	if a5 == 0 {
		goto b
	}
	V = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bZ == 7 {
		goto C
	}
	o = V
D:
	if o == 0 {
		p = V
		goto E
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a6
E:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[53])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + a7
	X = v & 65535
	Y = X << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b0
	cB = *(*float64)(unsafe.Add(a, uint32(W+Y+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cB
F:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	Z = c + l1
	cC = *(*float64)(unsafe.Add(a, uint32(Z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cC
	au = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	Fn10157(m, b+512, b+160, 442360, 3908328)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	Fn10157(m, b+2640, b+144, 447696, 3908400)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(av) == 4 {
		goto l
	}
	if z&4294967295 == 4 {
		goto l
	}
	if av == 1 {
		aa = b + 560
		goto G
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	Fn9067(m, b+2640, b+128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aa = b + 2640
G:
	e = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
I:
	if z == 1 {
		ad = b + 496
		goto J
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn9067(m, b+432, b+112)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = b + 432
J:
	f = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
L:
	G = base.F64_convert_i32_s(af & ac)
M:
	aJ = float64(0)
	if base.F64_gt(G, aJ)|base.F64_lt(G, aJ) == 1 {
		goto m
	}
b:
	ag = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l3)))
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ch == 7 {
		goto N
	}
	q = ag
O:
	if q == 0 {
		r = ag
		goto P
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bf
P:
	if r == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[54])))
	if int32(uint32(w)>>16) != r {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ah = c + bg
	ai = w & 65535
	aj = ai << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ci
	cE = *(*float64)(unsafe.Add(a, uint32(ah+aj+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cE
Q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn9870(m, b+2640, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj == 0 {
		goto R
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
S:
	m.G0 = b + 2656
	return
a:
	return
r:
	h = base.I32_trunc_sat_f64_u(cr)
	goto s
f:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	Fn9162(m, b+2640, b+416, 441472, 3907680)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto u
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	L = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bs == 7 {
		goto T
	}
	j = L
U:
	if j == 0 {
		k = L
		goto V
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aS
V:
	if k == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(t)>>16) != k {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aT
	O = t & 65535
	P = O << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bt
	cu = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cu
W:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	Fn10157(m, b+496, b+352, 128032, 3907896)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	az = float64(0)
	x = 0
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if ap == x {
		g = x
		D = az
		goto p
	}
	if ap != 7 {
		goto X
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(cv) == 0 {
		g = x
		D = az
		goto p
	}
X:
	by = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	Fn10157(m, b+480, b+336, 222320, 3907968)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = bA
	D = cw
p:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	if 1 < uint64(g+-1) {
		goto Y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto d
	}
q:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	Fn9870(m, b+2640, b+288, b+272, b+256)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
v:
	if am == 0 {
		goto c
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	aR = Fn10003(m, b+384)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto g
T:
	j = base.I32_trunc_sat_f64_u(ct)
	goto U
o:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	Fn9162(m, b+2640, b+368, 444936, 3907824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto W
d:
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	Fn10157(m, b+464, b+304, 368, 3908040)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	goto q
Y:
	if g == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	aX = Fn10003(m, b+320)
	a = m.M
	if aX != 0 {
		goto q
	}
	goto d
w:
	l = base.I32_trunc_sat_f64_u(cx)
	goto x
h:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	Fn9162(m, b+2640, b+240, 443848, 3908112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto z
i:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	U = c + l1
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	cz = *(*float64)(unsafe.Add(a, uint32(U)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cz
	goto B
A:
	if y == 0 {
		goto j
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	a3 = Fn10003(m, b+224)
	a = m.M
	if a3 == 0 {
		goto j
	}
	goto i
C:
	o = base.I32_trunc_sat_f64_u(cA)
	goto D
k:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	Fn9162(m, b+2640, b+176, 444232, 3908256)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto F
m:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4691435383496376320
	goto b
Z:
	if A == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	be = Fn10003(m, b+64)
	a = m.M
	if be == 0 {
		goto b
	}
	goto m
l:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	Fn9070(m, b+2640, 6, b+96, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = aI
	if 1 < uint64(A+-1) {
		goto Z
	}
	G = aI
	goto M
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ab = 0
		goto aa
	}
	aE = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aE)), e)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ab
	}
	aF = E
ac:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
aa:
	ac = ab
	goto I
ab:
	aF = base.F64_add(E, aE)
	goto ac
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ae = 0
		goto ad
	}
	aG = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aG)), f)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ae
	}
	aH = F
af:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
ad:
	af = ae
	goto L
ae:
	aH = base.F64_add(F, aG)
	goto af
N:
	q = base.I32_trunc_sat_f64_u(cD)
	goto O
n:
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	Fn9162(m, b+2640, b+48, 444072, 3908472)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Q
R:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto S
}
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, Y, J, e, aV, aW, aX, aY, Z, aa, ab, ac, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, j, bc, bd, be, bf, bg, bh int64
	var ad, bi, bj, bk, v, bl, bm, bn, bo, bp, ae, bq, br, bs, bt, af int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, ag, bD, bE, bF, k, ah, bG int64
	var bH, bI, ai, bJ, bK, bL, aj, bM, bN, bO, ak, bP, bQ, bR, bS, al int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4 int64
	var b5, b, b6, L, b7, b8, b9, ca, f, q, cb, N, am, an, cc, ao int32
	var w, cd, x, y, ap, r, aq, ar, s, O, ce, P, Q, cf, as, at int32
	var cg, au, n, R, ch, ci, cj, av, ck, cl, aw, ax, cm, ay, z, az int32
	var aA, aB, cn, aC, A, co, B, C, aD, t, aE, aF, u, S, cp, T int32
	var U, cq, aG, aH, cr, cs, ct, cu, cv, cw, cx, aI, cy, V, o, g int32
	var cz, cA, cB, aJ, p, cC, cD, cE, aK, cF, cG, cH, cI, cJ, aL, W int32
	var cK, D, aM, c, cL, cM, E, cN, F, h, cO, aN, cP, G, cQ, H float64
	var i, X, aO, aP, aQ, cR, aR, l, cS, aS, aT, aU, I float64
	d = 0
	b5 = m.G0
	b = b5 - 784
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
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 != 0 {
		goto G
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3))) = Y
G:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto q
	}
	if J != 7 {
		goto H
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto q
	}
H:
	L = base.I32_wrap_i64(J)
	if uint32(L+-1) < 2 {
		goto r
	}
	if L == 195 {
		goto r
	}
	if L != 67 {
		goto I
	}
r:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	Fn8968(m, b+576, b+496, b+480, b+464)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
J:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	Fn9188(m, b+752, b+448)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 != 6 {
		goto K
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	if ab == 72 {
		goto L
	}
	aM = float64(0)
	if base.F64_gt(D, aM) == 0 {
		I = aM
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	q = base.I32_wrap_i64(ab)
	c = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	Fn9189(m, b+752, b+432, b+416)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	if 80 < q {
		goto N
	}
	if q == 67 {
		goto s
	}
	if base.B2i32(q == 72) == 0 {
		goto t
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_u(c)
O:
	if 2147483646 < uint32(n) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto v
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+720))
	R = f + base.I32_trunc_sat_f64_u(cO)
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ch) <= uint32(n) {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ci) <= uint32(n) {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+cj+n<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
i:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
j:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn9933(m, b+656, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ag+-1) {
		goto R
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto b
	}
g:
	aQ = base.F64_add(c, float64(1))
	if base.F64_lt(aQ, D) != 0 {
		c = aQ
		goto M
	}
S:
	I = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 784
	return
b:
	I = float64(1)
	goto f
L:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aI = base.I32_trunc_sat_f64_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aI)
	aR = float64(0)
	if base.F64_gt(D, aR) == 0 {
		I = aR
		goto f
	}
	cy = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	o = V + aI
	g = cy
	l = float64(0)
T:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cz) <= uint32(g) {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cA) <= uint32(g) {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bF = *(*int64)(unsafe.Add(a, uint32(V+cB+g<<3)))
	if bF == 0 {
		goto k
	}
	if -1 < g {
		p = g
		goto U
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto V
	}
	aJ = 0
W:
	p = aJ
U:
	if 2147483646 < uint32(p) {
		goto w
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cC) <= uint32(p) {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cD) <= uint32(p) {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = *(*int64)(unsafe.Add(a, uint32(V+cE+p<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
m:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
Y:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bS
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = l
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	Fn9933(m, b+752, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	if 1 < uint64(K+-1) {
		goto aa
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto c
	}
	goto b
q:
	Fn10017(m, 42, 4816)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	goto J
a:
	return
K:
	Fn10017(m, 42, 51456)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	goto i
t:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	Fn9290(m, b+608, b+304, b+288)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto j
ab:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto x
	}
	z = base.I32_trunc_sat_f64_u(c)
ac:
	ad = 0
	aN = float64(0)
	if base.F64_ne(c, base.F64_convert_i32_u(z)) != 0 {
		v = ad
		X = aN
		goto y
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+720))
	az = f + base.I32_trunc_sat_f64_u(cP)
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != -1 {
		aH = aA
		goto ad
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	aB = b + 400
	G = float64(0)
	cn = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*float64)(unsafe.Add(a, uint32(aB)))
	A = aC + base.I32_trunc_sat_f64_u(cQ)
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = *(*int32)(unsafe.Add(a, uint32(aC+(co-B)+-4)))
	if C < cn {
		i = G
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if -1 < aD {
		U = aD
		goto z
	}
	bk = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	t = base.I32_wrap_i64(bk)
	if 83 <= t {
		goto ae
	}
	u = 1
n:
	S = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if -1 < S {
		goto af
	}
	if C < B {
		i = G
		goto d
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(C-B), base.F64_convert_i32_u(u)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto A
	}
	T = base.I32_trunc_sat_f64_s(H)
ag:
	if T < 0 {
		i = G
		goto d
	}
	U = T
z:
	i = base.F64_convert_i32_u(U)
d:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aG = base.I32_trunc_sat_f64_s(i)
ah:
	aH = aG
ad:
	if uint32(aH) <= uint32(z) {
		v = ad
		X = aN
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f+cr+z)+4)))
	v = 1
	X = base.F64_convert_i32_u(cs)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	goto j
o:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	goto j
ai:
	if a4 != 195 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 195
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(c, base.F64_convert_i32_u(N))))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(cl<<3 + 704)
	goto o
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ak
	}
	au = 0
al:
	n = au
	goto O
s:
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+720))
	N = base.I32_trunc_sat_f64_u(cM)
	am = *(*int32)(unsafe.Add(a, uint32(f+N)))
	if am != -1 {
		at = am
		goto am
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	an = b + 384
	E = float64(0)
	cc = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, uint32(an)))
	w = ao + base.I32_trunc_sat_f64_u(cN)
	cd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = *(*int32)(unsafe.Add(a, uint32(ao+(cd-x)+-4)))
	if y < cc {
		h = E
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < ap {
		Q = ap
		goto C
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	r = base.I32_wrap_i64(a7)
	if 83 <= r {
		goto an
	}
	s = 1
p:
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 < O {
		goto ao
	}
	if y < x {
		h = E
		goto e
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(y-x), base.F64_convert_i32_u(s)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto D
	}
	P = base.I32_trunc_sat_f64_s(F)
ap:
	if P < 0 {
		h = E
		goto e
	}
	Q = P
C:
	h = base.F64_convert_i32_u(Q)
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto E
	}
	as = base.I32_trunc_sat_f64_s(h)
aq:
	at = as
am:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	if base.F64_ge(c, base.F64_convert_i32_s(at)) != 0 {
		goto F
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		goto ai
	}
F:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	Fn9290(m, b+752, b+368, b+352)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto o
N:
	if q == 81 {
		goto ab
	}
	if base.B2i32(q == 195) == 0 {
		goto t
	}
	goto s
an:
	if !(85 <= uint32(r)) {
		s = 2
		goto p
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto p
	}
	if r == 90 {
		goto ar
	}
	aq = 8
as:
	if r == 89 {
		goto at
	}
	ar = aq
au:
	s = ar
	goto p
ar:
	aq = 4
	goto as
at:
	ar = 2
	goto au
D:
	ce = Fn10005(m, F)
	a = m.M
	P = ce
	goto ap
ao:
	if O*s+x <= y {
		Q = O
		goto C
	}
	h = E
	goto e
E:
	cf = Fn10005(m, h)
	a = m.M
	as = cf
	goto aq
ak:
	au = -1
	goto al
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	Fn9290(m, b+592, b+336, b+320)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto Q
P:
	if j&4398046511104 != 0 {
		av = b + 752
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
aj:
	aw = Fn10049(m, ca, 67)
	a = m.M
	ax = f + aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(N))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(ax)+4)) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aw)
	goto o
x:
	if base.F64_gt(c, float64(0)) != 0 {
		goto av
	}
	ay = 0
aw:
	z = ay
	goto ac
av:
	ay = -1
	goto aw
ae:
	if !(85 <= uint32(t)) {
		u = 2
		goto n
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto n
	}
	if t == 90 {
		goto ax
	}
	aE = 8
ay:
	if t == 89 {
		goto az
	}
	aF = aE
aA:
	u = aF
	goto n
ax:
	aE = 4
	goto ay
az:
	aF = 2
	goto aA
A:
	cp = Fn10005(m, H)
	a = m.M
	T = cp
	goto ag
af:
	if S*u+B <= C {
		U = S
		goto z
	}
	i = G
	goto d
B:
	cq = Fn10005(m, i)
	a = m.M
	aG = cq
	goto ah
R:
	if ag == 0 {
		goto g
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	cv = Fn10003(m, b+192)
	a = m.M
	if cv != 0 {
		goto b
	}
	goto g
c:
	aL = g + 1
	if aL < g {
		goto aB
	}
	W = aL
aC:
	aU = base.F64_convert_i32_s(W)
	if base.F64_gt(D, aU) != 0 {
		g = W
		l = aU
		goto T
	}
	goto S
l:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	goto m
k:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	bL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn9189(m, b+752, b+144, b+128)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = l
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	Fn9290(m, b+688, b+112, b+96)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto Z
V:
	aJ = -1
	goto W
w:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = l
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	bI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	Fn9290(m, b+672, b+176, b+160)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto Y
X:
	if k&4398046511104 != 0 {
		aK = b + 752
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
aa:
	if K == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	cJ = Fn10003(m, b)
	a = m.M
	if cJ != 0 {
		goto b
	}
	goto c
aB:
	W = 2147483647
	goto aC
}
func Fn9217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var de, b, df, dg, G, ae, aY, n, H, af, aZ, a0, a1, a2, w, ag int32
	var a3, ah, a4, a5, a6, a7, I, ai, x, a8, a9, ba, aj, ak, bb, bc int32
	var bd, be, bf, al, bg, J, bh, dh, bi, am, K, di, bj, an, bk, bl int32
	var y, bm, bn, f, c, d, e, L, dj, ao, z, bo, bp, bq, br, N int32
	var bs, dk, dl, bt, bu, A, ap, dm, bv, dn, bw, bx, do, by, O, dp int32
	var aq, ar, P, bz, bA, dq, Q, as, R, dr, bB, B, bC, bD, ds, bE int32
	var bF, dt, bG, at, du, dv, bH, au, bI, bJ, C, bK, dw, dx, av, aw int32
	var ax, dy, bL, dz, o, dA, bM, dB, dC, dD, S, ay, dE, dF, bN, bO int32
	var bP, bQ, bR, p, dG, az, aA, dH, bS, q, aB, bT, bU, T, U, aC int32
	var dI, bV, V, aD, r, dJ, dK, dL, dM, dN, D, bW, W, aE, dO, bX int32
	var bY, bZ, b0, dP, aF, b1, b2, b3, b4, b5, b6, b7, dQ, b8, b9, ca int32
	var aG, dR, X, cb, dS, cc, cd, dT, ce, cf, aH, dU, dV, Y, h, Z int32
	var cg, ch, dW, dX, ci, cj, dY, ck, dZ, d0, cl, cm, cn, aI, d1, aJ int32
	var co, cp, cq, d2, d3, cr, aK, d4, d5, E, aa, i, aL, cs, d6, d7 int32
	var d8, d9, ea, eb, ct, ec, aM, cu, aN, ab, ac, ed, cv, ee, cw, ef int32
	var eg, cx, eh, cy, cz, ei, cA, cB, ej, ek, el, cC, aO, em, en, eo int32
	var ep, eq, cD, s, cE, cF, cG, aP, cH, cI, aQ, er, j, t, es, et int32
	var eu, cJ, ev, cK, cL, cM, cN, ew, ex, cO, ey, ez, eA, cP, cQ, cR int32
	var cS, cT, eB, eC, eD, cU, cV, eE, cW, cX, eF, eG, eH, cY, eI, eJ int32
	var aR, eK, eL, eM, aS, eN, eO, cZ, eP, eQ, eR, eS, c0, c1, eT, c2 int32
	var c3, eU, eV, eW, c4, eX, eY, aT, eZ, e0, e1, aU, e2, e3, c5, e4 int32
	var e5, e6 int32
	var e7, e8, e9, fa, k, aV, c6, fb, fc, fd, fe, c7, c8, ff, fg, c9 int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, da, ft, fu, fv int64
	var fw, db int64
	var g, ad, fx, F, u, dc, aW, fy, aX, dd, l, v float64
	_, _, _ = d7, en, et
	de = m.G0
	b = de - 224
	m.G0 = b
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if df == 7 {
		goto z
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e8
	Fn9295(m, b+208, b+160)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto i
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fa
z:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = base.I32_wrap_i64(k)
	if G == 5 {
		f = 0
		goto j
	}
	ae = base.I32_trunc_sat_f64_u(g)
	aY = 2147483647
	if uint32(ae) < uint32(aY) {
		goto A
	}
	n = aY
B:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(H+ae)))
	if G != 67 {
		goto C
	}
	aZ = 1
	a0 = af << (uint(aZ) % 32)
	if aZ <= a0 {
		goto D
	}
	y = 374761393
g:
	bm = (int32(uint32(y)>>15) ^ y) * -2048144777
	bn = (int32(uint32(bm)>>13) ^ bm) * -1028477379
	f = int32(uint32(bn)>>16) ^ bn
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ad)
	if c == 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + c
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if L != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = dj * 20
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = ao + z
	if G != 5 {
		goto F
	}
	if ao < 1 {
		goto a
	}
	bp = base.I32_trunc_sat_f64_u(g)
	bq = 2147483647
	if uint32(bp) < uint32(bq) {
		goto G
	}
	br = bq
H:
	N = z
I:
	bs = d + N
	dk = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if dk != br {
		goto J
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bs+18))))
	if dl&255 == 5 {
		o = N
		goto d
	}
J:
	bt = N + 20
	if bt < bo {
		N = bt
		goto I
	}
a:
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fm
	dU = Fn9137(m, b+16, b, f, 15)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto i
	}
	l = float64(0)
	s = dU
	cE = 0
K:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aP = base.I32_trunc_sat_f64_s(v)
L:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aQ = base.I32_trunc_sat_f64_s(l)
M:
	er = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	t = j + c
	es = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if es&16 == er {
		goto N
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = eu + 1
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if ev != 0 {
		goto O
	}
	cK = j + s*20 + cJ
	*(*int32)(unsafe.Add(a, uint32(cK+12))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cK+8))) = aP
P:
	ey = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cP = 20
	cQ = j + ey
Q:
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+cP*s)))
	cS = 3
	cT = int32(uint32(cR)>>(uint(cS)%32)) & 252
	eB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58]))) = int32(int64(int32(1)<<(uint(cR)%32)) | int64(eB))
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(eC) < uint32(cS) {
		goto c
	}
	if c == 0 {
		goto c
	}
	eD = 0
	cU = *(*int32)(unsafe.Add(a, _consts[59]))
	if cU == eD {
		goto c
	}
	cV = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cU) {
		goto R
	}
	eE = *(*int32)(unsafe.Add(a, _consts[60]))
	cW = int32(uint32(c) >> 5)
	cX = eE + cW&134217472 + cW&224
	ft = *(*int64)(unsafe.Add(a, uint32(cX)))
	fu = *(*int64)(unsafe.Add(a, uint32(cX)+16))
	if ft&(int64(1)<<(uint(base.I64_extend_i32_u(cV))%64))&(fu^-1) == 0 {
		goto S
	}
R:
	eF = *(*int32)(unsafe.Add(a, _consts[61]))
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(c)>>9)))) = uint8(eG)
S:
	eH = *(*int32)(unsafe.Add(a, _consts[62]))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(eH+cV))))
	if cY == 7 {
		goto c
	}
	if cY == 246 {
		goto c
	}
	eI = 7
	eJ = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = int32(uint32(c) >> 13)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+aR))))
	switch eK + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
c:
	if cE == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	eS = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[59]))
	if c0 == eS {
		goto b
	}
	c1 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(c0) {
		goto V
	}
	eT = *(*int32)(unsafe.Add(a, _consts[60]))
	c2 = int32(uint32(c) >> 5)
	c3 = eT + c2&134217472 + c2&224
	fv = *(*int64)(unsafe.Add(a, uint32(c3)))
	fw = *(*int64)(unsafe.Add(a, uint32(c3)+16))
	if fv&(int64(1)<<(uint(base.I64_extend_i32_u(c1))%64))&(fw^-1) == 0 {
		goto W
	}
V:
	eU = *(*int32)(unsafe.Add(a, _consts[61]))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(c)>>9)))) = uint8(eV)
W:
	eW = *(*int32)(unsafe.Add(a, _consts[62]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(eW+c1))))
	if c4 == 7 {
		goto b
	}
	if c4 == 246 {
		goto b
	}
	eX = 7
	eY = *(*int32)(unsafe.Add(a, _consts[63]))
	aT = int32(uint32(c) >> 13)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+aT))))
	switch eZ + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
b:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	m.G0 = b + 224
	return
i:
	return
A:
	n = ae
	goto B
C:
	al = af + n
	if af < 4 {
		am = 374761393
		K = n
		goto Z
	}
	bg = 374761393
	J = n
aa:
	bh = J + 4
	dh = *(*int32)(unsafe.Add(a, uint32(H+4+J)))
	bi = base.I32_rotl(dh*-1028477379+bg, int32(17)) * 668265263
	if J+8 <= al {
		bg = bi
		J = bh
		goto aa
	}
	am = bi
	K = bh
Z:
	if al == K {
		an = am
		goto ab
	}
	di = *(*int32)(unsafe.Add(a, uint32(H+K)+4))
	bj = -1
	an = base.I32_rotl(di&int32(int64(bj<<(uint((al-K)<<3)%32))^int64(bj))*-1028477379+am, int32(17)) * 668265263
ab:
	bk = (int32(uint32(an)>>15) ^ an) * -2048144777
	bl = (int32(uint32(bk)>>13) ^ bk) * -1028477379
	f = int32(uint32(bl)>>16) ^ bl
	goto j
D:
	a1 = a0 + n
	a2 = 0
	w = n + 2
	ag = a2
	a3 = a2
	ah = 374761393
ac:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(H+w+2))))
	a5 = int32(int64(a4&255<<(uint(ag)%32)) | int64(a3))
	a6 = ag + 8
	if a6 != 32 {
		I = a6
		ai = a5
		x = ah
		goto ad
	}
	a7 = 0
	I = a7
	ai = a7
	x = base.I32_rotl(a5*-1028477379+ah, int32(17)) * 668265263
ad:
	a8 = int32(uint32(a4) >> 8)
	if a8 == 0 {
		aj = I
		ak = ai
		goto ae
	}
	a9 = int32(int64(a8<<(uint(I)%32)) | int64(ai))
	ba = I + 8
	if ba == 32 {
		goto af
	}
	aj = ba
	ak = a9
ae:
	if a1 <= w {
		goto ag
	}
	bd = aj
	be = ak
	bf = x
ah:
	w = w + 2
	ag = bd
	a3 = be
	ah = bf
	goto ac
ag:
	if aj == 0 {
		y = x
		goto g
	}
	y = base.I32_rotl(ak*-1028477379+x, int32(17)) * 668265263
	goto g
af:
	bb = base.I32_rotl(a9*-1028477379+x, int32(17)) * 668265263
	bc = 0
	if w < a1 {
		bd = bc
		be = bc
		bf = bb
		goto ah
	}
	y = bb
	goto g
f:
	h = Y + -1
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if Z != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = h * 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d+cg+ch+16))))
	if dW&1 != 0 {
		goto aj
	}
	aO = 0
	aX = float64(0)
m:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if em&16 == 0 {
		goto ak
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = eo + 1
ak:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eq = 15
	*(*uint8)(unsafe.Add(a, uint32(d+ep+h*20)+16)) = uint8(eq)
	cD = aO
	dd = aX
al:
	l = dd
	s = h
	cE = base.B2i32(2 < uint32(cD))
	goto K
am:
	Y = ay + 1
	goto f
n:
	if aH != 0 {
		Y = aH
		goto f
	}
	goto a
o:
	if base.F64_lt(u, float64(0)) != 0 {
		goto an
	}
	ce = 2147483647
ao:
	if base.F64_ne(u, u) != 0 {
		goto ap
	}
	cf = ce
aq:
	aH = cf
	goto n
E:
	if G != 5 {
		goto ar
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bM == 0 {
		goto a
	}
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[64]))
	dD = *(*int32)(unsafe.Add(a, uint32(d+dC+L*24)+8))
	S = dD + d + 17
	ay = dB
as:
	dE = *(*int32)(unsafe.Add(a, uint32(S+-5)))
	if dE != base.I32_trunc_sat_f64_u(g) {
		goto at
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dF&255 == 5 {
		goto am
	}
at:
	bN = ay + 1
	if bM != bN {
		S = S + 12
		ay = bN
		goto as
	}
	goto a
d:
	if o == 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-dA), float64(20)), float64(1))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aH = base.I32_trunc_sat_f64_s(u)
	goto n
F:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bu&8 != 0 {
		goto au
	}
	if ao < 1 {
		goto a
	}
	A = z
av:
	ap = d + A
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dm != f {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bv == base.I32_trunc_sat_f64_u(g) {
		o = A
		goto d
	}
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bv)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	fb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fc
	dn = Fn10130(m, b+64, b+48)
	a = m.M
	if dn != 0 {
		o = A
		goto d
	}
aw:
	bw = A + 20
	if bw < bo {
		A = bw
		goto av
	}
	goto a
G:
	br = bp
	goto H
au:
	if bu&32 == 0 {
		goto ax
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fe
	bx = b + 208
	do = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*float64)(unsafe.Add(a, uint32(b+112)))
	O = by + base.I32_trunc_sat_f64_u(fx)
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aq = by + dp
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+19)))
	P = ar & 31
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	bA = int32(1) << (uint(ar) % 32)
	if bA < 16 {
		Q = do
		goto p
	}
	if 15 < uint32(P) {
		goto ay
	}
	F = base.F64_convert_i32_u(int32(5) << (uint(P) % 32))
az:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(F)
p:
	as = int32(int64(aq) + int64(int32(20)<<(uint(ar)%32)))
	if Q == 0 {
		goto aA
	}
	base.MemoryFill(m, as, int32(0), Q)
aA:
	if bz < 1 {
		goto aB
	}
	R = 0
aC:
	dr = *(*int32)(unsafe.Add(a, uint32(aq+R*20)))
	bB = dr
aD:
	B = bB & int32(int64(int32(2)<<(uint(P)%32))+int64(int32(-1)))
	if bA < 32769 {
		goto aE
	}
	bC = 2
	bD = as + int32(uint32(B)>>(uint(bC)%32))*20 + B<<(uint(bC)%32)&12
	ds = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ds != 0 {
		goto r
	}
	bE = R + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	at = bE
aF:
	if at != bz {
		R = at
		goto aC
	}
aB:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(bx))) = c7
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = c7
	du = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	dv = du & 223
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(dv)
ax:
	bH = d + z
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+19)))
	bI = int32(int64(bH) + int64(int32(20)<<(uint(au)%32)))
	bJ = f
aG:
	C = bJ & int32(int64(int32(2)<<(uint(au)%32))+int64(int32(-1)))
	if int32(1)<<(uint(au)%32) < 32769 {
		goto aH
	}
	bK = 2
	dw = *(*int32)(unsafe.Add(a, uint32(bI+int32(uint32(C)>>(uint(bK)%32))*20+C<<(uint(bK)%32)&12)))
	av = dw
aI:
	if av == 0 {
		goto a
	}
	aw = z + -20 + av*20
	ax = d + aw
	dy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dy != f {
		goto aJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bL == base.I32_trunc_sat_f64_u(g) {
		o = aw
		goto d
	}
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bL)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	ff = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fg
	dz = Fn10130(m, b+96, b+80)
	a = m.M
	if dz != 0 {
		o = aw
		goto d
	}
aJ:
	bJ = C + 1
	goto aG
q:
	dq = Fn10005(m, F)
	a = m.M
	Q = dq
	goto p
ay:
	F = base.F64_convert_i32_s(int32(10) << (uint(P) % 32))
	goto az
aK:
	bG = R + 1
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(bG)
	at = bG
	goto aF
r:
	bB = B + 1
	goto aD
aE:
	bF = as + B>>3*20 + B<<1&14
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if dt == 0 {
		goto aK
	}
	goto r
aH:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bI+C>>3*20+C<<1&14))))
	av = dx
	goto aI
ar:
	if L == 1 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[64]))
	bP = L * 24
	bQ = bO + bP
	bR = d + bQ
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+6)))
	if 11 < uint32(p) {
		goto aL
	}
	if p == 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	az = d + dG + 8
	aA = 0
aM:
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if dH == f {
		goto aN
	}
	bS = aA + 1
	if p != bS {
		az = az + 12
		aA = bS
		goto aM
	}
	goto a
s:
	dS = *(*int32)(unsafe.Add(a, uint32(d+cb+bP)+8))
	cc = d + dS + X*12
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == base.I32_trunc_sat_f64_u(g) {
		Y = X
		goto f
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(cc+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c9
	fh = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fi
	dT = Fn10130(m, b+144, b+128)
	a = m.M
	if dT == 0 {
		goto a
	}
	Y = X
	goto f
aN:
	X = aA + 1
	cb = bO
	goto s
aL:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = q + bQ
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	T = 32
aO:
	U = T << 1
	if T < p<<1 {
		T = U
		goto aO
	}
	aC = T + -1
	if bT != 0 {
		b1 = bT
		goto aP
	}
	if uint32(U) < 8193 {
		goto aQ
	}
	dI = Fn10019(m, U, 0)
	a = m.M
	D = dI
h:
	bW = 2147483647
	if uint32(D) < uint32(bW) {
		goto aR
	}
	W = bW
aS:
	if p < 1 {
		goto aT
	}
	aE = 0
aU:
	dO = *(*int32)(unsafe.Add(a, uint32(q+bU+8+aE*12)))
	bX = dO
aV:
	bY = bX & aC
	bZ = 1
	b0 = q + W + bY<<(uint(bZ)%32)
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if dP != 0 {
		bX = bY + bZ
		goto aV
	}
	aF = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(aF)
	if aF < p {
		aE = aF
		goto aU
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = W
	b1 = W
aP:
	b2 = q + b1
	b3 = f & aC
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+b3<<1))))
	if b4 == 0 {
		goto t
	}
	b5 = b4
	b6 = b3
aW:
	b7 = b5 & 65535
	dQ = *(*int32)(unsafe.Add(a, uint32(q+bU+-4+b7*12)))
	if dQ == f {
		goto aX
	}
	b8 = 1
	b9 = (b6 + b8) & aC
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b2+b9<<(uint(b8)%32)))))
	if ca == 0 {
		goto t
	}
	b5 = ca
	b6 = b9
	goto aW
u:
	if aG == 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, _consts[64]))
	X = aG
	cb = dR
	goto s
aQ:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>3))+uint32(_consts[65]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[66]))))
	aD = bV * 12
	r = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	if uint32(dJ) <= uint32(r) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67]))) = r + V
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[62]))
	dM = 254
	*(*uint8)(unsafe.Add(a, uint32(dL+int32(uint32(r)>>4)))) = uint8(dM)
	if V == dK {
		D = r
		goto h
	}
	base.MemoryFill(m, q+r, int32(0), V)
	D = r
	goto h
aY:
	dN = Fn10019(m, V, 0)
	a = m.M
	D = dN
	goto h
aR:
	W = D
	goto aS
t:
	aG = 0
	goto u
aX:
	aG = b7
	goto u
an:
	ce = -2147483648
	goto ao
ap:
	cf = 0
	goto aq
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(d+cp+co)+8))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+d2+cq+16))))
	if d3 == 15 {
		cD = aJ
		dd = aW
		goto al
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fo
	cr = b + 208
	aK = b + 32
	d4 = 0
	d5 = m.G0
	E = d5 - 16
	m.G0 = E
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	fy = *(*float64)(unsafe.Add(a, uint32(aK)))
	i = base.I32_trunc_sat_f64_u(fy)
	aL = aa + i
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+6)))
	if cs == d4 {
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if d6&16 == 0 {
		goto aZ
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = d8 + 1
aZ:
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[64]))
	eb = *(*int32)(unsafe.Add(a, uint32(aa+ea+cs*24)+8))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	fp = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fq
	ec = Fn9161(m, E)
	a = m.M
	if ct == d9 {
		goto a0
	}
	aM = eb
	cu = ct
	aN = ec
a1:
	ab = aa + aN
	ac = aa + aM
	ed = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	cv = 12
	ee = *(*int32)(unsafe.Add(a, uint32(ac+cv)))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ee
	cw = 16
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cw))))
	*(*uint8)(unsafe.Add(a, uint32(ab+cw))) = uint8(ef)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ac+17))))
	*(*uint8)(unsafe.Add(a, uint32(ab+18))) = uint8(eg)
	cx = cu + -1
	if cx != 0 {
		aM = aM + cv
		cu = cx
		aN = aN + 20
		goto a1
	}
a0:
	if i == 0 {
		goto e
	}
	eh = 0
	cy = *(*int32)(unsafe.Add(a, _consts[59]))
	if cy == eh {
		goto e
	}
	cz = int32(uint32(i) >> 4)
	if uint32(i) < uint32(cy) {
		goto a2
	}
	ei = *(*int32)(unsafe.Add(a, _consts[60]))
	cA = int32(uint32(i) >> 5)
	cB = ei + cA&134217472 + cA&224
	fr = *(*int64)(unsafe.Add(a, uint32(cB)))
	fs = *(*int64)(unsafe.Add(a, uint32(cB)+16))
	if fr&(int64(1)<<(uint(base.I64_extend_i32_u(cz))%64))&(fs^-1) == 0 {
		goto a3
	}
a2:
	ej = *(*int32)(unsafe.Add(a, _consts[61]))
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(i)>>9)))) = uint8(ek)
a3:
	el = *(*int32)(unsafe.Add(a, _consts[62]))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(el+cz))))
	if cC == 7 {
		goto e
	}
	if cC == 246 {
		goto e
	}
	Fn10053(m, i, 7)
	a = m.M
e:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(cr))) = da
	m.G0 = E + 16
	aO = aJ
	aX = aW
	goto m
w:
	cn = *(*int32)(unsafe.Add(a, uint32(d+cm+cl)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ad
	if cn != 0 {
		goto a4
	}
	aI = 0
a5:
	dc = base.F64_convert_i32_s(cn)
	if Z == 0 {
		aO = aI
		aX = dc
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[64]))
	aJ = aI
	aW = dc
	co = Z * 24
	cp = d1
	cq = h * 12
	goto v
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = d0
	cm = h<<3 + h&-8 + 8
	goto w
aj:
	cl = cg
	cm = ch + 8
	goto w
ai:
	dX = 0
	ci = *(*int32)(unsafe.Add(a, _consts[64]))
	cj = Z * 24
	dY = *(*int32)(unsafe.Add(a, uint32(d+ci+cj)+8))
	ck = h * 12
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+dY+ck+16))))
	if dZ&1 != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ad
	aJ = dX
	aW = float64(0)
	co = cj
	cp = ci
	cq = ck
	goto v
a4:
	aI = 6
	goto a5
k:
	if base.F64_lt(v, float64(0)) != 0 {
		goto a7
	}
	cF = 2147483647
a8:
	if base.F64_ne(v, v) != 0 {
		goto a9
	}
	cG = cF
ba:
	aP = cG
	goto L
a7:
	cF = -2147483648
	goto a8
a9:
	cG = 0
	goto ba
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bb
	}
	cH = 2147483647
bc:
	if base.F64_ne(l, l) != 0 {
		goto bd
	}
	cI = cH
be:
	aQ = cI
	goto M
bb:
	cH = -2147483648
	goto bc
bd:
	cI = 0
	goto be
bf:
	ez = *(*int32)(unsafe.Add(a, _consts[64]))
	eA = *(*int32)(unsafe.Add(a, uint32(j+ez+cO*24)+8))
	cP = cL
	cQ = j + eA + 8
	goto Q
O:
	cL = 12
	cM = s << 3
	cN = j + cM + s&-8 + cJ
	*(*int32)(unsafe.Add(a, uint32(cN+cL))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cN+8))) = aP
	ew = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ex = 255
	*(*uint8)(unsafe.Add(a, uint32(j+ew+s+cM&-64))) = uint8(ex)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if cO != 0 {
		goto bf
	}
	goto P
x:
	eR = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(eR+int32(uint32(c)>>4)))) = uint8(eI)
	goto c
U:
	if c&8191 != 0 {
		goto c
	}
	goto x
T:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[69]))
	aS = eM + aR*12
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if eN&8 == eL {
		cZ = aR
		goto bg
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cZ = eO
bg:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	eQ = base.I32_rem_u_s(c-cZ<<13, eP)
	if eQ == 0 {
		goto x
	}
	goto c
y:
	e6 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(e6+int32(uint32(c)>>4)))) = uint8(eX)
	goto b
Y:
	if c&8191 != 0 {
		goto b
	}
	goto y
X:
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[69]))
	aU = e1 + aT*12
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	if e2&8 == e0 {
		c5 = aT
		goto bh
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	c5 = e3
bh:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	e5 = base.I32_rem_u_s(c-c5<<13, e4)
	if e5 == 0 {
		goto y
	}
	goto b
	goto b
}
func Fn9431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c2, b, c3, c4, H, ad, aV, o, I, ae, aW, aX, aY, aZ, x, af int32
	var a0, ag, a1, a2, a3, a4, J, ah, y, a5, a6, a7, ai, aj, a8, a9 int32
	var ba, bb, bc, ak, bd, K, be, c5, bf, al, L, c6, bg, am, bh, bi int32
	var z, bj, bk, f, c, d, e, N, c7, an, A, bl, bm, bn, bo, O int32
	var bp, c8, c9, bq, br, B, ao, da, bs, db, bt, bu, dc, bv, P, dd int32
	var ap, aq, Q, bw, bx, de, R, ar, S, df, by, C, bz, bA, dg, bB int32
	var bC, dh, bD, as, di, dj, bE, at, bF, bG, D, bH, dk, dl, au, av int32
	var aw, dm, bI, dn, p, do, bJ, dp, dq, dr, T, ax, ds, dt, bK, bL int32
	var bM, bN, bO, q, du, ay, az, dv, bP, r, aA, bQ, bR, U, V, aB int32
	var dw, bS, W, aC, s, dx, dy, dz, dA, dB, E, bT, X, aD, dC, bU int32
	var bV, bW, bX, dD, aE, bY, bZ, b0, b1, b2, b3, b4, dE, b5, b6, b7 int32
	var aF, dF, Y, b8, dG, b9, ca, dH, cb, cc, aG, dI, dJ, dK, Z, dL int32
	var dM, t, cd, dN, h, ce, cf, dO, cg, ch, aH, dP, dQ, dR, ci, aI int32
	var dS, dT, F, aa, j, aJ, cj, dU, dV, dW, dX, dY, dZ, ck, d0, aK int32
	var cl, aL, ab, ac, d1, cm, d2, cn, d3, d4, co, d5, cp, cq, d6, cr int32
	var cs, d7, d8, d9, ct, ea, eb, ec, ed, ee, k, aM, cu, cv, aN, cw int32
	var cx, aO, ef, l, u, eg, eh, ei, cy, ej, cz, cA, cB, cC, ek, el int32
	var cD, em, en, eo, cE, cF, cG, cH, ep, eq, cI, cJ, er, cK, cL, es int32
	var et, eu, cM, ev, ew, aP, ex, ey, ez, aQ, eA, eB, cN, eC, eD, eE int32
	var eF, eG, cO, cP, eH, cQ, cR, eI, eJ, eK, cS, eL, eM, aR, eN, eO int32
	var eP, aS, eQ, eR, cT, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, n, cU, cV, e1, e2, e3, e4, cW, cX, e5, e6, cY int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, cZ, fl int64
	var fm, fn, fo, c0 int64
	var g, aT, fp, G, v, c1, fq, aU, fr, i, w float64
	_, _, _ = dV, eb, eh
	c2 = m.G0
	b = c2 - 240
	m.G0 = b
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c3 == 7 {
		goto x
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eY
	Fn9295(m, b+224, b+176)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto d
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1))) = e0
x:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = base.I32_wrap_i64(n)
	if H == 5 {
		f = 0
		goto j
	}
	ad = base.I32_trunc_sat_f64_u(g)
	aV = 2147483647
	if uint32(ad) < uint32(aV) {
		goto y
	}
	o = aV
z:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(I+ad)))
	if H != 67 {
		goto A
	}
	aW = 1
	aX = ae << (uint(aW) % 32)
	if aW <= aX {
		goto B
	}
	z = 374761393
h:
	bj = (int32(uint32(z)>>15) ^ z) * -2048144777
	bk = (int32(uint32(bj)>>13) ^ bj) * -1028477379
	f = int32(uint32(bk)>>16) ^ bk
j:
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aT)
	if c == 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + c
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if N != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aT
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	an = c7 * 20
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = an + A
	if H != 5 {
		goto D
	}
	if an < 1 {
		goto a
	}
	bm = base.I32_trunc_sat_f64_u(g)
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto E
	}
	bo = bn
F:
	O = A
G:
	bp = d + O
	c8 = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if c8 != bo {
		goto H
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+18))))
	if c9&255 == 5 {
		p = O
		goto e
	}
H:
	bq = O + 20
	if bq < bl {
		O = bq
		goto G
	}
a:
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	Fn9344(m, b+224, b+32)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	c1 = float64(0)
	fq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(fq, c1) != 0 {
		goto I
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	dJ = Fn9137(m, b+16, b, f, 11)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto d
	}
	i = c1
	k = dJ
	aM = 0
k:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aN = base.I32_trunc_sat_f64_s(i)
J:
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aO = base.I32_trunc_sat_f64_s(w)
K:
	ef = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	u = l + c
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if eg&16 == ef {
		goto L
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = ei + 1
L:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if ej != 0 {
		goto M
	}
	cz = l + k*20 + cy
	*(*int32)(unsafe.Add(a, uint32(cz+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = aN
N:
	em = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cE = 20
	cF = l + em
O:
	cG = *(*int32)(unsafe.Add(a, uint32(cF+cE*k)))
	cH = int32(uint32(cG)>>3) & 252
	ep = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58]))) = int32(int64(int32(1)<<(uint(cG)%32)) | int64(ep))
	if aM == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	eq = 0
	cI = *(*int32)(unsafe.Add(a, _consts[59]))
	if cI == eq {
		goto c
	}
	cJ = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cI) {
		goto P
	}
	er = *(*int32)(unsafe.Add(a, _consts[60]))
	cK = int32(uint32(c) >> 5)
	cL = er + cK&134217472 + cK&224
	fl = *(*int64)(unsafe.Add(a, uint32(cL)))
	fm = *(*int64)(unsafe.Add(a, uint32(cL)+16))
	if fl&(int64(1)<<(uint(base.I64_extend_i32_u(cJ))%64))&(fm^-1) == 0 {
		goto Q
	}
P:
	es = *(*int32)(unsafe.Add(a, _consts[61]))
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(es+int32(uint32(c)>>9)))) = uint8(et)
Q:
	eu = *(*int32)(unsafe.Add(a, _consts[62]))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(eu+cJ))))
	if cM == 7 {
		goto c
	}
	if cM == 246 {
		goto c
	}
	ev = 7
	ew = *(*int32)(unsafe.Add(a, _consts[63]))
	aP = int32(uint32(c) >> 13)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+aP))))
	switch ex + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
c:
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(eF) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	eG = 0
	cO = *(*int32)(unsafe.Add(a, _consts[59]))
	if cO == eG {
		goto b
	}
	cP = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cO) {
		goto T
	}
	eH = *(*int32)(unsafe.Add(a, _consts[60]))
	cQ = int32(uint32(c) >> 5)
	cR = eH + cQ&134217472 + cQ&224
	fn = *(*int64)(unsafe.Add(a, uint32(cR)))
	fo = *(*int64)(unsafe.Add(a, uint32(cR)+16))
	if fn&(int64(1)<<(uint(base.I64_extend_i32_u(cP))%64))&(fo^-1) == 0 {
		goto U
	}
T:
	eI = *(*int32)(unsafe.Add(a, _consts[61]))
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(c)>>9)))) = uint8(eJ)
U:
	eK = *(*int32)(unsafe.Add(a, _consts[62]))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(eK+cP))))
	if cS == 7 {
		goto b
	}
	if cS == 246 {
		goto b
	}
	eL = 7
	eM = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = int32(uint32(c) >> 13)
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+aR))))
	switch eN + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
b:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	m.G0 = b + 240
	return
d:
	return
y:
	o = ad
	goto z
A:
	ak = ae + o
	if ae < 4 {
		al = 374761393
		L = o
		goto X
	}
	bd = 374761393
	K = o
Y:
	be = K + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(I+4+K)))
	bf = base.I32_rotl(c5*-1028477379+bd, int32(17)) * 668265263
	if K+8 <= ak {
		bd = bf
		K = be
		goto Y
	}
	al = bf
	L = be
X:
	if ak == L {
		am = al
		goto Z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I+L)+4))
	bg = -1
	am = base.I32_rotl(c6&int32(int64(bg<<(uint((ak-L)<<3)%32))^int64(bg))*-1028477379+al, int32(17)) * 668265263
Z:
	bh = (int32(uint32(am)>>15) ^ am) * -2048144777
	bi = (int32(uint32(bh)>>13) ^ bh) * -1028477379
	f = int32(uint32(bi)>>16) ^ bi
	goto j
B:
	aY = aX + o
	aZ = 0
	x = o + 2
	af = aZ
	a0 = aZ
	ag = 374761393
aa:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(I+x+2))))
	a2 = int32(int64(a1&255<<(uint(af)%32)) | int64(a0))
	a3 = af + 8
	if a3 != 32 {
		J = a3
		ah = a2
		y = ag
		goto ab
	}
	a4 = 0
	J = a4
	ah = a4
	y = base.I32_rotl(a2*-1028477379+ag, int32(17)) * 668265263
ab:
	a5 = int32(uint32(a1) >> 8)
	if a5 == 0 {
		ai = J
		aj = ah
		goto ac
	}
	a6 = int32(int64(a5<<(uint(J)%32)) | int64(ah))
	a7 = J + 8
	if a7 == 32 {
		goto ad
	}
	ai = a7
	aj = a6
ac:
	if aY <= x {
		goto ae
	}
	ba = ai
	bb = aj
	bc = y
af:
	x = x + 2
	af = ba
	a0 = bb
	ag = bc
	goto aa
ae:
	if ai == 0 {
		z = y
		goto h
	}
	z = base.I32_rotl(aj*-1028477379+y, int32(17)) * 668265263
	goto h
ad:
	a8 = base.I32_rotl(a6*-1028477379+y, int32(17)) * 668265263
	a9 = 0
	if x < aY {
		ba = a9
		bb = a9
		bc = a8
		goto af
	}
	z = a8
	goto h
ag:
	Fn10017(m, 42, 51080)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 51024)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[64]))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if t != 0 {
		goto ah
	}
	cd = e + 12
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(cd)))
	h = Z + -1
	if t != 0 {
		goto aj
	}
	ce = 20
ak:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d+dN+h*ce+16))))
	if cf&2 == 0 {
		goto ag
	}
	if cf&1 == 0 {
		aU = float64(0)
		aH = dL
		goto al
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto am
	}
	cg = h*20 + 8
an:
	ch = *(*int32)(unsafe.Add(a, uint32(d+cg+dO)))
	aU = base.F64_convert_i32_s(ch)
	aH = base.B2i32(ch != 0)
al:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aT
	if t == 0 {
		goto ao
	}
	dP = *(*int32)(unsafe.Add(a, _consts[64]))
	dQ = *(*int32)(unsafe.Add(a, uint32(d+dP+t*24)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d+dQ+h*12+16))))
	if dR == 11 {
		i = aU
		k = h
		aM = aH
		goto k
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fg
	ci = b + 224
	aI = b + 48
	dS = 0
	dT = m.G0
	F = dT - 16
	m.G0 = F
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = *(*float64)(unsafe.Add(a, uint32(aI)))
	j = base.I32_trunc_sat_f64_u(fr)
	aJ = aa + j
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if cj == dS {
		goto f
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if dU&16 == 0 {
		goto ap
	}
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = dW + 1
ap:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[64]))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa+dY+cj*24)+8))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	fh = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(F))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = fi
	d0 = Fn9161(m, F)
	a = m.M
	if ck == dX {
		goto aq
	}
	aK = dZ
	cl = ck
	aL = d0
ar:
	ab = aa + aL
	ac = aa + aK
	d1 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	cm = 12
	d2 = *(*int32)(unsafe.Add(a, uint32(ac+cm)))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = d2
	cn = 16
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cn))))
	*(*uint8)(unsafe.Add(a, uint32(ab+cn))) = uint8(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+17))))
	*(*uint8)(unsafe.Add(a, uint32(ab+18))) = uint8(d4)
	co = cl + -1
	if co != 0 {
		aK = aK + cm
		cl = co
		aL = aL + 20
		goto ar
	}
aq:
	if j == 0 {
		goto f
	}
	d5 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[59]))
	if cp == d5 {
		goto f
	}
	cq = int32(uint32(j) >> 4)
	if uint32(j) < uint32(cp) {
		goto as
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[60]))
	cr = int32(uint32(j) >> 5)
	cs = d6 + cr&134217472 + cr&224
	fj = *(*int64)(unsafe.Add(a, uint32(cs)))
	fk = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if fj&(int64(1)<<(uint(base.I64_extend_i32_u(cq))%64))&(fk^-1) == 0 {
		goto at
	}
as:
	d7 = *(*int32)(unsafe.Add(a, _consts[61]))
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(j)>>9)))) = uint8(d8)
at:
	d9 = *(*int32)(unsafe.Add(a, _consts[62]))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d9+cq))))
	if ct == 7 {
		goto f
	}
	if ct == 246 {
		goto f
	}
	Fn10053(m, j, 7)
	a = m.M
f:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(ci))) = cZ
	m.G0 = F + 16
ao:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ea&16 == 0 {
		goto au
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = ec + 1
au:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ee = 11
	*(*uint8)(unsafe.Add(a, uint32(d+ed+h*20)+16)) = uint8(ee)
	i = aU
	k = h
	aM = aH
	goto k
av:
	Z = ax + 1
	goto g
n:
	if aG != 0 {
		Z = aG
		goto g
	}
	goto a
o:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aw
	}
	cb = 2147483647
ax:
	if base.F64_ne(v, v) != 0 {
		goto ay
	}
	cc = cb
az:
	aG = cc
	goto n
C:
	if H != 5 {
		goto aA
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bJ == 0 {
		goto a
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[64]))
	dr = *(*int32)(unsafe.Add(a, uint32(d+dq+N*24)+8))
	T = dr + d + 17
	ax = dp
aB:
	ds = *(*int32)(unsafe.Add(a, uint32(T+-5)))
	if ds != base.I32_trunc_sat_f64_u(g) {
		goto aC
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dt&255 == 5 {
		goto av
	}
aC:
	bK = ax + 1
	if bJ != bK {
		T = T + 12
		ax = bK
		goto aB
	}
	goto a
e:
	if p == 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-do), float64(20)), float64(1))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aG = base.I32_trunc_sat_f64_s(v)
	goto n
D:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if br&8 != 0 {
		goto aD
	}
	if an < 1 {
		goto a
	}
	B = A
aE:
	ao = d + B
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if da != f {
		goto aF
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if bs == base.I32_trunc_sat_f64_u(g) {
		p = B
		goto e
	}
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ao+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e2
	db = Fn10130(m, b+80, b+64)
	a = m.M
	if db != 0 {
		p = B
		goto e
	}
aF:
	bt = B + 20
	if bt < bl {
		B = bt
		goto aE
	}
	goto a
E:
	bo = bm
	goto F
aD:
	if br&32 == 0 {
		goto aG
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e4
	bu = b + 224
	dc = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	fp = *(*float64)(unsafe.Add(a, uint32(b+128)))
	P = bv + base.I32_trunc_sat_f64_u(fp)
	dd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ap = bv + dd
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+19)))
	Q = aq & 31
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	bx = int32(1) << (uint(aq) % 32)
	if bx < 16 {
		R = dc
		goto p
	}
	if 15 < uint32(Q) {
		goto aH
	}
	G = base.F64_convert_i32_u(int32(5) << (uint(Q) % 32))
aI:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto q
	}
	R = base.I32_trunc_sat_f64_s(G)
p:
	ar = int32(int64(ap) + int64(int32(20)<<(uint(aq)%32)))
	if R == 0 {
		goto aJ
	}
	base.MemoryFill(m, ar, int32(0), R)
aJ:
	if bw < 1 {
		goto aK
	}
	S = 0
aL:
	df = *(*int32)(unsafe.Add(a, uint32(ap+S*20)))
	by = df
aM:
	C = by & int32(int64(int32(2)<<(uint(Q)%32))+int64(int32(-1)))
	if bx < 32769 {
		goto aN
	}
	bz = 2
	bA = ar + int32(uint32(C)>>(uint(bz)%32))*20 + C<<(uint(bz)%32)&12
	dg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dg != 0 {
		goto r
	}
	bB = S + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	as = bB
aO:
	if as != bw {
		S = as
		goto aL
	}
aK:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = cW
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = cW
	di = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	dj = di & 223
	*(*uint8)(unsafe.Add(a, uint32(P)+4)) = uint8(dj)
aG:
	bE = d + A
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+19)))
	bF = int32(int64(bE) + int64(int32(20)<<(uint(at)%32)))
	bG = f
aP:
	D = bG & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if int32(1)<<(uint(at)%32) < 32769 {
		goto aQ
	}
	bH = 2
	dk = *(*int32)(unsafe.Add(a, uint32(bF+int32(uint32(D)>>(uint(bH)%32))*20+D<<(uint(bH)%32)&12)))
	au = dk
aR:
	if au == 0 {
		goto a
	}
	av = A + -20 + au*20
	aw = d + av
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm != f {
		goto aS
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bI == base.I32_trunc_sat_f64_u(g) {
		p = av
		goto e
	}
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(bI)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e6
	dn = Fn10130(m, b+112, b+96)
	a = m.M
	if dn != 0 {
		p = av
		goto e
	}
aS:
	bG = D + 1
	goto aP
q:
	de = Fn10005(m, G)
	a = m.M
	R = de
	goto p
aH:
	G = base.F64_convert_i32_s(int32(10) << (uint(Q) % 32))
	goto aI
aT:
	bD = S + 1
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(bD)
	as = bD
	goto aO
r:
	by = C + 1
	goto aM
aN:
	bC = ar + C>>3*20 + C<<1&14
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if dh == 0 {
		goto aT
	}
	goto r
aQ:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bF+D>>3*20+D<<1&14))))
	au = dl
	goto aR
aA:
	if N == 1 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[64]))
	bM = N * 24
	bN = bL + bM
	bO = d + bN
	q = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+6)))
	if 11 < uint32(q) {
		goto aU
	}
	if q == 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	ay = d + du + 8
	az = 0
aV:
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dv == f {
		goto aW
	}
	bP = az + 1
	if q != bP {
		ay = ay + 12
		az = bP
		goto aV
	}
	goto a
s:
	dG = *(*int32)(unsafe.Add(a, uint32(d+b8+bM)+8))
	b9 = d + dG + Y*12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == base.I32_trunc_sat_f64_u(g) {
		Z = Y
		goto g
	}
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(b9+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(ca)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	dH = Fn10130(m, b+160, b+144)
	a = m.M
	if dH == 0 {
		goto a
	}
	Z = Y
	goto g
aW:
	Y = az + 1
	b8 = bL
	goto s
aU:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = r + bN
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	U = 32
aX:
	V = U << 1
	if U < q<<1 {
		U = V
		goto aX
	}
	aB = U + -1
	if bQ != 0 {
		bY = bQ
		goto aY
	}
	if uint32(V) < 8193 {
		goto aZ
	}
	dw = Fn10019(m, V, 0)
	a = m.M
	E = dw
i:
	bT = 2147483647
	if uint32(E) < uint32(bT) {
		goto a0
	}
	X = bT
a1:
	if q < 1 {
		goto a2
	}
	aD = 0
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(r+bR+8+aD*12)))
	bU = dC
a4:
	bV = bU & aB
	bW = 1
	bX = r + X + bV<<(uint(bW)%32)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if dD != 0 {
		bU = bV + bW
		goto a4
	}
	aE = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(aE)
	if aE < q {
		aD = aE
		goto a3
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = X
	bY = X
aY:
	bZ = r + bY
	b0 = f & aB
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+b0<<1))))
	if b1 == 0 {
		goto t
	}
	b2 = b1
	b3 = b0
a5:
	b4 = b2 & 65535
	dE = *(*int32)(unsafe.Add(a, uint32(r+bR+-4+b4*12)))
	if dE == f {
		goto a6
	}
	b5 = 1
	b6 = (b3 + b5) & aB
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+b6<<(uint(b5)%32)))))
	if b7 == 0 {
		goto t
	}
	b2 = b7
	b3 = b6
	goto a5
u:
	if aF == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, _consts[64]))
	Y = aF
	b8 = dF
	goto s
aZ:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>3))+uint32(_consts[65]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[66]))))
	aC = bS * 12
	s = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
	dx = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[68])))
	if uint32(dx) <= uint32(s) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67]))) = s + W
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[62]))
	dA = 254
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(s)>>4)))) = uint8(dA)
	if W == dy {
		E = s
		goto i
	}
	base.MemoryFill(m, r+s, int32(0), W)
	E = s
	goto i
a7:
	dB = Fn10019(m, W, 0)
	a = m.M
	E = dB
	goto i
a0:
	X = E
	goto a1
t:
	aF = 0
	goto u
a6:
	aF = b4
	goto u
aw:
	cb = -2147483648
	goto ax
ay:
	cc = 0
	goto az
ah:
	cd = d + dM + t*24 + 8
	goto ai
aj:
	ce = 12
	goto ak
am:
	cg = h<<3 + h&-8 + 8
	goto an
l:
	if base.F64_lt(i, float64(0)) != 0 {
		goto a8
	}
	cu = 2147483647
a9:
	if base.F64_ne(i, i) != 0 {
		goto ba
	}
	cv = cu
bb:
	aN = cv
	goto J
a8:
	cu = -2147483648
	goto a9
ba:
	cv = 0
	goto bb
m:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bc
	}
	cw = 2147483647
bd:
	if base.F64_ne(w, w) != 0 {
		goto be
	}
	cx = cw
bf:
	aO = cx
	goto K
bc:
	cw = -2147483648
	goto bd
be:
	cx = 0
	goto bf
bg:
	en = *(*int32)(unsafe.Add(a, _consts[64]))
	eo = *(*int32)(unsafe.Add(a, uint32(l+en+cD*24)+8))
	cE = cA
	cF = l + eo + 8
	goto O
M:
	cA = 12
	cB = k << 3
	cC = l + cB + k&-8 + cy
	*(*int32)(unsafe.Add(a, uint32(cC+cA))) = aO
	*(*int32)(unsafe.Add(a, uint32(cC+8))) = aN
	ek = *(*int32)(unsafe.Add(a, uint32(u)+12))
	el = 255
	*(*uint8)(unsafe.Add(a, uint32(l+ek+k+cB&-64))) = uint8(el)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if cD != 0 {
		goto bg
	}
	goto N
v:
	eE = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(c)>>4)))) = uint8(ev)
	goto c
S:
	if c&8191 != 0 {
		goto c
	}
	goto v
R:
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[69]))
	aQ = ez + aP*12
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	if eA&8 == ey {
		cN = aP
		goto bh
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	cN = eB
bh:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	eD = base.I32_rem_u_s(c-cN<<13, eC)
	if eD == 0 {
		goto v
	}
	goto c
w:
	eU = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(c)>>4)))) = uint8(eL)
	goto b
W:
	if c&8191 != 0 {
		goto b
	}
	goto w
V:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[69]))
	aS = eP + aR*12
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if eQ&8 == eO {
		cT = aR
		goto bi
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cT = eR
bi:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	eT = base.I32_rem_u_s(c-cT<<13, eS)
	if eT == 0 {
		goto w
	}
	goto b
	goto b
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dd, b, de, df, G, ae, aY, n, H, af, aZ, a0, a1, a2, w, ag int32
	var a3, ah, a4, a5, a6, a7, I, ai, x, a8, a9, ba, aj, ak, bb, bc int32
	var bd, be, bf, al, bg, J, bh, dg, bi, am, K, dh, bj, an, bk, bl int32
	var y, bm, bn, f, c, d, e, L, di, ao, z, bo, bp, bq, br, N int32
	var bs, dj, dk, bt, bu, A, ap, dl, bv, dm, bw, bx, dn, by, O, do int32
	var aq, ar, P, bz, bA, dp, Q, as, R, dq, bB, B, bC, bD, dr, bE int32
	var bF, ds, bG, at, dt, du, bH, au, bI, bJ, C, bK, dv, dw, av, aw int32
	var ax, dx, bL, dy, o, dz, bM, dA, dB, dC, S, ay, dD, dE, bN, bO int32
	var bP, bQ, bR, p, dF, az, aA, dG, bS, q, aB, bT, bU, T, U, aC int32
	var dH, bV, V, aD, r, dI, dJ, dK, dL, dM, D, bW, W, aE, dN, bX int32
	var bY, bZ, b0, dO, aF, b1, b2, b3, b4, b5, b6, b7, dP, b8, b9, ca int32
	var aG, dQ, X, cb, dR, cc, cd, dS, ce, cf, aH, dT, dU, Y, h, Z int32
	var cg, ch, dV, dW, ci, cj, dX, ck, dY, dZ, cl, cm, cn, aI, d0, aJ int32
	var co, cp, cq, d1, d2, cr, aK, d3, d4, E, aa, i, aL, cs, d5, d6 int32
	var d7, d8, d9, ea, ct, eb, aM, cu, aN, ab, ac, ec, cv, ed, cw, ee int32
	var ef, cx, eg, cy, cz, eh, cA, cB, ei, ej, ek, cC, aO, el, em, en int32
	var eo, ep, cD, s, cE, cF, cG, aP, cH, cI, aQ, eq, j, t, er, es int32
	var et, cJ, eu, cK, cL, cM, cN, ev, ew, cO, ex, ey, ez, cP, cQ, cR int32
	var cS, eA, eB, cT, cU, eC, cV, cW, eD, eE, eF, cX, eG, eH, aR, eI int32
	var eJ, eK, aS, eL, eM, cY, eN, eO, eP, eQ, eR, cZ, c0, eS, c1, c2 int32
	var eT, eU, eV, c3, eW, eX, aT, eY, eZ, e0, aU, e1, e2, c4, e3, e4 int32
	var e5 int32
	var e6, e7, e8, e9, k, aV, c5, fa, fb, fc, fd, c6, c7, fe, ff, c8 int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, c9, fs, ft, fu int64
	var fv, da int64
	var g, ad, fw, F, u, db, aW, fx, aX, dc, l, v float64
	_, _, _ = d6, em, es
	dd = m.G0
	b = dd - 224
	m.G0 = b
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if de == 7 {
		goto z
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e7
	Fn9295(m, b+208, b+160)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto i
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = e9
z:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = base.I32_wrap_i64(k)
	if G == 5 {
		f = 0
		goto j
	}
	ae = base.I32_trunc_sat_f64_u(g)
	aY = 2147483647
	if uint32(ae) < uint32(aY) {
		goto A
	}
	n = aY
B:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(H+ae)))
	if G != 67 {
		goto C
	}
	aZ = 1
	a0 = af << (uint(aZ) % 32)
	if aZ <= a0 {
		goto D
	}
	y = 374761393
g:
	bm = (int32(uint32(y)>>15) ^ y) * -2048144777
	bn = (int32(uint32(bm)>>13) ^ bm) * -1028477379
	f = int32(uint32(bn)>>16) ^ bn
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ad)
	if c == 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + c
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if L != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = di * 20
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = ao + z
	if G != 5 {
		goto F
	}
	if ao < 1 {
		goto a
	}
	bp = base.I32_trunc_sat_f64_u(g)
	bq = 2147483647
	if uint32(bp) < uint32(bq) {
		goto G
	}
	br = bq
H:
	N = z
I:
	bs = d + N
	dj = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if dj != br {
		goto J
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bs+18))))
	if dk&255 == 5 {
		o = N
		goto d
	}
J:
	bt = N + 20
	if bt < bo {
		N = bt
		goto I
	}
a:
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fl
	dT = Fn9137(m, b+16, b, f, 15)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto i
	}
	l = float64(0)
	s = dT
	cE = 0
K:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aP = base.I32_trunc_sat_f64_s(l)
L:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aQ = base.I32_trunc_sat_f64_s(v)
M:
	eq = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	t = j + c
	er = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if er&16 == eq {
		goto N
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = et + 1
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if eu != 0 {
		goto O
	}
	cK = j + s*20 + cJ
	*(*int32)(unsafe.Add(a, uint32(cK+12))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cK+8))) = aP
P:
	ex = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cP = 20
	cQ = j + ex
Q:
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+cP*s)))
	cS = int32(uint32(cR)>>3) & 252
	eA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58]))) = int32(int64(int32(1)<<(uint(cR)%32)) | int64(eA))
	if cE == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	eB = 0
	cT = *(*int32)(unsafe.Add(a, _consts[59]))
	if cT == eB {
		goto c
	}
	cU = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cT) {
		goto R
	}
	eC = *(*int32)(unsafe.Add(a, _consts[60]))
	cV = int32(uint32(c) >> 5)
	cW = eC + cV&134217472 + cV&224
	fs = *(*int64)(unsafe.Add(a, uint32(cW)))
	ft = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if fs&(int64(1)<<(uint(base.I64_extend_i32_u(cU))%64))&(ft^-1) == 0 {
		goto S
	}
R:
	eD = *(*int32)(unsafe.Add(a, _consts[61]))
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(c)>>9)))) = uint8(eE)
S:
	eF = *(*int32)(unsafe.Add(a, _consts[62]))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(eF+cU))))
	if cX == 7 {
		goto c
	}
	if cX == 246 {
		goto c
	}
	eG = 7
	eH = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = int32(uint32(c) >> 13)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+aR))))
	switch eI + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
c:
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(eQ) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	eR = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if cZ == eR {
		goto b
	}
	c0 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cZ) {
		goto V
	}
	eS = *(*int32)(unsafe.Add(a, _consts[60]))
	c1 = int32(uint32(c) >> 5)
	c2 = eS + c1&134217472 + c1&224
	fu = *(*int64)(unsafe.Add(a, uint32(c2)))
	fv = *(*int64)(unsafe.Add(a, uint32(c2)+16))
	if fu&(int64(1)<<(uint(base.I64_extend_i32_u(c0))%64))&(fv^-1) == 0 {
		goto W
	}
V:
	eT = *(*int32)(unsafe.Add(a, _consts[61]))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(c)>>9)))) = uint8(eU)
W:
	eV = *(*int32)(unsafe.Add(a, _consts[62]))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(eV+c0))))
	if c3 == 7 {
		goto b
	}
	if c3 == 246 {
		goto b
	}
	eW = 7
	eX = *(*int32)(unsafe.Add(a, _consts[63]))
	aT = int32(uint32(c) >> 13)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+aT))))
	switch eY + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
b:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	m.G0 = b + 224
	return
i:
	return
A:
	n = ae
	goto B
C:
	al = af + n
	if af < 4 {
		am = 374761393
		K = n
		goto Z
	}
	bg = 374761393
	J = n
aa:
	bh = J + 4
	dg = *(*int32)(unsafe.Add(a, uint32(H+4+J)))
	bi = base.I32_rotl(dg*-1028477379+bg, int32(17)) * 668265263
	if J+8 <= al {
		bg = bi
		J = bh
		goto aa
	}
	am = bi
	K = bh
Z:
	if al == K {
		an = am
		goto ab
	}
	dh = *(*int32)(unsafe.Add(a, uint32(H+K)+4))
	bj = -1
	an = base.I32_rotl(dh&int32(int64(bj<<(uint((al-K)<<3)%32))^int64(bj))*-1028477379+am, int32(17)) * 668265263
ab:
	bk = (int32(uint32(an)>>15) ^ an) * -2048144777
	bl = (int32(uint32(bk)>>13) ^ bk) * -1028477379
	f = int32(uint32(bl)>>16) ^ bl
	goto j
D:
	a1 = a0 + n
	a2 = 0
	w = n + 2
	ag = a2
	a3 = a2
	ah = 374761393
ac:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(H+w+2))))
	a5 = int32(int64(a4&255<<(uint(ag)%32)) | int64(a3))
	a6 = ag + 8
	if a6 != 32 {
		I = a6
		ai = a5
		x = ah
		goto ad
	}
	a7 = 0
	I = a7
	ai = a7
	x = base.I32_rotl(a5*-1028477379+ah, int32(17)) * 668265263
ad:
	a8 = int32(uint32(a4) >> 8)
	if a8 == 0 {
		aj = I
		ak = ai
		goto ae
	}
	a9 = int32(int64(a8<<(uint(I)%32)) | int64(ai))
	ba = I + 8
	if ba == 32 {
		goto af
	}
	aj = ba
	ak = a9
ae:
	if a1 <= w {
		goto ag
	}
	bd = aj
	be = ak
	bf = x
ah:
	w = w + 2
	ag = bd
	a3 = be
	ah = bf
	goto ac
ag:
	if aj == 0 {
		y = x
		goto g
	}
	y = base.I32_rotl(ak*-1028477379+x, int32(17)) * 668265263
	goto g
af:
	bb = base.I32_rotl(a9*-1028477379+x, int32(17)) * 668265263
	bc = 0
	if w < a1 {
		bd = bc
		be = bc
		bf = bb
		goto ah
	}
	y = bb
	goto g
f:
	h = Y + -1
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if Z != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = h * 20
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+cg+ch+16))))
	if dV&1 != 0 {
		goto aj
	}
	aO = 0
	aX = float64(0)
m:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if el&16 == 0 {
		goto ak
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = en + 1
ak:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ep = 15
	*(*uint8)(unsafe.Add(a, uint32(d+eo+h*20)+16)) = uint8(ep)
	cD = aO
	dc = aX
al:
	l = dc
	s = h
	cE = base.B2i32(2 < uint32(cD))
	goto K
am:
	Y = ay + 1
	goto f
n:
	if aH != 0 {
		Y = aH
		goto f
	}
	goto a
o:
	if base.F64_lt(u, float64(0)) != 0 {
		goto an
	}
	ce = 2147483647
ao:
	if base.F64_ne(u, u) != 0 {
		goto ap
	}
	cf = ce
aq:
	aH = cf
	goto n
E:
	if G != 5 {
		goto ar
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bM == 0 {
		goto a
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[64]))
	dC = *(*int32)(unsafe.Add(a, uint32(d+dB+L*24)+8))
	S = dC + d + 17
	ay = dA
as:
	dD = *(*int32)(unsafe.Add(a, uint32(S+-5)))
	if dD != base.I32_trunc_sat_f64_u(g) {
		goto at
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dE&255 == 5 {
		goto am
	}
at:
	bN = ay + 1
	if bM != bN {
		S = S + 12
		ay = bN
		goto as
	}
	goto a
d:
	if o == 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-dz), float64(20)), float64(1))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aH = base.I32_trunc_sat_f64_s(u)
	goto n
F:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bu&8 != 0 {
		goto au
	}
	if ao < 1 {
		goto a
	}
	A = z
av:
	ap = d + A
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dl != f {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bv == base.I32_trunc_sat_f64_u(g) {
		o = A
		goto d
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bv)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	fa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fb
	dm = Fn10130(m, b+64, b+48)
	a = m.M
	if dm != 0 {
		o = A
		goto d
	}
aw:
	bw = A + 20
	if bw < bo {
		A = bw
		goto av
	}
	goto a
G:
	br = bp
	goto H
au:
	if bu&32 == 0 {
		goto ax
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	bx = b + 208
	dn = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	fw = *(*float64)(unsafe.Add(a, uint32(b+112)))
	O = by + base.I32_trunc_sat_f64_u(fw)
	do = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aq = by + do
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+19)))
	P = ar & 31
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	bA = int32(1) << (uint(ar) % 32)
	if bA < 16 {
		Q = dn
		goto p
	}
	if 15 < uint32(P) {
		goto ay
	}
	F = base.F64_convert_i32_u(int32(5) << (uint(P) % 32))
az:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(F)
p:
	as = int32(int64(aq) + int64(int32(20)<<(uint(ar)%32)))
	if Q == 0 {
		goto aA
	}
	base.MemoryFill(m, as, int32(0), Q)
aA:
	if bz < 1 {
		goto aB
	}
	R = 0
aC:
	dq = *(*int32)(unsafe.Add(a, uint32(aq+R*20)))
	bB = dq
aD:
	B = bB & int32(int64(int32(2)<<(uint(P)%32))+int64(int32(-1)))
	if bA < 32769 {
		goto aE
	}
	bC = 2
	bD = as + int32(uint32(B)>>(uint(bC)%32))*20 + B<<(uint(bC)%32)&12
	dr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dr != 0 {
		goto r
	}
	bE = R + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	at = bE
aF:
	if at != bz {
		R = at
		goto aC
	}
aB:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(bx))) = c6
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = c6
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	du = dt & 223
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(du)
ax:
	bH = d + z
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+19)))
	bI = int32(int64(bH) + int64(int32(20)<<(uint(au)%32)))
	bJ = f
aG:
	C = bJ & int32(int64(int32(2)<<(uint(au)%32))+int64(int32(-1)))
	if int32(1)<<(uint(au)%32) < 32769 {
		goto aH
	}
	bK = 2
	dv = *(*int32)(unsafe.Add(a, uint32(bI+int32(uint32(C)>>(uint(bK)%32))*20+C<<(uint(bK)%32)&12)))
	av = dv
aI:
	if av == 0 {
		goto a
	}
	aw = z + -20 + av*20
	ax = d + aw
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dx != f {
		goto aJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bL == base.I32_trunc_sat_f64_u(g) {
		o = aw
		goto d
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bL)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	fe = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	dy = Fn10130(m, b+96, b+80)
	a = m.M
	if dy != 0 {
		o = aw
		goto d
	}
aJ:
	bJ = C + 1
	goto aG
q:
	dp = Fn10005(m, F)
	a = m.M
	Q = dp
	goto p
ay:
	F = base.F64_convert_i32_s(int32(10) << (uint(P) % 32))
	goto az
aK:
	bG = R + 1
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(bG)
	at = bG
	goto aF
r:
	bB = B + 1
	goto aD
aE:
	bF = as + B>>3*20 + B<<1&14
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if ds == 0 {
		goto aK
	}
	goto r
aH:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bI+C>>3*20+C<<1&14))))
	av = dw
	goto aI
ar:
	if L == 1 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[64]))
	bP = L * 24
	bQ = bO + bP
	bR = d + bQ
	p = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+6)))
	if 11 < uint32(p) {
		goto aL
	}
	if p == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	az = d + dF + 8
	aA = 0
aM:
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if dG == f {
		goto aN
	}
	bS = aA + 1
	if p != bS {
		az = az + 12
		aA = bS
		goto aM
	}
	goto a
s:
	dR = *(*int32)(unsafe.Add(a, uint32(d+cb+bP)+8))
	cc = d + dR + X*12
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == base.I32_trunc_sat_f64_u(g) {
		Y = X
		goto f
	}
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(cc+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	fg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fh
	dS = Fn10130(m, b+144, b+128)
	a = m.M
	if dS == 0 {
		goto a
	}
	Y = X
	goto f
aN:
	X = aA + 1
	cb = bO
	goto s
aL:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = q + bQ
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	T = 32
aO:
	U = T << 1
	if T < p<<1 {
		T = U
		goto aO
	}
	aC = T + -1
	if bT != 0 {
		b1 = bT
		goto aP
	}
	if uint32(U) < 8193 {
		goto aQ
	}
	dH = Fn10019(m, U, 0)
	a = m.M
	D = dH
h:
	bW = 2147483647
	if uint32(D) < uint32(bW) {
		goto aR
	}
	W = bW
aS:
	if p < 1 {
		goto aT
	}
	aE = 0
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(q+bU+8+aE*12)))
	bX = dN
aV:
	bY = bX & aC
	bZ = 1
	b0 = q + W + bY<<(uint(bZ)%32)
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if dO != 0 {
		bX = bY + bZ
		goto aV
	}
	aF = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(aF)
	if aF < p {
		aE = aF
		goto aU
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = W
	b1 = W
aP:
	b2 = q + b1
	b3 = f & aC
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+b3<<1))))
	if b4 == 0 {
		goto t
	}
	b5 = b4
	b6 = b3
aW:
	b7 = b5 & 65535
	dP = *(*int32)(unsafe.Add(a, uint32(q+bU+-4+b7*12)))
	if dP == f {
		goto aX
	}
	b8 = 1
	b9 = (b6 + b8) & aC
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b2+b9<<(uint(b8)%32)))))
	if ca == 0 {
		goto t
	}
	b5 = ca
	b6 = b9
	goto aW
u:
	if aG == 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[64]))
	X = aG
	cb = dQ
	goto s
aQ:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>3))+uint32(_consts[65]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[66]))))
	aD = bV * 12
	r = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67])))
	dI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	if uint32(dI) <= uint32(r) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[67]))) = r + V
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[62]))
	dL = 254
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(r)>>4)))) = uint8(dL)
	if V == dJ {
		D = r
		goto h
	}
	base.MemoryFill(m, q+r, int32(0), V)
	D = r
	goto h
aY:
	dM = Fn10019(m, V, 0)
	a = m.M
	D = dM
	goto h
aR:
	W = D
	goto aS
t:
	aG = 0
	goto u
aX:
	aG = b7
	goto u
an:
	ce = -2147483648
	goto ao
ap:
	cf = 0
	goto aq
v:
	d1 = *(*int32)(unsafe.Add(a, uint32(d+cp+co)+8))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+d1+cq+16))))
	if d2 == 15 {
		cD = aJ
		dc = aW
		goto al
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	cr = b + 208
	aK = b + 32
	d3 = 0
	d4 = m.G0
	E = d4 - 16
	m.G0 = E
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*float64)(unsafe.Add(a, uint32(aK)))
	i = base.I32_trunc_sat_f64_u(fx)
	aL = aa + i
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+6)))
	if cs == d3 {
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if d5&16 == 0 {
		goto aZ
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = d7 + 1
aZ:
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[64]))
	ea = *(*int32)(unsafe.Add(a, uint32(aa+d9+cs*24)+8))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	fo = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fp
	eb = Fn9161(m, E)
	a = m.M
	if ct == d8 {
		goto a0
	}
	aM = ea
	cu = ct
	aN = eb
a1:
	ab = aa + aN
	ac = aa + aM
	ec = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	cv = 12
	ed = *(*int32)(unsafe.Add(a, uint32(ac+cv)))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ed
	cw = 16
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cw))))
	*(*uint8)(unsafe.Add(a, uint32(ab+cw))) = uint8(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ac+17))))
	*(*uint8)(unsafe.Add(a, uint32(ab+18))) = uint8(ef)
	cx = cu + -1
	if cx != 0 {
		aM = aM + cv
		cu = cx
		aN = aN + 20
		goto a1
	}
a0:
	if i == 0 {
		goto e
	}
	eg = 0
	cy = *(*int32)(unsafe.Add(a, _consts[59]))
	if cy == eg {
		goto e
	}
	cz = int32(uint32(i) >> 4)
	if uint32(i) < uint32(cy) {
		goto a2
	}
	eh = *(*int32)(unsafe.Add(a, _consts[60]))
	cA = int32(uint32(i) >> 5)
	cB = eh + cA&134217472 + cA&224
	fq = *(*int64)(unsafe.Add(a, uint32(cB)))
	fr = *(*int64)(unsafe.Add(a, uint32(cB)+16))
	if fq&(int64(1)<<(uint(base.I64_extend_i32_u(cz))%64))&(fr^-1) == 0 {
		goto a3
	}
a2:
	ei = *(*int32)(unsafe.Add(a, _consts[61]))
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(i)>>9)))) = uint8(ej)
a3:
	ek = *(*int32)(unsafe.Add(a, _consts[62]))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ek+cz))))
	if cC == 7 {
		goto e
	}
	if cC == 246 {
		goto e
	}
	Fn10053(m, i, 7)
	a = m.M
e:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(cr))) = c9
	m.G0 = E + 16
	aO = aJ
	aX = aW
	goto m
w:
	cn = *(*int32)(unsafe.Add(a, uint32(d+cm+cl)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ad
	if cn != 0 {
		goto a4
	}
	aI = 0
a5:
	db = base.F64_convert_i32_s(cn)
	if Z == 0 {
		aO = aI
		aX = db
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[64]))
	aJ = aI
	aW = db
	co = Z * 24
	cp = d0
	cq = h * 12
	goto v
a6:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = dZ
	cm = h<<3 + h&-8 + 8
	goto w
aj:
	cl = cg
	cm = ch + 8
	goto w
ai:
	dW = 0
	ci = *(*int32)(unsafe.Add(a, _consts[64]))
	cj = Z * 24
	dX = *(*int32)(unsafe.Add(a, uint32(d+ci+cj)+8))
	ck = h * 12
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d+dX+ck+16))))
	if dY&1 != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ad
	aJ = dW
	aW = float64(0)
	co = cj
	cp = ci
	cq = ck
	goto v
a4:
	aI = 6
	goto a5
k:
	if base.F64_lt(l, float64(0)) != 0 {
		goto a7
	}
	cF = 2147483647
a8:
	if base.F64_ne(l, l) != 0 {
		goto a9
	}
	cG = cF
ba:
	aP = cG
	goto L
a7:
	cF = -2147483648
	goto a8
a9:
	cG = 0
	goto ba
l:
	if base.F64_lt(v, float64(0)) != 0 {
		goto bb
	}
	cH = 2147483647
bc:
	if base.F64_ne(v, v) != 0 {
		goto bd
	}
	cI = cH
be:
	aQ = cI
	goto M
bb:
	cH = -2147483648
	goto bc
bd:
	cI = 0
	goto be
bf:
	ey = *(*int32)(unsafe.Add(a, _consts[64]))
	ez = *(*int32)(unsafe.Add(a, uint32(j+ey+cO*24)+8))
	cP = cL
	cQ = j + ez + 8
	goto Q
O:
	cL = 12
	cM = s << 3
	cN = j + cM + s&-8 + cJ
	*(*int32)(unsafe.Add(a, uint32(cN+cL))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cN+8))) = aP
	ev = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ew = 255
	*(*uint8)(unsafe.Add(a, uint32(j+ev+s+cM&-64))) = uint8(ew)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if cO != 0 {
		goto bf
	}
	goto P
x:
	eP = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(c)>>4)))) = uint8(eG)
	goto c
U:
	if c&8191 != 0 {
		goto c
	}
	goto x
T:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[69]))
	aS = eK + aR*12
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if eL&8 == eJ {
		cY = aR
		goto bg
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cY = eM
bg:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	eO = base.I32_rem_u_s(c-cY<<13, eN)
	if eO == 0 {
		goto x
	}
	goto c
y:
	e5 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(c)>>4)))) = uint8(eW)
	goto b
Y:
	if c&8191 != 0 {
		goto b
	}
	goto y
X:
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[69]))
	aU = e0 + aT*12
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	if e1&8 == eZ {
		c4 = aT
		goto bh
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	c4 = e2
bh:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	e4 = base.I32_rem_u_s(c-c4<<13, e3)
	if e4 == 0 {
		goto y
	}
	goto b
	goto b
}
func Fn9654(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn8678(m, a+960)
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
	aK = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aK
	W = 0
	aL = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	aM = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aM
	aN = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aP
	Fn9870(m, a+944, a+672, a+656, a+640)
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
	Fn10157(m, a+928, a+624, 1110520, 6338904)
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
	o = *(*int64)(unsafe.Add(b, _consts[72]))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = o
	p = *(*int64)(unsafe.Add(b, _consts[73]))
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
	Fn9870(m, a+3024, a+496, a+480, a+464)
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
	Fn10157(m, a+880, a+448, 1110280, 6339120)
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
	Fn9878(m, a+896, a+432, a+416)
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
	ap = Fn10154(m, a+400, a+384)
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
	Fn9872(m, a+912, a+608)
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
	Fn10157(m, a+3024, a+576, 1110848, 6338976)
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
	ae = Fn10003(m, a+592)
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
	Fn9872(m, a+3024, a+560)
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
	Fn10157(m, a+3024, a+528, 1110856, 6339048)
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
	aj = Fn10003(m, a+544)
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
	al = Fn10003(m, a+512)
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
	Fn10157(m, a+3024, a+368, 1110304, 6339192)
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
	Fn10157(m, a+3024, a+176, 1110384, 6339336)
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
	Fn9878(m, a+3024, a+144, a+128)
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
	Fn10157(m, a+3024, a+112, 1110384, 6339408)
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
	Fn9685(m, a+848, a+96)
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
	Fn8678(m, a+3024)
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
	Fn9674(m, a+3008, a+80, a+64)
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
	Fn9878(m, a+704, a+48, a+32)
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
	aJ = Fn10154(m, a+16, a)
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
	Fn9878(m, a+3024, a+336, a+320)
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
	Fn10157(m, a+3024, a+304, 1110304, 6339264)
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
	Fn9769(m, a+864, a+288)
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
	Fn8678(m, a+3024)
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
	Fn9674(m, a+3008, a+272, a+256)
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
	Fn9878(m, a+752, a+240, a+224)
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
	az = Fn10154(m, a+208, a+192)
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
	ar = Fn10003(m, a+352)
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
	aB = Fn10003(m, a+160)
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
func Fn9683(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ag, a, ah, ai, aj, d, e, ak, al, B, n, am, C, g, an, ao int32
	var ap, D, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, E, h int32
	var F, o, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK, aL, aM, aN, H int32
	var i, I, p, aO, aP, aQ, J, aR, aS, aT, aU, aV, aW int32
	var f, K, L, aX, aY, aZ, a0, N, O, j, a1, q, P, a2, a3, r int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, Q, R, bq, br, bs, bt, k, bu, s, S int64
	var bv, bw, t, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, T, U, bP, bQ, bR, bS, l, bT, u, V, bU int64
	var bV, v, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, W, cg, ch int64
	var c, X, ci, cj, Y, ck, w, cl, Z, aa, cm, cn, ab, co, x, cp float64
	var ac, ad, cq, cr, ae, cs, y, z, af, A float64
	_, _ = ak, aB
	ag = m.G0
	a = ag - 2768
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto k
	}
	ah = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ah-(a+688)) < 131073 {
		goto k
	}
	Fn8678(m, a+688)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f
	K = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
	aX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	Fn9644(m, a+672, a+528, a+512)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = *(*int32)(unsafe.Add(b, uint32(a)+680))
	ak = base.B2i32(e&-129 != 67)
	c = float64(0)
w:
	if e == 72 {
		goto x
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a0
	Fn9872(m, a+2752, a+496)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	N = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = X
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = O
	if N != O {
		goto y
	}
	if base.F64_lt(c, X) == 0 {
		goto f
	}
z:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = c
	if e&-129 != 67 {
		goto A
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bf
	Fn9060(m, a+2752, a+416, a+400)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bh
g:
	aw = *(*int32)(unsafe.Add(b, uint32(a)+648))
	if aw != 72 {
		goto B
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+640))
	ax = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cl))))
	aa = base.F64_convert_i32_u(ax)
C:
	if base.F64_lt(aa, float64(3)) == 0 {
		goto l
	}
b:
	A = float64(0)
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2768
	return
a:
	return
f:
	A = float64(1)
	goto m
y:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bb
	as = Fn10149(m, a+480, a+464)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != -1 {
		goto f
	}
	goto z
x:
	ci = *(*float64)(unsafe.Add(b, uint32(a)+672))
	B = base.I32_trunc_sat_f64_u(ci)
	n = d + B
	am = *(*int32)(unsafe.Add(b, uint32(n)))
	if base.F64_lt(c, base.F64_convert_i32_u(am)) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(an) <= uint32(g) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(ao) <= uint32(g) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(b, uint32(n)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+ap+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	w = base.F64_reinterpret_i64(j)
	r = 1
p:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = w
	goto g
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	C = 0
G:
	g = C
	goto D
F:
	C = -1
	goto G
o:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a7
	Fn9878(m, a+640, a+384, a+368)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(B)
	P = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = P
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a2
	Fn9424(m, a+2752, a+352, g)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	ck = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	w = ck
	r = a3
	goto p
E:
	if j&4398046511104 == 0 {
		goto H
	}
	D = a + 2752
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	Y = cj
	q = a1
I:
	if base.I32_wrap_i64(q) != 0 {
		w = Y
		r = q
		goto p
	}
	goto c
H:
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	q = int64(uint64(j)>>43) & 255
	goto I
A:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bl
	Fn9878(m, a+2752, a+448, a+432)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bn
	goto g
l:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = c
	aB = base.B2i32(e != 72)
	if e != 72 {
		goto J
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	h = base.I32_trunc_sat_f64_u(c)
K:
	if 2147483646 < uint32(h) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto r
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+672))
	F = base.I32_trunc_sat_f64_u(cm)
	o = d + F
	aC = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aC) <= uint32(h) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aD) <= uint32(h) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(o)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+aE+h<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	x = base.F64_reinterpret_i64(k)
	t = 1
s:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = x
h:
	aJ = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if aJ != 72 {
		goto M
	}
	cp = *(*float64)(unsafe.Add(b, uint32(a)+608))
	aK = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cp))))
	ad = base.F64_convert_i32_u(aK)
N:
	if base.F64_gt(ad, float64(8)) != 0 {
		goto b
	}
O:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = c
	if e != 72 {
		goto P
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_u(c)
Q:
	if 2147483646 < uint32(i) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto u
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+672))
	I = base.I32_trunc_sat_f64_u(cq)
	p = d + I
	aO = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aO) <= uint32(i) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aP) <= uint32(i) {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(p)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+aQ+i<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto R
	}
	y = base.F64_reinterpret_i64(l)
	v = 1
v:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = y
i:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cf
	Fn9682(m, a+2752, a+16)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if 1 < uint64(W+-1) {
		goto S
	}
	z = float64(0)
	af = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.F64_gt(af, z)|base.F64_lt(af, z) == 1 {
		goto j
	}
	A = z
	goto m
T:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bt
	az = Fn10149(m, a+320, a+304)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	goto l
B:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bp
	Fn9872(m, a+2752, a+336)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4613937818241073152
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = R
	if Q != R {
		goto T
	}
	aa = Z
	goto C
J:
	if e&-129 != 67 {
		goto U
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bE
	Fn9060(m, a+2752, a+256, a+240)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bG
	goto h
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto V
	}
	E = 0
W:
	h = E
	goto K
V:
	E = -1
	goto W
r:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bA
	Fn9878(m, a+608, a+224, a+208)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
d:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(F)
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	bv = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bv
	Fn9424(m, a+2752, a+192, h)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	co = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	x = co
	t = bw
	goto s
L:
	if k&4398046511104 == 0 {
		goto X
	}
	G = a + 2752
	*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	ab = cn
	s = bu
Y:
	if base.I32_wrap_i64(s) != 0 {
		x = ab
		t = s
		goto s
	}
	goto d
X:
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	s = int64(uint64(k)>>43) & 255
	goto Y
U:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bK
	Fn9878(m, a+2752, a+288, a+272)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bM
	goto h
Z:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bS
	aM = Fn10149(m, a+160, a+144)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 1 {
		goto b
	}
	goto O
M:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bO
	Fn9872(m, a+2752, a+176)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	T = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = 4620693217682128896
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = U
	if T != U {
		goto Z
	}
	ad = ac
	goto N
P:
	if e&-129 != 67 {
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b5
	Fn9060(m, a+2752, a+96, a+80)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b7
	goto i
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ab
	}
	H = 0
ac:
	i = H
	goto Q
ab:
	H = -1
	goto ac
u:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bZ
	Fn9878(m, a+2752, a+64, a+48)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b1
	goto i
e:
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_u(I)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	bU = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bU
	Fn9424(m, a+2752, a+32, i)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cs = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	y = cs
	v = bV
	goto v
R:
	if l&4398046511104 == 0 {
		goto ad
	}
	J = a + 2752
	*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	ae = cr
	u = bT
ae:
	if base.I32_wrap_i64(u) != 0 {
		y = ae
		v = u
		goto v
	}
	goto e
ad:
	ae = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	u = int64(uint64(l)>>43) & 255
	goto ae
aa:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cb
	Fn9878(m, a+2752, a+128, a+112)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cd
	goto i
j:
	c = base.F64_add(c, float64(1))
	goto w
S:
	if W == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a))) = ch
	aW = Fn10003(m, a)
	b = m.M
	if aW == 0 {
		goto b
	}
	goto j
	goto j
}
func Fn9855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var co, fu, b, fv, fw, fx, cp, cq, g, o, k, K, L, fy, aq, aN int32
	var cr, fz, fA, fB, aO, fC, fD, cs, ct, aP, fE, fF, aQ, cu, W, aR int32
	var aS, cv, cw, aT, cx, cy, cz, fG, aU, fH, fI, fJ, fK, aV, fL, fM int32
	var cA, cB, aW, fN, fO, aX, cC, X, aY, aZ, cD, cE, ar, a0, fP, fQ int32
	var cF, cG, a1, fR, fS, a2, cH, Y, a3, a4, cI, cJ, as, at, fT, fU int32
	var fV, fW, cK, fX, a5, fY, fZ, Z, B, d, a6, cL, cM, cN, cO, cP int32
	var cQ, cR, a7, a8, au, aa, a9, ba, f0, cS, n, C, e, f, ab, bb int32
	var f1, cT, cU, bc, f2, cV, cW, c, N, ac, f3, O, s, cX, cY, f4 int32
	var f5, f6, bd, f7, f8, cZ, c0, be, f9, ga, bf, c1, ad, bg, bh, c2 int32
	var c3, bi, c4, c5, c6, gb, av, gc, bj, bk, bl, c7, gd, c8, c9, bm int32
	var ge, gf, bn, da, ae, bo, bp, db, dc, gg, gh, bq, br, aw, gi, dd int32
	var de, df, dg, dh, di, ax, gj, gk, gl, gm, gn, x, bs, dj, dk, dl int32
	var dm, dn, ay, do, t, gp, y, dp, dq, dr, ds, bt, q, bu, dt, az int32
	var du, aA, dv, dw, bv, dx, dy, dz, aB, aC, af, gq, P, dA, bw, gr int32
	var bx, dB, dC, z, by, Q, bz, gs, gt, dD, dE, bA, gu, gv, bB, dF int32
	var ag, bC, bD, dG, dH, bE, gw, R, bF, dI, ah, aD, bG, bH, dJ, dK int32
	var dL, gx, dM, gy, dN, dO, aE, dP, dQ, bI, aF, dR, dS, gz, dT, dU int32
	var D, gA, ai, dV, dW, dX, dY, dZ, gB, d0, bJ, gC, bK, d1, S, bL int32
	var aG, bM, gD, gE, d2, d3, bN, gF, gG, bO, d4, aj, bP, bQ, d5, d6 int32
	var bR, gH, bS, d7, d8, d9, aH, bT, gI, gJ, ea, eb, bU, gK, gL, bV int32
	var ec, ak, bW, bX, ed, ee, bY, gM, bZ, gN, gO, ef, eg, b0, gP, gQ int32
	var b1, eh, al, b2, b3, ei, ej, ek, gR, aI, am, aJ, u, r, el, em int32
	var en, gS, gT, h, i, j, gU, gV, b4, b5, b6, b7, eo, ep, E, F int32
	var G, eq, T, an, H, I, er, aK, b8, es, et, gW, eu, ev, ew, gX int32
	var ex, aL, b9, ey, ez, gY, eA, eB, eC, gZ, eD, U, V int32
	var l, g0, ca, eE, eF, eG, eH, g1, g2, g3, cb, eI, eJ, eK, eL, g4 int64
	var cc, eM, eN, eO, eP, g5, g6, g7, cd, eQ, eR, eS, eT, g8, g9, ce int64
	var ao, ha, cf, eU, eV, eW, eX, hb, ap, hc, hd, J, p, v, cg, eY int64
	var eZ, e0, e1, he, hf, hg, e2, e3, ch, e4, A, ci, e5, e6, e7, e8 int64
	var e9, hh, aM, hi, hj, fa, w, hk, cj, fb, fc, fd, fe, hl, ck, ff int64
	var fg, fh, fi, hm, cl, fj, fk, fl, fm, hn, cm, fn, fo, fp, fq, ho int64
	var hp, fr, hq, cn, fs, ft int64
	_, _, _, _ = fw, f1, f2, f3
	co = 0
	fu = m.G0
	b = fu - 320
	m.G0 = b
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fv != 0 {
		goto T
	}
	fw = Fn9844(m, l0)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fx == 0 {
		eD = b
		goto U
	}
T:
	cp = b + 32
	cq = cp | 10
	g = l1
	o = l2
	k = 0
	l = 0
	K = co
	L = co
d:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fy {
	case 0:
		U = b
		V = k
		goto g
	default:
	case 9, 10, 11, 12, 13, 32:
		goto V
	case 37:
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fH - fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fK != 37 {
		goto Y
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aV == fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ar = fM
aa:
	if uint32(ar+-9) < 5 {
		goto q
	}
	if ar == 32 {
		goto q
	}
	as = g + 1
	at = ar
r:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == fT {
		goto ab
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g5 < 0 {
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU + -1
ac:
	if -1 < at {
		U = b
		V = k
		goto g
	}
	if k != 0 {
		U = b
		V = k
		goto g
	}
	eD = b
U:
	U = eD
	V = -1
g:
	m.G0 = U + 320
	return V
h:
	if an == 0 {
		U = b
		V = T
		goto g
	}
	if H == 0 {
		goto s
	}
	fs = *(*int64)(unsafe.Add(a, uint32(H+-8)))
	er = int32(1) << (uint(base.I32_wrap_i64(fs)) % 32)
	aK = H - er
	b8 = int32(int64(base.I32_wrap_i64(int64(uint64(fs)>>5))) + int64(er))
	if 32768 < uint32(b8+4) {
		goto ad
	}
	es = 32 - base.I32_clz(b8+3)
	et = es & 65535 << 2
	gW = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(es)&65535)%64))+-4))) = gW
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[74]))) = aK
ae:
	if I == 0 {
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	ex = int32(1) << (uint(base.I32_wrap_i64(ft)) % 32)
	aL = I - ex
	b9 = int32(int64(base.I32_wrap_i64(int64(uint64(ft)>>5))) + int64(ex))
	if 32768 < uint32(b9+4) {
		goto af
	}
	ey = 32 - base.I32_clz(b9+3)
	ez = ey & 65535 << 2
	gY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ey)&65535)%64))+-4))) = gY
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[74]))) = aL
ag:
	U = b
	V = T
	goto g
e:
	if k != 0 {
		goto ah
	}
	eq = -1
ai:
	T = eq
	an = E
	H = F
	I = G
	goto h
u:
	ep = 0
	E = 1
	F = ep
	G = ep
	goto e
v:
	E = n
	F = eo
	G = z
	goto e
aj:
	eo = 0
	goto v
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	au = Z
	aa = 0
	a9 = a6
al:
	if a9&255 == 109 {
		goto am
	}
	cS = a9
	n = 0
	C = au
	e = K
	f = L
an:
	ab = C + 1
	switch cS&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto ao
	default:
		E = n
		F = e
		G = f
		goto e
	case 11:
		goto ap
	case 39:
		goto aq
	case 41:
		c = ab
		N = 3
		goto f
	case 43:
		goto ar
	case 51, 57:
		goto as
	}
at:
	cK = aU + -48
	if 9 < uint32(cK) {
		goto w
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fX != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	if 49 < uint32(aU) {
		goto au
	}
	a5 = o
av:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5 + 4
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = g + 3
	B = o
	d = fY
	goto n
aw:
	Z = g + 2
	B = o
	d = 0
	goto n
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch aU + -37 {
	case 0:
		goto X
	default:
		goto at
	case 5:
		goto aw
	}
V:
	aq = g
x:
	aN = aq + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(cr+-9) < 5 {
		aq = aN
		goto x
	}
	if cr == 32 {
		aq = aN
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fz - fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aO == fC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = fD
ay:
	if uint32(aT+-9) < 5 {
		goto y
	}
	if aT == 32 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g1 < 0 {
		cz = cx
		goto az
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	cz = cy
az:
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = aq + 1
	l = g2 + l + base.I64_extend_i32_s(cz-fG)
	goto d
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ca = g0 + base.I64_extend_i32_s(cs-ct)
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eE == 0 {
		goto aA
	}
	if eE <= ca {
		aQ = cs
		cu = ct
		goto aB
	}
aA:
	aP = Fn9845(m, l0)
	a = m.M
	if -1 < aP {
		goto aC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = fE
	cu = fF
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ca + base.I64_extend_i32_s(cu-aQ)
	cw = -1
aD:
	aT = cw
	goto ay
aC:
	eF = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eG == 0 {
		aS = aR
		goto z
	}
	eH = eG - eF
	if base.I64_extend_i32_s(aR-W) <= eH {
		aS = aR
		goto z
	}
	aS = W + base.I32_wrap_i64(eH)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eF + base.I64_extend_i32_s(cv-W)
	if uint32(cv) < uint32(W) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(W+-1))) = uint8(aP)
aE:
	cw = aP
	goto aD
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a0 == fP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	as = g
	at = fQ
	goto r
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cb = g3 + base.I64_extend_i32_s(cA-cB)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eI == 0 {
		goto aG
	}
	if eI <= cb {
		aX = cA
		cC = cB
		goto aH
	}
aG:
	aW = Fn9845(m, l0)
	a = m.M
	if -1 < aW {
		goto aI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = fN
	cC = fO
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cb + base.I64_extend_i32_s(cC-aX)
	cE = -1
aJ:
	ar = cE
	goto aa
aI:
	eJ = cb + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK == 0 {
		aZ = aY
		goto A
	}
	eL = eK - eJ
	if base.I64_extend_i32_s(aY-X) <= eL {
		aZ = aY
		goto A
	}
	aZ = X + base.I32_wrap_i64(eL)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eJ + base.I64_extend_i32_s(cD-X)
	if uint32(cD) < uint32(X) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(X+-1))) = uint8(aW)
aK:
	cE = aW
	goto aJ
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = g4 + base.I64_extend_i32_s(cF-cG)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eM == 0 {
		goto aL
	}
	if eM <= cc {
		a2 = cF
		cH = cG
		goto aM
	}
aL:
	a1 = Fn9845(m, l0)
	a = m.M
	if -1 < a1 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = fR
	cH = fS
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cc + base.I64_extend_i32_s(cH-a2)
	cJ = -1
aO:
	as = g
	at = cJ
	goto r
aN:
	eN = cc + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eO == 0 {
		a4 = a3
		goto B
	}
	eP = eO - eN
	if base.I64_extend_i32_s(a3-Y) <= eP {
		a4 = a3
		goto B
	}
	a4 = Y + base.I32_wrap_i64(eP)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eN + base.I64_extend_i32_s(cI-Y)
	if uint32(cI) < uint32(Y) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(Y+-1))) = uint8(a1)
aP:
	cJ = a1
	goto aO
ab:
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = as + 1
	l = g6 + l + base.I64_extend_i32_s(fV-fW)
	goto d
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = g + 1
	B = o + 4
	d = fZ
	goto n
au:
	a5 = o + cK<<2 + -4
	goto av
ak:
	cL = Z
	cM = 0
	cN = a6
aQ:
	cO = 10
	cP = 255
	cQ = -48
	cR = cM*cO + cN&cP + cQ
	a7 = cL + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((a8+cQ)&cP) < uint32(cO) {
		cL = a7
		cM = cR
		cN = a8
		goto aQ
	}
	au = a7
	aa = cR
	a9 = a8
	goto al
am:
	ba = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cS = f0
	n = base.B2i32(d != ba)
	C = au + 1
	e = ba
	f = ba
	goto an
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f3 = base.B2i32(ac&47 == 3)
	if ac&47 == 3 {
		goto aR
	}
	O = N
aS:
	if ac&47 == 3 {
		goto aT
	}
	s = ac
aU:
	switch s + -91 {
	case 0:
		ce = l
		av = aa
		goto C
	default:
	case 8:
		goto aV
	case 19:
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(f4 - f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f6
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bd == f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd + 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bi = f8
aY:
	if uint32(bi+-9) < 5 {
		goto D
	}
	if bi == 32 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g8 < 0 {
		c6 = c4
		goto aZ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	c6 = c5
aZ:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ce = g9 + l + base.I64_extend_i32_s(c6-gb)
	av = aa
C:
	ao = base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ao
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(gc - bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		bl = bk
		goto E
	}
	if base.I64_extend_i32_s(bk-bj) <= ao {
		bl = bk
		goto E
	}
	bl = bj + base.I32_wrap_i64(ao)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bl
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c7 == gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7 + 1
a1:
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if hb < 0 {
		goto a2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg + -1
a2:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto a3
	default:
		h = e
		i = f
		j = c
	case 23, 47, 55:
		ax = 16
		goto j
	case 26, 34, 50:
		goto a4
	case 35, 52:
		goto a5
	case 40:
		goto a6
	case 46:
		goto a7
	}
a:
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = k + base.B2i32(d != 0)
	cn = hq + ce + base.I64_extend_i32_s(gU-gV)
	b5 = h
	b6 = i
	b7 = j
F:
	g = b7 + 1
	o = B
	k = b4
	l = cn
	K = b5
	L = b6
	goto d
ao:
	c = C
	N = 0
	goto f
ap:
	c = ab
	N = 2
	goto f
as:
	c = ab
	N = 1
	goto f
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f2 = base.B2i32(bc == 108)
	if bc == 108 {
		goto a8
	}
	cV = ab
a9:
	if bc == 108 {
		goto ba
	}
	cW = 1
bb:
	c = cV
	N = cW
	goto f
aq:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f1 = base.B2i32(bb == 104)
	if bb == 104 {
		goto bc
	}
	cT = ab
bd:
	if bb == 104 {
		goto be
	}
	cU = -1
bf:
	c = cT
	N = cU
	goto f
bc:
	cT = C + 2
	goto bd
be:
	cU = -2
	goto bf
a8:
	cV = C + 2
	goto a9
ba:
	cW = 3
	goto bb
aR:
	O = 1
	goto aS
aW:
	if d == 0 {
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	}
	switch O + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	case 5:
		goto bj
	}
aV:
	cX = 1
	if cX < aa {
		goto bk
	}
	cY = cX
bl:
	ce = l
	av = cY
	goto C
aT:
	s = ac | 32
	goto aU
bk:
	cY = aa
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bi:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bh:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
aX:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = g7 + base.I64_extend_i32_s(cZ-c0)
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eQ == 0 {
		goto bm
	}
	if eQ <= cd {
		bf = cZ
		c1 = c0
		goto bn
	}
bm:
	be = Fn9845(m, l0)
	a = m.M
	if -1 < be {
		goto bo
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = f9
	c1 = ga
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cd + base.I64_extend_i32_s(c1-bf)
	c3 = -1
bp:
	bi = c3
	goto aY
bo:
	eR = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eS == 0 {
		bh = bg
		goto G
	}
	eT = eS - eR
	if base.I64_extend_i32_s(bg-ad) <= eT {
		bh = bg
		goto G
	}
	bh = ad + base.I32_wrap_i64(eT)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bh
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eR + base.I64_extend_i32_s(c2-ad)
	if uint32(c2) < uint32(ad) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+-1))) = uint8(be)
bq:
	c3 = be
	goto bp
a0:
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cf = ha + base.I64_extend_i32_s(c8-c9)
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eU == 0 {
		goto br
	}
	if eU <= cf {
		bn = c8
		da = c9
		goto bs
	}
br:
	bm = Fn9845(m, l0)
	a = m.M
	if -1 < bm {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = ge
	da = gf
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cf + base.I64_extend_i32_s(da-bn)
	dc = -1
bu:
	if dc < 0 {
		E = n
		F = e
		G = f
		goto e
	}
	goto a1
bt:
	eV = cf + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eW == 0 {
		bp = bo
		goto H
	}
	eX = eW - eV
	if base.I64_extend_i32_s(bo-ae) <= eX {
		bp = bo
		goto H
	}
	bp = ae + base.I32_wrap_i64(eX)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bp
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eV + base.I64_extend_i32_s(db-ae)
	if uint32(db) < uint32(ae) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(ae+-1))) = uint8(bm)
bv:
	dc = bm
	goto bu
o:
	gq = base.B2i32(s != 99)
	if s != 99 {
		goto bw
	}
	P = av + 1
bx:
	if O != 1 {
		goto by
	}
	if n == 0 {
		dB = d
		goto bz
	}
	dA = P << 2
	bw = Fn8672(m, dA+16, 4)
	a = m.M
	if bw == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(dA)<<5 | 4
	bx = bw + 16
bB:
	if bx == 0 {
		goto u
	}
	dB = bx
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	dC = 0
	z = dB
	by = P
bC:
	Q = dC
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bz == gs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bE = gt
bE:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bE+1))))
	if gw == 0 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bE)
	R = b + 28
	bF = b + 27
	dI = b + 304
	if dI != 0 {
		goto bG
	}
	ah = 35128732
bH:
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bF != 0 {
		goto bI
	}
	if aD != 0 {
		goto k
	}
	D = 0
i:
	if D == -2 {
		goto p
	}
	if D == -1 {
		goto aj
	}
	if z == 0 {
		ai = Q
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z+Q<<2))) = gA
	ai = Q + 1
bJ:
	if n == 0 {
		Q = ai
		goto p
	}
	if ai != by {
		Q = ai
		goto p
	}
	dV = 1
	dW = by<<(uint(dV)%32) | dV
	dX = Fn8674(m, z, dW<<2)
	a = m.M
	if dX != 0 {
		dC = ai
		z = dX
		by = dW
		goto bC
	}
	E = 1
	F = 0
	G = z
	goto e
I:
	q = dd
	bu = ds
J:
	switch bu {
	case 0:
		goto bK
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 45 {
		goto bL
	}
	if az == 0 {
		E = n
		F = e
		G = f
		goto e
	}
	if az != 93 {
		aB = q
		aC = az
		goto l
	}
	af = q
	goto o
bM:
	ds = 1
	bt = aw ^ 1
	goto I
a3:
	Fn9850(m, b, l0, O, 0)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hd == 0-base.I64_extend_i32_s(gl-gm) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = e
		i = f
		j = c
		goto a
	}
j:
	ap = Fn9849(m, l0, ax, 0, -1)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0-base.I64_extend_i32_s(gj-gk) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if s != 112 {
		goto K
	}
	if d == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
a6:
	ax = 0
	goto j
a5:
	ax = 10
	goto j
a7:
	ax = 8
	goto j
a4:
	switch s + -99 {
	case 0, 16:
		goto bQ
	default:
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = base.B2i32(br == 94)
	base.MemoryFill(m, b+32, aw, int32(257))
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gi)
	if br == 94 {
		goto bR
	}
	dd = c + 1
bS:
	if br == 94 {
		goto bT
	}
	de = 1
bU:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+de))))
	if df == 45 {
		goto bV
	}
	if df == 93 {
		goto bW
	}
	goto bM
bQ:
	base.MemoryFill(m, b+32, int32(255), int32(257))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gh)
	if s != 115 {
		af = c
		goto o
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*uint8)(unsafe.Add(a, uint32(cq)+4)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bq)
	af = c
	goto o
bR:
	dd = c + 2
	goto bS
L:
	ds = 0
	bt = di
	goto I
bW:
	dh = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(dh)
	di = dh
	goto L
bV:
	dg = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dg)
	di = dg
	goto L
bT:
	de = 2
	goto bU
K:
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	switch O + 2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2, 3:
		goto bZ
	default:
		h = e
		i = f
		j = c
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	h = e
	i = f
	j = c
	goto a
bZ:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
bY:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	h = e
	i = f
	j = c
	goto a
bX:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	h = e
	i = f
	j = c
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	h = e
	i = f
	j = c
	goto a
bO:
	gp = m.G0
	y = gp - 32
	m.G0 = y
	A = J & 9223372036854775807
	if uint64(A+-4899634919602388992) <= uint64(A+-4323737117252386816) {
		goto b0
	}
	ci = int64(uint64(p)>>60) | A<<4
	e5 = p & 1152921504606846975
	if uint64(e5) <= 576460752303423488 {
		goto b1
	}
	w = ci + 4611686018427387905
b:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_reinterpret_i64(w | J&int64(-9223372036854775807-1))
	h = e
	i = f
	j = c
	goto a
bN:
	gn = m.G0
	x = gn - 32
	m.G0 = x
	v = J & 9223372036854775807
	if uint64(v+-4647433340469641216) <= uint64(v+-4575938696385134592) {
		goto b2
	}
	bs = base.I32_wrap_i64(int64(uint64(v) >> 25))
	cg = v & 33554431
	eY = 16777216
	if cg == eY {
		goto b3
	}
	dj = base.B2i32(uint64(eY) < uint64(cg))
b4:
	if dj == 0 {
		goto b5
	}
	t = bs + 1073741825
c:
	m.G0 = x + 32
	*(*float32)(unsafe.Add(a, uint32(d))) = base.F32_reinterpret_i32(t | base.I32_wrap_i64(int64(uint64(J)>>32))&-2147483648)
	h = e
	i = f
	j = c
	goto a
b2:
	eZ = 9223090561878065152
	if v == eZ {
		goto b6
	}
	dl = base.B2i32(uint64(eZ) < uint64(v))
b7:
	if dl != 0 {
		goto b8
	}
	if uint64(v) <= 4647433340469641215 {
		goto b9
	}
	t = 2139095040
	goto c
b5:
	dk = bs + 1073741824
	if p|(cg^16777216) != 0 {
		t = dk
		goto c
	}
	t = dk + bs&1
	goto c
b3:
	dj = base.B2i32(p != 0)
	goto b4
b8:
	t = base.I32_wrap_i64(int64(uint64(v)>>25))&4194303 | 2143289344
	goto c
b6:
	dl = base.B2i32(p != 0)
	goto b7
b9:
	dm = base.I32_wrap_i64(int64(uint64(v) >> 48))
	dn = 16257 - dm
	if !(uint32(dn) <= 112) {
		t = 0
		goto c
	}
	e0 = J&281474976710655 | 281474976710656
	Fn17984(m, x+16, p, e0, (dm+-1)&127)
	a = m.M
	Fn17983(m, x, p, e0, dn)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(int64(uint64(e1) >> 25))
	he = *(*int64)(unsafe.Add(a, uint32(x)))
	hf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	e2 = 0
	e3 = he | base.I64_extend_i32_u(base.B2i32(hf|hg != e2))
	ch = e1 & 33554431
	e4 = 16777216
	if ch == e4 {
		goto ca
	}
	do = base.B2i32(uint64(ch) < uint64(e4))
cb:
	if do == 0 {
		t = ay + 1
		goto c
	}
	if e3|(ch^16777216) != 0 {
		t = ay
		goto c
	}
	t = ay&1 + ay
	goto c
ca:
	do = base.B2i32(e3 == e2)
	goto cb
b0:
	e7 = 9223090561878065152
	if A == e7 {
		goto cc
	}
	dp = base.B2i32(uint64(e7) < uint64(A))
cd:
	if dp != 0 {
		goto ce
	}
	if uint64(A) <= 4899634919602388991 {
		goto cf
	}
	w = 9218868437227405312
	goto b
b1:
	e6 = ci + 4611686018427387904
	if e5 != 576460752303423488 {
		w = e6
		goto b
	}
	w = e6 + ci&1
	goto b
ce:
	w = (int64(uint64(p)>>60)|A<<4)&2251799813685247 | 9221120237041090560
	goto b
cc:
	dp = base.B2i32(p != 0)
	goto cd
cf:
	dq = base.I32_wrap_i64(int64(uint64(A) >> 48))
	dr = 15361 - dq
	if !(uint32(dr) <= 112) {
		w = 0
		goto b
	}
	e8 = J&281474976710655 | 281474976710656
	Fn17984(m, y+16, p, e8, (dq+-1)&127)
	a = m.M
	Fn17983(m, y, p, e8, dr)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(y)))
	hh = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aM = int64(uint64(e9)>>60) | hh<<4
	hi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	fa = e9&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(hi|hj != 0))
	if !(uint64(fa) < 576460752303423489) {
		w = aM + 1
		goto b
	}
	if fa != 576460752303423488 {
		w = aM
		goto b
	}
	w = aM&1 + aM
	goto b
bK:
	dt = 1
	q = q + dt
	bu = dt
	goto J
l:
	*(*uint8)(unsafe.Add(a, uint32(b+32+aC)+1)) = uint8(bt)
	q = aB
	bu = 0
	goto J
bL:
	du = 45
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aA == 0 {
		aB = q
		aC = du
		goto l
	}
	if aA == 93 {
		aB = q
		aC = du
		goto l
	}
	dv = q + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(dw) < uint32(aA) {
		goto cg
	}
	dz = aA
ch:
	aB = dv
	aC = dz
	goto l
cg:
	bv = dw
ci:
	*(*uint8)(unsafe.Add(a, uint32(cp|1+bv))) = uint8(bt)
	dx = bv + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(dx) < uint32(dy) {
		bv = dx
		goto ci
	}
	dz = dy
	goto ch
bw:
	P = 31
	goto bx
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ho < 0 {
		en = el
		goto cj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	en = em
cj:
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fr = hp + base.I64_extend_i32_s(en-gS)
	if fr == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if gq|base.B2i32(fr == ao) == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if n == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
ck:
	if s == 99 {
		h = u
		i = r
		j = af
		goto a
	}
	if r == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r+am<<2))) = 0
cl:
	if u != 0 {
		goto cm
	}
	h = 0
	i = r
	j = af
	goto a
by:
	if n == 0 {
		goto cn
	}
	bJ = Fn8672(m, P+16, 4)
	a = m.M
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(P)<<5 | 4
	bK = bJ + 16
cp:
	if bK == 0 {
		goto u
	}
	d1 = 0
	S = bK
	bL = P
cq:
	aG = d1
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bM == gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bR = gE
ct:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bR+1))))
	if gH != 0 {
		goto cu
	}
	am = aG
	aJ = S
	u = S
	r = 0
	goto m
bA:
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	bx = gr
	goto bB
bF:
	dY = 0
	dZ = b + 304
	if dZ != 0 {
		goto cv
	}
	d0 = 1
cw:
	if d0 != 0 {
		am = Q
		aJ = z
		u = dY
		r = z
		goto m
	}
	eo = dY
	goto v
bD:
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = hk + base.I64_extend_i32_s(dD-dE)
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fb == 0 {
		goto cx
	}
	if fb <= cj {
		bB = dD
		dF = dE
		goto cy
	}
cx:
	bA = Fn9845(m, l0)
	a = m.M
	if -1 < bA {
		goto cz
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = gu
	dF = gv
cy:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cj + base.I64_extend_i32_s(dF-bB)
	dH = -1
cA:
	bE = dH
	goto bE
cz:
	fc = cj + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fd == 0 {
		bD = bC
		goto M
	}
	fe = fd - fc
	if base.I64_extend_i32_s(bC-ag) <= fe {
		bD = bC
		goto M
	}
	bD = ag + base.I32_wrap_i64(fe)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fc + base.I64_extend_i32_s(dG-ag)
	if uint32(dG) < uint32(ag) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(ag+-1))) = uint8(bA)
cB:
	dH = bA
	goto cA
bG:
	ah = dI
	goto bH
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	D = -2
	goto i
O:
	D = dT
	goto i
k:
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = 25
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	dT = -1
	goto O
bI:
	if aD == 0 {
		goto cC
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dO = int32(uint32(dN) >> 3)
	if 7 < uint32(dO+-16|(aD>>26+dO)) {
		goto k
	}
	aE = 0
	dP = aD
	dQ = dN
	bI = b + 28
cD:
	aF = dQ&255 + -128 | dP<<6
	if aF < 0 {
		goto cE
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if R == dR {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
cF:
	D = 1 - aE
	goto i
cC:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend8_s(bG)
	if bH < 0 {
		goto cG
	}
	if R == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
cH:
	D = base.B2i32(bH != 0)
	goto i
cG:
	dJ = *(*int32)(unsafe.Add(a, _consts[76]))
	if dJ != 0 {
		dL = dJ
		goto cI
	}
	dK = 35128704
	*(*int32)(unsafe.Add(a, _consts[76])) = dK
	dL = dK
cI:
	gx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gx != 0 {
		goto cJ
	}
	if R == 0 {
		dT = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH & 57343
	D = 1
	goto i
cJ:
	dM = bG + -194
	if 50 < uint32(dM) {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[77])))
	dU = gy
	goto N
cE:
	if aE == 0 {
		dU = aF
		goto N
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if dS < -64 {
		aE = aE + -1
		dP = aF
		dQ = dS
		bI = bI + 1
		goto cD
	}
	goto k
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = base.B2i32(gB == 0)
	goto cw
cn:
	if d == 0 {
		goto P
	}
	aH = 0
cK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bT == gI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bY = gJ
cM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bY+1))))
	if gM != 0 {
		goto cN
	}
	am = aH
	aJ = d
	u = d
	r = 0
	goto m
co:
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	bK = gC
	goto cp
cO:
	E = 1
	F = S
	G = 0
	goto e
cP:
	d7 = 1
	d8 = bL<<(uint(d7)%32) | d7
	d9 = Fn8674(m, S, d8)
	a = m.M
	if d9 != 0 {
		d1 = bS
		S = d9
		bL = d8
		goto cq
	}
	goto cO
cs:
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = hl + base.I64_extend_i32_s(d2-d3)
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ff == 0 {
		goto cQ
	}
	if ff <= ck {
		bO = d2
		d4 = d3
		goto cR
	}
cQ:
	bN = Fn9845(m, l0)
	a = m.M
	if -1 < bN {
		goto cS
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bO = gF
	d4 = gG
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ck + base.I64_extend_i32_s(d4-bO)
	d6 = -1
cT:
	bR = d6
	goto ct
cS:
	fg = ck + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fh == 0 {
		bQ = bP
		goto Q
	}
	fi = fh - fg
	if base.I64_extend_i32_s(bP-aj) <= fi {
		bQ = bP
		goto Q
	}
	bQ = aj + base.I32_wrap_i64(fi)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bQ
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fg + base.I64_extend_i32_s(d5-aj)
	if uint32(d5) < uint32(aj) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aj+-1))) = uint8(bN)
cU:
	d6 = bN
	goto cT
cu:
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(bR)
	bS = aG + 1
	if bL != bS {
		aG = bS
		goto cr
	}
	goto cP
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bZ == gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ek = gO
cW:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ek+1))))
	if gR != 0 {
		goto P
	}
	aI = 0
	am = aI
	aJ = aI
	u = aI
	r = aI
	goto m
cL:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cl = hm + base.I64_extend_i32_s(ea-eb)
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fj == 0 {
		goto cX
	}
	if fj <= cl {
		bV = ea
		ec = eb
		goto cY
	}
cX:
	bU = Fn9845(m, l0)
	a = m.M
	if -1 < bU {
		goto cZ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = gK
	ec = gL
cY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cl + base.I64_extend_i32_s(ec-bV)
	ee = -1
c0:
	bY = ee
	goto cM
cZ:
	fk = cl + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fl == 0 {
		bX = bW
		goto R
	}
	fm = fl - fk
	if base.I64_extend_i32_s(bW-ak) <= fm {
		bX = bW
		goto R
	}
	bX = ak + base.I32_wrap_i64(fm)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fk + base.I64_extend_i32_s(ed-ak)
	if uint32(ed) < uint32(ak) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(ak+-1))) = uint8(bU)
c1:
	ee = bU
	goto c0
cN:
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bY)
	aH = aH + 1
	goto cK
cV:
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = hn + base.I64_extend_i32_s(ef-eg)
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fn == 0 {
		goto c2
	}
	if fn <= cm {
		b1 = ef
		eh = eg
		goto c3
	}
c2:
	b0 = Fn9845(m, l0)
	a = m.M
	if -1 < b0 {
		goto c4
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b1 = gP
	eh = gQ
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cm + base.I64_extend_i32_s(eh-b1)
	ej = -1
c5:
	ek = ej
	goto cW
c4:
	fo = cm + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fp == 0 {
		b3 = b2
		goto S
	}
	fq = fp - fo
	if base.I64_extend_i32_s(b2-al) <= fq {
		b3 = b2
		goto S
	}
	b3 = al + base.I32_wrap_i64(fq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fo + base.I64_extend_i32_s(ei-al)
	if uint32(ei) < uint32(al) {
		goto c6
	}
	*(*uint8)(unsafe.Add(a, uint32(al+-1))) = uint8(b0)
c6:
	ej = b0
	goto c5
cm:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(gT)
	h = u
	i = r
	j = af
	goto a
ah:
	eq = k
	goto ai
s:
	goto ae
ad:
	eu = 16
	ev = 32 - base.I32_clz(int32(uint32(b8+65543)>>(uint(eu)%32))+-1)
	ew = ev & 65535 << 2
	gX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ev)&65535)%64))<<(uint(eu)%32)+-4))) = gX
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[78]))) = aK
	goto s
t:
	goto ag
af:
	eA = 16
	eB = 32 - base.I32_clz(int32(uint32(b9+65543)>>(uint(eA)%32))+-1)
	eC = eB & 65535 << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eB)&65535)%64))<<(uint(eA)%32)+-4))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[78]))) = aL
	goto t
}
func Fn10119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, i, j, f int32
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	c = b + l0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= uint32(l1) {
		f = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if uint32(e) <= uint32(l1) {
			f = b
		} else {
			if uint32(d) < uint32(e) {
				g = d
			} else {
				g = e
			}
			h = (g - l1) << 3
			if h == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)+4))
				base.MemoryFill(m, b+i+l1<<3, int32(0), h)
			}
			j = *(*int32)(unsafe.Add(a, _consts[1]))
			f = j
		}
	}
	*(*int32)(unsafe.Add(a, uint32(f+l0))) = l1
	return
}
