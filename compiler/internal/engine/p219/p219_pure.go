package p219

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p218"
	"unsafe"
)

func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, ay, y, n, az, aA, aB, z, o, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, A, aL, p, g, B, q, r, c int32
	var C, aM, aN, D, aO, aP, aQ, aR, aS, E, aT, i, aU, aV, aW, aX int32
	var aY, F, h, G, aZ, a0, j int32
	var d, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, H int64
	var I, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, J, K, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, L, N, bB, bC, bD, bE, bF int64
	var bG, O, bH, bI, bJ, bK, P, Q, R, S, T, U, bL, bM, s, V int64
	var W, X, bN, bO, Y, Z, e, bP, t, aa, bQ, bR, u, bS, bT, v int64
	var f, ab, ac, bU, bV, k, bW, bX, bY, ad, bZ, b0, ae, b1, b2, af int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, ag, co, cp, cq, cr, cs int64
	var ah, ai, aj, ak, al, am, ct, cu, cv, an, cw, w, x, ao, ap, l float64
	var aq, ar, cx, cy, cz float64
	as = m.G0
	b = as - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+896)) < 131073 {
		goto k
	}
	Fn8678(m, b+896)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	Fn10157(m, b+864, b+640, 139696, 6061056)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	Fn10157(m, b+832, b+624, 139696, 6061128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	Fn601(m, b+880, l1, b+608, b+592)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	Fn10157(m, b+848, b+576, 139696, 6061200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+880))
	H = *(*int64)(unsafe.Add(a, uint32(b)+856))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+848))
	I = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if I != 1 {
		goto p
	}
	if H != 1 {
		goto b
	}
	if base.F64_eq(ah, ai) != 0 {
		goto c
	}
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	Fn10157(m, b+2944, b+336, 592328, 6061488)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	R = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = T
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn8869(m, b+784, b+320, b+304, b+288)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	Fn10157(m, b+2944, b+272, 592328, 6061560)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = V
	A = 0
	X = s & 4294967295
	if X == 72 {
		p = A
		goto q
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	Fn9115(m, b+2944, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Fn10116(m, b+240)
	a = m.M
	ct = *(*float64)(unsafe.Add(a, uint32(b)+832))
	p = base.I32_trunc_sat_f64_u(ct)
q:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = base.I32_trunc_sat_f64_u(cu)
	q = g + B
	r = g + p
	c = A
l:
	if X != 72 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C <= c {
		goto g
	}
	if uint32(C) <= uint32(c) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aM) <= uint32(c) {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+aN+c<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	w = base.F64_reinterpret_i64(e)
	u = 1
m:
	i = c + 1
	l = w
	k = u
h:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bY
	Fn8778(m, b+688, b+128)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ad+-1) {
		goto t
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto n
	}
o:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn8871(m, b+2944, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		c = i
		goto l
	}
a:
	return
e:
	cr = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	m.G0 = b + 2960
	return
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	Fn10157(m, b+816, b+496, 139696, 6061272)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+880))
	J = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+816))
	K = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if K != 1 {
		goto u
	}
	if J != 1 {
		goto b
	}
	if base.F64_eq(aj, ak) != 0 {
		goto f
	}
	goto b
p:
	y = base.I32_wrap_i64(H)
	n = base.I32_wrap_i64(I)
	if n&-129 != 67 {
		goto v
	}
	if y&-129 == 67 {
		goto w
	}
v:
	if n != y {
		goto b
	}
	if n != 4 {
		goto x
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	az = Fn10146(m, b+560, b+544)
	a = m.M
	if az == 0 {
		goto c
	}
	goto b
x:
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(ai) {
		goto b
	}
	goto c
w:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	aA = Fn10130(m, b+528, b+512)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto c
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	Fn10157(m, b+2944, b+416, 592328, 6061344)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	Fn10157(m, b+800, b+400, 592328, 6061416)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	Fn586(m, b+2944, b+384, b+368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(O+-1) {
		goto y
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto b
	}
	j = l2
	goto e
u:
	z = base.I32_wrap_i64(J)
	o = base.I32_wrap_i64(K)
	if o&-129 != 67 {
		goto z
	}
	if z&-129 == 67 {
		goto A
	}
z:
	if o != z {
		goto b
	}
	if o != 4 {
		goto B
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	aC = Fn10146(m, b+480, b+464)
	a = m.M
	if aC == 0 {
		goto f
	}
	goto b
A:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	aD = Fn10130(m, b+448, b+432)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto f
B:
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(ak) {
		goto f
	}
	goto b
y:
	if O == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	aH = Fn10003(m, b+352)
	a = m.M
	if aH != 0 {
		j = l2
		goto e
	}
	goto b
g:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cd != 0 {
		goto C
	}
	if p == 0 {
		goto D
	}
C:
	Fn10117(m)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	Fn9116(m, b+2944, b+192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
D:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	F = 2
	Fn9120(m, b+2944, F)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	cx = *(*float64)(unsafe.Add(a, uint32(b)+832))
	h = g + base.I32_trunc_sat_f64_u(cx)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = cy
	cm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cm)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cz
	cn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cn)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if G != 0 {
		goto E
	}
	aZ = Fn10115(m, 888312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aZ)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	Fn9394(m, b+2944, b+176, 2602320, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = b + 832
	goto e
r:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bT
	Fn9207(m, b+2944, b+224)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	x = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aQ) < 3 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aR) <= 2 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+aS)+16))
	if f == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ac+-1) {
		goto G
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		i = c
		l = x
		k = v
		goto h
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(B)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	Fn9424(m, b+2944, b+144, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	w = cw
	u = bR
	goto m
s:
	if e&4398046511104 == 0 {
		goto H
	}
	D = b + 2944
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	an = cv
	t = bP
I:
	if base.I32_wrap_i64(t) != 0 {
		w = an
		u = t
		goto m
	}
	goto d
H:
	an = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	t = int64(uint64(e)>>43) & 255
	goto I
i:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	goto j
F:
	if f&4398046511104 != 0 {
		E = b + 704
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto j
G:
	if ac == 0 {
		i = c
		l = x
		k = v
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	aT = Fn10003(m, b+208)
	a = m.M
	if aT != 0 {
		goto g
	}
	i = c
	l = x
	k = v
	goto h
n:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	af = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn9303(m, b+768, b+96, b+80, -130334799)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	Fn9870(m, b+2944, b+64, b+48, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = i
	goto l
t:
	if ad == 0 {
		goto o
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	aU = Fn10003(m, b+112)
	a = m.M
	if aU == 0 {
		goto o
	}
	goto n
E:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(G)
	j = b + 832
	goto e
}
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ap, a, aq, ar, k, d, f, g, as, n, at, au, av, aw, e, o int32
	var p, ax, ay, az, c, q, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7 int32
	var h, r, a8, a9, ba, s, t, bb, bc, bd, be, u, bf, i, bg, bh int64
	var bi, bj, v, j, bk, w, bl, bm, x, bn, bo, l, bp, y, bq, z int64
	var A, B, C, br, bs, D, E, F, bt, bu, bv, G, H, I, bw, bx int64
	var by, J, K, L, bz, bA, bB, N, O, P, bC, bD, bE, Q, R, S int64
	var bF, bG, bH, T, U, V, bI, bJ, bK, W, X, Y, bL, bM, bN, Z int64
	var aa, ab, bO, bP, bQ, ac, ad, ae, bR, bS, bT, af, ag, ah, bU, bV int64
	var bW, ai, aj, ak, bX, bY, bZ, al, am, an, b0, b1, b2, b3, b4, b5 int64
	var b6, ao int64
	var b7, b8, b9, ca, cb float64
	ap = m.G0
	a = ap - 3440
	m.G0 = a
	if 33030144 <= uint32(a+1392) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aq-(a+1392)) < 131073 {
		goto b
	}
	Fn8678(m, a+1392)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = h
	k = 2
	d = Fn10114(m, l1, k)
	b = m.M
	Fn9120(m, a+1360, k)
	b = m.M
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	g = f + base.I32_trunc_sat_f64_u(b7)
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(k)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4607182418800017408
	as = 1
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(as)
	n = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[3])))
	if n != 0 {
		goto d
	}
	at = Fn10115(m, 450024)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(at)
	r = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = r
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ba
	Fn9394(m, a+1376, a+832, 2265576, a+816)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = t
	bb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = be
	Fn9304(m, a+1376, a+800, a+784, a+768)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = u
	bf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bf
	if base.I32_wrap_i64(u) == 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = i
	bg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = i
	Fn9166(m, a+1280, a+752, 450048, a+736, 3986160, 1)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 37
	e = f + d
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(o)
	p = f + o
	v = int64(*(*uint8)(unsafe.Add(b, uint32(p)+576)))
	b8 = *(*float64)(unsafe.Add(b, uint32(p)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = b8
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = v
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = j
	Fn9881(m, a+1344, a+720, a+704)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if w == 0 {
		goto c
	}
	if w != 7 {
		goto g
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		goto c
	}
g:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bm
	Fn10157(m, a+1376, a+688, 217552, 3986232)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	x = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(x)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = ca
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto h
	}
	Fn10056(m, d)
	b = m.M
h:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bo
	Fn10157(m, a+1280, a+672, 128408, 3986304)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = l
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bp
	cb = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(l)
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = cb
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, d)
	b = m.M
i:
	c = *(*int32)(unsafe.Add(b, _consts[4]))
	q = c + 3349
	aA = Fn10113(m, q, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(aA)
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = y
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bq
	Fn10157(m, a+1280, a+656, 376, 3987096)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = A
	B = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = C
	br = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = z
	Fn9136(m, a+1280, a+640, a+624, a+608, 0)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn10113(m, c+3351, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(aD)
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = D
	E = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = F
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bv
	Fn9430(m, a+1280, a+592, a+576, a+560)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn10113(m, c+3352, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(aF)
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = G
	H = 4691445141662072832
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = I
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = by
	Fn9430(m, a+1280, a+544, a+528, a+512)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn10113(m, c+3353, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(aH)
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = J
	K = 4688830915328081920
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = L
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bB
	Fn9430(m, a+1280, a+496, a+480, a+464)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn10113(m, c+3354, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(aJ)
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = N
	O = 4691477439816138752
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = P
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bE
	Fn9430(m, a+1280, a+448, a+432, a+416)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn10113(m, c+3355, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(aL)
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	R = 4691369137920802816
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = S
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bH
	Fn9430(m, a+1280, a+400, a+384, a+368)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn10113(m, c+3356, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(aN)
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = T
	U = 4691396075955683328
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = V
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bK
	Fn9430(m, a+1280, a+352, a+336, a+320)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn10113(m, c+3357, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(aP)
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = W
	X = 4691395801077776384
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Y
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bN
	Fn9430(m, a+1280, a+304, a+288, a+272)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn10113(m, c+3358, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(aR)
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Z
	aa = 4691378071452778496
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ab
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bQ
	Fn9430(m, a+1280, a+256, a+240, a+224)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, c+3359, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(aT)
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ac
	ad = 4691476890060324864
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ae
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bT
	Fn9430(m, a+1280, a+208, a+192, a+176)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn10113(m, c+3360, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(aV)
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = af
	ag = 4691478814205673472
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bW
	Fn9430(m, a+1280, a+160, a+144, a+128)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn10113(m, c+3361, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aX)
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ai
	aj = 4691479638839394304
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bZ
	Fn9430(m, a+1280, a+112, a+96, a+80)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn10113(m, c+3362, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(aZ)
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = al
	am = 4691480188595208192
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b2
	Fn9430(m, a+1280, a+64, a+48, a+32)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(a)+1336))
	if a1 == 6 {
		goto j
	}
	a2 = Fn10113(m, q, d)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(a2)
j:
	a3 = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if a3 == 0 {
		goto k
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b6
	Fn9166(m, a+1280, a+16, 450048, a, 3991920, 1)
	b = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		ao = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ao
		*(*int64)(unsafe.Add(b, uint32(l0))) = ao
		m.G0 = a + 3440
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(n)
	goto e
k:
	Fn10017(m, 42, 96824)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, g, h, f, d, q, r, s, t, c, i, u int32
	var e, v, w, j, x int32
	var y, z, k, A, B, C, D, E int64
	var F float64
	l = m.G0
	b = l - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = 2
	g = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[6]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if uint32(q) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = d + h
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = 72
	*(*uint8)(unsafe.Add(a, uint32(r+int32(uint32(d)>>4)))) = uint8(s)
	c = d
d:
	i = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	e = u + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	v = 0
	Fn10109(m, c, v, b+48)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	j = w + l1
	F = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = F
	k = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9878(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b))) = E
		Fn10112(m, c, 1, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
		m.G0 = b + 2144
		return
	}
b:
	return
c:
	t = Fn10019(m, h, 72)
	a = m.M
	c = t
	goto d
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aS, b, aT, aU, aV, F, c, j, aW, k, u, aX, G, H, I, aY int32
	var aZ, J, l, a0, n, v, a1, K, L, N, a2, a3, a4, a5, a6, a7 int32
	var a8, O, o, p, a9, q, w, ba, P, Q, R, bb, bc, bd, be, S int32
	var r, s, bf, t, x, bg, T, U, V, bh, bi, bj int32
	var d, W, bk, bl, bm, bn, bo, bp, bq, br, X, Y, Z, aa, ab, bs int64
	var y, ac, ad, ae, af, bt, z, A, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, ag, ah, bE, bF, bG, bH, bI, bJ, ai, bK, bL, aj, bM, bN int64
	var ak, al, bO, bP, am, bQ, bR, an, bS, bT, bU, bV, bW, bX, ao, ap int64
	var bY, bZ, B, aq, ar, b0, b1, as, at, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, au, av, aw, ax, cc, C, ay, az, aA, aB, cd, D, aC int64
	var aD, aE, aF, ce, E, aG, cf, cg, ch, ci, cj, ck, aH int64
	var aI, aJ, cl, cm, e, f, cn, co, aK, aL, aM, aN, aO, aP, aQ, aR float64
	var cp, cq, cr, cs, g, h, i float64
	aS = m.G0
	b = aS - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+672)) < 131073 {
		goto l
	}
	Fn8678(m, b+672)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(W+-1) {
		goto z
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l6)))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto m
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ai+-1) {
		goto A
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto c
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(an+-1) {
		goto B
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto o
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(B) == 0 {
		goto C
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	ar = 4684045978162954240
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn9166(m, b+640, b+112, 139696, b+96, 3345072, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn9166(m, b+608, b+80, 139872, b+64, 3345144, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	S = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 7 {
		goto D
	}
	s = S
E:
	if s == 0 {
		t = S
		goto F
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+6)))
	t = bf
F:
	if t == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(r+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(x)>>16) != t {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r+s)+12))
	T = r + bg
	U = x & 65535
	V = U << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b7
	cs = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cs
G:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = B + -1
	if 3 < uint64(av) {
		goto e
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	aw = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aw) {
		goto I
	}
	ax = aw
J:
	C = ax
q:
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto f
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	aA = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aA) {
		goto L
	}
	aB = aA
M:
	D = aB
r:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto g
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto N
	}
	aE = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aE) {
		goto O
	}
	aF = aE
P:
	E = aF
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = -536561674256176
	aG = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	cf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn9895(m, l0, b+32, b+16, b, 6, b+416)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
t:
	m.G0 = b + 2720
	return
a:
	return
m:
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bm == 7 {
		goto Q
	}
	j = F
R:
	if j == 0 {
		k = F
		goto S
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aW
S:
	if k == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(u)>>16) != k {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + aX
	H = u & 65535
	I = H << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	cm = *(*float64)(unsafe.Add(a, uint32(G+I+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cm
T:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto h
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	aa = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aa) {
		goto V
	}
	ab = aa
W:
	y = ab
v:
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto i
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	ae = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ae) {
		goto Y
	}
	af = ae
Z:
	z = af
w:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674256176
	A = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	Fn9895(m, b+656, b+368, b+352, b+336, 6, b+544)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	J = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto aa
	}
	l = J
ab:
	if l == 0 {
		n = J
		goto ac
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a0
ac:
	if n == 0 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(v)>>16) != n {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + a1
	L = v & 65535
	N = L << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	co = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = co
ad:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	Fn9870(m, b+608, b+304, b+288, b+272)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto t
z:
	if W == 0 {
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	aV = Fn10003(m, b+400)
	a = m.M
	if aV == 0 {
		goto n
	}
	goto m
Q:
	j = base.I32_trunc_sat_f64_u(cl)
	goto R
u:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	Fn9162(m, b+608, b+384, 244944, 3344856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto T
h:
	y = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto v
U:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
ae:
	bs = Fn9997(m, e)
	a = m.M
	y = bs
	goto v
V:
	ab = 9221120237041090560
	goto W
i:
	z = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto w
X:
	if base.F64_ge(f, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
af:
	bt = Fn9997(m, f)
	a = m.M
	z = bt
	goto w
Y:
	af = 9221120237041090560
	goto Z
aa:
	l = base.I32_trunc_sat_f64_u(cn)
	goto ab
x:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	Fn9162(m, b+608, b+320, 280536, 3344928)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto ad
j:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto t
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aj+-1) {
		goto ag
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto k
	}
	goto b
A:
	if ai == 0 {
		goto c
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	a4 = Fn10003(m, b+256)
	a = m.M
	if a4 != 0 {
		goto b
	}
	goto c
k:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9906(m, b+528, b+224, b+208)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(am+-1) {
		goto ah
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto b
	}
	goto j
ag:
	if aj == 0 {
		goto k
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	a5 = Fn10003(m, b+240)
	a = m.M
	if a5 != 0 {
		goto b
	}
	goto k
ah:
	if am == 0 {
		goto j
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	a7 = Fn10003(m, b+192)
	a = m.M
	if a7 == 0 {
		goto j
	}
	goto b
o:
	O = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto ai
	}
	p = O
aj:
	if p == 0 {
		q = O
		goto ak
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+6)))
	q = a9
ak:
	if q == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(o+q<<2&28)+uint32(_consts[13])))
	if int32(uint32(w)>>16) != q {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o+p)+12))
	P = o + ba
	Q = w & 65535
	R = Q << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	cq = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cq
al:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	Fn9881(m, b+608, b+144, b+128)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
B:
	if an == 0 {
		goto d
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	a8 = Fn10003(m, b+176)
	a = m.M
	if a8 == 0 {
		goto d
	}
	goto o
ai:
	p = base.I32_trunc_sat_f64_u(cp)
	goto aj
y:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	Fn9162(m, b+608, b+160, 227976, 3345000)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto al
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	s = base.I32_trunc_sat_f64_u(cr)
	goto E
p:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	Fn9162(m, b+608, b+48, 244944, 3345216)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto G
e:
	C = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto q
H:
	if base.F64_ge(g, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
am:
	cc = Fn9997(m, g)
	a = m.M
	C = cc
	goto q
I:
	ax = 9221120237041090560
	goto J
f:
	D = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto r
K:
	if base.F64_ge(h, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
an:
	cd = Fn9997(m, h)
	a = m.M
	D = cd
	goto r
L:
	aB = 9221120237041090560
	goto M
g:
	E = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto s
N:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
ao:
	ce = Fn9997(m, i)
	a = m.M
	E = ce
	goto s
O:
	aF = 9221120237041090560
	goto P
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aQ, b, aR, aS, n, o, p, aT, aU, aV, aW, aX, H, aY, aZ, a0 int32
	var a1, a2, a3, I, J, K, a4, a5, a6, a7, L, N, a8, a9, ba, bb int32
	var O, P, bc, Q, R, S, T, U, bd, be, V, W, X, Y, Z, bf int32
	var bg, aa, ab, bh, bi, bj, bk, bl, bm, bn, bo int32
	var d, bp, bq, br, w, bs, bt, bu, bv, bw, bx, by, bz, i, bA, ac int64
	var bB, bC, ad, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, q, bN, bO int64
	var bP, bQ, bR, x, ae, af, bS, bT, bU, bV, bW, bX, ag, ah, bY, bZ int64
	var b0, b1, b2, b3, ai, aj, b4, b5, b6, b7, ak, r, b8, b9, ca, al int64
	var cb, cc, am, an, cd, ce, ao, s, cf, cg, ch, ap, ci, cj, aq, ar int64
	var ck, cl, cm, cn, co, cp, cq, cr int64
	var e, c, cs, ct, y, cu, cv, j, as, z, at, au, av, k, cw, cx float64
	var cy, cz, aw, t, cA, A, cB, ax, f, ay, B, az, aA, aB, aC, cC float64
	var l, aD, C, aE, aF, g, aG, D, aH, cD, cE, h, aI, E, aJ, aK float64
	var u, aL, cF, F, aM, cG, aN, aO, v, G, aP float64
	_, _ = aT, a1
	aQ = m.G0
	b = aQ - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+832)) < 131073 {
		goto h
	}
	Fn8678(m, b+832)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + l1
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aT = base.B2i32(p != 72)
	e = float64(1)
	c = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	if p != 72 {
		goto o
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l4)))
	aU = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(cs))))
	y = base.F64_convert_i32_u(aU)
	w = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w
	if w != 1 {
		goto q
	}
	if base.F64_lt(c, y) != 0 {
		goto i
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	G = float64(0)
	if base.F64_gt(e, G)|base.F64_lt(e, G) != 0 {
		goto s
	}
	aP = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aP
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto u
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn10004(m, l0, b+512, b+496)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	Fn9872(m, b+2880, b+560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	y = ct
	w = br
	goto p
i:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c
	if p != 195 {
		goto c
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = n + base.I32_trunc_sat_f64_u(cu)
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(c, base.F64_convert_i32_s(aY)) == 0 {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aZ)
v:
	i = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	a1 = base.B2i32(i&4294967295 != 4)
	if i&4294967295 != 4 {
		goto w
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	ad = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	Fn9070(m, b+784, 6, b+432, b+416)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+784))
	av = cv
x:
	if base.F64_ne(av, float64(55296)) != 0 {
		u = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	k = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	if p != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(l4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(cw))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(a4)
z:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bH != 1 {
		goto j
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bI != 1 {
		goto j
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+768))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_lt(cx, cy) != 0 {
		goto k
	}
	u = c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	aL = float64(0)
	if base.F64_gt(e, aL)|base.F64_lt(e, aL) != 1 {
		goto A
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(o)+80)))
	cF = *(*float64)(unsafe.Add(a, uint32(o)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cF
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	Fn9870(m, b+656, b+176, b+160, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(al+-1) {
		goto B
	}
	F = float64(0)
	aM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(aM, F)|base.F64_lt(aM, F) != 1 {
		goto e
	}
	v = F
f:
	e = v
	c = base.F64_add(u, float64(1))
	goto n
q:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	aW = Fn10149(m, b+544, b+528)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != -1 {
		goto r
	}
	goto i
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	Fn9869(m, b+768, b+480, b+464)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto v
w:
	if i == 1 {
		I = b + 800
		goto C
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	Fn9067(m, b+2880, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	I = b + 2880
C:
	j = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	au = base.F64_convert_i32_u(K & 64512)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = au
	av = au
	goto x
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		J = 0
		goto F
	}
	as = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), as)), j)
	if base.F64_lt(z, float64(0)) != 0 {
		goto G
	}
	at = z
H:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
F:
	K = J
	goto E
G:
	at = base.F64_add(z, as)
	goto H
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	Fn9872(m, b+752, b+400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto z
k:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	if q == 0 {
		goto l
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = base.I32_trunc_sat_f64_u(cz)
	if q != 7 {
		goto I
	}
	if L == 0 {
		goto l
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = k
	if base.I32_wrap_i64(q) != 195 {
		goto g
	}
	if base.F64_ge(k, float64(0)) == 0 {
		goto g
	}
	N = n + L
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.F64_lt(k, base.F64_convert_i32_s(a8)) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(k))+4)))
	aw = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aw
	A = aw
	P = 0
