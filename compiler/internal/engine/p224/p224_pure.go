package p224

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p223"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, x, d, j, ai, k, w, aj, y, z, A, ak, al int32
	var am, f, an, ao, ap, aq, ar, as, at, e, au, av, aw, l, ax, B int32
	var ay, az, aA, aB, aC, aD, aE, n, aF, C, aG, aH, aI, aJ int32
	var c, aK, aL, aM, aN, D, E, aO, aP, aQ, aR, o, F, aS, aT, aU int64
	var G, aV, aW, p, H, aX, aY, aZ, I, a0, a1, q, J, a2, a3, a4 int64
	var K, a5, a6, L, N, a7, a8, O, r, a9, ba, bb, i, bc, bd, be int64
	var bf, bg, bh, bi, bj, P, bk, bl, bm, s, bn, bo, bp, bq, br, bs int64
	var bt, g, bu, bv, Q, t, bw, bx, by, R, bz, bA, bB, bC, bD, bE int64
	var S, bF, bG, bH, u, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX int64
	var bY, bZ, T, b0, U, V, b1, W, X, b2, Y, Z, b3, h, aa, b4 float64
	var b5, b6, b7, v, ab, ac, b8, ad, ae, b9, ca, cb float64
	af = m.G0
	b = af - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+1056)) < 131073 {
		goto j
	}
	Fn8678(m, b+1056)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l3)))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aK == 7 {
		goto o
	}
	j = x
p:
	if j == 0 {
		k = x
		goto q
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ai
q:
	if k == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(w)>>16) != k {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	y = d + aj
	z = w & 65535
	A = z << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aL
	bZ = *(*float64)(unsafe.Add(a, uint32(y+A+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = bZ
r:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	Fn9881(m, b+1040, b+656, b+640)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	T = base.F64_convert_i32_u(l1)
	am = Fn10129(m, b+624, 48112, 5)
	a = m.M
	if am == 0 {
		goto c
	}
	f = d + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(f)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = T
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	F = int64(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	Fn9870(m, b+880, b+608, b+592, b+576)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(G+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+880))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto d
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto t
	}
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	Fn10004(m, l0, b+416, b+400)
	a = m.M
e:
	m.G0 = b + 3120
	return
a:
	return
o:
	j = base.I32_trunc_sat_f64_u(bY)
	goto p
k:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aN
	Fn9162(m, b+3104, b+672, 453800, 4050384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
c:
	e = d + l1
	b3 = *(*float64)(unsafe.Add(a, uint32(e)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = b3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = O
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	Fn9870(m, b+3104, b+384, b+368, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	i = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = h
	if 1 < uint64(i+-1) {
		goto u
	}
	aa = float64(0)
	if base.F64_gt(h, aa)|base.F64_lt(h, aa) == 1 {
		goto l
	}
	g = i
	v = h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	if 1 < uint64(g+-1) {
		goto v
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto g
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto e
d:
	b1 = *(*float64)(unsafe.Add(a, uint32(f)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = b1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	H = int64(*(*uint8)(unsafe.Add(a, uint32(f)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	Fn9870(m, b+848, b+544, b+528, b+512)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(I+-1) {
		goto x
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+848))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto h
	}
	goto b
s:
	if G == 0 {
		goto d
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	ao = Fn10003(m, b+560)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto d
h:
	b2 = *(*float64)(unsafe.Add(a, uint32(f)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = b2
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	J = int64(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	Fn9870(m, b+816, b+480, b+464, b+448)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(K+-1) {
		goto y
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto b
	}
	goto c
x:
	if I == 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	aq = Fn10003(m, b+496)
	a = m.M
	if aq != 0 {
		goto b
	}
	goto h
y:
	if K == 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	as = Fn10003(m, b+432)
	a = m.M
	if as == 0 {
		goto c
	}
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = T
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+344))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+352)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = b4
	Fn10157(m, b+960, b+320, 111736, 4050456)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bi
	b5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+928, 2)
	a = m.M
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	l = d + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = b5
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ax)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if B != 0 {
		goto z
	}
	ay = Fn10115(m, 454432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ay)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	Fn9394(m, b+3104, b+304, 2269320, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
A:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	bn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	Fn9876(m, b+3104, b+272, b+256, b+240, b+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	g = bt
	v = b7
	goto f
u:
	if i == 0 {
		g = 0
		v = h
		goto f
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	av = Fn10003(m, b+336)
	a = m.M
	if av == 0 {
		g = i
		v = h
		goto f
	}
	goto l
z:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(B)
	goto A
g:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b8
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	Fn9870(m, b+944, b+192, b+176, b+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(R+-1) {
		goto B
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto n
	}
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bR
	goto m
v:
	if g == 0 {
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	aB = Fn10003(m, b+208)
	a = m.M
	if aB != 0 {
		goto m
	}
	goto g
n:
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b9
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	Fn10157(m, b+912, b+128, 171392, 4050528)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l4)))
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+896, 2)
	a = m.M
	cb = *(*float64)(unsafe.Add(a, uint32(b)+896))
	n = d + base.I32_trunc_sat_f64_u(cb)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = ca
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aF)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if C != 0 {
		goto C
	}
	aG = Fn10115(m, 454456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aG)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn9394(m, b+3104, b+112, 2269392, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
D:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	bK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	Fn9876(m, b+3104, b+80, b+64, b+48, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bP
	goto i
B:
	if R == 0 {
		goto i
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	aD = Fn10003(m, b+144)
	a = m.M
	if aD == 0 {
		goto i
	}
	goto n
C:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(C)
	goto D
w:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto e
}
func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, aP, aQ, P, c, o, aR, p, B, aS, Q, R, S, aT, T int32
	var q, aU, r, C, aV, U, V, W, aW, aX, aY, aZ, X, a0, a1, a2 int32
	var Y, s, a3, t, D, a4, Z, aa, ab, a5, ac, u, a6, v, E, a7 int32
	var ad, ae, af, a8, a9, ba, bb, ag, bc, bd, be, ah, w, bf, x, F int32
	var bg, ai, aj, ak, bh, bi, bj, al, y, bk, z, G, bl, am, an, ao int32
	var bm, bn int32
	var e, g, ap, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, aq, ar int64
	var bz, as, bA, bB, at, bC, bD, bE, bF, bG, bH, f, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, au, av, aw, bS, ax, ay, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, az, j, H, b3, b4, b5, b6, aA, aB, aC int64
	var b7, b8, aD, b9, ca, cb, cc, cd, I, J, aE, ce, cf, cg, ch, ci int64
	var aF int64
	var h, aG, cj, ck, cl, cm, cn, K, co, cp, d, aH, aI, cq, cr, cs float64
	var ct, cu, L, cv, cw, aJ, k, l, N, aK, n, O, A, cx, cy, aL float64
	var aM, aN, i, cz, cA float64
	aO = m.G0
	b = aO - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+480)) < 131073 {
		goto j
	}
	Fn8678(m, b+480)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g != 1 {
		goto u
	}
	if base.F64_ne(h, float64(42)) != 0 {
		goto e
	}
v:
	aG = float64(55)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aG
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	bo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto x
	}
	o = P
y:
	if o == 0 {
		p = P
		goto z
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aR
z:
	if p == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[5])))
	if int32(uint32(B)>>16) != p {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Q = c + aS
	R = B & 65535
	S = R << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	ck = *(*float64)(unsafe.Add(a, uint32(Q+S+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ck
A:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	T = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv == 7 {
		goto B
	}
	q = T
C:
	if q == 0 {
		r = T
		goto D
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aU
D:
	if r == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != r {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	U = c + aV
	V = C & 65535
	W = V << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	cm = *(*float64)(unsafe.Add(a, uint32(U+W+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cm
E:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	Fn10157(m, b+416, b+304, 125312, 3031872)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if bz != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	cn = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_add(cn, float64(1))
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if aZ != 195 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if bC != 1 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ge(K, float64(0)) == 0 {
		goto c
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+448))
	X = c + base.I32_trunc_sat_f64_u(co)
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(K, base.F64_convert_i32_s(a0)) == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(K))+4)))
	f = 1
	d = base.F64_convert_i32_u(a1)
H:
	if g != 1 {
		goto I
	}
	if base.F64_eq(h, float64(42)) != 0 {
		goto m
	}
	k = float64(1)
	j = f
	l = d
f:
	if j != 1 {
		n = k
		H = j
		O = l
		goto g
	}
	N = k
	aK = l
J:
	if base.F64_eq(aK, float64(61)) != 0 {
		A = N
		goto n
	}
	i = N
b:
	al = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto K
	}
	y = al
L:
	if y == 0 {
		z = al
		goto M
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bk
M:
	if z == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[7])))
	if int32(uint32(G)>>16) != z {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	am = c + bl
	an = G & 65535
	ao = an << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cA = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cA
p:
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = i
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	ch = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	Fn9876(m, b+384, b+48, b+32, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
		*(*int64)(unsafe.Add(a, uint32(l0))) = aF
		m.G0 = b + 2528
		return
	}
a:
	return
e:
	aG = float64(54)
	goto w
u:
	if base.I32_wrap_i64(g) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(h) == 42 {
		goto v
	}
	goto e
x:
	o = base.I32_trunc_sat_f64_u(cj)
	goto y
k:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	Fn9162(m, b+384, b+336, 45304, 3031728)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto A
B:
	q = base.I32_trunc_sat_f64_u(cl)
	goto C
l:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	Fn9162(m, b+384, b+320, 245536, 3031800)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto E
F:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	bA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	Fn9558(m, b+400, b+288, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto G
c:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	Fn9869(m, b+384, b+256, b+240)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = bH
	d = cp
	goto H
n:
	ah = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 7 {
		goto N
	}
	w = ah
O:
	if w == 0 {
		x = ah
		goto P
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bf
P:
	if x == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[8])))
	if int32(uint32(F)>>16) != x {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ai = c + bg
	aj = F & 65535
	ak = aj << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	cy = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cy
Q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn10157(m, b+432, b+96, 263400, 3032232)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(aC+-1) {
		goto R
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto h
	}
	i = A
	goto b
g:
	if base.I32_wrap_i64(H) != 1 {
		i = n
		goto b
	}
	if base.I32_trunc_sat_f64_u(O) != 61 {
		i = n
		goto b
	}
	A = n
	goto n
m:
	if f != 1 {
		goto S
	}
	if base.F64_eq(d, float64(42)) != 0 {
		goto r
	}
	N = float64(1)
	aK = d
	goto J
I:
	aH = float64(1)
	if base.I32_wrap_i64(g) != 1 {
		k = aH
		j = f
		l = d
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) != 42 {
		k = aH
		j = f
		l = d
		goto f
	}
	goto m
r:
	Y = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto T
	}
	s = Y
U:
	if s == 0 {
		t = Y
		goto V
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = a3
V:
	if t == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[9])))
	if int32(uint32(D)>>16) != t {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	Z = c + a4
	aa = D & 65535
	ab = aa << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	cr = *(*float64)(unsafe.Add(a, uint32(Z+ab+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cr
W:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	ac = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 7 {
		goto X
	}
	u = ac
Y:
	if u == 0 {
		v = ac
		goto Z
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = a6
Z:
	if v == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != v {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ad = c + a7
	ae = E & 65535
	af = ae << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	ct = *(*float64)(unsafe.Add(a, uint32(ad+af+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ct
aa:
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn10157(m, b+384, b+192, 125312, 3032088)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	if aw != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_add(cu, float64(2))
ac:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if bb != 195 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if bX != 1 {
		goto d
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ge(L, float64(0)) == 0 {
		goto d
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ag = c + base.I32_trunc_sat_f64_u(cv)
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(L, base.F64_convert_i32_s(bc)) == 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(L))+4)))
	az = 1
	aJ = base.F64_convert_i32_u(bd)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4633218854145753088
	k = float64(2)
	j = az
	l = aJ
	goto f
S:
	aI = float64(1)
	if base.I32_wrap_i64(f) != 1 {
		n = aI
		H = f
		O = d
		goto g
	}
	if base.I32_trunc_sat_f64_u(d) != 42 {
		n = aI
		H = f
		O = d
		goto g
	}
	goto r
T:
	s = base.I32_trunc_sat_f64_u(cq)
	goto U
s:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	Fn9162(m, b+384, b+224, 45304, 3031944)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto W
X:
	u = base.I32_trunc_sat_f64_u(cs)
	goto Y
t:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	Fn9162(m, b+384, b+208, 245536, 3032016)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto aa
ab:
	ax = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	bT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9558(m, b+384, b+176, b+160)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	goto ac
d:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn9869(m, b+384, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	az = b2
	aJ = cw
	goto ad
N:
	w = base.I32_trunc_sat_f64_u(cx)
	goto O
q:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	Fn9162(m, b+384, b+112, 245536, 3032160)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Q
h:
	if g != 1 {
		goto ae
	}
	if base.F64_ne(h, float64(37)) != 0 {
		goto i
	}
af:
	aN = float64(33)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aN
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b9
	i = base.F64_add(A, float64(1))
	goto b
R:
	if aC == 0 {
		goto h
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	bj = Fn10003(m, b+80)
	a = m.M
	if bj != 0 {
		i = A
		goto b
	}
	goto h
i:
	aN = float64(30)
	goto ag
ae:
	if base.I32_wrap_i64(g) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(h) == 37 {
		goto af
	}
	goto i
K:
	y = base.I32_trunc_sat_f64_u(cz)
	goto L
o:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	Fn9162(m, b+384, b+64, 265416, 3032304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, b, aM, aN, aO, aP, x, aQ, aR, aS, aT, K, o, p, aU, q int32
	var y, aV, L, N, O, aW, aX, z, aY, aZ, a0, a1, P, r, s, a2 int32
	var t, A, a3, Q, R, S, a4, a5, a6, a7, T, u, v, a8, w, B int32
	var a9, U, V, W, ba, bb, bc int32
	var c, X, bd, be, bf, bg, d, bh, bi, bj, bk, bl, bm, Y, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, Z, aa, ab, ac, bx, C, ad, ae int64
	var af, ag, by, D, ah, ai, aj, ak, bz, E, al, am, an, ao, bA, F int64
	var bB, bC, bD, bE, bF, bG, e, bH, bI, bJ, bK, ap, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, aq, ar, as, at, bV, G, au, av, aw, ax int64
	var bW, H, ay, az, aA, aB, bX, I, aC, aD, aE, aF, bY, J, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, aG int64
	var ca, f, aH, aI, cb, cc, g, h, i, j, aJ, aK, cd, ce, k, l float64
	var n, cf float64
	aL = m.G0
	b = aL - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+416)) < 131073 {
		goto m
	}
	Fn8678(m, b+416)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == c {
		goto n
	}
	if X != 7 {
		goto B
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto n
	}
B:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	Fn10157(m, b+400, b+240, 127256, 4019424)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	f = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = *(*int64)(unsafe.Add(a, uint32(b)+408))
	Fn10157(m, b+368, b+224, 127232, 4019496)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	if d == 0 {
		goto b
	}
	x = base.I32_trunc_sat_f64_u(f)
	if d != 7 {
		goto C
	}
	if x == 0 {
		goto b
	}
C:
	if base.I32_wrap_i64(d) != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+x)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aR)
E:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(Y+-1) {
		goto F
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto o
	}
b:
	e = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if e == 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+384))
	z = base.I32_trunc_sat_f64_u(j)
	if e != 7 {
		goto G
	}
	if z == 0 {
		goto c
	}
G:
	if base.I32_wrap_i64(e) != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+z)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aZ)
I:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ap+-1) {
		goto J
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto p
	}
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	T = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b5 == 7 {
		goto L
	}
	v = T
M:
	if v == 0 {
		w = T
		goto N
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(u+v)+6)))
	w = a8
N:
	if w == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(u+w<<2&28)+uint32(_consts[11])))
	if int32(uint32(B)>>16) != w {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u+v)+12))
	U = u + a9
	V = B & 65535
	W = V << 3
	*(*int64)(unsafe.Add(a, uint32(U+W+B&65528)+8)) = 0
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))) = uint8(ba)
d:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 2496
	return
