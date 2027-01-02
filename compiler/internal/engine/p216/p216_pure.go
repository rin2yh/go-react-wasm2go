package p216

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p215"
	"math"
	"unsafe"
)

func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, b, aF, aG, aH, aI, aJ, aK, F, g, h, aL, i, s, aM, G int32
	var H, I, aN, aO, aP, aQ, J, t, aR, aS, e, aT, K, j, k, aU int32
	var l, u, aV, L, N, O, aW, aX, aY, v, aZ, a0, a1, a2, a3, P int32
	var a4, w, a5, Q, d, n, a6, o, x, a7, R, S, T, a8, a9, ba int32
	var U, p, bb, q, y, bc, V, W, X, bd, be, Y, z, bf, bg, f int32
	var c, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, Z, aa, bt int64
	var bu, bv, bw, ab, ac, bx, by, bz, bA, bB, bC, bD, bE, A, bF, bG int64
	var bH, bI, bJ, bK, bL, ad, ae, bM, bN, af, bO, bP, B, bQ, bR, bS int64
	var bT, bU, C, bV, bW, bX, D, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var ag, E, b7, b8, b9, ca, cb, cc, cd, ah, ai, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, aj, ak, al, am, cq, cr, cs, ct, cu int64
	var cv, cw, cx int64
	var r, an, cy, cz, ao, ap, aq, ar, cA, cB, as, at, au, av, cC, cD float64
	var aw, cE, ax, ay, az, aA, aB, cF, cG, cH, cI, aC, aD float64
	aE = m.G0
	b = aE - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+784)) < 131073 {
		goto g
	}
	Fn8678(m, b+784)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bi
	Fn10157(m, b+768, b+560, 97528, 3306048)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	aI = Fn10129(m, b+544, 102208, 10)
	a = m.M
	if aI == 0 {
		r = float64(0)
		goto r
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	Fn10157(m, b+752, b+528, 368, 3306120)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	aK = Fn10129(m, b+512, 135208, 5)
	a = m.M
	r = base.F64_convert_i32_s(aK)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = r
	an = float64(0)
	if base.F64_gt(r, an)|base.F64_lt(r, an) != 1 {
		goto s
	}
	F = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto t
	}
	h = F
u:
	if h == 0 {
		i = F
		goto v
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = aL
v:
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(s)>>16) != i {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	G = g + aM
	H = s & 65535
	I = H << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	cz = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cz
w:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	Fn10157(m, b+720, b+480, 245768, 3306264)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	Fn10157(m, l0, b+464, 45288, 3306336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	Fn10157(m, b+704, b+448, 128040, 3306408)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l0)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ac != 1 {
		goto x
	}
	e = base.B2i32(ab == 1) & base.F64_eq(ao, ap)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(e)
s:
	A = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	if 1 < uint64(A+-1) {
		goto y
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto i
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	if 1 < uint64(B+-1) {
		goto z
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+736))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto j
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	if 1 < uint64(E+-1) {
		goto A
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto k
	}
f:
	m.G0 = b + 2832
	return
a:
	return
t:
	h = base.I32_trunc_sat_f64_u(cy)
	goto u
h:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	Fn9162(m, b+608, b+496, 245536, 3306192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
x:
	J = base.I32_wrap_i64(ab)
	t = base.I32_wrap_i64(ac)
	if t&-129 != 67 {
		goto B
	}
	if J&-129 == 67 {
		bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
		bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
		bA = *(*int64)(unsafe.Add(a, uint32(b)+712))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
		aR = Fn10130(m, b+400, b+384)
		a = m.M
		e = aR
		goto b
	}
B:
	if t != J {
		e = 0
		goto b
	}
	if t == 4 {
		bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
		bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
		aS = Fn10146(m, b+432, b+416)
		a = m.M
		e = base.B2i32(aS == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(ao) == base.I32_trunc_sat_f64_u(ap))
	goto b
i:
	K = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto C
	}
	k = K
D:
	if k == 0 {
		l = K
		goto E
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(j+k)+6)))
	l = aU
E:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(j+l<<2&28)+uint32(_consts[3])))
	if int32(uint32(u)>>16) != l {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+k)+12))
	L = j + aV
	N = u & 65535
	O = N << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	cB = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cB
F:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	Fn9881(m, b+592, b+336, b+320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(af+-1) {
		goto G
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+592))
	at = float64(0)
	v = base.F64_gt(as, at) | base.F64_lt(as, at) ^ 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(v)
	goto d
y:
	if A == 0 {
		goto d
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	aT = Fn10003(m, b+368)
	a = m.M
	if aT == 0 {
		goto d
	}
	goto i
C:
	k = base.I32_trunc_sat_f64_u(cA)
	goto D
l:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	Fn9162(m, b+608, b+352, 267952, 3306480)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto F
G:
	if base.B2i32(af == 0) != 0 {
		v = 1
		goto m
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	aY = Fn10003(m, b+304)
	a = m.M
	v = base.B2i32(aY == 0)
	goto m
j:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	Fn10157(m, b+608, b+272, 128040, 3306552)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	bV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	cC = *(*float64)(unsafe.Add(a, uint32(l0)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	Fn10157(m, b+608, b+256, 128016, 3306624)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	if base.I32_wrap_i64(C) == 4 {
		goto n
	}
	if D&4294967295 == 4 {
		goto n
	}
	if C == 1 {
		aw = cC
		goto H
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	Fn9067(m, b+608, b+240)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aw = cD
H:
	if D == 1 {
		P = b + 704
		goto I
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn9067(m, b+576, b+224)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = b + 576
I:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cE = *(*float64)(unsafe.Add(a, uint32(P)))
	ax = base.F64_sub(aw, cE)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ax
	az = ax
J:
	w = base.F64_eq(az, float64(5))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(w)
	goto e
z:
	if B == 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	aZ = Fn10003(m, b+288)
	a = m.M
	if aZ == 0 {
		goto e
	}
	goto j
K:
	if base.I32_wrap_i64(ag) != 1 {
		w = 0
		goto o
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ay) == 5)
	goto o
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	Fn9070(m, b+688, 1, b+208, b+192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if ag != 1 {
		goto K
	}
	az = ay
	goto J
k:
	Q = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto L
	}
	n = Q
M:
	if n == 0 {
		o = Q
		goto N
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = a6
N:
	if o == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[4])))
	if int32(uint32(x)>>16) != o {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	R = d + a7
	S = x & 65535
	T = S << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cb
	cG = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cG
O:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn10157(m, b+672, b+144, 128016, 3306768)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	Fn9870(m, b+656, b+128, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	U = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cm == 7 {
		goto P
	}
	p = U
Q:
	if p == 0 {
		q = U
		goto R
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bb
R:
	if q == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[5])))
	if int32(uint32(y)>>16) != q {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	V = d + bc
	W = y & 65535
	X = W << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cn
	cI = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cI
S:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	Fn10157(m, b+624, b+64, 262992, 3306912)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+624))
	am = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if am != 1 {
		goto T
	}
	f = base.B2i32(al == 1) & base.F64_eq(aC, aD)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(f)
	goto f
A:
	if E == 0 {
		goto f
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	a5 = Fn10003(m, b+176)
	a = m.M
	if a5 == 0 {
		goto f
	}
	goto k
L:
	n = base.I32_trunc_sat_f64_u(cF)
	goto M
p:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	Fn9162(m, b+608, b+160, 262328, 3306696)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto O
P:
	p = base.I32_trunc_sat_f64_u(cH)
	goto Q
q:
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	Fn9162(m, b+608, b+80, 245536, 3306840)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto S
T:
	Y = base.I32_wrap_i64(al)
	z = base.I32_wrap_i64(am)
	if z&-129 != 67 {
		goto U
	}
	if Y&-129 == 67 {
		cq = *(*int64)(unsafe.Add(a, uint32(b)+664))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(b)+656))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(b))) = cs
		ct = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
		bf = Fn10130(m, b+16, b)
		a = m.M
		f = bf
		goto c
	}
U:
	if z != Y {
		f = 0
		goto c
	}
	if z == 4 {
		cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
		cv = *(*int64)(unsafe.Add(a, uint32(b)+656))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
		cw = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
		cx = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
		bg = Fn10146(m, b+48, b+32)
		a = m.M
		f = base.B2i32(bg == 0)
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(aC) == base.I32_trunc_sat_f64_u(aD))
	goto c
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, d, j, z, A, e, B, k, C, D, E, f, F int32
	var l, G, H, I, g, h, n, o, J, K, i, L, p, N, O, P int32
	var c, q, Q, R, S, r, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var s, ad, ae, af, ag, ah, t, ai, aj, ak, al, am, an, ao, ap, aq int64
	var u, ar, as, at, au, av, aw, ax, ay, az int64
	var v, aA, aB, aC, aD, aE, aF, aG float64
	w = m.G0
	b = w - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	j = d + l1
	v = *(*float64)(unsafe.Add(a, uint32(j)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = v
	if q != 72 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(v))+12))
	if z == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+384, b+160, 111680, 3739200)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+368, 2)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = d + base.I32_trunc_sat_f64_u(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aA
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if k != 0 {
		goto e
	}
	C = Fn10115(m, 435184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(C)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9394(m, b+320, b+144, 2255784, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn9870(m, b+400, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
h:
	m.G0 = b + 2480
	return
a:
	return
c:
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn10157(m, b+320, b+256, 111680, 6214920)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aE = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+352, 2)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = d + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aF
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(L)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if p != 0 {
		goto i
	}
	N = Fn10115(m, 904672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(N)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn9394(m, b+320, b+240, 3739272, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
d:
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+384, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = d + base.I32_trunc_sat_f64_u(aD)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aC
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if l != 0 {
		goto k
	}
	G = Fn10115(m, 435208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9394(m, b+320, b+64, 2255856, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	g = Fn10049(m, I, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn10109(m, g, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(g)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9301(m, b+400, b+n, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto f
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto l
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto j
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c6, b, c7, c8, c9, da, db, aN, dc, dd, de, aO, df, dg, dh, aP int32
	var di, dj, aQ, y, ad, aR, aS, aT, z, aU, aV, aW, aX, ae, A, B int32
	var aY, aZ, af, a0, a1, C, dk, dl, a2, a3, ag, D, dm, dn, do, dp int32
	var e, a4, dq, E, a5, dr, ds, a6, a7, dt, a8, a9, du, ba, dv, dw int32
	var dx, bb, bc, ah, F, dy, dz, dA, dB, j, bd, dC, G, H, dD, dE int32
	var dF, be, bf, ai, I, dG, dH, dI, dJ, k, bg, dK, J, K, dL, dM int32
	var dN, bh, bi, aj, L, dO, dP, dQ, dR, l, bj, dS, N, O, dT, dU int32
	var dV, bk, bl, ak, P, dW, dX, dY, dZ, n, bm, d0, Q, R, d1, d2 int32
	var bn, bo, al, S, d3, d4, d5, d6, f, bp, d7, T, bq, d8, d9, br int32
	var bs, ea, bt, bu, eb, bv, ec, ed int32
	var U, bw, ee, ef, bx, by, eg, eh, bz, ei, ej, bA, bB, ek, el, am int64
	var em, bC, bD, en, eo, ep, eq, er, es, bE, bF, et, eu, an, ev, bG int64
	var bH, ew, ex, ey, ez, eA, eB, bI, eC, o, ao, h, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, ap, aq, ar, as, bU, bV, at, au, V int64
	var av, bW, aw, bX, ax, eD, bY, bZ, eE, b0, b1, b2, b3, eF, W, b4 int64
	var b5, eG, b6, b7, b8, b9, eH, X, ca, cb, eI, cc, cd, ce, cf, eJ int64
	var Y, cg, eK, eL, eM, eN, ch, ay, ci, cj, az, ck, cl, aA, cm, eO int64
	var eP, eQ, eR, eS, eT, cn, aB, co, cp, aC, cq, cr, aD, cs, eU, eV int64
	var eW, eX, eY, eZ, ct, aE, cu, cv, aF, cw, cx, aG, cy, e0, e1, e2 int64
	var e3, e4, e5, cz, aH, cA, cB, aI, cC, cD, aJ, cE, e6, e7, e8, e9 int64
	var fa, fb, cF, fc, cG, cH, cI, cJ, fd, Z, cK, cL, fe, cM, cN, cO int64
	var cP, ff, aa, cQ, cR, fg, cS, cT, cU, cV, fh, ab, cW, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, cX int64
	var fs, ft, cY, p, fu, fv, cZ, q, fw, fx, c0, c1, c, ac, c2, c3 float64
	var r, g, d, aK, i, fy, c4, aL, c5, aM, s, t, u, v, w, x float64
	c6 = m.G0
	b = c6 - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c7-(b+800)) < 131073 {
		goto k
	}
	Fn8678(m, b+800)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
k:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = U
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = U
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	Fn9878(m, b+784, b+544, b+528)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if base.I32_wrap_i64(bx) != 4 {
		goto w
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	eg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eh
	bz = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	Fn9070(m, b+768, 3, b+496, b+480)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+768))
	p = fs
x:
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bB
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	Fn9878(m, b+720, b+464, b+448)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	em = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = em
	if base.I32_wrap_i64(am) != 4 {
		goto y
	}
	bC = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	en = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	Fn9070(m, b+720, 3, b+416, b+400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eq
	fu = *(*float64)(unsafe.Add(a, uint32(b)+768))
	q = fu
z:
	bE = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	Fn9878(m, b+720, b+384, b+368)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ev
	if base.I32_wrap_i64(an) != 4 {
		goto A
	}
	bG = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	ew = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	Fn9070(m, b+720, 3, b+336, b+320)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ez
	fw = *(*float64)(unsafe.Add(a, uint32(b)+768))
	c1 = fw
B:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	eC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eC
	Fn9075(m, b+720, b+304)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(c, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto d
	}
	dj = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(6))
	g = base.F64_convert_i32_s(dj)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = p
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	eD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eD
	Fn9075(m, b+720, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	d = base.F64_mul(c1, float64(255))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = q
	aK = float64(1)
	i = base.F64_mul(base.F64_sub(aK, q), d)
	fy = *(*float64)(unsafe.Add(a, uint32(b)+720))
	c4 = base.F64_sub(p, fy)
	aL = base.F64_mul(d, base.F64_sub(aK, base.F64_mul(q, base.F64_sub(aK, c4))))
	if base.F64_eq(g, float64(0)) != 0 {
		goto D
	}
	c5 = float64(1)
	aM = base.F64_mul(d, base.F64_sub(c5, base.F64_mul(q, c4)))
	if base.F64_eq(g, c5) != 0 {
		goto E
	}
	if base.F64_eq(g, float64(2)) != 0 {
		goto F
	}
	if base.F64_eq(g, float64(3)) != 0 {
		goto G
	}
	if base.F64_eq(g, float64(4)) != 0 {
		goto H
	}
	if base.F64_ne(g, float64(5)) != 0 {
		goto I
	}
	dl = 3
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[11]))))
	ag = a2 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	if uint32(dm) <= uint32(D) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12]))) = D + a3
	dn = *(*int32)(unsafe.Add(a, _consts[14]))
	do = 72
	*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(D)>>4)))) = uint8(do)
	e = D
K:
	a4 = 0
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	E = dq + e
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bZ
	eE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eE
	a5 = b + 272
	s = *(*float64)(unsafe.Add(a, uint32(a5)))
	b0 = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	b1 = b0 + -1
	if 3 < uint64(b1) {
		goto e
	}
	switch base.I32_wrap_i64(b1) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	b2 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b2) {
		goto M
	}
	b3 = b2
N:
	W = b3
l:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = ds + e
	*(*int32)(unsafe.Add(a, uint32(a6))) = 1
	if W == 0 {
		goto O
	}
	b4 = W
P:
	*(*int64)(unsafe.Add(a, uint32(a6+dr)+16)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = i
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b5
	eG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eG
	a7 = b + 256
	t = *(*float64)(unsafe.Add(a, uint32(a7)))
	b6 = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	b7 = b6 + -1
	if 3 < uint64(b7) {
		goto f
	}
	switch base.I32_wrap_i64(b7) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	b8 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(b8) {
		goto R
	}
	b9 = b8
S:
	X = b9
m:
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = dt + e
	*(*int32)(unsafe.Add(a, uint32(a8))) = 2
	if X == 0 {
		goto T
	}
	ca = X
U:
	*(*int64)(unsafe.Add(a, uint32(a8+8)+16)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aM
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	eI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	a9 = b + 240
	u = *(*float64)(unsafe.Add(a, uint32(a9)))
	cc = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	cd = cc + -1
	if 3 < uint64(cd) {
		goto g
	}
	switch base.I32_wrap_i64(cd) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	ce = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(ce) {
		goto W
	}
	cf = ce
X:
	Y = cf
n:
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = du + e
	*(*int32)(unsafe.Add(a, uint32(ba))) = 3
	if Y == 0 {
		goto Y
	}
	cg = Y
Z:
	*(*int64)(unsafe.Add(a, uint32(ba+16)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(e)
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dv == 0 {
		goto aa
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eN
	Fn10004(m, l0, b+224, b+208)
	a = m.M
a:
	m.G0 = b + 2848
	return
b:
	return
w:
	if bx == 1 {
		aN = b + 784
		goto ab
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ej
	Fn9067(m, b+720, b+512)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	aN = b + 720
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	ft = *(*float64)(unsafe.Add(a, uint32(aN)))
	cY = base.F64_div(ft, float64(60))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cY
	p = cY
	goto x
y:
	if am == 1 {
		aO = b + 784
		goto ac
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = es
	Fn9067(m, b+720, b+432)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	aO = b + 720
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	fv = *(*float64)(unsafe.Add(a, uint32(aO)))
	cZ = base.F64_div(fv, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cZ
	q = cZ
	goto z
A:
	if an == 1 {
		aP = b + 784
		goto ad
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eB
	Fn9067(m, b+720, b+352)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	aP = b + 720
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	fx = *(*float64)(unsafe.Add(a, uint32(aP)))
	c0 = base.F64_div(fx, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = c0
	c1 = c0
	goto B
d:
	ac = float64(6)
	o = base.I64_reinterpret_f64(ac)
	ao = o << 1
	if ao == 0 {
		goto o
	}
	if base.F64_ne(ac, ac) != 0 {
		goto o
	}
	h = base.I64_reinterpret_f64(c)
	aQ = 2047
	y = base.I32_wrap_i64(int64(uint64(h)>>52)) & aQ
	if y != aQ {
		goto ae
	}
o:
	c2 = base.F64_mul(c, ac)
	r = base.F64_div(c2, c2)
c:
	g = r
	goto C
ae:
	bJ = h << 1
	if uint64(ao) < uint64(bJ) {
		goto af
	}
	if bJ == ao {
		goto ag
	}
	c3 = c
ah:
	r = c3
	goto c
af:
	ad = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if y != 0 {
		goto ai
	}
	aR = 0
	bK = h << 12
	if bK < 0 {
		z = aR
		goto aj
	}
	bL = bK
	aS = aR
ak:
	aT = aS + -1
	bM = bL << 1
	if -1 < bM {
		bL = bM
		aS = aT
		goto ak
	}
	z = aT
aj:
	bN = h << (uint(base.I64_extend_i32_u(1-z)) % 64)
	if ad != 0 {
		bP = bN
		aU = z
		goto p
	}
	bQ = bN
	aV = z
al:
	bR = o << 12
	if 0 <= bR {
		goto am
	}
	ae = 0
an:
	ap = o << (uint(base.I64_extend_i32_u(1-ae)) % 64)
	aq = bQ
	A = aV
	B = ae
ao:
	if A <= B {
		at = aq
		af = A
		goto q
	}
	ar = aq
	aY = A
ap:
	as = ar - ap
	if as <= -1 {
		bU = ar
		goto r
	}
	if as != 0 {
		bU = as
		goto r
	}
	r = base.F64_mul(c, float64(0))
	goto c
ag:
	c3 = base.F64_mul(c, float64(0))
	goto ah
p:
	ap = o&4503599627370495 | 4503599627370496
	aq = bP
	A = aU
	B = ad
	goto ao
ai:
	bO = h&4503599627370495 | 4503599627370496
	if ad == 0 {
		bQ = bO
		aV = y
		goto al
	}
	bP = bO
	aU = y
	goto p
am:
	bS = bR
	aW = 0
aq:
	aX = aW + -1
	bT = bS << 1
	if -1 < bT {
		bS = bT
		aW = aX
		goto aq
	}
	ae = aX
	goto an
q:
	au = at - ap
	if au <= -1 {
		V = at
		goto s
	}
	if au != 0 {
		V = au
		goto s
	}
	r = base.F64_mul(c, float64(0))
	goto c
ar:
	at = bV
	af = B
	goto q
r:
	bV = bU << 1
	aZ = aY + -1
	if B < aZ {
		ar = bV
		aY = aZ
		goto ap
	}
	goto ar
s:
	if 4503599627370495 < uint64(V) {
		aw = V
		C = af
		goto as
	}
	av = V
	a0 = af
at:
	a1 = a0 + -1
	bW = av << 1
	if uint64(av) < 2251799813685248 {
		av = bW
		a0 = a1
		goto at
	}
	aw = bW
	C = a1
as:
	if C <= 0 {
		goto au
	}
	bX = aw + -4503599627370496 | base.I64_extend_i32_u(C)<<52
av:
	r = base.F64_reinterpret_i64(bX | h&int64(-9223372036854775807-1))
	goto c
au:
	bX = int64(uint64(aw) >> (uint(base.I64_extend_i32_u(1-C)) % 64))
	goto av
I:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ed == 0 {
		goto aw
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto a
aa:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fp
	goto a
H:
	d2 = 3
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[11]))))
	al = bn * 12
	S = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	d3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	if uint32(d3) <= uint32(S) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12]))) = S + bo
	d4 = *(*int32)(unsafe.Add(a, _consts[14]))
	d5 = 72
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(S)>>4)))) = uint8(d5)
	f = S
