package p222

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p221"
	"unsafe"
)

func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, q, d, h, Z, i, o, aa, r, s, t, ab, ac int32
	var ad, u, j, ae, k, p, af, v, w, x, ag, ah, ai, aj, ak, al int32
	var am, an, y, e, ao, z, ap, aq, ar, as, A, f, at, B, au, av int32
	var aw, l, n, C, ax, ay, az, D, g, aA, E, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK int32
	var c, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, F, G, a5, a6, H, I, a7, a8, J, K, a9 int64
	var ba, bb, bc, bd, be, L, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, N, bu, bv, bw, bx, by, O, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, P, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, Q, R, b1, b2, S, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, T int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw float64
	var U, V float64
	W = m.G0
	b = W - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto g
	}
	h = q
h:
	if h == 0 {
		i = q
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = Z
i:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	r = d + aa
	s = o & 65535
	t = s << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	ci = *(*float64)(unsafe.Add(a, uint32(r+t+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ci
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	Fn10157(m, b+848, b+592, 183536, 6108432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	Fn9900(m, b+880, b+576, b+560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto k
	}
	j = u
l:
	if j == 0 {
		k = u
		goto m
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ae
m:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	v = d + af
	w = p & 65535
	x = w << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aY
	ck = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ck
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	Fn10157(m, b+704, b+528, 183536, 6108576)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	Fn9900(m, b+832, b+512, b+496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if H == 0 {
		goto b
	}
	if H != 7 {
		goto o
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		goto b
	}
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if I == 0 {
		goto b
	}
	if I != 7 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto b
	}
p:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	Fn10157(m, b+864, b+480, 894152, 6108648)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ak != 72 {
		goto q
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	al = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cn))+12))
	if al == 0 {
		goto r
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	Fn10157(m, b+784, b+352, 111680, 6108720)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn10157(m, b+752, b+336, 183536, 6108792)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	y = 3
	Fn9120(m, b+736, y)
	a = m.M
	cp = *(*float64)(unsafe.Add(a, uint32(b)+736))
	e = d + base.I32_trunc_sat_f64_u(cp)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cq
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(be)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4692395119708471296
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if z != 0 {
		goto s
	}
	ap = Fn10115(m, 894456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ap)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	Fn9394(m, b+704, b+320, 2612256, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
t:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	Fn9870(m, b+816, b+288, b+272, b+256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
v:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	Fn10157(m, b+704, b+144, 129680, 6109008)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn10157(m, b+704, b+128, 183536, 6109080)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9886(m, b+624, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(S+-1) {
		goto w
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2944
	return
a:
	return
g:
	h = base.I32_trunc_sat_f64_u(ch)
	goto h
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	Fn9162(m, b+704, b+608, 427392, 6108360)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
k:
	j = base.I32_trunc_sat_f64_u(cj)
	goto l
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn9162(m, b+704, b+544, 427392, 6108504)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	Fn10157(m, b+736, b+464, 111680, 6323640)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	Fn10157(m, b+704, b+448, 183536, 6323712)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	D = 3
	Fn9120(m, b+720, D)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = d + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bG)
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4692395119708471296
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if E != 0 {
		goto x
	}
	aB = Fn10115(m, 910968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aB)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	Fn9394(m, b+704, b+432, 6108936, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
y:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	Fn9870(m, b+704, b+400, b+384, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	goto v
r:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn10157(m, b+784, b+240, 183536, 6108864)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	A = 3
	Fn9120(m, b+768, A)
	a = m.M
	cs = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = d + base.I32_trunc_sat_f64_u(cs)
	ct = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ct
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bt)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4692395119708471296
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if B != 0 {
		goto z
	}
	au = Fn10115(m, 894496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(au)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	Fn9394(m, b+704, b+224, 2612328, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
A:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	l = Fn10049(m, aw, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	Fn10109(m, l, C, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	Fn9301(m, b+816, b+176, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto t
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto A
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto y
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn10157(m, b+704, b+64, 129680, 6109152)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn10157(m, b+800, b+48, 183536, 6109224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn9901(m, b+704, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	if S == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	aH = Fn10003(m, b+80)
	a = m.M
	if aH != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, d int32
	var ah, ai, aj, ak, e, al, am, an, ao, ap, f, aq, ar, as, at, au int32
	var av, aw int32
	var c, ax, ay, az, aA, aB, aC, aD, o, aE, p, q, aF, aG, r, aH int64
	var aI, s, aJ, aK, t, u, n, aL, aM, aN, aO, aP, v, aQ, aR, aS int64
	var w, g, x, y, aT, h, aU, aV, aW, aX, aY, z, i, A, B, aZ int64
	var j, a0, a1, a2, a3, a4, a5, C, a6, a7, a8, D, k, E, F, a9 int64
	var l, ba, bb, bc, bd, be, bf, bg, bh, G, bi, bj, bk, bl, bm, bn int64
	var bo, bp, H int64
	var I, J, bq, K, L, N, O, br, bs, bt, bu, P, Q, bv, bw, R float64
	var S float64
	T = m.G0
	b = T - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+912)) < 131073 {
		goto e
	}
	Fn8678(m, b+912)
	a = m.M
	V = m.ExcPending
	if V != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	Fn10157(m, b+896, b+576, 317072, 4042536)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	Fn9881(m, b+752, b+560, b+544)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aD
	o = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l2))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	Fn10157(m, b+752, b+528, 103912, 4042608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	Fn9881(m, b+736, b+512, b+496)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(r+-1) {
		goto n
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+736))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto f
	}
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
c:
	m.G0 = b + 2960
	return
a:
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto g
	}
	if s != 7 {
		goto o
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto g
	}
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	Fn10157(m, b+864, b+464, 214592, 4042680)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	Fn10157(m, b+752, b+448, 135208, 4042752)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aL
	if 1 < uint64(n+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+864))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto h
	}
i:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	Fn10157(m, b+848, b+192, 135192, 4042896)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(C+-1) {
		goto q
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto j
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn10157(m, b+832, b+64, 214592, 4042968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	Fn10157(m, b+816, b+48, 127960, 4043040)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(G+-1) {
		goto r
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+816))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto b
	}
l:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	Fn10157(m, b+800, b+16, 214592, 4043112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	Fn10157(m, b+784, b, 127960, 4043184)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto c
n:
	if r == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aa = Fn10003(m, b+480)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto f
d:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ak + l1
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	bt = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bt
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	bu = *(*float64)(unsafe.Add(a, uint32(e)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bu
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	A = 4676873863814971392
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	Fn9870(m, b+768, b+288, b+272, b+256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	Fn9870(m, l0, b+240, b+224, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
g:
	Fn10017(m, 42, 96968)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	Fn10157(m, b+848, b+416, 135192, 4042824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(v+-1) {
		goto s
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+848))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto m
	}
	goto d
p:
	if n == 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	ad = Fn10003(m, b+432)
	a = m.M
	if ad == 0 {
		goto i
	}
	goto h
m:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ag + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	br = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = br
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	bs = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bs
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	x = 4690080510293049344
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	Fn9870(m, b+768, b+384, b+368, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	Fn9870(m, l0, b+336, b+320, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
s:
	if v == 0 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	af = Fn10003(m, b+400)
	a = m.M
	if af == 0 {
		goto d
	}
	goto m
j:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	f = ap + l1
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a8
	bv = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bv
	D = int64(*(*uint8)(unsafe.Add(a, uint32(f)+240)))
	bw = *(*float64)(unsafe.Add(a, uint32(f)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	E = 4691170813510942720
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn9870(m, b+768, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
q:
	if C == 0 {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	ao = Fn10003(m, b+176)
	a = m.M
	if ao == 0 {
		goto k
	}
	goto j
r:
	if G == 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	au = Fn10003(m, b+32)
	a = m.M
	if au == 0 {
		goto b
	}
	goto l
	goto l
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aL, b, aM, aN, J, c, e, aO, f, x, aP, K, L, N, aQ, O int32
	var g, aR, h, y, aS, P, Q, R, aT, aU, aV, aW, S, i, aX, j int32
	var z, aY, T, U, V, aZ, W, k, a0, l, A, a1, X, Y, Z, a2 int32
	var a3, a4, a5, a6, aa, n, a7, o, B, a8, ab, ac, ad, a9, ba, ae int32
	var p, bb, q, C, bc, af, ag, ah, bd, be, ai, r, bf, s, D, bg int32
	var aj, ak, al, bh, bi, am, t, bj, u, E, bk, an, ao, ap, bl, bm int32
	var aq, v, bn, w, F, bo, ar, as, at, bp, bq, br, bs, bt, bu int32
	var d, bv, bw, bx, by, au, av, bz, bA, bB, bC, aw, ax, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, ay, az, bL, bM, bN, bO, aA, aB, aC, aD, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aE, aF, b1, b2, b3 int64
	var b4, b5, b6, aG, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aH int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, G, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, H, I, cC, cD, cE, cF, aI int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV float64
	var aJ, aK, cW, cX float64
	aL = m.G0
	b = aL - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv == 7 {
		goto o
	}
	e = J
p:
	if e == 0 {
		f = J
		goto q
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aO
q:
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != f {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	K = c + aP
	L = x & 65535
	N = L << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	cH = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cH
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	O = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto s
	}
	g = O
t:
	if g == 0 {
		h = O
		goto u
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aR
u:
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(y)>>16) != h {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	P = c + aS
	Q = y & 65535
	R = Q << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	cJ = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cJ
v:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	Fn10157(m, b+464, b+368, 125312, 3025320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aV == 0 {
		goto w
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	Fn9166(m, b+448, b+352, 128040, b+336, 3025392, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH == 7 {
		goto x
	}
	i = S
y:
	if i == 0 {
		j = S
		goto z
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aX
z:
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(z)>>16) != j {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	T = c + aY
	U = z & 65535
	V = U << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bI
	cL = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cL
A:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	W = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto B
	}
	k = W
C:
	if k == 0 {
		l = W
		goto D
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a0
D:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(A)>>16) != l {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	X = c + a1
	Y = A & 65535
	Z = Y << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bM
	cN = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cN
E:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn10157(m, b+416, b+288, 263688, 3025608)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	bP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bQ
	Fn9881(m, b+416, b+272, b+256)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if a5 == 0 {
		goto F
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	Fn9166(m, b+416, b+240, 262960, b+224, 3025680, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto G
	}
	n = aa
H:
	if n == 0 {
		o = aa
		goto I
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a7
I:
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[12])))
	if int32(uint32(B)>>16) != o {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ab = c + a8
	ac = B & 65535
	ad = ac << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	cP = *(*float64)(unsafe.Add(a, uint32(ab+ad+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cP
J:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	Fn10157(m, b+496, b+192, 97528, 3025824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	ae = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 7 {
		goto K
	}
	p = ae
L:
	if p == 0 {
		q = ae
		goto M
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bb
M:
	if q == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[13])))
	if int32(uint32(C)>>16) != q {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	af = c + bc
	ag = C & 65535
	ah = ag << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b4
	cR = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cR
N:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	if base.I32_wrap_i64(aG) == 0 {
		goto O
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	Fn9166(m, b+416, b+160, 97528, b+144, 3025968, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	ai = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto P
	}
	r = ai
Q:
	if r == 0 {
		s = ai
		goto R
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bf
R:
	if s == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[14])))
	if int32(uint32(D)>>16) != s {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aj = c + bg
	ak = D & 65535
	al = ak << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cT = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cT
S:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	ci = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	if base.I32_wrap_i64(aH) == 0 {
		goto T
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	Fn9166(m, b+416, b+112, 3152, b+96, 3026112, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	am = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cp == 7 {
		goto U
	}
	t = am
V:
	if t == 0 {
		u = am
		goto W
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bj
W:
	if u == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[15])))
	if int32(uint32(E)>>16) != u {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	an = c + bk
	ao = E & 65535
	ap = ao << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cV = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cV
X:
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	ct = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ct
	if 1 < uint64(G+-1) {
		goto Y
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto b
	}
l:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	m.G0 = b + 2576
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(cG)
	goto p
d:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	Fn9162(m, b+416, b+400, 245536, 3025176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
s:
	g = base.I32_trunc_sat_f64_u(cI)
	goto t
e:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	Fn9162(m, b+416, b+384, 245536, 3025248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto v
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	i = base.I32_trunc_sat_f64_u(cK)
	goto y
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	Fn9162(m, b+416, b+320, 245536, 3025464)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto A
B:
	k = base.I32_trunc_sat_f64_u(cM)
	goto C
g:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bO
	Fn9162(m, b+416, b+304, 245536, 3025536)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto E
G:
	n = base.I32_trunc_sat_f64_u(cO)
	goto H
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	Fn9162(m, b+416, b+208, 245536, 3025752)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto J
K:
	p = base.I32_trunc_sat_f64_u(cQ)
	goto L
i:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	Fn9162(m, b+416, b+176, 245536, 3025896)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto N
P:
	r = base.I32_trunc_sat_f64_u(cS)
	goto Q
j:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	Fn9162(m, b+416, b+128, 245536, 3026040)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto S
U:
	t = base.I32_trunc_sat_f64_u(cU)
	goto V
k:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	Fn9162(m, b+416, b+80, 264104, 3026184)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto X
b:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cx
	aq = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l1)))
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cy == 7 {
		goto Z
	}
	v = aq
aa:
	if v == 0 {
		w = aq
		goto ab
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bn
ab:
	if w == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[16])))
	if int32(uint32(F)>>16) != w {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ar = c + bo
	as = F & 65535
	at = as << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	cX = *(*float64)(unsafe.Add(a, uint32(ar+at+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cX
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn9870(m, b+416, b+32, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto l
Y:
	if G == 0 {
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	bm = Fn10003(m, b+64)
	a = m.M
	if bm != 0 {
		goto l
	}
	goto b
Z:
	v = base.I32_trunc_sat_f64_u(cW)
	goto aa
m:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	Fn9162(m, b+416, b+48, 246192, 3026256)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, v, d, e, ao, f, n, ap, w, x, y, aq, ar int32
	var z, g, as, h, o, at, A, B, C, au, av, aw, ax, D, p, ay int32
	var az, E, i, aA, j, q, aB, F, G, H, aC, aD, aE, I, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, r, aO, aP, aQ, J, k, aR, l, s int32
	var aS, K, L, N, aT, O, aU, aV int32
	var c, aW, aX, aY, aZ, a0, a1, P, Q, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, t, u, bc, bd, be, bf, R, bg, bh, S, T, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, U, V, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, W, X, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, Y, Z, bN, bO, aa, ab, bP, bQ, ac, bR, bS, bT, bU, bV, bW int64
	var ad, ae, bX, bY, af, ag, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var ah, b9, ca, cb, cc, cd, ce, cf, cg, ch, ai int64
	var ci, cj, ck, cl, cm, aj, ak, cn, co, cp, cq, cr, cs, ct, cu, cv float64
	al = m.G0
	b = al - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+832)) < 131073 {
		goto d
	}
	Fn8678(m, b+832)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	c = 0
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
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aX
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto m
	}
	e = v
n:
	if e == 0 {
		f = v
		goto o
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ao
o:
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(n)>>16) != f {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	w = d + ap
	x = n & 65535
	y = x << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	cj = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cj
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	Fn9870(m, b+800, b+576, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	z = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto q
	}
	g = z
r:
	if g == 0 {
		h = z
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = as
s:
	if h == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(o)>>16) != h {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	A = d + at
	B = o & 65535
	C = B << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a9
	cl = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cl
t:
	t = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	Fn9870(m, b+736, b+512, b+496, b+480)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(b)+744)))
	if R != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	cm = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aw = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cm))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aw)
v:
	aj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	S = *(*int64)(unsafe.Add(a, uint32(b)+808))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+800))
	T = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if T != 1 {
		goto w
	}
	if S != 1 {
		goto b
	}
	if base.F64_ne(aj, ak) != 0 {
		goto b
	}
c:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	Fn10157(m, b+624, b+240, 139696, 3344568)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	aJ = Fn10129(m, b+224, 3128, 3)
	a = m.M
	if aJ == 0 {
		goto g
	}
	if R != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	cq = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cq))))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aK)
	r = b + 768
h:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	cr = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(cr, float64(-1))
y:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	Fn9878(m, b+816, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if ad == 0 {
		goto z
	}
	if ad != 7 {
		goto i
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cs) != 0 {
		goto i
	}
z:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	aQ = Fn10129(m, b+96, 104008, 11)
	a = m.M
	if aQ == 0 {
		goto g
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
	J = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto B
	}
	k = J
C:
	if k == 0 {
		l = J
		goto D
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aR
D:
	if l == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(s)>>16) != l {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + aS
	L = s & 65535
	N = L << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b4
	cu = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cu
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	O = d + l1
	cv = *(*float64)(unsafe.Add(a, uint32(O)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cv
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(O)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	Fn10157(m, b+672, b+64, 234184, 3344784)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn9876(m, b+624, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2880
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(ci)
	goto n
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	Fn9162(m, b+624, b+592, 292192, 3344136)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(ck)
	goto r
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	Fn9162(m, b+624, b+528, 244632, 3344208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto t
u:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	Fn9872(m, b+784, b+464)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto v
b:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	E = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto E
	}
	i = E
F:
	if i == 0 {
		j = E
		goto G
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aA
G:
	if j == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(q)>>16) != j {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	F = d + aB
	G = q & 65535
	H = G << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	co = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = co
H:
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn10157(m, b+704, b+368, 139696, 3344352)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	aE = Fn10129(m, b+352, 3120, 3)
	a = m.M
	I = d + l1
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(I)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	cp = *(*float64)(unsafe.Add(a, uint32(I)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cp
	if aE == 0 {
		goto I
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	Fn10157(m, b+640, b+336, 234136, 3344424)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
J:
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	Fn9876(m, b+624, b+304, b+288, b+272, b+256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
w:
	D = base.I32_wrap_i64(S)
	p = base.I32_wrap_i64(T)
	if p&-129 != 67 {
		goto K
	}
	if D&-129 == 67 {
		goto L
	}
K:
	if p != D {
		goto b
	}
	if p != 4 {
		goto M
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	ay = Fn10146(m, b+448, b+432)
	a = m.M
	if ay != 0 {
		goto b
	}
	goto c
L:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	az = Fn10130(m, b+416, b+400)
	a = m.M
	if az != 0 {
		goto c
	}
	goto b
M:
	if base.I32_trunc_sat_f64_u(aj) != base.I32_trunc_sat_f64_u(ak) {
		goto b
	}
	goto c
E:
	i = base.I32_trunc_sat_f64_u(cn)
	goto F
l:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	Fn9162(m, b+624, b+384, 245448, 3344280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto H
I:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	Fn10157(m, b+640, b+320, 234160, 3344496)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto J
x:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	Fn9872(m, b+768, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if base.I32_wrap_i64(aa) != 4 {
		goto N
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn9070(m, b+752, 1, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
N:
	if aa == 1 {
		r = b + 768
		goto h
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	Fn9067(m, b+624, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = b + 624
	goto h
i:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	Fn10157(m, b+624, b+112, 97528, 3344640)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	goto A
B:
	k = base.I32_trunc_sat_f64_u(ct)
	goto C
j:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	Fn9162(m, b+624, b+80, 245448, 3344712)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, q, d, h, Z, i, o, aa, r, s, t, ab, ac int32
	var ad, u, j, ae, k, p, af, v, w, x, ag, ah, ai, aj, ak, al int32
	var am, an, y, e, ao, z, ap, aq, ar, as, A, f, at, B, au, av int32
	var aw, l, n, C, ax, ay, az, D, g, aA, E, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK int32
	var c, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, F, G, a5, a6, H, I, a7, a8, J, K, a9 int64
	var ba, bb, bc, bd, be, L, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, N, bu, bv, bw, bx, by, O, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, P, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, Q, R, b1, b2, S, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, T int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw float64
	var U, V float64
	W = m.G0
	b = W - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto g
	}
	h = q
h:
	if h == 0 {
		i = q
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = Z
i:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	r = d + aa
	s = o & 65535
	t = s << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	ci = *(*float64)(unsafe.Add(a, uint32(r+t+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ci
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	Fn10157(m, b+848, b+592, 183536, 6109368)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	Fn9900(m, b+880, b+576, b+560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto k
	}
	j = u
l:
	if j == 0 {
		k = u
		goto m
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ae
m:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[22])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	v = d + af
	w = p & 65535
	x = w << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aY
	ck = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ck
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	Fn10157(m, b+704, b+528, 183536, 6109512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	Fn9900(m, b+832, b+512, b+496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if H == 0 {
		goto b
	}
	if H != 7 {
		goto o
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		goto b
	}
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if I == 0 {
		goto b
	}
	if I != 7 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto b
	}
p:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	Fn10157(m, b+864, b+480, 894152, 6109584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ak != 72 {
		goto q
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	al = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cn))+12))
	if al == 0 {
		goto r
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	Fn10157(m, b+784, b+352, 111680, 6109656)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn10157(m, b+752, b+336, 183536, 6109728)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	y = 3
	Fn9120(m, b+736, y)
	a = m.M
	cp = *(*float64)(unsafe.Add(a, uint32(b)+736))
	e = d + base.I32_trunc_sat_f64_u(cp)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cq
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(be)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693921654164684800
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if z != 0 {
		goto s
	}
	ap = Fn10115(m, 894536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ap)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	Fn9394(m, b+704, b+320, 2612400, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
t:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	Fn9870(m, b+816, b+288, b+272, b+256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
v:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	Fn10157(m, b+704, b+144, 894136, 6109944)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn10157(m, b+704, b+128, 183536, 6110016)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9886(m, b+624, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(S+-1) {
		goto w
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2944
	return
a:
	return
g:
	h = base.I32_trunc_sat_f64_u(ch)
	goto h
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	Fn9162(m, b+704, b+608, 427392, 6109296)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
k:
	j = base.I32_trunc_sat_f64_u(cj)
	goto l
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn9162(m, b+704, b+544, 427392, 6109440)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	Fn10157(m, b+736, b+464, 111680, 6323784)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	Fn10157(m, b+704, b+448, 183536, 6323856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	D = 3
	Fn9120(m, b+720, D)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = d + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bG)
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693921654164684800
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if E != 0 {
		goto x
	}
	aB = Fn10115(m, 911008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aB)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	Fn9394(m, b+704, b+432, 6109872, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
y:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	Fn9870(m, b+704, b+400, b+384, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	goto v
r:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn10157(m, b+784, b+240, 183536, 6109800)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	A = 3
	Fn9120(m, b+768, A)
	a = m.M
	cs = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = d + base.I32_trunc_sat_f64_u(cs)
	ct = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ct
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bt)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4693921654164684800
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if B != 0 {
		goto z
	}
	au = Fn10115(m, 894576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(au)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	Fn9394(m, b+704, b+224, 2612472, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
A:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	l = Fn10049(m, aw, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	Fn10109(m, l, C, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	Fn9301(m, b+816, b+176, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto t
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto A
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto y
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn10157(m, b+704, b+64, 894136, 6110088)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn10157(m, b+800, b+48, 183536, 6110160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn9901(m, b+704, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	if S == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	aH = Fn10003(m, b+80)
	a = m.M
	if aH != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, q, d, h, Z, i, o, aa, r, s, t, ab, ac int32
	var ad, u, j, ae, k, p, af, v, w, x, ag, ah, ai, aj, ak, al int32
	var am, an, y, e, ao, z, ap, aq, ar, as, A, f, at, B, au, av int32
	var aw, l, n, C, ax, ay, az, D, g, aA, E, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK int32
	var c, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, F, G, a5, a6, H, I, a7, a8, J, K, a9 int64
	var ba, bb, bc, bd, be, L, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, N, bu, bv, bw, bx, by, O, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, P, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, Q, R, b1, b2, S, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, T int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw float64
	var U, V float64
	W = m.G0
	b = W - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto g
	}
	h = q
h:
	if h == 0 {
		i = q
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = Z
i:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	r = d + aa
	s = o & 65535
	t = s << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	ci = *(*float64)(unsafe.Add(a, uint32(r+t+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ci
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	Fn10157(m, b+848, b+592, 183536, 6107496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	Fn9900(m, b+880, b+576, b+560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto k
	}
	j = u
l:
	if j == 0 {
		k = u
		goto m
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ae
m:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	v = d + af
	w = p & 65535
	x = w << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aY
	ck = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ck
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	Fn10157(m, b+704, b+528, 183536, 6107640)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	Fn9900(m, b+832, b+512, b+496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if H == 0 {
		goto b
	}
	if H != 7 {
		goto o
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		goto b
	}
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if I == 0 {
		goto b
	}
	if I != 7 {
		goto p
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto b
	}
p:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	Fn10157(m, b+864, b+480, 894152, 6107712)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ak != 72 {
		goto q
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	al = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cn))+12))
	if al == 0 {
		goto r
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	Fn10157(m, b+784, b+352, 111680, 6107784)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn10157(m, b+752, b+336, 183536, 6107856)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	y = 3
	Fn9120(m, b+736, y)
	a = m.M
	cp = *(*float64)(unsafe.Add(a, uint32(b)+736))
	e = d + base.I32_trunc_sat_f64_u(cp)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cq
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(be)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693811153246093312
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if z != 0 {
		goto s
	}
	ap = Fn10115(m, 894376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ap)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	Fn9394(m, b+704, b+320, 2612112, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
t:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	Fn9870(m, b+816, b+288, b+272, b+256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
v:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	Fn10157(m, b+704, b+144, 624480, 6108072)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn10157(m, b+704, b+128, 183536, 6108144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9886(m, b+624, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(S+-1) {
		goto w
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2944
	return
a:
	return
g:
	h = base.I32_trunc_sat_f64_u(ch)
	goto h
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	Fn9162(m, b+704, b+608, 427392, 6107424)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
k:
	j = base.I32_trunc_sat_f64_u(cj)
	goto l
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn9162(m, b+704, b+544, 427392, 6107568)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	Fn10157(m, b+736, b+464, 111680, 6323496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	Fn10157(m, b+704, b+448, 183536, 6323568)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	D = 3
	Fn9120(m, b+720, D)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = d + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bG)
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cu
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693811153246093312
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if E != 0 {
		goto x
	}
	aB = Fn10115(m, 910928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aB)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	Fn9394(m, b+704, b+432, 6108000, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
y:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	Fn9870(m, b+704, b+400, b+384, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	goto v
r:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn10157(m, b+784, b+240, 183536, 6107928)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	A = 3
	Fn9120(m, b+768, A)
	a = m.M
	cs = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = d + base.I32_trunc_sat_f64_u(cs)
	ct = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ct
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bt)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4693811153246093312
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if B != 0 {
		goto z
	}
	au = Fn10115(m, 894416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(au)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	Fn9394(m, b+704, b+224, 2612184, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
A:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	l = Fn10049(m, aw, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	Fn10109(m, l, C, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	Fn9301(m, b+816, b+176, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto t
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto A
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto y
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn10157(m, b+704, b+64, 624480, 6108216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn10157(m, b+800, b+48, 183536, 6108288)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn9901(m, b+704, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	if S == 0 {
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	aH = Fn10003(m, b+80)
	a = m.M
	if aH != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3988(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn10157(m, b+848, b+544, 3152, 5554320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	Fn10157(m, b+816, b+528, 722640, 5554392)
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
	Fn9913(m, b+624, b+512, b+496)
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
	Fn10157(m, b+2912, b+464, 710344, 5554464)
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
	Fn10157(m, b+800, b+288, 111680, 5554536)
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
	Fn10157(m, b+2912, b+272, 722640, 5554608)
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
	Fn10157(m, b+2912, b+256, 3152, 5554680)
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
	Fn10157(m, b+720, b+240, 721672, 5554752)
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
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694454230109388800
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bW
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bX
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = bY
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if r != 0 {
		goto l
	}
	aq = Fn10115(m, 750688)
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
	Fn9394(m, b+2912, b+208, 2495040, b+192)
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
	Fn10157(m, b+704, b+448, 111680, 6298800)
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
	Fn10157(m, b+2912, b+432, 722640, 6298872)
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
	Fn10157(m, b+2912, b+416, 3152, 6298944)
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
	Fn10157(m, b+656, b+400, 721672, 6299016)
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
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694454230109388800
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = b8
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = b9
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = cb
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	if x != 0 {
		goto o
	}
	aO = Fn10115(m, 907224)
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
	Fn9394(m, b+2912, b+368, 5555040, b+352)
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
	Fn10157(m, b+784, b+128, 722640, 5554824)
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
	Fn10157(m, b+768, b+112, 3152, 5554896)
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
	Fn10157(m, b+2912, b+96, 721672, 5554968)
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
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4694454230109388800
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = b2
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = b5
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = b4
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	if t != 0 {
		goto r
	}
	aB = Fn10115(m, 750760)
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
	Fn9394(m, b+2912, b+64, 2495112, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
s:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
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
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, ar, c, e, as, at, au, av, f, aw, g, q, ax int32
	var z, A, B, ay, az, aA, aB, aC, aD, aE, aF, C, h, aG, i, r int32
	var aH, D, E, F, aI, aJ, aK, aL, aM, G, j, aN, k, s, aO, H int32
	var I, J, aP, aQ, K, aR, aS, L, l, aT, n, t, aU, N, O, P int32
	var aV, aW, aX, Q, o, aY, p, u, aZ, R, S, T, a0, U, a1, V int32
	var a2, a3 int32
	var d, W, a4, a5, a6, X, Y, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, v, w, bn, bo, bp, bq, br, bs, Z int64
	var bt, bu, bv, bw, bx, aa, by, bz, ab, bA, bB, bC, bD, x, y, bE int64
	var bF, bG, bH, ac, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, ad, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, ae, af, cb, cc, cd, ce, ag, cf, cg, ch, ci, cj, ck, cl int64
	var ah, ai, cm, cn, co, cp, cq, cr, cs, ct, cu, aj int64
	var cv, cw, cx, cy, cz, cA, cB, ak, al, cC, cD, cE, cF, cG, am, an float64
	var cH, cI, cJ float64
	ao = m.G0
	b = ao - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+928)) < 131073 {
		goto d
	}
	Fn8678(m, b+928)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	ar = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	Fn10157(m, b+880, b+640, 376, 3205968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	Fn8763(m, b+720, b+624)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	Y = 4688563184246718464
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	Fn9218(m, b+864, b+608, b+592, b+576)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bg
	Fn9870(m, b+2976, b+560, b+544, b+528)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bi
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto m
	}
	f = 0
n:
	if f == 0 {
		g = ar
		goto o
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aw
o:
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(q)>>16) != g {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + ax
	A = q & 65535
	B = A << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bk
	cx = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cx
p:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	Fn9870(m, b+848, b+496, b+480, b+464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aA != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cy))))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aB)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 0
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Z
	bt = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bt != Z {
		goto s
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_gt(cz, float64(0)) != 0 {
		goto f
	}
b:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 2992
	return
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(cw)
	goto n
e:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	Fn9162(m, b+2976, b+512, 244632, 3206040)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto p
q:
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bs
	Fn9872(m, b+912, b+448)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
f:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	Fn9878(m, b+832, b+400, b+384)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto t
	}
	h = C
u:
	if h == 0 {
		i = C
		goto v
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aG
v:
	if i == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(r)>>16) != i {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + aH
	E = r & 65535
	F = E << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bB
	cB = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cB
w:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	Fn9870(m, b+672, b+352, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ac+-1) {
		goto x
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+672))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto h
	}
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	L = 0
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto y
	}
	l = L
z:
	if l == 0 {
		n = L
		goto A
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aT
A:
	if n == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[36])))
	if int32(uint32(t)>>16) != n {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aU
	O = t & 65535
	P = O << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b8
	cG = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cG
B:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn9870(m, b+656, b+144, b+128, b+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ag+-1) {
		goto C
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+656))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto j
	}
	goto b
s:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	aD = Fn10149(m, b+432, b+416)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 1 {
		goto b
	}
	goto f
t:
	h = base.I32_trunc_sat_f64_u(cA)
	goto u
g:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	Fn9162(m, b+2976, b+368, 280464, 3206112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
h:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	Fn10157(m, b+816, b+288, 139696, 3206184)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	aM = Fn10129(m, b+272, 3120, 3)
	a = m.M
	if aM == 0 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	G = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto D
	}
	j = G
E:
	if j == 0 {
		k = G
		goto F
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aN
F:
	if k == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[37])))
	if int32(uint32(s)>>16) != k {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + aO
	I = s & 65535
	J = I << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bR
	cD = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cD
G:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	K = c + aQ
	cE = *(*float64)(unsafe.Add(a, uint32(K)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cE
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(K)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	Fn10157(m, b+768, b+240, 275384, 3206328)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn9876(m, b+2976, b+224, b+208, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
x:
	if ac == 0 {
		goto c
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	aK = Fn10003(m, b+304)
	a = m.M
	if aK == 0 {
		goto c
	}
	goto h
D:
	j = base.I32_trunc_sat_f64_u(cC)
	goto E
k:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	Fn9162(m, b+2976, b+256, 245448, 3206256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto G
y:
	l = base.I32_trunc_sat_f64_u(cF)
	goto z
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ca
	Fn9162(m, b+2976, b+160, 280464, 3206400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
j:
	Q = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto H
	}
	o = Q
I:
	if o == 0 {
		p = Q
		goto J
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aY
J:
	if p == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[38])))
	if int32(uint32(u)>>16) != p {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + aZ
	S = u & 65535
	T = S << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	U = R + T + u&65528 + 8
	ah = ci
K:
	cI = *(*float64)(unsafe.Add(a, uint32(U)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	V = c + a1
	cJ = *(*float64)(unsafe.Add(a, uint32(V)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cI
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(V)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	cm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	Fn10157(m, b+736, b+64, 275720, 3206544)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	Fn9876(m, b+2976, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
C:
	if ag == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	aX = Fn10003(m, b+96)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto j
H:
	o = base.I32_trunc_sat_f64_u(cH)
	goto I
l:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	Fn9162(m, b+2976, b+80, 245448, 3206472)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	U = b + 2976
	ah = cl
	goto K
}
func Fn5169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, at, E, c, e, au, f, x, av, F, G, H, aw, ax int32
	var ay, az, I, g, aA, h, y, aB, J, K, L, aC, aD, aE, N, i int32
	var aF, j, z, aG, O, P, Q, aH, aI, R, k, aJ, l, A, aK, S int32
	var T, U, aL, aM, aN, aO, aP, aQ, aR, aS, aT, V, n, aU, o, B int32
	var aV, W, X, Y, aW, aX, aY, aZ, a0, Z, p, a1, q, C, a2, aa int32
	var ab, ac, a3, a4, a5, a6, a7, a8 int32
	var d, a9, ba, bb, bc, D, bd, be, bf, r, bg, bh, ad, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, ae, af, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, ag, ah, ai, bF, bG, bH, bI, bJ, bK, bL int64
	var s, bM, bN, t, bO, bP, bQ, bR, bS, bT, bU, bV, u, bW, bX, bY int64
	var bZ, b0, b1, b2, aj, b3, v, b4, b5, b6, b7, ak, b8, w, b9, ca int64
	var cb, cc, al, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, am, an int64
	var co, cp, cq, cr, cs, ct, ao int64
	var cu, cv, ap, aq, cw, cx, cy, cz, cA, cB, cC, cD, cE float64
	ar = m.G0
	b = ar - 2800
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+704)) < 131073 {
		goto d
	}
	Fn8678(m, b+704)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto m
	}
	e = E
n:
	if e == 0 {
		f = E
		goto o
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = au
o:
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != f {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	F = c + av
	G = x & 65535
	H = G << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ba
	cv = *(*float64)(unsafe.Add(a, uint32(F+H+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cv
p:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bd
	if 1 < uint64(D+-1) {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto b
	}
r:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	if base.I32_wrap_i64(ad) != 9 {
		goto s
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	Fn8799(m, b+672, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
t:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	af = 4683533605744410624
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = af
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	Fn9876(m, b+2784, b+464, b+448, b+432, b+416)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	Fn10157(m, b+688, b+400, 222320, 3782400)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	N = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto u
	}
	i = N
v:
	if i == 0 {
		j = N
		goto w
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
w:
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(z)>>16) != j {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	O = c + aG
	P = z & 65535
	Q = P << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bC
	cz = *(*float64)(unsafe.Add(a, uint32(O+Q+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cz
x:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if ai == 0 {
		goto y
	}
	if ai != 7 {
		goto z
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto A
	}
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 0
	R = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto C
	}
	k = R
D:
	if k == 0 {
		l = R
		goto E
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aJ
E:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[41])))
	if int32(uint32(A)>>16) != l {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	S = c + aK
	T = A & 65535
	U = T << 3
	*(*int64)(unsafe.Add(a, uint32(S+U+A&65528)+8)) = 0
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))) = uint8(aL)
F:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	aN = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aN != 0 {
		goto G
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(cu)
	goto n
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn9162(m, b+2784, b+528, 440760, 3782256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
H:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 2800
	return
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9881(m, b+2784, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
q:
	if D == 0 {
		goto b
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	ax = Fn10003(m, b+512)
	a = m.M
	if ax != 0 {
		goto r
	}
	goto b
s:
	I = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto K
	}
	g = I
L:
	if g == 0 {
		h = I
		goto M
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
M:
	if h == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(y)>>16) != h {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	J = c + aB
	K = y & 65535
	L = K << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bm
	cx = *(*float64)(unsafe.Add(a, uint32(J+L+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cx
N:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bq
	goto t
K:
	g = base.I32_trunc_sat_f64_u(cw)
	goto L
i:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bo
	Fn9162(m, b+2784, b+496, 46288, 3782328)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto N
u:
	i = base.I32_trunc_sat_f64_u(cy)
	goto v
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	Fn9162(m, b+2784, b+384, 441624, 3782472)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto x
c:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cd
	if base.I32_wrap_i64(al) != 9 {
		goto O
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	Fn8799(m, b+2784, b+96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ch
P:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	an = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	Fn9876(m, b+2784, b+80, b+64, b+48, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
G:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	Fn9166(m, b+2784, b+304, 222320, b+288, 3782616, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bV
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Fn9881(m, b+2784, b+272, b+256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4607182418800017408
	V = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto Q
	}
	n = V
R:
	if n == 0 {
		o = V
		goto S
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aU
S:
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(B)>>16) != o {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	W = c + aV
	X = B & 65535
	Y = X << 3
	*(*int64)(unsafe.Add(a, uint32(W+Y+B&65528)+8)) = 4607182418800017408
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))) = uint8(aW)
T:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	if base.I32_wrap_i64(aj) == 0 {
		goto I
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn9166(m, b+2784, b+208, 222320, b+192, 3782760, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	ak = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b8
	if base.I32_wrap_i64(ak) == 0 {
		goto H
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn9166(m, b+2784, b+176, 441648, b+160, 3782832, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cc
	goto c
A:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	Fn9881(m, b+2784, b+368, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
y:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn9881(m, b+2784, b+144, b+128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
C:
	k = base.I32_trunc_sat_f64_u(cB)
	goto D
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	Fn9166(m, b+2784, b+336, 441520, b+320, 3782544, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto F
Q:
	n = base.I32_trunc_sat_f64_u(cC)
	goto R
j:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b2
	Fn9166(m, b+2784, b+240, 441520, b+224, 3782688, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto T
O:
	Z = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ci == 7 {
		goto U
	}
	p = Z
V:
	if p == 0 {
		q = Z
		goto W
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a1
W:
	if q == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[44])))
	if int32(uint32(C)>>16) != q {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aa = c + a2
	ab = C & 65535
	ac = ab << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cj
	cE = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cE
l:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cn
	goto P
U:
	p = base.I32_trunc_sat_f64_u(cD)
	goto V
k:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	Fn9162(m, b+2784, b+112, 46288, 3782904)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, aA, x, c, e, aB, f, r, aC, y, z, A, aD, B int32
	var g, aE, h, s, aF, C, D, E, aG, aH, aI, aJ, F, aK, aL, aM int32
	var aN, G, i, aO, j, t, aP, H, I, J, aQ, aR, K, aS, aT, aU int32
	var aV, L, k, aW, l, u, aX, N, O, P, aY, aZ, a0, a1, Q, n int32
	var a2, o, v, a3, R, S, T, a4, U, p, a5, q, w, a6, V, W int32
	var X, a7, a8, a9 int32
	var d, ba, bb, bc, bd, be, bf, Y, Z, bg, bh, bi, bj, aa, ab, bk int64
	var bl, bm, bn, bo, bp, ac, bq, br, ad, bs, bt, bu, ae, af, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, ag, ah, ai, bJ int64
	var bK, bL, bM, bN, aj, ak, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, al, am, an, ao, ap, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, aq, ar, ca, cb, cc, cd, as, at, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, au, av, cu, cv, cw, cx, cy, cz, aw, ax, cA, cB float64
	var cC, cD float64
	ay = m.G0
	b = ay - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bc == 7 {
		goto m
	}
	e = x
n:
	if e == 0 {
		f = x
		goto o
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aB
o:
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(r)>>16) != f {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + aC
	z = r & 65535
	A = z << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bd
	cr = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cr
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	B = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto q
	}
	g = B
r:
	if g == 0 {
		h = B
		goto s
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aE
s:
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(s)>>16) != h {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + aF
	D = s & 65535
	E = D << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bh
	ct = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ct
t:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	Fn10157(m, b+768, b+544, 128016, 3616584)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	Fn9870(m, b+656, b+528, b+512, b+496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ac+-1) {
		goto u
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+656))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto b
	}
v:
	G = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bF == 7 {
		goto w
	}
	i = G
x:
	if i == 0 {
		j = G
		goto y
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aO
y:
	if j == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(t)>>16) != j {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + aP
	I = t & 65535
	J = I << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bG
	cw = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cw
z:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	Fn10157(m, b+816, b+448, 263632, 3616800)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = c + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	cx = *(*float64)(unsafe.Add(a, uint32(K)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	bK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	Fn10157(m, b+800, b+432, 376, 3616872)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
	Fn8763(m, b+608, b+416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	ak = 4688723712944373760
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	Fn9218(m, b+784, b+400, b+384, b+368)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bX
	Fn9870(m, b+672, b+352, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	L = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto A
	}
	k = L
B:
	if k == 0 {
		l = L
		goto C
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aW
C:
	if l == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[48])))
	if int32(uint32(u)>>16) != l {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aX
	O = u & 65535
	P = O << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bZ
	cz = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cz
D:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn10157(m, b+2896, b+288, 97528, 3617016)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn5573(m, b+2896, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(ap+-1) {
		goto E
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto i
	}
c:
	co = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
F:
	m.G0 = b + 2912
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(cq)
	goto n
e:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	Fn9162(m, b+2896, b+576, 308560, 3616440)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(cs)
	goto r
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	Fn9162(m, b+2896, b+560, 245536, 3616512)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto t
b:
	F = c + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	cu = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn10157(m, b+720, b+112, 376, 3616656)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn8763(m, b+640, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ae
	af = 4688723712944373760
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	Fn9218(m, b+704, b+80, b+64, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto F
u:
	if ac == 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	aJ = Fn10003(m, b+480)
	a = m.M
	if aJ != 0 {
		goto v
	}
	goto b
w:
	i = base.I32_trunc_sat_f64_u(cv)
	goto x
g:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	Fn9162(m, b+2896, b+464, 245536, 3616728)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto z
A:
	k = base.I32_trunc_sat_f64_u(cy)
	goto B
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	Fn9162(m, b+2896, b+304, 245536, 3616944)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto D
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	Q = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto G
	}
	n = Q
H:
	if n == 0 {
		o = Q
		goto I
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a2
I:
	if o == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[49])))
	if int32(uint32(v)>>16) != o {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + a3
	S = v & 65535
	T = S << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b7
	cB = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cB
J:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	U = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto K
	}
	p = U
L:
	if p == 0 {
		q = U
		goto M
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a5
M:
	if q == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[50])))
	if int32(uint32(w)>>16) != q {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + a6
	W = w & 65535
	X = W << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cb
	cD = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cD
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	Fn9881(m, b+736, b+208, b+192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	Fn9876(m, b+2896, b+176, b+160, b+144, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
E:
	if ap == 0 {
		goto c
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	a1 = Fn10003(m, b+256)
	a = m.M
	if a1 == 0 {
		goto c
	}
	goto i
G:
	n = base.I32_trunc_sat_f64_u(cA)
	goto H
j:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	Fn9162(m, b+2896, b+240, 309408, 3617088)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto J
K:
	p = base.I32_trunc_sat_f64_u(cC)
	goto L
k:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	Fn9162(m, b+2896, b+224, 264744, 3617160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, ad, k, d, g, ae, l, af, ag, ah, ai, aj, ak int32
	var n, al, o, h, am, an, ao, ap, aq, ar, as, at, i, j, p, e int32
	var au, av, q, aw, ax, r, f, s, ay, az, aA, aB, aC, aD, aE, aF int32
	var c, t, u, v, aG, aH, w, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, x, y, z, A, B, C, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, D, a3, a4, a5, a6, a7, E, a8, a9, F, G, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, H, bq, br int64
	var bs, bt, I, J, bu, bv, bw, bx, by, K, L, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, N, bM, bN, bO, bP, O, P, bQ int64
	var bR, Q, R, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9 int64
	var ca, cb, S, T, cc, U, V, W, X, cd, ce, Y, Z float64
	aa = m.G0
	b = aa - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+1072)) < 131073 {
		goto e
	}
	Fn8678(m, b+1072)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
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
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	u = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	Fn8869(m, l0, b+704, b+688, b+672)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	k = 2
	Fn9120(m, b+1024, k)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	g = d + base.I32_trunc_sat_f64_u(ca)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if l != 0 {
		goto j
	}
	af = Fn10115(m, 639328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(af)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aK
	Fn9394(m, b+816, b+656, 2394168, b+640)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	Fn5847(m, b+1056, l1, b+624, b+608)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	Fn10157(m, b+1040, b+592, 214584, 4813080)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	Fn10157(m, b+816, b+576, 127048, 4813152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	Fn10157(m, b+816, b+560, 622488, 4813224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	n = d + l1
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if al != 7 {
		goto m
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(cb) == 0 {
		goto c
	}
m:
	S = *(*float64)(unsafe.Add(a, uint32(b)+992))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	T = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if C != 1 {
		goto n
	}
	if B != 1 {
		goto b
	}
	if base.F64_ne(S, T) != 0 {
		goto b
	}
c:
	m.G0 = b + 3120
	return
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto k
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l1)
	D = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1120)))
	cc = *(*float64)(unsafe.Add(a, uint32(n)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	Fn10157(m, b+976, b+480, 487464, 4813296)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	Fn8778(m, b+800, b+464)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(E+-1) {
		goto o
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+800))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto f
	}
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn8803(m, b+816, b+352, b+336)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bp
p:
	H = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(H+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+944))
	X = float64(0)
	i = base.F64_gt(W, X) | base.F64_lt(W, X) ^ 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(i)
	j = Fn10106(m, 0, 2)
	a = m.M
	p = 3
	Fn9120(m, b+816, p)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bt
	cd = *(*float64)(unsafe.Add(a, uint32(b)+912))
	e = d + base.I32_trunc_sat_f64_u(cd)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(au)
	av = 1799
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if q != 0 {
		goto r
	}
	aw = Fn10115(m, 639424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	bu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn9394(m, b+816, b+304, 2394240, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
s:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	Fn10112(m, j, 0, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	r = 4
	Fn9120(m, b+896, r)
	a = m.M
	ce = *(*float64)(unsafe.Add(a, uint32(b)+896))
	f = d + base.I32_trunc_sat_f64_u(ce)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 122161091
	K = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693739203953950720
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = K
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if s != 0 {
		goto t
	}
	ay = Fn10115(m, 639464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ay)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	bz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	Fn9394(m, b+816, b+256, 2394312, b+240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	Fn9876(m, b+816, b+224, b+208, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn8778(m, b+736, b+160)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(N+-1) {
		goto v
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto d
	}
i:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn8871(m, b+816, b+48, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b3
w:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	Fn9900(m, b+816, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b9
	goto l
n:
	o = base.I32_wrap_i64(B)
	h = base.I32_wrap_i64(C)
	if h&-129 != 67 {
		goto x
	}
	if o&-129 == 67 {
		goto y
	}
x:
	if h != o {
		goto b
	}
	if h != 4 {
		goto z
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	am = Fn10146(m, b+544, b+528)
	a = m.M
	if am != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(S) != base.I32_trunc_sat_f64_u(T) {
		goto b
	}
	goto c
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	an = Fn10130(m, b+512, b+496)
	a = m.M
	if an != 0 {
		goto c
	}
	goto b
f:
	F = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	Fn9303(m, b+912, b+432, b+416, -1535856657)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn9870(m, b+944, b+400, b+384, b+368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
o:
	if E == 0 {
		goto g
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ap = Fn10003(m, b+448)
	a = m.M
	if ap == 0 {
		goto g
	}
	goto f
q:
	if base.B2i32(H == 0) != 0 {
		i = 1
		goto h
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	at = Fn10003(m, b+320)
	a = m.M
	i = base.B2i32(at == 0)
	goto h
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto u
d:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bP
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	P = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = P
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	Fn9303(m, b+816, b+128, b+112, -130334799)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	Fn9870(m, b+816, b+96, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bX
	goto w
v:
	if N == 0 {
		goto i
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	aB = Fn10003(m, b+144)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto d
	goto d
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aG, b, aH, aI, F, c, d, aJ, e, t, aK, G, H, I, aL, aM int32
	var aN, aO, aP, J, f, aQ, g, u, aR, K, L, N, aS, aT, O, h int32
	var aU, i, v, aV, P, Q, R, aW, aX, aY, aZ, a0, a1, S, j, a2 int32
	var k, w, a3, T, U, V, a4, a5, W, l, a6, n, x, a7, X, Y int32
	var Z, a8, a9, aa, o, ba, p, y, bb, ab, ac, ad, bc, bd, ae, q int32
	var be, r, z, bf, af, ag, ah, bg, bh, bi, bj int32
	var s, bk, bl, bm, bn, bo, bp, ai, aj, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, ak, bA, bB, bC, bD, bE, bF, bG, bH, A, B, al, am int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, an, ao, bQ, bR, ap, aq, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, C, b0, b1, b2, b3, b4, b5, b6, ar, as int64
	var b7, b8, b9, ca, cb, cc, cd, ce, D, E, at, au, cf, cg, ch, ci int64
	var cj, ck, av, aw, cl, cm, cn, co, cp, cq, ax, ay, cr, cs, az, aA int64
	var ct, cu, cv, cw, cx, cy, aB int64
	var cz, cA, aC, aD, cB, cC, cD, cE, aE, aF, cF, cG, cH, cI, cJ, cK float64
	var cL, cM float64
	aG = m.G0
	b = aG - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+672)) < 131073 {
		goto d
	}
	Fn8678(m, b+672)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto n
	}
	d = F
o:
	if d == 0 {
		e = F
		goto p
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aJ
p:
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[54])))
	if int32(uint32(t)>>16) != e {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + aK
	H = t & 65535
	I = H << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bn
	cA = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cA
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	Fn10157(m, b+608, b+512, 111736, 3831432)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	Fn9870(m, b+576, b+496, b+480, b+464)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz
	Fn10157(m, b+656, b+448, 143928, 3831504)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ak+-1) {
		goto r
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto f
	}
b:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	O = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto s
	}
	h = O
t:
	if h == 0 {
		i = O
		goto u
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aU
u:
	if i == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[55])))
	if int32(uint32(v)>>16) != i {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + aV
	Q = v & 65535
	R = Q << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	cE = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cE
v:
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	Fn10157(m, b+576, b+336, 111736, 3831720)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	Fn10157(m, b+592, b+320, 127912, 3831792)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	Fn9870(m, b+576, b+304, b+288, b+272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	Fn10157(m, b+576, b+256, 127168, 3831864)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b0
	if 1 < uint64(C+-1) {
		goto w
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto h
	}
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj == 0 {
		goto x
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
y:
	m.G0 = b + 2720
	return
a:
	return
n:
	d = base.I32_trunc_sat_f64_u(cz)
	goto o
e:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	Fn9162(m, b+576, b+528, 443768, 3831360)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto q
f:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	J = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto z
	}
	f = J
A:
	if f == 0 {
		g = J
		goto B
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aQ
B:
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[56])))
	if int32(uint32(u)>>16) != g {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + aR
	L = u & 65535
	N = L << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	cC = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cC
C:
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	al = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	Fn9870(m, b+576, b+400, b+384, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
r:
	if ak == 0 {
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	aP = Fn10003(m, b+432)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto f
z:
	f = base.I32_trunc_sat_f64_u(cB)
	goto A
i:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	Fn9162(m, b+576, b+416, 444056, 3831576)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
s:
	h = base.I32_trunc_sat_f64_u(cD)
	goto t
g:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	Fn9162(m, b+576, b+352, 443768, 3831648)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto v
h:
	S = 0
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto D
	}
	j = S
E:
	if j == 0 {
		k = S
		goto F
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a2
F:
	if k == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[57])))
	if int32(uint32(w)>>16) != k {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + a3
	U = w & 65535
	V = U << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	cG = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cG
G:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	Fn9881(m, b+576, b+208, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ca
	W = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto H
	}
	l = W
I:
	if l == 0 {
		n = W
		goto J
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a6
J:
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[58])))
	if int32(uint32(x)>>16) != n {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + a7
	Y = x & 65535
	Z = Y << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	cI = *(*float64)(unsafe.Add(a, uint32(X+Z+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cI
K:
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	at = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn9870(m, b+576, b+160, b+144, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto L
	}
	o = aa
M:
	if o == 0 {
		p = aa
		goto N
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = ba
N:
	if p == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[59])))
	if int32(uint32(y)>>16) != p {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + bb
	ac = y & 65535
	ad = ac << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	cK = *(*float64)(unsafe.Add(a, uint32(ab+ad+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cK
O:
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	Fn9881(m, b+576, b+96, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ae = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto P
	}
	q = ae
Q:
	if q == 0 {
		r = ae
		goto R
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = be
R:
	if r == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[60])))
	if int32(uint32(z)>>16) != r {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bf
	ag = z & 65535
	ah = ag << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = co
	cM = *(*float64)(unsafe.Add(a, uint32(af+ah+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cM
S:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	Fn10157(m, b+576, b+48, 127168, 3832224)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	ct = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	Fn9870(m, b+576, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
w:
	if C == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	a1 = Fn10003(m, b+240)
	a = m.M
	if a1 == 0 {
		goto c
	}
	goto h
D:
	j = base.I32_trunc_sat_f64_u(cF)
	goto E
j:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn9162(m, b+576, b+224, 444040, 3831936)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto G
H:
	l = base.I32_trunc_sat_f64_u(cH)
	goto I
k:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	Fn9162(m, b+576, b+176, 444056, 3832008)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto K
L:
	o = base.I32_trunc_sat_f64_u(cJ)
	goto M
l:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	Fn9162(m, b+576, b+112, 444040, 3832080)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto O
P:
	q = base.I32_trunc_sat_f64_u(cL)
	goto Q
m:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	Fn9162(m, b+576, b+64, 443768, 3832152)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto S
x:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto y
}
func Fn7040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aG, b, aH, aI, E, c, e, aJ, f, t, aK, F, G, H, aL, aM int32
	var I, g, aN, h, u, aO, J, K, L, aP, N, aQ, O, i, aR, j int32
	var v, aS, P, Q, R, aT, S, aU, aV, aW, T, k, aX, l, w, aY int32
	var U, V, W, aZ, a0, X, a1, a2, a3, a4, a5, a6, Y, n, a7, o int32
	var x, a8, Z, aa, ab, a9, ac, ba, bb, ad, p, bc, q, y, bd, ae int32
	var af, ag, be, bf, ah, r, bg, s, z, bh, ai, aj, ak, bi, al, bj int32
	var bk, bl int32
	var d, bm, bn, bo, bp, am, an, bq, br, bs, bt, bu, bv, bw, A, ao int64
	var ap, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, B, aq, ar, bH, bI int64
	var bJ, as, at, bK, bL, au, bM, bN, bO, bP, bQ, bR, av, aw, bS, bT int64
	var bU, bV, ax, bW, bX, bY, ay, az, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, C, aA, aB, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, D, aC, aD, ct, cu, cv, cw int64
	var cx int64
	var cy, cz, cA, cB, cC, cD, aE, aF, cE, cF, cG, cH, cI, cJ, cK, cL float64
	aG = m.G0
	b = aG - 2896
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+816)) < 131073 {
		goto c
	}
	Fn8678(m, b+816)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto l
	}
	e = E
m:
	if e == 0 {
		f = E
		goto n
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aJ
n:
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[61])))
	if int32(uint32(t)>>16) != f {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	F = c + aK
	G = t & 65535
	H = G << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bn
	cz = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cz
o:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	Fn9881(m, b+800, b+560, b+544)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	I = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto p
	}
	g = I
q:
	if g == 0 {
		h = I
		goto r
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aN
r:
	if h == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(u)>>16) != h {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	J = c + aO
	K = u & 65535
	L = K << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	N = J + L + u&65528 + 8
	A = bt
s:
	cB = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	ao = 4638144666238189568
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	Fn9870(m, b+2880, b+512, b+496, b+480)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bB
	O = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto t
	}
	i = O
u:
	if i == 0 {
		j = O
		goto v
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aR
v:
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[63])))
	if int32(uint32(v)>>16) != j {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + aS
	Q = v & 65535
	R = Q << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	S = P + R + v&65528 + 8
	B = bD
w:
	cD = *(*float64)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	aq = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bI
	Fn9870(m, b+2880, b+448, b+432, b+416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	at = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	Fn9906(m, b+672, b+400, b+384)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(au+-1) {
		goto x
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto b
	}
g:
	X = c + l1
	cG = *(*float64)(unsafe.Add(a, uint32(X)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cG
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	bW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	Fn10157(m, b+752, b+304, 376, 3546384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	Fn8763(m, b+640, b+288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	az = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b2
	Fn9218(m, b+736, b+272, b+256, b+240)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	Fn9881(m, b+720, b+224, b+208)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if a5 == 0 {
		goto y
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ca
	Fn9166(m, b+2880, b+192, 133880, b+176, 3546456, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Y = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto z
	}
	n = Y
A:
	if n == 0 {
		o = Y
		goto B
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a7
B:
	if o == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[64])))
	if int32(uint32(x)>>16) != o {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + a8
	aa = x & 65535
	ab = aa << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	ac = Z + ab + x&65528 + 8
	C = cc
C:
	cI = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	aA = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	Fn9870(m, b+2880, b+144, b+128, b+112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4607182418800017408
	ad = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto E
	}
	p = ad
F:
	if p == 0 {
		q = ad
		goto G
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bc
G:
	if q == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[65])))
	if int32(uint32(y)>>16) != q {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ae = c + bd
	af = y & 65535
	ag = af << 3
	*(*int64)(unsafe.Add(a, uint32(ae+ag+y&65528)+8)) = 4607182418800017408
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))) = uint8(be)
H:
	ah = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto I
	}
	r = ah
J:
	if r == 0 {
		s = ah
		goto K
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bg
K:
	if s == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[66])))
	if int32(uint32(z)>>16) != s {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ai = c + bh
	aj = z & 65535
	ak = aj << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	al = ai + ak + z&65528 + 8
	D = cp
L:
	cL = *(*float64)(unsafe.Add(a, uint32(al)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	aC = 4682209243988754432
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 2896
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(cy)
	goto m
d:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	Fn9162(m, b+2880, b+576, 244960, 3546096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(cA)
	goto q
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	Fn9162(m, b+2880, b+528, 267928, 3546168)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	N = b + 2880
	A = bw
	goto s
t:
	i = base.I32_trunc_sat_f64_u(cC)
	goto u
f:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bF
	Fn9162(m, b+2880, b+464, 268080, 3546240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	S = b + 2880
	B = bG
	goto w
b:
	T = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto M
	}
	k = T
N:
	if k == 0 {
		l = T
		goto O
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aX
O:
	if l == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[67])))
	if int32(uint32(w)>>16) != l {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + aY
	V = w & 65535
	W = V << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bP
	cF = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cF
P:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	Fn9881(m, b+2880, b+336, b+320)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto g
x:
	if au == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bN
	aW = Fn10003(m, b+368)
	a = m.M
	if aW != 0 {
		goto g
	}
	goto b
M:
	k = base.I32_trunc_sat_f64_u(cE)
	goto N
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	Fn9162(m, b+2880, b+352, 227976, 3546312)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto P
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	n = base.I32_trunc_sat_f64_u(cH)
	goto A
h:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	Fn9162(m, b+2880, b+160, 268080, 3546528)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	ac = b + 2880
	C = cf
	goto C
E:
	p = base.I32_trunc_sat_f64_u(cJ)
	goto F
i:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	Fn9166(m, b+2880, b+96, 262192, b+80, 3546600, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto H
I:
	r = base.I32_trunc_sat_f64_u(cK)
	goto J
j:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	Fn9162(m, b+2880, b+64, 245008, 3546672)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	al = b + 2880
	D = cs
	goto L
}
func Fn7093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, aF, b, P, t, u, A, B, C, D, Q, aG, aH, n, s, k int32
	var v, R, E, F, aI, S, T, aJ, aK, U, H, I, w, V, aL, aM int32
	var W, aN, X, aO, Y, Z, f, g, h, c, i, d, aa, ab, ac, x int32
	var G, aP, l, ad, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, ae, af, J, ag, ah, a9, K, ba, bb int32
	var bc, bd, be, bf, bg int32
	var ai, j, e, p, aj, ak, al, bh, bi, bj, bk, bl, am, bm, bn, an int64
	var ao, bo, bp, bq, br, bs, bt, bu, bv, ap, aq, ar, as, at, o, L int64
	var au, av, aw, ax, ay, q, N, az, aA, bw, bx, aB, by, O, aC, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, aD, aE, y, z, bP, bQ, bR float64
	_, _, _, _ = aI, aK, aL, a1
	r = 0
	ai = 0
	aF = m.G0
	b = aF - 2496
	m.G0 = b
	P = -1
	j = ai
	e = ai
	t = r
	u = r
	A = r
	B = r
	C = r
	D = r
	Q = r
o:
	if P == 1 {
		f = t
		g = u
		h = A
		c = B
		i = C
		d = D
		aa = Q
		goto f
	}
	if 33030144 <= uint32(b+400) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+400)) < 131073 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = D
	Fn8678(m, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = D
	n = Fn10114(m, l1, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	k = s + n
	bM = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = bM
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+64)) = uint8(aj)
	v = l6 + 8
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	Fn10056(m, n)
	a = m.M
p:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(R)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	E = k + 32
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = E
	F = k + 24
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = F
	Fn10056(m, n)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	Fn10056(m, n)
	a = m.M
	aI = 0
	S = *(*int32)(unsafe.Add(a, _consts[68]))
	T = S + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = T
	aJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if S < aJ {
		X = T
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	aK = 0
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	if U <= H {
		V = H
		goto q
	}
	I = H
r:
	if I != 0 {
		goto s
	}
	w = 8
t:
	if w < U {
		I = w
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = w
	V = w
q:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[70]))
	W = Fn8674(m, aM, V*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = W
	if W != 0 {
		goto u
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2496
	return
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto b
a:
	a8 = int32(m.ExcTag)
	bH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a8 == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
f:
	if aa != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ab)
	ac = i + ab
	al = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+368)))
	bN = *(*float64)(unsafe.Add(a, uint32(ac)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	x = b + 320
	G = b + 184
	aP = m.G0
	l = aP - 48
	m.G0 = l
	ad = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ad == 6 {
		goto z
	}
	if ad != 33 {
		goto A
	}
	bi = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bj
	Fn8721(m, l+32, l+16)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	Fn8779(m, x, l)
	a = m.M
j:
	m.G0 = l + 48
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(am+-1) {
		goto B
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+320))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		goto c
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn9120(m, b+352, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn10157(m, b+336, b+152, 376, 4235712)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bs = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	Fn9306(m, b+304, b+136, b+120)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto d
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	ar = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(ar) {
		goto E
	}
	as = ar
F:
	o = j
	L = as
k:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	z = *(*float64)(unsafe.Add(a, uint32(l6)))
	au = *(*int64)(unsafe.Add(a, uint32(h)))
	av = au + -1
	if 3 < uint64(av) {
		goto e
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	aw = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(aw) {
		goto H
	}
	ax = aw
I:
	q = e
	N = ax
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	bw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn9895(m, b+288, b+104, b+88, b+72, 2, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bP
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn10056(m, d)
	a = m.M
J:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = a2 + -1
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	if O == 0 {
		goto K
	}
	if O != 7 {
		goto m
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(bQ) != 0 {
		goto m
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn10017(m, 42, 97192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto i
h:
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	Y = aO + X*164 + -164
	Z = b + 236
	if Z == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	f = E
	g = F
	h = v
	c = k
	i = s
	d = n
	aa = 0
	goto f
u:
	aN = *(*int32)(unsafe.Add(a, _consts[68]))
	X = aN
	goto h
s:
	w = I << 1
	goto t
L:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = aW + -1
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == aV {
		goto M
	}
	an = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	Fn10004(m, l0, b+216, b+200)
	a = m.M
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(bO))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[71]))))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(int32(uint32(aS)>>4) & 1)
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn10017(m, 42, 243456)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto i
B:
	if am == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	aT = Fn10003(m, b+168)
	a = m.M
	if aT != 0 {
		goto C
	}
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	o = j
	L = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto k
D:
	if base.F64_ge(y, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	at = Fn9997(m, y)
	a = m.M
	o = at
	L = at
	goto k
E:
	as = 9221120237041090560
	goto F
e:
	q = e
	N = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto l
G:
	if base.F64_ge(z, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	ay = Fn9997(m, z)
	a = m.M
	q = ay
	N = ay
	goto l
H:
	ax = 9221120237041090560
	goto I
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	a5 = Fn10113(m, a4+3849, d)
	a = m.M
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9892(m, b+240, b+56, b+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	bR = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bR
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
w:
	ae = int32(bH)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	J = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 236
	ah = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ah == 0 {
		goto n
	}
	if ag == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == ag {
		goto P
	}
	K = 0
Q:
	if K != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+2488))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+2484))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+2480))
		be = *(*int32)(unsafe.Add(a, uint32(b)+2476))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+2472))
		bI = *(*int64)(unsafe.Add(a, uint32(b)+2464))
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
		P = K
		j = bI
		e = bJ
		t = bf
		u = be
		A = bd
		B = bc
		C = bb
		D = ba
		Q = af
		goto o
	}
	Fn66(m, J, af)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	K = ah
	goto Q
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, aF, b, P, t, u, A, B, C, D, Q, aG, aH, n, s, k int32
	var v, R, E, F, aI, S, T, aJ, aK, U, H, I, w, V, aL, aM int32
	var W, aN, X, aO, Y, Z, f, g, h, c, i, d, aa, ab, ac, x int32
	var G, aP, l, ad, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, ae, af, J, ag, ah, a9, K, ba, bb int32
	var bc, bd, be, bf, bg int32
	var ai, j, e, p, aj, ak, al, bh, bi, bj, bk, bl, am, bm, bn, an int64
	var ao, bo, bp, bq, br, bs, bt, bu, bv, ap, aq, ar, as, at, o, L int64
	var au, av, aw, ax, ay, q, N, az, aA, bw, bx, aB, by, O, aC, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, aD, aE, y, z, bP, bQ, bR float64
	_, _, _, _ = aI, aK, aL, a1
	r = 0
	ai = 0
	aF = m.G0
	b = aF - 2496
	m.G0 = b
	P = -1
	j = ai
	e = ai
	t = r
	u = r
	A = r
	B = r
	C = r
	D = r
	Q = r
o:
	if P == 1 {
		f = t
		g = u
		h = A
		c = B
		i = C
		d = D
		aa = Q
		goto f
	}
	if 33030144 <= uint32(b+400) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+400)) < 131073 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = D
	Fn8678(m, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = D
	n = Fn10114(m, l1, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	k = s + n
	bM = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = bM
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+64)) = uint8(aj)
	v = l6 + 8
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	Fn10056(m, n)
	a = m.M
p:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(R)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	E = k + 32
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = E
	F = k + 24
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = F
	Fn10056(m, n)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	Fn10056(m, n)
	a = m.M
	aI = 0
	S = *(*int32)(unsafe.Add(a, _consts[68]))
	T = S + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = T
	aJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if S < aJ {
		X = T
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = n
	aK = 0
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	if U <= H {
		V = H
		goto q
	}
	I = H
r:
	if I != 0 {
		goto s
	}
	w = 8
t:
	if w < U {
		I = w
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = w
	V = w
q:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[70]))
	W = Fn8674(m, aM, V*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = W
	if W != 0 {
		goto u
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2496
	return
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto b
a:
	a8 = int32(m.ExcTag)
	bH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a8 == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
f:
	if aa != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ab)
	ac = i + ab
	al = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+368)))
	bN = *(*float64)(unsafe.Add(a, uint32(ac)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	x = b + 320
	G = b + 184
	aP = m.G0
	l = aP - 48
	m.G0 = l
	ad = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ad == 6 {
		goto z
	}
	if ad != 33 {
		goto A
	}
	bi = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bj
	Fn8721(m, l+32, l+16)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	Fn8779(m, x, l)
	a = m.M
j:
	m.G0 = l + 48
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(am+-1) {
		goto B
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+320))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		goto c
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn9120(m, b+352, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn10157(m, b+336, b+152, 376, 4235352)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bs = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	Fn9306(m, b+304, b+136, b+120)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto d
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	ar = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(ar) {
		goto E
	}
	as = ar
F:
	o = j
	L = as
k:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	z = *(*float64)(unsafe.Add(a, uint32(l6)))
	au = *(*int64)(unsafe.Add(a, uint32(h)))
	av = au + -1
	if 3 < uint64(av) {
		goto e
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	aw = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(aw) {
		goto H
	}
	ax = aw
I:
	q = e
	N = ax
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	bw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn9895(m, b+288, b+104, b+88, b+72, 2, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bP
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn10056(m, d)
	a = m.M
J:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = a2 + -1
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	if O == 0 {
		goto K
	}
	if O != 7 {
		goto m
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(bQ) != 0 {
		goto m
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn10017(m, 42, 97192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto i
h:
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	Y = aO + X*164 + -164
	Z = b + 236
	if Z == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	f = E
	g = F
	h = v
	c = k
	i = s
	d = n
	aa = 0
	goto f
u:
	aN = *(*int32)(unsafe.Add(a, _consts[68]))
	X = aN
	goto h
s:
	w = I << 1
	goto t
L:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = aW + -1
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == aV {
		goto M
	}
	an = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	Fn10004(m, l0, b+216, b+200)
	a = m.M
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(bO))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[71]))))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(int32(uint32(aS)>>4) & 1)
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	Fn10017(m, 42, 243456)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto i
B:
	if am == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	aT = Fn10003(m, b+168)
	a = m.M
	if aT != 0 {
		goto C
	}
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	o = j
	L = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto k
D:
	if base.F64_ge(y, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	at = Fn9997(m, y)
	a = m.M
	o = at
	L = at
	goto k
E:
	as = 9221120237041090560
	goto F
e:
	q = e
	N = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto l
G:
	if base.F64_ge(z, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	ay = Fn9997(m, z)
	a = m.M
	q = ay
	N = ay
	goto l
H:
	ax = 9221120237041090560
	goto I
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	a5 = Fn10113(m, a4+3847, d)
	a = m.M
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9892(m, b+240, b+56, b+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	bR = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bR
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	bD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
w:
	ae = int32(bH)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	J = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 236
	ah = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ah == 0 {
		goto n
	}
	if ag == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a9 == ag {
		goto P
	}
	K = 0
Q:
	if K != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+2488))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+2484))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+2480))
		be = *(*int32)(unsafe.Add(a, uint32(b)+2476))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+2472))
		bI = *(*int64)(unsafe.Add(a, uint32(b)+2464))
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
		P = K
		j = bI
		e = bJ
		t = bf
		u = be
		A = bd
		B = bc
		C = bb
		D = ba
		Q = af
		goto o
	}
	Fn66(m, J, af)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	K = ah
	goto Q
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, e, s, r, ap, aq, L, t, ar, N, f, as, at int32
	var au, O, av, aw, ax, ay, az, aA, y, P, Q, g, R, z, aB, aC int32
	var aD, S, aE, aF, aG, aH, T, h, U, A, aI, aJ, aK, V, aL, aM int32
	var aN, aO, B, W, X, i, Y, C, aP, aQ, aR, Z, aS, aT, aU, aV int32
	var aW, aX int32
	var d, aY, aZ, aa, ab, j, a0, D, ac, a1, a2, E, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var k, bn, F, ad, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, u, l, bC, G, ae, bD, bE, H, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, n, bV, I, af, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, v, ca, cb, cc int64
	var cd int64
	var c, ag, ce, cf, ah, cg, J, o, ch, ci, ai, cj, w, p, ck, cl float64
	var aj, cm, K, q, cn, co, ak, cp, x, al float64
	_ = ap
	am = m.G0
	b = am - 2768
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+688)) < 131073 {
		goto n
	}
	Fn8678(m, b+688)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
n:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	s = e + l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = base.B2i32(r&-129 != 67)
	c = float64(1)
B:
	if r == 72 {
		goto C
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	Fn9872(m, b+2752, b+512)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = ag
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ab
	if aa != ab {
		goto D
	}
	if base.F64_lt(c, ag) == 0 {
		goto h
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c
	if r&-129 != 67 {
		goto F
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	Fn9060(m, b+2752, b+432, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
i:
	o = *(*float64)(unsafe.Add(a, uint32(s)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = base.I64_extend_i32_u(y) & 255
	P = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if P != 72 {
		goto G
	}
	if y&255 != 1 {
		goto j
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(o)
H:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+656))
	R = base.I32_trunc_sat_f64_u(ch)
	z = e + R
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aB) <= uint32(g) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aC) <= uint32(g) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+aD+g<<3)))
	if k == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(k) {
		goto I
	}
	u = 1
	w = base.F64_reinterpret_i64(k)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	p = base.F64_add(c, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = p
	if r != 72 {
		goto J
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto r
	}
	h = base.I32_trunc_sat_f64_u(p)
K:
	if 2147483646 < uint32(h) {
		goto s
	}
	if base.F64_ne(p, base.F64_convert_i32_u(h)) != 0 {
		goto s
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = base.I32_trunc_sat_f64_u(ck)
	A = e + U
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aI) <= uint32(h) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aJ) <= uint32(h) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+aK+h<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto L
	}
	K = base.F64_reinterpret_i64(l)
	H = 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = K
k:
	q = *(*float64)(unsafe.Add(a, uint32(s)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = base.I64_extend_i32_u(B) & 255
	W = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if W != 72 {
		goto M
	}
	if B&255 != 1 {
		goto l
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto u
	}
	i = base.I32_trunc_sat_f64_u(q)
N:
	if 2147483646 < uint32(i) {
		goto v
	}
	if base.F64_ne(q, base.F64_convert_i32_u(i)) != 0 {
		goto v
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+608))
	Y = base.I32_trunc_sat_f64_u(cn)
	C = e + Y
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aP) <= uint32(i) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(aQ) <= uint32(i) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+aR+i<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto O
	}
	x = base.F64_reinterpret_i64(n)
	v = 1
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = u
	if u != 1 {
		goto x
	}
	if v != 1 {
		goto x
	}
	if base.F64_lt(w, x) == 0 {
		goto m
	}
P:
	al = float64(0)
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2768
	return
a:
	return
h:
	al = float64(1)
	goto Q
D:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	ax = Fn10149(m, b+496, b+480)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != -1 {
		goto h
	}
	goto E
C:
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = base.I32_trunc_sat_f64_u(ce)
	t = e + L
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(c, base.F64_convert_i32_u(ar)) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	f = base.I32_trunc_sat_f64_u(c)
R:
	if 2147483646 < uint32(f) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(as) <= uint32(f) {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(at) <= uint32(f) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+au+f<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto S
	}
	J = base.F64_reinterpret_i64(j)
	E = 1
A:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = J
	goto i
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	N = 0
U:
	f = N
	goto R
T:
	N = -1
	goto U
z:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	Fn9878(m, b+656, b+400, b+384)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
e:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(L)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	Fn9424(m, b+2752, b+368, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	J = cg
	E = a2
	goto A
S:
	if j&4398046511104 == 0 {
		goto V
	}
	O = b + 2752
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ah = cf
	D = a0
W:
	if base.I32_wrap_i64(D) != 0 {
		J = ah
		E = D
		goto A
	}
	goto e
V:
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	D = int64(uint64(j)>>43) & 255
	goto W
F:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn9878(m, b+2752, b+464, b+448)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	goto i
f:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	u = bB
	w = cj
	goto q
j:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	Fn9878(m, b+2752, b+320, b+304)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
G:
	if P&-129 != 67 {
		goto j
	}
	if y&255 != 1 {
		goto j
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	Fn9060(m, b+2752, b+352, b+336)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
o:
	if base.F64_gt(o, float64(0)) != 0 {
		goto X
	}
	Q = 0
Y:
	g = Q
	goto H
X:
	Q = -1
	goto Y
p:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	Fn9878(m, b+2752, b+288, b+272)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(R)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	Fn9424(m, b+2752, b+256, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
I:
	if k&4398046511104 == 0 {
		goto Z
	}
	S = b + 2752
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	F = bn
	ai = ci
aa:
	if base.I32_wrap_i64(F) != 0 {
		u = F
		w = ai
		goto q
	}
	goto b
Z:
	F = int64(uint64(k)>>43) & 255
	ai = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto aa
J:
	if r&-129 != 67 {
		goto ab
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	Fn9060(m, b+2752, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	goto k
r:
	if base.F64_gt(p, float64(0)) != 0 {
		goto ac
	}
	T = 0
ad:
	h = T
	goto K
ac:
	T = -1
	goto ad
s:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn9878(m, b+608, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(U)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	bD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	Fn9424(m, b+2752, b+144, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	K = cm
	H = bE
	goto t
L:
	if l&4398046511104 == 0 {
		goto ae
	}
	V = b + 2752
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aj = cl
	G = bC
af:
	if base.I32_wrap_i64(G) != 0 {
		K = aj
		H = G
		goto t
	}
	goto c
ae:
	aj = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	G = int64(uint64(l)>>43) & 255
	goto af
ab:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	Fn9878(m, b+2752, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	goto k
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	x = cp
	v = b9
	goto w
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn9878(m, b+2752, b+96, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
M:
	if W&-129 != 67 {
		goto l
	}
	if B&255 != 1 {
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn9060(m, b+2752, b+128, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
u:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ag
	}
	X = 0
ah:
	i = X
	goto N
ag:
	X = -1
	goto ah
v:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	Fn9878(m, b+2752, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(Y)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	Fn9424(m, b+2752, b+32, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
O:
	if n&4398046511104 == 0 {
		goto ai
	}
	Z = b + 2752
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	co = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ak = co
	I = bV
aj:
	if base.I32_wrap_i64(I) != 0 {
		x = ak
		v = I
		goto w
	}
	goto d
ai:
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	I = int64(uint64(n)>>43) & 255
	goto aj
m:
	c = base.F64_add(c, float64(1))
	goto B
x:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	aW = Fn10149(m, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		goto P
	}
	goto m
	goto m
}
func Fn7883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, v, d, ar, l, c, as, w, g, at, x, au int32
	var av, aw, ax, ay, az, aA, aB, aC, y, z, n, aD, A, B, aE, C int32
	var D, E, aF, aG, F, aH, aI, G, H, aJ, I, aK, aL, aM int32
	var e, aN, aO, J, aP, aQ, aR, K, L, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, N, h, a0, O, P, a1, a2, a3, a4, a5, Q, R, S, f, a6 int64
	var a7, a8, a9, T, U, V, o, ba, bb, bc, bd, W, X, Y, i, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, Z, aa, p, bo, bp, j, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, ab, ac, q, bA, bB, r, bC int64
	var bD, bE, bF, ad, ae, af, ag, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, ah, ai, s, bQ, bR, aj, ak int64
	var bS, bT, k, al, t, u, am, bU, bV float64
	_ = aq
	an = m.G0
	b = an - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+896)) < 131073 {
		goto b
	}
	Fn8678(m, b+896)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	aq = 0
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	d = Fn10114(m, l1, 8)
	a = m.M
	ar = Fn10113(m, v+4440, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l
	as = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ar)
	Fn10056(m, d)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aO
	w = 2
	Fn9120(m, b+864, w)
	a = m.M
	bS = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = l + base.I32_trunc_sat_f64_u(bS)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(at)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	if x != 0 {
		goto d
	}
	au = Fn10115(m, 512872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(au)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	aP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	Fn9394(m, b+2944, b+304, 2310504, b+288)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	L = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	aU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn9304(m, b+2944, b+272, b+256, b+240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn10113(m, v+4443, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn9166(m, b+880, b+224, 6328, b+208, 4401168, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	Fn9881(m, b+2944, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn10157(m, b+832, b+160, 472824, 4401240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if a1&4294967167 != 67 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a3
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4691410094728937472
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
	y = 3
	Fn10143(m, b+2944, y, b+720)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = k
	z = base.I32_wrap_i64(f)
	if uint32(z) < uint32(y) {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	n = z & -129
	if n != 67 {
		goto j
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
k:
	T = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4691766061618429952
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4692555785845080064
	A = 3
	Fn10143(m, b+2944, A, b+656)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = al
	B = base.I32_wrap_i64(o)
	if uint32(B) < uint32(A) {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if n != 67 {
		goto m
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4692555923284033536
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4692556060722987008
	C = 3
	Fn10143(m, b+2944, C, b+608)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = t
	D = base.I32_wrap_i64(i)
	if uint32(D) < uint32(C) {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = t
	E = D & -129
	if E != 67 {
		goto p
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
q:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if n != 67 {
		goto r
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bl
s:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4691766061618429952
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4662254757212061696
	Fn10143(m, b+2944, 5, b+528)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = u
	F = base.I32_wrap_i64(j)
	if uint32(F) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = t
	if E != 67 {
		goto u
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
v:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = al
	if B&-129 != 67 {
		goto w
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
x:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4691766061618429952
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4662254757212061696
	Fn10143(m, b+2944, 5, b+448)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = am
	G = base.I32_wrap_i64(r)
	if uint32(G) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = u
	H = F & -129
	if H != 67 {
		goto z
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bD
A:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4692556198161940480
	I = 3
	Fn10143(m, b+2944, I, b+400)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bU
	if uint32(base.I32_wrap_i64(ag)) < uint32(I) {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = u
	if H != 67 {
		goto C
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
D:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = am
	if G&-129 != 67 {
		goto E
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4692556198161940480
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4687715323342749696
	Fn10143(m, b+2944, 5, b+320)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bV
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto F
	}
	Fn10056(m, d)
	a = m.M
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 2960
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto e
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	Fn9072(m, b+2944, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	Fn9072(m, b+704, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
m:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	Fn9072(m, b+704, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto n
p:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn9072(m, b+704, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto q
r:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	Fn9072(m, b+704, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	Fn9072(m, b+704, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
w:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn9072(m, b+704, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto x
z:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	Fn9072(m, b+704, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
C:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	Fn9072(m, b+704, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
E:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	Fn9072(m, b+704, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ah, a, ai, aj, ak, d, f, al, s, am, an, ao, g, ap, aq, ar int32
	var as, at, au, j, h, av, aw, ax, ay, az, aA, aB, k, i, aC, aD int32
	var aE, aF, aG, aH, aI, t, u, aJ, aK, aL, aM int32
	var c, aN, aO, aP, v, aQ, aR, aS, aT, aU, aV, aW, l, aX, aY, w int64
	var x, y, z, A, B, aZ, a0, a1, a2, C, a3, a4, a5, a6, a7, n int64
	var a8, a9, D, E, F, G, H, I, J, K, ba, bb, L, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, N, O, P, Q, R, S, T, U, bl, bm int64
	var V, W, bn, bo, X, bp, bq, br, bs, Y, Z, o, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, aa, ab, p, bE, bF, ac, e, ad, ae int64
	var bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, q, af, r, ag, bQ, bR, bS float64
	ah = m.G0
	a = ah - 3184
	m.G0 = a
	if 33030144 <= uint32(a+1120) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ai-(a+1120)) < 131073 {
		goto d
	}
	Fn8678(m, a+1120)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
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
	aN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aO
	Fn10157(m, a+3168, a+608, 732208, 5521848)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	Fn9120(m, a+1088, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	bP = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	f = d + base.I32_trunc_sat_f64_u(bP)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(aP)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = bO
	al = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(al)
	s = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[74])))
	if s != 0 {
		goto g
	}
	am = Fn10115(m, 743568)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(am)
	v = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aS
	Fn9394(m, a+3168, a+592, 2491800, a+576)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aU
	Fn8344(m, a+1104, a+560)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = Fn10115(m, 743592)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(g)
	aV = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aW
	Fn10157(m, a+3168, a+544, 147544, 5521920)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	l = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = q
	if 1 < uint64(l+-1) {
		goto i
	}
	af = float64(0)
	if base.F64_gt(q, af)|base.F64_lt(q, af) == 1 {
		goto e
	}
b:
	a6 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a7
	Fn10157(m, a+3168, a+400, 438928, 5521992)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	n = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = r
	if 1 < uint64(n+-1) {
		goto j
	}
	ag = float64(0)
	if base.F64_gt(r, ag)|base.F64_lt(r, ag) == 1 {
		goto f
	}
c:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if bf&4294967167 != 67 {
		goto k
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bh
l:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	aE = *(*int32)(unsafe.Add(b, uint32(d+g)+12))
	if aE == 0 {
		goto m
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = O
	P = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Q
	Fn9303(m, a+3168, a+240, a+224, -2121884290)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = S
	T = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bm
	Fn9870(m, a+3168, a+208, a+192, a+176)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
n:
	X = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	bR = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = X
	if X&4294967167 != 67 {
		goto o
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bq
p:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Z
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 4691766061618429952
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bk
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = 4662254757212061696
	Fn10143(m, a+1040, 5, a+752)
	b = m.M
	t = d + l1
	bS = *(*float64)(unsafe.Add(b, uint32(t)+uint32(_consts[75])))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = bS
	if u&127 != 67 {
		goto q
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bu
r:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bz&4294967167 != 67 {
		goto s
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bB
t:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ab
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = 4683509416488599552
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = 4694635168491634688
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4694635237211111424
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = p
	Fn10143(m, a+1024, 5, a+672)
	b = m.M
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ac
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = e
	ad = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e
	ae = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bH
	Fn9511(m, a+1008, a+80, a+64, a+48, a+32)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aM == 0 {
		goto u
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bL
	Fn10004(m, l0, a+16, a)
	b = m.M
v:
	m.G0 = a + 3184
	return
a:
	return
g:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(s)
	goto h
e:
	ar = *(*int32)(unsafe.Add(b, uint32(d+g)+12))
	if ar == 0 {
		goto w
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = x
	y = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = z
	Fn9303(m, a+1056, a+512, a+496, -378767545)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = B
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a2
	Fn9870(m, a+3168, a+480, a+464, a+448)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	if l == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aY
	aq = Fn10003(m, a+528)
	b = m.M
	if aq == 0 {
		goto b
	}
	goto e
w:
	au = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	j = Fn10049(m, au, 72)
	b = m.M
	h = d + j
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = -536561674354688
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = j + 16
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(j)
	C = 72
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a5
	Fn9301(m, a+3168, a+432, a+416)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	ay = *(*int32)(unsafe.Add(b, uint32(d+g)+12))
	if ay == 0 {
		goto x
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = E
	F = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = G
	Fn9303(m, a+3168, a+368, a+352, -378767545)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = I
	J = 4694634824894251008
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = H
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bb
	Fn9870(m, a+3168, a+336, a+320, a+304)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
j:
	if n == 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a9
	ax = Fn10003(m, a+384)
	b = m.M
	if ax == 0 {
		goto c
	}
	goto f
x:
	aB = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	k = Fn10049(m, aB, 72)
	b = m.M
	i = d + k
	*(*int64)(unsafe.Add(b, uint32(i)+16)) = -536561673611072
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = k + 16
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(k)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = L
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = be
	Fn9301(m, a+3168, a+288, a+272)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
k:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	Fn9072(m, a+3168, a+256)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto l
m:
	V = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = W
	Fn9192(m, a+3168, a+160, a+144)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto n
o:
	br = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bs
	Fn9072(m, a+832, a+128)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto p
q:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bw
	Fn9072(m, a+832, a+112)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
s:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bD
	Fn9072(m, a+3168, a+96)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto t
u:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bN
	goto v
}
func Fn8425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, b, af, ag, e, k, l, x, f, ah, t, ai, y, z, g, aj int32
	var ak, al, A, am, an, B, h, ao, ap, aq, C, ar, D, as, n, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var o, p, E, aK, aL, aM, aN, aO, aP int32
	var c, F, i, aQ, aR, aS, aT, aU, G, u, aV, H, aW, aX, I, v int64
	var j, aY, aZ, a0, a1, J, K, a2, L, a3, a4, a5, q, N, a6, a7 int64
	var O, P, a8, Q, R, S, T, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, r, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, U, V, W, X, bD, bE, bF, bG, bH, bI int64
	var s, bJ, bK, bL, bM, bN, bO, bP, bQ, Y, bR, bS, bT, Z, w, aa int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, ab, d, b5, b6, ac, b7, b8, b9, ca, cb, cc, ad float64
	ae = m.G0
	b = ae - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+848)) < 131073 {
		goto f
	}
	Fn8678(m, b+848)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, l1, 2)
	a = m.M
	l = e + k
	b3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = b3
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto l
	}
	Fn10056(m, k)
	a = m.M
l:
	b4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	x = base.I32_trunc_sat_f64_u(b4)
	f = e + x
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ah) < 2 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = base.F64_convert_i32_u(x)
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	d = float64(1)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	y = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	if y != 1 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(d)
p:
	if 2147483646 < uint32(g) {
		goto g
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aj) <= uint32(g) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ak) <= uint32(g) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+al+g<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	if base.I32_wrap_i64(u) != 0 {
		I = u
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ab
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	Fn9424(m, b+800, b+528, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	I = aX
r:
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	v = I
	ac = b6
s:
	if v == 0 {
		goto h
	}
	if v != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto h
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	if y == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(h) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ao) <= uint32(h) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ap) <= uint32(h) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aq+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	if base.I32_wrap_i64(K) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ab
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	Fn9424(m, b+752, b+480, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	n = b + 768
j:
	q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	N = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = N
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = N
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto y
	}
	Fn10056(m, k)
	a = m.M
y:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	Fn9551(m, b+736, b+464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	au = Fn10129(m, b+448, 96600, 8)
	a = m.M
	if au != 0 {
		goto z
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	w = a8
A:
	if w == 0 {
		goto k
	}
	if w != 7 {
		goto B
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto k
	}
B:
	aL = Fn10113(m, t+5073, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aL)
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	Fn9892(m, b+688, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = base.F64_add(d, float64(1))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(ad, base.F64_convert_i32_u(aN)) != 0 {
		d = ad
		goto n
	}
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto C
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn10004(m, l0, b+16, b)
	a = m.M
D:
	m.G0 = b + 2896
	return
a:
	return
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto E
	}
	z = 0
F:
	g = z
	goto p
E:
	z = -1
	goto F
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	goto c
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	Fn9290(m, b+688, b+560, b+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = aU
	ac = b5
	goto s
q:
	if i&4398046511104 != 0 {
		A = b + 688
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	goto e
h:
	D = b + 784
	Fn9120(m, D, 2)
	a = m.M
	n = D
	goto j
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto G
	}
	B = 0
H:
	h = B
	goto v
G:
	B = -1
	goto H
i:
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	Fn9290(m, b+768, b+512, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = b + 768
	goto j
w:
	if j&4398046511104 != 0 {
		C = b + 688
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
z:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(b8))+12))
	if av == 0 {
		goto I
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	S = 4685364842360471552
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	Fn9303(m, b+688, b+432, b+416, 30562634)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	Fn9554(m, b+688, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
	ay = Fn10113(m, t+5071, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ay)
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	az = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(b9))+12))
	if az == 0 {
		goto J
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	Fn10157(m, b+704, b+384, 129848, 4513056)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	Fn9870(m, b+720, b+368, b+352, b+336)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
K:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	Fn9870(m, b+688, b+272, b+256, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
L:
	cb = *(*float64)(unsafe.Add(a, uint32(b)+688))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cb
	w = Z
	goto A
I:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	Fn9554(m, b+688, b+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	aF = Fn10113(m, t+5072, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aF)
	ca = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aG = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ca))+12))
	if aG == 0 {
		goto M
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn10157(m, b+688, b+208, 129848, 4513200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	Fn9870(m, b+688, b+192, b+176, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bI
N:
	o = Fn10049(m, ai, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	Fn10109(m, o, E, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(o)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	Fn9289(m, b+688, b+80, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto L
J:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	Fn8724(m, b+688, b+320, b+304, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	goto K
M:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn8724(m, b+688, b+144, b+128, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	goto N
C:
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto D
}
func Fn8620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK int32
	var c, d, aL, aM, e, f, aN, aO, g, h, aP, aQ, i, j, aR, aS int64
	var k, l, aT, aU, n, o, aV, aW, p, q, aX, aY, r, s, aZ, a0 int64
	var t, u, a1, a2, v, w, a3, a4, x, y, a5, a6, z, A, a7, a8 int64
	var B, C, a9, ba, D, E, bb, bc, F, G, bd, be, H, I, bf, bg int64
	var J, K, bh, bi, L, N, bj, bk, O, P, bl, bm, Q, R, bn, bo int64
	var S, T, bp, bq, U, V, br, bs, W, X, bt, bu, Y, Z, bv, bw int64
	var aa, ab, bx, by, ac, ad, bz, bA, bB, bC int64
	ae = m.G0
	b = ae - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+1264)) < 131073 {
		goto b
	}
	Fn8678(m, b+1264)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto c
	}
	c = 4693741402977206272
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	Fn9166(m, b+1248, b+816, 639608, b+800, 5481384, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	f = 4693754803275169792
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	Fn9166(m, b+1248, b+784, 641168, b+768, 5481456, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	h = 4694031536607985664
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	Fn9166(m, b+1248, b+752, 673384, b+736, 5481528, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	j = 4693662787895820288
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	Fn9166(m, b+1248, b+720, 630456, b+704, 5481600, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k
	l = 4694309300732952576
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	Fn9166(m, b+1248, b+688, 705720, b+672, 5481672, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = n
	o = 4694395200078872576
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = o
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	Fn9166(m, b+1248, b+656, 715720, b+640, 5481744, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p
	q = 4693892585826025472
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	Fn9166(m, b+1248, b+624, 657208, b+608, 5481816, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	s = 4693859600477192192
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = s
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	Fn9166(m, b+1248, b+592, 653368, b+576, 5481888, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	u = 4693836029696671744
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	Fn9166(m, b+1248, b+560, 650624, b+544, 5481960, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = v
	w = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = w
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	Fn9166(m, b+1248, b+528, 667408, b+512, 5482032, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = x
	y = 4694394993920442368
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = y
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	Fn9166(m, b+1248, b+496, 715696, b+480, 5482104, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	A = 4694010783326011392
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = A
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	Fn9166(m, b+1248, b+464, 670968, b+448, 5482176, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = B
	C = 4694006522718453760
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	Fn9166(m, b+1248, b+432, 670472, b+416, 5482248, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	E = 4694018479907405824
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	Fn9166(m, b+1248, b+400, 671864, b+384, 5482320, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	G = 4693886950828933120
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	Fn9166(m, b+1248, b+368, 656552, b+352, 5482392, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	I = 4693997383028047872
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	Fn9166(m, b+1248, b+336, 669408, b+320, 5482464, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	K = 4693343929523765248
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	Fn9166(m, b+1248, b+304, 593336, b+288, 5482536, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = L
	N = 4693368118779576320
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = N
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	Fn9166(m, b+1248, b+272, 596152, b+256, 5482608, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	P = 4693351213788299264
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = P
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn9166(m, b+1248, b+240, 594184, b+224, 5482680, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Q
	R = 4693364545366786048
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = R
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	Fn9166(m, b+1248, b+208, 595736, b+192, 5482752, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	T = 4692559359257870336
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn9166(m, b+1248, b+176, 513144, b+160, 5482824, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD == 0 {
		goto d
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	V = 4694303528296906752
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = V
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn9166(m, b+1248, b+144, 705048, b+128, 5482896, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	X = 4694321807677718528
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = X
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	Fn9166(m, b+1248, b+112, 707176, b+96, 5482968, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	Z = 4694371904176259072
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Z
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn9166(m, b+1248, b+80, 713008, b+64, 5483040, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	ab = 4693767447658889216
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	Fn9166(m, b+1248, b+48, 642640, b+32, 5483112, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	ad = 4694395406237302784
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	Fn9166(m, b+1248, b+16, 715744, b, 5483184, 1)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bC
		m.G0 = b + 3312
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, aG, aH, H, aI, q, l, I, r, s, d int32
	var J, aJ, aK, K, aL, aM, aN, aO, L, N, aP, aQ, k, n, aR, aS int32
	var aT, aU, aV, aW, aX, O, aY, t, o, P, u, v, e, Q, aZ, a0 int32
	var R, a1, a2, a3, a4, S, a5, a6, p, a7, a8, w, a9, x, ba int32
	var c, bb, bc, bd, be, bf, bg, bh, bi, y, T, U, V, bj, bk, W int64
	var X, f, bl, bm, g, Y, Z, bn, bo, aa, ab, bp, ac, bq, br, bs int64
	var ad, ae, af, ag, bt, bu, bv, bw, bx, by, bz, ah, ai, aj, j, ak int64
	var al, am, bA, bB, bC, bD, bE, bF, an, ao, bG, ap, bH, bI, bJ, bK int64
	var h, bL, bM, bN, bO, i, aq, ar, bP, bQ, as, at, bR, au, bS, av int64
	var aw, ax, ay, z, bT, bU, bV, A, bW, bX, bY, B int64
	var bZ, b0, C, az, b1, b2, D, aA, E, F, G float64
	aB = m.G0
	b = aB - 2800
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+688)) < 131073 {
		goto l
	}
	Fn8678(m, b+688)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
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
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	Fn10157(m, b+672, b+432, 139696, 4968168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	aF = Fn10129(m, b+416, 97744, 12)
	a = m.M
	if aF != 0 {
		goto r
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	aG = Fn10129(m, b+256, 104040, 13)
	a = m.M
	if aG == 0 {
		goto s
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn10157(m, b+2784, b+240, 130624, 4968384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	T = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	H = 0
	V = y & 4294967295
	if V == 72 {
		q = H
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn9115(m, b+2784, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn10116(m, b+208)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	q = base.I32_trunc_sat_f64_u(bZ)
t:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	I = base.I32_trunc_sat_f64_u(b0)
	r = l + I
	s = l + q
	d = H
u:
	if V != 72 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J <= d {
		goto m
	}
	if uint32(J) <= uint32(d) {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aJ) <= uint32(d) {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aK+d<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = f
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	if base.I32_wrap_i64(ab) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(I)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	Fn9424(m, b+2784, b+160, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
x:
	k = b + 576
	n = d + 1
d:
	ad = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn10157(m, b+2784, b+144, 139696, 4968456)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	aS = Fn10129(m, b+128, 596568, 6)
	a = m.M
	if aS == 0 {
		d = n
		goto u
	}
	x = 1
	A = 2
	F = float64(1)
n:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bW != 0 {
		goto y
	}
	if q == 0 {
		goto z
	}
y:
	Fn10117(m)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	Fn9116(m, b+2784, b+112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
z:
	if x != 0 {
		B = A
		G = F
		goto o
	}
A:
	B = 2
	G = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2800
	return
a:
	return
m:
	x = 0
	A = 0
	F = float64(0)
	goto n
r:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	Fn10157(m, b+656, b+400, 611128, 4968240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bG
	O = 0
	ap = ao & 4294967295
	if ap == 72 {
		t = O
		goto B
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	Fn9115(m, b+624, b+384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	Fn10116(m, b+368)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	t = base.I32_trunc_sat_f64_u(b1)
B:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	P = base.I32_trunc_sat_f64_u(b2)
	u = o + P
	v = o + t
	e = O
C:
	if ap != 72 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q <= e {
		goto p
	}
	if uint32(Q) <= uint32(e) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aZ) <= uint32(e) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(o+a0+e<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h
f:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	if base.I32_wrap_i64(at) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(P)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	bS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	Fn9424(m, b+576, b+320, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
F:
	p = e + 1
g:
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn10157(m, b+2784, b+304, 139696, 4968312)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	a8 = Fn10129(m, b+288, 596568, 6)
	a = m.M
	if a8 == 0 {
		e = p
		goto C
	}
	w = 1
	z = 2
	E = float64(1)
q:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bT != 0 {
		goto G
	}
	if t == 0 {
		goto H
	}
G:
	Fn10117(m)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	Fn9116(m, b+2784, b+272)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
H:
	if w != 0 {
		B = z
		G = E
		goto o
	}
	goto A
s:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn10157(m, b+640, b+96, 139696, 4968528)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bv&4294967167 != 67 {
		goto I
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bx
J:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4693599222379839488
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4681425292198150144
	Fn10143(m, b+608, 3, b+448)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = j
	ak = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9118(m, b+2784, b+64, b+48, b+32, b+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	Fn10015(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aa
	goto c
v:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	Fn9207(m, b+560, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aM) < 3 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aN) <= 2 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(l+aO)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(Z+-1) {
		goto L
	}
	C = float64(0)
	az = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(az, C)|base.F64_lt(az, C) != 1 {
		k = b + 560
		n = d
		goto d
	}
	x = 0
	A = 0
	F = C
	goto n
w:
	if f&4398046511104 != 0 {
		K = b + 2784
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
h:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	goto i
K:
	if g&4398046511104 != 0 {
		L = b + 496
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
L:
	N = b + 560
	if Z == 0 {
		k = N
		n = d
		goto d
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	aP = Fn10003(m, b+176)
	a = m.M
	if aP != 0 {
		goto m
	}
	k = N
	n = d
	goto d
I:
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	Fn9072(m, b+2784, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto J
p:
	w = 0
	z = 0
	E = float64(0)
	goto q
e:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = as
	goto f
D:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	Fn9207(m, b+2784, b+352)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a2) < 3 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a3) <= 2 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(o+a4)+16))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ar+-1) {
		goto N
	}
	D = float64(0)
	aA = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_gt(aA, D)|base.F64_lt(aA, D) != 1 {
		p = e
		goto g
	}
	w = 0
	z = 0
	E = D
	goto q
E:
	if h&4398046511104 != 0 {
		R = b + 2784
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
j:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	goto k
M:
	if i&4398046511104 != 0 {
		S = b + 528
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
N:
	if ar == 0 {
		p = e
		goto g
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	a5 = Fn10003(m, b+336)
	a = m.M
	if a5 != 0 {
		goto p
	}
	p = e
	goto g
}