J:
	ax = A
	Q = P
	f = A
K:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
M:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	aA = base.F64_convert_i32_u(S & 64512)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aA
	T = 0
	aB = ax
	U = Q
	aC = aA
N:
	if base.F64_ne(aC, float64(56320)) != 0 {
		goto O
	}
	if i&4294967295 != 4 {
		goto P
	}
	ag = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn9070(m, b+2880, 6, b+256, b+240)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	cC = *(*float64)(unsafe.Add(a, uint32(b)+752))
	g = cC
Q:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
S:
	if T == 0 {
		goto T
	}
	ai = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn9070(m, b+2880, 6, b+208, b+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aK = cD
U:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(base.F64_add(base.F64_convert_i32_s(Z<<10), float64(65536)), aK)
O:
	u = k
	goto d
j:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	a6 = Fn10149(m, b+384, b+368)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != -1 {
		u = c
		goto d
	}
	goto k
V:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	Fn9067(m, b+2880, b+320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	ax = t
	Q = 1
	f = cB
	goto K
g:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	Fn9869(m, b+2880, b+352, b+336)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	t = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = t
	if base.I32_wrap_i64(x) != 4 {
		goto W
	}
	ae = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn9070(m, b+2880, 6, b+304, b+288)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bV
	O = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+768))
	T = O
	aB = t
	U = O
	aC = cA
	goto N
W:
	if x != 1 {
		goto V
	}
	A = t
	P = 0
	goto J
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		R = 0
		goto X
	}
	ay = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ay)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto Y
	}
	az = B
Z:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
X:
	S = R
	goto M
Y:
	az = base.F64_add(B, ay)
	goto Z
P:
	if i == 1 {
		V = b + 800
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn9067(m, b+2880, b+272)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	V = b + 2880
aa:
	l = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	aF = base.F64_convert_i32_u(X & 1023)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aF
	g = aF
	goto Q
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		W = 0
		goto ad
	}
	aD = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aD)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ae
	}
	aE = C
af:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
ad:
	X = W
	goto ac
ae:
	aE = base.F64_add(C, aD)
	goto af
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		Y = 0
		goto ag
	}
	aG = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aG)), g)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ah
	}
	aH = D
ai:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
ag:
	Z = Y
	goto S
ah:
	aH = base.F64_add(D, aG)
	goto ai
T:
	if U == 0 {
		h = aB
		goto aj
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	Fn9067(m, b+2880, b+224)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	h = cE
aj:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
al:
	aK = base.F64_convert_i32_u(ab & 1023)
	goto U
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aa = 0
		goto am
	}
	aI = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aI)), h)
	if base.F64_lt(E, float64(0)) != 0 {
		goto an
	}
	aJ = E
ao:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
am:
	ab = aa
	goto al
an:
	aJ = base.F64_add(E, aI)
	goto ao
A:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(o)+96)))
	cG = *(*float64)(unsafe.Add(a, uint32(o)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cG
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	Fn9870(m, b+608, b+80, b+64, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ap+-1) {
		goto ap
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		v = e
		goto f
	}
m:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		goto aq
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj == 0 {
		goto ar
	}
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
B:
	if al == 0 {
		goto e
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	bi = Fn10003(m, b+128)
	a = m.M
	if bi != 0 {
		v = float64(0)
		goto f
	}
	goto e
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ap:
	if ap == 0 {
		goto m
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	bl = Fn10003(m, b+32)
	a = m.M
	if bl != 0 {
		v = e
		goto f
	}
	goto m
aq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
s:
	aP = G
	goto t
u:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto b
}
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aQ, b, aR, aS, n, o, p, aT, aU, aV, aW, aX, H, aY, aZ, a0 int32
	var a1, a2, a3, I, J, K, a4, a5, a6, a7, L, N, a8, a9, ba, bb int32
	var O, P, bc, Q, R, S, T, U, bd, be, V, W, X, Y, Z, bf int32
	var bg, aa, ab, bh, bi, bj, bk, bl, bm, bn, bo int32
	var d, bp, bq, br, w, bs, bt, bu, bv, bw, bx, by, bz, i, bA, ac int64
	var bB, bC, ad, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, q, bN, bO int64
	var bP, bQ, bR, x, ae, af, bS, bT, bU, bV, bW, bX, ag, ah, bY, bZ int64
	var b0, b1, b2, b3, ai, aj, b4, b5, b6, b7, ak, r, b8, b9, ca, al int64
	var cb, cc, am, an, cd, ce, ao, s, cf, cg, ch, ap, ci, cj, aq, ar int64
	var ck, cl, cm, cn, co, cp, cq, cr int64
	var e, c, cs, ct, y, cu, cv, j, as, z, at, au, av, k, cw, cx float64
	var cy, cz, aw, t, cA, A, cB, ax, f, ay, B, az, aA, aB, aC, cC float64
	var l, aD, C, aE, aF, g, aG, D, aH, cD, cE, h, aI, E, aJ, aK float64
	var u, aL, cF, F, aM, cG, aN, aO, v, G, aP float64
	_, _ = aT, a1
	aQ = m.G0
	b = aQ - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+832)) < 131073 {
		goto h
	}
	Fn8678(m, b+832)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + l1
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aT = base.B2i32(p != 72)
	e = float64(1)
	c = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	if p != 72 {
		goto o
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l4)))
	aU = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(cs))))
	y = base.F64_convert_i32_u(aU)
	w = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w
	if w != 1 {
		goto q
	}
	if base.F64_lt(c, y) != 0 {
		goto i
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	G = float64(0)
	if base.F64_gt(e, G)|base.F64_lt(e, G) != 0 {
		goto s
	}
	aP = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aP
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto u
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn10004(m, l0, b+512, b+496)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	Fn9872(m, b+2880, b+560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	y = ct
	w = br
	goto p
i:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c
	if p != 195 {
		goto c
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = n + base.I32_trunc_sat_f64_u(cu)
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(c, base.F64_convert_i32_s(aY)) == 0 {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aZ)
v:
	i = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	a1 = base.B2i32(i&4294967295 != 4)
	if i&4294967295 != 4 {
		goto w
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	ad = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	Fn9070(m, b+784, 6, b+432, b+416)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+784))
	av = cv
x:
	if base.F64_ne(av, float64(55296)) != 0 {
		u = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	k = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = k
	if p != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(l4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(cw))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(a4)
z:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bH != 1 {
		goto j
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bI != 1 {
		goto j
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+768))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_lt(cx, cy) != 0 {
		goto k
	}
	u = c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	aL = float64(0)
	if base.F64_gt(e, aL)|base.F64_lt(e, aL) != 1 {
		goto A
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(o)+80)))
	cF = *(*float64)(unsafe.Add(a, uint32(o)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cF
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	Fn9870(m, b+656, b+176, b+160, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(al+-1) {
		goto B
	}
	F = float64(0)
	aM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(aM, F)|base.F64_lt(aM, F) != 1 {
		goto e
	}
	v = F
f:
	e = v
	c = base.F64_add(u, float64(1))
	goto n
q:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	aW = Fn10149(m, b+544, b+528)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != -1 {
		goto r
	}
	goto i
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	Fn9869(m, b+768, b+480, b+464)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto v
w:
	if i == 1 {
		I = b + 800
		goto C
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	Fn9067(m, b+2880, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	I = b + 2880
C:
	j = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
E:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	au = base.F64_convert_i32_u(K & 64512)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = au
	av = au
	goto x
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		J = 0
		goto F
	}
	as = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), as)), j)
	if base.F64_lt(z, float64(0)) != 0 {
		goto G
	}
	at = z
H:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
F:
	K = J
	goto E
G:
	at = base.F64_add(z, as)
	goto H
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	Fn9872(m, b+752, b+400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto z
k:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	if q == 0 {
		goto l
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+768))
	L = base.I32_trunc_sat_f64_u(cz)
	if q != 7 {
		goto I
	}
	if L == 0 {
		goto l
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = k
	if base.I32_wrap_i64(q) != 195 {
		goto g
	}
	if base.F64_ge(k, float64(0)) == 0 {
		goto g
	}
	N = n + L
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.F64_lt(k, base.F64_convert_i32_s(a8)) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(k))+4)))
	aw = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aw
	A = aw
	P = 0
J:
	ax = A
	Q = P
	f = A
K:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
M:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	aA = base.F64_convert_i32_u(S & 64512)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aA
	T = 0
	aB = ax
	U = Q
	aC = aA
N:
	if base.F64_ne(aC, float64(56320)) != 0 {
		goto O
	}
	if i&4294967295 != 4 {
		goto P
	}
	ag = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn9070(m, b+2880, 6, b+256, b+240)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	cC = *(*float64)(unsafe.Add(a, uint32(b)+752))
	g = cC
Q:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
S:
	if T == 0 {
		goto T
	}
	ai = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn9070(m, b+2880, 6, b+208, b+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aK = cD
U:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(base.F64_add(base.F64_convert_i32_s(Z<<10), float64(65536)), aK)
O:
	u = k
	goto d
j:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	a6 = Fn10149(m, b+384, b+368)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != -1 {
		u = c
		goto d
	}
	goto k
V:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	Fn9067(m, b+2880, b+320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	ax = t
	Q = 1
	f = cB
	goto K
g:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	Fn9869(m, b+2880, b+352, b+336)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	t = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = t
	if base.I32_wrap_i64(x) != 4 {
		goto W
	}
	ae = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn9070(m, b+2880, 6, b+304, b+288)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bV
	O = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+768))
	T = O
	aB = t
	U = O
	aC = cA
	goto N
W:
	if x != 1 {
		goto V
	}
	A = t
	P = 0
	goto J
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		R = 0
		goto X
	}
	ay = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ay)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto Y
	}
	az = B
Z:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
X:
	S = R
	goto M
Y:
	az = base.F64_add(B, ay)
	goto Z
P:
	if i == 1 {
		V = b + 800
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn9067(m, b+2880, b+272)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	V = b + 2880
aa:
	l = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	aF = base.F64_convert_i32_u(X & 1023)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aF
	g = aF
	goto Q
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		W = 0
		goto ad
	}
	aD = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aD)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ae
	}
	aE = C
af:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
ad:
	X = W
	goto ac
ae:
	aE = base.F64_add(C, aD)
	goto af
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		Y = 0
		goto ag
	}
	aG = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aG)), g)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ah
	}
	aH = D
ai:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
ag:
	Z = Y
	goto S
ah:
	aH = base.F64_add(D, aG)
	goto ai
T:
	if U == 0 {
		h = aB
		goto aj
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	Fn9067(m, b+2880, b+224)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	h = cE
aj:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
al:
	aK = base.F64_convert_i32_u(ab & 1023)
	goto U
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aa = 0
		goto am
	}
	aI = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aI)), h)
	if base.F64_lt(E, float64(0)) != 0 {
		goto an
	}
	aJ = E
ao:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
am:
	ab = aa
	goto al
an:
	aJ = base.F64_add(E, aI)
	goto ao
A:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(o)+96)))
	cG = *(*float64)(unsafe.Add(a, uint32(o)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cG
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	Fn9870(m, b+608, b+80, b+64, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ap+-1) {
		goto ap
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		v = e
		goto f
	}
m:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		goto aq
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj == 0 {
		goto ar
	}
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
B:
	if al == 0 {
		goto e
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	bi = Fn10003(m, b+128)
	a = m.M
	if bi != 0 {
		v = float64(0)
		goto f
	}
	goto e
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ap:
	if ap == 0 {
		goto m
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	bl = Fn10003(m, b+32)
	a = m.M
	if bl != 0 {
		v = e
		goto f
	}
	goto m
aq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
s:
	aP = G
	goto t
u:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto b
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var V, a, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, o, p, q int32
	var ah, ai, aj, r, ak, al, am, an, ao, d, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var c, s, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, j int64
	var aV, aW, k, aX, aY, aZ, a0, a1, t, a2, a3, a4, f, a5, a6, a7 int64
	var a8, u, v, a9, ba, bb, bc, w, bd, x, y, be, bf, bg, z, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, A int64
	var B, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, l, n, bW, bX, bY int64
	var bZ, C, D, E, F, i, b0, b1, b2, b3, G, H, e, I, J, K int64
	var L, b4, b5 int64
	var b6, b7, N, O, P, b8, g, Q, R, S, T, U, b9, ca, cb float64
	V = m.G0
	a = V - 3280
	m.G0 = a
	if 33030144 <= uint32(a+1200) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(W-(a+1200)) < 131073 {
		goto d
	}
	Fn8678(m, a+1200)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if s == c {
		goto e
	}
	if s != 7 {
		goto m
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b6) == 0 {
		goto e
	}
m:
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aJ
	Fn10157(m, a+3264, a+752, 471752, 4264728)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	aL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aM
	Fn10157(m, a+1168, a+736, 136600, 4264800)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn10157(m, a+1136, a+720, 318152, 4264872)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aU
	Fn10157(m, a+3264, a+704, 214592, 4264944)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = j
	N = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = N
	if j == 0 {
		goto f
	}
	if j != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto f
	}
n:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aW
	Fn10157(m, a+3264, a+688, 111736, 4265016)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = k
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aX
	if 1 < uint64(k+-1) {
		goto o
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto g
	}
h:
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = H
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e
	I = 7
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = I
	J = 4691852098403303424
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	L = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	Fn9118(m, a+880, a+64, a+48, a+32, a+16)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = b5
	Fn10015(m, a)
	b = m.M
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
	Fn10017(m, 42, 96824)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(l0))) = G
	m.G0 = a + 3280
	return
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(l1)
	ao = *(*int32)(unsafe.Add(b, _consts[1]))
	d = ao + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	b9 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bd
	Fn10157(m, a+1056, a+544, 128816, 4265160)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	Fn10157(m, a+1024, a+528, 182800, 4265232)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bf
	ca = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = ca
	cb = *(*float64)(unsafe.Add(b, uint32(d)+56))
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bg
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	bh = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bh
	Fn10157(m, a+960, a+512, 128816, 4265304)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bj
	Fn10157(m, a+944, a+496, 183536, 4265376)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bp
	Fn9870(m, a+928, a+480, a+464, a+448)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = br
	Fn10157(m, a+912, a+432, 268120, 4265448)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	bs = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bB
	Fn9924(m, a+896, a+416, a+400, a+384, a+368, a+352, a+336)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bH
	Fn9870(m, a+1072, a+320, a+304, a+288)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bL
	Fn10157(m, a+3264, a+272, 214592, 4265520)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	Fn10157(m, a+3264, a+256, 434784, 4265592)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bN
	az = *(*int32)(unsafe.Add(b, uint32(a)+1176))
	if az == 0 {
		goto p
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bR
	Fn9166(m, a+1040, a+240, 434784, a+224, 4265664, 1)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aK
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = b7
	bS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bV
	Fn10157(m, a+3264, a+208, 455472, 4265736)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	bW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	Fn9870(m, a+3264, a+192, a+176, a+160)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = D
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	Fn9878(m, a+1008, a+144, a+128)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b3
	Fn9870(m, a+3264, a+112, a+96, a+80)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
q:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	am = Fn10149(m, a+576, a+560)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 1 {
		goto c
	}
	goto i
j:
	if base.F64_gt(U, float64(0)) != 0 {
		goto i
	}
	goto c
r:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a8
	Fn9872(m, a+3264, a+592)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	u = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = 0
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = v
	if u != v {
		goto q
	}
	U = T
	goto j
k:
	ak = *(*int32)(unsafe.Add(b, uint32(r+base.I32_trunc_sat_f64_u(S))))
	U = base.F64_convert_i32_u(ak)
	goto j
l:
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = f
	if base.I32_wrap_i64(f) != 72 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(b, _consts[1]))
	r = aj
	S = g
	goto k
f:
	Fn10017(m, 42, 96968)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a1
	Fn10157(m, a+3264, a+656, 368, 4265088)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = b8
	t = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = t
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = t
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a4
	Fn9900(m, a+3264, a+640, a+624)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	f = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = g
	if 1 < uint64(f+-1) {
		goto s
	}
	Q = float64(0)
	if base.F64_gt(g, Q)|base.F64_lt(g, Q) != 1 {
		goto b
	}
	goto l
o:
	if k == 0 {
		goto h
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aZ
	ad = Fn10003(m, a+672)
	b = m.M
	if ad == 0 {
		goto h
	}
	goto g
b:
	o = 0
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	q = Fn10106(m, o, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p+q))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 72
	R = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = R
	r = p
	S = R
	goto k
s:
	if f == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a6
	ag = Fn10003(m, a+608)
	b = m.M
	if ag != 0 {
		goto l
	}
	goto b
	goto b
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, as, d, i, c, at, au, av, j, k, aw int32
	var ax, ay, f, az, aA, aB, aC, aD, aE, l, aF, aG, aH, aI, n, aJ int32
	var aK, aL, o, aM, aN, aO, aP, p, aQ, aR, aS, q, aT, aU, aV, r int32
	var aW, aX, aY, s, aZ, a0, a1, a2, a3, a4, t, a5, a6, a7, a8 int32
	var e, u, a9, ba, v, w, bb, bc, bd, be, x, bf, bg, y, z, bh int64
	var bi, A, B, bj, bk, C, D, bl, bm, E, F, bn, bo, G, H, bp int64
	var bq, I, J, br, bs, K, L, bt, bu, N, O, bv, bw, P, Q, bx int64
	var by, R, S, bz, bA, T, U, bB, bC, V, W, bD, bE, X, Y, bF int64
	var bG, Z, aa, bH, bI, ab, ac, bJ, bK, ad, bL, bM, bN, bO, ae, bP int64
	var bQ, af, ag, ah, bR, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, ai, aj, b6, b7 int64
	var ak, al, b8, b9, h, am, ca float64
	an = m.G0
	b = an - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+1184)) < 131073 {
		goto h
	}
	Fn8678(m, b+1184)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(u+-1) {
		goto j
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto f
	}
k:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = be
	Fn10157(m, b+1168, b+752, 97528, 2645016)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if d|128 != 195 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	c = i + base.I32_trunc_sat_f64_u(b8)
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	switch at + -7 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 15:
		goto t
	}
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto u
	}
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 3232
	return
c:
	return
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto v
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
j:
	if u == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ba
	aq = Fn10003(m, b+768)
	a = m.M
	if aq != 0 {
		goto k
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(ag == 0) == 0 {
		goto w
	}
	h = float64(1)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = h
	am = float64(0)
	if base.F64_gt(h, am)|base.F64_lt(h, am) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	t = i + l1
	ca = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ca
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	Fn10157(m, b+1120, b+160, 6328, 2645160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	Fn9876(m, b+800, b+144, b+128, b+112, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bZ
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto z
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
A:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ae
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	af = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	a4 = Fn10130(m, b+224, b+208)
	a = m.M
	if a4 == 0 {
		goto a
	}
	goto b
B:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	ad = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	a1 = Fn10130(m, b+480, b+464)
	a = m.M
	if a1 == 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	Fn10157(m, b+1152, b+448, 98312, 2645088)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	a3 = Fn10129(m, b+432, 102240, 13)
	a = m.M
	if a3 != 0 {
		goto b
	}
	goto a
s:
	if d != 195 {
		goto C
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aX
D:
	if s != 74 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	Z = 4681908527558557696
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	aZ = Fn10130(m, b+736, b+720)
	a = m.M
	if aZ != 0 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bI
	ab = 4681910176825999360
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	a0 = Fn10130(m, b+704, b+688)
	a = m.M
	if a0 == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto E
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aU
F:
	if r != 74 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	X = 4681907428046929920
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	aW = Fn10130(m, b+672, b+656)
	a = m.M
	if aW == 0 {
		goto a
	}
	goto b
t:
	if d != 195 {
		goto G
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aR
H:
	if q != 74 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	V = 4681905229023674368
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	aT = Fn10130(m, b+640, b+624)
	a = m.M
	if aT == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto I
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aO
J:
	if p != 74 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	T = 4681761193000435712
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	aQ = Fn10130(m, b+608, b+592)
	a = m.M
	if aQ == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aK
L:
	if o != 74 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	P = 4681901930488791040
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	aM = Fn10130(m, b+576, b+560)
	a = m.M
	if aM != 0 {
		goto b
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	R = 4681903579756232704
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	aN = Fn10130(m, b+544, b+528)
	a = m.M
	if aN == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto M
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aH
N:
	if n != 74 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	N = 4681900830977163264
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	aJ = Fn10130(m, b+512, b+496)
	a = m.M
	if aJ == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto O
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = aD
P:
	switch l&65535 + -74 {
	case 0:
		goto Q
	default:
		goto a
	case 4:
		goto R
	case 6:
		goto B
	}
q:
	if d != 195 {
		goto S
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = ax
T:
	switch base.I32_rotl(f+-66, int32(31)) {
	case 0:
		goto i
	case 1:
		goto e
	default:
		goto a
	case 4:
		goto g
	case 6:
		goto U
	}
p:
	if d != 195 {
		goto V
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = au
W:
	k = j & 65535
	if k == 66 {
		goto A
	}
	if k != 83 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	y = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	aw = Fn10130(m, b+192, b+176)
	a = m.M
	if aw == 0 {
		goto a
	}
	goto b
V:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = av
	goto W
S:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = ay
	goto T
e:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = F
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	G = 4681583072116736000
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	aC = Fn10130(m, b+256, b+240)
	a = m.M
	if aC == 0 {
		goto a
	}
	goto b
g:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	E = 4681899181709721600
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aB = Fn10130(m, b+288, b+272)
	a = m.M
	if aB != 0 {
		goto b
	}
	if f != 68 {
		goto a
	}
	goto e
i:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = B
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	C = 4681517101419069440
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	aA = Fn10130(m, b+320, b+304)
	a = m.M
	if aA != 0 {
		goto b
	}
	if f == 68 {
		goto e
	}
	if f != 74 {
		goto a
	}
	goto g
U:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	A = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	az = Fn10130(m, b+352, b+336)
	a = m.M
	if az != 0 {
		goto b
	}
	switch f + -66 {
	case 0:
		goto i
	case 1:
		goto a
	case 2:
		goto e
	default:
	}
	if f == 74 {
		goto g
	}
	goto a
O:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aE
	goto P
Q:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	br = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	K = 4681768339826016256
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	aG = Fn10130(m, b+416, b+400)
	a = m.M
	if aG == 0 {
		goto a
	}
	goto b
R:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	I = 4681767240314388480
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aF = Fn10130(m, b+384, b+368)
	a = m.M
	if aF == 0 {
		goto a
	}
	goto b
M:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aI
	goto N
K:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aL
	goto L
I:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aP
	goto J
G:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aS
	goto H
E:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = aV
	goto F
C:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aY
	goto D
w:
	b9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = base.F64_convert_i32_u(base.B2i32(ag == 7) & base.B2i32(base.I32_trunc_sat_f64_u(b9) == 0))
	goto x
z:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn4129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, G, c, f, aI, g, u, aJ, H, I, J, aK, aL int32
	var aM, K, L, N, O, h, aN, i, v, aO, P, Q, R, aP, aQ, S int32
	var j, aR, k, w, aS, T, U, V, aT, aU, aV, W, l, aW, n, x int32
	var aX, X, Y, Z, aY, aZ, aa, o, a0, p, y, a1, ab, ac, ad, a2 int32
	var a3, a4, a5, ae, q, a6, r, z, a7, af, ag, ah, a8, ai, a9, ba int32
	var bb, aj, s, bc, t, A, bd, ak, al, am, be, an, bf, bg int32
	var d, bh, bi, bj, bk, B, bl, ao, ap, bm, bn, bo, bp, bq, br, bs int64
	var bt, aq, ar, as, at, au, av, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, aw, ax, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ay, az, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, C, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, D, aA, aB, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, e, aC, E, aD, F, aE, cL, cM, cN, cO, cP, cQ, cR float64
	var cS, cT, cU, cV, cW float64
	aF = m.G0
	b = aF - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto j
	}
	f = G
k:
	if f == 0 {
		g = G
		goto l
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aI
l:
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(u)>>16) != g {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	H = c + aJ
	I = u & 65535
	J = I << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	cJ = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cJ
m:
	B = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bl
	if base.I32_wrap_i64(B) != 4 {
		goto n
	}
	ao = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	Fn9070(m, b+688, 6, b+560, b+544)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+688))
	F = cK
o:
	aE = float64(0)
	if base.F64_gt(F, aE)|base.F64_lt(F, aE) != 0 {
		goto p
	}
	O = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto q
	}
	h = O
r:
	if h == 0 {
		i = O
		goto s
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aN
s:
	if i == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(v)>>16) != i {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + aO
	Q = v & 65535
	R = Q << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = br
	cM = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cM
t:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	as = 4687647428499734528
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn9933(m, b+688, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if by == 7 {
		goto u
	}
	j = S
v:
	if j == 0 {
		k = S
		goto w
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aR
w:
	if k == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[16])))
	if int32(uint32(w)>>16) != k {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + aS
	U = w & 65535
	V = U << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	cO = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cO
x:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	Fn10157(m, b+768, b+240, 45288, 3334128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	ax = 4688758759877509120
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	Fn9933(m, b+688, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 7 {
		goto y
	}
	l = W
z:
	if l == 0 {
		n = W
		goto A
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aW
A:
	if n == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(x)>>16) != n {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + aX
	Y = x & 65535
	Z = Y << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bP
	cQ = *(*float64)(unsafe.Add(a, uint32(X+Z+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cQ
B:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	Fn10157(m, b+688, b+128, 45288, 3334272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bX
	aa = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto C
	}
	o = aa
D:
	if o == 0 {
		p = aa
		goto E
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a0
E:
	if p == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[18])))
	if int32(uint32(y)>>16) != p {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + a1
	ac = y & 65535
	ad = ac << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	cS = *(*float64)(unsafe.Add(a, uint32(ab+ad+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cS
F:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn10157(m, b+736, b+96, 245768, 3334416)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	Fn10157(m, b+720, b+80, 45288, 3334488)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	Fn9933(m, b+688, b+64, b+48, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
G:
	m.G0 = b + 2880
	return
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(cI)
	goto k
c:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	Fn9162(m, b+688, b+592, 244056, 3333912)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto m
n:
	if B == 1 {
		K = b + 816
		goto H
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	Fn9067(m, b+688, b+576)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = b + 688
H:
	e = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
J:
	F = base.F64_convert_i32_u(N & 1024)
	goto o
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		L = 0
		goto K
	}
	aC = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aC)), e)
	if base.F64_lt(E, float64(0)) != 0 {
		goto L
	}
	aD = E
M:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
K:
	N = L
	goto J
L:
	aD = base.F64_add(E, aC)
	goto M
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ch
	ae = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ci == 7 {
		goto O
	}
	q = ae
P:
	if q == 0 {
		r = ae
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a6
Q:
	if r == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[19])))
	if int32(uint32(z)>>16) != r {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + a7
	ag = z & 65535
	ah = ag << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	ai = af + ah + z&65528 + 8
	C = cj
R:
	cU = *(*float64)(unsafe.Add(a, uint32(ai)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	Fn9870(m, b+704, b+512, b+496, b+480)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ba == 0 {
		goto N
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	Fn9166(m, b+816, b+464, 133880, b+448, 3334632, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cx
	aj = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l1)))
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cy == 7 {
		goto S
	}
	s = aj
T:
	if s == 0 {
		t = aj
		goto U
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bc
U:
	if t == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[20])))
	if int32(uint32(A)>>16) != t {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ak = c + bd
	al = A & 65535
	am = al << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	an = ak + am + A&65528 + 8
	D = cz
V:
	cW = *(*float64)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	aA = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	cD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	Fn9876(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto G
q:
	h = base.I32_trunc_sat_f64_u(cL)
	goto r
d:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	Fn9162(m, b+688, b+352, 267784, 3333984)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto t
u:
	j = base.I32_trunc_sat_f64_u(cN)
	goto v
e:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	Fn9162(m, b+688, b+256, 267784, 3334056)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto x
y:
	l = base.I32_trunc_sat_f64_u(cP)
	goto z
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	Fn9162(m, b+688, b+144, 262640, 3334200)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(cR)
	goto D
g:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	Fn9162(m, b+688, b+112, 245536, 3334344)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto F
O:
	q = base.I32_trunc_sat_f64_u(cT)
	goto P
h:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	Fn9162(m, b+688, b+528, 269176, 3334560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	ai = b + 688
	C = cm
	goto R
S:
	s = base.I32_trunc_sat_f64_u(cV)
	goto T
i:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	Fn9162(m, b+688, b+432, 245008, 3334704)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	an = b + 688
	D = cC
	goto V
}
func Fn4641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, B, c, e, aB, f, t, aC, C, D, E, aD, aE int32
	var u, g, aF, F, h, aG, i, v, aH, G, H, I, J, j, aI, k int32
	var w, aJ, K, L, N, aK, aL, O, l, aM, n, x, aN, P, Q, R int32
	var aO, y, S, T, aP, aQ, aR, U, o, aS, p, z, aT, V, W, X int32
	var aU, Y, Z, aV, aW, aX, aY, aZ, aa, q, a0, r, A, a1, ab, ac int32
	var ad, a2, ae, af, ag, a3, a4, a5, a6, a7, a8, ah, a9, ba, bb, bc int32
	var bd int32
	var d, be, bf, bg, bh, ai, aj, ak, bi, bj, bk, bl, bm, bn, al, am int64
	var bo, bp, bq, br, bs, bt, bu, bv, an, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ao, bN, ap, aq, bO, bP int64
	var bQ, bR, bS, bT, ar, as, bU, bV, bW, bX, bY, bZ, b0, b1, b2, at int64
	var au, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, av, aw int64
	var cg, ch, ci, cj, ax, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy int64
	var cz, cA, s, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN float64
	var cO float64
	_ = aF
	ay = m.G0
	b = ay - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+800)) < 131073 {
		goto c
	}
	Fn8678(m, b+800)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto n
	}
	e = B
o:
	if e == 0 {
		f = B
		goto p
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aB
p:
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(t)>>16) != f {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + aC
	D = t & 65535
	E = D << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	cA = *(*float64)(unsafe.Add(a, uint32(C+E+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cA
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	Fn10157(m, b+624, b+576, 97528, 3259608)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if ak != 1 {
		goto r
	}
	if base.F64_eq(s, float64(5)) != 0 {
		goto e
	}
	if base.F64_eq(s, float64(144)) != 0 {
		goto b
	}
	if base.F64_eq(s, float64(135)) != 0 {
		goto b
	}
f:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	Fn10155(m, b+736, b+560, 245448, 3260400, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ah = c + a8
	cO = *(*float64)(unsafe.Add(a, uint32(ah)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cO
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+1008)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	ck = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	Fn10157(m, b+688, b+544, 288752, 3260472)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	Fn10155(m, b+656, b+528, 245536, 3260544, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = co
	Fn10157(m, b+640, b+512, 262944, 3260616)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	Fn9876(m, b+608, b+496, b+480, b+464, b+448)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	Fn10015(m, b+432)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(cz)
	goto o
d:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bh
	Fn9162(m, b+624, b+592, 245536, 3259536)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto q
g:
	m.G0 = b + 2848
	return
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	Fn9881(m, l0, b+400, b+384)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto g
i:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	Fn9162(m, b+624, b+416, 277632, 3260328)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
e:
	J = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto s
	}
	j = J
t:
	if j == 0 {
		k = J
		goto u
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aI
u:
	if k == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[22])))
	if int32(uint32(w)>>16) != k {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aJ
	L = w & 65535
	N = L << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	cE = *(*float64)(unsafe.Add(a, uint32(K+N+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cE
v:
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	Fn9881(m, b+784, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = 0
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto w
	}
	l = O
x:
	if l == 0 {
		n = O
		goto y
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aM
y:
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[23])))
	if int32(uint32(x)>>16) != n {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aN
	Q = x & 65535
	R = Q << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	cG = *(*float64)(unsafe.Add(a, uint32(P+R+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cG
z:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	y = c + l1
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = c + S
	cH = *(*float64)(unsafe.Add(a, uint32(T)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(S)
	an = int64(*(*uint8)(unsafe.Add(a, uint32(T)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	Fn10157(m, b+688, b+304, 245976, 3259824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	Fn9870(m, b+624, b+288, b+272, b+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn9907(m, b+624, b+240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bG
	U = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto A
	}
	o = U
B:
	if o == 0 {
		p = U
		goto C
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aS
C:
	if p == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[24])))
	if int32(uint32(z)>>16) != p {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + aT
	W = z & 65535
	X = W << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	cJ = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cJ
D:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = c + Y
	cK = *(*float64)(unsafe.Add(a, uint32(Z)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(Y)
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	Fn10157(m, b+624, b+208, 245992, 3259968)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn9876(m, b+624, b+192, b+176, b+160, b+144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	Fn10157(m, b+752, b+128, 133880, 3260040)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	Fn10157(m, b+736, b+112, 97528, 3260112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	aZ = Fn10129(m, b+96, 105000, 18)
	a = m.M
	if aZ == 0 {
		goto E
	}
	aa = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto F
	}
	q = aa
G:
	if q == 0 {
		r = aa
		goto H
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a0
H:
	if r == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[25])))
	if int32(uint32(A)>>16) != r {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ab = c + a1
	ac = A & 65535
	ad = ac << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	ae = ab + ad + A&65528 + 8
	at = bZ
I:
	cM = *(*float64)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(af)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	ag = c + af
	cN = *(*float64)(unsafe.Add(a, uint32(ag)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cM
	au = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+1008)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	Fn10157(m, b+656, b+64, 288632, 3260256)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn9876(m, b+624, b+48, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
E:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto g
b:
	F = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto J
	}
	h = F
K:
	if h == 0 {
		i = F
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aG
L:
	if i == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(v)>>16) != i {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + aH
	H = v & 65535
	I = H << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	cC = *(*float64)(unsafe.Add(a, uint32(G+I+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cC
	goto h
r:
	u = base.I32_trunc_sat_f64_u(s)
	g = base.I32_wrap_i64(ak)
	aF = base.B2i32(g != 1)
	if g != 1 {
		goto M
	}
	if u == 5 {
		goto e
	}
M:
	if g != 1 {
		goto N
	}
	if u == 144 {
		goto b
	}
N:
	if g != 1 {
		goto f
	}
	if u != 135 {
		goto f
	}
	goto b
J:
	h = base.I32_trunc_sat_f64_u(cB)
	goto K
s:
	j = base.I32_trunc_sat_f64_u(cD)
	goto t
j:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	Fn9162(m, b+624, b+368, 244960, 3259680)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto v
w:
	l = base.I32_trunc_sat_f64_u(cF)
	goto x
k:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	Fn9162(m, b+624, b+320, 289144, 3259752)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	o = base.I32_trunc_sat_f64_u(cI)
	goto B
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	Fn9162(m, b+624, b+224, 289160, 3259896)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto D
F:
	q = base.I32_trunc_sat_f64_u(cL)
	goto G
m:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	Fn9162(m, b+624, b+80, 245448, 3260184)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ae = b + 624
	at = b2
	goto I
}
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, h, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, k, q, e, ar, as, at, r, au, av, aw, ax, ay, az int32
	var aA, aB, l, s, f, aC, aD, aE, t, aF, aG, aH, i, j, u, v int32
	var aI, aJ, aK, aL, aM, aN, aO, n, w, g, aP, aQ, aR, x, aS, aT int32
	var aU int32
	var d, aV, aW, y, aX, aY, aZ, z, a0, a1, a2, a3, a4, a5, a6, A int64
	var a7, a8, a9, ba, B, bb, C, D, E, bc, bd, be, bf, bg, F, bh int64
	var G, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, br, bs, I, bt, bu int64
	var bv, bw, bx, J, by, K, bz, o, bA, bB, bC, L, bD, bE, bF, bG int64
	var bH, N, bI, bJ, bK, bL, bM, O, bN, bO, bP, bQ, bR, P, bS, Q int64
	var bT, bU, R, bV, bW, bX, bY, bZ, b0, b1, b2, b3, S int64
	var b4, T, b5, U, V, b6, b7, b8, b9, ca, cb, W, X, cc, cd, ce float64
	var cf, cg, p, Y, ch, ci, cj, ck, cl, cm, cn, Z, aa, co float64
	ab = m.G0
	b = ab - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+912)) < 131073 {
		goto d
	}
	Fn8678(m, b+912)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	Fn10157(m, b+896, b+576, 3152, 5550648)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	Fn10157(m, b+864, b+560, 206696, 5550720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	T = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = T
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b5
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn10157(m, b+800, b+544, 750368, 5550792)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	Fn9949(m, b+656, b+528, b+512, b+496)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(A+-1) {
		goto h
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+656))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
b:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2976
	return
a:
	return
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	Fn10157(m, b+2960, b+464, 710344, 5550864)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bb
	if base.I32_wrap_i64(B) != 72 {
		goto i
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ak = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(b6))+12))
	if ak == 0 {
		goto j
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn10157(m, b+848, b+288, 111680, 5550936)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	Fn10157(m, b+2960, b+272, 206696, 5551008)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	Fn10157(m, b+2960, b+256, 3152, 5551080)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ca = *(*float64)(unsafe.Add(a, uint32(c)+40))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cb = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	Fn10157(m, b+752, b+240, 721672, 5551152)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(G+-1) {
		goto k
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+752))
	X = float64(0)
	k = base.F64_gt(W, X) | base.F64_lt(W, X) ^ 1
e:
	q = 7
	Fn9120(m, b+736, q)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+736))
	e = h + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(ao)
	ar = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ar)
	as = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bg)
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4686342033319657472
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = b8
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = b9
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = ca
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if r != 0 {
		goto l
	}
	au = Fn10115(m, 750392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(au)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	Fn9394(m, b+2960, b+208, 2494752, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
m:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Fn9870(m, b+880, b+176, b+160, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	if A == 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	ai = Fn10003(m, b+480)
	a = m.M
	if ai != 0 {
		goto b
	}
	goto c
i:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	Fn10157(m, b+736, b+448, 111680, 6298080)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cj
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	Fn10157(m, b+2960, b+432, 206696, 6298152)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	Fn10157(m, b+2960, b+416, 3152, 6298224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cm = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cm
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	Fn10157(m, b+688, b+400, 721672, 6298296)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(Q+-1) {
		goto n
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aa = float64(0)
	n = base.F64_gt(Z, aa) | base.F64_lt(Z, aa) ^ 1
f:
	w = 7
	Fn9120(m, b+672, w)
	a = m.M
	co = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = h + base.I32_trunc_sat_f64_u(co)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aM)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aP)
	aQ = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aQ)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bR)
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4686342033319657472
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ck
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cl
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = cn
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if x != 0 {
		goto o
	}
	aS = Fn10115(m, 907080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aS)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	Fn9394(m, b+2960, b+368, 5551440, b+352)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
p:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	Fn9870(m, b+2960, b+336, b+320, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = T
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	Fn10157(m, b+832, b+128, 206696, 5551224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn10157(m, b+2960, b+112, 3152, 5551296)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	by = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	ce = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ce
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cf = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	cg = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn10157(m, b+2960, b+96, 721672, 5551368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = p
	if 1 < uint64(o+-1) {
		goto q
	}
	Y = float64(0)
	l = base.F64_gt(p, Y) | base.F64_lt(p, Y) ^ 1
g:
	s = 7
	Fn9120(m, b+768, s)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = h + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(az)
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aC)
	aD = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aD)
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(J)
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4686342033319657472
	ci = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ci
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cg
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = cf
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if t != 0 {
		goto r
	}
	aF = Fn10115(m, 750464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aF)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn9394(m, b+2960, b+64, 2494824, b+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	i = Fn10049(m, aH, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	Fn10109(m, i, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(i)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	Fn9301(m, b+880, b+u, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(G == 0) != 0 {
		k = 1
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	aq = Fn10003(m, b+224)
	a = m.M
	k = base.B2i32(aq == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto m
q:
	if base.B2i32(o == 0) != 0 {
		l = 1
		goto g
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	aB = Fn10003(m, b+80)
	a = m.M
	l = base.B2i32(aB == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto s
n:
	if base.B2i32(Q == 0) != 0 {
		n = 1
		goto f
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	aO = Fn10003(m, b+384)
	a = m.M
	n = base.B2i32(aO == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto p
}
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aB, b, aC, aD, I, J, s, d, aE, K, aF, aG, e, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ int32
	var f, L, N, t, O, P, u, Q, aR, aS, aT, aU, v, aV, aW, R int64
	var aX, aY, aZ, a0, a1, S, a2, T, U, a3, w, a4, o, V, W, X int64
	var a5, x, g, Y, Z, aa, a6, y, ab, ac, ad, a7, z, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, A, bh, p, ae, af, ag, bi, B, ah, ai int64
	var aj, bj, C, ak, al, am, bk, D, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, E, bu, q, an, ao, ap, bv, F, aq, ar, as, bw, G, at, au int64
	var av, bx, H, by, bz, bA, bB, bC, bD, bE, bF, bG, aw, ax, r, ay int64
	var az, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, aA, h, bU, bV, bW, bX, bY, i, c, bZ, j, k, b0, l, n float64
	var b1 float64
	aB = m.G0
	b = aB - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+752)) < 131073 {
		goto k
	}
	Fn8678(m, b+752)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(L) != 0 {
		t = L
		goto u
	}
	N = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	t = N
u:
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(O) != 0 {
		u = O
		goto v
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	u = P
v:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if Q == 0 {
		goto w
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l7)))
	I = base.I32_wrap_i64(Q)
	aA = bT
x:
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = 5
	Fn9120(m, b+688, J)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = s + base.I32_trunc_sat_f64_u(bU)
	bV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bV
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	aE = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681557233593483264
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(v)
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aV)
	bW = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bW
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aA
	K = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	if K != 0 {
		goto y
	}
	aF = Fn10115(m, 180240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aF)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn9394(m, b+640, b+376, 2166288, b+360)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
z:
	e = s + l1
	bX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bX
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	Fn10157(m, b+704, b+344, 99256, 2770224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	bY = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	Fn10157(m, b+640, b+328, 130592, 2770296)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a4
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+704))
	V = w + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto B
	}
	X = W
C:
	x = X
l:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	c = *(*float64)(unsafe.Add(a, uint32(b)+736))
	g = *(*int64)(unsafe.Add(a, uint32(b)+744))
	Y = g + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto E
	}
	aa = Z
F:
	y = aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	ab = v + -1
	if 3 < uint64(ab) {
		goto d
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	ac = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ac) {
		goto H
	}
	ad = ac
I:
	z = ad
n:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	Fn9895(m, b+640, b+312, b+296, b+280, 5, b+568)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bZ
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn10157(m, b+640, b+264, 3152, 2770368)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ae = A + -1
	if 3 < uint64(ae) {
		goto e
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto K
	}
	ag = af
L:
	B = ag
o:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	ah = g + -1
	if 3 < uint64(ah) {
		goto f
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	ai = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ai) {
		goto N
	}
	aj = ai
O:
	C = aj
p:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = t + -1
	if 3 < uint64(ak) {
		goto g
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	al = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(al) {
		goto Q
	}
	am = al
R:
	D = am
q:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn9895(m, b+640, b+248, b+232, b+216, 5, b+496)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	b0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b0
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	Fn10157(m, b+640, b+200, 136208, 2770440)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	l = *(*float64)(unsafe.Add(a, uint32(b)+704))
	an = E + -1
	if 3 < uint64(an) {
		goto h
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	ao = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ao) {
		goto T
	}
	ap = ao
U:
	F = ap
r:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aq = g + -1
	if 3 < uint64(aq) {
		goto i
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	ar = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ar) {
		goto W
	}
	as = ar
X:
	G = as
s:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	at = u + -1
	if 3 < uint64(at) {
		goto j
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	au = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(au) {
		goto Z
	}
	av = au
aa:
	H = av
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	Fn9895(m, b+640, b+184, b+168, b+152, 5, b+424)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bE
	b1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b1
	bF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn10157(m, b+640, b+136, 124360, 2770512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	bH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	bL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	Fn9924(m, b+640, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto ab
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ac:
	m.G0 = b + 2800
	return
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	I = 2
	aA = float64(0)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto z
b:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	a5 = Fn9997(m, i)
	a = m.M
	x = a5
	goto l
B:
	X = 9221120237041090560
	goto C
c:
	y = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	a6 = Fn9997(m, c)
	a = m.M
	y = a6
	goto m
E:
	aa = 9221120237041090560
	goto F
d:
	z = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
G:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	a7 = Fn9997(m, h)
	a = m.M
	z = a7
	goto n
H:
	ad = 9221120237041090560
	goto I
e:
	B = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	bi = Fn9997(m, j)
	a = m.M
	B = bi
	goto o
K:
	ag = 9221120237041090560
	goto L
f:
	C = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
M:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	bj = Fn9997(m, c)
	a = m.M
	C = bj
	goto p
N:
	aj = 9221120237041090560
	goto O
g:
	D = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
P:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	bk = Fn9997(m, k)
	a = m.M
	D = bk
	goto q
Q:
	am = 9221120237041090560
	goto R
h:
	F = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
S:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	bv = Fn9997(m, l)
	a = m.M
	F = bv
	goto r
T:
	ap = 9221120237041090560
	goto U
i:
	G = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
V:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	bw = Fn9997(m, c)
	a = m.M
	G = bw
	goto s
W:
	as = 9221120237041090560
	goto X
j:
	H = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
Y:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	bx = Fn9997(m, n)
	a = m.M
	H = bx
	goto t
Z:
	av = 9221120237041090560
	goto aa
ab:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto ac
}
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, an, ao, y, h, i, ap, j, t, aq, z, A, B, ar, k int32
	var as, at, au, av, aw, ax, ay, f, C, g, l, az, d, D, aA, aB int32
	var aC, aD, aE, aF, aG, E, aH, F, aI, aJ, aK, aL, aM, G, e, aN int32
	var aO, H, aP, aQ, aR, aS, aT, aU, I, n, o, J, aV, aW, aX, aY int32
	var aZ, a0 int32
	var c, K, a1, a2, a3, a4, a5, a6, u, v, L, N, a7, a8, a9, ba int64
	var O, bb, bc, P, Q, bd, be, bf, bg, bh, bi, R, bj, bk, p, S int64
	var bl, bm, bn, bo, bp, T, bq, br, bs, bt, bu, bv, bw, bx, U, V int64
	var by, bz, q, bA, bB, bC, bD, bE, bF, W, X, Y, bG, bH, Z, aa int64
	var ab, ac, bI, bJ, bK, bL, ad, bM, bN, bO, bP, bQ, bR, r, s, bS int64
	var bT, bU, bV, bW, ae, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, af, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, ag, ah, ai, aj, cq, cr, ak, al, cs, ct, w, x, cu float64
	var cv, cw float64
	am = m.G0
	b = am - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+1056)) < 131073 {
		goto f
	}
	Fn8678(m, b+1056)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if K == c {
		goto p
	}
	if K != 7 {
		k = l4
		goto g
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cn) != 0 {
		k = l4
		goto g
	}
p:
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto q
	}
	i = y
r:
	if i == 0 {
		j = y
		goto s
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = ap
s:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[31])))
	if int32(uint32(t)>>16) != j {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	z = h + aq
	A = t & 65535
	B = A << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a2
	cp = *(*float64)(unsafe.Add(a, uint32(z+B+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cp
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a6
	k = b + 992
g:
	u = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = u
	v = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	Fn10157(m, b+992, b+648, 433904, 6189144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	Fn9870(m, b+816, b+632, b+616, b+600)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(O+-1) {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	C = f + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1120)))
	cq = *(*float64)(unsafe.Add(a, uint32(C)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	bl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	g = b + 768
	l = b + 488
	az = m.G0
	d = az - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if D == 6 {
		goto v
	}
	if D != 33 {
		goto w
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	Fn8721(m, d+32, d+16)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	Fn8779(m, g, d)
	a = m.M
i:
	m.G0 = d + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(T+-1) {
		goto x
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+768))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	i = base.I32_trunc_sat_f64_u(co)
	goto r
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	Fn9162(m, b+832, b+664, 268120, 6189072)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto t
l:
	Fn10017(m, 42, 97192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 3104
	return
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	Fn10157(m, b+944, b+568, 433872, 6189216)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	Fn9870(m, b+800, b+552, b+536, b+520)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(R+-1) {
		goto y
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto c
	}
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	Fn5611(m, l0, l1, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto m
u:
	if O == 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bc
	au = Fn10003(m, b+584)
	a = m.M
	if au != 0 {
		goto c
	}
	goto b
y:
	if R == 0 {
		goto n
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	ax = Fn10003(m, b+504)
	a = m.M
	if ax != 0 {
		goto c
	}
	goto n
v:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*float64)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(cr))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[32]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aC)>>4) & 1)
	goto i
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	Fn9120(m, b+976, 4)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	Fn10157(m, b+960, b+456, 376, 6189288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	Fn9306(m, b+832, b+440, b+424)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = -2251799813685248
	U = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn9895(m, b+928, b+408, b+392, b+376, 0, b+760)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	bA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bA
	if q == 0 {
		goto l
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	E = base.I32_trunc_sat_f64_u(cs)
	if q != 7 {
		goto z
	}
	if E == 0 {
		goto l
	}
z:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bB&4294967167 != 67 {
		goto A
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
B:
	W = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 4695998356751646720
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 0
	F = b + 832
	Fn10143(m, F, 3, b+712)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bH
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	Fn10157(m, F, b+344, 433120, 6189360)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	Fn9870(m, b+1040, b+328, b+312, b+296)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if ad == 0 {
		goto d
	}
	if ad != 7 {
		goto C
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(ct) == 0 {
		goto d
	}
C:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	Fn10157(m, b+912, b+280, 430584, 6189432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	Fn10157(m, b+896, b+264, 214592, 6189504)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	Fn10157(m, b+880, b+248, 128032, 6189576)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if r == 0 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if r != 7 {
		s = r
		x = w
		goto o
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		s = r
		x = w
		goto o
	}
d:
	s = 7
	x = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	bS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bS
	G = 5
	Fn9120(m, b+832, G)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bU
	cu = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = f + base.I32_trunc_sat_f64_u(cu)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4695997875715309568
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693368118779576320
	aN = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aN)
	cv = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cv
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bV)
	cw = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cw
	bW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bW)
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if H != 0 {
		goto D
	}
	aP = Fn10115(m, 902384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = base.F64_convert_i32_u(aP)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	bX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn9394(m, b+832, b+232, 2619024, b+216)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
E:
	if base.I32_wrap_i64(q) != 72 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+E)+12))
	if aR == 0 {
		goto G
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn10157(m, b+864, b+136, 111680, 6189648)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn9870(m, b+832, b+120, b+104, b+88)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	Fn5612(m, l0, l1, b+24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto m
x:
	if T == 0 {
		goto k
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	aD = Fn10003(m, b+472)
	a = m.M
	if aD == 0 {
		goto k
	}
	goto j
A:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	Fn9072(m, b+832, b+360)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
D:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(H)
	goto E
F:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	Fn10157(m, b+848, b+200, 111680, 6328752)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	Fn9870(m, b+832, b+184, b+168, b+152)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
G:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	I = 72
	n = Fn10049(m, aU, I)
	a = m.M
	o = f + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	Fn10109(m, n, J, b+I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_u(n)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	Fn9301(m, b+832, b+56, b+40)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, F, c, d, aP, e, w, aQ, G, H, I, aR, aS int32
	var aT, J, f, aU, g, x, aV, K, L, N, aW, aX, O, h, aY, i int32
	var y, aZ, P, Q, R, a0, a1, S, j, a2, k, z, a3, T, U, V int32
	var a4, a5, W, l, a6, n, A, a7, X, Y, Z, a8, a9, ba, aa, o int32
	var bb, p, B, bc, ab, ac, ad, bd, be, ae, q, bf, r, C, bg, af int32
	var ag, ah, bh, bi, ai, s, bj, t, D, bk, aj, ak, al, bl, bm, am int32
	var u, bn, v, E, bo, an, ao, ap, bp, bq, br, bs int32
	var aq, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, ar, as, bN, bO, bP, bQ, bR, bS, bT, bU, at int64
	var au, av, aw, bV, bW, bX, bY, bZ, b0, ax, ay, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, az, aA, cd, ce, cf, cg, ch, ci, cj int64
	var ck, aB, aC, cl, cm, cn, co, cp, cq, cr, cs, aD, aE, aF, aG, ct int64
	var cu, cv, cw, cx, cy, aH, aI, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, aJ, aK, cJ, cK, cL, cM, cN, cO, aL int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 float64
	var c5, c6 float64
	aM = m.G0
	b = aM - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto l
	}
	d = F
m:
	if d == 0 {
		e = F
		goto n
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aP
n:
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[34])))
	if int32(uint32(w)>>16) != e {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + aQ
	H = w & 65535
	I = H << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	cQ = *(*float64)(unsafe.Add(a, uint32(G+I+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cQ
o:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	Fn10157(m, b+608, b+528, 97168, 3802992)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	Fn9870(m, b+592, b+512, b+496, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	J = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 7 {
		goto p
	}
	f = J
q:
	if f == 0 {
		g = J
		goto r
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aU
r:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[35])))
	if int32(uint32(x)>>16) != g {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + aV
	L = x & 65535
	N = L << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	cS = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cS
s:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	Fn9881(m, b+592, b+448, b+432)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	O = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto t
	}
	h = O
u:
	if h == 0 {
		i = O
		goto v
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aY
v:
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(y)>>16) != i {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + aZ
	Q = y & 65535
	R = Q << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	cU = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cU
w:
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	av = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn9870(m, b+592, b+400, b+384, b+368)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	S = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto x
	}
	j = S
y:
	if j == 0 {
		k = S
		goto z
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a2
z:
	if k == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[37])))
	if int32(uint32(z)>>16) != k {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + a3
	U = z & 65535
	V = U << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	cW = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cW
A:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	Fn9881(m, b+592, b+336, b+320)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	W = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto B
	}
	l = W
C:
	if l == 0 {
		n = W
		goto D
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a6
D:
	if n == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[38])))
	if int32(uint32(A)>>16) != n {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + a7
	Y = A & 65535
	Z = Y << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	cY = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cY
E:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	Fn10157(m, b+592, b+288, 127032, 3803352)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	cd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cf
	Fn9870(m, b+592, b+272, b+256, b+240)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aa = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto F
	}
	o = aa
G:
	if o == 0 {
		p = aa
		goto H
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bb
H:
	if p == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(B)>>16) != p {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + bc
	ac = B & 65535
	ad = ac << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	c0 = *(*float64)(unsafe.Add(a, uint32(ab+ad+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c0
I:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cm
	Fn9881(m, b+592, b+208, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	ae = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto J
	}
	q = ae
K:
	if q == 0 {
		r = ae
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bf
L:
	if r == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[40])))
	if int32(uint32(C)>>16) != r {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bg
	ag = C & 65535
	ah = ag << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cq
	c2 = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c2
M:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	aF = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	Fn9870(m, b+592, b+160, b+144, b+128)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ai = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto N
	}
	s = ai
O:
	if s == 0 {
		t = ai
		goto P
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bj
P:
	if t == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[41])))
	if int32(uint32(D)>>16) != t {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + bk
	ak = D & 65535
	al = ak << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	c4 = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c4
Q:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	Fn9881(m, b+592, b+96, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cB == 7 {
		goto R
	}
	u = am
S:
	if u == 0 {
		v = am
		goto T
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bn
T:
	if v == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[42])))
	if int32(uint32(E)>>16) != v {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	an = c + bo
	ao = E & 65535
	ap = ao << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cC
	c6 = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c6
U:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	Fn10157(m, b+592, b+48, 127056, 3803712)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	Fn9870(m, b+592, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bs == 0 {
		goto V
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
W:
	m.G0 = b + 2704
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(cP)
	goto m
c:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	Fn9162(m, b+592, b+544, 443768, 3802920)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto o
p:
	f = base.I32_trunc_sat_f64_u(cR)
	goto q
d:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	Fn9162(m, b+592, b+464, 444040, 3803064)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(cT)
	goto u
e:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	Fn9162(m, b+592, b+416, 444056, 3803136)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(cV)
	goto y
f:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	Fn9162(m, b+592, b+352, 444040, 3803208)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto A
B:
	l = base.I32_trunc_sat_f64_u(cX)
	goto C
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	Fn9162(m, b+592, b+304, 443768, 3803280)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto E
F:
	o = base.I32_trunc_sat_f64_u(cZ)
	goto G
h:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	Fn9162(m, b+592, b+224, 444040, 3803424)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto I
J:
	q = base.I32_trunc_sat_f64_u(c1)
	goto K
i:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	Fn9162(m, b+592, b+176, 444056, 3803496)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto M
N:
	s = base.I32_trunc_sat_f64_u(c3)
	goto O
j:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	Fn9162(m, b+592, b+112, 444040, 3803568)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto Q
R:
	u = base.I32_trunc_sat_f64_u(c5)
	goto S
k:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	Fn9162(m, b+592, b+64, 443768, 3803640)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto U
V:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto W
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, az, aA, aB, aC, A, e, B, u, aD, C int32
	var v, w, d, D, aE, aF, E, aG, x, aH, aI, aJ, F, aK, aL, aM int32
	var f, aN, aO, aP, aQ, G, H, aR, j, k, I, aS, aT, J, K, aU int32
	var l, n, L, aV, aW, aX, aY, aZ, o, p, N, O, a0, i int32
	var c, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, P, bb, bc, bd, be int64
	var bf, Q, R, S, bg, bh, bi, bj, g, bk, bl, bm, bn, h, T, U int64
	var bo, bp, bq, br, bs, V, W, bt, X, bu, Y, Z, aa, ab, bv, bw int64
	var ac, ad, ae, af, ag, ah, bx, by, bz, bA, bB, q, bC, bD, r, ai int64
	var bE, bF, bG, bH, bI, bJ, bK, aj, bL, bM, bN, bO, bP, s, bQ, bR int64
	var t, ak, bS, bT, bU, bV, bW, bX, bY, al, am, an, ao, ap, aq, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, ar, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, as, at, ch, ci, y, z float64
	au = m.G0
	b = au - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1040)) < 131073 {
		goto j
	}
	Fn8678(m, b+1040)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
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
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ax + -11 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	Fn10157(m, b+3088, b+624, 293344, 4842240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ba
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 0
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bb != P {
		goto q
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_gt(ce, float64(0)) != 0 {
		goto l
	}
	i = l2
c:
	cc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	m.G0 = b + 3104
	return
a:
	return
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	Fn8796(m, b+3088, b+656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a6
	goto k
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	Fn8760(m, b+1024, b+640)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
l:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn10106(m, A, 2)
	a = m.M
	u = e + B
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(B)
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Q
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if S == R {
		goto r
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	Fn9115(m, b+992, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	Fn10116(m, b+560)
	a = m.M
r:
	C = base.I32_trunc_sat_f64_u(cf)
	v = e + C
	w = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	d = 0
b:
	if S != 72 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if D <= d {
		goto d
	}
	if uint32(D) <= uint32(d) {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aE) <= uint32(d) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aF+d<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = g
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bt
	if base.I32_wrap_i64(W) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(C)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	Fn9424(m, b+960, b+496, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
u:
	f = d + 1
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn10157(m, b+3088, b+480, 111736, 4842312)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ab
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	Fn9900(m, b+944, b+464, b+448)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if ac == 0 {
		goto m
	}
	if ac != 7 {
		goto v
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(ci) == 0 {
		goto m
	}
v:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aP == 0 {
		goto w
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ae
	af = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	Fn9303(m, b+912, b+432, b+416, -378767545)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = 0
	H = Fn10106(m, G, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+H))) = G
	y = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = y
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	Fn9212(m, b+3088, b+400, b+384)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = Fn10049(m, w, 72)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	bA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	Fn10109(m, j, I, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(j)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	Fn9301(m, b+3088, b+352, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = y
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	Fn9894(m, b+3088, b+320, b+304, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bK
	d = f
	goto b
q:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bf
	aB = Fn10149(m, b+608, b+592)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 1 {
		i = l2
		goto c
	}
	goto l
e:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = V
	goto f
d:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if bq != 0 {
		goto n
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(ch) != 0 {
		goto n
	}
	i = b + 1008
	goto c
s:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	Fn9207(m, b+3088, b+544)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	cg = *(*float64)(unsafe.Add(a, uint32(b)+992))
	x = e + base.I32_trunc_sat_f64_u(cg)
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aH) < 3 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(aI) <= 2 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aJ)+16))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(U+-1) {
		goto y
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+880))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		f = d
		goto g
	}
	goto d
t:
	if g&4398046511104 != 0 {
		E = b + 3088
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
h:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	goto i
x:
	if h&4398046511104 != 0 {
		F = b + 880
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
y:
	if U == 0 {
		f = d
		goto g
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	aK = Fn10003(m, b+528)
	a = m.M
	if aK == 0 {
		f = d
		goto g
	}
	goto d
n:
	Fn10117(m)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	Fn9116(m, b+3088, b+512)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = b + 1008
	goto c
m:
	aX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aX == 0 {
		goto z
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = am
	an = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn9303(m, b+3088, b+112, b+96, -378767545)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn9870(m, b+3088, b+80, b+64, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b4
	d = f
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4680794722279620608
	J = 0
	K = Fn10106(m, J, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+K))) = J
	z = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = z
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	Fn9212(m, b+3088, b+256, b+240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = Fn10049(m, w, 72)
	a = m.M
	n = e + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	bO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	Fn10109(m, l, L, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	Fn9301(m, b+3088, b+208, b+192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = z
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	bS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	Fn9894(m, b+3088, b+176, b+160, b+144, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	d = f
	goto b
z:
	o = Fn10049(m, w, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	N = 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	Fn10109(m, o, O, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(o)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	Fn9301(m, b+3088, b+N, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	d = f
	goto b
}
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, F, c, d, aP, e, w, aQ, G, H, I, aR, aS int32
	var J, f, aT, g, x, aU, K, L, N, aV, aW, O, h, aX, i, y int32
	var aY, P, Q, R, aZ, a0, a1, S, j, a2, k, z, a3, T, U, V int32
	var a4, a5, a6, W, l, a7, n, A, a8, X, Y, Z, a9, ba, aa, o int32
	var bb, p, B, bc, ab, ac, ad, bd, be, ae, q, bf, r, C, bg, af int32
	var ag, ah, bh, bi, ai, s, bj, t, D, bk, aj, ak, al, bl, bm, bn int32
	var am, u, bo, v, E, bp, an, ao, ap, bq, br, bs int32
	var aq, bt, bu, bv, bw, bx, by, ar, as, at, au, bz, bA, bB, bC, bD int64
	var bE, av, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ax, ay, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, az, aA, cd, ce, cf, cg, ch, ci, cj int64
	var ck, aB, aC, aD, aE, cl, cm, cn, co, cp, cq, aF, aG, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, aH, aI, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, aJ, aK, cL, cM, cN, cO, aL int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 float64
	var c5, c6 float64
	aM = m.G0
	b = aM - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto l
	}
	d = F
m:
	if d == 0 {
		e = F
		goto n
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aP
n:
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(w)>>16) != e {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + aQ
	H = w & 65535
	I = H << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	cQ = *(*float64)(unsafe.Add(a, uint32(G+I+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cQ
o:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	at = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn9870(m, b+592, b+528, b+512, b+496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto p
	}
	f = J
q:
	if f == 0 {
		g = J
		goto r
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aT
r:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[44])))
	if int32(uint32(x)>>16) != g {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + aU
	L = x & 65535
	N = L << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	cS = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cS
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn9881(m, b+592, b+464, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	O = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto t
	}
	h = O
u:
	if h == 0 {
		i = O
		goto v
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aX
v:
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[45])))
	if int32(uint32(y)>>16) != i {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + aY
	Q = y & 65535
	R = Q << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	cU = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cU
w:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	Fn10157(m, b+608, b+416, 111736, 3928560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	Fn9870(m, b+592, b+400, b+384, b+368)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	S = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto x
	}
	j = S
y:
	if j == 0 {
		k = S
		goto z
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a2
z:
	if k == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[46])))
	if int32(uint32(z)>>16) != k {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + a3
	U = z & 65535
	V = U << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	cW = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cW
A:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b4
	Fn10157(m, b+592, b+336, 127936, 3928704)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	Fn9870(m, b+592, b+320, b+304, b+288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	W = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto B
	}
	l = W
C:
	if l == 0 {
		n = W
		goto D
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a7
D:
	if n == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[47])))
	if int32(uint32(A)>>16) != n {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + a8
	Y = A & 65535
	Z = Y << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ca
	cY = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cY
E:
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	Fn9881(m, b+592, b+256, b+240)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cg
	aa = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto F
	}
	o = aa
G:
	if o == 0 {
		p = aa
		goto H
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bb
H:
	if p == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[48])))
	if int32(uint32(B)>>16) != p {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + bc
	ac = B & 65535
	ad = ac << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	c0 = *(*float64)(unsafe.Add(a, uint32(ab+ad+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c0
I:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	aD = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	Fn9870(m, b+592, b+208, b+192, b+176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto J
	}
	q = ae
K:
	if q == 0 {
		r = ae
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bf
L:
	if r == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[49])))
	if int32(uint32(C)>>16) != r {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bg
	ag = C & 65535
	ah = ag << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = co
	c2 = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c2
M:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	Fn9881(m, b+592, b+144, b+128)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cu
	ai = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto N
	}
	s = ai
O:
	if s == 0 {
		t = ai
		goto P
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bj
P:
	if t == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[50])))
	if int32(uint32(D)>>16) != t {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + bk
	ak = D & 65535
	al = ak << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	c4 = *(*float64)(unsafe.Add(a, uint32(aj+al+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c4
Q:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	Fn10157(m, b+592, b+96, 131176, 3929064)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	Fn9870(m, b+592, b+80, b+64, b+48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	am = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto R
	}
	u = am
S:
	if u == 0 {
		v = am
		goto T
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bo
T:
	if v == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[51])))
	if int32(uint32(E)>>16) != v {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	an = c + bp
	ao = E & 65535
	ap = ao << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cI
	c6 = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c6
U:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn9881(m, b+592, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bs == 0 {
		goto V
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
W:
	m.G0 = b + 2704
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(cP)
	goto m
c:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	Fn9162(m, b+592, b+544, 444072, 3928344)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto o
p:
	f = base.I32_trunc_sat_f64_u(cR)
	goto q
d:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	Fn9162(m, b+592, b+480, 444040, 3928416)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(cT)
	goto u
e:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	Fn9162(m, b+592, b+432, 443768, 3928488)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(cV)
	goto y
f:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	Fn9162(m, b+592, b+352, 443768, 3928632)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto A
B:
	l = base.I32_trunc_sat_f64_u(cX)
	goto C
g:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cc
	Fn9162(m, b+592, b+272, 444040, 3928776)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto E
F:
	o = base.I32_trunc_sat_f64_u(cZ)
	goto G
h:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	Fn9162(m, b+592, b+224, 444056, 3928848)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto I
J:
	q = base.I32_trunc_sat_f64_u(c1)
	goto K
i:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	Fn9162(m, b+592, b+160, 444040, 3928920)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto M
N:
	s = base.I32_trunc_sat_f64_u(c3)
	goto O
j:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	Fn9162(m, b+592, b+112, 443768, 3928992)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto Q
R:
	u = base.I32_trunc_sat_f64_u(c5)
	goto S
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	Fn9162(m, b+592, b+32, 268064, 3929136)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto U
V:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto W
}
func Fn7563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, g, e, c, v, w, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, x, y, aB, aC, n, aD, z, aE, aF, A, B int32
	var C, aG, aH, D, aI, aJ, aK, E, F, aL, aM, aN, aO, aP, j, k int32
	var G, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var d, H, I, J, aZ, K, L, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, o, ba, bb, bc, bd, be, bf, bg, bh, bi, N, p, O, P, bj int64
	var bk, f, bl, bm, bn, bo, bp, bq, Q, R, br, bs, q, bt, bu, bv int64
	var S, T, r, U, bw, bx, by, l, V, W, bz, bA, bB, X, s, bC int64
	var bD, bE, Y, Z, bF, bG, bH, t, bI, bJ, bK, bL, aa, ab, h, ac int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ad, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, ae, af, b9, ca, cb, cc, ag int64
	var cd, ce, cf, ah, ai, cg, i, aj, u, ch, ci, cj, ck, ak, cl, cm float64
	var al, cn float64
	am = m.G0
	b = am - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+832)) < 131073 {
		goto f
	}
	Fn8678(m, b+832)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 6)
	a = m.M
	c = g + e
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cd
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	ce = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ce
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(v)
	w = g + v
	J = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))))
	cf = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	Fn10157(m, b+784, b+640, 127168, 5529696)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	Fn9876(m, b+2880, b+624, b+608, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	Fn10157(m, b+800, b+560, 444352, 5529768)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ba
	if 1 < uint64(o+-1) {
		goto m
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if at == 0 {
		goto n
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	Fn9166(m, b+768, b+528, 444352, b+512, 5529840, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	Fn10157(m, b+816, b+496, 444352, 5529912)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if N == 0 {
		goto o
	}
	if N != 7 {
		goto h
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cg) != 0 {
		goto h
	}
o:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = p
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
d:
	u = float64(216)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = u
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = u
	Fn10056(m, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(x)
	y = g + x
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))))
	ch = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	Fn10157(m, b+2880, b+432, 444352, 5529984)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = R
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	Fn9878(m, b+752, b+416, b+400)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	n = base.I32_wrap_i64(bt)
	if uint32(n+-80) < 12 {
		l = q
		goto b
	}
	if n == 72 {
		l = 0
		goto b
	}
	if n == 195 {
		l = 0
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	Fn9115(m, b+2880, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	Fn10116(m, b+368)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+768))
	z = base.I32_trunc_sat_f64_u(ci)
	r = *(*int64)(unsafe.Add(a, uint32(b)+776))
	U = r & 4294967295
	if U != 0 {
		goto q
	}
	if z == 0 {
		l = r
		goto b
	}
q:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	Fn9207(m, b+2880, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	B = base.B2i32(U == 0) | base.B2i32(z != 0)
	X = r
	C = 1
	s = by
	ak = cj
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ak
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto s
	}
	Fn10056(m, e)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	Fn9207(m, b+2880, b+272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	D = B
	t = bE
	al = cl
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = al
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto v
	}
	Fn10056(m, e)
	a = m.M
v:
	if (base.B2i32(X != 0)|D)&1 == 0 {
		goto w
	}
	Fn10117(m)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	Fn9116(m, b+2880, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	Fn10157(m, b+2880, b+240, 721928, 5530056)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn10157(m, b+2880, b+224, 747752, 5530128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	if h == 0 {
		goto i
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+784))
	E = base.I32_trunc_sat_f64_u(cn)
	if h != 7 {
		goto x
	}
	if E == 0 {
		goto i
	}
x:
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = Fn10113(m, F+6092, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aL)
	if base.I32_wrap_i64(h) != 72 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+E)+12))
	if aM == 0 {
		goto z
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	Fn10157(m, b+736, b+144, 111680, 5530704)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn9870(m, b+2880, b+128, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	Fn10157(m, b+2880, b+32, 721928, 5530776)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	aU = Fn10113(m, F+6093, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if aV == 0 {
		goto A
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn9166(m, b+2880, b+16, 721656, b, 5532576, 1)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
		*(*int64)(unsafe.Add(a, uint32(l0))) = ag
		m.G0 = b + 2896
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4694456772730028032
	goto g
m:
	if o == 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	as = Fn10003(m, b+544)
	a = m.M
	if as != 0 {
		goto g
	}
	goto c
j:
	u = float64(215848)
	goto p
n:
	Fn10017(m, 42, 96824)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = 4686656493645201408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	Fn9889(m, b+2880, b+480, b+464)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	i = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto B
	}
	Fn10056(m, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = i
C:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	ay = Fn10003(m, b+448)
	a = m.M
	if ay != 0 {
		goto j
	}
	goto d
B:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	if 1 < uint64(f+-1) {
		goto D
	}
	aj = float64(0)
	if base.F64_gt(i, aj)|base.F64_lt(i, aj) != 1 {
		goto d
	}
	goto j
D:
	if f == 0 {
		goto d
	}
	goto C
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	Fn9878(m, b+2880, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	A = 0
	B = A
	X = l
	C = A
	s = bB
	ak = ck
	goto r
t:
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	Fn9878(m, b+2880, b+304, b+288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	D = 0
	t = bH
	al = cm
	goto u
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 97192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	Fn10157(m, b+720, b+208, 111680, 6295344)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	Fn9870(m, b+2880, b+192, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
z:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	j = Fn10049(m, aP, 72)
	a = m.M
	k = g + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	Fn10109(m, j, G, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	Fn9301(m, b+2880, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, b, aV, aW, H, c, f, aX, g, y, aY, I, J, K, aZ, a0 int32
	var L, h, a1, i, z, a2, N, O, P, a3, a4, Q, j, a5, k, A int32
	var a6, R, S, T, a7, a8, a9, ba, U, l, bb, n, B, bc, V, W int32
	var X, bd, be, Y, o, bf, p, C, bg, Z, aa, ab, bh, bi, bj, bk int32
	var ac, q, bl, r, D, bm, ad, ae, af, bn, bo, ag, s, bp, t, E int32
	var bq, ah, ai, aj, br, bs, bt, bu, ak, u, bv, v, F, bw, al, am int32
	var an, bx, by, bz, ao, ap, G, w, bA, bB, bC, bD, d, aq, bE, x int32
	var bF int32
	var e, bG, bH, bI, bJ, ar, as, bK, bL, bM, bN, bO, bP, at, bQ, au int64
	var av, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aw, ax, ay, az, b1 int64
	var b2, aA, aB, aC, aD, b3, b4, aE, b5, b6, b7, b8, b9, ca, aF, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aG, aH, cm, cn, co, cp int64
	var cq, cr, aI, aJ, cs, ct, cu, cv, cw, cx, aK, cy, cz, cA, cB, cC int64
	var cD, cE, aL, aM, cF, cG, aN, cH, cI, cJ, cK, cL, cM, aO, aP, cN int64
	var cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, aQ, aR, cZ, c0, c1, c2, c3, c4, c5, c6 float64
	var aS, aT, c7, c8 float64
	aU = m.G0
	b = aU - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto o
	}
	f = H
p:
	if f == 0 {
		g = H
		goto q
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aX
q:
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[56])))
	if int32(uint32(y)>>16) != g {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + aY
	J = y & 65535
	K = J << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	cU = *(*float64)(unsafe.Add(a, uint32(I+K+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cU
r:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	Fn10157(m, b+656, b+480, 263400, 3120648)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	L = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM == 7 {
		goto s
	}
	h = L
t:
	if h == 0 {
		i = L
		goto u
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a1
u:
	if i == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(z)>>16) != i {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + a2
	O = z & 65535
	P = O << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	cW = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cW
v:
	at = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	if base.I32_wrap_i64(at) == 0 {
		goto w
	}
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	Fn9166(m, b+608, b+448, 263400, b+432, 3120792, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	Q = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto x
	}
	j = Q
y:
	if j == 0 {
		k = Q
		goto z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a5
z:
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(A)>>16) != k {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + a6
	S = A & 65535
	T = S << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bY
	cY = *(*float64)(unsafe.Add(a, uint32(R+T+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cY
A:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	ay = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	Fn9870(m, b+608, b+400, b+384, b+368)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	aC = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9906(m, b+560, b+352, b+336)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(aE+-1) {
		goto B
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto g
	}
h:
	ac = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co == 7 {
		goto C
	}
	q = ac
D:
	if q == 0 {
		r = ac
		goto E
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bl
E:
	if r == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[59])))
	if int32(uint32(D)>>16) != r {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ad = c + bm
	ae = D & 65535
	af = ae << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	c4 = *(*float64)(unsafe.Add(a, uint32(ad+af+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c4
F:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	Fn9881(m, b+640, b+192, b+176)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ag = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cu == 7 {
		goto G
	}
	s = ag
H:
	if s == 0 {
		t = ag
		goto I
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bp
I:
	if t == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[60])))
	if int32(uint32(E)>>16) != t {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ah = c + bq
	ai = E & 65535
	aj = ai << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	c6 = *(*float64)(unsafe.Add(a, uint32(ah+aj+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c6
J:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	cy = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cy
	if base.I32_wrap_i64(aK) == 0 {
		goto K
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	Fn9166(m, b+608, b+144, 263400, b+128, 3121296, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cE
	aL = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	Fn9906(m, b+528, b+112, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(aN+-1) {
		goto L
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto k
	}
b:
	bz = 2
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[6]))))
	G = ao * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	if uint32(bA) <= uint32(w) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7]))) = w + ap
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(w)>>4)))) = uint8(bC)
	d = w
N:
	aq = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	x = bE + d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	cP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	Fn10109(m, d, 0, b+16)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	Fn10109(m, d, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 2752
	return
a:
	return
o:
	f = base.I32_trunc_sat_f64_u(cT)
	goto p
d:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	Fn9162(m, b+688, b+496, 245536, 3120576)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(cV)
	goto t
e:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	Fn9162(m, b+608, b+464, 245536, 3120720)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto v
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	j = base.I32_trunc_sat_f64_u(cX)
	goto y
f:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	Fn9162(m, b+608, b+416, 268080, 3120864)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto A
g:
	U = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 7 {
		goto P
	}
	l = U
Q:
	if l == 0 {
		n = U
		goto R
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bb
R:
	if n == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[61])))
	if int32(uint32(B)>>16) != n {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + bc
	W = B & 65535
	X = W << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b8
	c0 = *(*float64)(unsafe.Add(a, uint32(V+X+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c0
S:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aF
	cb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	if base.I32_wrap_i64(aF) == 0 {
		goto O
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	Fn9166(m, b+608, b+288, 263400, b+272, 3121008, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ch
	Y = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ci == 7 {
		goto T
	}
	o = Y
U:
	if o == 0 {
		p = Y
		goto V
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bf
V:
	if p == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[62])))
	if int32(uint32(C)>>16) != p {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bg
	aa = C & 65535
	ab = aa << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cj
	c2 = *(*float64)(unsafe.Add(a, uint32(Z+ab+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c2
W:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn9881(m, b+624, b+240, b+224)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
B:
	if aE == 0 {
		goto h
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	ba = Fn10003(m, b+320)
	a = m.M
	if ba == 0 {
		goto h
	}
	goto g
P:
	l = base.I32_trunc_sat_f64_u(cZ)
	goto Q
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn9162(m, b+608, b+304, 245536, 3120936)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto S
T:
	o = base.I32_trunc_sat_f64_u(c1)
	goto U
m:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	Fn9162(m, b+608, b+256, 277072, 3121080)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto W
C:
	q = base.I32_trunc_sat_f64_u(c3)
	goto D
i:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	Fn9162(m, b+608, b+208, 277048, 3121152)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto F
G:
	s = base.I32_trunc_sat_f64_u(c5)
	goto H
j:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	Fn9162(m, b+608, b+160, 245536, 3121224)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto J
k:
	ak = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cJ == 7 {
		goto X
	}
	u = ak
Y:
	if u == 0 {
		v = ak
		goto Z
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bv
Z:
	if v == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[63])))
	if int32(uint32(F)>>16) != v {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	al = c + bw
	am = F & 65535
	an = am << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	c8 = *(*float64)(unsafe.Add(a, uint32(al+an+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = c8
aa:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	Fn9881(m, b+624, b+48, b+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
L:
	if aN == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	bu = Fn10003(m, b+80)
	a = m.M
	if bu == 0 {
		goto b
	}
	goto k
X:
	u = base.I32_trunc_sat_f64_u(c7)
	goto Y
n:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn9162(m, b+608, b+64, 277072, 3121368)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto aa
M:
	bD = Fn10019(m, ap, 72)
	a = m.M
	d = bD
	goto N
}
func Fn8451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aD, a, aE, aF, aG, d, G, aH, n, aI, aJ, aK, H, aL, I, r int32
	var e, J, K, aM, aN, L, aO, s, aP, aQ, aR, N, aS, aT, aU, o int32
	var l, aV, O, t, k, aW, aX, aY, P, aZ, Q, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, R, a9, u, ba, bb, S, T, bc, bd, be int32
	var c, U, V, W, p, X, Y, bf, bg, bh, bi, bj, bk, Z, aa, bl int64
	var bm, bn, bo, g, bp, bq, br, bs, h, ab, ac, bt, bu, bv, bw, bx int64
	var ad, ae, by, af, bz, bA, v, ag, ah, bB, bC, ai, aj, w, ak, q int64
	var i, bD, x, al, bE, bF, am, an, ao, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, ap, aq, bO, bP, bQ, ar, as, bR, bS, at, au, bT, bU, bV, y int64
	var j, av, z, bW, aw, bX, bY, ax, A, B, C, bZ, b0, ay, az, f int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, aA, aB, ch, ci, cj, ck, aC, cl, cm, cn, co, cp float64
	var D, cq, E, F float64
	_ = bc
	aD = m.G0
	a = aD - 3104
	m.G0 = a
	if 33030144 <= uint32(a+1056) {
		goto k
	}
	aE = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aE-(a+1056)) < 131073 {
		goto k
	}
	Fn8678(m, a+1056)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
k:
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
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = U
	V = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = V
	W = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	Fn8869(m, l0, a+592, a+576, a+560)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	G = d + l1
	aH = *(*int32)(unsafe.Add(b, uint32(G)))
	n = d + aH
	cd = *(*float64)(unsafe.Add(b, uint32(n)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = cd
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = p
	X = int64(*(*uint8)(unsafe.Add(b, uint32(n)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = X
	ce = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[64])))
	Y = int64(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = ce
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Y
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bg
	Fn9876(m, a+1008, a+544, a+528, a+512, a+496)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bk
	Fn9934(m, a+992, a+480)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = Z
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1000)))
	if aa == 72 {
		goto r
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bm
	Fn9115(m, a+976, a+464)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bo
	Fn10116(m, a+448)
	b = m.M
r:
	H = 0
	aL = *(*int32)(unsafe.Add(b, _consts[4]))
	cf = *(*float64)(unsafe.Add(b, uint32(a)+992))
	I = base.I32_trunc_sat_f64_u(cf)
	r = d + I
	e = H
	J = H
s:
	if aa != 72 {
		goto t
	}
	K = *(*int32)(unsafe.Add(b, uint32(r)))
	if K <= e {
		goto c
	}
	if uint32(K) <= uint32(e) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(aM) <= uint32(e) {
		goto d
	}
	aN = *(*int32)(unsafe.Add(b, uint32(r)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+aN+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = g
e:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ae
	by = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = by
	if base.I32_wrap_i64(ae) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(I)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = af
	bz = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bz
	Fn9424(m, a+944, a+384, e)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
v:
	o = e + 1
f:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bA
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = v
	ag = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ag
	l = base.I32_wrap_i64(ag)
	if uint32(l+-80) < 12 {
		am = v
		goto l
	}
	ci = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ah = 0
	if l == 72 {
		q = ah
		goto m
	}
	if l == 195 {
		q = ah
		goto m
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bC
	Fn9115(m, a+768, a+368)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ai
	Fn10116(m, a+352)
	b = m.M
	cj = *(*float64)(unsafe.Add(b, uint32(a)+944))
	O = base.I32_trunc_sat_f64_u(cj)
	w = *(*int64)(unsafe.Add(b, uint32(a)+952))
	ak = w & 4294967295
	if ak != 0 {
		goto n
	}
	if O != 0 {
		goto n
	}
	q = w
m:
	if l != 72 {
		am = q
		goto l
	}
	t = base.I32_trunc_sat_f64_u(ci)
	k = d + t
	aW = *(*int32)(unsafe.Add(b, uint32(k)))
	if aW == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if aX == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(k)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+aY)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	D = base.F64_reinterpret_i64(i)
	y = 1
o:
	a6 = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(a6) < 2 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(a7) <= 1 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+a8)+8))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = j
h:
	z = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = z
	bW = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bW
	if base.I32_wrap_i64(z) != 0 {
		ax = z
		goto y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(t)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aw
	bX = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bX
	Fn9424(m, a+912, a+320, 1)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+920))
	ax = bY
y:
	cq = *(*float64)(unsafe.Add(b, uint32(a)+912))
	u = 0
	A = q
	E = D
	B = ax
	C = y
	F = cq
p:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = F
	if A != 0 {
		goto z
	}
	if u == 0 {
		goto A
	}
z:
	Fn10117(m)
	b = m.M
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b0
	Fn9116(m, a+768, a+144)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
A:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ay
	Fn10157(m, a+896, a+128, 593160, 6126504)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = E
	S = 0
	T = Fn10106(m, S, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+T))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(T)
	if J&1 != 0 {
		goto B
	}
	bc = Fn10113(m, aL+8202, l1)
	b = m.M
B:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f
	bd = *(*int32)(unsafe.Add(b, uint32(G)))
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cc
	Fn8452(m, a+768, a+112, bd, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	be = m.ExcPending
	if be == 0 {
		e = o
		J = 1
		goto s
	}
a:
	return
d:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ad
	goto e
c:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if bv != 0 {
		goto C
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+976))
	if base.I32_trunc_sat_f64_u(ch) == 0 {
		goto D
	}
C:
	Fn10117(m)
	b = m.M
	bw = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bx
	Fn9116(m, a+768, a+400)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
D:
	m.G0 = a + 3104
	return
t:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bq
	Fn9207(m, a+768, a+432)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bs
	cg = *(*float64)(unsafe.Add(b, uint32(a)+976))
	s = d + base.I32_trunc_sat_f64_u(cg)
	aP = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(aP) < 3 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(aQ) <= 2 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(b, uint32(s)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+aR)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = h
j:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(ac+-1) {
		goto F
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+736))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		o = e
		goto f
	}
	goto c
u:
	if g&4398046511104 != 0 {
		L = a + 768
		*(*int64)(unsafe.Add(b, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
i:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ab
	goto j
E:
	if h&4398046511104 != 0 {
		N = a + 736
		*(*int64)(unsafe.Add(b, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
F:
	if ac == 0 {
		o = e
		goto f
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bu
	aS = Fn10003(m, a+416)
	b = m.M
	if aS == 0 {
		o = e
		goto f
	}
	goto c
q:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	co = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if Q != 67 {
		goto G
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ar
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = as
	bR = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = as
	Fn9060(m, a+768, a+176, a+160)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
H:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	cp = *(*float64)(unsafe.Add(b, uint32(a)+768))
	u = 0
	A = am
	E = co
	B = bV
	C = bQ
	F = cp
	goto p
I:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ap
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aq
	bO = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aq
	Fn9060(m, a+768, a+240, a+224)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto q
n:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bJ
	Fn9207(m, a+768, a+304)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+776))
	cm = *(*float64)(unsafe.Add(b, uint32(a)+768))
	Fn9207(m, a+768, a+288)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+776))
	cn = *(*float64)(unsafe.Add(b, uint32(a)+768))
	u = base.B2i32(ak == 0) | base.B2i32(O != 0)
	A = w
	E = cm
	B = bN
	C = bM
	F = cn
	goto p
l:
	Q = l & -129
	if Q == 67 {
		goto I
	}
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ao
	bG = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	Fn9878(m, a+768, a+272, a+256)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto q
b:
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(t)
	al = 72
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = al
	bE = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bE
	Fn9424(m, a+768, a+336, 0)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+776))
	cl = *(*float64)(unsafe.Add(b, uint32(a)+768))
	D = cl
	y = bF
	goto o
w:
	if i&4398046511104 == 0 {
		goto J
	}
	P = a + 768
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bD = *(*int64)(unsafe.Add(b, uint32(a)+776))
	ck = *(*float64)(unsafe.Add(b, uint32(a)+768))
	aC = ck
	x = bD
K:
	if base.I32_wrap_i64(x) != 0 {
		D = aC
		y = x
		goto o
	}
	goto b
J:
	aC = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	x = int64(uint64(i)>>43) & 255
	goto K
G:
	at = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = at
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = au
	bT = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = au
	Fn9878(m, a+768, a+208, a+192)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto H
g:
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = av
	goto h
x:
	if j&4398046511104 != 0 {
		R = a + 768
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, ai, es, b, Q, bT, aj, ak, al, et, eu, ev, ew, ex, n, R int32
	var ey, ez, eA, aT, eB, am, aU, o, eC, eD, eE, eF, eG, aV, eH, eI int32
	var eJ, eK, eL, eM, bU, aW, eN, c, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var eO, p, b3, q, b4, i, an, S, eP, eQ, eR, b5, b6, eS, eT, eU int32
	var eV, eW, j, k, r, b7, b8, b9, ca, cb, eX, cc, eY, eZ, cd, ce int32
	var s, e0, aX, cf, e1, cg, t, aY, ch, ci, ao, ap, aZ, e2, cj, aq int32
	var a0, u, e3, e4, e5, e6, e7, T, ck, ar, a1, e8, cl, cm, cn, co int32
	var e9, a2, cp, cq, cr, cs, ct, cu, cv, fa, cw, cx, cy, cz, cA, a3 int32
	var cB, as, cC, fb, cD, cE, a4, a5, fc, cF, a6, cG, cH, v, l, cI int32
	var at, cJ, fd, cK, U, a7, fe, cL, ff, cM, cN, fg, cO, au, fh, a8 int32
	var a9, av, cP, cQ, fi, aw, ba, ax, fj, cR, V, cS, cT, fk, cU, cV int32
	var fl, cW, bb, fm, fn, cX, bc, cY, cZ, W, c0, fo, fp, bd, be, bf int32
	var fq, c1, fr, X, fs, c2, c3, c4, c5, w, ft, bg, bh, fu, c6, x int32
	var bi, c7, c8, ay, az, bj, fv, c9, aA, bk, y, fw, fx, fy, fz, fA int32
	var Y, da, aB, bl, fB, db, dc, dd, de, fC, bm, df, dg, dh, di, dj int32
	var dk, dl, fD, dm, dn, do, bn, fE, dp, dq, fF, dr, ds, fG, dt, du int32
	var dv, dw, fH, fI, dx, fJ, dy, dz, fK, bo, fL, z, Z, fM, fN, fO int32
	var bp, fP, aC, bq, A, fQ, fR, fS, fT, fU, br, fV, fW, fX, fY, dA int32
	var aD, bs, B, fZ, f0, f1, f2, f3, C, aa, f4, f5, f6, bt, f7, aE int32
	var bu, D, f8, f9, ga, gb, gc, bv, gd, ge, gf, gg, ab, dB, aF, gh int32
	var gi, dC, gj, gk, gl, gm, dD, f, dE, dF, dG, g, gn, bw, h, dH int32
	var gp, gq, gr, dI, gs, bx, by, gt, gu, dJ, dK, bz, dL, gv, E, ac int32
	var gw, gx, gy, bA, gz, aG, bB, F, gA, gB, gC, gD, gE, aH, gF, gG int32
	var gH, gI, dM, dN, dO, aI, bC, G, gJ, gK, gL, gM, gN, H, ad, gO int32
	var gP, gQ, bD, gR, aJ, bE, I, gS, gT, gU, gV, gW, bF, gX, gY, gZ int32
	var g0, aK, dP, bG, aL, dQ, dR, aM, bH, dS, dT, aN, g1, g2, bI, bJ int32
	var g3, J, ae, g4, g5, g6, bK, g7, aO, bL, K, g8, g9, ha, hb, hc int32
	var bM, hd, he, hf, hg, dU, aP, bN, L, hh, hi, hj, hk, hl, N, af int32
	var hm, hn, ho, bO, hp, aQ, bP, O, hq, hr, hs, ht, hu, bQ, hv, hw int32
	var hx, hy, ag, hz, dV, dW, hA, hB, dX, hC, aR, bR, hD, dY, hE, hF int32
	var dZ, d0, d1, d2, d3, hG, d4, d5, d6, d7, hH, d8, d9, e int32
	var bS, hI, ah, P float64
	var aS, hJ, hK, ea, hL, hM, eb, hN, hO, ec, ed, ee, hP, hQ, hR, ef int64
	var eg, eh, ei, hS, ej, ek, el, hT, hU, hV, em, hW, hX, hY, hZ, en int64
	var h0, h1, h2, h3, h4, h5, eo, h6, h7, h8, h9, ep, ia, ib, ic, id int64
	var eq, ie, ig, ih, ii, er, ij, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ez, eH, eK, eT, fJ, fN, fV, fY, f5, gd, gg, gk, gx, gF, gI, gP
	_, _, _, _, _, _, _, _, _, _, _ = gX, g0, g1, g5, hd, hg, hn, hv, hy, hz, hA
	d = l0
	ai = l3
	es = m.G0
	b = es - 208
	m.G0 = b
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(bS)
	bT = 2147483647
	if uint32(Q) < uint32(bT) {
		goto Q
	}
	aj = bT
R:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = base.I32_wrap_i64(aS)
	if ak == 5 {
		goto S
	}
	al = l2
T:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[66]))
	if eu == et {
		goto U
	}
	ev = *(*int32)(unsafe.Add(a, _consts[67]))
	aW = ev
V:
	eN = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*int32)(unsafe.Add(a, _consts[68]))
	bW = 16
	bX = ai<<8 ^ d<<(uint(bW)%32) ^ al
	bY = (int32(uint32(bX)>>15) ^ bX) * -2048144777
	bZ = (int32(uint32(bY)>>13) ^ bY) * -1028477379
	b0 = (bV + -1) & (int32(uint32(bZ)>>(uint(bW)%32)) ^ bZ)
	b1 = b0 << 1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aW+b1))))
	if b2 == eN {
		cb = b1
		goto W
	}
	eO = *(*int32)(unsafe.Add(a, _consts[66]))
	p = aW
	b3 = b2
	q = bV
	b4 = b0
	i = eO
X:
	an = b3 & 65535
	S = c + i + an*24
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if d != eP {
		j = p
		k = q
		r = i
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eQ != al {
		j = p
		k = q
		r = i
		goto d
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+20)))
	if ai != eR {
		j = p
		k = q
		r = i
		goto d
	}
	if d&-2 == 2 {
		e = an
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if b5 == Q {
		e = an
		goto a
	}
	if ak == 5 {
		j = p
		k = q
		r = i
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+21)))
	if b6&255 == 5 {
		j = p
		k = q
		r = i
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	eb = base.I64_extend_i32_u(b6) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eb
	hN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hO
	eS = Fn10130(m, b+144, b+128)
	a = m.M
	if eS != 0 {
		e = an
		goto a
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[67]))
	eV = *(*int32)(unsafe.Add(a, _consts[68]))
	eW = *(*int32)(unsafe.Add(a, _consts[66]))
	j = eU
	k = eV
	r = eW
d:
	b7 = 1
	b8 = (k + -1) & (b4 + b7)
	b9 = b8 << (uint(b7) % 32)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+j+b9))))
	if ca != 0 {
		p = j
		b3 = ca
		q = k
		b4 = b8
		i = r
		goto X
	}
	cb = b9
W:
	eX = *(*int32)(unsafe.Add(a, _consts[69]))
	if 65534 < eX {
		goto h
	}
	cc = d + -4
	if 4294967293 < uint32(cc) {
		goto s
	}
	if d == 1 {
		goto b
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[66]))
	cd = eZ + d*24
	ce = c + cd
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+6)))
	if 11 < uint32(s) {
		goto Y
	}
	if s == 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aX = c + e0 + 8
	cf = s
Z:
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e1 == l2 {
		goto h
	}
	cg = cf + -1
	if cg == 0 {
		goto s
	}
	aX = aX + 12
	cf = cg
	goto Z
Q:
	aj = Q
	goto R
S:
	al = aj
	goto T
U:
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = 4
	*(*int32)(unsafe.Add(a, _consts[70])) = 1024
	ex = m.G0
	n = ex - 32
	m.G0 = n
	R = 24576
t:
	ey = *(*int32)(unsafe.Add(a, _consts[71]))
	if ey != 0 {
		goto aa
	}
	Fn10023(m)
	a = m.M
	goto t
ab:
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 4096
	*(*int32)(unsafe.Add(a, _consts[66])) = aV
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	bU = Fn10049(m, eM, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[67])) = bU
	aW = bU
	goto V
ac:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eI
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	hM = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(hM) >> 20)
	eJ = *(*int32)(unsafe.Add(a, _consts[75]))
	eK = Fn9991(m, eJ, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = n + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7]))) = o + am
	eD = *(*int32)(unsafe.Add(a, _consts[9]))
	eE = -2
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(o)>>4)))) = uint8(eE)
	if am == 0 {
		aV = o
		goto i
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eG+o, eF, am)
	aV = o
	goto i
aa:
	ez = 0
	hJ = *(*int64)(unsafe.Add(a, _consts[76]))
	hK = *(*int64)(unsafe.Add(a, _consts[77]))
	ea = hJ + hK
	hL = Fn10050(m)
	a = m.M
	if ea < hL {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, ea)
	a = m.M
ae:
	if !(uint32(R) < 8193) {
		eA = Fn10052(m, R, ew)
		a = m.M
		aV = eA
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[78]))))
	eB = Fn10048(m, aT)
	a = m.M
	if eB == 0 {
		goto ac
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[6]))))
	aU = aT * 12
	o = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	eC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[8])))
	if uint32(eC) <= uint32(o) {
		R = am
		goto t
	}
	goto ad
a:
	m.G0 = b + 208
	return e
h:
	e = 0
	goto a
b:
	fJ = 0
	dy = *(*int32)(unsafe.Add(a, _consts[69]))
	dz = *(*int32)(unsafe.Add(a, _consts[70]))
	if dz <= dy {
		goto af
	}
	fK = *(*int32)(unsafe.Add(a, _consts[66]))
	dD = fK
	f = dy
ag:
	dE = f + 1
	if dE < f {
		goto ah
	}
	dF = dE
ai:
	*(*int32)(unsafe.Add(a, _consts[69])) = dF
	dG = c + dD
	g = dG + f*24
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(d)
	gn = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(c+gn+cb))) = uint16(f)
	if 4294967293 < uint32(cc) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(ak)
	bw = dG + d*24
	h = int32(*(*uint16)(unsafe.Add(a, uint32(bw)+6)))
	dH = h + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(dH)
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h3
	gp = Fn9209(m, b)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto aj
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+22)))
	dI = 0
	gs = base.B2i32(gp != -1) | base.B2i32(gr != dI)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(gs)
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	by = c + bx
	if bx == dI {
		goto v
	}
	gt = *(*int32)(unsafe.Add(a, uint32(by)))
	if gt != h {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if gu != h {
		bH = bx
		goto w
	}
v:
	dJ = h << 1
	dK = 4
	if uint32(dK) < uint32(dJ) {
		goto ak
	}
	bz = dK
al:
	dL = bz * 12
	if uint32(h) < 342 {
		goto am
	}
	gv = m.G0
	E = gv - 32
	m.G0 = E
	ac = dL + 8
x:
	gw = *(*int32)(unsafe.Add(a, _consts[71]))
	if gw != 0 {
		goto an
	}
	Fn10023(m)
	a = m.M
	goto x
s:
	if d != 2 {
		goto b
	}
	if Q == 0 {
		goto b
	}
	cA = 80
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cB = a3 + cA
	if a3 < 4 {
		a4 = cA
		a5 = 374761393
		goto ao
	}
	as = 84
	cC = 374761393
ap:
	fb = *(*int32)(unsafe.Add(a, uint32(c+as)))
	cD = base.I32_rotl(fb*-1028477379+cC, int32(17)) * 668265263
	cE = as + 4
	if cE <= cB {
		as = cE
		cC = cD
		goto ap
	}
	a4 = as + 0
	a5 = cD
ao:
	if a4 == cB {
		a6 = a5
		goto aq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+a4)+4))
	cF = -1
	a6 = base.I32_rotl(fc&int32(int64(cF<<(uint(a3<<3)%32))^int64(cF))*-1028477379+a5, int32(17)) * 668265263
aq:
	cG = (int32(uint32(a6)>>15) ^ a6) * -2048144777
	cH = (int32(uint32(cG)>>13) ^ cG) * -1028477379
	v = int32(uint32(cH)>>16) ^ cH
	l = c + Q
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	switch cI {
	case 0:
		goto ar
	case 1:
		goto c
	default:
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[66]))
	c3 = cI * 24
	c4 = c2 + c3
	c5 = c + c4
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c5)+6)))
	if 11 < uint32(w) {
		goto as
	}
	if w == 0 {
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	bg = c + ft + 8
	bh = 0
at:
	fu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fu == v {
		goto au
	}
	c6 = bh + 1
	if w != c6 {
		bg = bg + 12
		bh = c6
		goto at
	}
c:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if dw&64 != 0 {
		goto av
	}
	fH = dw | 64
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(fH)
	goto h
Y:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = t + cd
	ch = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ao = 32
aw:
	ap = ao << 1
	if ao < s<<1 {
		ao = ap
		goto aw
	}
	aZ = ao + -1
	if ch != 0 {
		cp = ch
		goto ax
	}
	if uint32(ap) < 8193 {
		goto ay
	}
	e2 = Fn10019(m, ap, 0)
	a = m.M
	T = e2
j:
	ck = 2147483647
	if uint32(T) < uint32(ck) {
		goto az
	}
	ar = ck
aA:
	if s < 1 {
		goto aB
	}
	a1 = 0
aC:
	e8 = *(*int32)(unsafe.Add(a, uint32(t+ci+8+a1*12)))
	cl = e8
aD:
	cm = cl & aZ
	cn = 1
	co = t + ar + cm<<(uint(cn)%32)
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	if e9 != 0 {
		cl = cm + cn
		goto aD
	}
	a2 = a1 + 1
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(a2)
	if a2 < s {
		a1 = a2
		goto aC
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = ar
	cp = ar
ax:
	cq = t + cp
	cr = l2 & aZ
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cq+cr<<1))))
	if cs == 0 {
		goto y
	}
	ct = cs
	cu = cr
aE:
	cv = ct & 65535
	fa = *(*int32)(unsafe.Add(a, uint32(t+ci+-4+cv*12)))
	if fa == l2 {
		goto aF
	}
	cw = 1
	cx = (cu + cw) & aZ
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cq+cx<<(uint(cw)%32)))))
	if cy == 0 {
		goto y
	}
	ct = cy
	cu = cx
	goto aE