ay:
	bp = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	T = d7 + f
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aL
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	fc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	bq = b + 192
	v = *(*float64)(unsafe.Add(a, uint32(bq)))
	cG = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	cH = cG + -1
	if 3 < uint64(cH) {
		goto h
	}
	switch base.I32_wrap_i64(cH) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto az
	}
	cI = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cI) {
		goto aA
	}
	cJ = cI
aB:
	Z = cJ
t:
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	br = d9 + f
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	if Z == 0 {
		goto aC
	}
	cK = Z
aD:
	*(*int64)(unsafe.Add(a, uint32(br+d8)+16)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	fe = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	bs = b + 176
	w = *(*float64)(unsafe.Add(a, uint32(bs)))
	cM = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	cN = cM + -1
	if 3 < uint64(cN) {
		goto i
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aE
	}
	cO = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(cO) {
		goto aF
	}
	cP = cO
aG:
	aa = cP
u:
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = ea + f
	*(*int32)(unsafe.Add(a, uint32(bt))) = 2
	if aa == 0 {
		goto aH
	}
	cQ = aa
aI:
	*(*int64)(unsafe.Add(a, uint32(bt+8)+16)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cR
	fg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	bu = b + 160
	x = *(*float64)(unsafe.Add(a, uint32(bu)))
	cS = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto j
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aJ
	}
	cU = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cU) {
		goto aK
	}
	cV = cU
aL:
	ab = cV
v:
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = eb + f
	*(*int32)(unsafe.Add(a, uint32(bv))) = 3
	if ab == 0 {
		goto aM
	}
	cW = ab
aN:
	*(*int64)(unsafe.Add(a, uint32(bv+16)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(f)
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ec == 0 {
		goto aO
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fl
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto a
G:
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	dV = 3
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[11]))))
	ak = bk * 12
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	dW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	if uint32(dW) <= uint32(P) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12]))) = P + bl
	dX = *(*int32)(unsafe.Add(a, _consts[14]))
	dY = 72
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(P)>>4)))) = uint8(dY)
	n = P
aQ:
	bm = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = d0 + n
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	R = dU + n
	cz = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cz) {
		goto aR
	}
	aH = cz
aS:
	if aH == 0 {
		goto aT
	}
	cA = aH
aU:
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = cA
	cB = base.I64_reinterpret_f64(aM)
	if 18444492273895866367 < uint64(cB) {
		goto aV
	}
	aI = cB
aW:
	if aI == 0 {
		goto aX
	}
	cC = aI
aY:
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = cC
	cD = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cD) {
		goto aZ
	}
	aJ = cD
a0:
	if aJ == 0 {
		goto a1
	}
	cE = aJ
a2:
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(R))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d1 == 0 {
		goto a3
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto a
F:
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = 3
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[11]))))
	aj = bh * 12
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	if uint32(dO) <= uint32(L) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12]))) = L + bi
	dP = *(*int32)(unsafe.Add(a, _consts[14]))
	dQ = 72
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(L)>>4)))) = uint8(dQ)
	l = L
a5:
	bj = 0
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	N = dS + l
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	O = dM + l
	ct = base.I64_reinterpret_f64(aL)
	if 18444492273895866367 < uint64(ct) {
		goto a6
	}
	aE = ct
a7:
	if aE == 0 {
		goto a8
	}
	cu = aE
a9:
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = cu
	cv = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cv) {
		goto ba
	}
	aF = cv
bb:
	if aF == 0 {
		goto bc
	}
	cw = aF
bd:
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = cw
	cx = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cx) {
		goto be
	}
	aG = cx
bf:
	if aG == 0 {
		goto bg
	}
	cy = aG
bh:
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(O))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dT == 0 {
		goto bi
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
E:
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	dF = 3
	be = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[11]))))
	ai = be * 12
	I = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	dG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	if uint32(dG) <= uint32(I) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12]))) = I + bf
	dH = *(*int32)(unsafe.Add(a, _consts[14]))
	dI = 72
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(I)>>4)))) = uint8(dI)
	k = I
bk:
	bg = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	J = dK + k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	K = dE + k
	cn = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cn) {
		goto bl
	}
	aB = cn
bm:
	if aB == 0 {
		goto bn
	}
	co = aB
bo:
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = co
	cp = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cp) {
		goto bp
	}
	aC = cp
bq:
	if aC == 0 {
		goto br
	}
	cq = aC
bs:
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cq
	cr = base.I64_reinterpret_f64(aM)
	if 18444492273895866367 < uint64(cr) {
		goto bt
	}
	aD = cr
bu:
	if aD == 0 {
		goto bv
	}
	cs = aD
bw:
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(K))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dL == 0 {
		goto bx
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eX
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto a
D:
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = 3
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[11]))))
	ah = bb * 12
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	if uint32(dy) <= uint32(F) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12]))) = F + bc
	dz = *(*int32)(unsafe.Add(a, _consts[14]))
	dA = 72
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(F)>>4)))) = uint8(dA)
	j = F
bz:
	bd = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	G = dC + j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	H = dw + j
	ch = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ch) {
		goto bA
	}
	ay = ch
bB:
	if ay == 0 {
		goto bC
	}
	ci = ay
bD:
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = ci
	cj = base.I64_reinterpret_f64(aL)
	if 18444492273895866367 < uint64(cj) {
		goto bE
	}
	az = cj
bF:
	if az == 0 {
		goto bG
	}
	ck = az
bH:
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ck
	cl = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cl) {
		goto bI
	}
	aA = cl
bJ:
	if aA == 0 {
		goto bK
	}
	cm = aA
bL:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dD == 0 {
		goto bM
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
J:
	dp = Fn10019(m, a3, 72)
	a = m.M
	e = dp
	goto K
e:
	W = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto l
L:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bN
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto e
	}
bN:
	eF = Fn9997(m, s)
	a = m.M
	W = eF
	goto l
M:
	b3 = 9221120237041090560
	goto N
O:
	b4 = -2243003720663040
	goto P
f:
	X = b6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto m
Q:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto f
	}
bO:
	eH = Fn9997(m, t)
	a = m.M
	X = eH
	goto m
R:
	b9 = 9221120237041090560
	goto S
T:
	ca = -2243003720663040
	goto U
g:
	Y = cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto n
V:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto g
	}
bP:
	eJ = Fn9997(m, u)
	a = m.M
	Y = eJ
	goto n
W:
	cf = 9221120237041090560
	goto X
Y:
	cg = -2243003720663040
	goto Z
by:
	dB = Fn10019(m, bc, 72)
	a = m.M
	j = dB
	goto bz
bA:
	ay = 9221120237041090560
	goto bB
bC:
	ci = -2243003720663040
	goto bD
bE:
	az = 9221120237041090560
	goto bF
bG:
	ck = -2243003720663040
	goto bH
bI:
	aA = 9221120237041090560
	goto bJ
bK:
	cm = -2243003720663040
	goto bL
bM:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	goto a
bj:
	dJ = Fn10019(m, bf, 72)
	a = m.M
	k = dJ
	goto bk
bl:
	aB = 9221120237041090560
	goto bm
bn:
	co = -2243003720663040
	goto bo
bp:
	aC = 9221120237041090560
	goto bq
br:
	cq = -2243003720663040
	goto bs
bt:
	aD = 9221120237041090560
	goto bu
bv:
	cs = -2243003720663040
	goto bw
bx:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto a
a4:
	dR = Fn10019(m, bi, 72)
	a = m.M
	l = dR
	goto a5
a6:
	aE = 9221120237041090560
	goto a7
a8:
	cu = -2243003720663040
	goto a9
ba:
	aF = 9221120237041090560
	goto bb
bc:
	cw = -2243003720663040
	goto bd
be:
	aG = 9221120237041090560
	goto bf
bg:
	cy = -2243003720663040
	goto bh
bi:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
aP:
	dZ = Fn10019(m, bl, 72)
	a = m.M
	n = dZ
	goto aQ
aR:
	aH = 9221120237041090560
	goto aS
aT:
	cA = -2243003720663040
	goto aU
aV:
	aI = 9221120237041090560
	goto aW
aX:
	cC = -2243003720663040
	goto aY
aZ:
	aJ = 9221120237041090560
	goto a0
a1:
	cE = -2243003720663040
	goto a2
a3:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto a
ax:
	d6 = Fn10019(m, bo, 72)
	a = m.M
	f = d6
	goto ay
h:
	Z = cG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto t
az:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bQ
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto h
	}
bQ:
	fd = Fn9997(m, v)
	a = m.M
	Z = fd
	goto t
aA:
	cJ = 9221120237041090560
	goto aB
aC:
	cK = -2243003720663040
	goto aD
i:
	aa = cM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto u
aE:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bR
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto i
	}
bR:
	ff = Fn9997(m, w)
	a = m.M
	aa = ff
	goto u
aF:
	cP = 9221120237041090560
	goto aG
aH:
	cQ = -2243003720663040
	goto aI
j:
	ab = cS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto v
aJ:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto j
	}
bS:
	fh = Fn9997(m, x)
	a = m.M
	ab = fh
	goto v
aK:
	cV = 9221120237041090560
	goto aL
aM:
	cW = -2243003720663040
	goto aN
aO:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	goto a
aw:
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto a
}
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aG, b, aH, aI, c, f, e, F, i, aJ, j, t, aK, G, H, I int32
	var aL, aM, aN, J, k, aO, l, u, aP, K, L, N, aQ, aR, aS, O int32
	var n, aT, o, v, aU, P, Q, R, aV, aW, S, T, aX, aY, p, aZ int32
	var q, w, a0, U, V, W, a1, a2, a3, a4, a5, X, r, a6, s, x int32
	var a7, Y, Z, aa, a8, a9, ba, ab, ac, bb, bc, bd, ad, be, bf, bg int32
	var bh int32
	var d, ae, af, ag, ah, ai, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, y, z, bA, bB, bC, bD, aj, bE int64
	var bF, bG, bH, bI, bJ, ak, al, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, am, bU, bV, bW, bX, A, bY, bZ, b0, b1, b2, b3, an, ao, B int64
	var b4, b5, b6, ap, b7, b8, b9, ca, cb, C, cc, cd, ce, cf, cg, ch int64
	var ci, cj, aq, ck, cl, cm, ar, as, cn, co, cp, cq, at, au, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, av, aw, cK, cL, g, cM, cN float64
	var ax, ay, D, az, h, cO, cP, aA, aB, aC, aD, aE, aF, cQ, E, cR float64
	aG = m.G0
	b = aG - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aH-(b+784)) < 131073 {
		goto e
	}
	Fn8678(m, b+784)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 6)
	a = m.M
	e = c + f
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = cB
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto q
	}
	Fn10056(m, f)
	a = m.M
q:
	cC = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = cC
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto r
	}
	Fn10056(m, f)
	a = m.M
r:
	cD = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cD
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	cE = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cE
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto t
	}
	Fn10056(m, f)
	a = m.M
t:
	cF = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cF
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto u
	}
	Fn10056(m, f)
	a = m.M
u:
	F = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto v
	}
	i = F
w:
	if i == 0 {
		j = F
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aJ
x:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aK
	H = t & 65535
	I = H << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bj
	cH = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cH
y:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	Fn10157(m, b+720, b+544, 128016, 3617304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	Fn9870(m, b+768, b+528, b+512, b+496)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto z
	}
	k = J
A:
	if k == 0 {
		l = J
		goto B
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aO
B:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aP
	L = u & 65535
	N = L << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bx
	cJ = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cJ
C:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bD
	Fn9870(m, b+608, b+464, b+448, b+432)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aj+-1) {
		goto D
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto h
	}
i:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = c + bd
	cR = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cR
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	Fn10157(m, b+736, b+160, 376, 3618024)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	Fn8763(m, b+592, b+144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ar
	as = 4688576103508344832
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	cn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	Fn9218(m, b+2832, b+128, b+112, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
E:
	m.G0 = b + 2848
	return
a:
	return
v:
	i = base.I32_trunc_sat_f64_u(cG)
	goto w
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	Fn9162(m, b+2832, b+560, 262328, 3617232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(cI)
	goto A
g:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	Fn9162(m, b+2832, b+480, 308560, 3617376)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto C
h:
	O = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto F
	}
	n = O
G:
	if n == 0 {
		o = O
		goto H
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aT
H:
	if o == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[17])))
	if int32(uint32(v)>>16) != o {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aU
	Q = v & 65535
	R = Q << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bH
	cL = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cL
I:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	Fn10157(m, b+688, b+384, 263664, 3617520)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	aX = Fn10113(m, T+2436, f)
	a = m.M
	aY = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(aY)
	g = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = g
	Fn10056(m, f)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bN
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto J
	}
	p = S
K:
	if p == 0 {
		q = S
		goto L
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aZ
L:
	if q == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[19])))
	if int32(uint32(w)>>16) != q {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	U = c + a0
	V = w & 65535
	W = V << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bP
	cN = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cN
M:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	am = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(am+-1) {
		goto N
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto l
	}
	h = g
b:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	X = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto O
	}
	r = X