a:
	return
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96968)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	Fn9872(m, b+2480, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	goto E
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br == 7 {
		goto O
	}
	p = K
P:
	if p == 0 {
		q = K
		goto Q
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+6)))
	q = aU
Q:
	if q == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(y)>>16) != q {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o+p)+12))
	L = o + aV
	N = y & 65535
	O = N << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bs
	cc = *(*float64)(unsafe.Add(a, uint32(L+O+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cc
R:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4611686018427387904
	aa = d + -1
	if 3 < uint64(aa) {
		goto e
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto S
	}
	ab = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ab) {
		goto T
	}
	ac = ab
U:
	C = ac
s:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto f
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto V
	}
	af = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(af) {
		goto W
	}
	ag = af
X:
	D = ag
t:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto g
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Y
	}
	aj = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aj) {
		goto Z
	}
	ak = aj
aa:
	E = ak
u:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto h
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ab
	}
	an = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(an) {
		goto ac
	}
	ao = an
ad:
	F = ao
v:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	bB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	Fn9895(m, b+2480, b+160, b+144, b+128, 5, b+312)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
F:
	if Y == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	aT = Fn10003(m, b+192)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto o
O:
	p = base.I32_trunc_sat_f64_u(cb)
	goto P
r:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	Fn9162(m, b+2480, b+176, 451456, 4019568)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto R
e:
	C = d<<43 | base.I64_extend_i32_u(x) | -2251799813685248
	goto s
S:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ae:
	bx = Fn9997(m, f)
	a = m.M
	C = bx
	goto s
T:
	ac = 9221120237041090560
	goto U
f:
	D = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
V:
	if base.F64_ge(g, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
af:
	by = Fn9997(m, g)
	a = m.M
	D = by
	goto t
W:
	ag = 9221120237041090560
	goto X
g:
	E = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
Y:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
ag:
	bz = Fn9997(m, h)
	a = m.M
	E = bz
	goto u
Z:
	ak = 9221120237041090560
	goto aa
h:
	F = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
ab:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
ah:
	bA = Fn9997(m, i)
	a = m.M
	F = bA
	goto v
ac:
	ao = 9221120237041090560
	goto ad
H:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	Fn9872(m, b+2480, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	goto I
p:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	P = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto ai
	}
	s = P
aj:
	if s == 0 {
		t = P
		goto ak
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = a2
ak:
	if t == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[13])))
	if int32(uint32(A)>>16) != t {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	Q = r + a3
	R = A & 65535
	S = R << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bQ
	ce = *(*float64)(unsafe.Add(a, uint32(Q+S+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = ce
al:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4611686018427387904
	ar = e + -1
	if 3 < uint64(ar) {
		goto i
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto am
	}
	as = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(as) {
		goto an
	}
	at = as
ao:
	G = at
x:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto j
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ap
	}
	aw = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aw) {
		goto aq
	}
	ax = aw
ar:
	H = ax
y:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto k
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto as
	}
	aA = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aA) {
		goto at
	}
	aB = aA
au:
	I = aB
z:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto av
	}
	aE = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aE) {
		goto aw
	}
	aF = aE
ax:
	J = aF
A:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	Fn9895(m, b+2480, b+64, b+48, b+32, 5, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
J:
	if ap == 0 {
		goto c
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	a1 = Fn10003(m, b+96)
	a = m.M
	if a1 == 0 {
		goto c
	}
	goto p
ai:
	s = base.I32_trunc_sat_f64_u(cd)
	goto aj
w:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	Fn9162(m, b+2480, b+80, 451456, 4019640)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto al
i:
	G = e<<43 | base.I64_extend_i32_u(z) | -2251799813685248
	goto x
am:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bV = Fn9997(m, j)
	a = m.M
	G = bV
	goto x
an:
	at = 9221120237041090560
	goto ao
j:
	H = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto y
ap:
	if base.F64_ge(k, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bW = Fn9997(m, k)
	a = m.M
	H = bW
	goto y
aq:
	ax = 9221120237041090560
	goto ar
k:
	I = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto z
as:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bX = Fn9997(m, l)
	a = m.M
	I = bX
	goto z
at:
	aB = 9221120237041090560
	goto au
l:
	J = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto A
av:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bY = Fn9997(m, n)
	a = m.M
	J = bY
	goto A
aw:
	aF = 9221120237041090560
	goto ax
L:
	v = base.I32_trunc_sat_f64_u(cf)
	goto M
q:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	Fn9166(m, b+2480, b+16, 450800, b, 4019712, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, c, d, h, g, x, i, y, z, A, B, C, D int32
	var E, F, G, j, H, I int32
	var J, K, L, k, N, O float64
	var l, n, P, Q, o, R, S, T, U, V, p, W, X, Y, e, q int64
	var r, s, Z, f, aa, ab, ac, ad, t int64
	u = m.G0
	b = u - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	g = c + h
	J = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = J
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	i = c + x
	K = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(h)
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	Fn9878(m, b+304, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9870(m, b+368, b+160, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	if A != 0 {
		k = float64(87824)
		goto c
	}
	B = Fn9363(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = base.F64_convert_i32_u(B)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn9164(m, b+272, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(N, float64(0)) != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c+E)))
	G = *(*int32)(unsafe.Add(a, uint32(c+F)))
	j = c + G
	O = *(*float64)(unsafe.Add(a, uint32(j)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = O
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	q = 4692888594270912512
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9870(m, b+272, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2432
		return
	}
a:
	return
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, aJ, aK, C, c, f, aL, g, v, aM, D, E, F, aN, aO int32
	var aP, G, h, aQ, i, w, aR, H, I, J, aS, aT, K, j, aU, k int32
	var x, aV, L, N, O, aW, aX, aY, P, l, aZ, n, y, a0, Q, R int32
	var S, a1, a2, a3, T, o, a4, p, z, a5, U, V, W, a6, a7, A int32
	var X, q, a8, r, B, a9, Y, Z, aa, ba, bb, bc, s, bd, be, bf int32
	var bg, bh, bi, bj int32
	var d, bk, bl, bm, bn, ab, ac, bo, bp, ad, bq, br, bs, bt, bu, bv int64
	var ae, af, bw, bx, by, bz, ag, ah, bA, bB, ai, bC, bD, bE, bF, bG int64
	var bH, aj, ak, bI, bJ, al, bK, bL, bM, bN, bO, bP, am, an, bQ, bR int64
	var bS, bT, bU, bV, ao, ap, aq, bW, bX, ar, t, bY, bZ, b0, as, b1 int64
	var b2, b3, b4, b5, u, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, at int64
	var e, au, av, aw, ax, cg, ch int64
	var ci, cj, ay, az, ck, cl, cm, cn, aA, aB, co, cp, aC, aD, cq, cr float64
	var cs, ct, aE, aF, cu, aG, aH, cv float64
	aI = m.G0
	b = aI - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aJ-(b+848)) < 131073 {
		goto g
	}
	Fn8678(m, b+848)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bk == 7 {
		goto q
	}
	f = C
r:
	if f == 0 {
		g = C
		goto s
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aL
s:
	if g == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[15])))
	if int32(uint32(v)>>16) != g {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + aM
	E = v & 65535
	F = E << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	cj = *(*float64)(unsafe.Add(a, uint32(D+F+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cj
t:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	Fn9881(m, b+704, b+512, b+496)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ad+-1) {
		goto u
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+704))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto i
	}
j:
	K = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l3)))
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bw == 7 {
		goto v
	}
	j = K
w:
	if j == 0 {
		k = K
		goto x
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
x:
	if k == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[16])))
	if int32(uint32(x)>>16) != k {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	L = c + aV
	N = x & 65535
	O = N << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	cn = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cn
y:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	Fn9881(m, b+688, b+416, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ai+-1) {
		goto z
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto c
	}
d:
	T = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l3)))
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bM == 7 {
		goto A
	}
	o = T