z:
	if cz == 0 {
		goto b
	}
	e = eY
	goto a
ay:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>3))+uint32(_consts[78]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[6]))))
	a0 = cj * 12
	u = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	if uint32(e3) <= uint32(u) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7]))) = u + aq
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[9]))
	e6 = 254
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(u)>>4)))) = uint8(e6)
	if aq == e4 {
		T = u
		goto j
	}
	base.MemoryFill(m, t+u, int32(0), aq)
	T = u
	goto j
aG:
	e7 = Fn10019(m, aq, 0)
	a = m.M
	T = e7
	goto j
az:
	ar = T
	goto aA
y:
	cz = 0
	goto z
aF:
	cz = cv
	goto z
A:
	if dv != 0 {
		goto b
	}
	goto c
B:
	if base.F64_lt(P, float64(0)) != 0 {
		goto aH
	}
	dt = 2147483647
aI:
	if base.F64_ne(P, P) != 0 {
		goto aJ
	}
	du = dt
aK:
	dv = du
	goto A
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bS
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cJ&8 != 0 {
		goto aL
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l)))
	cK = fd * 20
	if cK < 1 {
		goto c
	}
	U = at
aM:
	a7 = c + U
	fe = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fe != v {
		goto aN
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if cL == 80 {
		X = U
		goto e
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(a7+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cL)
	ed = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ed
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ec
	hP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hP
	ff = Fn10130(m, b+64, b+48)
	a = m.M
	if ff != 0 {
		X = U
		goto e
	}
aN:
	cM = U + 20
	if cM < cK+at {
		U = cM
		goto aM
	}
	goto c
e:
	if X == 0 {
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = base.F64_add(base.F64_div(base.F64_convert_i32_s(X-fs), float64(20)), float64(1))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto B
	}
	dv = base.I32_trunc_sat_f64_s(P)
	goto A
aL:
	if cJ&32 == 0 {
		goto aO
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hR
	cN = b + 192
	fg = 0
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	hI = *(*float64)(unsafe.Add(a, uint32(b+112)))
	au = cO + base.I32_trunc_sat_f64_u(hI)
	fh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a8 = cO + fh
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+19)))
	av = a9 & 31
	cP = *(*int32)(unsafe.Add(a, uint32(au)))
	cQ = int32(1) << (uint(a9) % 32)
	if cQ < 16 {
		aw = fg
		goto C
	}
	if 15 < uint32(av) {
		goto aP
	}
	ah = base.F64_convert_i32_u(int32(5) << (uint(av) % 32))