P:
	if r == 0 {
		s = X
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a6
Q:
	if s == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[20])))
	if int32(uint32(x)>>16) != s {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	Y = c + a7
	Z = x & 65535
	aa = Z << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b1
	cP = *(*float64)(unsafe.Add(a, uint32(Y+aa+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cP
R:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn10157(m, b+640, b+288, 263632, 3617952)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b4
	if 1 < uint64(B+-1) {
		goto S
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto c
	}
n:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	Fn9876(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto E
D:
	if aj == 0 {
		goto i
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	aS = Fn10003(m, b+416)
	a = m.M
	if aS == 0 {
		goto i
	}
	goto h
F:
	n = base.I32_trunc_sat_f64_u(cK)
	goto G
j:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	Fn9162(m, b+2832, b+400, 245536, 3617448)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto I
J:
	p = base.I32_trunc_sat_f64_u(cM)
	goto K
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	Fn9162(m, b+2832, b+368, 308640, 3617664)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto M
l:
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	Fn10157(m, b+2832, b+336, 127960, 3617736)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = D
	if 1 < uint64(A+-1) {
		goto T
	}
	az = float64(0)
	if base.F64_gt(D, az)|base.F64_lt(D, az) == 1 {
		goto o
	}
	h = g
	goto b
N:
	if am == 0 {
		h = g
		goto b
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	a2 = Fn10003(m, b+352)
	a = m.M
	if a2 == 0 {
		h = g
		goto b
	}
	goto l
o:
	a5 = Fn10113(m, T+2437, f)
	a = m.M
	h = base.F64_convert_i32_u(a5)
	goto b
T:
	if A == 0 {
		h = g
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	a4 = Fn10003(m, b+320)
	a = m.M
	if a4 == 0 {
		h = g
		goto b
	}
	goto o
O:
	r = base.I32_trunc_sat_f64_u(cO)
	goto P
m:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	Fn9162(m, b+2832, b+304, 245536, 3617880)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto R
c:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ap+-1) {
		goto U
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aD = float64(0)
	ab = base.F64_gt(aC, aD) | base.F64_lt(aC, aD)
	if ab == 0 {
		goto d
	}
	if ab != 0 {
		goto V
	}
	aE = float64(1)
W:
	C = 2
	E = aE
p:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = E
	goto n
S:
	if B == 0 {
		goto c
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	ba = Fn10003(m, b+272)
	a = m.M
	if ba != 0 {
		goto n
	}
	goto c
d:
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	Fn2763(m, b+2832, b+240)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	C = cb
	E = cQ
	goto p
U:
	if ap == 0 {
		goto d
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	ac = Fn10003(m, b+256)
	a = m.M
	if ac == 0 {
		goto d
	}
	if ac != 0 {
		goto X
	}
	aF = float64(1)
Y:
	C = 2
	E = aF
	goto p
V:
	aE = float64(0)
	goto W
X:
	aF = float64(0)
	goto Y
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, aC, aD, E, c, e, aE, f, t, aF, F, G, H int32
	var aG, aH, aI, I, g, aJ, h, u, aK, J, K, L, aL, aM, aN, aO int32
	var N, i, aP, j, v, aQ, O, P, Q, aR, aS, aT, aU, aV, aW, aX int32
	var aY, R, k, aZ, l, w, a0, S, T, U, a1, a2, a3, a4, V, n int32
	var a5, o, x, a6, W, X, Y, a7, a8, Z, p, a9, q, y, ba, aa int32
	var ab, ac, bb, bc, bd, be, bf, ad, r, bg, s, z, bh, ae, af, ag int32
	var bi, bj, bk, bl int32
	var d, bm, bn, bo, bp, bq, br, bs, bt, ah, ai, bu, bv, bw, bx, aj int64
	var by, bz, bA, bB, bC, bD, ak, al, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, am, an, bQ, bR, bS, bT, bU, bV, bW, bX, ao, ap int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, aq, ar, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, A, B, as, at, ci, cj, ck, cl, cm, cn int64
	var co, cp, au, av, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, C, D, aw, ax, cK, cL, cM, cN int64
	var cO, cP, ay, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 float64
	az = m.G0
	b = az - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+784)) < 131073 {
		goto b
	}
	Fn8678(m, b+784)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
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
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	Fn9166(m, b+768, b+608, 124360, b+592, 3146640, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto n
	}
	e = E
o:
	if e == 0 {
		f = E
		goto p
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aE
p:
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(t)>>16) != f {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	F = c + aF
	G = t & 65535
	H = G << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	cP = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cP
q:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	Fn9881(m, b+752, b+560, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	Fn10157(m, b+736, b+528, 97528, 3146784)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aj != 1 {
		goto r
	}
	if base.F64_eq(ay, float64(14)) != 0 {
		goto d
	}
e:
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	Fn9166(m, b+720, b+512, 111736, b+496, 3147144, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	R = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 7 {
		goto s
	}
	k = R
t:
	if k == 0 {
		l = R
		goto u
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aZ
u:
	if l == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(w)>>16) != l {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	S = c + a0
	T = w & 65535
	U = T << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	cV = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cV
v:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b7
	Fn9881(m, b+688, b+464, b+448)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if a3 == 0 {
		goto w
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	Fn9166(m, b+672, b+432, 130592, b+416, 3147288, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
x:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
	V = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto y
	}
	n = V
z:
	if n == 0 {
		o = V
		goto A
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a5
A:
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(x)>>16) != o {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	W = c + a6
	X = x & 65535
	Y = X << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	cX = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cX
B:
	A = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	as = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn9870(m, b+672, b+224, b+208, b+192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	Z = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cm == 7 {
		goto C
	}
	p = Z
D:
	if p == 0 {
		q = Z
		goto E
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a9
E:
	if q == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[24])))
	if int32(uint32(y)>>16) != q {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aa = c + ba
	ab = y & 65535
	ac = ab << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cn
	cZ = *(*float64)(unsafe.Add(a, uint32(aa+ac+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cZ
F:
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	Fn9881(m, b+672, b+160, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	bd = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bd == 0 {
		goto G
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	Fn9166(m, b+672, b+128, 3152, b+112, 3147504, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	Fn9166(m, b+672, b+96, 153424, b+80, 3147576, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	ad = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG == 7 {
		goto H
	}
	r = ad
I:
	if r == 0 {
		s = ad
		goto J
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bg
J:
	if s == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[25])))
	if int32(uint32(z)>>16) != s {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ae = c + bh
	af = z & 65535
	ag = af << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	c1 = *(*float64)(unsafe.Add(a, uint32(ae+ag+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c1
j:
	C = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	aw = 4681802974442291200
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cN
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 2832
		return
	}
a:
	return
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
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
n:
	e = base.I32_trunc_sat_f64_u(cO)
	goto o
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	Fn9162(m, b+672, b+576, 264728, 3146712)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto q
d:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	I = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto M
	}
	g = I
N:
	if g == 0 {
		h = I
		goto O
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aJ
O:
	if h == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(u)>>16) != h {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	J = c + aK
	K = u & 65535
	L = K << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	cR = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cR
P:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	Fn9881(m, b+688, b+384, b+368)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aN == 0 {
		goto L
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	Fn9166(m, b+672, b+352, 111736, b+336, 3146928, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	N = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM == 7 {
		goto Q
	}
	i = N
R:
	if i == 0 {
		j = N
		goto S
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
S:
	if j == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(v)>>16) != j {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	O = c + aQ
	P = v & 65535
	Q = P << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	cT = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cT
T:
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	Fn9881(m, b+672, b+304, b+288)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	aT = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aT == 0 {
		goto K
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	Fn9166(m, b+672, b+272, 130592, b+256, 3147072, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto x
r:
	if base.I32_wrap_i64(aj) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ay) != 14 {
		goto e
	}
	goto d
M:
	g = base.I32_trunc_sat_f64_u(cQ)
	goto N
k:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	Fn9162(m, b+672, b+400, 278664, 3146856)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto P
Q:
	i = base.I32_trunc_sat_f64_u(cS)
	goto R
l:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	Fn9162(m, b+672, b+320, 277016, 3147000)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto T
s:
	k = base.I32_trunc_sat_f64_u(cU)
	goto t
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	Fn9162(m, b+672, b+480, 277048, 3147216)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto v
y:
	n = base.I32_trunc_sat_f64_u(cW)
	goto z
g:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	Fn9162(m, b+672, b+240, 268080, 3147360)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto B
C:
	p = base.I32_trunc_sat_f64_u(cY)
	goto D
h:
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	Fn9162(m, b+672, b+176, 277016, 3147432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto F
H:
	r = base.I32_trunc_sat_f64_u(c0)
	goto I
i:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	Fn9162(m, b+672, b+64, 245008, 3147648)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, d, h, c, ay, az, aA, i, j, aB int32
	var aC, aD, aE, aF, k, l, aG, aH, aI, aJ, aK, n, aL, aM, aN, o int32
	var p, aO, aP, aQ, aR, q, aS, aT, aU, r, aV, aW, aX, aY, s, aZ int32
	var a0, a1, t, a2, a3, a4, u, a5, a6, a7, v, a8, a9, ba, bb, bc int32
	var w, bd, be, bf, bg int32
	var e, x, bh, bi, y, z, bj, bk, bl, bm, A, bn, bo, B, C, bp int64
	var bq, D, E, br, bs, F, G, bt, bu, H, I, bv, bw, J, K, bx int64
	var by, L, N, bz, bA, O, P, bB, bC, Q, R, bD, bE, S, T, bF int64
	var bG, U, V, bH, bI, W, X, bJ, bK, Y, Z, bL, bM, aa, ab, bN int64
	var bO, ac, ad, bP, bQ, ae, af, bR, bS, ag, ah, bT, bU, ai, bV, bW int64
	var bX, bY, aj, bZ, b0, ak, al, am, b1, f, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, an, ao, cg, ch int64
	var ap, aq, ci, cj, g, ar, ck float64
	as = m.G0
	b = as - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+1232)) < 131073 {
		goto f
	}
	Fn8678(m, b+1232)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(x+-1) {
		goto g
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto e
	}
h:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
	Fn10157(m, b+1216, b+784, 97528, 2626152)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	c = h + base.I32_trunc_sat_f64_u(ci)
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ay + -7 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 16:
		goto r
	}
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto s
	}
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 3280
	return
c:
	return
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto t
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
g:
	if x == 0 {
		goto e
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bi
	av = Fn10003(m, b+800)
	a = m.M
	if av != 0 {
		goto h
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(al == 0) == 0 {
		goto u
	}
	g = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = g
	ar = float64(0)
	if base.F64_gt(g, ar)|base.F64_lt(g, ar) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	w = h + l1
	ck = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ck
	am = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	Fn10157(m, b+1168, b+160, 6328, 2626296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn9876(m, b+832, b+144, b+128, b+112, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b9
w:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf == 0 {
		goto x
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
y:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b0
	ak = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	bc = Fn10130(m, b+192, b+176)
	a = m.M
	if bc == 0 {
		goto a
	}
	goto b
z:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ah
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	ai = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	a9 = Fn10130(m, b+448, b+432)
	a = m.M
	if a9 == 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	Fn10157(m, b+1200, b+416, 98312, 2626224)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bb = Fn10129(m, b+400, 98232, 14)
	a = m.M
	if bb != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto A
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = a6
B:
	if v != 84 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	ag = 4681489613628375040
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	a8 = Fn10130(m, b+768, b+752)
	a = m.M
	if a8 == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto C
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = a3
D:
	if u != 65 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bQ
	ae = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	a5 = Fn10130(m, b+736, b+720)
	a = m.M
	if a5 == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = a0
F:
	if t != 83 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	ac = 4681512153616744448
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	a2 = Fn10130(m, b+704, b+688)
	a = m.M
	if a2 == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto G
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aX
H:
	if s != 80 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	aa = 4681488514116747264
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aZ = Fn10130(m, b+672, b+656)
	a = m.M
	if aZ == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto I
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aT
J:
	switch r&65535 + -67 {
	case 0:
		goto K
	default:
		goto a
	case 3:
		goto L
	}
q:
	if d != 195 {
		goto M
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aQ
N:
	if q != 70 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	U = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	aS = Fn10130(m, b+576, b+560)
	a = m.M
	if aS == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto O
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aM
P:
	p = o & 65535
	if p == 79 {
		goto Q
	}
	if p != 70 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = P
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bC
	Q = 4681505006791163904
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	aO = Fn10130(m, b+512, b+496)
	a = m.M
	if aO == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto R
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aJ
S:
	if n != 68 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bA
	O = 4681503357523722240
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	aL = Fn10130(m, b+480, b+464)
	a = m.M
	if aL == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto T
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = aE
U:
	l = k & 65535
	switch l + -80 {
	case 0:
		goto z
	case 1, 2:
		goto a
	case 3:
		goto V
	default:
	}
	if l != 67 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	H = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	aG = Fn10130(m, b+352, b+336)
	a = m.M
	if aG != 0 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	J = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aH = Fn10130(m, b+320, b+304)
	a = m.M
	if aH == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto W
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = az
X:
	j = i & 65535
	switch j + -66 {
	case 0:
		goto y
	case 1, 2, 3:
		goto a
	case 4:
		goto Y
	default:
	}
	if j != 87 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = A
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	B = 4681496760453955584
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aB = Fn10130(m, b+288, b+272)
	a = m.M
	if aB == 0 {
		goto a
	}
	goto b
W:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = aA
	goto X
Y:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	D = 4681495111186513920
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	aC = Fn10130(m, b+256, b+240)
	a = m.M
	if aC != 0 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	F = 4681498409721397248
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	aD = Fn10130(m, b+224, b+208)
	a = m.M
	if aD == 0 {
		goto a
	}
	goto b
T:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = aF
	goto U
V:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	L = 4681502258012094464
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	aI = Fn10130(m, b+384, b+368)
	a = m.M
	if aI == 0 {
		goto a
	}
	goto b
R:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aK
	goto S
O:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aN
	goto P
Q:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	S = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	aP = Fn10130(m, b+544, b+528)
	a = m.M
	if aP == 0 {
		goto a
	}
	goto b
M:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aR
	goto N
I:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = aU
	goto J
K:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	Y = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	aW = Fn10130(m, b+640, b+624)
	a = m.M
	if aW == 0 {
		goto a
	}
	goto b
L:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	W = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	aV = Fn10130(m, b+608, b+592)
	a = m.M
	if aV == 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aY
	goto H
E:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = a1
	goto F
C:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = a4
	goto D
A:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = a7
	goto B
u:
	cj = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(al == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cj) == 0))
	goto v
x:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn4405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, f, e, aw, ax, ay, az, aA, aB, aC, H, I, g int32
	var J, u, aD, aE, aF, K, aG, aH, aI, aJ, L, N, v, aK, aL, aM int32
	var O, aN, aO, aP, P, w, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Q int32
	var R, x, y, z, A, k, j, aZ int32
	var c, l, S, T, a0, a1, a2, a3, a4, a5, U, V, a6, a7, a8, a9 int64
	var n, W, X, ba, bb, bc, bd, h, be, B, Y, bf, bg, C, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, i, bx int64
	var by, D, Z, bz, aa, ab, bA, bB, ac, ad, bC, bD, bE, o, ae, af int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, p, ag, ah, bN, bO, bP, bQ, bR int64
	var bS, q, ai, bT, bU, bV, bW, bX, bY, bZ, r, aj, b0, b1, b2, b3 int64
	var b4, E, ak, b5, b6, F, s, b7, b8, b9, ca, cb, cc, al int64
	var d, cd, ce, cf, am, an, cg, ch, ci, cj, ao, ck, G, cl, cm, cn float64
	var ap, co, t, aq, ar, as, cp, cq, cr float64
	at = m.G0
	b = at - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+1184)) < 131073 {
		goto i
	}
	Fn8678(m, b+1184)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	d = float64(0)
o:
	cd = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cd
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = S
	ce = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ce
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	Fn9876(m, b+1136, b+736, b+720, b+704, b+688)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if ax != 72 {
		goto p
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ay = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cf))))
	an = base.F64_convert_i32_u(ay)
q:
	if base.F64_lt(d, an) != 0 {
		goto j
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 3264
	return
a:
	return
r:
	cp = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cp
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ag
	cq = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cq
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn9876(m, b+1008, b+304, b+288, b+272, b+256)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if aT != 72 {
		goto s
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aU = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cr))+12))
	if aU == 0 {
		goto t
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	Fn10157(m, b+976, b+160, 262536, 5893152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	bT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	Fn9876(m, b+3248, b+144, b+128, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
j:
	cg = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cg
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	ch = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ch
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	Fn9876(m, b+1088, b+624, b+608, b+592, b+576)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = d
	H = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if H != 72 {
		goto u
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(g) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto l
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	J = base.I32_trunc_sat_f64_u(ci)
	u = f + J
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aD) <= uint32(g) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aE) <= uint32(g) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aF+g<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto w
	}
	G = base.F64_reinterpret_i64(h)
	C = 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = G
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if L != 72 {
		goto x
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	N = base.I32_trunc_sat_f64_u(cl)
	v = f + N
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if aK == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aL == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+aM)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = bx
	ar = base.F64_reinterpret_i64(i)
	as = cm
z:
	if af != 1 {
		goto c
	}
	if base.F64_eq(ar, as) != 0 {
		goto f
	}
c:
	d = base.F64_add(d, float64(1))
	goto o
A:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a9
	aA = Fn10149(m, b+656, b+640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto b
	}
	goto j
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a5
	Fn9872(m, b+3248, b+672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	U = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = am
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = V
	if U != V {
		goto A
	}
	an = am
	goto q
u:
	if H&-129 != 67 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bo
	Fn9060(m, b+3248, b+528, b+512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bq
	goto g
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	I = 0
D:
	g = I
	goto v
C:
	I = -1
	goto D
l:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	Fn9878(m, b+1056, b+496, b+480)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(J)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	Fn9424(m, b+3248, b+464, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	G = ck
	C = bg
	goto m
w:
	if h&4398046511104 == 0 {
		goto E
	}
	K = b + 3248
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	be = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ao = cj
	B = be
F:
	if base.I32_wrap_i64(B) != 0 {
		G = ao
		C = B
		goto m
	}
	goto d
E:
	ao = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	B = int64(uint64(h)>>43) & 255
	goto F
B:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	Fn9878(m, b+3248, b+560, b+544)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bw
	goto g
f:
	goto r
G:
	P = base.I32_wrap_i64(ae)
	w = base.I32_wrap_i64(o)
	if w&-129 != 67 {
		goto H
	}
	if P&-129 == 67 {
		goto I
	}
H:
	if w != P {
		goto c
	}
	if w != 4 {
		goto J
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	aQ = Fn10146(m, b+368, b+352)
	a = m.M
	if aQ == 0 {
		goto f
	}
	goto c
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if o != 1 {
		goto G
	}
	af = ae
	ar = t
	as = aq
	goto z
h:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	co = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	t = co
	o = bE
	goto n
x:
	if L&-129 != 67 {
		goto K
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	Fn9060(m, b+3248, b+416, b+400)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(N)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	Fn9424(m, b+3248, b+384, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
y:
	if i&4398046511104 == 0 {
		goto L
	}
	O = b + 3248
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	by = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ap = cn
	D = by
M:
	if base.I32_wrap_i64(D) != 0 {
		t = ap
		o = D
		goto n
	}
	goto e
L:
	ap = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	D = int64(uint64(i)>>43) & 255
	goto M
K:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	Fn9878(m, b+3248, b+448, b+432)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto h
J:
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(aq) {
		goto f
	}
	goto c
I:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	aR = Fn10130(m, b+336, b+320)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto f
t:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	R = 72
	x = Fn10049(m, Q, R)
	a = m.M
	y = f + x
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ak
	z = 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	k = Fn10049(m, Q, R)
	a = m.M
	j = f + k
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k + z
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	Fn10109(m, k, A, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(x)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	Fn8740(m, b+3248, b+64, b+48, b+32, b+z, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
s:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	Fn10157(m, b+960, b+240, 262536, 6314784)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	Fn9876(m, b+3248, b+224, b+208, b+192, b+176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, w, d, k, aC, l, p, aD, x, y, z, aE, aF int32
	var aG, j, f, aH, aI, aJ, A, B, aK, aL, aM, C, aN, aO, aP, D int32
	var aQ, aR, aS, aT, E, aU, aV, aW, aX, aY, F, aZ, a0, a1, G, a2 int32
	var q, r, H, s, t, I, e, J, a3, a4, K, a5, a6, a7, a8, L int32
	var a9, ba, bb, n, bc, o, u, bd, N, O, P, be, bf int32
	var c, bg, bh, bi, bj, bk, bl, Q, R, bm, bn, bo, bp, bq, br, S int64
	var bs, bt, T, U, bu, bv, V, W, bw, bx, X, Y, by, bz, Z, aa int64
	var bA, bB, ab, ac, bC, bD, ad, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var ae, af, ag, ah, ai, aj, ak, i, al, bN, bO, bP, bQ, bR, bS, am int64
	var an, bT, ao, bU, bV, bW, bX, bY, g, bZ, b0, b1, b2, h, ap, aq int64
	var b3, b4, b5, b6, b7, ar, as, b8, at, b9, ca, cb, cc, cd, ce, cf int64
	var cg, au, av, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, aw, ax, ay, ct, v float64
	az = m.G0
	b = az - 3040
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+928)) < 131073 {
		goto l
	}
	Fn8678(m, b+928)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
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
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto p
	}
	k = w
q:
	if k == 0 {
		l = w
		goto r
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aC
r:
	if l == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[30])))
	if int32(uint32(p)>>16) != l {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	x = d + aD
	y = p & 65535
	z = y << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bj
	co = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = co
s:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	Fn9870(m, b+912, b+576, b+560, b+544)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	Fn10157(m, b+896, b+528, 139696, 6063288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if j|128 != 195 {
		goto b
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+896))
	f = d + base.I32_trunc_sat_f64_u(cp)
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	switch aH + -6 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 3:
		goto v
	case 5:
		goto w
	}
b:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	Fn10157(m, b+880, b+112, 139696, 6063432)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn10157(m, b+832, b+96, 139696, 6063504)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bI&4294967167 != 67 {
		goto x
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bK
y:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4693803868981559296
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4687006138342834176
	F = b + 3024
	Fn10143(m, F, 3, b+608)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ai
	aj = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ak
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = i
	al = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn9118(m, F, b+64, b+48, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn10015(m, b)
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
p:
	k = base.I32_trunc_sat_f64_u(cn)
	goto q
m:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	Fn9162(m, b+3024, b+592, 139696, 6063216)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 3040
	return
d:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	Fn9942(m, b+848, b+320, b+304)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	G = 0
	ao = an & 4294967295
	if ao == 72 {
		q = G
		goto z
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	Fn9115(m, b+864, b+288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	Fn10116(m, b+272)
	a = m.M
	cq = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = base.I32_trunc_sat_f64_u(cq)
z:
	r = d + q
	cr = *(*float64)(unsafe.Add(a, uint32(b)+880))
	H = base.I32_trunc_sat_f64_u(cr)
	s = d + H
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto A
	}
	t = 0
B:
	I = d + t
	e = G
C:
	if ao != 72 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J <= e {
		goto e
	}
	if uint32(J) <= uint32(e) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(a3) <= uint32(e) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+a4+e<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b8
	if base.I32_wrap_i64(as) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(H)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	Fn9424(m, b+800, b+208, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
F:
	n = e + 1
h:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cd
	if t != 0 {
		goto G
	}
	o = 0
H:
	if o == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+6063360+o<<2&28)))
	if int32(uint32(u)>>16) != o {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)+12))
	N = d + bd
	O = u & 65535
	P = O << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ce
	ct = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ct
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	Fn9876(m, b+3024, b+176, b+160, b+144, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = n
	goto C
i:
	v = float64(0)
	goto c
I:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	ad = 4693790262525165568
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	aV = Fn10130(m, b+384, b+368)
	a = m.M
	if aV != 0 {
		goto d
	}
	goto b
v:
	if j != 195 {
		goto J
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	E = aS
K:
	if E != 112 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	ab = 4693805724407431168
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	aU = Fn10130(m, b+512, b+496)
	a = m.M
	if aU != 0 {
		goto i
	}
	goto b
t:
	if j != 195 {
		goto L
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	D = aO
M:
	switch D&65535 + -102 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto b
	}
w:
	if j != 195 {
		goto P
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	C = aL
Q:
	if C != 109 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	V = 4693871695105097728
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	aN = Fn10130(m, b+416, b+400)
	a = m.M
	if aN == 0 {
		goto b
	}
	goto d
u:
	if j != 195 {
		goto R
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	A = aI
S:
	B = A & 65535
	if B == 109 {
		goto I
	}
	if B != 99 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	T = 4688265903790358528
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	aK = Fn10130(m, b+352, b+336)
	a = m.M
	if aK != 0 {
		goto d
	}
	goto b
R:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	A = aJ
	goto S
P:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	C = aM
	goto Q
L:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	D = aP
	goto M
O:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	by = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	Z = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	aR = Fn10130(m, b+480, b+464)
	a = m.M
	if aR != 0 {
		goto i
	}
	goto b
N:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	bw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	X = 4693790881000456192
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	aQ = Fn10130(m, b+448, b+432)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto i
J:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	E = aT
	goto K
x:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn9072(m, b+3024, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto y
A:
	t = base.I32_trunc_sat_f64_u(cs)
	goto B
f:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ar
	goto g
e:
	ay = float64(1)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if b5 != 0 {
		goto T
	}
	if q == 0 {
		v = ay
		goto c
	}
T:
	Fn10117(m)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	Fn9116(m, b+3024, b+224)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = ay
	goto c
D:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	Fn9207(m, b+3024, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b2
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a6) < 3 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a7) <= 2 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+a8)+16))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
k:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(aq+-1) {
		goto V
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		n = e
		goto h
	}
	goto e
E:
	if g&4398046511104 != 0 {
		K = b + 3024
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
j:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	goto k
U:
	if h&4398046511104 != 0 {
		L = b + 656
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
V:
	if aq == 0 {
		n = e
		goto h
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	a9 = Fn10003(m, b+240)
	a = m.M
	if a9 == 0 {
		n = e
		goto h
	}
	goto e
G:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	o = bc
	goto H
n:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	Fn9162(m, b+3024, b+192, 889000, 6063360)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, au, g, d, av, aw, s, ax, t, ay, az, A, j int32
	var B, aA, aB, C, c, aC, aD, aE, aF, aG, D, i, aH, E, aI, aJ int32
	var aK, l, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, F int32
	var e, u, G, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, H, h, I int32
	var bo, bp, bq, br, bs, bt, J, k, K, bu, bv, v, bw, n, L int32
	var f, o, N, O, P, p, Q, R, S, q, T, U, bx, by, bz, V int64
	var W, bA, bB, bC, X, r, Y, Z, bD, bE, bF, aa, w, ab, bG, bH int64
	var bI, ac, ad, bJ, bK, bL, ae int64
	var bM, bN, af, bO, x, bP, bQ, ag, ah, ai, aj, ak, al, am, bR, bS float64
	var an, ao, ap, aq, bT, bU, y, bV, z, bW float64
	ar = m.G0
	b = ar - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	N = 4693004249150259200
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	Fn9329(m, b+432, b+240, b+224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+672)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+664)) = bM
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto d
	}
	Fn10056(m, l1)
	a = m.M
d:
	P = 4693004661467119616
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	Fn9329(m, b+432, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+432))
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+688)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+680)) = bN
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto e
	}
	Fn10056(m, l1)
	a = m.M
e:
	S = 4693065615642984448
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	Fn9329(m, b+432, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+432))
	s = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+704)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+696)) = af
	if uint32(s) < 3 {
		x = af
		t = s
		goto f
	}
	Fn10056(m, l1)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+704)))
	bO = *(*float64)(unsafe.Add(a, uint32(d)+696))
	x = bO
	t = ax
f:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	bP = *(*float64)(unsafe.Add(a, uint32(d)+680))
	bQ = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(t) & 255
	A = 3
	Fn9120(m, b+480, A)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+480))
	j = g + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bQ
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bP
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = x
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if B != 0 {
		goto g
	}
	aA = Fn10115(m, 569544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aA)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	Fn9394(m, b+432, b+144, 2334336, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	*(*float64)(unsafe.Add(a, uint32(d)+712)) = ag
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+720)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto i
	}
	Fn10056(m, l1)
	a = m.M
i:
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	aC = Fn10113(m, c+4926, l1)
	a = m.M
	aD = Fn10113(m, c+4927, l1)
	a = m.M
	aE = Fn10113(m, c+4928, l1)
	a = m.M
	aF = Fn10113(m, c+4929, C)
	a = m.M
	aG = Fn10113(m, c+4930, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 6
	ah = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ah
	D = 5
	Fn9120(m, b+496, D)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = g + base.I32_trunc_sat_f64_u(ai)
	aH = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(i)+17)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(aE)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = ah
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if E != 0 {
		goto j
	}
	aI = Fn10115(m, 569704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aI)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	bA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	Fn9394(m, b+432, b+112, 2334408, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	*(*float64)(unsafe.Add(a, uint32(d)+568)) = ai
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+576)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto l
	}
	Fn10056(m, l1)
	a = m.M
l:
	aK = Fn10113(m, c+4931, l1)
	a = m.M
	l = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+736)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(d)+728)) = base.F64_convert_i32_u(aK)
	Fn10056(m, l1)
	a = m.M
	aL = Fn10113(m, c+4932, l1)
	a = m.M
	aM = Fn10113(m, c+4933, l1)
	a = m.M
	aN = Fn10113(m, c+4934, l1)
	a = m.M
	aO = Fn10113(m, c+4935, l1)
	a = m.M
	aP = Fn10113(m, c+4936, l1)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	aj = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aj
	aQ = Fn10113(m, c+4937, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	ak = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ak
	aR = Fn10113(m, c+4938, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	al = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = al
	aS = Fn10113(m, c+4939, l1)
	a = m.M
	aT = Fn10113(m, c+4940, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	am = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = am
	aU = Fn10113(m, c+4941, l1)
	a = m.M
	aV = Fn10113(m, c+4942, l1)
	a = m.M
	aW = Fn10113(m, c+4943, l1)
	a = m.M
	aX = Fn10113(m, c+4944, l1)
	a = m.M
	aY = Fn10113(m, c+4945, l1)
	a = m.M
	aZ = Fn10113(m, c+4946, l1)
	a = m.M
	a0 = Fn10113(m, c+4947, l1)
	a = m.M
	a1 = Fn10113(m, c+4948, l1)
	a = m.M
	a2 = Fn10113(m, c+4949, l1)
	a = m.M
	a3 = Fn10113(m, c+4950, l1)
	a = m.M
	a4 = Fn10113(m, c+4951, l1)
	a = m.M
	a5 = Fn10113(m, c+4952, l1)
	a = m.M
	a6 = Fn10113(m, c+4953, l1)
	a = m.M
	a7 = Fn10113(m, c+4954, l1)
	a = m.M
	a8 = Fn10113(m, c+4955, l1)
	a = m.M
	a9 = Fn10113(m, c+4956, l1)
	a = m.M
	ba = Fn10113(m, c+4957, l1)
	a = m.M
	bb = Fn10113(m, c+4958, l1)
	a = m.M
	bc = Fn10113(m, c+4959, l1)
	a = m.M
	bd = Fn10113(m, c+4960, l1)
	a = m.M
	F = 29
	Fn9120(m, b+448, F)
	a = m.M
	bR = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = g + base.I32_trunc_sat_f64_u(bR)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(aM)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(aL)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(aN)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = aj
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = ak
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = al
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = am
	Y = 434041037028460038
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, uint32(e)+112)) = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(a, uint32(e)+120)) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(e)+128)) = base.F64_convert_i32_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(e)+136)) = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(e)+144)) = base.F64_convert_i32_u(aZ)
	u = 1542
	*(*uint16)(unsafe.Add(a, uint32(e)+93)) = uint16(u)
	*(*float64)(unsafe.Add(a, uint32(e)+152)) = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(a, uint32(e)+168)) = base.F64_convert_i32_u(a1)
	*(*uint8)(unsafe.Add(a, uint32(e)+95)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(e)+176)) = base.F64_convert_i32_u(a2)
	*(*float64)(unsafe.Add(a, uint32(e)+184)) = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(a, uint32(e)+192)) = base.F64_convert_i32_u(a4)
	*(*float64)(unsafe.Add(a, uint32(e)+200)) = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(a, uint32(e)+208)) = base.F64_convert_i32_u(a6)
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = Y
	*(*float64)(unsafe.Add(a, uint32(e)+216)) = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(e)+224)) = base.F64_convert_i32_u(a8)
	*(*float64)(unsafe.Add(a, uint32(e)+240)) = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(e)+248)) = base.F64_convert_i32_u(ba)
	*(*uint16)(unsafe.Add(a, uint32(e)+232)) = uint16(u)
	*(*float64)(unsafe.Add(a, uint32(e)+256)) = base.F64_convert_i32_u(bb)
	*(*uint8)(unsafe.Add(a, uint32(e)+234)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(e)+235)) = uint16(u)
	*(*float64)(unsafe.Add(a, uint32(e)+264)) = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(e)+272)) = base.F64_convert_i32_u(bd)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if G != 0 {
		goto m
	}
	be = Fn10115(m, 570904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(be)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	Fn9394(m, b+432, b+80, 2334768, b+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
n:
	bS = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(d)+488)) = bS
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(d)+496)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto o
	}
	Fn10056(m, l1)
	a = m.M