B:
	if o == 0 {
		p = T
		goto C
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a4
C:
	if p == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[17])))
	if int32(uint32(z)>>16) != p {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	U = c + a5
	V = z & 65535
	W = V << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	cr = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cr
D:
	am = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn10157(m, b+768, b+288, 130592, 4131960)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	A = b + 768
E:
	bQ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bR
	X = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bS == 7 {
		goto F
	}
	q = X
G:
	if q == 0 {
		r = X
		goto H
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a8
H:
	if r == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[18])))
	if int32(uint32(B)>>16) != r {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Y = c + a9
	Z = B & 65535
	aa = Z << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	ct = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ct
I:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn10157(m, b+800, b+256, 130528, 4132104)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aq+-1) {
		goto J
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto e
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto K
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	Fn10004(m, l0, b+96, b+80)
	a = m.M
L:
	m.G0 = b + 2896
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(ci)
	goto r
h:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	Fn9162(m, b+720, b+528, 105616, 4131528)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto t
f:
	at = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	av = 4691662982403325952
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	ax = 4680773831558692864
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9123(m, b+656, b+64, b+48, b+32, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	Fn10015(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bs == 7 {
		goto M
	}
	h = G
N:
	if h == 0 {
		i = G
		goto O
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aQ
O:
	if i == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(w)>>16) != i {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	H = c + aR
	I = w & 65535
	J = I << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bt
	cl = *(*float64)(unsafe.Add(a, uint32(H+J+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cl
P:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	Fn10157(m, b+784, b+448, 111688, 4131672)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	A = b + 784
	goto E
u:
	if ad == 0 {
		goto j
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	aP = Fn10003(m, b+480)
	a = m.M
	if aP == 0 {
		goto j
	}
	goto i
M:
	h = base.I32_trunc_sat_f64_u(ck)
	goto N
n:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	Fn9162(m, b+720, b+464, 214592, 4131600)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto P
v:
	j = base.I32_trunc_sat_f64_u(cm)
	goto w
k:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	Fn9162(m, b+720, b+432, 106824, 4131744)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto y
c:
	P = 0
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bE == 7 {
		goto Q
	}
	l = P
R:
	if l == 0 {
		n = P
		goto S
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aZ
S:
	if n == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[20])))
	if int32(uint32(y)>>16) != n {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Q = c + a0
	R = y & 65535
	S = R << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bF
	cp = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cp
T:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	Fn9881(m, b+672, b+352, b+336)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(al+-1) {
		goto U
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto d
	}
	goto f
z:
	if ai == 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	aY = Fn10003(m, b+384)
	a = m.M
	if aY != 0 {
		goto d
	}
	goto c
Q:
	l = base.I32_trunc_sat_f64_u(co)
	goto R
o:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	Fn9162(m, b+720, b+368, 105664, 4131816)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto T
U:
	if al == 0 {
		goto f
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	a3 = Fn10003(m, b+320)
	a = m.M
	if a3 == 0 {
		goto f
	}
	goto d
A:
	o = base.I32_trunc_sat_f64_u(cq)
	goto B
l:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	Fn9162(m, b+720, b+304, 214592, 4131888)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
F:
	q = base.I32_trunc_sat_f64_u(cs)
	goto G
m:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	Fn9162(m, b+720, b+272, 214592, 4132032)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto I
e:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	s = c + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	cu = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cu
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	bY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	Fn9870(m, b+576, b+224, b+208, b+192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(as+-1) {
		goto V
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto p
	}
	goto b
J:
	if aq == 0 {
		goto e
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	bc = Fn10003(m, b+240)
	a = m.M
	if bc != 0 {
		goto b
	}
	goto e
p:
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	cv = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cv
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn10157(m, b+736, b+160, 368, 4132176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	Fn9870(m, b+832, b+144, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
V:
	if as == 0 {
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	be = Fn10003(m, b+176)
	a = m.M
	if be == 0 {
		goto b
	}
	goto p
K:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto L
}
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, aI, G, aJ, aK, H, aL, d, I, f, aM, g, u int32
	var aN, J, K, L, aO, aP, N, h, aQ, i, v, aR, O, P, Q, aS int32
	var aT, c, R, j, aU, k, w, aV, S, T, U, aW, aX, aY, aZ, a0 int32
	var V, l, a1, n, x, a2, W, X, Y, a3, a4, Z, o, a5, p, y int32
	var a6, aa, ab, ac, a7, a8, ad, q, a9, r, z, ba, ae, af, ag, bb int32
	var bc, ah, s, bd, t, A, be, ai, aj, ak, bf, bg, bh, bi, bj int32
	var e, bk, bl, al, bm, bn, bo, bp, bq, br, bs, bt, B, C, am, an int64
	var bu, bv, bw, bx, by, bz, ao, ap, bA, bB, bC, bD, bE, bF, bG, bH int64
	var aq, ar, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, D, bS, bT, bU int64
	var bV, bW, bX, bY, as, at, bZ, b0, b1, b2, b3, b4, b5, b6, E, F int64
	var au, av, b7, b8, b9, ca, cb, cc, aw, ax, cd, ce, cf, cg, ch, ci int64
	var cj, ck, ay, az, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var aA int64
	var aB, aC, cx, cy, cz, cA, cB, cC, aD, aE, cD, cE, cF, cG, cH, cI float64
	var cJ, cK float64
	aF = m.G0
	b = aF - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+656)) < 131073 {
		goto d
	}
	Fn8678(m, b+656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	Fn10157(m, b+640, b+496, 171584, 3881184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(al+-1) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		d = G
		goto e
	}
	c = G
b:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	R = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto o
	}
	j = R
p:
	if j == 0 {
		k = R
		goto q
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
q:
	if k == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(w)>>16) != k {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	S = c + aV
	T = w & 65535
	U = T << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	cC = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cC
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	Fn10157(m, b+592, b+336, 171528, 3881472)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	Fn9870(m, b+544, b+320, b+304, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	Fn10157(m, b+544, b+272, 127912, 3881544)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	bS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bS
	if 1 < uint64(D+-1) {
		goto s
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto g
	}
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj == 0 {
		goto t
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
u:
	m.G0 = b + 2704
	return
a:
	return
e:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	I = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto v
	}
	f = I
w:
	if f == 0 {
		g = I
		goto x
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aM
x:
	if g == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[22])))
	if int32(uint32(u)>>16) != g {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	J = d + aN
	K = u & 65535
	L = K << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	cy = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cy
y:
	B = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	am = 4685135594186080256
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	Fn9870(m, b+544, b+448, b+432, b+416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto z
	}
	h = N
A:
	if h == 0 {
		i = N
		goto B
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aQ
B:
	if i == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[23])))
	if int32(uint32(v)>>16) != i {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	O = d + aR
	P = v & 65535
	Q = P << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	cA = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cA
C:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	Fn9881(m, b+544, b+384, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = d
	goto b
n:
	if al == 0 {
		aJ = *(*int32)(unsafe.Add(a, _consts[0]))
		c = aJ
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	aK = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn10003(m, b+480)
	a = m.M
	if aL == aK {
		c = H
		goto b
	}
	d = H
	goto e
v:
	f = base.I32_trunc_sat_f64_u(cx)
	goto w
h:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	Fn9162(m, b+544, b+464, 444072, 3881256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto y
z:
	h = base.I32_trunc_sat_f64_u(cz)
	goto A
i:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	Fn9162(m, b+544, b+400, 444040, 3881328)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
o:
	j = base.I32_trunc_sat_f64_u(cB)
	goto p
f:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	Fn9162(m, b+544, b+352, 443768, 3881400)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
g:
	V = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto D
	}
	l = V
E:
	if l == 0 {
		n = V
		goto F
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a1
F:
	if n == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[24])))
	if int32(uint32(x)>>16) != n {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	W = c + a2
	X = x & 65535
	Y = X << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	cE = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cE
G:
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	Fn9881(m, b+544, b+224, b+208)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	Z = 0
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto H
	}
	o = Z
I:
	if o == 0 {
		p = Z
		goto J
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a5
J:
	if p == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[25])))
	if int32(uint32(y)>>16) != p {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aa = c + a6
	ab = y & 65535
	ac = ab << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	cG = *(*float64)(unsafe.Add(a, uint32(aa+ac+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cG
K:
	E = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	au = 4686716142151008256
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn9870(m, b+544, b+176, b+160, b+144)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto L
	}
	q = ad
M:
	if q == 0 {
		r = ad
		goto N
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a9
N:
	if r == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[26])))
	if int32(uint32(z)>>16) != r {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ae = c + ba
	af = z & 65535
	ag = af << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	cI = *(*float64)(unsafe.Add(a, uint32(ae+ag+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cI
O:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	Fn9881(m, b+544, b+112, b+96)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	ah = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto P
	}
	s = ah
Q:
	if s == 0 {
		t = ah
		goto R
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bd
R:
	if t == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[27])))
	if int32(uint32(A)>>16) != t {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ai = c + be
	aj = A & 65535
	ak = aj << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cK = *(*float64)(unsafe.Add(a, uint32(ai+ak+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cK
S:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	Fn10157(m, b+576, b+64, 127912, 3881904)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	Fn10157(m, b+560, b+48, 127912, 3881976)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	Fn9870(m, b+544, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
s:
	if D == 0 {
		goto c
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	a0 = Fn10003(m, b+256)
	a = m.M
	if a0 == 0 {
		goto c
	}
	goto g
D:
	l = base.I32_trunc_sat_f64_u(cD)
	goto E
j:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	Fn9162(m, b+544, b+240, 444040, 3881616)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto G
H:
	o = base.I32_trunc_sat_f64_u(cF)
	goto I
k:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	Fn9162(m, b+544, b+192, 444072, 3881688)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto K
L:
	q = base.I32_trunc_sat_f64_u(cH)
	goto M
l:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	Fn9162(m, b+544, b+128, 444040, 3881760)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto O
P:
	s = base.I32_trunc_sat_f64_u(cJ)
	goto Q
m:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	Fn9162(m, b+544, b+80, 443768, 3881832)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto S
t:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto u
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, b, aD, aE, c, e, f, J, K, g, aF, h, x, aG, L, N int32
	var O, aH, aI, P, i, aJ, j, y, aK, Q, R, S, aL, T, aM, aN int32
	var aO, U, k, aP, l, z, aQ, V, W, X, Y, n, aR, o, A, aS int32
	var Z, aa, ab, aT, aU, aV, aW, aX, aY, aZ, a0, ac, p, a1, q, B int32
	var a2, ad, ae, af, a3, ag, a4, a5, ah, r, a6, s, C, a7, ai, aj int32
	var ak, a8, a9, ba, bb, al, t, bc, u, D, bd, am, an, ao, be, ap int32
	var bf int32
	var d, aq, E, ar, bg, bh, bi, bj, as, at, au, bk, bl, bm, bn, bo int64
	var bp, bq, F, av, v, aw, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, ax, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ay int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, G, az, w, aA, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, aB, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, H, ck, cl, cm, cn, co, cp, cq int64
	var cr, I, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF float64
	var cG, cH float64
	aC = m.G0
	b = aC - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aD-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 4)
	a = m.M
	f = c + e
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cr
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = I
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(E)
	J = base.I32_wrap_i64(E)
	if uint32(J) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	cs = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cs
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	K = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto p
	}
	g = K
q:
	if g == 0 {
		h = K
		goto r
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aF
r:
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(x)>>16) != h {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + aG
	N = x & 65535
	O = N << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	cu = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cu
s:
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	Fn10157(m, b+592, b+480, 262944, 3291144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+592))
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cv
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	if E != 1 {
		goto u
	}
	if base.F64_eq(I, float64(39)) != 0 {
		goto f
	}
b:
	al = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto v
	}
	t = al
w:
	if t == 0 {
		u = al
		goto x
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bc
x:
	if u == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[29])))
	if int32(uint32(D)>>16) != u {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	am = c + bd
	an = D & 65535
	ao = an << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	ap = am + ao + D&65528 + 8
	H = cg
y:
	cH = *(*float64)(unsafe.Add(a, uint32(ap)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cq
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	m.G0 = b + 2736
	return
a:
	return
p:
	g = base.I32_trunc_sat_f64_u(ct)
	goto q
e:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	Fn9162(m, b+592, b+496, 245536, 3291072)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto s
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	P = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto z
	}
	i = P
A:
	if i == 0 {
		j = P
		goto B
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aJ
B:
	if j == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != j {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + aK
	R = y & 65535
	S = R << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	T = Q + S + y&65528 + 8
	F = bn
C:
	cx = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	av = 4687613068761366528
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	aw = 4688306310842679296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bs
	Fn9876(m, b+656, b+448, b+432, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	aN = Fn10129(m, b+384, 265576, 4)
	a = m.M
	if aN != 0 {
		goto D
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	aO = Fn10129(m, b+304, 290296, 6)
	a = m.M
	if aO == 0 {
		goto E
	}
	U = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto F
	}
	k = U
G:
	if k == 0 {
		l = U
		goto H
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aP
H:
	if l == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(z)>>16) != l {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + aQ
	W = z & 65535
	X = W << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	cz = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cz
I:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	aZ = Fn10113(m, aY+1944, e)
	a = m.M
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	bP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aZ)
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn9870(m, l0, b+272, b+256, b+240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
u:
	if J != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(I) != 39 {
		goto b
	}
	goto f
z:
	i = base.I32_trunc_sat_f64_u(cw)
	goto A
h:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	Fn9162(m, b+592, b+464, 244760, 3291216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	T = b + 592
	F = bq
	goto C
E:
	ac = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto J
	}
	p = ac
K:
	if p == 0 {
		q = ac
		goto L
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a1
L:
	if q == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[33])))
	if int32(uint32(B)>>16) != q {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + a2
	ae = B & 65535
	af = ae << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	ag = ad + af + B&65528 + 8
	G = bV
M:
	cD = *(*float64)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	az = 4687613068761366528
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	aA = 4688306310842679296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b0
	Fn9876(m, b+544, b+208, b+192, b+176, b+160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	a5 = Fn10129(m, b+144, 220904, 5)
	a = m.M
	if a5 == 0 {
		goto b
	}
	ah = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto N
	}
	r = ah
O:
	if r == 0 {
		s = ah
		goto P
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a6
P:
	if s == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[34])))
	if int32(uint32(C)>>16) != s {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ai = c + a7
	aj = C & 65535
	ak = aj << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	cF = *(*float64)(unsafe.Add(a, uint32(ai+ak+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cF
Q:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	ba = Fn10113(m, a9+1945, e)
	a = m.M
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	ca = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ba)
	cb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	ce = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
i:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	Fn9162(m, b+592, b+288, 290368, 3291432)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto I
D:
	Y = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto R
	}
	n = Y
S:
	if n == 0 {
		o = Y
		goto T
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aR
T:
	if o == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[35])))
	if int32(uint32(A)>>16) != o {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + aS
	aa = A & 65535
	ab = aa << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	cB = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cB
U:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	aV = Fn10113(m, aU+1943, e)
	a = m.M
	ax = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	bG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aV)
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	Fn9870(m, l0, b+352, b+336, b+320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
F:
	k = base.I32_trunc_sat_f64_u(cy)
	goto G
R:
	n = base.I32_trunc_sat_f64_u(cA)
	goto S
l:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	Fn9162(m, b+592, b+368, 290312, 3291288)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto U
J:
	p = base.I32_trunc_sat_f64_u(cC)
	goto K
j:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	Fn9162(m, b+592, b+224, 244760, 3291576)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ag = b + 592
	G = bY
	goto M
N:
	r = base.I32_trunc_sat_f64_u(cE)
	goto O
k:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	Fn9162(m, b+592, b+128, 290312, 3291648)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto Q
v:
	t = base.I32_trunc_sat_f64_u(cG)
	goto w
g:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9162(m, b+592, b+64, 290480, 3292368)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ap = b + 592
	H = cj
	goto y
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, r, c, z, e, f, az, aA, aB, aC, aD, aE, aF int32
	var aG, g, s, aH, A, B, C, aI, aJ, aK, aL, h, t, aM, D, E int32
	var F, aN, aO, i, j, G, H, aP, aQ, aR, I, k, aS, l, u, aT int32
	var J, K, L, aU, aV, aW, aX, N, n, aY, o, v, aZ, O, P, Q int32
	var a0, a1, R, p, a2, q, w, a3, S, T, U, a4, a5, a6, a7 int32
	var d, a8, V, W, a9, ba, X, bb, bc, Y, Z, bd, be, aa, bf, bg int64
	var bh, bi, ab, ac, bj, bk, bl, bm, bn, ad, ae, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, af, ag, bz, bA, bB, bC, bD, bE, ah, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var x, y, ai, aj, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var ak, al, am, an, b8, b9, ca, cb, cc, cd, ce, cf, ao, ap, aq, ar int64
	var cg, ch, ci, cj int64
	var ck, as, at, au, av, cl, cm, cn, co, cp, cq, cr, cs, ct float64
	aw = m.G0
	b = aw - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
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
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+z))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(z)
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto m
	}
	e = r
n:
	f = c + e
	az = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
e:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	W = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	Fn9906(m, b+704, b+560, b+544)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(X+-1) {
		goto o
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+704))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto b
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto p
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	Fn9166(m, b+816, b+464, 146384, b+448, 3264288, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	I = 0
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bS == 7 {
		goto q
	}
	k = I
r:
	if k == 0 {
		l = I
		goto s
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aS
s:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + aT
	K = u & 65535
	L = K << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bT
	cp = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cp
t:
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	ai = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn9870(m, b+752, b+416, b+400, b+384)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aW == 0 {
		goto u
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	Fn9166(m, b+736, b+368, 164736, b+352, 3264432, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	N = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 7 {
		goto v
	}
	n = N
w:
	if n == 0 {
		o = N
		goto x
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aY
x:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[38])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	O = c + aZ
	P = v & 65535
	Q = P << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	cr = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cr
y:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	am = 4639305750517121024
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	Fn9870(m, b+640, b+320, b+304, b+288)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cb
	R = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cc == 7 {
		goto z
	}
	p = R
A:
	if p == 0 {
		q = R
		goto B
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a2
B:
	if q == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[39])))
	if int32(uint32(w)>>16) != q {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	S = c + a3
	T = w & 65535
	U = T << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cd
	ct = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ct
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	ar = 4681903579756232704
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn9876(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		m.G0 = b + 2896
		return
	}
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(ck)
	goto n
b:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	Z = 4639305750517121024
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	Fn9906(m, b+672, b+512, b+496)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aa+-1) {
		goto C
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+672))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto c
	}
j:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	cl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cl))+12))
	if aE == 0 {
		goto D
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn10157(m, b+768, b+192, 111680, 3264072)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bk
	if e != 0 {
		goto E
	}
	g = 0
F:
	if g == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+3264144+g<<2&28)))
	if int32(uint32(s)>>16) != g {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = c + aH
	B = s & 65535
	C = B << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	cm = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cm
G:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	Fn9881(m, b+720, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn9870(m, b+800, b+128, b+112, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto e
o:
	if X == 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	aB = Fn10003(m, b+528)
	a = m.M
	if aB != 0 {
		goto c
	}
	goto b
C:
	if aa == 0 {
		goto j
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	aD = Fn10003(m, b+480)
	a = m.M
	if aD != 0 {
		goto c
	}
	goto j
D:
	if e != 0 {
		goto H
	}
	h = 0
I:
	if h == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3264216+h<<2&28)))
	if int32(uint32(t)>>16) != h {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = c + aM
	E = t & 65535
	F = E << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	cn = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cn
J:
	af = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	Fn9881(m, b+640, b+64, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	i = Fn10049(m, az, 72)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	G = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	Fn10109(m, i, H, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(i)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn9301(m, b+640, b+G, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bJ
	goto e
E:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	g = aG
	goto F
k:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	Fn9162(m, b+640, b+176, 289248, 3264144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto G
H:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	h = aL
	goto I
l:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn9162(m, b+640, b+80, 289248, 3264216)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto J
u:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = base.I32_trunc_sat_f64_u(co)
	goto r
f:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	Fn9162(m, b+640, b+432, 264544, 3264360)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto t
v:
	n = base.I32_trunc_sat_f64_u(cq)
	goto w
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	Fn9162(m, b+640, b+336, 268080, 3264504)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	p = base.I32_trunc_sat_f64_u(cs)
	goto A
h:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	Fn9162(m, b+640, b+272, 245008, 3264576)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, aN, A, c, e, aO, f, t, aP, B, C, D int32
	var aQ, aR, E, g, aS, h, u, aT, F, G, H, aU, aV, aW, I, i int32
	var aX, j, v, aY, J, K, L, aZ, a0, a1, a2, N, k, a3, l, w int32
	var a4, O, P, Q, a5, a6, R, n, a7, o, x, a8, S, T, U, a9 int32
	var ba, V, p, bb, q, y, bc, W, X, Y, bd, be, bf, bg, Z, r int32
	var bh, s, z, bi, aa, ab, ac, bj, bk int32
	var d, ad, ae, bl, bm, af, bn, bo, bp, bq, br, bs, ag, ah, bt, bu int64
	var bv, bw, bx, by, ai, aj, bz, bA, bB, bC, bD, bE, bF, bG, ak, al int64
	var am, an, ao, bH, bI, bJ, bK, bL, bM, ap, aq, bN, bO, bP, bQ, bR int64
	var bS, ar, as, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, at, au, av int64
	var aw, b3, b4, b5, b6, ax, ay, b7, b8, az, b9, ca, cb, cc, cd, ce int64
	var cf, cg, aA, aB, ch, ci, cj, ck, aC int64
	var aD, aE, cl, cm, cn, co, cp, cq, aF, aG, cr, cs, ct, cu, cv, cw float64
	var aH, aI, cx, cy float64
	aJ = m.G0
	b = aJ - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+736)) < 131073 {
		goto d
	}
	Fn8678(m, b+736)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	d = 0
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
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	ae = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	Fn9906(m, b+592, b+512, b+496)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(af+-1) {
		goto o
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto e
	}
c:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
p:
	m.G0 = b + 2800
	return
a:
	return
e:
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto q
	}
	e = A
r:
	if e == 0 {
		f = A
		goto s
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aO
s:
	if f == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(t)>>16) != f {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + aP
	C = t & 65535
	D = C << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bq
	cm = *(*float64)(unsafe.Add(a, uint32(B+D+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cm
t:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	Fn10157(m, b+688, b+448, 262944, 3645960)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bu
	E = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto u
	}
	g = E
v:
	if g == 0 {
		h = E
		goto w
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aS
w:
	if h == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(u)>>16) != h {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + aT
	G = u & 65535
	H = G << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bw
	co = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = co
x:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	Fn9881(m, b+672, b+416, b+400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	Fn9907(m, b+2784, b+384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	I = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto y
	}
	i = I
z:
	if i == 0 {
		j = I
		goto A
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aX
A:
	if j == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[42])))
	if int32(uint32(v)>>16) != j {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aY
	K = v & 65535
	L = K << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bE
	cq = *(*float64)(unsafe.Add(a, uint32(J+L+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cq
B:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn10157(m, b+2784, b+352, 97528, 3646176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn1472(m, b+2784, b+336)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(ao+-1) {
		goto C
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto i
	}
b:
	Z = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto D
	}
	r = Z
E:
	if r == 0 {
		s = Z
		goto F
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bh
F:
	if s == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[43])))
	if int32(uint32(z)>>16) != s {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aa = c + bi
	ab = z & 65535
	ac = ab << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ce
	cy = *(*float64)(unsafe.Add(a, uint32(aa+ac+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cy
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn9870(m, b+2784, b+32, b+16, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
o:
	if af == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	aN = Fn10003(m, b+480)
	a = m.M
	if aN == 0 {
		goto c
	}
	goto e
q:
	e = base.I32_trunc_sat_f64_u(cl)
	goto r
f:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	Fn9162(m, b+2784, b+464, 245536, 3645888)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
u:
	g = base.I32_trunc_sat_f64_u(cn)
	goto v
g:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	Fn9162(m, b+2784, b+432, 244960, 3646032)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto x
y:
	i = base.I32_trunc_sat_f64_u(cp)
	goto z
h:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn9162(m, b+2784, b+368, 245536, 3646104)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto B
i:
	N = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 7 {
		goto G
	}
	k = N
H:
	if k == 0 {
		l = N
		goto I
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a3
I:
	if l == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[44])))
	if int32(uint32(w)>>16) != l {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + a4
	P = w & 65535
	Q = P << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bK
	cs = *(*float64)(unsafe.Add(a, uint32(O+Q+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cs
J:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	Fn9881(m, b+656, b+288, b+272)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto K
	}
	n = R
L:
	if n == 0 {
		o = R
		goto M
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a7
M:
	if o == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[45])))
	if int32(uint32(x)>>16) != o {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + a8
	T = x & 65535
	U = T << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bQ
	cu = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cu
N:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bT
	bX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	Fn9876(m, b+624, b+240, b+224, b+208, b+192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto O
	}
	p = V
P:
	if p == 0 {
		q = V
		goto Q
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bb
Q:
	if q == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(y)>>16) != q {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + bc
	X = y & 65535
	Y = X << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b0
	cw = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cw
R:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	av = 4682000886535290880
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn9876(m, b+2784, b+160, b+144, b+128, b+112)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn9906(m, b+544, b+96, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(az+-1) {
		goto S
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto b
	}
T:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto p
C:
	if ao == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	a2 = Fn10003(m, b+320)
	a = m.M
	if a2 == 0 {
		goto b
	}
	goto i
G:
	k = base.I32_trunc_sat_f64_u(cr)
	goto H
l:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	Fn9162(m, b+2784, b+304, 278232, 3646248)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto J
K:
	n = base.I32_trunc_sat_f64_u(ct)
	goto L
m:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	Fn9162(m, b+2784, b+256, 278256, 3646320)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto N
O:
	p = base.I32_trunc_sat_f64_u(cv)
	goto P
n:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	Fn9162(m, b+2784, b+176, 244464, 3646392)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto R
S:
	if az == 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	bg = Fn10003(m, b+64)
	a = m.M
	if bg == 0 {
		goto b
	}
	goto T
D:
	r = base.I32_trunc_sat_f64_u(cx)
	goto E
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	Fn9162(m, b+2784, b+48, 227976, 3646464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, d, c, aj, ak, al, am, an, ao, l, ap, w, x int32
	var g, y, n, aq, ar, as, z, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, A, o, aD, aE, aF, p, B, h, aG, aH, C, aI, aJ, D, i int32
	var E, aK, aL, aM, aN int32
	var e, F, G, aO, aP, aQ, aR, aS, aT, H, I, aU, aV, J, aW, aX int64
	var K, L, k, aY, aZ, a0, a1, N, a2, j, a3, q, O, a4, a5, r int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, s, bA int64
	var P, bB, bC, bD, bE, bF, bG, bH, bI, Q, bJ, bK, bL, bM, R, S int64
	var bN, bO, bP, bQ, bR, bS, bT, T, U, bU, bV, bW, V, W, bX, bY int64
	var bZ, b0, b1, b2, X, b3, b4, Y, Z int64
	var t, b5, b6, b7, b8, b9, aa, u, f, ca, cb, cc, cd, ab, ce, v float64
	var cf, ac, ad, ae, cg, ch, ci, af, cj float64
	ag = m.G0
	b = ag - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+848)) < 131073 {
		goto f
	}
	Fn8678(m, b+848)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b6
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	Fn9876(m, b+784, b+608, b+592, b+576, b+560)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if ak != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	al = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(b7))))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(al)
	l = b + 768
g:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	b9 = *(*float64)(unsafe.Add(a, uint32(l)))
	aa = base.F64_add(b9, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aa
	u = aa
m:
	if base.F64_ge(u, float64(0)) == 0 {
		goto n
	}
	f = u
o:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = t
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	ca = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ca
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	cb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cb
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	Fn9876(m, b+704, b+480, b+464, b+448, b+432)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	w = base.I32_wrap_i64(N)
	if w != 72 {
		goto p
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto h
	}
	g = base.I32_trunc_sat_f64_u(f)
q:
	if 2147483646 < uint32(g) {
		goto i
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto i
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+784))
	y = base.I32_trunc_sat_f64_u(cc)
	n = d + y
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aq) <= uint32(g) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ar) <= uint32(g) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+as+g<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto r
	}
	r = 1
	v = base.F64_reinterpret_i64(j)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = v
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 7 {
		goto k
	}
	cf = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cf) != 0 {
		goto k
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	Fn10157(m, b+832, b+304, 139696, 5862336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	az = Fn10129(m, b+288, 615224, 4)
	a = m.M
	if az != 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	Fn10157(m, b+816, b+272, 139696, 5862408)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	aB = Fn10129(m, b+256, 123736, 6)
	a = m.M
	if aB != 0 {
		goto b
	}
k:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	Fn10157(m, b+704, b+240, 132312, 5862480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bA
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+816))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P != 1 {
		goto s
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(ac, ad) != 0 {
		goto b
	}
c:
	ae = base.F64_add(f, float64(-1))
	if base.F64_ge(ae, float64(0)) != 0 {
		f = ae
		goto o
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = t
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	cg = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn10157(m, b+704, b+144, 487464, 5862624)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bK
	ch = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ch
	p = Fn10106(m, 0, 2)
	a = m.M
	B = 3
	Fn9120(m, b+704, B)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bM
	ci = *(*float64)(unsafe.Add(a, uint32(b)+784))
	h = d + base.I32_trunc_sat_f64_u(ci)
	aG = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aG)
	aH = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(aH)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	R = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = R
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if C != 0 {
		goto t
	}
	aI = Fn10115(m, 843104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aI)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn9394(m, b+704, b+128, 2539896, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	Fn10112(m, p, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+p))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 72
	af = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = af
	D = 4
	Fn9120(m, b+704, D)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	cj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	i = d + base.I32_trunc_sat_f64_u(cj)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 122161091
	T = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695489007990079488
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = T
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if E != 0 {
		goto v
	}
	aK = Fn10115(m, 843144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aK)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	Fn9394(m, b+704, b+80, 2539968, b+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
w:
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	Fn9876(m, b+704, b+48, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
x:
	m.G0 = b + 2896
	return
a:
	return
l:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	Fn9872(m, b+768, b+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if base.I32_wrap_i64(H) != 4 {
		goto y
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	Fn9070(m, b+752, 1, b+512, b+496)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	u = b8
	goto m
y:
	if H == 1 {
		l = b + 768
		goto g
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	Fn9067(m, b+704, b+528)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = b + 704
	goto g
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	Fn10157(m, b+704, b+160, 842448, 5862552)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto x
p:
	if w&-129 != 67 {
		goto z
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn9060(m, b+704, b+384, b+368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bh
	goto e
h:
	if base.F64_gt(f, float64(0)) != 0 {
		goto A
	}
	x = 0
B:
	g = x
	goto q
A:
	x = -1
	goto B
i:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	Fn9878(m, b+704, b+352, b+336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(y)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	Fn9424(m, b+704, b+320, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+704))
	r = a5
	v = ce
	goto j
r:
	if j&4398046511104 == 0 {
		goto C
	}
	z = b + 704
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+704))
	q = a3
	ab = cd
D:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		v = ab
		goto j
	}
	goto d
C:
	q = int64(uint64(j)>>43) & 255
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto D
z:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	Fn9878(m, b+704, b+416, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	goto e
s:
	A = base.I32_wrap_i64(s)
	o = base.I32_wrap_i64(P)
	if o&-129 != 67 {
		goto E
	}
	if A&-129 == 67 {
		goto F
	}
E:
	if o != A {
		goto c
	}
	if o != 4 {
		goto G
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	aD = Fn10146(m, b+224, b+208)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto c
G:
	if base.I32_trunc_sat_f64_u(ac) == base.I32_trunc_sat_f64_u(ad) {
		goto b
	}
	goto c
F:
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	aE = Fn10130(m, b+192, b+176)
	a = m.M
	if aE == 0 {
		goto c
	}
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(C)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(E)
	goto w
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, aA, aB, K, c, n, aC, o, q, aD, L, N, O, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, P, aM, aN, Q, aO, aP, aQ, aR, R, r int32
	var S, s, T, d, U, aS, aT, V, aU, aV, t, aW, aX, aY, W, aZ int32
	var j, X, f, a0, a1, a2, Y, a3, a4, a5, a6, Z, a7, aa, u, a8 int32
	var k, a9, ba, bb, bc, v, w, x, bd, be, bf, bg, bh, ab, bi, bj int64
	var bk, bl, bm, bn, bo, bp, ac, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var y, bz, bA, bB, bC, ad, bD, bE, ae, bF, af, ag, bG, bH, ah, ai int64
	var g, bI, z, aj, bJ, bK, A, bL, bM, B, h, ak, al, bN, bO, l int64
	var i, bP, C, am, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, p, b4, b5, D, b6, b7, b8 int64
	var b9, ca, an, ao, ap, aq, ar, as, cb, cc, at, au, cd, ce, cf, av float64
	var cg, E, F, ch, G, aw, e, ci, ax, cj, H, I, ay, J, ck float64
	az = m.G0
	b = az - 2656
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+592)) < 131073 {
		goto o
	}
	Fn8678(m, b+592)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
o:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto y
	}
	n = K
z:
	if n == 0 {
		o = K
		goto A
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aC
A:
	if o == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(q)>>16) != o {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aD
	N = q & 65535
	O = N << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ba
	ca = *(*float64)(unsafe.Add(a, uint32(L+O+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ca
B:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	Fn10157(m, b+2640, b+416, 214544, 4182504)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	if 1 < uint64(x+-1) {
		goto C
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 2656
	return
a:
	return
y:
	n = base.I32_trunc_sat_f64_u(b9)
	goto z
p:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	Fn9162(m, b+2640, b+432, 455032, 4182432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto B
i:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	Fn10157(m, b+560, b+352, 97528, 4182648)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	Fn9878(m, b+496, b+336, b+320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(ac+-1) {
		goto D
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+496))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	P = c + l1
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	cb = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cb
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	Fn10157(m, b+512, b+288, 97528, 4182720)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	Fn9878(m, b+528, b+272, b+256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if y == 0 {
		goto b
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Q = base.I32_trunc_sat_f64_u(cc)
	if y != 7 {
		goto E
	}
	if Q == 0 {
		goto b
	}
E:
	if base.I32_wrap_i64(y) != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aO)
G:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ad+-1) {
		goto H
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+560))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto b
	}
I:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	ag = ae & 4294967295
	if ag == 72 {
		goto J
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	Fn9115(m, b+2640, b+208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10116(m, b+192)
	a = m.M
J:
	cd = *(*float64)(unsafe.Add(a, uint32(b)+560))
	R = base.I32_trunc_sat_f64_u(cd)
	r = c + R
	ce = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = base.I32_trunc_sat_f64_u(ce)
	s = c + S
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d = 0
j:
	if ag != 72 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if U <= d {
		goto s
	}
	if uint32(U) <= uint32(d) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aS) <= uint32(d) {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aT+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto L
	}
	A = 1
	E = base.F64_reinterpret_i64(g)
t:
	j = d + 1
	l = A
	e = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e
	if T != 72 {
		goto M
	}
	if l != 1 {
		goto l
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto u
	}
	f = base.I32_trunc_sat_f64_u(e)
N:
	if 2147483646 < uint32(f) {
		goto v
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(a0) <= uint32(f) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(a1) <= uint32(f) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+a2+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto O
	}
	I = base.F64_reinterpret_i64(i)
P:
	Z = 1
	ay = float64(0)
	if base.F64_gt(I, ay)|base.F64_lt(I, ay) != Z {
		d = j
		goto j
	}
	aa = Z
Q:
	u = aa
	D = 2
	J = float64(1)
w:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if b6 != 0 {
		goto R
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		goto S
	}
R:
	Fn10117(m)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	Fn9116(m, b+2640, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
S:
	if u == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto c
g:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	Fn10157(m, b+544, b+384, 214584, 4182576)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ab+-1) {
		goto U
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto h
	}
	goto i
C:
	if x == 0 {
		goto g
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	aG = Fn10003(m, b+400)
	a = m.M
	if aG != 0 {
		goto h
	}
	goto g
U:
	if ab == 0 {
		goto i
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	aI = Fn10003(m, b+368)
	a = m.M
	if aI == 0 {
		goto i
	}
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
D:
	if ac == 0 {
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	aL = Fn10003(m, b+304)
	a = m.M
	if aL == 0 {
		goto r
	}
	goto q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
F:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	Fn9872(m, b+2640, b+240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	goto G
H:
	if ad == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	aQ = Fn10003(m, b+224)
	a = m.M
	if aQ != 0 {
		goto I
	}
	goto b
s:
	u = 0
	D = 0
	J = float64(0)
	goto w
V:
	aa = 1
	goto Q
K:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	Fn9207(m, b+2640, b+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	F = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+544))
	t = c + base.I32_trunc_sat_f64_u(ch)
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aW) < 3 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aX) <= 2 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+aY)+16))
	if h == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(h) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(al+-1) {
		goto X
	}
	G = float64(0)
	aw = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(aw, G)|base.F64_lt(aw, G) != 1 {
		j = d
		l = B
		e = F
		goto k
	}
	u = 0
	D = 0
	J = G
	goto w
d:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(R)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn9424(m, b+2640, b+144, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	A = bK
	E = cg
	goto t
L:
	if g&4398046511104 == 0 {
		goto Y
	}
	V = b + 2640
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	z = bI
	av = cf
Z:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		E = av
		goto t
	}
	goto d
Y:
	z = int64(uint64(g)>>43) & 255
	av = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto Z
m:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	goto n
W:
	if h&4398046511104 != 0 {
		W = b + 464
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto n
X:
	if al == 0 {
		j = d
		l = B
		e = F
		goto k
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	aZ = Fn10003(m, b+160)
	a = m.M
	if aZ != 0 {
		goto s
	}
	j = d
	l = B
	e = F
	goto k
aa:
	if p == 0 {
		d = j
		goto j
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	a7 = Fn10003(m, b+16)
	a = m.M
	if a7 == 0 {
		d = j
		goto j
	}
	goto V
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = p
	if 1 < uint64(p+-1) {
		goto aa
	}
	I = H
	goto P
f:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	p = b3
	H = cj
	goto x
l:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	Fn9878(m, b+2640, b+96, b+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
M:
	if T&-129 != 67 {
		goto l
	}
	if l != 1 {
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	Fn9060(m, b+2640, b+128, b+112)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
u:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ab
	}
	X = 0
ac:
	f = X
	goto N
ab:
	X = -1
	goto ac
v:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn9878(m, b+2640, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(S)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	Fn9424(m, b+2640, b+32, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
O:
	if i&4398046511104 == 0 {
		goto ad
	}
	Y = b + 2640
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	C = bP
	ax = ci
ae:
	if base.I32_wrap_i64(C) != 0 {
		p = C
		H = ax
		goto x
	}
	goto e
ad:
	C = int64(uint64(i)>>43) & 255
	ax = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ae
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn2977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, h, s, d, i, an, t, ao, ap, u, j, aq, v int32
	var ar, as, w, k, at, x, au, av, y, l, aw, z, ax, ay, A, n int32
	var az, B, aA, aB, C, o, aC, D, aD, aE, E, p, aF, F, aG, aH int32
	var G, q, aI, H, aJ, aK, I, e, J, aL, aM, g, aN, aO, aP, aQ int32
	var K, c, L, r, N, aR, aS, aT, aU int32
	var f, O, aV, aW, aX, aY, P, aZ, a0, a1, a2, Q, a3, a4, a5, a6 int64
	var R, a7, a8, a9, ba, S, bb, bc, bd, be, T, bf, bg, bh, bi, U int64
	var bj, bk, bl, bm, V, bn, bo, bp, bq, W, br, bs, bt, X, bu, bv int64
	var Y, Z, bw, bx, by, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, bz, bA float64
	ak = m.G0
	b = ak - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	s = 2
	Fn9120(m, b+624, s)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = d + base.I32_trunc_sat_f64_u(ab)
	an = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694937671628226560
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694937534189273088
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if t != 0 {
		goto c
	}
	ao = Fn10115(m, 778904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	Fn9394(m, b+464, b+304, 2513400, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	u = 2
	Fn9120(m, b+608, u)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(b)+608))
	j = d + base.I32_trunc_sat_f64_u(ac)
	aq = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694938358822993920
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694938221384040448
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if v != 0 {
		goto e
	}
	ar = Fn10115(m, 778968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ar)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	Fn9394(m, b+464, b+272, 2513472, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	w = 2
	Fn9120(m, b+592, w)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+592))
	k = d + base.I32_trunc_sat_f64_u(ad)
	at = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694938908578807808
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694938771139854336
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if x != 0 {
		goto g
	}
	au = Fn10115(m, 779032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(au)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	Fn9394(m, b+464, b+240, 2513544, b+224)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	y = 2
	Fn9120(m, b+576, y)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = d + base.I32_trunc_sat_f64_u(ae)
	aw = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694939320895668224
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694938771139854336
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if z != 0 {
		goto i
	}
	ax = Fn10115(m, 779080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ax)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	Fn9394(m, b+464, b+208, 2513616, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	A = 2
	Fn9120(m, b+560, A)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+560))
	n = d + base.I32_trunc_sat_f64_u(af)
	az = 50115
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4694939733212528640
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if B != 0 {
		goto k
	}
	aA = Fn10115(m, 779128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aA)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn9394(m, b+464, b+176, 2513688, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
l:
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	C = 2
	Fn9120(m, b+544, C)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+544))
	o = d + base.I32_trunc_sat_f64_u(ag)
	aC = 50115
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 4694940145529389056
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if D != 0 {
		goto m
	}
	aD = Fn10115(m, 779184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aD)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn9394(m, b+464, b+144, 2513760, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	E = 2
	Fn9120(m, b+528, E)
	a = m.M
	ah = *(*float64)(unsafe.Add(a, uint32(b)+528))
	p = d + base.I32_trunc_sat_f64_u(ah)
	aF = 50115
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 4694940626565726208
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if F != 0 {
		goto o
	}
	aG = Fn10115(m, 779240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aG)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn9394(m, b+464, b+112, 2513832, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
p:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	G = 2
	Fn9120(m, b+512, G)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+512))
	q = d + base.I32_trunc_sat_f64_u(ai)
	aI = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4694941107602063360
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if H != 0 {
		goto q
	}
	aJ = Fn10115(m, 779288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aJ)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	Fn9394(m, b+464, b+80, 2513904, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
r:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	I = 8
	Fn9120(m, b+496, I)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ad
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = ae
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = af
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = ag
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = ah
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = ai
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if J != 0 {
		goto s
	}
	aL = Fn10115(m, 779320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(aL)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	br = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	Fn9394(m, b+464, b+48, 2513976, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
t:
	g = d + h
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aj
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto u
	}
	Fn10056(m, h)
	a = m.M
u:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	aP = Fn10113(m, aO+6530, aN)
	a = m.M
	aQ = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(aP)
	Fn10056(m, h)
	a = m.M
	K = 28
	Fn9120(m, b+464, K)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	bz = *(*float64)(unsafe.Add(a, uint32(b)+624))
	c = d + base.I32_trunc_sat_f64_u(bz)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694942413272121344
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4694942207113691136
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694942619430551552
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	Y = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694942756869505024
	r = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694942963027935232
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694943169186365440
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694943306625318912
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694943444064272384
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694943581503225856
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694943718942179328
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694943856381132800
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694943993820086272
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694944268697993216
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694944612295376896
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694944818453807104
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4694944955892760576
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if N != 0 {
		goto v
	}
	aR = Fn10115(m, 779744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aR)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9394(m, b+464, b+16, 2514048, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
w:
	bA = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bA
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto x
	}
	Fn10056(m, h)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	aU = Fn10113(m, aT+6531, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aU)
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(v)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(x)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(z)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(B)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(D)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(F)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(H)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(J)
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(N)
	goto w
}
func Fn3070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, az, aA, d, e, aB, u, aC, aD, aE, v, aF, aG, w, aH int32
	var aI, x, f, aJ, g, q, aK, y, z, A, aL, aM, aN, B, h, aO int32
	var i, r, aP, C, D, E, aQ, aR, aS, F, j, aT, k, s, aU, G int32
	var H, I, aV, aW, aX, J, l, aY, n, t, aZ, K, L, N, a0, a1 int32
	var O, a2, a3, a4, a5, P, a6, a7 int32
	var c, Q, a8, a9, ba, R, bb, bc, S, bd, be, bf, bg, T, bh, bi int64
	var U, bj, bk, V, W, bl, bm, bn, bo, X, Y, bp, bq, br, bs, Z int64
	var aa, bt, bu, bv, bw, ab, ac, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, ad, ae, bH, bI, bJ, bK, af, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var ag, ah, ai, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, aj, o, b7, b8, b9, ak, ca, cb, al, am int64
	var cc, an, ao, cd, ce, ap, aq, cf, cg, ch, ci, cj, ck, ar, as, cl float64
	var cm, cn, co, at, au, av, aw, ax, p float64
	ay = m.G0
	b = ay - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+784)) < 131073 {
		goto f
	}
	Fn8678(m, b+784)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	u = d + aB
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(u)+480)))
	cc = *(*float64)(unsafe.Add(a, uint32(u)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	Fn9870(m, b+592, b+496, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(R+-1) {
		goto p
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto g
	}
h:
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto q
	}
	if base.F64_eq(ax, float64(92)) != 0 {
		goto b
	}
c:
	p = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2832
	return
a:
	return
b:
	p = float64(1)
	goto d
g:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	v = d + aE
	S = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	cd = *(*float64)(unsafe.Add(a, uint32(v)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cd
	if S == 0 {
		goto r
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn9166(m, b+736, b+432, 304, b+416, 3633936, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	w = d + aG
	T = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	ce = *(*float64)(unsafe.Add(a, uint32(w)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ce
	if T != 9 {
		goto s
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	Fn8778(m, b+560, b+320)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(U+-1) {
		goto t
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto i
	}
j:
	F = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto u
	}
	j = F
v:
	if j == 0 {
		k = F
		goto w
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aT
w:
	if k == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[62])))
	if int32(uint32(s)>>16) != k {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + aU
	H = s & 65535
	I = H << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	ck = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ck
x:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn8800(m, b+720, b+192, b+176)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
y:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bK
z:
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto A
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+736))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto l
	}
	goto b
p:
	if R == 0 {
		goto h
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	aD = Fn10003(m, b+448)
	a = m.M
	if aD == 0 {
		goto h
	}
	goto g
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	Fn10157(m, b+624, b+400, 97168, 6209088)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	B = 0
	ch = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto B
	}
	h = B
C:
	if h == 0 {
		i = B
		goto D
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aO
D:
	if i == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[63])))
	if int32(uint32(r)>>16) != i {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	C = d + aP
	D = r & 65535
	E = D << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	ci = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ci
E:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ac
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	Fn9870(m, b+544, b+368, b+352, b+336)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bC
	goto z
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn10157(m, b+688, b+288, 97168, 3634008)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto F
	}
	f = x
G:
	if f == 0 {
		g = x
		goto H
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aJ
H:
	if g == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[64])))
	if int32(uint32(q)>>16) != g {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	y = d + aK
	z = q & 65535
	A = z << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	cg = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cg
I:
	X = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn9870(m, b+720, b+256, b+240, b+224)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
t:
	if U == 0 {
		goto j
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	aH = Fn10003(m, b+304)
	a = m.M
	if aH == 0 {
		goto j
	}
	goto i
F:
	f = base.I32_trunc_sat_f64_u(cf)
	goto G
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	Fn9162(m, b+544, b+272, 45304, 3634080)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto I
B:
	h = base.I32_trunc_sat_f64_u(ch)
	goto C
m:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	Fn9162(m, b+544, b+384, 45304, 6209160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto E
u:
	j = base.I32_trunc_sat_f64_u(cj)
	goto v
k:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	Fn9162(m, b+544, b+208, 45304, 3634152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto x
l:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bO
	J = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto J
	}
	l = J
K:
	if l == 0 {
		n = J
		goto L
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aY
L:
	if n == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[65])))
	if int32(uint32(t)>>16) != n {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	K = d + aZ
	L = t & 65535
	N = L << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	cm = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cm
M:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	O = d + a1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	cn = *(*float64)(unsafe.Add(a, uint32(O)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cn
	if ai != 9 {
		goto N
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	Fn9604(m, b+544, b+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
O:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	Fn9870(m, b+656, b+96, b+80, b+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	P = d + a5
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(P)+736)))
	co = *(*float64)(unsafe.Add(a, uint32(P)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = co
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	Fn9870(m, b+528, b+48, b+32, b+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ak+-1) {
		goto P
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+528))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto e
	}
	goto b
A:
	if af == 0 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	aX = Fn10003(m, b+160)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto l
J:
	l = base.I32_trunc_sat_f64_u(cl)
	goto K
o:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	Fn9162(m, b+544, b+144, 264936, 3634224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto M
N:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	Fn10157(m, b+544, b+128, 304, 3634296)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b0
	goto O
e:
	av = *(*float64)(unsafe.Add(a, uint32(b)+656))
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if al != 1 {
		goto Q
	}
	if base.F64_eq(av, float64(92)) != 0 {
		goto b
	}
	goto c
P:
	if ak == 0 {
		goto e
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	a7 = Fn10003(m, b)
	a = m.M
	if a7 != 0 {
		goto b
	}
	goto e
Q:
	aw = float64(0)
	if base.I32_wrap_i64(al) != 1 {
		p = aw
		goto d
	}
	if base.I32_trunc_sat_f64_u(av) != 92 {
		p = aw
		goto d
	}
	goto b
q:
	if base.I32_wrap_i64(am) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ax) == 92 {
		goto b
	}
	goto c
	goto c
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, u, X, Y, c, f, v, Z, aa, ab, g, w, ac int32
	var ad, h, x, ae, af, i, y, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, j, z, av, aw, ax, ay int32
	var A, az, aA, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, d, aL int64
	var B, aM, aN, aO, aP, aQ, aR, aS, aT, C, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, D, a2, a3, a4, a5, a6, a7, a8, a9, E, ba, bb, bc, F int64
	var bd, be, bf, G, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, k, H, bu, bv, I, bw, bx, by, J, bz, bA, bB, K, bC int64
	var bD, bE, L, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, N, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, O, b4, b5 int64
	var b6, b7, b8, b9 int64
	var ca, o, p, e, q, P, r, Q, s, R, cb, cc, cd, S, ce, l float64
	var cf, cg, ch, ci, cj, t, T float64
	U = m.G0
	b = U - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+928)) < 131073 {
		goto m
	}
	Fn8678(m, b+928)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
m:
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = base.I32_wrap_i64(A)
	if uint32(u&-5) < 3 {
		goto b
	}
	if u&-129 == 67 {
		goto b
	}
	if A&4294967295 != 7 {
		goto o
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto b
	}
o:
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	Fn10157(m, b+2976, b+752, 585904, 4523856)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	o = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = o
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Y + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+184))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = p
	if n != 1 {
		goto p
	}
	if f != 1 {
		goto d
	}
	if base.F64_ne(o, p) != 0 {
		goto d
	}
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	Fn10157(m, b+2976, b+672, 97528, 4523928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	e = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = q
	P = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if B != 1 {
		goto q
	}
	if g != 1 {
		goto e
	}
	if base.F64_ne(P, q) != 0 {
		goto e
	}
a:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto r
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	Fn10004(m, l0, b+368, b+352)
	a = m.M
c:
	m.G0 = b + 2992
	return
h:
	return
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto s
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto t
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto c
d:
	t = *(*float64)(unsafe.Add(a, uint32(c)+200))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = t
	T = *(*float64)(unsafe.Add(a, uint32(b)+912))
	N = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if N != 1 {
		goto u
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(T, t) != 0 {
		goto i
	}
	goto b
p:
	v = base.I32_wrap_i64(n)
	if v&-129 != 67 {
		goto v
	}
	if f&127 == 67 {
		goto w
	}
v:
	if v != f {
		goto d
	}
	if f != 4 {
		goto x
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	Z = Fn10146(m, b+736, b+720)
	a = m.M
	if Z != 0 {
		goto d
	}
	goto k
x:
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p) {
		goto d
	}
	goto k
w:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	aa = Fn10130(m, b+704, b+688)
	a = m.M
	if aa != 0 {
		goto k
	}
	goto d
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	if 1 < uint64(d+-1) {
		goto z
	}
	S = float64(0)
	if base.F64_gt(e, S)|base.F64_lt(e, S) == 1 {
		goto n
	}
	k = d
	l = e
l:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l4))) = l
	cf = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cf
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	ao = Fn10154(m, b+304, b+288)
	a = m.M
	if ao != 0 {
		goto j
	}
	cg = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cg
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	ap = Fn10154(m, b+272, b+256)
	a = m.M
	if ap != 0 {
		goto j
	}
	ch = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ch
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	aq = Fn10154(m, b+240, b+224)
	a = m.M
	if aq != 0 {
		goto j
	}
	ci = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ci
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	ar = Fn10154(m, b+208, b+192)
	a = m.M
	if ar != 0 {
		goto j
	}
	cj = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cj
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	as = Fn10154(m, b+176, b+160)
	a = m.M
	if as == 0 {
		goto A
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto B
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto c
e:
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = r
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if C != 1 {
		goto C
	}
	if h != 1 {
		goto f
	}
	if base.F64_ne(Q, r) != 0 {
		goto f
	}
	goto a
q:
	w = base.I32_wrap_i64(B)
	if w&-129 != 67 {
		goto D
	}
	if g&127 == 67 {
		goto E
	}
D:
	if w != g {
		goto e
	}
	if g != 4 {
		goto F
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	ac = Fn10146(m, b+656, b+640)
	a = m.M
	if ac != 0 {
		goto e
	}
	goto a
E:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	ad = Fn10130(m, b+624, b+608)
	a = m.M
	if ad != 0 {
		goto a
	}
	goto e
F:
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(q) {
		goto e
	}
	goto a
f:
	s = *(*float64)(unsafe.Add(a, uint32(c)+40))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = s
	R = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if D != 1 {
		goto G
	}
	if i != 1 {
		goto g
	}
	if base.F64_ne(R, s) != 0 {
		goto g
	}
	goto a
C:
	x = base.I32_wrap_i64(C)
	if x&-129 != 67 {
		goto H
	}
	if h&127 == 67 {
		goto I
	}
H:
	if x != h {
		goto f
	}
	if h != 4 {
		goto J
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	ae = Fn10146(m, b+592, b+576)
	a = m.M
	if ae != 0 {
		goto f
	}
	goto a
I:
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	af = Fn10130(m, b+560, b+544)
	a = m.M
	if af != 0 {
		goto a
	}
	goto f
J:
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(r) {
		goto f
	}
	goto a
g:
	cb = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cb
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	ba = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	ai = Fn10154(m, b+464, b+448)
	a = m.M
	if ai != 0 {
		goto a
	}
	cc = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cc
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	bd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	aj = Fn10154(m, b+432, b+416)
	a = m.M
	if aj != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	bi = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	ak = Fn10154(m, b+400, b+384)
	a = m.M
	if ak == 0 {
		goto y
	}
	goto a
G:
	y = base.I32_wrap_i64(D)
	if y&-129 != 67 {
		goto K
	}
	if i&127 == 67 {
		goto L
	}
K:
	if y != i {
		goto g
	}
	if i != 4 {
		goto M
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	ag = Fn10146(m, b+528, b+512)
	a = m.M
	if ag != 0 {
		goto g
	}
	goto a
L:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ah = Fn10130(m, b+496, b+480)
	a = m.M
	if ah != 0 {
		goto a
	}
	goto g
M:
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(s) {
		goto g
	}
	goto a
r:
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto c
n:
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	Fn10157(m, b+2976, b+320, 585904, 4524000)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	k = bt
	l = ce
	goto l
z:
	if d == 0 {
		k = 0
		l = e
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	am = Fn10003(m, b+336)
	a = m.M
	if am == 0 {
		k = d
		l = e
		goto l
	}
	goto n
A:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto N
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto c
B:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto c
N:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto c
u:
	z = base.I32_wrap_i64(N)
	if z&-129 != 67 {
		goto O
	}
	if j&127 == 67 {
		goto P
	}
O:
	if z != j {
		goto b
	}
	if j != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	av = Fn10146(m, b+80, b+64)
	a = m.M
	if av == 0 {
		goto i
	}
	goto b
Q:
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(t) {
		goto i
	}
	goto b
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	aw = Fn10130(m, b+48, b+32)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto i
t:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
s:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto c
}
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var am, b, an, ao, l, n, o, u, v, ap, aq, ar, as, at, w, au int32
	var av, x, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM int32
	var c, y, z, aN, aO, aP, A, B, aQ, aR, aS, aT, C, D, E, F int64
	var G, aU, p, H, I, J, K, aV, q, L, N, O, P, aW, r, Q int64
	var R, S, T, aX, s, U, V, W, X, aY, t, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, i, a7, a8, a9, Y, Z, ba, bb, bc, bd, j, be, bf int64
	var bg, bh, bi, bj, bk, bl, aa, bm, bn, ab, ac, bo, bp, bq, br, bs int64
	var bt, ad, ae, af, ag, bu, bv, bw, bx, by, bz, k, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, ah, ai, bW, bX, aj int64
	var bY, bZ, d, e, f, g, h, b0, ak, al float64
	am = m.G0
	b = am - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+896)) < 131073 {
		goto h
	}
	Fn8678(m, b+896)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn10114(m, l1, 1)
	a = m.M
	o = l + n
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = bY
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto r
	}
	Fn10056(m, n)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(u)
	v = l + u
	z = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	bZ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	Fn10157(m, b+848, b+568, 376, 2963904)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	Fn8763(m, b+736, b+552)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	B = 4687648253133455360
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	Fn9218(m, b+832, b+536, b+520, b+504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto t
	}
	G = F
u:
	p = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	J = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(J) {
		goto w
	}
	K = J
x:
	q = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto d
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	O = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(O) {
		goto z
	}
	P = O
A:
	r = P
k:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	R = Q + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	S = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(S) {
		goto C
	}
	T = S
D:
	s = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	U = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto f
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	W = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(W) {
		goto F
	}
	X = W
G:
	t = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	Fn9895(m, b+648, b+488, b+472, b+456, 5, b+664)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	Fn10157(m, b+880, b+440, 132024, 2963976)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a7
	if i == 0 {
		goto n
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	w = base.I32_trunc_sat_f64_u(b0)
	if i != 7 {
		goto H
	}
	if w == 0 {
		goto n
	}
H:
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	av = Fn10113(m, au+1364, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(av)
	x = base.I32_wrap_i64(i)
	if x == 81 {
		goto I
	}
	if x != 72 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+w)+12))
	if aw == 0 {
		goto K
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn10157(m, b+800, b+280, 97256, 2964120)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	Fn9870(m, b+816, b+264, b+248, b+232)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
L:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
o:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	Fn10157(m, b+864, b+104, 127048, 2964192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn9891(m, b+648, b+88, b+72)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aJ == 0 {
		goto M
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	Fn9166(m, b+648, b+56, 127048, b+40, 2964264, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bV
	ah = 4683776322936242176
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn8736(m, b+648, b+24, b+8)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 2944
		return
	}
a:
	return
b:
	p = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	aU = Fn9997(m, d)
	a = m.M
	p = aU
	goto i
t:
	G = 9221120237041090560
	goto u
c:
	q = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
v:
	if base.F64_ge(e, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	aV = Fn9997(m, e)
	a = m.M
	q = aV
	goto j
w:
	K = 9221120237041090560
	goto x
d:
	r = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	aW = Fn9997(m, f)
	a = m.M
	r = aW
	goto k
z:
	P = 9221120237041090560
	goto A
e:
	s = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
B:
	if base.F64_ge(g, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
Q:
	aX = Fn9997(m, g)
	a = m.M
	s = aX
	goto l
C:
	T = 9221120237041090560
	goto D
f:
	t = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto m
E:
	if base.F64_ge(h, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	aY = Fn9997(m, h)
	a = m.M
	t = aY
	goto m
F:
	X = 9221120237041090560
	goto G
p:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	goto o
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	Fn9106(m, b+784, b+328, b+312, b+296)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto p
n:
	Fn10017(m, 42, 97192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	Fn10157(m, b+768, b+168, 97256, 6196848)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	Fn9870(m, b+648, b+152, b+136, b+120)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	goto o
I:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn8778(m, b+616, b+424)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	if 1 < uint64(aa+-1) {
		goto S
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+616))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto q
	}
	goto g
K:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	be = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	Fn8733(m, b+816, b+216, b+200, b+184)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto L
q:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	Fn10157(m, b+752, b+392, 97256, 6196776)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	Fn9870(m, b+784, b+376, b+360, b+344)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto p
S:
	if aa == 0 {
		goto g
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	aA = Fn10003(m, b+408)
	a = m.M
	if aA == 0 {
		goto g
	}
	goto q
M:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var an, b, ao, ap, B, r, c, aq, C, ar, as, d, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var j, aF, aG, aH, aI, aJ, aK, s, aL, aM, D, aN, aO, aP, aQ, aR int64
	var E, aS, F, G, aT, t, aU, k, H, I, J, aV, u, l, K, L int64
	var N, aW, v, O, P, Q, aX, w, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, x, a7, n, R, S, T, a8, y, U, V, W, a9, z, X, Y int64
	var Z, aa, ba, A, bb, bc, bd, be, bf, bg, bh, bi, bj, ab, ac, o int64
	var ad, ae, bk, bl, bm, bn, bo, bp, bq, br, bs, af, ag, p, ah, ai int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, aj, ak, q, al, am, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, f, bQ, bR, bS, bT, bU, g, e, bV, h, i, bW, bX, bY float64
	an = m.G0
	b = an - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+896)) < 131073 {
		goto h
	}
	Fn8678(m, b+896)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aI
	bO = *(*float64)(unsafe.Add(a, uint32(l7)))
	bP = *(*float64)(unsafe.Add(a, uint32(l8)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = 6
	Fn9120(m, b+832, B)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	c = r + base.I32_trunc_sat_f64_u(bQ)
	bR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bR
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	aq = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681842556860891136
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aL)
	bS = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bS
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bP
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bO
	C = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	if C != 0 {
		goto o
	}
	ar = Fn10115(m, 187152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ar)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	Fn9394(m, b+784, b+528, 2173632, b+512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
p:
	d = r + l1
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bT
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aR
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	Fn10157(m, b+848, b+496, 103408, 2799168)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aT
	bU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	Fn10157(m, b+784, b+480, 111736, 2799240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+848))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	I = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(I) {
		goto r
	}
	J = I
s:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	e = *(*float64)(unsafe.Add(a, uint32(b)+880))
	l = *(*int64)(unsafe.Add(a, uint32(b)+888))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	L = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(L) {
		goto u
	}
	N = L
v:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	O = s + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	P = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(P) {
		goto x
	}
	Q = P
y:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	Fn9895(m, b+784, b+464, b+448, b+432, 5, b+712)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	bV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bV
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	Fn10157(m, b+784, b+416, 3152, 2799312)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a7
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+848))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	S = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(S) {
		goto A
	}
	T = S
B:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	V = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(V) {
		goto D
	}
	W = V
E:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto g
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	Z = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Z) {
		goto G
	}
	aa = Z
H:
	A = aa
n:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn9895(m, b+784, b+400, b+384, b+368, 5, b+640)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bh
	bW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bW
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	Fn10157(m, b+784, b+352, 128088, 2799384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ac
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	bm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	Fn9924(m, b+784, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bq
	bX = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bX
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	Fn10157(m, b+784, b+240, 124360, 2799456)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	ai = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	bx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	Fn9924(m, b+784, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	bY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bY
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	Fn10157(m, b+784, b+128, 139872, 2799528)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ak
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	am = 4684045978162954240
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	bE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	bG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	Fn9924(m, b+784, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto I
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2944
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(C)
	goto p
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aV = Fn9997(m, g)
	a = m.M
	u = aV
	goto i
r:
	J = 9221120237041090560
	goto s
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
t:
	if base.F64_ge(e, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aW = Fn9997(m, e)
	a = m.M
	v = aW
	goto j
u:
	N = 9221120237041090560
	goto v
d:
	w = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aX = Fn9997(m, f)
	a = m.M
	w = aX
	goto k
x:
	Q = 9221120237041090560
	goto y
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a8 = Fn9997(m, h)
	a = m.M
	y = a8
	goto l
A:
	T = 9221120237041090560
	goto B
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
C:
	if base.F64_ge(e, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	a9 = Fn9997(m, e)
	a = m.M
	z = a9
	goto m
D:
	W = 9221120237041090560
	goto E
g:
	A = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	ba = Fn9997(m, i)
	a = m.M
	A = ba
	goto n
G:
	aa = 9221120237041090560
	goto H
I:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto J
}
func Fn4541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, av, aw, c, q, ax, ay, az, aA, r, aB, aC, B, e, aD int32
	var f, s, aE, C, D, E, aF, aG, aH, F, g, aI, h, t, aJ, G int32
	var H, I, aK, aL, aM, J, i, aN, j, u, aO, K, L, N, aP, aQ int32
	var O, aR, P, k, aS, l, v, aT, Q, R, S, aU, aV, aW, n, aX int32
	var T, aY, aZ, a0, U, o, a1, p, w, a2, V, W, X, a3, a4 int32
	var d, Y, a5, a6, a7, Z, aa, a8, a9, ba, bb, bc, bd, be, bf, ab int64
	var bg, bh, ac, bi, bj, ad, ae, bk, bl, bm, bn, bo, bp, bq, br, x int64
	var y, bs, bt, bu, bv, af, bw, bx, by, bz, bA, bB, ag, ah, ai, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, aj, bM, bN, bO, bP, bQ, ak int64
	var al, bR, bS, bT, bU, bV, am, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, z, A, an, ao, cf, cg int64
	var ch, ci, ap int64
	var cj, ck, cl, cm, aq, ar, cn, co, as, at, cp, cq, cr, cs, ct, cu float64
	var cv, cw, cx float64
	au = m.G0
	b = au - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+928)) < 131073 {
		goto d
	}
	Fn8678(m, b+928)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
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
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	q = c + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	cj = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a5
	Fn10157(m, b+864, b+576, 376, 3196392)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	Fn8763(m, b+704, b+560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = 4688303149746749440
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	Fn9218(m, b+848, b+544, b+528, b+512)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	Fn9881(m, b+912, b+496, b+480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if r < 6 {
		goto c
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ck) == 0) != 0 {
		goto c
	}
	if r|128 == 195 {
		goto c
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	ac = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	Fn9293(m, b+896, b+464, b+448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
m:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	ae = 4687737038697398272
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	bk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn9233(m, b+832, b+432, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bn
	B = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto n
	}
	e = B
o:
	if e == 0 {
		f = B
		goto p
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aD
p:
	if f == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[67])))
	if int32(uint32(s)>>16) != f {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + aE
	D = s & 65535
	E = D << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	cm = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cm
q:
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	Fn9870(m, b+624, b+384, b+368, b+352)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(af+-1) {
		goto r
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto f
	}
b:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	J = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto s
	}
	i = J
t:
	if i == 0 {
		j = J
		goto u
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aN
u:
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[68])))
	if int32(uint32(u)>>16) != j {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aO
	L = u & 65535
	N = L << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	cq = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cq
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bL
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	O = c + aQ
	cr = *(*float64)(unsafe.Add(a, uint32(O)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cr
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(O)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	Fn10157(m, b+784, b+256, 235688, 3196752)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto w
	}
	k = P
x:
	if k == 0 {
		l = P
		goto y
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aS
y:
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[69])))
	if int32(uint32(v)>>16) != l {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + aT
	R = v & 65535
	S = R << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	ct = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ct
z:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn10157(m, b+752, b+224, 263688, 3196896)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	Fn9881(m, b+736, b+208, b+192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	Fn9120(m, b+720, 2)
	a = m.M
	cv = *(*float64)(unsafe.Add(a, uint32(b)+720))
	n = c + base.I32_trunc_sat_f64_u(cv)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = cu
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aX)
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	if T != 0 {
		goto A
	}
	aY = Fn10115(m, 280336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aY)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	bW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	Fn9394(m, b+640, b+176, 2216256, b+160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
B:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	Fn9933(m, b+640, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ca
	U = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto C
	}
	o = U
D:
	if o == 0 {
		p = U
		goto E
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a1
E:
	if p == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[71])))
	if int32(uint32(w)>>16) != p {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + a2
	W = w & 65535
	X = W << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cc
	cx = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cx
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	an = 4638883538052055040
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ch = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	Fn9876(m, b+640, b+48, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
		*(*int64)(unsafe.Add(a, uint32(l0))) = ap
		m.G0 = b + 2976
		return
	}
a:
	return
c:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
	goto m
n:
	e = base.I32_trunc_sat_f64_u(cl)
	goto o
e:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	Fn9162(m, b+640, b+400, 280264, 3196464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto q
f:
	F = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto F
	}
	g = F
G:
	if g == 0 {
		h = F
		goto H
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aI
H:
	if h == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[72])))
	if int32(uint32(t)>>16) != h {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aJ
	H = t & 65535
	I = H << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	co = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = co
I:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	Fn10157(m, b+816, b+304, 263400, 3196608)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(ai+-1) {
		goto J
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+816))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto b
	}
	goto i
r:
	if af == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	aH = Fn10003(m, b+336)
	a = m.M
	if aH == 0 {
		goto b
	}
	goto f
F:
	g = base.I32_trunc_sat_f64_u(cn)
	goto G
l:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	Fn9162(m, b+640, b+320, 245536, 3196536)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto I
J:
	if ai == 0 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	aM = Fn10003(m, b+288)
	a = m.M
	if aM != 0 {
		goto i
	}
	goto b
s:
	i = base.I32_trunc_sat_f64_u(cp)
	goto t
g:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	Fn9162(m, b+640, b+272, 245448, 3196680)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(cs)
	goto x
h:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	Fn9162(m, b+640, b+240, 245536, 3196824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(T)
	goto B
C:
	o = base.I32_trunc_sat_f64_u(cw)
	goto D
j:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	Fn9162(m, b+640, b+64, 264992, 3196968)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, b, aq, ar, as, at, au, av, aw, q, c, h, y, z, f, A int32
	var r, ax, ay, az, B, aA, aB, aC, aD, aE, C, i, aF, j, s, aG int32
	var D, E, F, aH, aI, aJ, aK, G, k, aL, l, t, aM, H, I, J int32
	var aN, aO, aP, aQ, K, n, aR, o, u, aS, L, N, O, aT, aU, aV int32
	var d, P, aW, aX, Q, R, aY, aZ, S, a0, a1, g, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, T, U int64
	var bk, V, bl, bm, bn, v, bo, bp, bq, br, bs, bt, bu, bv, bw, w int64
	var x, W, bx, by, bz, bA, bB, bC, bD, bE, bF, X, Y, bG, bH, bI int64
	var bJ, bK, bL, Z, aa, ab, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ac int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, ad, ae, af, b3, ag, ah, b4, b5 int64
	var b6, b7, b8, b9, ai int64
	var ca, cb, cc, aj, p, e, cd, ak, al, ce, cf, cg, ch, ci, am, an float64
	var cj, ck, cl, ao float64
	ap = m.G0
	b = ap - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+688)) < 131073 {
		goto f
	}
	Fn8678(m, b+688)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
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
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if P != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(ca))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(at)
	q = b + 672
g:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	cc = *(*float64)(unsafe.Add(a, uint32(q)))
	aj = base.F64_add(cc, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aj
	p = aj
q:
	if base.F64_ge(p, float64(0)) == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	y = base.I32_wrap_i64(P)
	e = float64(0)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = e
	if y != 72 {
		goto t
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(e)
u:
	if 2147483646 < uint32(f) {
		goto i
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto i
	}
	cd = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = base.I32_trunc_sat_f64_u(cd)
	r = c + A
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ax) <= uint32(f) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ay) <= uint32(f) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+az+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	if base.I32_wrap_i64(U) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(A)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	Fn9424(m, b+624, b+352, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
w:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	if 1 < uint64(v+-1) {
		goto x
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+656))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
b:
	ao = base.F64_add(e, float64(1))
	if base.F64_le(ao, p) != 0 {
		e = ao
		goto s
	}
r:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2736
	return
a:
	return
p:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	Fn9872(m, b+672, b+512)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if base.I32_wrap_i64(Q) != 4 {
		goto y
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	Fn9070(m, b+656, 1, b+480, b+464)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+656))
	p = cb
	goto q
y:
	if Q == 1 {
		q = b + 672
		goto g
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	Fn9067(m, b+544, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = b + 544
	goto g
c:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	goto d
t:
	if y&-129 != 67 {
		goto z
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	Fn9060(m, b+544, b+416, b+400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	goto e
h:
	if base.F64_gt(e, float64(0)) != 0 {
		goto A
	}
	z = 0
B:
	f = z
	goto u
A:
	z = -1
	goto B
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	Fn9878(m, b+544, b+384, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a7
	goto e
v:
	if g&4398046511104 != 0 {
		B = b + 544
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
z:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	Fn9878(m, b+544, b+448, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	goto e
j:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	C = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto C
	}
	i = C
D:
	if i == 0 {
		j = C
		goto E
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
E:
	if j == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+3102504+j<<2&28)))
	if int32(uint32(s)>>16) != j {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aG
	E = s & 65535
	F = E << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	cf = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cf
F:
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	Fn9933(m, b+544, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn10157(m, b+544, b+224, 97528, 3102576)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	aK = Fn10129(m, b+208, 104008, 11)
	a = m.M
	if aK == 0 {
		goto b
	}
	if base.F64_lt(e, p) == 0 {
		goto G
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	G = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto H
	}
	k = G
I:
	if k == 0 {
		l = G
		goto J
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aL
J:
	if l == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3102648+l<<2&28)))
	if int32(uint32(t)>>16) != l {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aM
	I = t & 65535
	J = I << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	ch = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ch
K:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	ci = *(*float64)(unsafe.Add(a, uint32(h)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn10157(m, b+576, b+64, 237056, 3102720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	Fn9876(m, b+544, b+48, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
x:
	if v == 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	aE = Fn10003(m, b+336)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto j
C:
	i = base.I32_trunc_sat_f64_u(ce)
	goto D
k:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	Fn9162(m, b+544, b+320, 269464, 3102504)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto F
G:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ac+-1) {
		goto L
	}
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto m
	}
	goto b
H:
	k = base.I32_trunc_sat_f64_u(cg)
	goto I
l:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	Fn9162(m, b+544, b+80, 245448, 3102648)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto K
m:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	K = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto M
	}
	n = K
N:
	if n == 0 {
		o = K
		goto O
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aR
O:
	if o == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+3102792+o<<2&28)))
	if int32(uint32(u)>>16) != o {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aS
	N = u & 65535
	O = N << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	ck = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ck
o:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	cl = *(*float64)(unsafe.Add(a, uint32(h)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	Fn10157(m, b+544, b+160, 237056, 3102864)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	Fn9876(m, b+544, b+144, b+128, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
L:
	if ac == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	aQ = Fn10003(m, b+192)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto m
M:
	n = base.I32_trunc_sat_f64_u(cj)
	goto N
n:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	Fn9162(m, b+544, b+176, 245448, 3102792)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, aG, aH, C, D, aI, h, p, aJ, d, E int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, F, G, aT, aU, i, q, aV int32
	var e, H, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var c, a8, a9, ba, bb, bc, bd, be, bf, I, bg, bh, r, bi, bj, bk int64
	var J, bl, K, bm, bn, bo, bp, bq, L, br, bs, bt, bu, bv, bw, bx int64
	var by, N, O, P, Q, bz, s, t, R, S, T, bA, u, U, V, bB int64
	var bC, bD, j, W, bE, bF, bG, bH, bI, bJ, bK, bL, bM, X, Y, bN int64
	var bO, bP, bQ, bR, bS, Z, bT, bU, bV, bW, bX, bY, bZ, b0, aa, ab int64
	var ac, b1, v, ad, ae, af, ag, b2, w, x, ah, ai, aj, ak, b3, y int64
	var al, am, an, b4, z, ao, ap, b5, b6, aq, ar, A, B, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg int64
	var k, as, at, au, ch, ci, cj, av, aw, l, f, ck, ax, ay, cl, cm float64
	var az, aA, n, o, g float64
	_ = a2
	aB = m.G0
	b = aB - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+752)) < 131073 {
		goto h
	}
	Fn8678(m, b+752)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aE != 0 {
		goto w
	}
	Fn9120(m, b+736, 2)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a9
w:
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	Fn5476(m, b+560, b+464, b+448, b+432)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	k = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	Fn10157(m, b+560, b+416, 452960, 4031448)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bi
	if 1 < uint64(r+-1) {
		goto x
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+736))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l6)))
	bD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	j = bD
	ax = ck
	ay = base.F64_convert_i32_u(l1)
	F = aS
y:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ay
	G = F + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(G)+32)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	cl = *(*float64)(unsafe.Add(a, uint32(G)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cl
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	Fn10157(m, b+688, b+240, 6328, 4031664)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	Fn10157(m, b+560, b+224, 134096, 4031736)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	i = b + 512
	q = b + 208
	aV = m.G0
	e = aV - 48
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H == 6 {
		goto z
	}
	if H != 33 {
		goto A
	}
	bP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ
	Fn8721(m, e+32, e+16)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bS
	Fn8779(m, i, e)
	a = m.M
k:
	m.G0 = e + 48
	Z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(Z+-1) {
		goto B
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243456)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	au = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = au
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	ch = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	Fn10157(m, b+560, b+384, 6328, 4031520)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ci
	K = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	h = b + 544
	p = b + 368
	aJ = m.G0
	d = aJ - 48
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if E == 6 {
		goto C
	}
	if E != 33 {
		goto D
	}
	bn = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo
	Fn8721(m, d+32, d+16)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bq
	Fn8779(m, h, d)
	a = m.M
n:
	m.G0 = d + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(L+-1) {
		goto E
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto o
	}
p:
	Fn10017(m, 42, 243456)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if r == 0 {
		goto j
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	aH = Fn10003(m, b+400)
	a = m.M
	if aH == 0 {
		goto j
	}
	goto i
C:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(cj))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[73]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aM)>>4) & 1)
	goto n
D:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto n
o:
	Fn9120(m, b+640, 4)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	Fn10157(m, b+624, b+336, 376, 4031592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	Fn9306(m, b+560, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	P = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(P) {
		goto G
	}
	Q = P
H:
	s = Q
q:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	R = t + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	S = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(S) {
		goto J
	}
	T = S
K:
	u = T
r:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	U = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	Fn9895(m, b+704, b+288, b+272, b+256, 2, b+528)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = t
	ax = f
	ay = au
	F = C
	goto y
E:
	if L == 0 {
		goto p
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	aN = Fn10003(m, b+352)
	a = m.M
	if aN == 0 {
		goto p
	}
	goto o
b:
	s = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
F:
	if base.F64_ge(l, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	bz = Fn9997(m, l)
	a = m.M
	s = bz
	goto q
G:
	Q = 9221120237041090560
	goto H
c:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	bA = Fn9997(m, f)
	a = m.M
	u = bA
	goto r
J:
	T = 9221120237041090560
	goto K
z:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = *(*float64)(unsafe.Add(a, uint32(q)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(cm))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[73]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aY)>>4) & 1)
	goto k
A:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto k
l:
	Fn9120(m, b+592, 4)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	Fn10157(m, b+576, b+176, 376, 4031808)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	Fn9306(m, b+560, b+160, b+144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aa = I + -1
	if 3 < uint64(aa) {
		goto d
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	ab = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ab) {
		goto O
	}
	ac = ab
P:
	v = ac
s:
	a2 = base.B2i32(j&4294967167 == 67)
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	n = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto e
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	af = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(af) {
		goto R
	}
	ag = af
S:
	w = ag
t:
	if j&4294967167 == 67 {
		goto T
	}
	x = 7
U:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto V
	}
	aj = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aj) {
		goto W
	}
	ak = aj
X:
	y = ak
u:
	if j&4294967167 == 67 {
		goto Y
	}
	g = float64(0)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	al = x + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aa
	}
	am = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(am) {
		goto ab
	}
	an = am
ac:
	z = an
v:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	ao = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn9895(m, b+608, b+128, b+112, b+96, 4, b+480)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn10157(m, b+560, b+80, 451072, 4031880)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = B
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	Fn9870(m, b+672, b+64, b+48, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto ad
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	Fn10004(m, l0, b+16, b)
	a = m.M
ae:
	m.G0 = b + 2800
	return
B:
	if Z == 0 {
		goto m
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	aZ = Fn10003(m, b+192)
	a = m.M
	if aZ == 0 {
		goto m
	}
	goto l
d:
	v = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto s
N:
	if base.F64_ge(k, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	b1 = Fn9997(m, k)
	a = m.M
	v = b1
	goto s
O:
	ac = 9221120237041090560
	goto P
e:
	w = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
Q:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	b2 = Fn9997(m, n)
	a = m.M
	w = b2
	goto t
R:
	ag = 9221120237041090560
	goto S
T:
	x = j
	goto U
f:
	y = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
V:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	b3 = Fn9997(m, o)
	a = m.M
	y = b3
	goto u
W:
	ak = 9221120237041090560
	goto X
Y:
	g = ax
	goto Z
g:
	z = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) + -2251799813685248
	goto v
aa:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	b4 = Fn9997(m, g)
	a = m.M
	z = b4
	goto v
ab:
	an = 9221120237041090560
	goto ac
ad:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto ae
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai int32
	var aj, ak int32
	var c, al, am, an, ao, h, i, ap, aq, ar, as, j, k, at, au, l int64
	var av, aw, n, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, o, p, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, q, r int64
	var aV, aW, s, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, t, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, u, v, w, x, bu, bv, bw, bx, y, z int64
	var e, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, A, bK, bL int64
	var bM, bN, bO, B, C, D, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX float64
	_ = Y
	E = m.G0
	b = E - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+1056)) < 131073 {
		goto e
	}
	Fn8678(m, b+1056)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	Fn10157(m, b+1040, b+528, 139696, 4654176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	I = Fn10129(m, b+512, 608024, 4)
	a = m.M
	if I == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J == 0 {
		goto g
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn10004(m, l0, b+496, b+480)
	a = m.M
b:
	m.G0 = b + 3120
	return
a:
	return
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	Fn10157(m, b+3104, b+464, 139696, 4654248)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	L = Fn10129(m, b+448, 48096, 6)
	a = m.M
	if L == 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	Fn10157(m, b+1024, b+432, 607976, 4654320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto h
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto c
	}
h:
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	Fn10157(m, b+3104, b+416, 139696, 4654392)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = n
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ax
	if n&4294967167 != 67 {
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = az
j:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	Fn10157(m, b+992, b+384, 607976, 4654464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if aG&4294967167 != 67 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aI
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = p
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4693597710551351296
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4683493473569996800
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	Fn10143(m, b+960, 5, b+800)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	Fn10004(m, l0, b+352, b+336)
	a = m.M
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
c:
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	Fn10157(m, b+3104, b+320, 139696, 4654536)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	U = Fn10129(m, b+304, 135696, 8)
	a = m.M
	if U == 0 {
		goto d
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn10157(m, b+1008, b+288, 607976, 4654608)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if s == 0 {
		goto d
	}
	if s != 7 {
		goto n
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		goto d
	}
n:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	Fn10157(m, b+3104, b+272, 5712, 4654680)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a0
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = Fn10113(m, X+7339, l2)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	Fn6145(m, b+944, b+256, l2, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn10157(m, b+3104, b+192, 139696, 4654752)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a7
	if t&4294967167 != 67 {
		goto o
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a9
p:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn10157(m, b+976, b+160, 607976, 4654824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bg&4294967167 != 67 {
		goto q
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bi
r:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	g = 0
	ae = Fn10129(m, b+128, g, g)
	a = m.M
	if ae != 0 {
		goto s
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bp&4294967167 != 67 {
		goto t
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = br
u:
	u = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4693597847990304768
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
	Fn10143(m, b+3104, 3, b+720)
	a = m.M
	bX = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	x = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = bX
	if x&4294967167 != 67 {
		goto v
	}
w:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
x:
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4693597710551351296
	by = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4683494023325810688
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4693597779270828032
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	Fn10143(m, b+896, 7, b+592)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 0 {
		goto y
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
i:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	Fn9072(m, b+3104, b+400)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	Fn9072(m, b+3104, b+368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
m:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
d:
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	Fn10157(m, b+3104, b+48, 139696, 4654896)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = A
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	if A&4294967167 != 67 {
		goto z
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bM
A:
	B = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 4693597710551351296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
	Fn10143(m, b+976, 3, b+544)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak == 0 {
		goto B
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
o:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	Fn9072(m, b+3104, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	Fn9072(m, b+3104, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
v:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	Fn9072(m, b+704, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto x
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn9072(m, b+3104, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 0
	goto w
y:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto b
z:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	Fn9072(m, b+3104, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto A
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto b
}
func Fn7089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, A, c, e, aI, f, r, aJ, B, C, D, aK, E int32
	var g, aL, h, s, aM, F, G, H, aN, aO, aP, aQ, I, aR, aS, aT int32
	var J, i, aU, j, t, aV, K, L, N, aW, aX, aY, O, k, aZ, l int32
	var u, a0, P, Q, R, a1, a2, S, n, a3, o, v, a4, T, U, V int32
	var a5, a6, a7, a8, W, p, a9, q, w, ba, X, Y, Z, bb, bc, bd int32
	var be, aa, bf, bg, bh, bi int32
	var d, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ab, ac, bt, ad, bu int64
	var bv, ae, bw, bx, by, bz, bA, bB, x, af, bC, bD, bE, bF, ag, ah int64
	var ai, bG, bH, bI, bJ, bK, bL, aj, bM, ak, al, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, am, bV, an, ao, bW, bX, ap, bY, aq, bZ, b0, ar, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, as, at, cb, cc, au, cd, av int64
	var aw, ax, ay, ce, cf, cg, ch, az, aA, ci, cj, ck, cl, aB int64
	var cm, cn, co, cp, cq, y, cr, cs, z, aC, ct, cu, aD, aE, cv, cw float64
	var cx, cy, cz, cA, cB, cC float64
	aF = m.G0
	b = aF - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto m
	}
	e = A
n:
	if e == 0 {
		f = A
		goto o
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aI
o:
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[74])))
	if int32(uint32(r)>>16) != f {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + aJ
	C = r & 65535
	D = C << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	cn = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cn
p:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bo
	E = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto q
	}
	g = E
r:
	if g == 0 {
		h = E
		goto s
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aL
s:
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[75])))
	if int32(uint32(s)>>16) != h {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + aM
	G = s & 65535
	H = G << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	cp = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cp
t:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	Fn10157(m, b+640, b+448, 125312, 3229224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bt != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	cq = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_add(cq, float64(1))
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aQ != 195 {
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bw != 1 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ge(y, float64(0)) == 0 {
		goto c
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+672))
	I = c + base.I32_trunc_sat_f64_u(cr)
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(y, base.F64_convert_i32_s(aR)) == 0 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(y))+4)))
	x = 1
	z = base.F64_convert_i32_u(aS)
w:
	aC = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if af != 1 {
		goto x
	}
	if base.F64_eq(aC, float64(42)) != 0 {
		goto g
	}
b:
	aa = c + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	cC = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	Fn10157(m, b+608, b+112, 376, 3229800)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn8763(m, b+512, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = 4688304799014191104
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ce = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	Fn9218(m, b+608, b+80, b+64, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn9870(m, b+608, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
y:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 2736
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(cm)
	goto n
e:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	Fn9162(m, b+608, b+480, 45304, 3229080)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(co)
	goto r
f:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	Fn9162(m, b+608, b+464, 245536, 3229152)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto t
u:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	Fn9558(m, b+624, b+432, b+416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto v
c:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	Fn9869(m, b+608, b+400, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+608))
	x = bB
	z = cs
	goto w
g:
	if x != 1 {
		goto z
	}
	if base.F64_ne(z, float64(47)) != 0 {
		goto b
	}
A:
	J = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto B
	}
	i = J
C:
	if i == 0 {
		j = J
		goto D
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aU
D:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[76])))
	if int32(uint32(t)>>16) != j {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aV
	L = t & 65535
	N = L << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	cu = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cu
E:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	Fn10157(m, b+656, b+352, 263440, 3229368)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ai+-1) {
		goto F
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		goto b
	}
G:
	O = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto H
	}
	k = O
I:
	if k == 0 {
		l = O
		goto J
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aZ
J:
	if l == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[77])))
	if int32(uint32(u)>>16) != l {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + a0
	Q = u & 65535
	R = Q << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	cw = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cw
K:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	bM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bM
	if base.I32_wrap_i64(aj) == 0 {
		goto L
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn9166(m, b+608, b+304, 263440, b+288, 3229512, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bQ
	S = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto M
	}
	n = S
N:
	if n == 0 {
		o = S
		goto O
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a3
O:
	if o == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[78])))
	if int32(uint32(v)>>16) != o {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + a4
	U = v & 65535
	V = U << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	cy = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cy
P:
	am = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	bV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	if base.I32_wrap_i64(am) == 0 {
		goto Q
	}
	an = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	bW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn9303(m, b+608, b+256, b+240, 1558171334)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	if ap != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	cz = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(cz, float64(2))
S:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	Fn9166(m, b+608, b+192, 125312, b+176, 3229656, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	W = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto T
	}
	p = W
U:
	if p == 0 {
		q = W
		goto V
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a9
V:
	if q == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[79])))
	if int32(uint32(w)>>16) != q {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + ba
	Y = w & 65535
	Z = Y << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b8
	cB = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cB
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	Fn9881(m, b+608, b+144, b+128)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto y
x:
	if base.I32_wrap_i64(af) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aC) != 42 {
		goto b
	}
	goto g
z:
	if base.I32_wrap_i64(x) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(z) != 47 {
		goto b
	}
	goto A
B:
	i = base.I32_trunc_sat_f64_u(ct)
	goto C
h:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	Fn9162(m, b+608, b+368, 245536, 3229296)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto E
F:
	if ai == 0 {
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bH
	aY = Fn10003(m, b+336)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto G
H:
	k = base.I32_trunc_sat_f64_u(cv)
	goto I
i:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	Fn9162(m, b+608, b+320, 245536, 3229440)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto K
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	n = base.I32_trunc_sat_f64_u(cx)
	goto N
j:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	Fn9162(m, b+608, b+272, 245536, 3229584)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto P
R:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	ar = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	Fn9558(m, b+544, b+224, b+208)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto S
T:
	p = base.I32_trunc_sat_f64_u(cA)
	goto U
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ca
	Fn9162(m, b+608, b+160, 264528, 3229728)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, e, f, d, r, s, aw, ax, t, g, u, v, ay int32
	var az, aA, w, aB, aC, aD, aE, aF, aG, x, y, n, o, aH, z, A int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var c, B, C, D, aS, aT, aU, aV, aW, E, aX, p, F, h, G, H int64
	var aY, I, J, aZ, a0, a1, a2, a3, a4, K, a5, a6, L, a7, a8, N int64
	var O, P, Q, a9, ba, bb, bc, bd, be, R, S, T, U, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, V, br, bs, W, i, X, Y int64
	var bt, bu, bv, Z, bw, bx, by, bz, bA, aa, j, ab, ac, bB, ad, ae int64
	var af, bC, ag, k, ah, ai, bD, bE, bF, aj, bG, bH, bI, ak, al, am int64
	var bJ, an, l, ao, ap, bK int64
	var bL, bM, bN, aq, bO, bP, ar, as, bQ, bR, q, bS, bT, bU, bV float64
	at = m.G0
	b = at - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+1168)) < 131073 {
		goto b
	}
	Fn8678(m, b+1168)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = Fn10114(m, l1, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(r)
	s = f + r
	B = int64(*(*uint8)(unsafe.Add(a, uint32(s)+272)))
	bL = *(*float64)(unsafe.Add(a, uint32(s)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	C = 4688559061078114304
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aS
	Fn9870(m, b+1120, b+704, b+688, b+672)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	Fn9878(m, b+960, b+656, b+640)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	E = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bM
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	Fn9120(m, b+1152, t)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	p = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	bN = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bN
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if g == 0 {
		goto k
	}
	aq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	if g != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(u)
	v = f + u
	F = int64(*(*uint8)(unsafe.Add(a, uint32(v)+272)))
	bO = *(*float64)(unsafe.Add(a, uint32(v)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	G = 4688558786200207360
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	Fn9870(m, b+960, b+432, b+416, b+400)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = J
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	Fn9878(m, b+1104, b+384, b+368)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	Fn9881(m, b+1088, b+352, b+336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bP
	K = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(K)
	w = 4858
	if 2 < uint32(base.I32_wrap_i64(K)) {
		y = w
		goto d
	}
	n = w
e:
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	aH = Fn10113(m, o+n, e)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(z)
	A = f + z
	W = int64(*(*uint8)(unsafe.Add(a, uint32(A)+272)))
	bR = *(*float64)(unsafe.Add(a, uint32(A)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	X = 4688558786200207360
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Fn9870(m, b+960, b+320, b+304, b+288)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bv
	aJ = Fn10113(m, o+4863, e)
	a = m.M
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aJ)
	bw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn9292(m, b+1072, b+272, b+256, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = q
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j
	ab = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	Fn9870(m, b+960, b+224, b+208, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bS
	ad = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	bC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	Fn8774(m, b+960, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_eq(bT, float64(0)) != 0 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = q
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	ah = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	Fn9870(m, b+1040, b+112, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	bU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bU
	ak = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	Fn8774(m, b+1024, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_eq(bV, float64(0)) != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = q
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = an
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	ao = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	Fn9870(m, b+960, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	m.G0 = b + 3216
	return
a:
	return
d:
	Fn10056(m, e)
	a = m.M
	n = y
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aq
	if g != 6 {
		goto n
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	Fn8778(m, b+912, b+560)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(L+-1) {
		goto o
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+912))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto g
	}
h:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	Fn9881(m, b+960, b+464, b+448)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bo
p:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bq
q:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bQ
	V = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(V)
	x = 4860
	if uint32(base.I32_wrap_i64(V)) < 3 {
		n = x
		goto e
	}
	y = x
	goto d
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	Fn10157(m, b+1056, b+624, 96720, 6254520)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bi
	Fn9870(m, b+1136, b+608, b+592, b+576)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto q
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	Fn10157(m, b+1088, b+528, 96720, 4478496)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bc
	Fn9870(m, b+960, b+512, b+496, b+480)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = be
	goto p
o:
	if L == 0 {
		goto h
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	aB = Fn10003(m, b+544)
	a = m.M
	if aB == 0 {
		goto h
	}
	goto g
l:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bF
	aO = Fn10113(m, o+4864, 0)
	a = m.M
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aO)
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9166(m, b+1040, b+144, 123752, b+128, 2331024, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
	goto f
}