aQ:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto D
	}
	aw = base.I32_trunc_sat_f64_s(ah)
C:
	ba = int32(int64(a8) + int64(int32(20)<<(uint(a9)%32)))
	if aw == 0 {
		goto aR
	}
	base.MemoryFill(m, ba, int32(0), aw)
aR:
	if cP < 1 {
		goto aS
	}
	ax = 0
aT:
	fj = *(*int32)(unsafe.Add(a, uint32(a8+ax*20)))
	cR = fj
aU:
	V = cR & int32(int64(int32(2)<<(uint(av)%32))+int64(int32(-1)))
	if cQ < 32769 {
		goto aV
	}
	cS = 2
	cT = ba + int32(uint32(V)>>(uint(cS)%32))*20 + V<<(uint(cS)%32)&12
	fk = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fk != 0 {
		goto E
	}
	cU = ax + 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	bb = cU
aW:
	if bb != cP {
		ax = bb
		goto aT
	}
aS:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(cN))) = ef
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = ef
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	fn = fm & 223
	*(*uint8)(unsafe.Add(a, uint32(au)+4)) = uint8(fn)
aO:
	cX = c + at
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+19)))
	cY = int32(int64(cX) + int64(int32(20)<<(uint(bc)%32)))
	cZ = v
aX:
	W = cZ & int32(int64(int32(2)<<(uint(bc)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bc)%32) < 32769 {
		goto aY
	}
	c0 = 2
	fo = *(*int32)(unsafe.Add(a, uint32(cY+int32(uint32(W)>>(uint(c0)%32))*20+W<<(uint(c0)%32)&12)))
	bd = fo
aZ:
	if bd == 0 {
		goto c
	}
	be = at + -20 + bd*20
	bf = c + be
	fq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fq != v {
		goto a0
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if c1 == 80 {
		X = be
		goto e
	}
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(c1)
	eh = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eg
	hS = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hS
	fr = Fn10130(m, b+96, b+80)
	a = m.M
	if fr != 0 {
		X = be
		goto e
	}
a0:
	cZ = W + 1
	goto aX
D:
	fi = Fn10005(m, ah)
	a = m.M
	aw = fi
	goto C
aP:
	ah = base.F64_convert_i32_s(int32(10) << (uint(av) % 32))
	goto aQ
a1:
	cW = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(cV))) = uint16(cW)
	bb = cW
	goto aW