o:
	bg = Fn10113(m, c+4961, l1)
	a = m.M
	bh = Fn10113(m, c+4962, l1)
	a = m.M
	bi = Fn10113(m, c+4963, l1)
	a = m.M
	bj = Fn10113(m, c+4964, l1)
	a = m.M
	bk = Fn10113(m, c+4965, l1)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	an = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = an
	bl = Fn10113(m, c+4966, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	ao = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ao
	bm = Fn10113(m, c+4967, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	ap = base.F64_convert_i32_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ap
	bn = Fn10113(m, c+4968, 0)
	a = m.M
	H = 8
	Fn9120(m, b+464, H)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = g + base.I32_trunc_sat_f64_u(aq)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(bh)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = base.F64_convert_i32_u(bj)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = an
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = ao
	*(*float64)(unsafe.Add(a, uint32(h)+72)) = ap
	*(*float64)(unsafe.Add(a, uint32(h)+80)) = base.F64_convert_i32_u(bn)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if I != 0 {
		goto p
	}
	bo = Fn10115(m, 571200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(bo)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	bG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	Fn9394(m, b+432, b+48, 2334912, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
q:
	*(*float64)(unsafe.Add(a, uint32(d)+744)) = aq
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(d)+752)) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto r
	}
	Fn10056(m, l1)
	a = m.M
r:
	bq = Fn10113(m, c+4969, l1)
	a = m.M
	br = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+768)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(d)+760)) = base.F64_convert_i32_u(bq)
	Fn10056(m, l1)
	a = m.M
	bT = *(*float64)(unsafe.Add(a, uint32(d)+728))
	bU = *(*float64)(unsafe.Add(a, uint32(d)+760))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+768)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+736)))
	J = 2
	Fn9120(m, b+512, J)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+512))
	k = g + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = bU
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bT
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	if K != 0 {
		goto s
	}
	bu = Fn10115(m, 571568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(bu)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Fn9394(m, b+432, b+16, 2335128, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
t:
	*(*float64)(unsafe.Add(a, uint32(d)+776)) = y
	v = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(d)+784)) = uint8(v)
	if uint32(v) < 3 {
		z = y
		n = v
		goto u
	}
	Fn10056(m, l1)
	a = m.M
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	bV = *(*float64)(unsafe.Add(a, uint32(d)+776))
	z = bV
	n = bw
u:
	*(*uint8)(unsafe.Add(a, uint32(d)+800)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+792)) = z
	if 2 < uint32(n&255) {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = z
c:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 2576
	return
a:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(B)
	goto h
j:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(E)
	goto k
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(G)
	goto n
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto q
s:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(K)
	goto t
v:
	Fn10056(m, l1)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+800)))
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(L)
	bW = *(*float64)(unsafe.Add(a, uint32(d)+792))
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = bW
	if uint32(L) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
}
func Fn5703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var am, a, an, ao, u, g, v, w, ap, aq, ar, as, x, at, au, av int32
	var y, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var z, A, aL, aM, aN, aO, aP, aQ, aR, aS, B, l, aT, aU, aV, C int32
	var n, aW, aX int32
	var c, aY, D, d, aZ, a0, a1, o, E, F, G, a2, a3, a4, a5, a6 int64
	var h, a7, a8, a9, ba, bb, bc, bd, be, H, bf, bg, I, J, K, bh int64
	var bi, bj, bk, bl, L, N, bm, bn, bo, bp, bq, br, i, bs, bt, bu int64
	var bv, bw, bx, O, by, bz, bA, bB, bC, P, Q, bD, bE, j, k, R int64
	var bF, bG, S, T, U, V, W, bH, X, e, Y, Z, aa, f, ab, ac int64
	var bI, bJ, bK, bL, p, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ad int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, ae, af, b6, b7, b8, b9 int64
	var ca, cb, cc, cd int64
	var ce, ag, cf, cg, ah, ai, ch, q, r, s, t, aj, ak, al float64
	am = m.G0
	a = am - 3424
	m.G0 = a
	if 33030144 <= uint32(a+1360) {
		goto f
	}
	an = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(an-(a+1360)) < 131073 {
		goto f
	}
	Fn8678(m, a+1360)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	u = 0
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	v = Fn10106(m, u, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g+v))) = u
	w = g + l1
	ce = *(*float64)(unsafe.Add(b, uint32(w)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = ce
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aY
	ap = *(*int32)(unsafe.Add(b, _consts[38]))
	if ap != 0 {
		ag = float64(87744)
		goto l
	}
	aq = Fn9340(m)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ag = base.F64_convert_i32_u(aq)
l:
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = ag
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = D
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = D
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a1
	Fn9128(m, a+1312, a+880, a+864, a+848, a+832)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if o == 0 {
		goto g
	}
	cf = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	x = base.I32_trunc_sat_f64_u(cf)
	if o != 7 {
		goto m
	}
	if x == 0 {
		goto g
	}
m:
	at = 0
	au = *(*int32)(unsafe.Add(b, _consts[18]))
	av = Fn10113(m, au+7831, at)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(av)
	y = base.I32_wrap_i64(o)
	if y == 81 {
		goto n
	}
	if y != 72 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(b, uint32(g+x)+12))
	if aw == 0 {
		goto p
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = E
	Fn10157(m, a+3408, a+672, 97256, 5093736)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = cg
	G = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = G
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a6
	Fn9870(m, a+1264, a+656, a+640, a+624)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bc
h:
	q = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = q
	O = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = O
	by = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bA
	Fn9212(m, a+3408, a+496, a+480)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bC
	Fn10157(m, a+3408, a+464, 316048, 5093880)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = P
	Fn10157(m, a+1248, a+448, 482320, 5093952)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bE
	Fn10157(m, a+3408, a+432, 673872, 5094024)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	if j == 0 {
		goto r
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	if j != 7 {
		k = j
		s = r
		goto i
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		k = j
		s = r
		goto i
	}
r:
	z = 0
	A = Fn10106(m, z, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g+A))) = z
	k = 72
	s = base.F64_convert_i32_u(A)
i:
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = k
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bG
	Fn9212(m, a+3408, a+416, a+400)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = q
	S = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = S
	T = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = U
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = V
	W = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = S
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bH
	Fn8869(m, a+1344, a+384, a+368, a+352)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = X
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	Z = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	Fn8869(m, l0, a+336, a+320, a+304)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aa
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f
	ab = 7
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = f
	ac = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	Fn9121(m, a+1200, a+288, a+272, a+256)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	bI = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bJ
	Fn8796(m, a+3408, a+240)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bL
	t = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	p = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	Fn8760(m, a+1184, a+224)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(l2)))
	bN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bM
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	bR = *(*int64)(unsafe.Add(b, uint32(l0)))
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bQ
	Fn5758(m, a+3408, l1, a+208, a+192, a+176, a+160)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bV
	Fn8796(m, a+912, a+144)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = t
	ad = *(*int64)(unsafe.Add(b, uint32(a)+920))
	aj = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if p != 1 {
		goto s
	}
	if ad != 1 {
		goto b
	}
	if base.F64_ne(t, aj) != 0 {
		goto b
	}
d:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b5
	Fn8760(m, a+896, a+64)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	ae = *(*int64)(unsafe.Add(b, uint32(a)+904))
	al = *(*float64)(unsafe.Add(b, uint32(a)+896))
	af = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if af != 1 {
		goto t
	}
	if ae != 1 {
		goto b
	}
	if base.F64_ne(ak, al) != 0 {
		goto b
	}
c:
	m.G0 = a + 3424
	return
a:
	return
j:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bx
	goto h
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = i
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i
	Fn9106(m, a+1264, a+720, a+704, a+688)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto j
g:
	Fn10017(m, 42, 97192)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = L
	Fn10157(m, a+1216, a+560, 97256, 6277992)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = br
	Fn9870(m, a+1280, a+544, a+528, a+512)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
n:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = be
	Fn8778(m, a+1104, a+816)
	b = m.M
	H = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(H+-1) {
		goto u
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto k
	}
	goto e
p:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = h
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h
	Fn8733(m, a+1264, a+608, a+592, a+576)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto q
k:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = I
	Fn10157(m, a+3408, a+784, 97256, 5093808)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = ch
	K = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bl
	Fn9870(m, a+1264, a+768, a+752, a+736)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
u:
	if H == 0 {
		goto e
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bg
	aA = Fn10003(m, a+800)
	b = m.M
	if aA == 0 {
		goto e
	}
	goto k
s:
	B = base.I32_wrap_i64(ad)
	l = base.I32_wrap_i64(p)
	if l&-129 != 67 {
		goto v
	}
	if B&-129 == 67 {
		goto w
	}
v:
	if l != B {
		goto b
	}
	if l != 4 {
		goto x
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bZ
	aT = Fn10146(m, a+128, a+112)
	b = m.M
	if aT != 0 {
		goto b
	}
	goto d
w:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b3
	aU = Fn10130(m, a+96, a+80)
	b = m.M
	if aU == 0 {
		goto b
	}
	goto d
x:
	if base.I32_trunc_sat_f64_u(t) != base.I32_trunc_sat_f64_u(aj) {
		goto b
	}
	goto d
t:
	C = base.I32_wrap_i64(ae)
	n = base.I32_wrap_i64(af)
	if n&-129 != 67 {
		goto y
	}
	if C&-129 == 67 {
		goto z
	}
y:
	if n != C {
		goto b
	}
	if n != 4 {
		goto A
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b9
	aW = Fn10146(m, a+48, a+32)
	b = m.M
	if aW != 0 {
		goto b
	}
	goto c
z:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cd
	aX = Fn10130(m, a+16, a)
	b = m.M
	if aX == 0 {
		goto b
	}
	goto c
A:
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(al) {
		goto b
	}
	goto c
	goto c
}
func Fn5743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, b, af, ag, e, d, ah, ai, aj, s, t, ak, al, o, p, am int32
	var u, an, f, ao, ap, v, aq, ar, w, g, as, at, x, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, y, aH, aI, aJ, aK, aL int32
	var z, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var c, A, aW, aX, aY, aZ, a0, B, a1, a2, C, D, E, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, F, G, H, I, bb, J, bc, bd, be, bf, bg int64
	var K, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, L, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, N, bC, bD, bE, O, bF, bG, bH, bI int64
	var P, Q, bJ, bK, bL, R, bM, bN, q, bO, i, S, T, U, bP, r int64
	var bQ, bR, bS, bT, bU, bV, V, W, X, Y, k, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, h, b8, b9, ca, cb, cc, cd, l, ce int64
	var cf, cg, ch, ci, cj, ck, Z int64
	var cl, cm, n, cn, co, cp, cq, cr, aa, ab, cs, ac, ad, ct, cu, j float64
	var cv float64
	_ = aQ
	ae = m.G0
	b = ae - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+1088)) < 131073 {
		goto e
	}
	Fn8678(m, b+1088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l2
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = A
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	Fn10157(m, b+1024, b+680, 622128, 4702560)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a0
	Fn9900(m, b+1072, b+664, b+648)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if B == 0 {
		goto l
	}
	if B != 7 {
		goto f
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(cm) != 0 {
		goto f
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj == 0 {
		goto m
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
b:
	m.G0 = b + 3136
	return
a:
	return
f:
	D = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	n = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(s)
	t = e + s
	E = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	cn = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	Fn10157(m, b+1008, b+632, 487464, 4702632)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4607182418800017408
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a6&4294967167 != 67 {
		goto n
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
o:
	F = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4693636399616753664
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	o = 3
	Fn10143(m, b+896, o, b+848)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	co = *(*float64)(unsafe.Add(a, uint32(b)+896))
	p = Fn10106(m, 0, 2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	u = e + am
	cp = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))))
	Fn9120(m, b+944, o)
	a = m.M
	cq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = e + base.I32_trunc_sat_f64_u(cq)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(an)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ao)
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = I
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if v != 0 {
		goto p
	}
	aq = Fn10115(m, 627400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aq)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	bc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	Fn9394(m, b+896, b+600, 2380128, b+584)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
q:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	Fn10112(m, p, 0, b+568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+p))) = 1
	w = 3
	Fn9120(m, b+928, w)
	a = m.M
	cr = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g = e + base.I32_trunc_sat_f64_u(cr)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bb)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(as)
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693636124738846720
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = co
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if x != 0 {
		goto r
	}
	au = Fn10115(m, 627440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(au)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	Fn9394(m, b+896, b+552, 2380200, b+536)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
s:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	Fn9876(m, b+896, b+520, b+504, b+488, b+472)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(L+-1) {
		goto t
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l6)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = n
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	Fn9886(m, b+800, b+376, b+360)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(O+-1) {
		goto u
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = n
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ct = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	Fn9887(m, b+896, b+328, b+312)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if R == 0 {
		goto v
	}
	if R != 7 {
		goto j
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(cu) != 0 {
		goto j
	}
v:
	Fn10017(m, 42, 96968)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	Fn9072(m, b+896, b+616)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto s
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	Fn10157(m, b+1056, b+440, 622760, 4702704)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	Fn10157(m, b+1040, b+424, 111736, 4702776)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	Fn9887(m, b+896, b+408, b+392)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
t:
	if L == 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	ax = Fn10003(m, b+456)
	a = m.M
	if ax == 0 {
		goto c
	}
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto w
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto b
u:
	if O == 0 {
		goto i
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	aC = Fn10003(m, b+344)
	a = m.M
	if aC == 0 {
		goto i
	}
	goto h
w:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto b
j:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	Fn10157(m, b+896, b+296, 622144, 4702848)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	j = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	S = q + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	T = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(T) {
		goto y
	}
	U = T
z:
	r = U
k:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	Fn9927(m, b+896, 2, y+7372, b+280, aH, b+264, b+248, 1, b+744)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn9115(m, b+896, b+232)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Fn10116(m, b+216)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	aK = Fn9956(m, b+200, b+184, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto A
	}
	z = 0
B:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	Fn9957(m, b+992, b+168)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	aN = Fn9958(m, b+152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto C
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	Fn9477(m, b+896, b+136)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b5
C:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b7
	if z&1 != 0 {
		goto D
	}
	aQ = Fn10113(m, y+7432, l2)
	a = m.M
D:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	ca = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	Fn5743(m, b+896, b+120, l2, b+104, b+88, b+72, b+56)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	aS = Fn9956(m, b+40, b+24, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		z = 1
		goto B
	}
A:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if cg != 0 {
		goto E
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(cv) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	Fn9116(m, b+896, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV == 0 {
		goto G
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto b
d:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto k
x:
	if base.F64_ge(j, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
H:
	bP = Fn9997(m, j)
	a = m.M
	r = bP
	goto k
y:
	U = 9221120237041090560
	goto z
G:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
}
func Fn5831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var t, u, c, af, v, ag, ah, ai, aj, ak, al, am, an, ao, w, x int32
	var d, ap, y, aq, ar, as, at, z, au, av, aw, ax, ay, az, A, B int32
	var e, aA, C, aB, aC, aD, aE, aF, D, aG, aH, g int32
	var f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, i, l, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var E, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, j, n, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, F, bx, by, bz, bA, bB, bC int64
	var bD, k, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, G, H, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var I, h, b6, J, K, L, N, b7, b8, b9, ca, cb int64
	var cc, o, p, cd, ce, cf, cg, ch, ci, q, r, cj, ck, cl, cm, cn float64
	var s, O, co, cp, cq, cr, P, cs, ct, cu float64
	Q = m.G0
	b = Q - 2992
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+864)) < 131073 {
		goto c
	}
	Fn8678(m, b+864)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	Fn10157(m, b+848, b+640, 214592, 5412480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	Fn10157(m, b+832, b+624, 97528, 5412552)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	V = Fn10129(m, b+608, 98528, 19)
	a = m.M
	if V != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	W = Fn10129(m, b+448, 97848, 23)
	a = m.M
	if W != 0 {
		goto i
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	X = Fn10129(m, b+272, 98552, 18)
	a = m.M
	if X == 0 {
		goto j
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	Fn10157(m, b+816, b+256, 111736, 5413704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Fn10157(m, b+800, b+240, 214592, 5413776)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	Fn10157(m, b+2976, b+224, 128032, 5413848)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if i == 0 {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if i != 7 {
		l = i
		p = o
		goto d
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		l = i
		p = o
		goto d
	}
k:
	l = 7
	p = float64(0)
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	Fn10157(m, b+2976, b+208, 135208, 5413920)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	Fn10157(m, b+2976, b+192, 135192, 5413992)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	Fn10157(m, b+784, b+176, 135176, 5414064)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+784))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	Fn10157(m, b+2976, b+160, 127048, 5414136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	t = 7
	Fn9120(m, b+768, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+768))
	c = u + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(a7)
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681508855081861120
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = cd
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ce
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = cf
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cg
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	if v != 0 {
		goto l
	}
	ag = Fn10115(m, 708128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ag)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	Fn9394(m, b+2976, b+144, 2467536, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = b + 768
b:
	ca = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	m.G0 = b + 2992
	return
a:
	return
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	g = b + 768
	goto b
j:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	Fn10157(m, b+816, b+112, 214592, 5414208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	Fn10157(m, b+800, b+96, 214592, 5414280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b1&4294967167 != 67 {
		goto n
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b3
e:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b6
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4694330603770740736
	D = b + 2976
	Fn10143(m, D, 3, b+656)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	K = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = h
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	Fn9118(m, D, b+64, b+48, b+32, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	Fn10015(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	g = b + 768
	goto b
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	Fn10157(m, b+816, b+432, 214592, 5413128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bD
	Fn10157(m, b+2976, b+416, 128032, 5413200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if k == 0 {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if k != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto f
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	O = s
	z = base.I32_wrap_i64(k)
p:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	Fn10157(m, b+2976, b+400, 135208, 5413272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	Fn10157(m, b+2976, b+384, 135192, 5413344)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	Fn10157(m, b+2976, b+368, 135176, 5413416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	Fn10157(m, b+784, b+352, 214592, 5413488)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	Fn10157(m, b+2976, b+336, 133880, 5413560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	Fn10157(m, b+2976, b+320, 127048, 5413632)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	P = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = P
	A = 7
	Fn9120(m, b+752, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+752))
	e = B + base.I32_trunc_sat_f64_u(cs)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(bR)
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681460476570238976
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = co
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cp
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cq
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = cr
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	if C != 0 {
		goto q
	}
	aB = Fn10115(m, 708056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aB)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	Fn9394(m, b+2976, b+304, 2467464, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = b + 752
	goto b
h:
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	Fn10157(m, b+816, b+592, 111736, 5412624)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Fn10157(m, b+800, b+576, 214592, 5412696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	Fn10157(m, b+2976, b+560, 128032, 5412768)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if j == 0 {
		goto r
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if j != 7 {
		n = j
		r = q
		goto g
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		n = j
		r = q
		goto g
	}
r:
	n = 7
	r = float64(0)
g:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	Fn10157(m, b+2976, b+544, 135208, 5412840)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	Fn10157(m, b+2976, b+528, 135192, 5412912)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bs
	Fn10157(m, b+784, b+512, 135176, 5412984)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	Fn10157(m, b+2976, b+496, 127048, 5413056)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	w = 7
	Fn9120(m, b+768, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+768))
	d = x + base.I32_trunc_sat_f64_u(cn)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bt)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681507205814419456
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cj
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ck
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = cl
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = cm
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(w)
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	if y != 0 {
		goto m
	}
	aq = Fn10115(m, 707984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aq)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	Fn9394(m, b+2976, b+480, 2467392, b+464)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = b + 768
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	O = float64(0)
	z = 7
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(C)
	g = b + 752
	goto b
n:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	Fn9072(m, b+2976, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, d, l, n, i, aj, j, o, ak, q, r, s int32
	var al, am, an, ao, ap, aq, ar, t, h, as, at, au, av, aw, ax, u int32
	var v, w, e, ay, x, az, aA, aB, aC, aD, aE, y, z, A, f, aF int32
	var B, aG, aH, aI, aJ, aK, C, D, E, g, aL, F, aM, aN, aO, aP int32
	var aQ, aR, aS int32
	var c, G, aT, aU, aV, aW, H, I, p, aX, aY, aZ, a0, a1, J, a2 int64
	var a3, a4, K, a5, a6, L, N, O, P, a7, k, a8, a9, ba, bb, bc int64
	var bd, Q, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, R, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, S, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, T, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, U, cc, cd, ce, cf, cg, ch, ci, cj, V, W, ck, cl, X int64
	var cm, cn, co, cp, Y, Z, aa, cq, cr, cs, ab, ac, ct, cu, cv, cw float64
	var cx, cy, cz, cA, cB, cC, ad, ae float64
	af = m.G0
	b = af - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+992)) < 131073 {
		goto e
	}
	Fn8678(m, b+992)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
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
	ai = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 1)
	a = m.M
	n = d + l
	cm = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = cm
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto i
	}
	Fn10056(m, l)
	a = m.M
i:
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto j
	}
	i = 0
k:
	if i == 0 {
		j = ai
		goto l
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aj
l:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[46])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	q = d + ak
	r = o & 65535
	s = r << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aU
	co = *(*float64)(unsafe.Add(a, uint32(q+s+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = co
m:
	H = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	Fn10157(m, b+944, b+656, 3152, 6131976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = p
	aX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aX
	if p == 0 {
		goto b
	}
	if p != 7 {
		goto n
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		goto b
	}
n:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	Fn10157(m, b+960, b+640, 625464, 6132048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a1
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	ap = Fn10113(m, ao+8231, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ap)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	Fn5872(m, b+3040, b+624, b+608)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(K+-1) {
		goto o
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
b:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 3056
	return
a:
	return
j:
	i = base.I32_trunc_sat_f64_u(cn)
	goto k
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aW
	Fn9162(m, b+3040, b+672, 261408, 6131904)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto m
c:
	L = 37
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = L
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aa
	h = d + t
	N = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = N
	cq = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aa
	O = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	cr = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cr
	P = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	cs = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cs
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	Fn9933(m, b+880, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if at != 6 {
		goto p
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	Fn8778(m, b+736, b+352)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(Q+-1) {
		goto q
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto g
	}
h:
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	Fn10157(m, b+832, b+176, 183536, 6132552)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	cA = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	Fn10157(m, b+816, b+160, 593160, 6132624)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	C = 0
	D = Fn10106(m, C, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = C
	E = 3
	Fn9120(m, b+800, E)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+800))
	g = d + base.I32_trunc_sat_f64_u(cC)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bZ)
	aL = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cA
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cB
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(D)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if F != 0 {
		goto r
	}
	aM = Fn10115(m, 897056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aM)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	Fn9394(m, b+3040, b+144, 2615280, b+128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	Fn9870(m, b+848, b+112, b+96, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
t:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cb
u:
	U = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(U+-1) {
		goto v
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto d
	}
	goto b
o:
	if K == 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	ar = Fn10003(m, b+592)
	a = m.M
	if ar != 0 {
		goto b
	}
	goto c
p:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	Fn10157(m, b+3040, b+496, 96720, 6325584)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	cw = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cw
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	Fn10157(m, b+3040, b+480, 183536, 6325656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bI
	Fn10157(m, b+3040, b+464, 593160, 6325728)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	y = 0
	z = Fn10106(m, y, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+z))) = y
	A = 3
	Fn9120(m, b+768, A)
	a = m.M
	cz = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = d + base.I32_trunc_sat_f64_u(cz)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bG)
	aF = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cx
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cy
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(z)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if B != 0 {
		goto w
	}
	aG = Fn10115(m, 911048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aG)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	Fn9394(m, b+3040, b+448, 6132696, b+432)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	Fn9876(m, b+864, b+416, b+400, b+384, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto u
g:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	Fn10157(m, b+832, b+320, 96720, 6132336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn10157(m, b+3040, b+304, 183536, 6132408)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn10157(m, b+800, b+288, 593160, 6132480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+v))) = u
	w = 3
	Fn9120(m, b+784, w)
	a = m.M
	cv = *(*float64)(unsafe.Add(a, uint32(b)+784))
	e = d + base.I32_trunc_sat_f64_u(cv)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bm)
	ay = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ct
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cu
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(v)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if x != 0 {
		goto y
	}
	az = Fn10115(m, 897016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(az)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	bq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	Fn9394(m, b+3040, b+272, 2615208, b+256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	Fn9876(m, b+848, b+240, b+224, b+208, b+192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto t
q:
	if Q == 0 {
		goto h
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	au = Fn10003(m, b+336)
	a = m.M
	if au == 0 {
		goto h
	}
	goto g
y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto z
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto x
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(F)
	goto s
d:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	Fn10157(m, b+3040, b+48, 625464, 6132768)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn10157(m, b+3040, b+32, 183536, 6132840)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	ck = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9887(m, b+3040, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
v:
	if U == 0 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	aP = Fn10003(m, b+64)
	a = m.M
	if aP == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, z, e, f, az, g, t, aA, A, B, C int32
	var aB, aC, aD, aE, aF, D, aG, E, aH, aI, aJ, aK, aL, F, c, h int32
	var aM, i, u, aN, G, H, I, aO, aP, aQ, J, j, aR, k, v, aS int32
	var K, L, N, aT, aU, O, l, aV, n, w, aW, P, Q, R, aX, aY int32
	var aZ, S, o, a0, p, x, a1, T, U, V, a2, W, a3, a4, X, q int32
	var r, a5, s, y, a6, Y, Z, aa, a7, a8 int32
	var d, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, ab, bt, ac, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ad int64
	var ae, af, ag, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, ah, ai, aj, ak, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, al int64
	var am, cf, cg, ch, ci, cj, ck, an, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, ao, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var ap, aq, cI, cJ, cK, cL, cM, cN, ar int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, as, at, cY, cZ, c0, c1 float64
	var c2 float64
	au = m.G0
	b = au - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+912)) < 131073 {
		goto d
	}
	Fn8678(m, b+912)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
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
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	Fn10157(m, b+896, b+688, 97528, 3101424)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	ay = Fn10129(m, b+672, 98512, 12)
	a = m.M
	if ay == 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = be
	z = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto m
	}
	f = z
n:
	if f == 0 {
		g = z
		goto o
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = az
o:
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[56])))
	if int32(uint32(t)>>16) != g {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	A = e + aA
	B = t & 65535
	C = B << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bg
	cP = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cP
p:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bm
	Fn10157(m, b+832, b+640, 139696, 3101568)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	aD = Fn10129(m, b+624, 3120, 3)
	a = m.M
	if aD != 0 {
		goto q
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	Fn10157(m, b+816, b+608, 139696, 3101640)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	aF = Fn10129(m, b+592, 3128, 3)
	a = m.M
	if aF == 0 {
		goto r
	}
q:
	D = e + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(D)+144)))
	cQ = *(*float64)(unsafe.Add(a, uint32(D)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	Fn10157(m, b+768, b+576, 236784, 3101712)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	Fn10157(m, b+784, b+544, 130592, 3101856)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	Fn9876(m, b+752, b+528, b+512, b+496, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 2960
	return
a:
	return
l:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	Fn10157(m, b+880, b+464, 97528, 3101928)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	aL = Fn10129(m, b+448, 107128, 13)
	a = m.M
	if aL == 0 {
		goto t
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto u
	}
	h = F
v:
	if h == 0 {
		i = F
		goto w
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aM
w:
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(u)>>16) != i {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + aN
	H = u & 65535
	I = H << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bO
	cT = *(*float64)(unsafe.Add(a, uint32(G+I+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cT
x:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	af = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	Fn9876(m, b+752, b+416, b+400, b+384, b+368)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	Fn10157(m, b+864, b+352, 141216, 3102072)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b0
	J = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto y
	}
	j = J
z:
	if j == 0 {
		k = J
		goto A
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aR
A:
	if k == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(v)>>16) != k {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aS
	L = v & 65535
	N = L << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	cV = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cV
B:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn9876(m, b+720, b+320, b+304, b+288, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	O = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto C
	}
	l = O
D:
	if l == 0 {
		n = O
		goto E
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aV
E:
	if n == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[59])))
	if int32(uint32(w)>>16) != n {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aW
	Q = w & 65535
	R = Q << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	cX = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cX
F:
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cf
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	Fn9876(m, b+720, b+240, b+224, b+208, b+192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(an+-1) {
		goto G
	}
	as = *(*float64)(unsafe.Add(a, uint32(l4)))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto c
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(cO)
	goto n
e:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	Fn9162(m, b+752, b+656, 245448, 3101496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto p
r:
	E = e + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(E)+144)))
	cR = *(*float64)(unsafe.Add(a, uint32(E)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	Fn10157(m, b+768, b+560, 236808, 3101784)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto s
t:
	X = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto H
	}
	r = X
I:
	if r == 0 {
		s = X
		goto J
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+6)))
	s = a5
J:
	if s == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+s<<2&28)+uint32(_consts[60])))
	if int32(uint32(y)>>16) != s {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	Y = q + a6
	Z = y & 65535
	aa = Z << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cF
	c2 = *(*float64)(unsafe.Add(a, uint32(Y+aa+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = c2
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn9876(m, b+752, b+48, b+32, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
u:
	h = base.I32_trunc_sat_f64_u(cS)
	goto v
f:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	Fn9162(m, b+752, b+432, 244464, 3102000)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto x
y:
	j = base.I32_trunc_sat_f64_u(cU)
	goto z
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	Fn9162(m, b+720, b+336, 269432, 3102144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto B
C:
	l = base.I32_trunc_sat_f64_u(cW)
	goto D
h:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	Fn9162(m, b+720, b+256, 245352, 3102216)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto F
c:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = co
	S = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto K
	}
	o = S
L:
	if o == 0 {
		p = S
		goto M
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a0
M:
	if p == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[61])))
	if int32(uint32(x)>>16) != p {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + a1
	U = x & 65535
	V = U << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cZ = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cZ
N:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	W = c + l1
	c0 = *(*float64)(unsafe.Add(a, uint32(W)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c0
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(W)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	Fn10157(m, b+784, b+144, 237056, 3102360)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	Fn9876(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
G:
	if an == 0 {
		goto c
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	aZ = Fn10003(m, b+176)
	a = m.M
	if aZ != 0 {
		goto b
	}
	goto c
K:
	o = base.I32_trunc_sat_f64_u(cY)
	goto L
k:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cs
	Fn9162(m, b+720, b+160, 245448, 3102288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto N
H:
	r = base.I32_trunc_sat_f64_u(c1)
	goto I
i:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	Fn9162(m, b+752, b+64, 245352, 3102432)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, aJ, aK, J, f, g, aL, h, w, aM, K, L, N, aN, aO int32
	var i, aP, O, e, P, j, aQ, k, x, aR, Q, R, S, aS, aT, c int32
	var T, l, aU, n, y, aV, U, V, W, aW, aX, aY, X, o, aZ, p int32
	var z, a0, Y, Z, aa, a1, a2, a3, a4, ab, q, a5, r, A, a6, ac int32
	var ad, ae, a7, af, a8, a9, ba, bb, ag, s, bc, t, B, bd, ah, ai int32
	var aj, be, bf, bg, bh, ak, u, bi, v, C, bj, al, am, an, bk, bl int32
	var bm, bn int32
	var d, ao, bo, bp, bq, br, ap, aq, bs, bt, bu, bv, ar, bw, bx, by int64
	var bz, bA, bB, as, at, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, D int64
	var E, au, av, bM, bN, aw, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var F, G, bY, bZ, b0, b1, b2, b3, ax, ay, b4, b5, b6, b7, b8, b9 int64
	var az, aA, aB, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, aC, aD, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, H, I, aE, aF, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, aG, aH, cT, cU, cV, cW, cX, cY float64
	var cZ, c0, c1 float64
	aI = m.G0
	b = aI - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao == d {
		goto m
	}
	if ao != 7 {
		i = l3
		goto d
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cL) != 0 {
		i = l3
		goto d
	}
m:
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto n
	}
	g = J
o:
	if g == 0 {
		h = J
		goto p
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = aL
p:
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(w)>>16) != h {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	K = f + aM
	L = w & 65535
	N = L << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	cN = *(*float64)(unsafe.Add(a, uint32(K+N+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cN
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	Fn10157(m, b+672, b+512, 262944, 3110352)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bt
	i = b + 672
d:
	bu = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ar != 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aP
s:
	P = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto t
	}
	j = P
u:
	if j == 0 {
		k = P
		goto v
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = aQ
v:
	if k == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[63])))
	if int32(uint32(x)>>16) != k {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	Q = e + aR
	R = x & 65535
	S = R << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	cQ = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cQ
w:
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bD
	Fn9881(m, b+704, b+480, b+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = e
x:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	T = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto y
	}
	l = T
z:
	if l == 0 {
		n = T
		goto A
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aU
A:
	if n == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[64])))
	if int32(uint32(y)>>16) != n {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + aV
	V = y & 65535
	W = V << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	cS = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cS
B:
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	au = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bM
	Fn9870(m, b+576, b+432, b+416, b+400)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aw+-1) {
		goto C
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto b
	}
D:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	X = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto E
	}
	o = X
F:
	if o == 0 {
		p = X
		goto G
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aZ
G:
	if p == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[65])))
	if int32(uint32(z)>>16) != p {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Y = c + a0
	Z = z & 65535
	aa = Z << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	cU = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cU
H:
	F = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	Fn9870(m, b+656, b+352, b+336, b+320)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	Fn10157(m, b+592, b+304, 97528, 3110640)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	a4 = Fn10129(m, b+288, 104024, 11)
	a = m.M
	if a4 == 0 {
		goto I
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	ab = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto J
	}
	q = ab
K:
	if q == 0 {
		r = ab
		goto L
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a5
L:
	if r == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[66])))
	if int32(uint32(A)>>16) != r {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ac = c + a6
	ad = A & 65535
	ae = ad << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	cW = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cW
M:
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	af = c + l1
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(af)+144)))
	cX = *(*float64)(unsafe.Add(a, uint32(af)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	ca = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	Fn10157(m, b+608, b+256, 238384, 3110784)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ci
	Fn9876(m, b+592, b+240, b+224, b+208, b+192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
I:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ba == 0 {
		goto N
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	Fn9166(m, b+592, b+176, 127160, b+160, 3110856, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	ag = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto O
	}
	s = ag
P:
	if s == 0 {
		t = ag
		goto Q
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bc
Q:
	if t == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[67])))
	if int32(uint32(B)>>16) != t {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ah = c + bd
	ai = B & 65535
	aj = ai << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cq
	cZ = *(*float64)(unsafe.Add(a, uint32(ah+aj+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cZ
R:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	Fn9881(m, b+592, b+128, b+112)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cw
	bg = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bg == 0 {
		goto S
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	Fn9166(m, b+640, b+96, 131176, b+80, 3111000, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	ak = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto T
	}
	u = ak
U:
	if u == 0 {
		v = ak
		goto V
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bi
V:
	if v == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[68])))
	if int32(uint32(C)>>16) != v {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	al = c + bj
	am = C & 65535
	an = am << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	c1 = *(*float64)(unsafe.Add(a, uint32(al+an+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = c1
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = I
	aE = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
W:
	m.G0 = b + 2768
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(cM)
	goto o
e:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	Fn9162(m, b+592, b+528, 245536, 3110280)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto q
r:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if ar != 7 {
		goto X
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cO) == 0 {
		e = O
		goto s
	}
X:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	c = O
	goto x
t:
	j = base.I32_trunc_sat_f64_u(cP)
	goto u
f:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	Fn9162(m, b+592, b+496, 269624, 3110424)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto w
y:
	l = base.I32_trunc_sat_f64_u(cR)
	goto z
g:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	Fn9162(m, b+592, b+448, 264544, 3110496)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto B
S:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto W
C:
	if aw == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	aY = Fn10003(m, b+384)
	a = m.M
	if aY != 0 {
		goto D
	}
	goto b
E:
	o = base.I32_trunc_sat_f64_u(cT)
	goto F
h:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	Fn9162(m, b+592, b+368, 269176, 3110568)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
J:
	q = base.I32_trunc_sat_f64_u(cV)
	goto K
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	Fn9162(m, b+592, b+272, 245448, 3110712)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto M
O:
	s = base.I32_trunc_sat_f64_u(cY)
	goto P
j:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	Fn9162(m, b+592, b+144, 269568, 3110928)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto R
T:
	u = base.I32_trunc_sat_f64_u(c0)
	goto U
k:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	Fn9162(m, b+592, b+64, 245008, 3111072)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, aV, aW, F, c, e, aX, f, v, aY, G, H, I, aZ, a0 int32
	var a1, J, g, a2, h, w, a3, K, L, N, a4, a5, O, a6, P, i int32
	var a7, j, x, a8, Q, R, S, a9, ba, bb, T, k, bc, l, y, bd int32
	var U, V, W, be, bf, bg, X, n, bh, o, z, bi, Y, Z, aa, bj int32
	var bk, bl, bm, ab, p, bn, q, A, bo, ac, ad, ae, bp, bq, br, af int32
	var r, bs, s, B, bt, ag, ah, ai, bu, bv, bw, aj, t, bx, u, C int32
	var by, ak, al, am, bz, bA, bB, bC int32
	var d, bD, bE, bF, bG, an, ao, ap, aq, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, D, E, ar, as, at, bP, bQ, bR, bS, bT, bU, bV, au, av, aw int64
	var ax, ay, az, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aA, aB, aC int64
	var aD, b6, b7, aE, b8, b9, ca, cb, cc, cd, aF, aG, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, aH, aI, co, cp, cq, cr, cs, ct, cu, cv int64
	var aJ, aK, aL, aM, cw, cx, cy, cz, cA, cB, aN, aO, aP, aQ, cC, cD int64
	var aR int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, aS, aT, cN, cO, cP, cQ, cR float64
	var cS, cT, cU float64
	aU = m.G0
	b = aU - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+752)) < 131073 {
		goto b
	}
	Fn8678(m, b+752)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto n
	}
	e = F
o:
	if e == 0 {
		f = F
		goto p
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aX
p:
	if f == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[69])))
	if int32(uint32(v)>>16) != f {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + aY
	H = v & 65535
	I = H << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	cF = *(*float64)(unsafe.Add(a, uint32(G+I+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cF
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	Fn10157(m, b+704, b+560, 214544, 3445512)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aq = 4648418502888128512
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	Fn9870(m, b+656, b+544, b+528, b+512)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	J = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto r
	}
	g = J
s:
	if g == 0 {
		h = J
		goto t
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a2
t:
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[70])))
	if int32(uint32(w)>>16) != h {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + a3
	L = w & 65535
	N = L << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	cH = *(*float64)(unsafe.Add(a, uint32(K+N+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cH
u:
	D = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	Fn10157(m, b+656, b+480, 214544, 3445656)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	O = c + l1
	at = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1120)))
	cI = *(*float64)(unsafe.Add(a, uint32(O)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	Fn9870(m, b+656, b+464, b+448, b+432)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	P = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto v
	}
	i = P
w:
	if i == 0 {
		j = P
		goto x
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a7
x:
	if j == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[71])))
	if int32(uint32(x)>>16) != j {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + a8
	R = x & 65535
	S = R << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	cK = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cK
y:
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	Fn10157(m, b+656, b+400, 214544, 3445800)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	Fn9870(m, b+656, b+384, b+368, b+352)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	T = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto z
	}
	k = T
A:
	if k == 0 {
		l = T
		goto B
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bc
B:
	if l == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[72])))
	if int32(uint32(y)>>16) != l {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + bd
	V = y & 65535
	W = V << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	cM = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cM
C:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	Fn9870(m, b+608, b+320, b+304, b+288)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aE+-1) {
		goto D
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
E:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if bl == 0 {
		goto F
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	Fn9166(m, b+672, b+208, 3152, b+192, 3446016, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto G
	}
	p = ab
H:
	if p == 0 {
		q = ab
		goto I
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bn
I:
	if q == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[73])))
	if int32(uint32(A)>>16) != q {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + bo
	ad = A & 65535
	ae = ad << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cQ = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cQ
J:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn10157(m, b+720, b+160, 214584, 3446160)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
	Fn9881(m, b+656, b+144, b+128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	af = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto K
	}
	r = af
L:
	if r == 0 {
		s = af
		goto M
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bs
M:
	if s == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[74])))
	if int32(uint32(B)>>16) != s {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + bt
	ah = B & 65535
	ai = ah << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ct
	cS = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cS
N:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn10157(m, b+656, b+96, 214584, 3446304)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	Fn9881(m, b+656, b+80, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aj = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cy == 7 {
		goto O
	}
	t = aj
P:
	if t == 0 {
		u = aj
		goto Q
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bx
Q:
	if u == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[75])))
	if int32(uint32(C)>>16) != u {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ak = c + by
	al = C & 65535
	am = al << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cz
	cU = *(*float64)(unsafe.Add(a, uint32(ak+am+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cU
l:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn10157(m, b+656, b+32, 214584, 3446448)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	cC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn9881(m, b+656, b+16, b)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		aR = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
		*(*int64)(unsafe.Add(a, uint32(l0))) = aR
		m.G0 = b + 2800
		return
	}
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(cE)
	goto o
c:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	Fn9162(m, b+656, b+576, 268120, 3445440)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(cG)
	goto s
d:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	Fn9162(m, b+656, b+496, 268152, 3445584)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(cJ)
	goto w
e:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	Fn9162(m, b+656, b+416, 268136, 3445728)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(cL)
	goto A
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	Fn9162(m, b+656, b+336, 264544, 3445872)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto C
g:
	X = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto R
	}
	n = X
S:
	if n == 0 {
		o = X
		goto T
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bh
T:
	if o == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[76])))
	if int32(uint32(z)>>16) != o {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + bi
	Z = z & 65535
	aa = Z << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	cO = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cO
U:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cf
	Fn9881(m, b+688, b+240, b+224)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto E
D:
	if aE == 0 {
		goto h
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	bg = Fn10003(m, b+272)
	a = m.M
	if bg == 0 {
		goto h
	}
	goto g
R:
	n = base.I32_trunc_sat_f64_u(cN)
	goto S
m:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	Fn9162(m, b+656, b+256, 269568, 3445944)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto U
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	p = base.I32_trunc_sat_f64_u(cP)
	goto H
i:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	Fn9162(m, b+656, b+176, 268152, 3446088)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto J
K:
	r = base.I32_trunc_sat_f64_u(cR)
	goto L
j:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	Fn9162(m, b+656, b+112, 268136, 3446232)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto N
O:
	t = base.I32_trunc_sat_f64_u(cT)
	goto P
k:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	Fn9162(m, b+656, b+48, 268120, 3446376)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, av, z, A, aw, ax, ay, e, B, f, h, az, d, C int32
	var aA, aB, aC, aD, aE, aF, aG, D, E, F, G, aH, H, I, J, aI int32
	var aJ, aK, aL, aM, aN, aO, i, aP, K, aQ, j, aR, L, k, l, N int32
	var aS, aT, aU, aV, n, o, O, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6 int32
	var c, r, a7, a8, a9, s, P, ba, bb, bc, bd, be, Q, bf, bg, bh int64
	var bi, bj, bk, bl, bm, R, S, T, U, bn, t, V, W, bo, bp, X int64
	var bq, br, Y, Z, p, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, aa int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ab, ac int64
	var ad, ae, q, bQ, bR, bS, bT, bU, bV, bW, u, bX, bY, af, bZ, b0 int64
	var b1, b2, b3, ag, ah, ai, aj, ak, al, b4, b5, b6, b7, b8, b9, am int64
	var ca, cb, cc, cd, ce, cf, an, ao, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, ap, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, v, cE, cF, aq, ar, g, w, cG, cH, cI, x, y, cJ, as float64
	at = m.G0
	b = at - 3072
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+992)) < 131073 {
		goto d
	}
	Fn8678(m, b+992)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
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
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if r == c {
		goto e
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = base.I32_trunc_sat_f64_u(cC)
	if r != 7 {
		goto p
	}
	if z == 0 {
		goto e
	}
p:
	if base.I32_wrap_i64(r) != 72 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(A+z)))
	e = A
	v = base.F64_convert_i32_u(aw)
	s = 1
r:
	B = e + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(B)+304)))
	cE = *(*float64)(unsafe.Add(a, uint32(B)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	ba = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ba
	f = b + 816
	h = b + 680
	az = m.G0
	d = az - 48
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C == 6 {
		goto s
	}
	if C != 33 {
		goto t
	}
	bb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	Fn8721(m, d+32, d+16)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	Fn8779(m, f, d)
	a = m.M
f:
	m.G0 = d + 48
	Q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(Q+-1) {
		goto u
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	Fn9872(m, b+3056, b+696)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	e = ay
	v = cD
	s = a9
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*float64)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(cF))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[77]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(aC)>>4) & 1)
	goto f
t:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+944, 4)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	Fn10157(m, b+928, b+648, 376, 3746760)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	Fn9306(m, b+3056, b+632, b+616)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto b
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto v
	}
	T = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(T) {
		goto w
	}
	U = T
x:
	t = U
i:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	bo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	Fn9895(m, b+976, b+600, b+584, b+568, 1, b+808)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = 0
	E = Fn10106(m, D, 2)
	a = m.M
	F = e + E
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(E)
	G = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
j:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = X
	bq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	Y = 4687712299685773312
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	Fn9879(m, b+896, b+552, b+536)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = 0
	I = Fn10106(m, H, 2)
	a = m.M
	J = e + I
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(I)
	p = Z
	w = float64(0)
k:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	Fn10157(m, b+960, b+520, 125312, 3746904)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bu != 1 {
		goto l
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bv != 1 {
		goto l
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_lt(cG, cH) != 0 {
		goto m
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aT == 0 {
		goto z
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ah
	ai = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	Fn9303(m, b+3056, b+472, b+456, -378767545)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	Fn9870(m, b+3056, b+440, b+424, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cf != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_add(cJ, float64(1))
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aY == 0 {
		goto D
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	Fn9166(m, b+3056, b+312, 125312, b+296, 3746976, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	Fn10157(m, b+3056, b+280, 125312, 3746832)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = v
	if ap != 1 {
		goto n
	}
	if s != 1 {
		goto n
	}
	if base.F64_le(as, v) != 0 {
		goto j
	}
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto F
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	Fn10004(m, l0, b+232, b+216)
	a = m.M
G:
	m.G0 = b + 3072
	return
u:
	if Q == 0 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	aD = Fn10003(m, b+664)
	a = m.M
	if aD == 0 {
		goto h
	}
	goto g
b:
	t = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
H:
	bn = Fn9997(m, g)
	a = m.M
	t = bn
	goto i
w:
	U = 9221120237041090560
	goto x
D:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	Fn7828(m, b+944, l1, b+200)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if p&4294967167 != 67 {
		goto I
	}
	if aa&4294967167 != 67 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	Fn10122(m, b+3056, b+152, b+136)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bH
o:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bP
	aN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aN == 0 {
		goto J
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ac
	ad = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn9303(m, b+848, b+120, b+104, -378767545)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if q&-129 != 67 {
		goto K
	}
	i = -32
L:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	if aP != base.I32_trunc_sat_f64_u(x) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = 0
M:
	K = i + 4
	if K != 0 {
		i = K
		goto L
	}
K:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn9870(m, b+3056, b+88, b+72, b+56)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bW
	p = q
	w = x
	goto k
l:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	aJ = Fn10149(m, b+504, b+488)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto y
	}
	goto m
c:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	Fn9559(m, b+3056, b+184, b+168)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bN
	goto o
I:
	if p != 1 {
		goto c
	}
	if aa != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	cI = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_add(w, cI)
	goto o
J:
	y = *(*float64)(unsafe.Add(a, uint32(b)+864))
	u = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if u&-129 != 67 {
		goto N
	}
	j = -32
O:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	if aR != base.I32_trunc_sat_f64_u(y) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = 0
P:
	L = j + 4
	if L != 0 {
		j = L
		goto O
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = y
	k = Fn10049(m, G, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	bX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	Fn10109(m, k, N, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(k)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn9301(m, b+3056, b+24, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b3
	p = u
	w = y
	goto k
z:
	n = Fn10049(m, G, 72)
	a = m.M
	o = e + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	O = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	Fn10109(m, n, O, b+392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(n)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	ca = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	Fn9301(m, b+3056, b+376, b+360)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto A
B:
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ao
	cg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn9558(m, b+3056, b+344, b+328)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cj
	goto C
n:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	a1 = Fn10149(m, b+264, b+248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 1 {
		goto j
	}
	goto E
F:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	goto G
}
func Fn9148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, aL, b, f, U, c, z, aM, aN, V, aO, A, aP, aQ, W, X int32
	var Y, B, d, Z, aa, aR, aS, aT, ab, aU, E, ac, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, ad, a3, a4, a5, a6, a7, a8, a9, ae, af, ag, t int32
	var g, ah, F, ba, bb, bc, bd, be, bf, bg, bh, bi, ai, bj, G, bk int32
	var bl, bm, aj, bn, bo, bp, bq, ak, al, H, br int32
	var l, h, bs, x, u, am, n, bt, C, bu, bv, bw, bx, o, by, D int64
	var bz, bA, an, bB, bC, ao, bD, bE, ap, p, aq, bF, bG, I, J, bH int64
	var ar, bI, bJ, as, q, at, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, K, r, b1, i, b2, b3, b4, b5, au int64
	var s, av, L, b6, b7, aw, ax, b8, b9, ca, ay, cb, cc, az, cd, ce int64
	var aA, cf, cg, aB, ch, ci, cj, ck, cl, cm, cn, co int64
	var N, cp, cq, v, cr, e, cs, O, P, aC, ct, Q, R, aD, cu, cv float64
	var w, S, aE, aF, y, aG, aH, j, cw, cx, T, cy, k, aI, cz, cA float64
	var cB, cC, aJ float64
	aK = 0
	l = 0
	N = float64(0)
	aL = m.G0
	b = aL - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(cp)
	c = f + U
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == aK {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aN)))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	x = 1
	A = z
	v = base.F64_reinterpret_i64(h)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = v
	if uint32(A) < 7 {
		e = N
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aP) < 7 {
		e = N
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int64)(unsafe.Add(a, uint32(f+aQ)+48))
	if u == 0 {
		e = N
		goto c
	}
	if 18444492273895866367 < uint64(u) {
		goto z
	}
	e = base.F64_reinterpret_i64(u)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	B = base.I32_trunc_sat_f64_s(e)
A:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	d = base.I32_wrap_i64(x)
	Z = d + -80
	if uint32(Z) < 12 {
		goto d
	}
	if 66 < d {
		goto B
	}
	aa = d + -11
	if 27 < uint32(aa) {
		goto o
	}
	if int32(1)<<(uint(aa)%32)&134217731 != 0 {
		goto d
	}
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a0) < 3 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a1) < 3 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+a2)+16))
	if o == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto C
	}
	R = base.F64_reinterpret_i64(o)
D:
	aD = float64(0)
	if base.F64_gt(R, aD)|base.F64_lt(R, aD) != 1 {
		goto b
	}
e:
	T = float64(0)
	K = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bg) < 3 {
		i = K
		k = T
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bh) < 3 {
		i = K
		k = T
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(f+bi)+16))
	if r == 0 {
		i = K
		k = T
		goto f
	}
	if 18444492273895866367 < uint64(r) {
		goto E
	}
	i = 1
	k = base.F64_reinterpret_i64(r)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	if 1 < uint64(i+-1) {
		goto F
	}
	aI = float64(0)
	G = base.F64_gt(k, aI) | base.F64_lt(k, aI) ^ 1
p:
	if base.B2i32(d != 12)&base.B2i32(B != 0)&G != 1 {
		goto G
	}
	if d != 11 {
		goto H
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
I:
	if B != 1 {
		goto J
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
q:
	m.G0 = b + 464
	return
k:
	x = l
	A = z
	v = float64(0)
	goto l
y:
	if h&4398046511104 != 0 {
		V = b + 448
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		aO = *(*int32)(unsafe.Add(a, uint32(c)))
		bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
		cq = *(*float64)(unsafe.Add(a, uint32(b)+448))
		x = bs
		A = aO
		v = cq
		goto l
	}
	x = int64(uint64(h)>>43) & 255
	A = z
	v = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
z:
	if u&4398046511104 != 0 {
		W = b + 448
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		cr = *(*float64)(unsafe.Add(a, uint32(b)+448))
		e = cr
		goto c
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto c
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto K
	}
	X = 2147483647
L:
	if base.F64_ne(e, e) != 0 {
		goto M
	}
	Y = X
N:
	B = Y
	goto A
K:
	X = -2147483648
	goto L
M:
	Y = 0
	goto N
d:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aR) < 3 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aS) < 3 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+aT)+16))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto O
	}
	P = base.F64_reinterpret_i64(n)
P:
	aC = float64(0)
	E = base.F64_gt(P, aC) | base.F64_lt(P, aC) ^ 1
r:
	if 11 < uint32(Z) {
		goto s
	}
	if E == 0 {
		goto s
	}
	ac = f + base.I32_trunc_sat_f64_u(v)
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aV-aW+f+-4)))
	if aX <= -1 {
		goto Q
	}
s:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	Fn9207(m, b+384, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
B:
	if d == 67 {
		goto d
	}
	if d == 195 {
		goto d
	}
	if d != 72 {
		goto o
	}
	goto d
R:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	aU = Fn10003(m, b+112)
	a = m.M
	E = base.B2i32(aU == 0)
	goto r
h:
	E = 1
	goto r
S:
	if base.B2i32(C == 0) == 0 {
		goto R
	}
	goto h
O:
	if n&4398046511104 == 0 {
		goto T
	}
	ab = b + 448
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+448))
	O = cs
	C = bt
U:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	if 1 < uint64(C+-1) {
		goto S
	}
	P = O
	goto P
T:
	O = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	C = int64(uint64(n)>>43) & 255
	goto U
Q:
	Fn10017(m, 42, 5368)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	ao = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn9290(m, b+368, b+288, b+272)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if a5 != 1 {
		goto V
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+368))
	w = cu
W:
	S = float64(0)
	if base.F64_gt(w, S)|base.F64_lt(w, S) != 1 {
		y = S
		goto m
	}
	if base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto X
	}
	y = w
m:
	aG = float64(9.007199254740991e+15)
	if base.F64_gt(y, aG) != 0 {
		goto Y
	}
	aH = y
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a7) < 2 {
		goto aa
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(a8) {
		goto ab
	}
aa:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
i:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	j = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ge(j, aH) == 0 {
		goto ac
	}
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	Fn10112(m, U, 2, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	goto e
ad:
	if D == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	a3 = Fn10003(m, b+304)
	a = m.M
	if a3 != 0 {
		goto e
	}
	goto b
C:
	if o&4398046511104 == 0 {
		goto ae
	}
	ad = b + 448
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	by = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Q = ct
	D = by
af:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	if 1 < uint64(D+-1) {
		goto ad
	}
	R = Q
	goto D
ae:
	Q = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	D = int64(uint64(o)>>43) & 255
	goto af
V:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	Fn9062(m, b+448, b+256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+448))
	w = cv
	goto W
X:
	aE = float64(0)
	aF = base.F64_trunc(w)
	if base.F64_eq(aF, aE) != 0 {
		y = aE
		goto m
	}
	y = aF
	goto m
Y:
	aH = aG
	goto Z
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f+a9)+8))
	if p == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
		goto i
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
		goto i
	}
	if p&4398046511104 != 0 {
		ae = b + 448
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_add(j, float64(1))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	cw = *(*float64)(unsafe.Add(a, uint32(b)+368))
	af = 1
	Fn10112(m, base.I32_trunc_sat_f64_u(cw), af, b+224)
	a = m.M
	if B == af {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	if d == 67 {
		goto t
	}
	if d == 195 {
		goto t
	}
	if d != 72 {
		goto ag
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto u
	}
	t = base.I32_trunc_sat_f64_u(j)
ah:
	if 2147483646 < uint32(t) {
		goto v
	}
	if base.F64_ne(j, base.F64_convert_i32_u(t)) != 0 {
		goto v
	}
	g = b + 448
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	F = ah + base.I32_trunc_sat_f64_u(v)
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ba) <= uint32(t) {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(t) < uint32(bb) {
		goto aj
	}
ai:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
g:
	cx = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = cx
w:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	goto e
ag:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	Fn9290(m, b+448, b+144, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bY
	goto w
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	Fn9060(m, b+352, b+208, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto w
u:
	if base.F64_gt(j, float64(0)) != 0 {
		goto ak
	}
	ag = 0
al:
	t = ag
	goto ah
ak:
	ag = -1
	goto al
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	Fn9290(m, b+448, b+176, b+160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto g
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ah+bc+t<<3)))
	if q == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
		*(*int64)(unsafe.Add(a, uint32(g))) = at
		goto g
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = q
		goto g
	}
	if q&4398046511104 != 0 {
		Fn9998(m, g, q)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
E:
	if r&4398046511104 != 0 {
		ai = b + 448
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
		cy = *(*float64)(unsafe.Add(a, uint32(b)+448))
		i = b1
		k = cy
		goto f
	}
	i = int64(uint64(r)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto f
F:
	if base.B2i32(i == 0) != 0 {
		G = 1
		goto p
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	bj = Fn10003(m, b+80)
	a = m.M
	G = base.B2i32(bj == 0)
	goto p
x:
	Fn10017(m, 42, 6552)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	goto q
H:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bk) < 2 {
		goto am
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(bl) {
		goto an
	}
am:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
j:
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	if base.I32_wrap_i64(L) != 4 {
		goto ao
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	ax = aw & 4294967295
	if ax == 4 {
		ay = ax
		goto ap
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	Fn9067(m, b+416, b+48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	ay = ca
ap:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	Fn9067(m, b+448, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	cd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	if base.I32_wrap_i64(az) != 4 {
		goto x
	}
	if ay != 4 {
		goto x
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+416))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Fn9010(m, b+448, 1, cz, cA)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+456))
	aJ = cB
	aB = ce
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aJ
	goto I
an:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+bm)+8))
	if s == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
		goto j
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
		goto j
	}
	if s&4398046511104 != 0 {
		aj = b + 448
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
ao:
	aA = 1
	if L == aA {
		ak = b + 352
		goto ar
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	Fn9067(m, b+448, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ak = b + 448
ar:
	cC = *(*float64)(unsafe.Add(a, uint32(ak)))
	aJ = base.F64_add(cC, float64(-1))
	aB = aA
	goto aq
J:
	al = 0
	H = Fn10106(m, al, 2)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	Fn10112(m, H, al, b+16)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	Fn10112(m, H, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
	goto q
}
func Fn9180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, bJ, bK, bL, bM, bN, ay, h, bO, bP, bQ, bR, ad, k, az, bS int64
	var bT, bU, aA, bV, bW, bX, bY, v, aB, ae, aC, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, aD, cb, cc, cd, ce, cf int64
	var cg, b, c, ch, e, d, ci, J, K, aE, aF, aG, C, af, aH, aI int32
	var ag, l, cj, ck, aJ, aK, aL, aM, i, cl, cm, cn, aN, aO, aP, aQ int32
	var L, aR, aS, ah, aT, aU, D, co, cp, N, O, aV, aW, aX, E, ai int32
	var aY, aZ, aj, ak, al, P, cq, a0, a1, F, n, j, a2, w, cr, cs int32
	var ct, cu, a3, cv, a4, Q, a5, cw, R, S, am, a6, a7, a8, a9, an int32
	var cx, cy, cz, ao, cA, cB, cC, G, ba, cD, T, bb, cE, U, ap, bc int32
	var bd, be, bf, V, cF, bg, bh, cG, bi, cH, bj, bk, H, W, bl, bm int32
	var bn, bo, bp, bq, cI, cJ, br, aq, ar, cK, bs, bt, cL, cM int32
	var cN, x, cO, cP, y, as, bu, bv, X, Y, bw, o, bx, by, p, cQ float64
	var cR, z, at, bz, bA, Z, aa, bB, q, bC, bD, r, s, t, A, bE float64
	var au, av, cS, B, bF, bG, ab, f, aw, cT, cU, u, ac, g, bH, ax float64
	var bI, cV float64
	I = 0
	cg = m.G0
	b = cg - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(bJ)
	if uint32(c+-92) <= 4294967283 {
		goto L
	}
	ch = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = e + base.I32_trunc_sat_f64_u(cN)
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e+(ci-J)+-4)))
	if K < ch {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < aE {
		l = aE
		goto i
	}
	if 83 <= uint32(c) {
		goto M
	}
	C = 1
j:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < af {
		goto N
	}
	if K < J {
		goto h
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(K-J), base.F64_convert_i32_u(C)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ag = base.I32_trunc_sat_f64_s(x)
O:
	if -1 < ag {
		l = ag
		goto i
	}
h:
	Fn10017(m, 42, 52488)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 52488)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 416
	return
P:
	if 83 <= uint32(c) {
		goto Q
	}
	H = 1
k:
	W = H * P
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = 4
	bn = H*i + bl + bm
	cV = *(*float64)(unsafe.Add(a, uint32(l0)))
	bo = e + base.I32_trunc_sat_f64_u(cV)
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = bp + bm
	cI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp-cI != bl-cJ {
		goto R
	}
	if W < 1 {
		goto b
	}
	br = W
	aq = e + bn
	ar = e + bq
S:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cK)
	bs = 1
	bt = br + -1
	if bt != 0 {
		br = bt
		aq = aq + bs
		ar = ar + bs
		goto S
	}
	goto b
L:
	Fn10017(m, 42, 52456)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cj != 1 {
		goto T
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = cO
U:
	as = float64(0)
	if base.F64_gt(y, as)|base.F64_lt(y, as) != 1 {
		Y = as
		goto s
	}
	if base.F64_eq(base.F64_abs(y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		X = y
		goto V
	}
	bu = float64(0)
	bv = base.F64_trunc(y)
	if base.F64_eq(bv, bu) != 0 {
		Y = bu
		goto s
	}
	X = bv
V:
	if base.F64_lt(X, float64(0)) != 0 {
		goto W
	}
	Y = X
s:
	bw = base.F64_convert_i32_u(l)
	if base.F64_gt(Y, bw) != 0 {
		goto X
	}
	o = Y
Y:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_s(o)
l:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl != 0 {
		goto Z
	}
	s = base.F64_convert_i32_u(l)
aa:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ah = base.I32_trunc_sat_f64_s(s)
ab:
	if i < ah {
		goto ac
	}
	t = float64(0)
ad:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto v
	}
	D = base.I32_trunc_sat_f64_s(t)
ae:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(D)
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn9098(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if D < 1 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e+(cp-N)+-4)))
	if O < 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < aV {
		ak = aV
		goto m
	}
	if 83 <= uint32(c) {
		goto af
	}
	E = 1
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < ai {
		goto ag
	}
	if O < N {
		goto d
	}
	A = base.F64_floor(base.F64_div(base.F64_convert_i32_s(O-N), base.F64_convert_i32_u(E)))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aj = base.I32_trunc_sat_f64_s(A)
ah:
	if -1 < aj {
		ak = aj
		goto m
	}
	goto d
M:
	if !(85 <= uint32(c)) {
		C = 2
		goto j
	}
	if !(87 <= uint32(c)) {
		C = 4
		goto j
	}
	if c == 90 {
		goto ai
	}
	aF = 8
aj:
	if c == 89 {
		goto ak
	}
	aG = aF
al:
	C = aG
	goto j
ai:
	aF = 4
	goto aj
ak:
	aG = 2
	goto al
N:
	if K < af*C+J {
		goto h
	}
	l = af
	goto i
r:
	if base.F64_lt(x, float64(0)) != 0 {
		goto am
	}
	aH = 2147483647
an:
	if base.F64_ne(x, x) != 0 {
		goto ao
	}
	aI = aH
ap:
	ag = aI
	goto O
am:
	aH = -2147483648
	goto an
ao:
	aI = 0
	goto ap
T:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	Fn9062(m, b+400, b+256)
	a = m.M
	ck = m.ExcPending
	if ck == 0 {
		cP = *(*float64)(unsafe.Add(a, uint32(b)+400))
		y = cP
		goto U
	}
a:
	return
t:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aq
	}
	aL = 2147483647
ar:
	if base.F64_ne(o, o) != 0 {
		goto as
	}
	aM = aL
at:
	i = aM
	goto l
W:
	bx = float64(0)
	by = base.F64_add(X, base.F64_convert_i32_u(l))
	if base.F64_lt(by, bx) != 0 {
		goto au
	}
	p = by
av:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto x
	}
	i = base.I32_trunc_sat_f64_s(p)
	goto l
X:
	o = bw
	goto Y
x:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aw
	}
	aJ = 2147483647
ax:
	if base.F64_ne(p, p) != 0 {
		goto ay
	}
	aK = aJ
az:
	i = aK
	goto l
au:
	p = bx
	goto av
aw:
	aJ = -2147483648
	goto ax
ay:
	aK = 0
	goto az
aq:
	aL = -2147483648
	goto ar
as:
	aM = 0
	goto at
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm != 1 {
		goto aA
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = cQ
aB:
	at = float64(0)
	if base.F64_gt(z, at)|base.F64_lt(z, at) != 1 {
		aa = at
		goto y
	}
	if base.F64_eq(base.F64_abs(z), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		Z = z
		goto aC
	}
	bz = float64(0)
	bA = base.F64_trunc(z)
	if base.F64_eq(bA, bz) != 0 {
		aa = bz
		goto y
	}
	Z = bA
aC:
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aD
	}
	aa = Z
y:
	bB = base.F64_convert_i32_u(l)
	if base.F64_gt(aa, bB) != 0 {
		goto aE
	}
	q = aa
aF:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto z
	}
	L = base.I32_trunc_sat_f64_s(q)
o:
	s = base.F64_convert_i32_s(L)
	goto aa
aA:
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	Fn9062(m, b+400, b+240)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+400))
	z = cR
	goto aB
z:
	if base.F64_lt(q, float64(0)) != 0 {
		goto aG
	}
	aP = 2147483647
aH:
	if base.F64_ne(q, q) != 0 {
		goto aI
	}
	aQ = aP
aJ:
	L = aQ
	goto o
aD:
	bC = float64(0)
	bD = base.F64_add(Z, base.F64_convert_i32_u(l))
	if base.F64_lt(bD, bC) != 0 {
		goto aK
	}
	r = bD
aL:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto A
	}
	L = base.I32_trunc_sat_f64_s(r)
	goto o