E:
	cR = V + 1
	goto aU
aV:
	cV = ba + V>>3*20 + V<<1&14
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	if fl == 0 {
		goto a1
	}
	goto E
aY:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(cY+W>>3*20+W<<1&14))))
	bd = fp
	goto aZ
F:
	fF = *(*int32)(unsafe.Add(a, uint32(c+dp+c3)+8))
	dr = c + fF + dq*12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ds == 80 {
		goto b
	}
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(dr+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(ds)
	ek = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ej
	hT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hT
	fG = Fn10130(m, b+32, b+16)
	a = m.M
	if fG == 0 {
		goto c
	}
	goto b
au:
	dp = c2
	dq = bh + 1
	goto F
as:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = x + c4
	c7 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ay = 32
a2:
	az = ay << 1
	if ay < w<<1 {
		ay = az
		goto a2
	}
	bj = ay + -1
	if c7 != 0 {
		df = c7
		goto a3
	}
	if uint32(az) < 8193 {
		goto a4
	}
	fv = Fn10019(m, az, 0)
	a = m.M
	Y = fv
k:
	da = 2147483647
	if uint32(Y) < uint32(da) {
		goto a5
	}
	aB = da
a6:
	if w < 1 {
		goto a7
	}
	bl = 0
a8:
	fB = *(*int32)(unsafe.Add(a, uint32(x+c8+8+bl*12)))
	db = fB
a9:
	dc = db & bj
	dd = 1
	de = x + aB + dc<<(uint(dd)%32)
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	if fC != 0 {
		db = dc + dd
		goto a9
	}
	bm = bl + 1
	*(*uint16)(unsafe.Add(a, uint32(de))) = uint16(bm)
	if bm < w {
		bl = bm
		goto a8
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = aB
	df = aB
a3:
	dg = x + df
	dh = v & bj
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dg+dh<<1))))
	if di == 0 {
		goto G
	}
	dj = di
	dk = dh