aE:
	q = bB
	goto aF
A:
	if base.F64_lt(r, float64(0)) != 0 {
		goto aM
	}
	aN = 2147483647
aN:
	if base.F64_ne(r, r) != 0 {
		goto aO
	}
	aO = aN
aP:
	L = aO
	goto o
aK:
	r = bC
	goto aL
aM:
	aN = -2147483648
	goto aN
aO:
	aO = 0
	goto aP
aG:
	aP = -2147483648
	goto aH
aI:
	aQ = 0
	goto aJ
u:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aQ
	}
	aR = 2147483647
aR:
	if base.F64_ne(s, s) != 0 {
		goto aS
	}
	aS = aR
aT:
	ah = aS
	goto ab
aQ:
	aR = -2147483648
	goto aR
aS:
	aS = 0
	goto aT
v:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aU
	}
	aT = 2147483647
aV:
	if base.F64_ne(t, t) != 0 {
		goto aW
	}
	aU = aT
aX:
	D = aU
	goto ae
ac:
	t = base.F64_convert_i32_s(ah - i)
	goto ad
aU:
	aT = -2147483648
	goto aV
aW:
	aU = 0
	goto aX
m:
	al = ak - i
	if al < 1 {
		goto b
	}
	if D < al {
		goto aY
	}
	P = al
aZ:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cq == c {
		goto P
	}
	a0 = 1
	if a0 < P {
		goto a0
	}
	a1 = a0
a1:
	F = c & 255
	n = 0
a2:
	j = i + n
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 80 < F {
		goto a3
	}
	if F == 67 {
		goto B
	}
	if base.B2i32(F == 72) == 0 {
		goto C
	}
	au = base.F64_convert_i32_s(j)
	if -1 < j {
		w = j
		goto a4
	}
	if base.F64_gt(au, float64(0)) != 0 {
		goto a5
	}
	a2 = 0
a6:
	w = a2
a4:
	if 2147483646 < uint32(w) {
		goto D
	}
	if base.F64_ne(au, base.F64_convert_i32_u(w)) != 0 {
		goto D
	}
	av = float64(0)
	ad = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cr) <= uint32(w) {
		B = av
		v = ad
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cs) <= uint32(w) {
		B = av
		v = ad
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+ct+w<<3)))
	if k == 0 {
		B = av
		v = ad
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto a7
	}
	B = base.F64_reinterpret_i64(k)
	v = 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
p:
	ao = base.I32_wrap_i64(bR)
	if ao == 72 {
		goto a8
	}
	if ao == 81 {
		goto a9
	}
	if ao != 0 {
		goto ba
	}
	Fn10017(m, 42, 68496)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if !(85 <= uint32(c)) {
		E = 2
		goto n
	}
	if !(87 <= uint32(c)) {
		E = 4
		goto n
	}
	if c == 90 {
		goto bb
	}
	aW = 8
bc:
	if c == 89 {
		goto bd
	}
	aX = aW
be:
	E = aX
	goto n
bb:
	aW = 4
	goto bc
bd:
	aX = 2
	goto be
ag:
	if O < ai*E+N {
		goto d
	}
	ak = ai
	goto m
w:
	if base.F64_lt(A, float64(0)) != 0 {
		goto bf
	}
	aY = 2147483647
bg:
	if base.F64_ne(A, A) != 0 {
		goto bh
	}
	aZ = aY
bi:
	aj = aZ
	goto ah
bf:
	aY = -2147483648
	goto bg
bh:
	aZ = 0
	goto bi
aY:
	P = D
	goto aZ
a0:
	a1 = P
	goto a1
C:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(j)
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	Fn9290(m, b+400, b+96, b+80)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	goto p
bj:
	bF = base.F64_convert_i32_s(j)
	if -1 < j {
		Q = j
		goto bk
	}
	if base.F64_gt(bF, float64(0)) != 0 {
		goto bl
	}
	a4 = 0
bm:
	Q = a4
bk:
	bG = float64(0)
	aB = 0
	if base.F64_ne(bF, base.F64_convert_i32_u(Q)) != 0 {
		ae = aB
		aw = bG
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5 != -1 {
		an = a5
		goto F
	}
	ab = float64(0)
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e+(cw-R)+-4)))
	if S < 0 {
		f = ab
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < am {
		goto bn
	}
	if S < R {
		f = ab
		goto e
	}
	a6 = S - R
	if 0 <= a6 {
		a7 = a6
		goto G
	}
	f = ab
e:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto H
	}
	an = base.I32_trunc_sat_f64_s(f)
F:
	if uint32(an) <= uint32(Q) {
		ae = aB
		aw = bG
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e+cx+Q)+4)))
	ae = 1
	aw = base.F64_convert_i32_u(cy)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aw
	goto p
I:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	cS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = cS
	v = bY
	goto c
D:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	Fn9290(m, b+400, b+128, b+112)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto I
a7:
	if k&4398046511104 == 0 {
		goto bo
	}
	a3 = b + 400
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	goto I
B:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(j)
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn9060(m, b+384, b+160, b+144)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto p
a3:
	if F == 81 {
		goto bj
	}
	if base.B2i32(F == 195) == 0 {
		goto C
	}
	goto B
a5:
	a2 = -1
	goto a6
bo:
	B = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	v = int64(uint64(k)>>43) & 255
	goto c
bl:
	a4 = -1
	goto bm
G:
	f = base.F64_convert_i32_u(a7)
	goto e
bn:
	if S < am+R {
		f = ab
		goto e
	}
	a7 = am
	goto G
H:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bp
	}
	a8 = 2147483647
bq:
	if base.F64_ne(f, f) != 0 {
		goto br
	}
	a9 = a8
bs:
	an = a9
	goto F
bp:
	a8 = -2147483648
	goto bq
br:
	a9 = 0
	goto bs
f:
	bi = n + 1
	if a1 != bi {
		n = bi
		goto a2
	}
	goto b
ba:
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	ce = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	Fn9292(m, b+400, b+32, b+16, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto f
a9:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if b6 != 1 {
		goto bt
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	u = cT
bu:
	G = e + base.I32_trunc_sat_f64_u(bE)
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba != -1 {
		V = ba
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bb = cD - T + e
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cE&2147483647 == 2147483646 {
		V = 0
		goto q
	}
	ac = float64(0)
	U = *(*int32)(unsafe.Add(a, uint32(bb+-4)))
	if U < 0 {
		g = ac
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ap {
		goto bv
	}
	if U < T {
		g = ac
		goto g
	}
	bc = U - T
	if 0 <= bc {
		bd = bc
		goto J
	}
	g = ac
g:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto K
	}
	V = base.I32_trunc_sat_f64_s(g)
q:
	if uint32(V) <= uint32(n) {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bx:
	*(*uint8)(unsafe.Add(a, uint32(e+4+(n+cF)))) = uint8(bh)
	goto f
a8:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	Fn10112(m, base.I32_trunc_sat_f64_u(bE), n, b+48)
	a = m.M
	goto f
bt:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cB != 1 {
		goto by
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
bz:
	cU = *(*float64)(unsafe.Add(a, uint32(b)+400))
	u = cU
	goto bu
by:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	Fn9062(m, b+400, b+64)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto bz
J:
	g = base.F64_convert_i32_u(bd)
	goto g
bv:
	if U < ap+T {
		g = ac
		goto g
	}
	bd = ap
	goto J
K:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bA
	}
	be = 2147483647
bB:
	if base.F64_ne(g, g) != 0 {
		goto bC
	}
	bf = be
bD:
	V = bf
	goto q
bA:
	be = -2147483648
	goto bB
bC:
	bf = 0
	goto bD
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bg = 0
		goto bE
	}
	bH = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bH)), u)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bF
	}
	bI = ax
bG:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
bE:
	bh = bg
	goto bx
bF:
	bI = base.F64_add(ax, bH)
	goto bG
Q:
	if !(85 <= uint32(c)) {
		H = 2
		goto k
	}
	if !(87 <= uint32(c)) {
		H = 4
		goto k
	}
	if c == 90 {
		goto bH
	}
	bj = 8
bI:
	if c == 89 {
		goto bJ
	}
	bk = bj
bK:
	H = bk
	goto k
bH:
	bj = 4
	goto bI
bJ:
	bk = 2
	goto bK
R:
	if W == 0 {
		goto b
	}
	base.MemoryCopy(m, e+bq, e+bn, W)
	goto b
}
func Fn9216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c9, b, da, db, H, ad, aW, o, I, ae, aX, aY, aZ, a0, x, af int32
	var a1, ag, a2, a3, a4, a5, J, ah, y, a6, a7, a8, ai, aj, a9, ba int32
	var bb, bc, bd, ak, be, K, bf, dc, bg, al, L, dd, bh, am, bi, bj int32
	var z, bk, bl, f, c, d, e, N, de, an, A, bm, bn, bo, bp, O int32
	var bq, df, dg, br, bs, B, ao, dh, bt, di, bu, bv, dj, bw, P, dk int32
	var ap, aq, Q, bx, by, dl, R, ar, S, dm, bz, C, bA, bB, dn, bC int32
	var bD, do, bE, as, dp, dq, bF, at, bG, bH, D, bI, dr, ds, au, av int32
	var aw, dt, bJ, du, p, dv, bK, dw, dx, dy, T, ax, dz, dA, bL, bM int32
	var bN, bO, bP, q, dB, ay, az, dC, bQ, r, aA, bR, bS, U, V, aB int32
	var dD, bT, W, aC, s, dE, dF, dG, dH, dI, E, bU, X, aD, dJ, bV int32
	var bW, bX, bY, dK, aE, bZ, b0, b1, b2, b3, b4, b5, dL, b6, b7, b8 int32
	var aF, dM, Y, b9, dN, ca, cb, dO, cc, cd, aG, ce, dP, dQ, aH, dR int32
	var dS, dT, dU, dV, dW, Z, dX, dY, t, cf, dZ, h, cg, ch, d0, ci int32
	var cj, aI, d1, d2, d3, ck, aJ, d4, d5, F, aa, j, aK, cl, d6, d7 int32
	var d8, d9, ea, eb, cm, ec, aL, cn, aM, ab, ac, ed, co, ee, cp, ef int32
	var eg, cq, eh, cr, cs, ei, ct, cu, ej, ek, el, cv, em, en, eo, ep int32
	var eq, k, aN, cw, cx, aO, cy, cz, aP, er, l, u, es, et, eu, cA int32
	var ev, cB, cC, cD, cE, ew, ex, cF, ey, ez, eA, cG, cH, cI, cJ, cK int32
	var eB, eC, eD, cL, cM, eE, cN, cO, eF, eG, eH, cP, eI, eJ, aQ, eK int32
	var eL, eM, aR, eN, eO, cQ, eP, eQ, eR, eS, cR, cS, eT, cT, cU, eU int32
	var eV, eW, cV, eX, eY, aS, eZ, e0, e1, aT, e2, e3, cW, e4, e5, e6 int32
	var e7, e8 int32
	var e9, fa, fb, fc, n, cX, cY, fd, fe, ff, fg, cZ, c0, fh, fi, c1 int64
	var fj, fk, fl, c2, fm, fn, c3, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, c4, fC, fD, fE, fF, c5 int64
	var g, aU, fG, G, v, c6, c7, fH, c8, aV, fI, i, w float64
	_, _, _ = d7, en, et
	c9 = m.G0
	b = c9 - 272
	m.G0 = b
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if da == 7 {
		goto z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fa
	Fn9295(m, b+256, b+208)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fc
z:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = base.I32_wrap_i64(n)
	if H == 5 {
		f = 0
		goto j
	}
	ad = base.I32_trunc_sat_f64_u(g)
	aW = 2147483647
	if uint32(ad) < uint32(aW) {
		goto A
	}
	o = aW
B:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(I+ad)))
	if H != 67 {
		goto C
	}
	aX = 1
	aY = ae << (uint(aX) % 32)
	if aX <= aY {
		goto D
	}
	z = 374761393