ba:
	dl = dj & 65535
	fD = *(*int32)(unsafe.Add(a, uint32(x+c8+-4+dl*12)))
	if fD == v {
		goto bb
	}
	dm = 1
	dn = (dk + dm) & bj
	do = int32(*(*uint16)(unsafe.Add(a, uint32(dg+dn<<(uint(dm)%32)))))
	if do == 0 {
		goto G
	}
	dj = do
	dk = dn
	goto ba
H:
	if bn == 0 {
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, _consts[66]))
	dp = fE
	dq = bn
	goto F
a4:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>3))+uint32(_consts[78]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c9<<1)+uint32(_consts[6]))))
	bk = c9 * 12
	y = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	fw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	if uint32(fw) <= uint32(y) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7]))) = y + aA
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	fz = 254
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(y)>>4)))) = uint8(fz)
	if aA == fx {
		Y = y
		goto k
	}
	base.MemoryFill(m, x+y, int32(0), aA)
	Y = y
	goto k
bc:
	fA = Fn10019(m, aA, 0)
	a = m.M
	Y = fA
	goto k
a5:
	aB = Y
	goto a6
G:
	bn = 0
	goto H
bb:
	bn = dl
	goto H
aH:
	dt = -2147483648
	goto aI
aJ:
	du = 0
	goto aK