h:
	bk = (int32(uint32(z)>>15) ^ z) * -2048144777
	bl = (int32(uint32(bk)>>13) ^ bk) * -1028477379
	f = int32(uint32(bl)>>16) ^ bl
j:
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aU)
	if c == 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + c
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if N != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aU
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	an = de * 20
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = an + A
	if H != 5 {
		goto F
	}
	if an < 1 {
		goto a
	}
	bn = base.I32_trunc_sat_f64_u(g)
	bo = 2147483647
	if uint32(bn) < uint32(bo) {
		goto G
	}
	bp = bo
H:
	O = A
I:
	bq = d + O
	df = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if df != bp {
		goto J
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bq+18))))
	if dg&255 == 5 {
		p = O
		goto e
	}
J:
	br = O + 20
	if br < bm {
		O = br
		goto I
	}
a:
	fl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	ce = base.I32_wrap_i64(c2)
	if ce == 7 {
		goto k
	}
	if ce != 33 {
		goto K
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fn
	Fn8776(m, b+256, b+64)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto d
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(c3+-1) {
		goto L
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c7 = float64(0)
	aH = base.F64_gt(c6, c7) | base.F64_lt(c6, c7) ^ 1
l:
	c8 = base.F64_convert_i32_u(aH)
M:
	if base.F64_ne(c8, float64(0)) != 0 {
		goto N
	}
O:
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fv
	dV = Fn9137(m, b+16, b, f, 11)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto d
	}
	i = float64(0)
	k = dV
	aN = 0
m:
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aO = base.I32_trunc_sat_f64_s(w)
P:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aP = base.I32_trunc_sat_f64_s(i)
Q:
	er = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	u = l + c
	es = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if es&16 == er {
		goto R
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = eu + 1
R:
	cA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if ev != 0 {
		goto S
	}
	cB = l + k*20 + cA
	*(*int32)(unsafe.Add(a, uint32(cB+12))) = aP
	*(*int32)(unsafe.Add(a, uint32(cB+8))) = aO
T:
	ey = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cG = l + ey
	cH = 20
U:
	cI = *(*int32)(unsafe.Add(a, uint32(cG+cH*k)))
	cJ = 3
	cK = int32(uint32(cI)>>(uint(cJ)%32)) & 252
	eB = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[81]))) = int32(int64(int32(1)<<(uint(cI)%32)) | int64(eB))
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(eC) < uint32(cJ) {
		goto c
	}
	if c == 0 {
		goto c
	}
	eD = 0
	cL = *(*int32)(unsafe.Add(a, _consts[82]))
	if cL == eD {
		goto c
	}
	cM = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cL) {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, _consts[83]))
	cN = int32(uint32(c) >> 5)
	cO = eE + cN&134217472 + cN&224
	fC = *(*int64)(unsafe.Add(a, uint32(cO)))
	fD = *(*int64)(unsafe.Add(a, uint32(cO)+16))
	if fC&(int64(1)<<(uint(base.I64_extend_i32_u(cM))%64))&(fD^-1) == 0 {
		goto W
	}
V:
	eF = *(*int32)(unsafe.Add(a, _consts[84]))
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(c)>>9)))) = uint8(eG)
W:
	eH = *(*int32)(unsafe.Add(a, _consts[14]))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(eH+cM))))
	if cP == 7 {
		goto c
	}
	if cP == 246 {
		goto c
	}
	eI = 7
	eJ = *(*int32)(unsafe.Add(a, _consts[85]))
	aQ = int32(uint32(c) >> 13)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+aQ))))
	switch eK + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
c:
	if aN == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	eS = 0
	cR = *(*int32)(unsafe.Add(a, _consts[82]))
	if cR == eS {
		goto b
	}
	cS = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cR) {
		goto Z
	}
	eT = *(*int32)(unsafe.Add(a, _consts[83]))
	cT = int32(uint32(c) >> 5)
	cU = eT + cT&134217472 + cT&224
	fE = *(*int64)(unsafe.Add(a, uint32(cU)))
	fF = *(*int64)(unsafe.Add(a, uint32(cU)+16))
	if fE&(int64(1)<<(uint(base.I64_extend_i32_u(cS))%64))&(fF^-1) == 0 {
		goto aa
	}
Z:
	eU = *(*int32)(unsafe.Add(a, _consts[84]))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(c)>>9)))) = uint8(eV)
aa:
	eW = *(*int32)(unsafe.Add(a, _consts[14]))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(eW+cS))))
	if cV == 7 {
		goto b
	}
	if cV == 246 {
		goto b
	}
	eX = 7
	eY = *(*int32)(unsafe.Add(a, _consts[85]))
	aS = int32(uint32(c) >> 13)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+aS))))
	switch eZ + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
b:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	m.G0 = b + 272
	return
d:
	return
A:
	o = ad
	goto B
C:
	ak = ae + o
	if ae < 4 {
		al = 374761393
		L = o
		goto ad
	}
	be = 374761393
	K = o
ae:
	bf = K + 4
	dc = *(*int32)(unsafe.Add(a, uint32(I+4+K)))
	bg = base.I32_rotl(dc*-1028477379+be, int32(17)) * 668265263
	if K+8 <= ak {
		be = bg
		K = bf
		goto ae
	}
	al = bg
	L = bf
ad:
	if ak == L {
		am = al
		goto af
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I+L)+4))
	bh = -1
	am = base.I32_rotl(dd&int32(int64(bh<<(uint((ak-L)<<3)%32))^int64(bh))*-1028477379+al, int32(17)) * 668265263
af:
	bi = (int32(uint32(am)>>15) ^ am) * -2048144777
	bj = (int32(uint32(bi)>>13) ^ bi) * -1028477379
	f = int32(uint32(bj)>>16) ^ bj
	goto j
D:
	aZ = aY + o
	a0 = 0
	x = o + 2
	af = a0
	a1 = a0
	ag = 374761393
ag:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(I+x+2))))
	a3 = int32(int64(a2&255<<(uint(af)%32)) | int64(a1))
	a4 = af + 8
	if a4 != 32 {
		J = a4
		ah = a3
		y = ag
		goto ah
	}
	a5 = 0
	J = a5
	ah = a5
	y = base.I32_rotl(a3*-1028477379+ag, int32(17)) * 668265263
ah:
	a6 = int32(uint32(a2) >> 8)
	if a6 == 0 {
		ai = J
		aj = ah
		goto ai
	}
	a7 = int32(int64(a6<<(uint(J)%32)) | int64(ah))
	a8 = J + 8
	if a8 == 32 {
		goto aj
	}
	ai = a8
	aj = a7
ai:
	if aZ <= x {
		goto ak
	}
	bb = ai
	bc = aj
	bd = y
al:
	x = x + 2
	af = bb
	a1 = bc
	ag = bd
	goto ag
ak:
	if ai == 0 {
		z = y
		goto h
	}
	z = base.I32_rotl(aj*-1028477379+y, int32(17)) * 668265263
	goto h
aj:
	a9 = base.I32_rotl(a7*-1028477379+y, int32(17)) * 668265263
	ba = 0
	if x < aZ {
		bb = ba
		bc = ba
		bd = a9
		goto al
	}
	z = a9
	goto h
am:
	Fn10017(m, 42, 50816)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 50760)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[86]))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if t != 0 {
		goto an
	}
	cf = e + 12
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = Z + -1
	if t != 0 {
		goto ap
	}
	cg = 20
aq:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d+dZ+h*cg+16))))
	if ch&2 == 0 {
		goto am
	}
	if ch&1 == 0 {
		aV = float64(0)
		aI = dX
		goto ar
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto as
	}
	ci = h*20 + 8
at:
	cj = *(*int32)(unsafe.Add(a, uint32(d+ci+d0)+4))
	aV = base.F64_convert_i32_s(cj)
	aI = base.B2i32(cj != 0)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
	if t == 0 {
		goto au
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[86]))
	d2 = *(*int32)(unsafe.Add(a, uint32(d+d1+t*24)+8))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+d2+h*12+16))))
	if d3 == 11 {
		i = aV
		k = h
		aN = aI
		goto m
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fx
	ck = b + 256
	aJ = b + 80
	d4 = 0
	d5 = m.G0
	F = d5 - 16
	m.G0 = F
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	fI = *(*float64)(unsafe.Add(a, uint32(aJ)))
	j = base.I32_trunc_sat_f64_u(fI)
	aK = aa + j
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+6)))
	if cl == d4 {
		goto f
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if d6&16 == 0 {
		goto av
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = d8 + 1
av:
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[86]))
	eb = *(*int32)(unsafe.Add(a, uint32(aa+ea+cl*24)+8))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	fy = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(F))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = fz
	ec = Fn9161(m, F)
	a = m.M
	if cm == d9 {
		goto aw
	}
	aL = eb
	cn = cm
	aM = ec
ax:
	ab = aa + aM
	ac = aa + aL
	ed = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	co = 12
	ee = *(*int32)(unsafe.Add(a, uint32(ac+co)))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = ee
	cp = 16
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cp))))
	*(*uint8)(unsafe.Add(a, uint32(ab+cp))) = uint8(ef)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ac+17))))
	*(*uint8)(unsafe.Add(a, uint32(ab+18))) = uint8(eg)
	cq = cn + -1
	if cq != 0 {
		aL = aL + co
		cn = cq
		aM = aM + 20
		goto ax
	}
aw:
	if j == 0 {
		goto f
	}
	eh = 0
	cr = *(*int32)(unsafe.Add(a, _consts[82]))
	if cr == eh {
		goto f
	}
	cs = int32(uint32(j) >> 4)
	if uint32(j) < uint32(cr) {
		goto ay
	}
	ei = *(*int32)(unsafe.Add(a, _consts[83]))
	ct = int32(uint32(j) >> 5)
	cu = ei + ct&134217472 + ct&224
	fA = *(*int64)(unsafe.Add(a, uint32(cu)))
	fB = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	if fA&(int64(1)<<(uint(base.I64_extend_i32_u(cs))%64))&(fB^-1) == 0 {
		goto az
	}
ay:
	ej = *(*int32)(unsafe.Add(a, _consts[84]))
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(j)>>9)))) = uint8(ek)
az:
	el = *(*int32)(unsafe.Add(a, _consts[14]))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(el+cs))))
	if cv == 7 {
		goto f
	}
	if cv == 246 {
		goto f
	}
	Fn10053(m, j, 7)
	a = m.M
f:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(ck))) = c4
	m.G0 = F + 16
au:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if em&16 == 0 {
		goto aA
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = eo + 1
aA:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eq = 11
	*(*uint8)(unsafe.Add(a, uint32(d+ep+h*20)+16)) = uint8(eq)
	i = aV
	k = h
	aN = aI
	goto m
aB:
	Z = ax + 1
	goto g
p:
	if aG != 0 {
		Z = aG
		goto g
	}
	goto a
q:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aC
	}
	cc = 2147483647
aD:
	if base.F64_ne(v, v) != 0 {
		goto aE
	}
	cd = cc
aF:
	aG = cd
	goto p
E:
	if H != 5 {
		goto aG
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bK == 0 {
		goto a
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[86]))
	dy = *(*int32)(unsafe.Add(a, uint32(d+dx+N*24)+8))
	T = dy + d + 17
	ax = dw
aH:
	dz = *(*int32)(unsafe.Add(a, uint32(T+-5)))
	if dz != base.I32_trunc_sat_f64_u(g) {
		goto aI
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dA&255 == 5 {
		goto aB
	}
aI:
	bL = ax + 1
	if bK != bL {
		T = T + 12
		ax = bL
		goto aH
	}
	goto a
e:
	if p == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-dv), float64(20)), float64(1))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aG = base.I32_trunc_sat_f64_s(v)
	goto p
F:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bs&8 != 0 {
		goto aJ
	}
	if an < 1 {
		goto a
	}
	B = A
aK:
	ao = d + B
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dh != f {
		goto aL
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if bt == base.I32_trunc_sat_f64_u(g) {
		p = B
		goto e
	}
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(ao+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cY
	fd = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	di = Fn10130(m, b+112, b+96)
	a = m.M
	if di != 0 {
		p = B
		goto e
	}
aL:
	bu = B + 20
	if bu < bm {
		B = bu
		goto aK
	}
	goto a
G:
	bp = bn
	goto H
aJ:
	if bs&32 == 0 {
		goto aM
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fg
	bv = b + 256
	dj = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = *(*float64)(unsafe.Add(a, uint32(b+160)))
	P = bw + base.I32_trunc_sat_f64_u(fG)
	dk = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ap = bw + dk
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+19)))
	Q = aq & 31
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	by = int32(1) << (uint(aq) % 32)
	if by < 16 {
		R = dj
		goto r
	}
	if 15 < uint32(Q) {
		goto aN
	}
	G = base.F64_convert_i32_u(int32(5) << (uint(Q) % 32))
aO:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto s
	}
	R = base.I32_trunc_sat_f64_s(G)
r:
	ar = int32(int64(ap) + int64(int32(20)<<(uint(aq)%32)))
	if R == 0 {
		goto aP
	}
	base.MemoryFill(m, ar, int32(0), R)
aP:
	if bx < 1 {
		goto aQ
	}
	S = 0
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(ap+S*20)))
	bz = dm
aS:
	C = bz & int32(int64(int32(2)<<(uint(Q)%32))+int64(int32(-1)))
	if by < 32769 {
		goto aT
	}
	bA = 2
	bB = ar + int32(uint32(C)>>(uint(bA)%32))*20 + C<<(uint(bA)%32)&12
	dn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dn != 0 {
		goto t
	}
	bC = S + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	as = bC
aU:
	if as != bx {
		S = as
		goto aR
	}
aQ:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(bv))) = cZ
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cZ
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	dq = dp & 223
	*(*uint8)(unsafe.Add(a, uint32(P)+4)) = uint8(dq)
aM:
	bF = d + A
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+19)))
	bG = int32(int64(bF) + int64(int32(20)<<(uint(at)%32)))
	bH = f
aV:
	D = bH & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if int32(1)<<(uint(at)%32) < 32769 {
		goto aW
	}
	bI = 2
	dr = *(*int32)(unsafe.Add(a, uint32(bG+int32(uint32(D)>>(uint(bI)%32))*20+D<<(uint(bI)%32)&12)))
	au = dr
aX:
	if au == 0 {
		goto a
	}
	av = A + -20 + au*20
	aw = d + av
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dt != f {
		goto aY
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bJ == base.I32_trunc_sat_f64_u(g) {
		p = av
		goto e
	}
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	fh = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fi
	du = Fn10130(m, b+144, b+128)
	a = m.M
	if du != 0 {
		p = av
		goto e
	}
aY:
	bH = D + 1
	goto aV
s:
	dl = Fn10005(m, G)
	a = m.M
	R = dl
	goto r
aN:
	G = base.F64_convert_i32_s(int32(10) << (uint(Q) % 32))
	goto aO
aZ:
	bE = S + 1
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(bE)
	as = bE
	goto aU
t:
	bz = C + 1
	goto aS
aT:
	bD = ar + C>>3*20 + C<<1&14
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if do == 0 {
		goto aZ
	}
	goto t
aW:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bG+D>>3*20+D<<1&14))))
	au = ds
	goto aX
aG:
	if N == 1 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[86]))
	bN = N * 24
	bO = bM + bN
	bP = d + bO
	q = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+6)))
	if 11 < uint32(q) {
		goto a0
	}
	if q == 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	ay = d + dB + 8
	az = 0
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dC == f {
		goto a2
	}
	bQ = az + 1
	if q != bQ {
		ay = ay + 12
		az = bQ
		goto a1
	}
	goto a
u:
	dN = *(*int32)(unsafe.Add(a, uint32(d+b9+bN)+8))
	ca = d + dN + Y*12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == base.I32_trunc_sat_f64_u(g) {
		Z = Y
		goto g
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(ca+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(cb)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c1
	fj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fk
	dO = Fn10130(m, b+192, b+176)
	a = m.M
	if dO == 0 {
		goto a
	}
	Z = Y
	goto g
a2:
	Y = az + 1
	b9 = bM
	goto u
a0:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = r + bO
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	U = 32
a3:
	V = U << 1
	if U < q<<1 {
		U = V
		goto a3
	}
	aB = U + -1
	if bR != 0 {
		bZ = bR
		goto a4
	}
	if uint32(V) < 8193 {
		goto a5
	}
	dD = Fn10019(m, V, 0)
	a = m.M
	E = dD
i:
	bU = 2147483647
	if uint32(E) < uint32(bU) {
		goto a6
	}
	X = bU
a7:
	if q < 1 {
		goto a8
	}
	aD = 0
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(r+bS+8+aD*12)))
	bV = dJ
ba:
	bW = bV & aB
	bX = 1
	bY = r + X + bW<<(uint(bX)%32)
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if dK != 0 {
		bV = bW + bX
		goto ba
	}
	aE = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(aE)
	if aE < q {
		aD = aE
		goto a9
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = X
	bZ = X
a4:
	b0 = r + bZ
	b1 = f & aB
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b0+b1<<1))))
	if b2 == 0 {
		goto v
	}
	b3 = b2
	b4 = b1
bb:
	b5 = b3 & 65535
	dL = *(*int32)(unsafe.Add(a, uint32(r+bS+-4+b5*12)))
	if dL == f {
		goto bc
	}
	b6 = 1
	b7 = (b4 + b6) & aB
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b0+b7<<(uint(b6)%32)))))
	if b8 == 0 {
		goto v
	}
	b3 = b8
	b4 = b7
	goto bb
w:
	if aF == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, _consts[86]))
	Y = aF
	b9 = dM
	goto u
a5:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>3))+uint32(_consts[87]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[11]))))
	aC = bT * 12
	s = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[12])))
	dE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13])))
	if uint32(dE) <= uint32(s) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[12]))) = s + W
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[14]))
	dH = 254
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(s)>>4)))) = uint8(dH)
	if W == dF {
		E = s
		goto i
	}
	base.MemoryFill(m, r+s, int32(0), W)
	E = s
	goto i
bd:
	dI = Fn10019(m, W, 0)
	a = m.M
	E = dI
	goto i
a6:
	X = E
	goto a7
v:
	aF = 0
	goto w
bc:
	aF = b5
	goto w
aC:
	cc = -2147483648
	goto aD
aE:
	cd = 0
	goto aF
k:
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+240))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+base.I32_trunc_sat_f64_u(fH))+4)))
	c8 = base.F64_convert_i32_u(dU & 1)
	goto M
K:
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fr
	Fn9295(m, b+240, b+32)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dS != 7 {
		goto O
	}
	goto k
L:
	if base.B2i32(c3 == 0) != 0 {
		aH = 1
		goto l
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fp
	dQ = Fn10003(m, b+48)
	a = m.M
	aH = base.B2i32(dQ == 0)
	goto l
an:
	cf = d + dY + t*24 + 8
	goto ao
ap:
	cg = 12
	goto aq
as:
	ci = h<<3 + h&-8 + 8
	goto at
n:
	if base.F64_lt(w, float64(0)) != 0 {
		goto be
	}
	cw = 2147483647
bf:
	if base.F64_ne(w, w) != 0 {
		goto bg
	}
	cx = cw
bh:
	aO = cx
	goto P
be:
	cw = -2147483648
	goto bf
bg:
	cx = 0
	goto bh
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bi
	}
	cy = 2147483647
bj:
	if base.F64_ne(i, i) != 0 {
		goto bk
	}
	cz = cy
bl:
	aP = cz
	goto Q
bi:
	cy = -2147483648
	goto bj
bk:
	cz = 0
	goto bl
bm:
	ez = *(*int32)(unsafe.Add(a, _consts[86]))
	eA = *(*int32)(unsafe.Add(a, uint32(l+ez+cF*24)+8))
	cG = l + eA + 8
	cH = cC
	goto U
S:
	cC = 12
	cD = k << 3
	cE = l + cD + k&-8 + cA
	*(*int32)(unsafe.Add(a, uint32(cE+cC))) = aP
	*(*int32)(unsafe.Add(a, uint32(cE+8))) = aO
	ew = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ex = 255
	*(*uint8)(unsafe.Add(a, uint32(l+ew+k+cD&-64))) = uint8(ex)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if cF != 0 {
		goto bm
	}
	goto T
x:
	eR = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(eR+int32(uint32(c)>>4)))) = uint8(eI)
	goto c
Y:
	if c&8191 != 0 {
		goto c
	}
	goto x
X:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[88]))
	aR = eM + aQ*12
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	if eN&8 == eL {
		cQ = aQ
		goto bn
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	cQ = eO
bn:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	eQ = base.I32_rem_u_s(c-cQ<<13, eP)
	if eQ == 0 {
		goto x
	}
	goto c
y:
	e6 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(e6+int32(uint32(c)>>4)))) = uint8(eX)
	goto b
ac:
	if c&8191 != 0 {
		goto b
	}
	goto y
ab:
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[88]))
	aT = e1 + aS*12
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if e2&8 == e0 {
		cW = aS
		goto bo
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	cW = e3
bo:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	e5 = base.I32_rem_u_s(c-cW<<13, e4)
	if e5 == 0 {
		goto y
	}
	goto b
	goto b
}