av:
	fI = 0
	dx = *(*int32)(unsafe.Add(a, _consts[79]))
	if 2047 < dx {
		e = fI
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = dx + 1
	goto b
af:
	bo = dz * 48
	if uint32(bo) < 8193 {
		goto bd
	}
	fL = m.G0
	z = fL - 32
	m.G0 = z
	Z = bo
I:
	fM = *(*int32)(unsafe.Add(a, _consts[71]))
	if fM != 0 {
		goto be
	}
	Fn10023(m)
	a = m.M
	goto I
f:
	dB = 2147483647
	if uint32(ab) < uint32(dB) {
		goto bf
	}
	aF = dB
bg:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[70]))
	dC = gi * 24
	if dC == gh {
		goto bh
	}
	gj = *(*int32)(unsafe.Add(a, _consts[66]))
	base.MemoryCopy(m, c+aF, c+gj, dC)
bh:
	gk = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = aF
	gl = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = gl << 1
	gm = *(*int32)(unsafe.Add(a, _consts[69]))
	dD = aF
	f = gm
	goto ag
bd:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bo)>>3))+uint32(_consts[78]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[6]))))
	bs = dA * 12
	B = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[8])))
	if uint32(fZ) <= uint32(B) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7]))) = B + aD
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[9]))
	f2 = 254
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(B)>>4)))) = uint8(f2)
	if aD == f0 {
		ab = B
		goto f
	}
	base.MemoryFill(m, c+B, int32(0), aD)
	ab = B
	goto f
bj:
	ab = br
	goto f
bk:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = fW
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	hX = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(hX) >> 20)
	fX = *(*int32)(unsafe.Add(a, _consts[75]))
	fY = Fn9991(m, fX, 33555012, z)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = z + 32
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7]))) = A + aC
	fR = *(*int32)(unsafe.Add(a, _consts[9]))
	fS = -2
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(A)>>4)))) = uint8(fS)
	if aC == 0 {
		br = A
		goto l
	}
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fU+A, fT, aC)
	br = A
	goto l
be:
	fN = 0
	hU = *(*int64)(unsafe.Add(a, _consts[76]))
	hV = *(*int64)(unsafe.Add(a, _consts[77]))
	em = hU + hV
	hW = Fn10050(m)
	a = m.M
	if em < hW {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, em)
	a = m.M
bm:
	if !(uint32(Z) < 8193) {
		fO = Fn10052(m, Z, 0)
		a = m.M
		br = fO
		goto l
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[78]))))
	fP = Fn10048(m, bp)
	a = m.M
	if fP == 0 {
		goto bk
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[6]))))
	bq = bp * 12
	A = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[8])))
	if uint32(fQ) <= uint32(A) {
		Z = aC
		goto I
	}
	goto bl
bi:
	f3 = m.G0
	C = f3 - 32
	m.G0 = C
	aa = aD
J:
	f4 = *(*int32)(unsafe.Add(a, _consts[71]))
	if f4 != 0 {
		goto bn
	}
	Fn10023(m)
	a = m.M
	goto J
bo:
	ab = bv
	goto f
bp:
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = ge
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	h1 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(h1) >> 20)
	gf = *(*int32)(unsafe.Add(a, _consts[75]))
	gg = Fn9991(m, gf, 33555012, C)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = C + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7]))) = D + aE
	f9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ga = -2
	*(*uint8)(unsafe.Add(a, uint32(f9+int32(uint32(D)>>4)))) = uint8(ga)
	if aE == 0 {
		bv = D
		goto m
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gc+D, gb, aE)
	bv = D
	goto m
bn:
	f5 = 0
	hY = *(*int64)(unsafe.Add(a, _consts[76]))
	hZ = *(*int64)(unsafe.Add(a, _consts[77]))
	en = hY + hZ
	h0 = Fn10050(m)
	a = m.M
	if en < h0 {
		goto br
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, en)
	a = m.M
br:
	if !(uint32(aa) < 8193) {
		f6 = Fn10052(m, aa, 0)
		a = m.M
		bv = f6
		goto m
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[78]))))
	f7 = Fn10048(m, bt)
	a = m.M
	if f7 == 0 {
		goto bp
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[6]))))
	bu = bt * 12
	D = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[8])))
	if uint32(f8) <= uint32(D) {
		aa = aE
		goto J
	}
	goto bq
bf:
	aF = ab
	goto bg
ah:
	dF = 2147483647
	goto ai
u:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[69]))
	bI = *(*int32)(unsafe.Add(a, _consts[68]))
	if g2<<1 <= bI {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = bI << 1
	bJ = bI << 2
	if uint32(bJ) < 8193 {
		goto bs
	}
	g3 = m.G0
	J = g3 - 32
	m.G0 = J
	ae = bJ
K:
	g4 = *(*int32)(unsafe.Add(a, _consts[71]))
	if g4 != 0 {
		goto bt
	}
	Fn10023(m)
	a = m.M
	goto K
aj:
	return 0
w:
	dS = c + bH
	*(*int32)(unsafe.Add(a, uint32(dS))) = dH
	dT = 12
	aN = dS + h*dT
	*(*uint8)(unsafe.Add(a, uint32(aN+17))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(aN+16))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(aN+dT))) = aj
	*(*int32)(unsafe.Add(a, uint32(aN+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bH
	goto u
ak:
	bz = dJ
	goto al
n:
	*(*int32)(unsafe.Add(a, uint32(c+aM)+4)) = bz
	bH = aM
	goto w
L:
	dQ = h * 12
	if dQ == 0 {
		aM = aL
		goto n
	}
	dR = 8
	base.MemoryCopy(m, c+aL+dR, by+dR, dQ)
	aM = aL
	goto n
am:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dL+15)>>3))+uint32(_consts[78]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(dO<<1)+uint32(_consts[6]))))
	bC = dO * 12
	G = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[7])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[8])))
	if uint32(gJ) <= uint32(G) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[7]))) = G + aI
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[9]))
	gM = 254
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(G)>>4)))) = uint8(gM)
	if aI == gK {
		aK = G
		goto M
	}
	base.MemoryFill(m, c+G, int32(0), aI)
	aK = G
M:
	dP = 2147483647
	if uint32(aK) < uint32(dP) {
		goto bv
	}
	bG = dP
bw:
	if h == 0 {
		aM = bG
		goto n
	}
	aL = bG
	goto L
bx:
	dM = 2147483647
	if uint32(aH) < uint32(dM) {
		goto by
	}
	dN = dM
bz:
	aL = dN
	goto L
bA:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = gG
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	h7 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(h7) >> 20)
	gH = *(*int32)(unsafe.Add(a, _consts[75]))
	gI = Fn9991(m, gH, 33555012, E)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = E + 32
	goto bx
bB:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7]))) = F + aG
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	gC = -2
	*(*uint8)(unsafe.Add(a, uint32(gB+int32(uint32(F)>>4)))) = uint8(gC)
	if aG == 0 {
		aH = F
		goto o
	}
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gE+F, gD, aG)
	aH = F
	goto o
an:
	gx = 0
	h4 = *(*int64)(unsafe.Add(a, _consts[76]))
	h5 = *(*int64)(unsafe.Add(a, _consts[77]))
	eo = h4 + h5
	h6 = Fn10050(m)
	a = m.M
	if eo < h6 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, eo)
	a = m.M
bC:
	if !(uint32(ac) < 8193) {
		gy = Fn10052(m, ac, 0)
		a = m.M
		aH = gy
		goto o
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[78]))))
	gz = Fn10048(m, bA)
	a = m.M
	if gz == 0 {
		goto bA
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[6]))))
	bB = bA * 12
	F = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7])))
	gA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[8])))
	if uint32(gA) <= uint32(F) {
		ac = aG
		goto x
	}
	goto bB
by:
	dN = aH
	goto bz
bu:
	gN = m.G0
	H = gN - 32
	m.G0 = H
	ad = aI
N:
	gO = *(*int32)(unsafe.Add(a, _consts[71]))
	if gO != 0 {
		goto bD
	}
	Fn10023(m)
	a = m.M
	goto N
bE:
	aK = bF
	goto M
bF:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = gY
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	ib = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(ib) >> 20)
	gZ = *(*int32)(unsafe.Add(a, _consts[75]))
	g0 = Fn9991(m, gZ, 33555012, H)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = H + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7]))) = I + aJ
	gT = *(*int32)(unsafe.Add(a, _consts[9]))
	gU = -2
	*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(I)>>4)))) = uint8(gU)
	if aJ == 0 {
		bF = I
		goto p
	}
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gW+I, gV, aJ)
	bF = I
	goto p
bD:
	gP = 0
	h8 = *(*int64)(unsafe.Add(a, _consts[76]))
	h9 = *(*int64)(unsafe.Add(a, _consts[77]))
	ep = h8 + h9
	ia = Fn10050(m)
	a = m.M
	if ep < ia {
		goto bH
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, ep)
	a = m.M
bH:
	if !(uint32(ad) < 8193) {
		gQ = Fn10052(m, ad, 0)
		a = m.M
		bF = gQ
		goto p
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[78]))))
	gR = Fn10048(m, bD)
	a = m.M
	if gR == 0 {
		goto bF
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[6]))))
	bE = bD * 12
	I = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7])))
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[8])))
	if uint32(gS) <= uint32(I) {
		ad = aJ
		goto N
	}
	goto bG
bv:
	bG = aK
	goto bw
g:
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = ag
	dV = *(*int32)(unsafe.Add(a, _consts[69]))
	if dV < 5 {
		e = f
		goto a
	}
	dW = c + ag
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[68]))
	dX = hB + -1
	hC = *(*int32)(unsafe.Add(a, _consts[66]))
	aR = 4
bI:
	bR = c + hC + aR*24
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+4)))
	dY = 16
	hE = *(*int32)(unsafe.Add(a, uint32(bR)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+20)))
	dZ = hD<<(uint(dY)%32) ^ hE ^ hF<<8
	d0 = (int32(uint32(dZ)>>15) ^ dZ) * -2048144777
	d1 = (int32(uint32(d0)>>13) ^ d0) * -1028477379
	d2 = (int32(uint32(d1)>>(uint(dY)%32)) ^ d1) & dX
	d3 = dW + d2<<1
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	if hG == 0 {
		d8 = d3
		goto bJ
	}
	d4 = d2
bK:
	d5 = 1
	d6 = (d4 + d5) & dX
	d7 = dW + d6<<(uint(d5)%32)
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	if hH != 0 {
		d4 = d6
		goto bK
	}
	d8 = d7
bJ:
	*(*uint16)(unsafe.Add(a, uint32(d8))) = uint16(aR)
	d9 = aR + 1
	if d9 < dV {
		aR = d9
		goto bI
	}
	e = f
	goto a
bs:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ+7)>>3))+uint32(_consts[78]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[6]))))
	bN = dU * 12
	L = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[7])))
	hh = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[8])))
	if uint32(hh) <= uint32(L) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[7]))) = L + aP
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[9]))
	hk = 254
	*(*uint8)(unsafe.Add(a, uint32(hj+int32(uint32(L)>>4)))) = uint8(hk)
	if aP == hi {
		ag = L
		goto g
	}
	base.MemoryFill(m, c+L, int32(0), aP)
	ag = L
	goto g
bM:
	ag = bM
	goto g
bN:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = he
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	ig = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = int64(uint64(ig) >> 20)
	hf = *(*int32)(unsafe.Add(a, _consts[75]))
	hg = Fn9991(m, hf, 33555012, J)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = J + 32
	goto bM
bO:
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7]))) = K + aO
	g9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ha = -2
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(K)>>4)))) = uint8(ha)
	if aO == 0 {
		bM = K
		goto q
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hc+K, hb, aO)
	bM = K
	goto q
bt:
	g5 = 0
	ic = *(*int64)(unsafe.Add(a, _consts[76]))
	id = *(*int64)(unsafe.Add(a, _consts[77]))
	eq = ic + id
	ie = Fn10050(m)
	a = m.M
	if eq < ie {
		goto bP
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, eq)
	a = m.M
bP:
	if !(uint32(ae) < 8193) {
		g6 = Fn10052(m, ae, 0)
		a = m.M
		bM = g6
		goto q
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[78]))))
	g7 = Fn10048(m, bK)
	a = m.M
	if g7 == 0 {
		goto bN
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[6]))))
	bL = bK * 12
	K = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[8])))
	if uint32(g8) <= uint32(K) {
		ae = aO
		goto K
	}
	goto bO
bL:
	hl = m.G0
	N = hl - 32
	m.G0 = N
	af = aP
O:
	hm = *(*int32)(unsafe.Add(a, _consts[71]))
	if hm != 0 {
		goto bQ
	}
	Fn10023(m)
	a = m.M
	goto O
bR:
	ag = bQ
	goto g
bS:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(N+16))) = hw
	*(*int32)(unsafe.Add(a, uint32(N))) = af
	ik = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = int64(uint64(ik) >> 20)
	hx = *(*int32)(unsafe.Add(a, _consts[75]))
	hy = Fn9991(m, hx, 33555012, N)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = N + 32
	goto bR
P:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[7]))) = O + aQ
	hr = *(*int32)(unsafe.Add(a, _consts[9]))
	hs = -2
	*(*uint8)(unsafe.Add(a, uint32(hr+int32(uint32(O)>>4)))) = uint8(hs)
	if aQ == 0 {
		bQ = O
		goto r
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hu+O, ht, aQ)
	bQ = O
	goto r
bQ:
	hn = 0
	ih = *(*int64)(unsafe.Add(a, _consts[76]))
	ii = *(*int64)(unsafe.Add(a, _consts[77]))
	er = ih + ii
	ij = Fn10050(m)
	a = m.M
	if er < ij {
		goto bT
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, er)
	a = m.M
bT:
	if !(uint32(af) < 8193) {
		ho = Fn10052(m, af, 0)
		a = m.M
		bQ = ho
		goto r
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[78]))))
	hp = Fn10048(m, bO)
	a = m.M
	if hp == 0 {
		goto bS
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[6]))))
	bP = bO * 12
	O = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[7])))
	hq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[8])))
	if uint32(hq) <= uint32(O) {
		af = aQ
		goto O
	}
	goto P
	goto P
}
func Fn9363(m *base.Module) int32 {
	b := m.M
	var aG, a, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var c, d, e, f, g, h, i, a5, a6, j, k, l, n, a7, a8, o int64
	var p, q, r, a9, ba, s, t, u, v, bb, bc, w, x, y, z, bd int64
	var be, A, B, C, D, bf, bg, E, F, G, H, bh, bi, I, J, K int64
	var L, bj, bk, N, O, P, Q, bl, bm, R, S, T, U, bn, bo, V int64
	var W, X, Y, bp, bq, Z, aa, ab, ac, br, bs, ad, ae, af, ag, bt int64
	var bu, ah, ai, aj, ak, bv, bw, al, am, an, ao, bx, by, ap, aq, ar int64
	var as, bz, bA, at, au, av, aw, bB, bC, ax, ay, az, aA, bD, bE, aB int64
	var aC, aD, aE, bF, bG, aF, bH, bI, bJ, bK, bL int64
	aG = m.G0
	a = aG - 1664
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	aH = *(*int32)(unsafe.Add(b, _consts[80]))
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[80])) = 1
	d = 4680771632535437312
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	Fn9295(m, a+1648, a+960)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f
	g = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = g
	h = 4680884882233098240
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = i
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = a6
	Fn9136(m, a+1584, a+944, a+928, a+912, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = 4679241662105387008
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = k
	l = 4680893128570306560
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = n
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a8
	Fn9136(m, a+1584, a+896, a+880, a+864, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = 4679242761617014784
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = p
	q = 4680878834919145472
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = r
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ba
	Fn9136(m, a+1584, a+848, a+832, a+816, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = 4679243861128642560
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = t
	u = 4680879934430773248
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = v
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bc
	Fn9136(m, a+1584, a+800, a+784, a+768, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = 4679244960640270336
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = x
	y = 4680883232965656576
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = z
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = be
	Fn9136(m, a+1584, a+752, a+736, a+720, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	A = 4679246060151898112
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = B
	C = 4680876635895889920
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bg
	Fn9136(m, a+1584, a+704, a+688, a+672, 10)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = 4679247159663525888
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = F
	G = 4680883782721470464
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = H
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bi
	Fn9136(m, a+1584, a+656, a+640, a+624, 10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	I = 4680702363302887424
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = J
	K = 4680885431988912128
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = L
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bk
	Fn9136(m, a+1584, a+608, a+592, a+576, 10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = 4679247709419339776
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = O
	P = 4680884332477284352
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Q
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bm
	Fn9136(m, a+1584, a+560, a+544, a+528, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = 4679248808930967552
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = S
	T = 4680879384674959360
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = U
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bo
	Fn9136(m, a+1584, a+512, a+496, a+480, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = 4679249908442595328
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = W
	X = 4680880484186587136
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = Y
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bq
	Fn9136(m, a+1584, a+464, a+448, a+432, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = 4679252107465850880
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aa
	ab = 4680881033942401024
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ac
	br = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bs
	Fn9136(m, a+1584, a+416, a+400, a+384, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ad = 4679254306489106432
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ae
	af = 4680881583698214912
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bu
	Fn9136(m, a+1584, a+368, a+352, a+336, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = 4679255955756548096
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ai
	aj = 4680882133454028800
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ak
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bw
	Fn9136(m, a+1584, a+320, a+304, a+288, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	al = 4679258154779803648
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = am
	an = 4680878285163331584
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ao
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = by
	Fn9136(m, a+1584, a+272, a+256, a+240, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ap = 4679259804047245312
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aq
	ar = 4680877735407517696
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bA
	Fn9136(m, a+1584, a+224, a+208, a+192, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	at = 4679261453314686976
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = au
	av = 4680877185651703808
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aw
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bC
	Fn9136(m, a+1584, a+176, a+160, a+144, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ax = 4679262552826314752
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ay
	az = 4680882683209842688
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	Fn9136(m, a+1584, a+128, a+112, a+96, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aB = 4679264202093756416
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aC
	aD = 4680892578814492672
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bG
	Fn9136(m, a+1584, a+80, a+64, a+48, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = 4645322278144311296
	a2 = Fn9364(m)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(a2)
	aF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a))) = bL
	Fn9136(m, a+1584, a+32, a+16, a, 0)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	m.G0 = a + 1664
	return 87824
a:
	return 0
}
