package p33

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p32"
	"math"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, am, j, p, an, ao, ap, x, aq, ar, y, z, A int32
	var as, B, at, au, av, aw, ax, ay, az, C, D, E, aA, aB, aC, aD int32
	var aE, aF, aG, aH, F, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, a2, a3, H, a4, a5, a6 int32
	var c, I, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, J, k, d, K, bn, bo, L, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, q, r, l, N, bG, bH int64
	var bI, bJ, bK, bL, O, bM, bN, P, Q, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, R, n, S, bW, bX, bY, bZ, b0, b1, T, b2, b3, b4, b5, U int64
	var V, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, W, e, X, co, cp, cq, cr, o, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, f, g, cJ, cK int64
	var cL, cM, s, t, cN, cO, Y, Z, cP, cQ, aa int64
	var u, ab, cR, cS, h, ac, v, ad, cT, cU, cV, cW, i, ae, w, af float64
	var cX, cY, ag, ah, ai, cZ float64
	aj = m.G0
	b = aj - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1184)) < 131073 {
		goto d
	}
	Fn937(m, b+1184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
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
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	j = am + l2
	u = *(*float64)(unsafe.Add(a, uint32(j)+3736))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3744)))
	I = base.I64_extend_i32_u(p)
	ab = base.F64_convert_i32_u(l2)
	if p != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = u
m:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	Fn2649(m, b+960, b+784, 92352, 1339928)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bd != 1 {
		goto n
	}
	if base.F64_eq(cR, float64(0)) != 0 {
		goto c
	}
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cS = *(*float64)(unsafe.Add(a, uint32(j)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cS
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(x)
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	Fn2649(m, b+1168, b+768, 87808, 1340000)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if bg == 1 {
		y = b + 1168
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bi
	Fn1035(m, b+960, b+752)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = b + 960
o:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
q:
	if A&18874368 == 0 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bk
	Fn2649(m, b+1152, b+736, 87640, 1340072)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bm
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	J = 0
	k = J
	d = J
r:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if K != 7 {
		goto s
	}
	cT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto c
	}
s:
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	Fn2649(m, b+960, b+720, 87584, 1340144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	if L != 1 {
		goto f
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(cU, float64(22)) != 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	Fn2649(m, b+960, b+704, 87736, 1340216)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if av != 7 {
		s = k
		t = d
		goto g
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(cV) != 0 {
		s = k
		t = d
		goto g
	}
f:
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn2649(m, b+960, b+688, 87584, 1340288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bu != 1 {
		f = d
		goto b
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_ne(cW, float64(30)) != 0 {
		f = d
		goto b
	}
	if K != 9 {
		goto t
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	Fn1133(m, b+1120, b+656)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if bB == 1 {
		C = b + 1120
		goto v
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	Fn1035(m, b+960, b+640)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = b + 960
v:
	i = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
x:
	if E&18874368 == 0 {
		f = d
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	Fn2649(m, b+960, b+624, 87776, 1340432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	Fn2649(m, b+960, b+608, 320, 1340504)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	if l == 0 {
		f = d
		goto b
	}
	if l != 7 {
		goto y
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		f = d
		goto b
	}
y:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	aC = Fn2630(m, b+592, 98320, 4)
	a = m.M
	if aC != 0 {
		f = d
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	Fn1714(m, b+1072, b+576, b+560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1080)))
	aE = base.B2i32(O != 0)
	if O != 0 {
		goto z
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		f = d
		goto b
	}
z:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn2649(m, b+960, b+544, 30584, 1340576)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn2649(m, b+1024, b+528, 107600, 1340648)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn48(m, b+1056, l2, b+512, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	F = Fn2630(m, b+480, 98240, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	if F != 0 {
		goto A
	}
	ag = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ag
	if F != 0 {
		o = d
		goto h
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	Fn51(m, b+944, l2, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(T+-1) {
		goto C
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
j:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	Fn2649(m, b+960, b+240, 87640, 1341008)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cn
	if base.I32_wrap_i64(d) == 6 {
		W = d
		goto D
	}
	aT = 0
	aU = Fn2518(m, aT, 6)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aU + aV
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(G))) = B + 577
	W = 6
D:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	Fn52(m, b+1040, b+224, l2, b+208, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = W
h:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn1735(m, b+960, b+144, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	switch x + -11 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	Fn2649(m, b+960, b+80, 92352, 1341080)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cH
k:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if cI != 1 {
		f = o
		goto b
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_eq(cZ, float64(0)) != 0 {
		goto c
	}
	f = o
b:
	if k != 6 {
		a1 = 0
		a2 = Fn2518(m, a1, 6)
		a = m.M
		a3 = *(*int32)(unsafe.Add(a, _consts[1]))
		H = a2 + a3
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(H))) = B + 580
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	Fn55(m, b+960, b+64, l2, b+48, b+32, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = 6
	t = f
g:
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn2649(m, b+960, b, 87608, 1341152)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
		*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+960))
		*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Z
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Y
		*(*int64)(unsafe.Add(a, uint32(l5))) = Z
		k = s
		d = t
		goto r
	}
a:
	return
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 0 {
		goto G
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
H:
	m.G0 = b + 3232
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	switch p + -11 {
	case 0:
	case 1:
		goto I
	default:
		goto m
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	Fn1583(m, b+960, b+816)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
I:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a8
	Fn1432(m, b+960, b+800)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto J
	}
	ac = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ac)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto K
	}
	ad = v
L:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
J:
	A = z
	goto q
K:
	ad = base.F64_add(v, ac)
	goto L
t:
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	Fn2649(m, b+960, b+672, 32952, 1340360)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bA
	goto u
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		D = 0
		goto M
	}
	ae = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ae)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto N
	}
	af = w
O:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
M:
	E = D
	goto x
N:
	af = base.F64_add(w, ae)
	goto O
A:
	ag = float64(0)
	goto B
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	Fn2649(m, b+960, b+368, 87656, 1340720)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = U
	if aE == 0 {
		goto P
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn1565(m, b+960, b+352, 88096, b+336, 1340792, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if aM == 0 {
		goto Q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	Fn1565(m, b+960, b+320, 88096, b+304, 1340864, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	Fn2649(m, b+1008, b+288, 107960, 1340936)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	Fn846(m, b+1040, l2, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = d
	goto h
C:
	if T == 0 {
		goto j
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	aJ = Fn2524(m, b+384)
	a = m.M
	if aJ == 0 {
		goto j
	}
	goto i
Q:
	Fn2538(m, 42, 67144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2538(m, 42, 67144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	Fn1583(m, b+960, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cD
	goto k
F:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	Fn1432(m, b+960, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cz
	goto k
G:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto H
}
func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, al, am, i, an, ao, r, ap, aq, ar int32
	var s, as, at, au, av, aw, ax, ay, az, aA, aB, l, aC, aD, aE, t int32
	var u, v, aF, aG, aH, aI, aJ, w, aK, aL, aM, aN, aO, aP, x, aQ int32
	var aR, aS, aT, aU, y, aV, aW, aX, aY, aZ, a0, a1, a2, z, a3, a4 int32
	var A, a5, a6, a7, a8, B, a9, ba int32
	var c, bb, bc, bd, be, bf, bg, bh, bi, bj, C, D, bk, bl, n, bm int64
	var bn, bo, E, bp, bq, br, bs, F, G, o, bt, bu, bv, bw, H, I int64
	var bx, by, bz, bA, J, k, K, bB, bC, bD, bE, bF, bG, L, bH, bI int64
	var bJ, bK, N, O, bL, bM, bN, bO, bP, bQ, bR, bS, P, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, Q, ca int64
	var cb, cc, cd, ce, R, cf, e, cg, ch, ci, cj, ck, cl, S, T, f int64
	var cm, cn, co, cp, cq, cr, U, V, g, cs, ct, cu, cv, cw, cx, d int64
	var W, cy, cz, cA, cB, h, cC, cD, cE, cF, cG, cH, X int64
	var cI, p, Y, cJ, Z, aa, ab, cK, j, ac, q, ad, cL, cM, cN, cO float64
	var ae float64
	af = m.G0
	b = af - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+1344)) < 131073 {
		goto c
	}
	Fn937(m, b+1344)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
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
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	Fn2649(m, b+1104, b+896, 87584, 1335464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bd != 1 {
		goto d
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_ne(cI, float64(30)) != 0 {
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bf
	Fn2649(m, b+1312, b+880, 87776, 1335536)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	Fn2649(m, b+1104, b+864, 87656, 1335608)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	Fn840(m, b+1296, l2, b+848, b+832)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	p = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = p
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	i = am + l2
	Y = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto i
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	Fn1714(m, b+1264, b+816, b+800)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	Fn2649(m, b+1104, b+784, 30584, 1335680)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	r = base.I32_trunc_sat_f64_u(cJ)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if o != 0 {
		goto k
	}
	if r == 0 {
		goto l
	}
k:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	Fn2649(m, b+1232, b+768, 107600, 1335752)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = I
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	Fn48(m, b+1216, l2, b+736, b+720)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	s = Fn2630(m, b+704, 98240, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	if s != 0 {
		goto n
	}
	Z = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = Z
	if s != 0 {
		goto e
	}
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	Fn51(m, b+1088, l2, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(L+-1) {
		goto p
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto f
	}
g:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	Fn2649(m, b+1248, b+416, 87640, 1339856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = Fn2518(m, aZ, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 577
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn52(m, b+1264, b+400, l2, b+384, b+368, b+352, b+336)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = p
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	if a4 == 7 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
r:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = Fn2518(m, a5, 6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = a7 + a8
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 580
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	Fn55(m, b+1104, b+320, l2, b+304, b+288, b+272)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba == 0 {
		goto s
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
t:
	m.G0 = b + 3392
	return
a:
	return
u:
	Fn2538(m, 42, 67144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2538(m, 42, 67144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	Fn2649(m, b+1104, b+256, 87808, 1341224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ca
	if Q == 1 {
		t = b + 1312
		goto w
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	Fn1035(m, b+1104, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = b + 1104
w:
	j = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
y:
	if v&33554432 == 0 {
		goto z
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	Fn2649(m, b+1264, b+224, 87640, 1341296)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cf
	if base.I32_wrap_i64(R) != 7 {
		goto A
	}
	cL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto b
	}
A:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = Fn2518(m, aG, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 581
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn56(m, b+1104, b+208, l2, b+192, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn2649(m, b+1104, b+144, 87608, 1341368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = T
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l5))) = T
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aM != 7 {
		goto C
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto b
	}
C:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	Fn56(m, b+1104, b+128, l2, b+112, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	Fn2649(m, b+1104, b+64, 87608, 1341368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l5))) = V
	goto B
i:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = E
	goto j
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	Fn2649(m, b+1232, b+752, 107616, 1335824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
n:
	Z = float64(0)
	goto o
f:
	au = base.B2i32(o != 0)
	if o != 0 {
		goto D
	}
	if r == 0 {
		goto E
	}
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	Fn2649(m, b+1104, b+592, 87656, 1339064)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = N
	if au == 0 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	Fn1565(m, b+1200, b+576, 88096, b+560, 1339136, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if ax == 0 {
		goto u
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	Fn1565(m, b+1104, b+544, 88096, b+528, 1339208, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = cK
	P = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	Fn1735(m, b+1104, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	Fn2649(m, b+1168, b+480, 107960, 1339712)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = b + 1168
F:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	Fn846(m, b+1248, l2, b+448, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	goto e
p:
	if L == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	at = Fn2524(m, b+608)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
E:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	Fn2649(m, b+1200, b+464, 107976, 1339784)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = b + 1200
	goto F
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		u = 0
		goto G
	}
	ac = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ac)), j)
	if base.F64_lt(q, float64(0)) != 0 {
		goto H
	}
	ad = q
I:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
G:
	v = u
	goto y
H:
	ad = base.F64_add(q, ac)
	goto I
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l2)
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aP + l2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3744)))
	if aQ != 7 {
		goto J
	}
	cN = *(*float64)(unsafe.Add(a, uint32(x)+3736))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		goto b
	}
J:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = Fn2518(m, aR, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aT + aU
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(y))) = aS + 580
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	Fn55(m, b+1104, b+48, l2, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	cO = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	A = base.I32_trunc_sat_f64_u(cO)
	if A != 0 {
		goto K
	}
	ae = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ae
	if A == 0 {
		goto b
	}
	goto r
K:
	ae = float64(1)
	goto L
s:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto t
}
func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, w, x, h, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, y, aP, aQ, aR, aS, aT, aU, aV, aW, z, A, B, C, aX int32
	var aY, aZ, D, a0, a1, a2, a3, a4, a5, E, a6, F, a7, a8, a9, ba int32
	var G, H, I, J, bb, bc, bd, be, bf, bg, bh int32
	var c, bi, bj, K, L, N, n, l, d, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, p, q, bt, bu, bv, bw, O, P, bx, by, bz, bA, bB, bC int64
	var Q, bD, bE, bF, bG, r, R, bH, bI, S, T, U, bJ, bK, bL, bM int64
	var bN, V, o, bO, bP, bQ, bR, bS, bT, bU, W, X, Y, Z, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, aa, b5, b6, b7, i, b8, b9, ca int64
	var cb, cc, cd, ce, cf, ab, ac, ad, ae, cg, ch, ci, cj, ck, cl, cm int64
	var cn, af, ag, e, ah, co, cp, cq, cr, cs, ct, ai, aj, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var s, cN, ak, cO, cP, al, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var f, g, c0, c1, am, t, c2, c3, an int64
	var ao, c4, ap, aq, ar, c5, c6, c7, c8, j, as, u, at, k, au, v float64
	var av, aw, ax, ay, az, aA float64
	_ = aF
	aB = m.G0
	b = aB - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+1216)) < 131073 {
		goto d
	}
	Fn937(m, b+1216)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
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
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	Fn2649(m, b+960, b+832, 87640, 1352888)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+960))
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l5))) = ao
	L = K & 4294967295
	if L != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto m
	}
l:
	aF = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + l2
	N = 0
	n = L
	l = N
	d = N
e:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bl
	Fn2649(m, b+960, b+816, 87584, 1352960)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bm != 1 {
		goto f
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_ne(c4, float64(30)) != 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bo
	Fn2649(m, b+1184, b+800, 87776, 1353032)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	Fn2649(m, b+960, b+784, 87656, 1353104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	Fn840(m, b+1152, l2, b+768, b+752)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bw
	Fn2649(m, b+960, b+736, 30584, 1353176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	Fn2649(m, b+1104, b+720, 98328, 1353248)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	Fn48(m, b+1136, l2, b+704, b+688)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(Q+-1) {
		goto n
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l6)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto g
	}
h:
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	Fn2649(m, b+960, b+464, 87736, 1353896)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	if n == 0 {
		goto o
	}
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ae
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	Fn1565(m, b+960, b+448, 87736, b+432, 1353968, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
p:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	Fn2649(m, b+960, b+416, 87640, 1354040)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l2)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+3664)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(h)+3656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	if l == 6 {
		goto q
	}
	a5 = 0
	E = Fn2518(m, a5, 6)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	F = E + a6
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(F))) = w + 586
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(E)
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	Fn495(m, b+960, b+400, l2, b+384, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cz
	if n != 9 {
		goto r
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn1133(m, b+960, b+224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cD
s:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cI == 1 {
		G = b + 1184
		goto t
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	Fn1035(m, b+960, b+208)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = b + 960
t:
	k = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	J = int32(uint32(I)>>2) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(J)
	if J == 0 {
		goto w
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cM
w:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = s
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cN
	if 1 < uint64(s+-1) {
		goto x
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto i
	}
	f = 6
	g = d
b:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn2649(m, b+960, b, 87608, 1357064)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+960))
	am = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(l5))) = aA
	t = am & 4294967295
	if t != 7 {
		n = t
		l = f
		d = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		n = t
		l = f
		d = g
		goto e
	}
m:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg == 0 {
		goto y
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
z:
	m.G0 = b + 3264
	return
a:
	return
o:
	Fn2538(m, 42, 67144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn2649(m, b+960, b+112, 87808, 1356992)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b5
	if aa == 1 {
		z = b + 1184
		goto A
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn1035(m, b+960, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = b + 960
A:
	j = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	C = int32(uint32(B)>>25) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(C)
	if C == 0 {
		f = l
		g = d
		goto b
	}
	if d != 6 {
		aX = 0
		aY = Fn2518(m, aX, 6)
		a = m.M
		aZ = *(*int32)(unsafe.Add(a, _consts[1]))
		D = aY + aZ
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(D))) = w + 587
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	Fn61(m, b+960, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = l
	g = 6
	goto b
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	Fn2649(m, b+960, b+656, 88112, 1353320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	y = base.I32_wrap_i64(r)
	if y == 72 {
		goto D
	}
	if y != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(ar) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
E:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b2
	goto p
n:
	if Q == 0 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bE
	aN = Fn2524(m, b+672)
	a = m.M
	if aN == 0 {
		goto h
	}
	goto g
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	goto E
j:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	Fn2649(m, b+960, b+528, 70008, 1480040)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c7
	Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	c8 = *(*float64)(unsafe.Add(a, uint32(h)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3872)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	Fn1716(m, b+1120, b+512, b+496, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto k
D:
	aP = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(ar))+12))
	if aP == 0 {
		goto F
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	Fn2649(m, b+1072, b+640, 70008, 1353392)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = T
	c5 = *(*float64)(unsafe.Add(a, uint32(h)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = c5
	U = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	Fn1716(m, b+960, b+624, b+608, b+592)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bN
G:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	goto k
F:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3872)))
	c6 = *(*float64)(unsafe.Add(a, uint32(h)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	Fn1260(m, b+960, b+576, b+560, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bS
	goto G
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		A = 0
		goto H
	}
	as = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), as)), j)
	if base.F64_lt(u, float64(0)) != 0 {
		goto I
	}
	at = u
J:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
H:
	B = A
	goto C
I:
	at = base.F64_add(u, as)
	goto J
r:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	Fn2649(m, b+960, b+240, 32952, 1356848)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cH
	goto s
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		H = 0
		goto K
	}
	au = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), au)), k)
	if base.F64_lt(v, float64(0)) != 0 {
		goto L
	}
	av = v
M:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
K:
	I = H
	goto v
L:
	av = base.F64_add(v, au)
	goto M
i:
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(al+-1) {
		goto N
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l6)))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto c
	}
	f = 6
	g = d
	goto b
x:
	ak = 6
	if s == 0 {
		f = ak
		g = d
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	bb = Fn2524(m, b+192)
	a = m.M
	if bb == 0 {
		f = ak
		g = d
		goto b
	}
	goto i
c:
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	Fn2649(m, b+1056, b+160, 108640, 1356920)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	Fn846(m, b+960, l2, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = 6
	g = d
	goto b
N:
	if al == 0 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	bc = Fn2524(m, b+176)
	a = m.M
	if bc == 0 {
		goto c
	}
	f = 6
	g = d
	goto b
y:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto z
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, a8, a9, B, o, ba, bb, C, D, bc, E int32
	var F, G, bd, be, bf, H, I, J, bg, K, L, N, bh, bi, bj, O int32
	var P, Q, bk, R, S, T, bl, bm, U, V, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, W, X, Y, s, p, bK, bL, bM, n, q, Z, bN, aa, bO, t int32
	var ab, ac, bP, bQ, ad, bR, bS, bT int32
	var c, bU, bV, bW, bX, bY, bZ, b0, b1, ae, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, af, ag, ah int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, ai, cK, cL, cM, cN, cO int64
	var cP, aj, cQ, cR, cS, ak, al, cT, cU, am, an, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, ao, c3, c4, c5, c6, c7, c8, ap, c9, da, aq, db, dc int64
	var dd, ar, as, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, at int64
	var dq, au, dr, ds, dt, du, av, aw, dv, dw, dx, dy, dz, dA, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, r, aG, f, aH, aI, aJ, dB, aK, aL int64
	var d, dC, dD int64
	var dE, aM, dF, g, aN, v, aO, h, aP, w, aQ, aR, i, aS, x, aT float64
	var j, aU, y, aV, aW, k, aX, z, aY, l, aZ, A, a0, a1, a2, dG float64
	var dH, e float64
	a3 = m.G0
	b = a3 - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1136)) < 131073 {
		goto e
	}
	Fn937(m, b+1136)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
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
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4607182418800017408
l:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	Fn2649(m, b+1088, b+800, 87720, 1403000)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if a8 == 0 {
		goto m
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
	Fn1565(m, b+1072, b+784, 87720, b+768, 1403072, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	o = B + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	aM = *(*float64)(unsafe.Add(a, uint32(o)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aM
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	Fn2649(m, b+1008, b+752, 87840, 1403144)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b5
	if ae == 1 {
		g = aM
		goto o
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b7
	Fn1035(m, b+1008, b+736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	g = dF
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if b8 == 1 {
		E = b + 1088
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ca
	Fn1035(m, b+992, b+720)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = b + 992
r:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	aR = base.F64_convert_i32_s(G | D)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2608)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(o)+2600)) = aR
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	Fn2649(m, b+1104, b+704, 87824, 1403216)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if cf == 1 {
		H = b + 1120
		goto u
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ch
	Fn1035(m, b+1008, b+688)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = b + 1008
u:
	i = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
w:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ci == 1 {
		K = b + 1104
		goto x
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	Fn1035(m, b+992, b+672)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	K = b + 992
x:
	j = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
z:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	if N&J != 0 {
		goto f
	}
	if af != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto B
	}
A:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	Fn109(m, b+1008, l1, b+656, b+640, b+624, b+608)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	Fn2649(m, b+1008, b+592, 87824, 1403288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cx == 1 {
		O = b + 1088
		goto C
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	Fn1035(m, b+1008, b+576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	O = b + 1008
C:
	k = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cA == 1 {
		R = b + 1072
		goto F
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	Fn1035(m, b+992, b+560)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = b + 992
F:
	l = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	if T&Q != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 3184
	return
a:
	return
b:
	W = 72
	X = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[4]))))
	s = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(bK) <= uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = p + Y
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(p)>>4)))) = uint8(W)
	n = p
J:
	q = B + n
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	az = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Z = b + 480
	e = *(*float64)(unsafe.Add(a, uint32(Z)))
	aB = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto c
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	aD = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aD) {
		goto L
	}
	aE = aD
M:
	r = aE
h:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = bQ + n
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	if r == 0 {
		goto N
	}
	aG = r
O:
	*(*int64)(unsafe.Add(a, uint32(ad+bP)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	aH = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	Fn831(m, b+1008, b+464, b+448, b+432, b+416)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aL
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	Fn1018(m, b+880, b+400, b+384, b+368, b+352)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dD
	Fn2536(m, b+336)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2538(m, 42, 67144)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2538(m, 42, 67144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2538(m, 42, 67144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2538(m, 42, 67144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2538(m, 42, 67144)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2538(m, 42, 67144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto n
	}
	goto l
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto U
	}
	aN = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aN)), g)
	if base.F64_lt(v, float64(0)) != 0 {
		goto V
	}
	aO = v
W:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
U:
	D = C
	goto q
V:
	aO = base.F64_add(v, aN)
	goto W
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto X
	}
	aP = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aP)), h)
	if base.F64_lt(w, float64(0)) != 0 {
		goto Y
	}
	aQ = w
Z:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
X:
	G = F
	goto t
Y:
	aQ = base.F64_add(w, aP)
	goto Z
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto aa
	}
	aS = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto ab
	}
	aT = x
ac:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
aa:
	J = I
	goto w
ab:
	aT = base.F64_add(x, aS)
	goto ac
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		L = 0
		goto ad
	}
	aU = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ae
	}
	aV = y
af:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ad:
	N = L
	goto z
ae:
	aV = base.F64_add(y, aU)
	goto af
f:
	if af != 7 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto d
	}
ag:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	Fn2649(m, b+1120, b+544, 87640, 1403360)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	Fn2649(m, b+1008, b+528, 87640, 1403432)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cJ
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ai != 1 {
		goto ah
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(a1, a2) != 0 {
		goto b
	}
d:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	Fn2649(m, b+1008, b+320, 87640, 1403504)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cQ
	if base.I32_wrap_i64(aj) != 7 {
		goto ai
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		goto i
	}
ai:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cS
	Fn2649(m, b+1008, b+304, 87640, 1403576)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	Fn2649(m, b+1008, b+288, 87704, 1403648)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = an
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn108(m, l4, l1, b+272, b+256)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs == 0 {
		goto T
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	Fn1565(m, b+1008, b+240, 87640, b+224, 1403720, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if ao == 0 {
		goto S
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	Fn1565(m, b+1008, b+208, 4488, b+192, 1403792, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c8
	ap = ao
aj:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	Fn2649(m, b+1008, b+176, 87608, 1403864)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = db
	if base.I32_wrap_i64(aq) != 7 {
		goto ak
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto al
	}
ak:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	Fn2649(m, b+1008, b+160, 87608, 1403936)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = as
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	Fn2649(m, b+1056, b+144, 87704, 1404008)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	Fn108(m, b+1040, l1, b+128, b+112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bz == 0 {
		goto R
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	Fn1565(m, b+1024, b+96, 87608, b+80, 1404080, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = at
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dq
	au = at & 4294967295
	if au == 0 {
		goto Q
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	Fn1565(m, b+1008, b+64, 4488, b+48, 1404152, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = au
	goto aj
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		P = 0
		goto am
	}
	aX = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aX)), k)
	if base.F64_lt(z, float64(0)) != 0 {
		goto an
	}
	aY = z
ao:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
am:
	Q = P
	goto E
an:
	aY = base.F64_add(z, aX)
	goto ao
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		S = 0
		goto ap
	}
	aZ = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aq
	}
	a0 = A
ar:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
ap:
	T = S
	goto H
aq:
	a0 = base.F64_add(A, aZ)
	goto ar
ah:
	U = base.I32_wrap_i64(u)
	V = base.I32_wrap_i64(ai)
	if V&-129 != 67 {
		goto as
	}
	if U&-129 == 67 {
		goto at
	}
as:
	if V != U {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a1) == base.I32_trunc_sat_f64_u(a2) {
		goto d
	}
	goto b
at:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	bn = Fn2631(m, b+512, b+496)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto d
i:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dA
	Fn2649(m, b+1008, b, 87640, 1404296)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto g
al:
	if base.I32_wrap_i64(ap) == 0 {
		goto P
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	Fn1565(m, b+1008, b+32, 87608, b+16, 1404224, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	goto i
I:
	bM = Fn2540(m, Y, W)
	a = m.M
	n = bM
	goto J
c:
	r = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
K:
	if base.F64_ge(e, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
au:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
av:
	r = base.I64_extend_i32_u(ac) | -2212217395085312
	goto h
L:
	aE = 9221120237041090560
	goto M
j:
	bN = 0
	aa = Fn2518(m, bN, 4)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	t = aa + bO
	aF = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(aF) < 4294967296 {
		goto aw
	}
	ab = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	ac = aa
	goto av
aw:
	ab = 1
	goto ax
N:
	aG = -2243003720663040
	goto O
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, bc, bd, D, o, be, bf, c, X, E, bg, bh, bi, Y, bj int32
	var bk, Z, p, bl, bm, d, aa, F, bn, bo, bp, ab, bq, br, bs, G int32
	var H, I, bt, bu, q, t, ac, bv, bw, bx, u, ad, by, bz, bA, J int32
	var K, L, ae, af, ag, ah, N, v, bB, bC, bD, s, w, ai, bE, aj int32
	var bF, O, ak, al, bG, bH, am, bI, an, ao, ap, P, x, bJ, bK, bL int32
	var r, y, aq, bM, ar, bN, Q, as, at, bO, bP, au, av, bQ, aw, bR int32
	var R, ax, ay, bS, az, bT, bU, bV int32
	var f, aA, bW, bX, aB, l, aC, aD, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, aE, n, aF, aG, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, S, cm, cn, co, cp, cq, cr, cs, aH, ct, cu, cv int64
	var cw, T, cx, cy, cz, cA, cB, z, aI, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, aJ, aK, aL, aM, aN, A, aO, j, aP, cP int64
	var cQ, cR, cS, cT, aQ, aR, aS, aT, aU, aV, aW, B, aX, cU, cV, aY int64
	var aZ, a0, a1, a2, C, a3, k, a4, a5, a6, cW, e, cX, cY, cZ, c0 int64
	var c1, c2, c3, U, c4, c5, a7, a8, c6, V, a9, W, ba, c7, c8, g float64
	var h, i float64
	bb = m.G0
	b = bb - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+880)) < 131073 {
		goto j
	}
	Fn937(m, b+880)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aA != 7 {
		goto w
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto b
	}
w:
	D = base.I32_wrap_i64(aA)
	if D != 33 {
		goto x
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	o = b + 784
	be = 0
	bf = m.G0
	c = bf - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = *(*float64)(unsafe.Add(a, uint32(b+544)))
	E = X + base.I32_trunc_sat_f64_u(c2)
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if bg == be {
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bh != 0 {
		goto z
	}
y:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aB
e:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD
	bY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bY
	Y = base.I32_wrap_i64(aD)
	if Y == 33 {
		goto A
	}
	if Y != 6 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665131079630323712
k:
	m.G0 = c + 48
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	bj = Fn2630(m, b+528, 7664, 6)
	a = m.M
	U = base.F64_convert_i32_s(bj)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = U
	if base.F64_eq(U, float64(0)) != 0 {
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	Fn2649(m, b+864, b+512, 31320, 1133720)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if Z != 33 {
		goto D
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	p = b + 768
	bl = 0
	bm = m.G0
	d = bm - 48
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = *(*float64)(unsafe.Add(a, uint32(b+496)))
	F = aa + base.I32_trunc_sat_f64_u(c4)
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if bn == bl {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bo != 0 {
		goto F
	}
E:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
f:
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aG
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b7
	ab = base.I32_wrap_i64(aG)
	if ab == 33 {
		goto G
	}
	if ab != 6 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
l:
	m.G0 = d + 48
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	bq = Fn2630(m, b+480, 7648, 8)
	a = m.M
	a8 = base.F64_convert_i32_s(bq)
I:
	if base.F64_eq(a8, float64(0)) != 0 {
		goto J
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn320(m, b+832, l1, b+288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto K
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	G = b + 272
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto m
	}
	if H&2147483519 == 67 {
		goto m
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c6) != 0) != 0 {
		I = G
		goto L
	}
m:
	I = b + 256
L:
	ci = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
c:
	m.G0 = b + 2944
	return
a:
	return
b:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = 72
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[4]))))
	N = ag * 12
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	if uint32(bB) <= uint32(v) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5]))) = v + ah
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(v)>>4)))) = uint8(af)
	s = v
N:
	w = ae + s
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	ai = b + 240
	g = *(*float64)(unsafe.Add(a, uint32(ai)))
	aJ = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto g
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto O
	}
	aL = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aL) {
		goto P
	}
	aM = aL
Q:
	A = aM
n:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	am = bH + s
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	if A == 0 {
		goto R
	}
	aO = A
S:
	*(*int64)(unsafe.Add(a, uint32(am+bG)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(s)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	cR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	Fn1100(m, b+2928, b+224, b+208, b+192, b+176)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cT
	an = 72
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[4]))))
	P = ao * 12
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	if uint32(bJ) <= uint32(x) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))) = x + ap
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(x)>>4)))) = uint8(an)
	r = x
U:
	y = ae + r
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	aQ = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aq = b + 160
	h = *(*float64)(unsafe.Add(a, uint32(aq)))
	aS = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto h
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto W
	}
	aV = aU
X:
	B = aV
o:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	au = bP + r
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	if B == 0 {
		goto Y
	}
	aX = B
Z:
	*(*int64)(unsafe.Add(a, uint32(au+bO)+16)) = aX
	cU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	av = b + 144
	i = *(*float64)(unsafe.Add(a, uint32(av)))
	aY = *(*int64)(unsafe.Add(a, uint32(av)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto i
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	a0 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(a0) {
		goto ab
	}
	a1 = a0
ac:
	C = a1
p:
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bS + r
	*(*int32)(unsafe.Add(a, uint32(az))) = 2
	if C == 0 {
		goto ad
	}
	a3 = C
ae:
	*(*int64)(unsafe.Add(a, uint32(az+8)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	a4 = 4646412993679065088
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(r)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	cW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	Fn831(m, b+848, b+128, b+112, b+96, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	Fn1018(m, b+608, b+64, b+48, b+32, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	Fn2536(m, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	U = base.F64_convert_i32_u(base.B2i32(2 < uint32(D&-5)) & base.B2i32(D&-129 != 67))
	goto C
z:
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int64)(unsafe.Add(a, uint32(X+bi)))
	if l == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aC
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aC
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn2519(m, c+32, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
B:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665148671816368128
	goto k
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b0
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	c3 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c3))
	goto k
D:
	if Z == 6 {
		goto af
	}
	a7 = float64(0)
ag:
	a8 = a7
	goto I
F:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aa+bp)))
	if n == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aF
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		Fn2519(m, d+32, n)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
H:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto l
G:
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b9
	Fn1317(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	c5 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c5))
	goto l
af:
	a7 = float64(1)
	goto ag
d:
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	Fn2649(m, b+2928, b+416, 69360, 1134224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	W = *(*float64)(unsafe.Add(a, uint32(q)+264))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = W
	ba = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if T != 1 {
		goto ah
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(ba, W) != 0 {
		goto b
	}
q:
	c7 = *(*float64)(unsafe.Add(a, uint32(q)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c7
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	cC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	Fn1716(m, b+800, b+368, b+352, b+336)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto ai
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cI
	J = b + 320
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto r
	}
	if K&2147483519 == 67 {
		goto r
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c8) != 0) != 0 {
		L = J
		goto aj
	}
r:
	L = b + 304
aj:
	cJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	goto c
K:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto c
J:
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	Fn2649(m, b+2928, b+464, 69360, 1134152)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cm
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	q = bu + l1
	V = *(*float64)(unsafe.Add(a, uint32(q)+2968))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2976)))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = V
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if S != 1 {
		goto ak
	}
	if t != 1 {
		goto d
	}
	if base.F64_ne(a9, V) != 0 {
		goto d
	}
s:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw == 0 {
		goto al
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto c
ak:
	ac = base.I32_wrap_i64(S)
	if ac&-129 != 67 {
		goto am
	}
	if t&127 == 67 {
		goto an
	}
am:
	if ac != t {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a9) == base.I32_trunc_sat_f64_u(V) {
		goto s
	}
	goto d
an:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	bv = Fn2631(m, b+448, b+432)
	a = m.M
	if bv == 0 {
		goto d
	}
	goto s
al:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto c
ah:
	ad = base.I32_wrap_i64(T)
	if ad&-129 != 67 {
		goto ao
	}
	if u&127 == 67 {
		goto ap
	}
ao:
	if ad != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ba) == base.I32_trunc_sat_f64_u(W) {
		goto q
	}
	goto b
ap:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	by = Fn2631(m, b+400, b+384)
	a = m.M
	if by == 0 {
		goto b
	}
	goto q
ai:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	goto c
M:
	bD = Fn2540(m, ah, af)
	a = m.M
	s = bD
	goto N
g:
	A = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
O:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
aq:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ar:
	A = base.I64_extend_i32_u(al) | -2212217395085312
	goto n
P:
	aM = 9221120237041090560
	goto Q
t:
	bE = 0
	aj = Fn2518(m, bE, 4)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	O = aj + bF
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(g, float64(0))
	if uint64(aN) < 4294967296 {
		goto as
	}
	ak = 2
at:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	al = aj
	goto ar
as:
	ak = 1
	goto at
R:
	aO = -2243003720663040
	goto S
T:
	bL = Fn2540(m, ap, an)
	a = m.M
	r = bL
	goto U
h:
	B = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
au:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
av:
	B = base.I64_extend_i32_u(at) | -2212217395085312
	goto o
W:
	aV = 9221120237041090560
	goto X
u:
	bM = 0
	ar = Fn2518(m, bM, 4)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ar + bN
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto aw
	}
	as = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	at = ar
	goto av
aw:
	as = 1
	goto ax
Y:
	aX = -2243003720663040
	goto Z
i:
	C = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto p
aa:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
az:
	C = base.I64_extend_i32_u(ay) | -2212217395085312
	goto p
ab:
	a1 = 9221120237041090560
	goto ac
v:
	bQ = 0
	aw = Fn2518(m, bQ, 4)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aw + bR
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(i, float64(0))
	if uint64(a2) < 4294967296 {
		goto aA
	}
	ax = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	ay = aw
	goto az
aA:
	ax = 1
	goto aB
ad:
	a3 = -2243003720663040
	goto ae
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aj, a, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, r int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7 int32
	var c, a8, a9, s, e, ba, bb, h, bc, bd, be, t, bf, bg, u, v int64
	var bh, bi, bj, bk, bl, bm, bn, bo, w, bp, bq, x, br, bs, bt, y int64
	var bu, bv, z, A, bw, bx, by, bz, bA, bB, bC, bD, B, C, bE, bF int64
	var bG, bH, D, E, k, F, bI, bJ, bK, bL, bM, bN, bO, bP, G, H int64
	var bQ, bR, bS, bT, bU, bV, l, I, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var J, K, L, N, b4, b5, b6, b7, b8, b9, ca, cb, O, P, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, Q, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, q, cw, cx, cy, f, cz, cA, cB, cC, n, R int64
	var d, i, cD, S, T, cE, U, V, W, X, Y, Z, aa, cF, cG, ab float64
	var ac, j, ad, ae, af, ag, ah, g, ai, o float64
	_ = aW
	aj = m.G0
	a = aj - 3024
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ak-(a+976)) < 131073 {
		goto i
	}
	Fn937(m, a+976)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	c = 0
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
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = c
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	s = 1
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a8
	e = s
	d = float64(0)
j:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bb
	Fn2649(m, a+800, a+704, 96808, 1222064)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	i = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = i
	bc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bd
	Fn2649(m, a+800, a+688, 72472, 1222136)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if be != 1 {
		goto k
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.F64_ne(cD, float64(1)) != 0 {
		goto k
	}
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto t
	}
	S = *(*float64)(unsafe.Add(b, uint32(l2)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto l
	}
m:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bR
	Fn2649(m, a+928, a+544, 72752, 1222568)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bV
	Fn2649(m, a+800, a+528, 98264, 1222640)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = l
	if 1 < uint64(l+-1) {
		goto u
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+896))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto d
	}
n:
	aP = *(*int32)(unsafe.Add(b, uint32(a)+920))
	if aP == 0 {
		goto v
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b1
	Fn1565(m, a+800, a+496, 98224, a+480, 1222712, 1)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b3
	J = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = K
	Fn2649(m, a+832, a+464, 95728, 1222784)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = L
	N = 4679735892582072320
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = L
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b7
	Fn1716(m, a+768, a+448, a+432, a+416)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b9
	p = 0
	aT = Fn2630(m, a+400, p, p)
	b = m.M
	if aT == p {
		goto c
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cb
	Fn2649(m, a+816, a+384, 93152, 1222856)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = 4679735892582072320
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = P
	cc = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cf
	Fn1716(m, a+800, a+368, a+352, a+336)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	aW = base.B2i32(1 < uint64(h+-1))
	if 1 < uint64(h+-1) {
		goto w
	}
	aa = float64(0)
	if base.F64_gt(i, aa)|base.F64_lt(i, aa) == 1 {
		goto o
	}
	f = e
	g = d
b:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cA
	if 1 < uint64(h+-1) {
		goto x
	}
	ai = float64(0)
	if base.F64_gt(i, ai)|base.F64_lt(i, ai) == 1 {
		e = f
		d = g
		goto j
	}
	n = f
	o = g
e:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = n
	*(*float64)(unsafe.Add(b, uint32(l1))) = o
	R = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = R
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = R
	m.G0 = a + 3024
	return
a:
	return
v:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2538(m, 42, 67144)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2538(m, 42, 67144)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	G = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	goto c
f:
	D = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = D
	Fn2649(m, a+800, a+208, 98288, 1223216)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = k
	F = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	if 1 < uint64(k+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+880))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto g
	}
q:
	aJ = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if aJ == 0 {
		goto y
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bN
	Fn1565(m, a+800, a+176, 93136, a+160, 1223288, 1)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bP
	goto p
A:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2538(m, 42, 67144)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2538(m, 42, 67144)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2538(m, 42, 67144)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	Fn2538(m, 42, 67144)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bs
	Fn2649(m, a+800, a+320, 72472, 1222928)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	bt = *(*int64)(unsafe.Add(b, uint32(a)+808))
	cE = *(*float64)(unsafe.Add(b, uint32(a)+800))
	r = base.B2i32(bt == 1) & base.F64_eq(cE, float64(3))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(r)
	if r != 1 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(y+-1) {
		goto E
	}
	U = *(*float64)(unsafe.Add(b, uint32(l2)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto r
	}
	goto f
l:
	u = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	Fn2649(m, a+912, a+656, 72752, 1222208)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bi
	Fn2649(m, a+896, a+640, 98224, 1222280)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if ar == 0 {
		goto D
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bm
	Fn1565(m, a+880, a+624, 98264, a+608, 1222352, 1)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bo
	Fn2649(m, a+864, a+592, 72752, 1222424)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if au == 0 {
		goto C
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = w
	bp = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bq
	x = 4681487414605119488
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	Fn1565(m, a+848, a+576, 98224, a+560, 1222496, 1)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
t:
	if t == 0 {
		goto m
	}
	bf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bg
	ao = Fn2524(m, a+672)
	b = m.M
	if ao == 0 {
		goto m
	}
	goto l
r:
	z = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = z
	Fn2649(m, a+800, a+288, 93136, 1223000)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bx
	az = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if az == 0 {
		goto B
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bB
	Fn1565(m, a+800, a+272, 98288, a+256, 1223072, 1)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bD
	aB = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if aB == 0 {
		goto A
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = C
	bE = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = C
	Fn1565(m, a+800, a+240, 93136, a+224, 1223144, 1)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bH
	goto p
E:
	if y == 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	ax = Fn2524(m, a+304)
	b = m.M
	if ax == 0 {
		goto f
	}
	goto r
g:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 0
	goto q
z:
	if k == 0 {
		goto g
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bJ
	aI = Fn2524(m, a+192)
	b = m.M
	if aI != 0 {
		goto q
	}
	goto g
d:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = 0
	goto n
u:
	if l == 0 {
		goto d
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bX
	aO = Fn2524(m, a+512)
	b = m.M
	if aO != 0 {
		goto n
	}
	goto d
o:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cj
	Fn2649(m, a+800, a+128, 72472, 1223360)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if ck != 1 {
		f = e
		g = d
		goto b
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.F64_ne(cF, float64(8)) != 0 {
		f = e
		g = d
		goto b
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cm
	Fn2649(m, a+800, a+112, 73696, 1223432)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = cG
	Q = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	cn = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cn
	a0 = Fn2630(m, a+96, 93840, 2)
	b = m.M
	if a0 == 0 {
		goto F
	}
	if base.F64_eq(d, float64(0)) != 0 {
		n = e
		o = d
		goto e
	}
	ah = base.F64_add(d, float64(-1))
G:
	f = 1
	g = ah
	goto b
w:
	if h == 0 {
		f = e
		g = d
		goto b
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ch
	aX = Fn2524(m, a+144)
	b = m.M
	if aX == 0 {
		f = e
		g = d
		goto b
	}
	goto o
F:
	co = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cp
	ab = float64(0)
	a1 = Fn2630(m, a+80, 69488, 1)
	b = m.M
	if a1 != 0 {
		j = ab
		goto s
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	a2 = Fn2630(m, a+64, 93816, 2)
	b = m.M
	if a2 != 0 {
		j = ab
		goto s
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ct
	a3 = Fn2630(m, a+48, 93824, 2)
	b = m.M
	if a3 != 0 {
		goto H
	}
	ac = float64(1)
I:
	j = ac
s:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = j
	ad = float64(0)
	if base.F64_gt(j, ad)|base.F64_lt(j, ad) != 1 {
		goto J
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cv
	a4 = Fn2630(m, a+32, 93808, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 2
	if a4 != 0 {
		goto K
	}
	ae = float64(1)
L:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = ae
J:
	q = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = q
	cw = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cw
	if 1 < uint64(q+-1) {
		goto M
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto h
	}
	f = e
	g = d
	goto b
H:
	ac = float64(0)
	goto I
K:
	ae = float64(0)
	goto L
h:
	ah = base.F64_add(d, float64(1))
	goto G
M:
	if q == 0 {
		goto h
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cy
	a5 = Fn2524(m, a+16)
	b = m.M
	if a5 != 0 {
		f = e
		g = d
		goto b
	}
	goto h
x:
	if h == 0 {
		n = f
		o = g
		goto e
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = cC
	a6 = Fn2524(m, a)
	b = m.M
	if a6 != 0 {
		e = f
		d = g
		goto j
	}
	n = f
	o = g
	goto e
}
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bx, b, by, bz, ah, G, bA, bB, bC, bD, ai, bE, H, bF, bG, bH int32
	var aj, bI, ak, al, I, u, bJ, bK, bL, bM, v, bN, bO, w, am, an int32
	var ao, ap, f, p, aq, x, bP, bQ, bR, bS, bT, bU, y, bV, bW, bX int32
	var bY, bZ, b0, b1, ar, J, z, K, b2, as, L, N, O, at, P, g int32
	var h, Q, b3, b4, b5, au, b6, b7, b8, b9, ca, cb, cc, av, cd, ce int32
	var cf, cg, n, ch, c, aw, ax, ci, R, cj, ay, az, aA, j, ck, cl int32
	var cm, aB, cn, co, cp, cq, cr, aC, A, cs, ct, cu, aD, cv, cw, q int32
	var cx, aE, aF, cy, aG, aH, cz, aI, aJ, S, B, cA, cB, cC, cD, C int32
	var cE, cF, D, aK, aL, aM, e, cG, aN, cH, cI, i, cJ, r, T, aO int32
	var U, cK, cL, cM, V, W, X, cN, cO, aP, aQ, cP, cQ, Y, Z, aa int32
	var d, aR, aS, aT, cR, cS, cT, cU, aU, aV, cV, cW, cX, aW, cY, cZ int64
	var c0, c1, aX, c2, c3, aY, c4, c5, aZ, a0, c6, c7, c8, ab, a1, a2 int64
	var c9, da, a3, a4, a5, db, dc, dd, de, df, dg, dh, a6, k, a7, a8 int64
	var di, dj, dk, dl, dm, dn, a9, do, dp, dq, E, dr, ds, dt, s, ba int64
	var du, dv, dw, l, dx, ac, bb, dy, dz, ad, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, bc, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ae, bd, ej, ek, el, em, en, eo int64
	var ep, eq, be, bf, er, bg, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC int64
	var bh, bi, bj, eD, bk, eE, F, bl, eF, eG, bm, af, eH, eI, bn, bo float64
	var eJ, eK, bp, bq, o, br, t, eL, bs, eM, eN, bt, eO, ag, eP, eQ float64
	var bu, eR, bv, eS, eT, bw, eU, eV, eW, eX float64
	_, _ = bR, bY
	bx = m.G0
	b = bx - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(by-(b+896)) < 131073 {
		goto l
	}
	Fn937(m, b+896)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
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
	bh = *(*float64)(unsafe.Add(a, uint32(l6)))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aR == d {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4607182418800017408
y:
	G = base.I32_wrap_i64(aR)
	if G < 6 {
		goto g
	}
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0) != 0 {
		goto g
	}
	if G|128 == 195 {
		goto g
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aS
	aT = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	Fn1161(m, b+864, b+640, b+624)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
z:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cW
	Fn1202(m, b+768, b+608, b+592)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	eD = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bk = eD
	aW = cX
A:
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cZ
	Fn2649(m, b+880, b+576, 69416, 1316672)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bD == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4607182418800017408
	bl = float64(1)
C:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c1
	Fn2649(m, b+848, b+560, 69416, 1316744)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if H < 6 {
		goto h
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eF) == 0) != 0 {
		goto h
	}
	if H|128 == 195 {
		goto h
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aX
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c3
	aY = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	Fn1161(m, b+832, b+544, b+528)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
D:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c7
	Fn1202(m, b+768, b+512, b+496)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bm = bl
	af = eG
	ab = c8
E:
	a1 = 4679506644407681024
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	Fn1124(m, b+768, b+480, b+464)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(eH, float64(0)) != 0 {
		goto F
	}
	aj = b + 768
	bI = 2
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[4]))))
	I = ak * 12
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	if uint32(bJ) <= uint32(u) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5]))) = u + al
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	bL = 7
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(u)>>4)))) = uint8(bL)
	v = u
H:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(v)
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	w = bO + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bN)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	am = v + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto I
	}
	ao = an
J:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ao
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a4
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l6))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a5
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = db
	ap = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if base.I32_wrap_i64(a5) != 7 {
		y = ap
		goto i
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+880))
	p = base.I32_trunc_sat_f64_u(eI)
	aq = f + p
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+6)))
	if x == 0 {
		y = p
		goto i
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	bP = Fn1192(m, b+448)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		y = p
		goto i
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*int32)(unsafe.Add(a, _consts[9]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bS+bT+x*24)+22)))
	if bU == 0 {
		goto K
	}
	y = p
i:
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = df
	Fn1039(m, b+768, b+432)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dh
	bn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bW = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bn))))
	bo = bn
	ar = ap
	J = y
	z = 65536
	K = bW
L:
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if K == 0 {
		q = f
		goto m
	}
	as = f + J
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	L = f + base.I32_trunc_sat_f64_u(bo)
	eJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = base.I32_trunc_sat_f64_u(eJ)
	O = f + N
	eK = *(*float64)(unsafe.Add(a, uint32(l6)))
	at = base.I32_wrap_i64(a6)
	P = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	g = ar + f + 9
	h = 0
	Q = f
M:
	if z != 65536 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(b3) <= uint32(h) {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(b4) <= uint32(h) {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Q+b5)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
k:
	di = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dj
P:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(as)+6)))
	if z == b8 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if b9 != 7 {
		goto Q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	if ca == b2 {
		goto d
	}
Q:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dn
	Fn1557(m, b+688, b+416, b+400)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(a9+-1) {
		goto R
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto d
	}
c:
	aD = h + 1
	if K != aD {
		g = g + 12
		h = aD
		Q = Q + 8
		goto M
	}
	q = f
m:
	eh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ei
	Fn2649(m, b+768, b+64, 69560, 1316816)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bd
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l5))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	aE = q + l1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	bv = *(*float64)(unsafe.Add(a, uint32(aE)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ek
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = base.I64_extend_i32_u(aF) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	if base.I32_wrap_i64(ae) != 0 {
		goto n
	}
	eS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(eS) != 0 {
		goto n
	}
	aG = 7
	bw = float64(0)
S:
	el = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = em
	aH = b + 768
	cz = 5
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[4]))))
	S = aI * 12
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	if uint32(cA) <= uint32(B) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))) = B + aJ
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = 7
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(B)>>4)))) = uint8(cC)
	C = B
U:
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_convert_i32_u(C)
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	D = cF + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(cz)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cE)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	aK = C + 16
	aL = 2147483647
	if uint32(aK) < uint32(aL) {
		goto V
	}
	aM = aL
W:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aM
	en = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eo
	eU = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = q + base.I32_trunc_sat_f64_u(eU)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bv
	eV = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = eV
	ep = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = af
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ep)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bw
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aG)
	eW = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eW
	eq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(eq)
	cG = 5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cG)
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	if aN != 0 {
		goto X
	}
	cH = 0
	cI = m.G0
	i = cI - 32
	m.G0 = i
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[13])))
	T = Fn2609(m, r, r)
	a = m.M
	aO = r << 3
	if aO == cH {
		goto Y
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, uint32(U+T)+4))
	base.MemoryCopy(m, U+cK, U+106216, aO)
Y:
	if r < 1 {
		goto Z
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	V = 106216
	W = cL
	X = cM
aa:
	be = *(*int64)(unsafe.Add(a, uint32(X+V)))
	if be&-8796093022208 != -1618481116086272 {
		aP = X
		goto ab
	}
	cN = Fn2618(m, base.I32_wrap_i64(be))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(cN)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bf
	er = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = er
	Fn2615(m, T, W, i)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = cO
ab:
	aQ = W + 1
	if r != aQ {
		V = V + 8
		W = aQ
		X = aP
		goto aa
	}
Z:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(T)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	es = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eu
	Fn1490(m, b+768, b+48, 1068992, b+32)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 0 {
		goto ad
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	Y = b + 16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z < 6 {
		goto o
	}
	if Z&2147483519 == 67 {
		goto o
	}
	eX = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eX) != 0) != 0 {
		aa = Y
		goto ae
	}
o:
	aa = b
ae:
	ez = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eA
af:
	m.G0 = b + 2944
	return
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	bi = float64(0)
	ah = base.I32_trunc_sat_f64_u(bh)
	if ah != 0 {
		goto ag
	}
	bj = bi
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bj
	if ah != 0 {
		goto y
	}
	bk = bi
	aW = 7
	goto A
ag:
	bj = float64(1)
	goto ah
g:
	cT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cU
	goto z
B:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	eE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ai = base.I32_trunc_sat_f64_u(eE)
	if ai != 0 {
		goto ai
	}
	F = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = F
	if ai == 0 {
		bm = F
		af = bk
		ab = aW
		goto E
	}
	bl = F
	goto C
ai:
	F = float64(1)
	goto aj
h:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c5
	goto D
F:
	ef = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eg
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	q = cw
	goto m
G:
	bM = Fn2540(m, al, 7)
	a = m.M
	v = bM
	goto H
I:
	ao = am
	goto J
K:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+b0+x*24)+8))
	bo = bm
	ar = b1 + 8
	J = p
	z = x
	K = bX
	goto L
ak:
	Fn2538(m, 42, 67144)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	goto k
N:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if b6&4 == 0 {
		goto c
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a7 == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a7
	b7 = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(b7)
	goto P
O:
	if k&4398046511104 != 0 {
		au = b + 768
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
d:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	E = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	o = *(*float64)(unsafe.Add(a, uint32(b)+848))
	av = Fn2630(m, b+368, 69416, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	if av != 0 {
		goto al
	}
	br = float64(1)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = br
	if av != 0 {
		goto c
	}
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	t = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if P == 72 {
		goto an
	}
	if P != 7 {
		goto ao
	}
	if J != N {
		goto b
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(as)+6)))
	if z != cd {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if ce != base.I32_trunc_sat_f64_u(o) {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(E) != cf {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if cg&1 != 0 {
		goto b
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	n = b + 816
	ch = m.G0
	c = ch - 48
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	eL = *(*float64)(unsafe.Add(a, uint32(b+304)))
	ax = aw + base.I32_trunc_sat_f64_u(eL)
	ci = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	R = aw + ci
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+6)))
	if cj != 0 {
		goto ap
	}
	ay = R + h*20
	bs = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+17)))
	if s != 58 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	Fn2628(m, c+32, c)
	a = m.M
	du = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = dv
p:
	m.G0 = c + 48
ar:
	if dr != 1 {
		goto as
	}
	if at == 72 {
		goto at
	}
	if at != 0 {
		goto au
	}
	Fn2538(m, 42, 67144)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if a9 == 0 {
		goto c
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dp
	cc = Fn2524(m, b+384)
	a = m.M
	if cc == 0 {
		goto c
	}
	goto d
al:
	br = float64(0)
	goto am
e:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dR
	goto ar
b:
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	Fn1717(m, b+768, b+288, b+272)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dP
	goto e
ao:
	if P&-129 != 67 {
		goto b
	}
	if E != 1 {
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dH
	Fn1120(m, b+768, b+256, b+240)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dJ
	goto e
an:
	if E != 1 {
		goto b
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(o)
av:
	if 2147483646 < uint32(j) {
		goto r
	}
	if base.F64_ne(o, base.F64_convert_i32_u(j)) != 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(ck) <= uint32(j) {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cl) <= uint32(j) {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cm+j<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto aw
	}
	ag = base.F64_reinterpret_i64(l)
	ad = 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ag
	goto e
ap:
	az = h << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(R+h+az&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dw
	eM = *(*float64)(unsafe.Add(a, uint32(R+az+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = eM
	goto p
aq:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(n))) = bs
	goto p
q:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ax
	}
	aA = 0
ay:
	j = aA
	goto av
ax:
	aA = -1
	goto ay
r:
	dA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	Fn1717(m, b+800, b+352, b+336)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(N)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	dy = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	Fn1617(m, b+768, b+320, j)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ag = eO
	ad = dz
	goto s
aw:
	if l&4398046511104 == 0 {
		goto az
	}
	aB = b + 768
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bt = eN
	ac = dx
aA:
	if base.I32_wrap_i64(ac) != 0 {
		ag = bt
		ad = ac
		goto s
	}
	goto f
az:
	bt = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	ac = int64(uint64(l)>>43) & 255
	goto aA
as:
	if a6&4294967295 == 0 {
		goto ak
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ed
	Fn1160(m, b+768, b+224, b+208, b+192)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ee
	eR = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = eR
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bu
	goto c
u:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bu = eQ
	bc = d7
	goto t
au:
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	Fn1160(m, b+768, b+112, b+96, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto u
at:
	if base.F64_gt(t, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto v
	}
	A = base.I32_trunc_sat_f64_u(t)
aB:
	if 2147483646 < uint32(A) {
		goto w
	}
	if base.F64_ne(t, base.F64_convert_i32_u(A)) != 0 {
		goto w
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	Fn2615(m, base.I32_trunc_sat_f64_u(eK), A, b+128)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bu = eP
	bc = dU
	goto t
v:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aC
	}
	aC = 0
aD:
	A = aC
	goto aB
aC:
	aC = -1
	goto aD
w:
	dV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d0
	Fn1160(m, b+768, b+176, b+160, b+144)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto u
n:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	eT = *(*float64)(unsafe.Add(a, uint32(l5)))
	aG = cy
	bw = eT
	goto S
T:
	cD = Fn2540(m, aJ, 7)
	a = m.M
	C = cD
	goto U
V:
	aM = aK
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aN)
	goto ac
ad:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
	goto af
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cY, b, cZ, c0, e, f, W, c1, X, c2, c3, c4, c5, aG, aH, aI int32
	var Y, A, c6, c7, c8, u, B, aJ, c9, aK, da, Z, aL, aM, db, dc int32
	var aN, dd, de, df, aO, aP, aa, C, dg, dh, di, dj, q, dk, aQ, D int32
	var aR, aS, dl, aT, dm, ab, aU, aV, dn, do, aW, dp, dq, aX, dr, aY int32
	var aZ, ds, dt, du, a0, dv, a1, a2, dw, dx, dy, dz, dA, dB, dC, v int32
	var ac, dD, c, a3, dE, a4, ad, dF, dG, dH, dI, dJ, dK, dL, a5, dM int32
	var a6, a7, ae, E, dN, dO, dP, dQ, F, dR, dS, G, a8, a9, ba, dT int32
	var dU, dV, bb, dW, af, bc, bd, dX, be, dY, ag, bf, bg, dZ, d0, d1 int32
	var d2, bh, d3, bi, bj, ah, H, d4, d5, d6, d7, I, d8, d9, J, bk int32
	var bl, bm, r, ea, bn, eb, ec, l, ed, w, ai, bo, aj, ee, ef, eg int32
	var ak, al, am, eh, ei, bp, bq, ej, ek, br, el, bs, bt, an, K, em int32
	var en, eo, ep, L, eq, er, N, bu, bv, bw, s, es, bx, et, eu, n int32
	var ev, x, ao, by, ap, ew, ex, ey, aq, ar, as, ez, eA, bz, bA, eB int32
	var bB, bC, bD, at, O, eC, eD, eE, y, P, bE, eF, bF, eG, au, bG int32
	var bH, eH, eI, bI, eJ, eK, bJ, eL, bK, bL, av, Q, eM, eN, eO, eP int32
	var R, eQ, eR, S, bM, bN, bO, t, eS, bP, eT, eU, o, eV, z, aw int32
	var bQ, ax, eW, eX, eY, ay, az, aA, eZ, e0, bR, bS, e1, e2, e3 int32
	var d, e4, e5, e6, e7, bT, e8, e9, bU, fa, fb, fc, fd, fe, ff, fg int64
	var bV, bW, bX, bY, bZ, T, b0, b1, fh, fi, fj, fk, fl, fm, fn, b2 int64
	var b3, b4, fo, fp, fq, fr, fs, ft, fu, fv, fw, b5, b6, b7, b8, b9 int64
	var U, ca, fx, fy, fz, fA, cb, fB, fC, cc, cd, fD, fE, fF, fG, aB int64
	var fH, fI, ce, cf, fJ, fK, fL, fM, cg, fN, ch, p, ci, cj, ck, cl int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, cm, cn, co, cp, cq, aC, cr, cs int64
	var ct, cu, cv, aD, cw, cx, fW, fX, fY, fZ, f0, f1, f2, f3, f4, cy int64
	var cz, f5, cA, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, cB, cC, gg int64
	var cD, gh, gi, gj, gk, gl, cE, cF, cG, cH, cI, V, cJ, cK, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, cL, cM, gw, cN, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, cO int64
	var aE, cP, cQ, aF, cR, cS, gG, g, gH, h, cT, gI, gJ, cU, cV, gK float64
	var gL, gM, cW, cX, i, j, gN, gO, gP, gQ, gR, gS, gT, gU, k, gV float64
	var gW, gX, gY float64
	cY = m.G0
	b = cY - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+1008)) < 131073 {
		goto k
	}
	Fn937(m, b+1008)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1008)))
	aE = *(*float64)(unsafe.Add(a, uint32(f)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto D
	}
	cP = float64(0)
	if base.F64_gt(aE, cP)|base.F64_lt(aE, cP) == 1 {
		goto l
	}
m:
	gI = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+1000)) = gI
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+1008)) = uint8(cb)
	if uint32(base.I32_wrap_i64(cb)) < 3 {
		goto b
	}
	du = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a0 == du {
		goto b
	}
	if uint32(l1) < uint32(a0) {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, _consts[16]))
	a1 = int32(uint32(l1) >> 5)
	a2 = dv + a1&134217472 + a1&224
	fB = *(*int64)(unsafe.Add(a, uint32(a2)))
	fC = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if fB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fC^-1) == 0 {
		goto b
	}
E:
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(l1)>>9)))) = uint8(dx)
b:
	cc = 4681258716186542080
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	Fn806(m, b+3072, l1, b+472, b+456)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fG
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aB != 72 {
		goto F
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gJ))))
	cV = base.F64_convert_i32_u(dz)
G:
	if base.F64_gt(cV, float64(0)) != 0 {
		goto n
	}
c:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
	m.G0 = b + 3088
	return
a:
	return
l:
	cQ = base.F64_convert_i32_u(l1)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	aF = *(*float64)(unsafe.Add(a, uint32(f)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(X) & 255
	if 1 < uint32((X+-1)&255) {
		goto H
	}
	cR = float64(0)
	if base.F64_gt(aF, cR)|base.F64_lt(aF, cR) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cQ
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[4]))))
	aa = aO * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	if uint32(dg) <= uint32(C) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = C + aP
	dh = *(*int32)(unsafe.Add(a, _consts[7]))
	di = 72
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(C)>>4)))) = uint8(di)
	q = C
J:
	dk = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aQ + q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aR = q + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fw
	aS = b + 488
	h = *(*float64)(unsafe.Add(a, uint32(aS)))
	b5 = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto e
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	b7 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(b7) {
		goto L
	}
	b8 = b7
M:
	U = b8
q:
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = do + q
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	if U == 0 {
		goto N
	}
	ca = U
O:
	*(*int64)(unsafe.Add(a, uint32(aW+dn)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(e+q))) = 1
	cT = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cT
	*(*float64)(unsafe.Add(a, uint32(f)+1016)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	dp = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+1024)) = uint8(dp)
	dq = 0
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	if aX == dq {
		goto r
	}
	if uint32(l1) < uint32(aX) {
		goto P
	}
	dr = *(*int32)(unsafe.Add(a, _consts[16]))
	aY = int32(uint32(l1) >> 5)
	aZ = dr + aY&134217472 + aY&224
	fx = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fy = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if fx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fy^-1) == 0 {
		goto r
	}
P:
	ds = *(*int32)(unsafe.Add(a, _consts[15]))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(l1)>>9)))) = uint8(dt)
r:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fA
	goto b
D:
	if W&255 == 0 {
		goto m
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	c1 = Fn2524(m, b+696)
	a = m.M
	if c1 == 0 {
		goto m
	}
	goto l
o:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cQ
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1024)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	cS = *(*float64)(unsafe.Add(a, uint32(f)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cS
	if bT != 72 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cS))+12))
	if c3 == 0 {
		goto R
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e9
	Fn2649(m, b+3072, b+600, 67336, 1169648)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = gG
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	fa = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fe
	Fn1716(m, b+928, b+584, b+568, b+552)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
S:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fn
T:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fu
	goto b
H:
	if X&255 == 0 {
		goto p
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e7
	c2 = Fn2524(m, b+680)
	a = m.M
	if c2 == 0 {
		goto p
	}
	goto o
Q:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	Fn2649(m, b+3072, b+664, 67336, 1470464)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gH
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	fo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fs
	Fn1716(m, b+944, b+648, b+632, b+616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto T
R:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aH = 72
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[4]))))
	Y = aG * 12
	A = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	if uint32(c6) <= uint32(A) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = A + aI
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(A)>>4)))) = uint8(aH)
	u = A
V:
	B = e + u
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	aJ = b + 536
	g = *(*float64)(unsafe.Add(a, uint32(aJ)))
	bV = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	bW = bV + -1
	if 3 < uint64(bW) {
		goto f
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto W
	}
	bX = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bX) {
		goto X
	}
	bY = bX
Y:
	T = bY
s:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = dc + u
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	if T == 0 {
		goto Z
	}
	b0 = T
aa:
	*(*int64)(unsafe.Add(a, uint32(aN+db)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(u)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	fh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fj
	Fn1170(m, b+3072, b+520, b+504)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fl
	goto S
U:
	c8 = Fn2540(m, aI, aH)
	a = m.M
	u = c8
	goto V
f:
	T = bV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
W:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ab:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	aM = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ac:
	T = base.I64_extend_i32_u(aM) | -2212217395085312
	goto s
X:
	bY = 9221120237041090560
	goto Y
t:
	c9 = 0
	aK = Fn2518(m, c9, 4)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aK + da
	bZ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.F64_lt(g, float64(0))
	if uint64(bZ) < 4294967296 {
		goto ad
	}
	aL = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aL
	aM = aK
	goto ac
ad:
	aL = 1
	goto ae
Z:
	b0 = -2243003720663040
	goto aa
I:
	dj = Fn2540(m, aP, 72)
	a = m.M
	q = dj
	goto J
e:
	U = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
K:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	aV = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ag:
	U = base.I64_extend_i32_u(aV) | -2212217395085312
	goto q
L:
	b8 = 9221120237041090560
	goto M
u:
	dl = 0
	aT = Fn2518(m, dl, 4)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aT + dm
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(h, float64(0))
	if uint64(b9) < 4294967296 {
		goto ah
	}
	aU = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aU
	aV = aT
	goto ag
ah:
	aU = 1
	goto ai
N:
	ca = -2243003720663040
	goto O
g:
	Fn2538(m, 42, 67392)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = *(*float64)(unsafe.Add(a, uint32(f)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = gK
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	fN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fN
	v = b + 816
	ac = b + 392
	dD = m.G0
	c = dD - 48
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if a3 == 6 {
		goto aj
	}
	if a3 != 33 {
		goto ak
	}
	dE = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	gL = *(*float64)(unsafe.Add(a, uint32(ac)))
	ad = a4 + base.I32_trunc_sat_f64_u(gL)
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dF == dE {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dG != 0 {
		goto am
	}
al:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ch
d:
	cj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(c))) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cj
	Fn1255(m, v, c)
	a = m.M
v:
	m.G0 = c + 48
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(cl+-1) {
		goto an
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto w
	}
	goto g
ao:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fM
	dB = Fn2643(m, b+424, b+408)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != -1 {
		goto c
	}
	goto n
F:
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fI
	Fn1724(m, b+3072, b+440)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = cU
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cf
	if ce != cf {
		goto ao
	}
	cV = cU
	goto G
aj:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	gM = *(*float64)(unsafe.Add(a, uint32(ac)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+base.I32_trunc_sat_f64_u(gM))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(dK)>>4) & 1)
	goto v
ak:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto v
am:
	dH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p = *(*int64)(unsafe.Add(a, uint32(a4+dH)))
	if p == 0 {
		ci = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ci
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ci
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2519(m, c+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
w:
	a5 = b + 976
	dM = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[4]))))
	ae = a6 * 12
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	if uint32(dN) <= uint32(E) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5]))) = E + a7
	dO = *(*int32)(unsafe.Add(a, _consts[7]))
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(E)>>4)))) = uint8(dP)
	F = E
aq:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(F)
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	G = dS + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(dM)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	a8 = F + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto ar
	}
	ba = a9
as:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ba
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fR
	Fn2649(m, b+960, b+360, 328, 1169720)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fV
	Fn1182(m, b+3072, b+344, b+328)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -536561674265472
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = -536561674259776
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cn = cm + -1
	if 3 < uint64(cn) {
		goto h
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto at
	}
	co = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(co) {
		goto au
	}
	cp = co
av:
	aC = cp
x:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto i
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aw
	}
	ct = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ct) {
		goto ax
	}
	cu = ct
ay:
	aD = cu
y:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	cw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	fW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cx
	Fn1752(m, l4, b+312, b+296, b+280, 5, b+776)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d0 != 72 {
		goto az
	}
	gN = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gN))+12))
	if d1 == 0 {
		goto aA
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	Fn2649(m, b+3072, b+168, 67336, 1169792)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f0
	gO = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = gO
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f2
	gP = *(*float64)(unsafe.Add(a, uint32(l4)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bh = b + 880
	d3 = 2
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[4]))))
	ah = bi * 12
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	if uint32(d4) <= uint32(H) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5]))) = H + bj
	d5 = *(*int32)(unsafe.Add(a, _consts[7]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(H)>>4)))) = uint8(d6)
	I = H
aC:
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_convert_i32_u(I)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = d9 + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	bk = I + 16
	bl = 2147483647
	if uint32(bk) < uint32(bl) {
		goto aD
	}
	bm = bl
aE:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bm
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	r = e + base.I32_trunc_sat_f64_u(gQ)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(f3)
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(f4)
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = gP
	gR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = gR
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ea)
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if bn != 0 {
		goto aF
	}
	eb = 0
	ec = m.G0
	l = ec - 32
	m.G0 = l
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[21])))
	ai = Fn2609(m, w, w)
	a = m.M
	bo = w << 3
	if bo == eb {
		goto aG
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = *(*int32)(unsafe.Add(a, uint32(aj+ai)+4))
	base.MemoryCopy(m, aj+ee, aj+94944, bo)
aG:
	if w < 1 {
		goto aH
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = 94944
	al = ef
	am = eg
aI:
	cy = *(*int64)(unsafe.Add(a, uint32(am+ak)))
	if cy&-8796093022208 != -1618481116086272 {
		bp = am
		goto aJ
	}
	eh = Fn2618(m, base.I32_wrap_i64(cy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(eh)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cz
	f5 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = f5
	Fn2615(m, ai, al, l)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = ei
aJ:
	bq = al + 1
	if w != bq {
		ak = ak + 8
		al = bq
		am = bp
		goto aI
	}
aH:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(ai)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	Fn1490(m, b+3072, b+152, 1060712, b+136)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
aK:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gb
	Fn1716(m, b+3072, b+120, b+104, b+88)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
an:
	if cl == 0 {
		goto g
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fP
	dL = Fn2524(m, b+376)
	a = m.M
	if dL == 0 {
		goto g
	}
	goto w
ap:
	dQ = Fn2540(m, a7, 7)
	a = m.M
	F = dQ
	goto aq
ar:
	ba = a8
	goto as
h:
	aC = cm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto x
at:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
aL:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aM:
	aC = base.I64_extend_i32_u(bd) | -2212217395085312
	goto x
au:
	cp = 9221120237041090560
	goto av
z:
	dV = 0
	bb = Fn2518(m, dV, 4)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bb + dW
	cq = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(i, float64(0))
	if uint64(cq) < 4294967296 {
		goto aN
	}
	bc = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bc
	bd = bb
	goto aM
aN:
	bc = 1
	goto aO
i:
	aD = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto y
aw:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
aP:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aQ:
	aD = base.I64_extend_i32_u(bg) | -2212217395085312
	goto y
ax:
	cu = 9221120237041090560
	goto ay
A:
	dX = 0
	be = Fn2518(m, dX, 4)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = be + dY
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(j, float64(0))
	if uint64(cv) < 4294967296 {
		goto aR
	}
	bf = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bf
	bg = be
	goto aQ
aR:
	bf = 1
	goto aS
az:
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gr
	Fn2649(m, b+3072, b+264, 67336, 1470536)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gs
	gV = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gV
	gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gu
	gW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bJ = b + 864
	eL = 2
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[4]))))
	av = bK * 12
	Q = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	eM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	if uint32(eM) <= uint32(Q) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5]))) = Q + bL
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	eO = 7
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(Q)>>4)))) = uint8(eO)
	R = Q
aU:
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bJ))) = base.F64_convert_i32_u(R)
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	S = eR + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(eL)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(eQ)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bM = R + 16
	bN = 2147483647
	if uint32(bM) < uint32(bN) {
		goto aV
	}
	bO = bN
aW:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bO
	gX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	t = e + base.I32_trunc_sat_f64_u(gX)
	gY = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = gY
	gv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = gW
	eS = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eS)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if bP != 0 {
		goto aX
	}
	eT = 0
	eU = m.G0
	o = eU - 32
	m.G0 = o
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[23])))
	aw = Fn2609(m, z, z)
	a = m.M
	bQ = z << 3
	if bQ == eT {
		goto aY
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = *(*int32)(unsafe.Add(a, uint32(ax+aw)+4))
	base.MemoryCopy(m, ax+eW, ax+112120, bQ)
aY:
	if z < 1 {
		goto aZ
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = 112120
	az = eX
	aA = eY
a0:
	cL = *(*int64)(unsafe.Add(a, uint32(aA+ay)))
	if cL&-8796093022208 != -1618481116086272 {
		bR = aA
		goto a1
	}
	eZ = Fn2618(m, base.I32_wrap_i64(cL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(eZ)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cM
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cM
	gw = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = gw
	Fn2615(m, aw, az, o)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = e0
a1:
	bS = az + 1
	if z != bS {
		ay = ay + 8
		az = bS
		aA = bR
		goto a0
	}
aZ:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(aw)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	gx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gz
	Fn1490(m, b+3072, b+248, 1169864, b+232)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
a2:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gC
	Fn1716(m, b+3072, b+216, b+200, b+184)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto c
aA:
	gS = *(*float64)(unsafe.Add(a, uint32(l4)))
	gT = *(*float64)(unsafe.Add(a, uint32(l3)))
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	br = b + 912
	el = 2
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[4]))))
	an = bs * 12
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	em = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	if uint32(em) <= uint32(K) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5]))) = K + bt
	en = *(*int32)(unsafe.Add(a, _consts[7]))
	eo = 7
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(K)>>4)))) = uint8(eo)
	L = K
a4:
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_convert_i32_u(L)
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	N = er + L
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(el)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(eq)
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 65536
	bu = L + 16
	bv = 2147483647
	if uint32(bu) < uint32(bv) {
		goto a5
	}
	bw = bv
a6:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bw
	gU = *(*float64)(unsafe.Add(a, uint32(b)+912))
	s = e + base.I32_trunc_sat_f64_u(gU)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gf)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = gT
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = gS
	es = 2
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(es)
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if bx != 0 {
		goto a7
	}
	et = 0
	eu = m.G0
	n = eu - 32
	m.G0 = n
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[25])))
	ao = Fn2609(m, x, x)
	a = m.M
	by = x << 3
	if by == et {
		goto a8
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	ew = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+ew, ap+94976, by)
a8:
	if x < 1 {
		goto a9
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 94976
	ar = ex
	as = ey
ba:
	cB = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if cB&-8796093022208 != -1618481116086272 {
		bz = as
		goto bb
	}
	ez = Fn2618(m, base.I32_wrap_i64(cB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(ez)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cC
	gg = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = gg
	Fn2615(m, ao, ar, n)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = eA
bb:
	bA = ar + 1
	if x != bA {
		aq = aq + 8
		ar = bA
		as = bz
		goto ba
	}
a9:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(ao)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	gh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gj
	Fn1490(m, b+3072, b+72, 1060784, b+56)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
bc:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bC = 72
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[4]))))
	at = bB * 12
	O = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5])))
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	if uint32(eC) <= uint32(O) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5]))) = O + bD
	eD = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(O)>>4)))) = uint8(bC)
	y = O
be:
	P = e + y
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	gk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	bE = b + 40
	k = *(*float64)(unsafe.Add(a, uint32(bE)))
	cE = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	cF = cE + -1
	if 3 < uint64(cF) {
		goto j
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bf
	}
	cG = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cG) {
		goto bg
	}
	cH = cG
bh:
	V = cH
B:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = eI + y
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	if V == 0 {
		goto bi
	}
	cJ = V
bj:
	*(*int64)(unsafe.Add(a, uint32(bI+eH)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(y)
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gm
	Fn1170(m, b+3072, b+24, b+8)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto c
aB:
	d7 = Fn2540(m, bj, 7)
	a = m.M
	I = d7
	goto aC
aD:
	bm = bk
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bn)
	goto aK
a3:
	ep = Fn2540(m, bt, 7)
	a = m.M
	L = ep
	goto a4
a5:
	bw = bu
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bx)
	goto bc
bd:
	eE = Fn2540(m, bD, bC)
	a = m.M
	y = eE
	goto be
j:
	V = cE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto B
bf:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
bk:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bl:
	V = base.I64_extend_i32_u(bH) | -2212217395085312
	goto B
bg:
	cH = 9221120237041090560
	goto bh
C:
	eF = 0
	bF = Fn2518(m, eF, 4)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	au = bF + eG
	cI = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(k, float64(0))
	if uint64(cI) < 4294967296 {
		goto bm
	}
	bG = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bG
	bH = bF
	goto bl
bm:
	bG = 1
	goto bn
bi:
	cJ = -2243003720663040
	goto bj
aT:
	eP = Fn2540(m, bL, 7)
	a = m.M
	R = eP
	goto aU
aV:
	bO = bM
	goto aW
aX:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bP)
	goto a2
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aU, b, aV, aW, aX, x, q, r, c, s, aY, aZ, a0, a1, a2, F int32
	var j, a3, a4, a5, G, a6, a7, a8, a9, y, ba, t, bb, bc, bd, be int32
	var H, bf, I, J, bg, bh, bi, bj, bk, bl, bm, bn, K, bo, L, N int32
	var bp, bq, br, bs, O, bt, P, Q, bu, bv, bw, bx, by, bz, bA, R int32
	var bB, S, T, bC, bD, bE, bF, U, bG, bH, bI, V, W, X, z, u int32
	var bJ, bK, bL, o, v, Y, bM, Z, bN, A, aa, ab, bO, bP, ac, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, ad, ae, af, bY, bZ, b0 int32
	var d, b1, b2, b3, ag, ah, b4, b5, b6, B, b7, b8, b9, ca, cb, k int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var ai, aj, cs, ak, ct, cu, cv, cw, cx, cy, cz, cA, cB, al, cC, cD int64
	var cE, l, cF, cG, am, an, ao, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, ap, cR, cS, cT, cU, cV, cW, aq, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, C, ar, as, at, au, c9, da, db, dc, av, aw int64
	var dd, de, df, dg, ax, ay, az, aA, aB, aC, aD, w, aE, i, aF, aG int64
	var aH, dh, aI, aJ, e, di, dj, dk, dl, dm, dn, do, dp, aK, dq, dr int64
	var ds, dt, du, aL, dv, dw, dx, dy, dz, dA, dB, dC, aM, aN int64
	var dD, f, g, dE, D, dF, dG, p, dH, dI, dJ, aO, dK, dL, aP, h float64
	var n, aQ, E, aR, aS, aT float64
	_, _ = aY, bb
	aU = m.G0
	b = aU - 5136
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+1040)) < 131073 {
		goto l
	}
	Fn937(m, b+1040)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	Fn2649(m, b+1008, b+688, 87592, 1144448)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b3
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	x = base.I32_trunc_sat_f64_u(dD)
	ah = ag & 4294967295
	if ah != 7 {
		goto C
	}
	if x == 0 {
		goto m
	}
C:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + x
	c = q + l1
	f = base.F64_convert_i32_u(l1)
	s = base.I32_wrap_i64(ah)
	aY = base.B2i32(s != 72)
	g = float64(0)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = g
	if s != 72 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	B = 1
	D = base.F64_convert_i32_u(aZ)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = D
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if b7 != 1 {
		goto n
	}
	if B != 1 {
		goto n
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.F64_lt(dF, D) != 0 {
		goto o
	}
m:
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dp
	Fn2649(m, b+3088, b+624, 87808, 1191464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dq
	if aK == 1 {
		ad = b + 1008
		goto G
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	Fn1035(m, b+3088, b+608)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ad = b + 3088
G:
	n = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
I:
	if af&13886 == 0 {
		goto p
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = du
	Fn2649(m, b+3088, b+592, 87640, 1191536)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aL
	*(*float64)(unsafe.Add(a, uint32(l3))) = aS
	if base.I32_wrap_i64(aL) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto p
	}
c:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dA
	Fn671(m, b+3088, l1, b+576, b+560, b+544)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	Fn2649(m, b+3088, b+528, 87608, 1191608)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aM
	*(*float64)(unsafe.Add(a, uint32(l3))) = aT
	if base.I32_wrap_i64(aM) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto c
	}
p:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 5136
	return
a:
	return
E:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	Fn1724(m, b+3088, b+672)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	B = b6
	D = dE
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = g
	if s != 72 {
		goto J
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(g)
K:
	if 2147483646 < uint32(j) {
		goto r
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a3) <= uint32(j) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a4) <= uint32(j) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(q+a5+j<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = k
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cs
	if base.I32_wrap_i64(aj) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(x)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	Fn1617(m, b+944, b+416, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
M:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cv
f:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cB
	y = l3
N:
	al = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	cC = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cC
	if base.I32_wrap_i64(al) != 7 {
		goto O
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		goto s
	}
O:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	Fn2649(m, b+976, b+400, 87584, 1144520)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if l != 1 {
		goto P
	}
	if base.F64_eq(p, float64(27)) != 0 {
		goto t
	}
	if base.F64_eq(p, float64(5)) != 0 {
		goto u
	}
	if base.F64_eq(p, float64(3)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(4)) != 0 {
		goto b
	}
g:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dl
	Fn2649(m, b+3088, b+288, 4488, 1144952)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dn
	y = b + 976
	goto N
n:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	a1 = Fn2643(m, b+656, b+640)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto m
	}
	goto o
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ai
	goto e
J:
	if s&-129 != 67 {
		goto Q
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	Fn1120(m, b+3088, b+480, b+464)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cl
	goto f
q:
	if base.F64_gt(g, float64(0)) != 0 {
		goto R
	}
	F = 0
S:
	j = F
	goto K
R:
	F = -1
	goto S
r:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	Fn1717(m, b+960, b+448, b+432)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
L:
	if k&4398046511104 != 0 {
		G = b + 3088
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
Q:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn1717(m, b+3088, b+512, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cr
	goto f
s:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	if bx != 7 {
		goto T
	}
	dK = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	if base.I32_trunc_sat_f64_u(dK) == 0 {
		goto U
	}
T:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c4
	Fn829(m, b+3088, l1, b+272, b+256, b+240)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(c)+4072)) = 0
	bA = 0
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	if R == bA {
		goto v
	}
	if uint32(l1) < uint32(R) {
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	S = int32(uint32(l1) >> 5)
	T = bB + S&134217472 + S&224
	c5 = *(*int64)(unsafe.Add(a, uint32(T)))
	c6 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if c5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(c6^-1) == 0 {
		goto v
	}
V:
	bC = *(*int32)(unsafe.Add(a, _consts[15]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(l1)>>9)))) = uint8(bD)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 0
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c8
	Fn2649(m, b+3088, b+224, 87624, 1191248)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ar
	as = C & 4294967295
	if as != 7 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	dL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	U = base.I32_trunc_sat_f64_u(dL)
	if U != 0 {
		goto X
	}
	aP = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aP
	if U != 0 {
		goto w
	}
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bH == 0 {
		goto aa
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn1565(m, b+3088, b+176, 4488, b+160, 1191392, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dg
	g = base.F64_add(g, float64(1))
	goto D
x:
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = aO
	goto s
y:
	aO = float64(0)
	goto x
u:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	Fn2649(m, b+3088, b+352, 87656, 1144736)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cW
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = dJ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto h
	}
	bs = 0
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	if O == bs {
		goto h
	}
	if uint32(l1) < uint32(O) {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, _consts[16]))
	P = int32(uint32(l1) >> 5)
	Q = bt + P&134217472 + P&224
	cX = *(*int64)(unsafe.Add(a, uint32(Q)))
	cY = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cY^-1) == 0 {
		goto h
	}
ab:
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(l1)>>9)))) = uint8(bv)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	goto y
t:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	Fn2649(m, b+3088, b+336, 69568, 1144592)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	if 33030144 <= uint32(b+3088) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+3088)) < 131073 {
		goto z
	}
	Fn937(m, b+3088)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
z:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	bl = Fn2630(m, b+320, 88064, 4)
	a = m.M
	if bl == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cQ
	Fn2649(m, b+3088, b+304, 87656, 1144664)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = dI
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto i
	}
	bn = 0
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	if K == bn {
		goto i
	}
	if uint32(l1) < uint32(K) {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	L = int32(uint32(l1) >> 5)
	N = bo + L&134217472 + L&224
	cR = *(*int64)(unsafe.Add(a, uint32(N)))
	cS = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if cR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cS^-1) == 0 {
		goto i
	}
ac:
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(l1)>>9)))) = uint8(bq)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	goto y
b:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cG
	Fn2649(m, b+3088, b+384, 87656, 1144808)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	Fn2649(m, b+3088, b+368, 72488, 1144880)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = dH
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto j
	}
	be = 0
	H = *(*int32)(unsafe.Add(a, _consts[14]))
	if H == be {
		goto j
	}
	if uint32(l1) < uint32(H) {
		goto ad
	}
	bf = *(*int32)(unsafe.Add(a, _consts[16]))
	I = int32(uint32(l1) >> 5)
	J = bf + I&134217472 + I&224
	cH = *(*int64)(unsafe.Add(a, uint32(J)))
	cI = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if cH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cI^-1) == 0 {
		goto j
	}
ad:
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(l1)>>9)))) = uint8(bh)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	aO = float64(1)
	goto x
P:
	t = base.I32_trunc_sat_f64_u(p)
	bb = base.B2i32(base.I32_wrap_i64(l) != 1)
	if base.I32_wrap_i64(l) != 1 {
		goto ae
	}
	if t == 27 {
		goto t
	}
ae:
	if base.I32_wrap_i64(l) != 1 {
		goto af
	}
	if t == 5 {
		goto u
	}
af:
	if base.I32_wrap_i64(l) != 1 {
		goto ag
	}
	if t == 3 {
		goto b
	}
ag:
	if base.I32_wrap_i64(l) != 1 {
		goto g
	}
	if t != 4 {
		goto g
	}
	goto b
aa:
	Fn2538(m, 42, 67144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2538(m, 42, 67144)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	V = 72
	W = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[4]))))
	z = W * 12
	u = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	if uint32(bJ) <= uint32(u) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5]))) = u + X
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(u)>>4)))) = uint8(V)
	o = u
aj:
	v = q + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	ax = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	Y = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(Y)))
	az = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ak
	}
	aB = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aB) {
		goto al
	}
	aC = aB
am:
	w = aC
A:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bP + o
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	if w == 0 {
		goto an
	}
	aE = w
ao:
	*(*int64)(unsafe.Add(a, uint32(ac+bO)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	aF = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(o)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	dh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	Fn831(m, b+3088, b+128, b+112, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aJ
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1018(m, b+784, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	Fn2536(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn1565(m, b+3088, b+208, 4488, b+192, 1191320, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	goto Z
W:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4607182418800017408
	if as == 0 {
		goto ah
	}
	goto w
X:
	aP = float64(1)
	goto Y
ai:
	bL = Fn2540(m, X, V)
	a = m.M
	o = bL
	goto aj
k:
	w = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto A
ak:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
ap:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aq:
	w = base.I64_extend_i32_u(ab) | -2212217395085312
	goto A
al:
	aC = 9221120237041090560
	goto am
B:
	bM = 0
	Z = Fn2518(m, bM, 4)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Z + bN
	aD = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(h, float64(0))
	if uint64(aD) < 4294967296 {
		goto ar
	}
	aa = 2
as:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	ab = Z
	goto aq
ar:
	aa = 1
	goto as
an:
	aE = -2243003720663040
	goto ao
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ae = 0
		goto at
	}
	aQ = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aQ)), n)
	if base.F64_lt(E, float64(0)) != 0 {
		goto au
	}
	aR = E
av:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
at:
	af = ae
	goto I
au:
	aR = base.F64_add(E, aQ)
	goto av
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, ai, aj, bG, bH, bI, ak, al, bJ, bK, am, U, V, x, an int32
	var bL, bM, ao, bN, ap, bO, aq, ar, as, bP, W, bQ, at, bR, y, q int32
	var bS, g, au, av, bT, G, z, r, bU, h, aw, ax, bV, H, A, s int32
	var bW, i, ay, az, bX, I, bY, B, t, bZ, j, aA, aB, b0, J, b1 int32
	var K, C, X, b2, e, aC, b3, aD, Y, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, D, u, ce, k, aE, aF, cf, L, cg, ch, E, v, ci int32
	var l, aG, aH, cj, N, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var aI, cv, aJ, aK, Z, O, cw, cx, cy, cz, P, cA, cB, Q, aL, aM int32
	var aN, cC, cD, R, cE, aO, cF, aa, aP, aQ, cG, cH, cI, cJ, cK, cL int32
	var aR, cM, cN, cO, cP, cQ, cR, w, cS, cT, d, aS, ab, cU, cV, cW int32
	var aT, cX, cY, cZ, c0, c1, c2, c3, c4, aU, aV, ac, aW, aX, c5, ad int32
	var c6, c7, c8 int32
	var c, c9, da, aY, db, dc, F, ae, aZ, dd, de, a0, df, dg, dh, di int64
	var dj, af, a1, dk, dl, a2, dm, dn, do, dp, dq, ag, a3, dr, ds, a4 int64
	var dt, du, dv, dw, dx, dy, dz, a5, a6, dA, dB, a7, dC, dD, dE, dF int64
	var dG, a8, dH, a9, o, ba, bb, bc, bd, dI, dJ, dK, dL, dM, dN, be int64
	var bf, dO, dP, dQ, dR, bg, bh, bi, bj, bk, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, bl, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bm, bn, bo, bp, bq int64
	var ah, br, bs, eE, eF, eG, eH, eI, eJ, eK, f, bt, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, bu, p, bv, bw, e9, fa, fb, fc, fd, bx, by, fe int64
	var ff, S, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, bz int64
	var bA, T, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG float64
	var fH, fI, bB, fJ, fK, fL, bC, bD, fM, fN, fO, fP, fQ, fR, fS, fT float64
	var n, fU, bE, fV, fW, fX float64
	_, _, _, _, _, _ = bI, bK, bL, bR, cs, c7
	bF = m.G0
	b = bF - 3664
	m.G0 = b
	ai = -1
	aj = 0
E:
	if ai == 1 {
		as = aj
		goto q
	}
	if 33030144 <= uint32(b+1616) {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bG-(b+1616)) < 131073 {
		goto r
	}
	Fn937(m, b+1616)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	bI = 0
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	al = ak + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	bJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if ak < bJ {
		ap = al
		goto s
	}
	bK = 0
	am = *(*int32)(unsafe.Add(a, _consts[27]))
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	if am <= U {
		an = U
		goto F
	}
	V = U
G:
	if V != 0 {
		goto H
	}
	x = 8
I:
	if x < am {
		V = x
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	an = x
F:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[29]))
	ao = Fn933(m, bM, an*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = ao
	if ao != 0 {
		goto J
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	m.G0 = b + 3664
	return
K:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = c8 + -1
	goto t
f:
	goto K
a:
	c4 = int32(m.ExcTag)
	fs = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c4 == 0 {
		goto L
	}
	m.ExcPending = 1
M:
	return
q:
	if as != 0 {
		goto N
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = da
	Fn2649(m, b+1408, b+928, 69560, 1233008)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aY
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bA
	W = base.I32_wrap_i64(aY)
	if W != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto f
	}
O:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	Fn2649(m, b+1392, b+912, 87584, 1233080)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = F
	T = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = T
	if F != 1 {
		goto P
	}
	if base.F64_eq(T, float64(26)) != 0 {
		goto c
	}
	if base.F64_ne(T, float64(27)) != 0 {
		goto g
	}
c:
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e4
	Fn2649(m, b+1552, b+144, 87656, 1233152)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
h:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e6
	switch W {
	case 0:
		goto Q
	case 1, 2, 3, 4, 5:
		goto i
	case 6:
		goto R
	default:
	}
	if W != 33 {
		goto i
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e8
	w = b + 1080
	cS = 0
	cT = m.G0
	d = cT - 48
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	fW = *(*float64)(unsafe.Add(a, uint32(b+128)))
	ab = aS + base.I32_trunc_sat_f64_u(fW)
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cU == cS {
		goto S
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cV != 0 {
		goto T
	}
S:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bu
d:
	bw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e9
	aT = base.I32_wrap_i64(bw)
	if aT == 33 {
		goto U
	}
	if aT != 6 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
u:
	m.G0 = d + 48
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	cX = Fn2630(m, b+112, 7648, 8)
	a = m.M
	if cX == 0 {
		goto i
	}
R:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = by
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ff
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fh
	Fn1716(m, b+1064, b+96, b+80, b+64)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fj
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if cZ != 0 {
		goto W
	}
	Fn2538(m, 42, 67144)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
s:
	bO = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = bO + ap*164 + -164
	ar = b + 996
	if ar == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = 0
	goto q
J:
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	ap = bN
	goto s
H:
	x = V << 1
	goto I
X:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e0
	Fn2649(m, b+1096, b+176, 87656, 1236176)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e2
	goto h
w:
	aI = b + 1472
	cv = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[4]))))
	Z = aJ * 12
	O = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(cw) <= uint32(O) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = O + aK
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(O)>>4)))) = uint8(cy)
	P = O
Z:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(P)
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = cB + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(cv)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(cA)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	aL = P + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aN
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ex
	Fn2649(m, b+1440, b+480, 328, 1235024)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	Fn1182(m, b+1232, b+464, b+448)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eD
	R = b + 432
	bm = *(*int64)(unsafe.Add(a, uint32(R)+8))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto x
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto ac
	}
	bo = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(bo) {
		goto ad
	}
	bp = bo
ae:
	ah = bp
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	br = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn1752(m, b+1456, b+416, b+400, b+384, 1, b+1224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eH
	Fn2649(m, b+1504, b+368, 87640, 1235744)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eJ
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bB
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(K)+3584)))
	fV = *(*float64)(unsafe.Add(a, uint32(K)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eK
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = Fn2518(m, cI, 6)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = cK + cL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 133
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	Fn833(m, b+1128, b+352, l1, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cN != 0 {
		goto af
	}
	Fn2538(m, 42, 67144)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
N:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ct + -1
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	eu = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = es
	ev = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ev
	Fn764(m, b+1000, l1, b+976, b+960, b+944)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto t
g:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ae
	aZ = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aZ
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	y = b + 896
	q = b + 880
	bS = m.G0
	g = bS - 32
	m.G0 = g
	a0 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if a0 != ae {
		goto ag
	}
	df = *(*int64)(unsafe.Add(a, uint32(q)+8))
	ft = *(*float64)(unsafe.Add(a, uint32(y)))
	fu = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(df == 1) & base.F64_eq(ft, fu)
j:
	m.G0 = g + 32
	if G != 0 {
		goto c
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = af
	a1 = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a1
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	z = b + 864
	r = b + 848
	bU = m.G0
	h = bU - 32
	m.G0 = h
	a2 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if a2 != af {
		goto ah
	}
	dm = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fx = *(*float64)(unsafe.Add(a, uint32(z)))
	fy = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(dm == 1) & base.F64_eq(fx, fy)
k:
	m.G0 = h + 32
	if H != 0 {
		goto ai
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ag
	a3 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a3
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	A = b + 592
	s = b + 576
	bW = m.G0
	i = bW - 32
	m.G0 = i
	a4 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if a4 != ag {
		goto aj
	}
	dt = *(*int64)(unsafe.Add(a, uint32(s)+8))
	fB = *(*float64)(unsafe.Add(a, uint32(A)))
	fC = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(dt == 1) & base.F64_eq(fB, fC)
l:
	m.G0 = i + 32
	if I == 0 {
		goto ak
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dz
	Fn2649(m, b+1552, b+560, 87656, 1234736)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dB
	B = b + 544
	t = b + 528
	bZ = m.G0
	j = bZ - 32
	m.G0 = j
	a7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if a7 != 1 {
		goto al
	}
	dC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	fF = *(*float64)(unsafe.Add(a, uint32(B)))
	fG = *(*float64)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(dC == 1) & base.F64_eq(fF, fG)
m:
	m.G0 = j + 32
	if J == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	bB = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bB
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = b1 + l1
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(K)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a8
	fJ = *(*float64)(unsafe.Add(a, uint32(K)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dH
	C = b + 1248
	X = b + 512
	b2 = m.G0
	e = b2 - 48
	m.G0 = e
	aC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aC == 6 {
		goto am
	}
	if aC != 33 {
		goto an
	}
	b3 = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	fK = *(*float64)(unsafe.Add(a, uint32(X)))
	Y = aD + base.I32_trunc_sat_f64_u(fK)
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b4 == b3 {
		goto ao
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if b5 != 0 {
		goto ap
	}
ao:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a9
e:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	Fn1255(m, C, e)
	a = m.M
z:
	m.G0 = e + 48
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bd+-1) {
		goto aq
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto n
	}
	goto w
P:
	at = base.I32_trunc_sat_f64_u(T)
	bR = base.B2i32(base.I32_wrap_i64(F) != 1)
	if base.I32_wrap_i64(F) != 1 {
		goto ar
	}
	if at == 26 {
		goto c
	}
ar:
	if base.I32_wrap_i64(F) != 1 {
		goto g
	}
	if at == 27 {
		goto c
	}
	goto g
ag:
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	av = base.I32_wrap_i64(a0)
	if av&-129 != 67 {
		goto as
	}
	if au&-129 == 67 {
		dg = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(g))) = di
		dj = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dj
		bT = Fn2631(m, g+16, g)
		a = m.M
		G = bT
		goto j
	}
as:
	if av != au {
		G = 0
		goto j
	}
	fv = *(*float64)(unsafe.Add(a, uint32(y)))
	fw = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(fv) == base.I32_trunc_sat_f64_u(fw))
	goto j
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = base.I32_wrap_i64(a2)
	if ax&-129 != 67 {
		goto at
	}
	if aw&-129 == 67 {
		dn = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = dn
		do = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = do
		dp = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = dq
		bV = Fn2631(m, h+16, h)
		a = m.M
		H = bV
		goto k
	}
at:
	if ax != aw {
		H = 0
		goto k
	}
	fz = *(*float64)(unsafe.Add(a, uint32(z)))
	fA = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(fz) == base.I32_trunc_sat_f64_u(fA))
	goto k
ak:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	Fn2649(m, b+1552, b+160, 87656, 1236248)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
n:
	Fn2538(m, 42, 67392)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
aq:
	if bd == 0 {
		goto n
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	cp = Fn2524(m, b+496)
	a = m.M
	if cp != 0 {
		goto w
	}
	goto n
ai:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	Fn2649(m, b+1552, b+832, 87656, 1233224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dN
	Fn2649(m, b+1328, b+816, 87776, 1233800)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bf
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dP
	Fn840(m, b+1520, l1, b+800, b+784)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dR
	Fn2649(m, b+1312, b+768, 69560, 1233872)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bi
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bg
	D = b + 752
	u = b + 736
	ce = m.G0
	k = ce - 32
	m.G0 = k
	bk = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bk != 1 {
		goto au
	}
	dS = *(*int64)(unsafe.Add(a, uint32(u)+8))
	fM = *(*float64)(unsafe.Add(a, uint32(D)))
	fN = *(*float64)(unsafe.Add(a, uint32(u)))
	L = base.B2i32(dS == 1) & base.F64_eq(fM, fN)
o:
	m.G0 = k + 32
	if L != 0 {
		goto av
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dY
	Fn2649(m, b+1504, b+720, 69560, 1233944)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d0
	Fn2649(m, b+1488, b+704, 320, 1234016)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d4
	E = b + 688
	v = b + 672
	ci = m.G0
	l = ci - 32
	m.G0 = l
	bl = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bl != 1 {
		goto aw
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fQ = *(*float64)(unsafe.Add(a, uint32(E)))
	fR = *(*float64)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(d5 == 1) & base.F64_eq(fQ, fR)
p:
	m.G0 = l + 32
	if N != 0 {
		goto A
	}
av:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	Fn845(m, b+1488, l1, b+656)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if cl != 0 {
		goto ax
	}
	Fn2538(m, 42, 67144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = base.I32_wrap_i64(a4)
	if az&-129 != 67 {
		goto ay
	}
	if ay&-129 == 67 {
		du = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(i))) = dw
		dx = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = dx
		bX = Fn2631(m, i+16, i)
		a = m.M
		I = bX
		goto l
	}
ay:
	if az != ay {
		I = 0
		goto l
	}
	fD = *(*float64)(unsafe.Add(a, uint32(A)))
	fE = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(fD) == base.I32_trunc_sat_f64_u(fE))
	goto l
al:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aB = base.I32_wrap_i64(a7)
	if aB&-129 != 67 {
		goto az
	}
	if aA&-129 == 67 {
		dD = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = dD
		dE = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = dE
		dF = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(j))) = dF
		dG = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = dG
		b0 = Fn2631(m, j+16, j)
		a = m.M
		J = b0
		goto m
	}
az:
	if aB != aA {
		J = 0
		goto m
	}
	fH = *(*float64)(unsafe.Add(a, uint32(B)))
	fI = *(*float64)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(fH) == base.I32_trunc_sat_f64_u(fI))
	goto m
am:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(X)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(fL))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(b9)>>4) & 1)
	goto z
an:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto z
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aD+b6)))
	if o == 0 {
		ba = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ba
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ba
		goto e
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
		goto e
	}
	if o&4398046511104 != 0 {
		Fn2519(m, e+32, o)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
au:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = base.I32_wrap_i64(bk)
	if aF&-129 != 67 {
		goto aA
	}
	if aE&-129 == 67 {
		dT = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dW
		cf = Fn2631(m, k+16, k)
		a = m.M
		L = cf
		goto o
	}
aA:
	if aF != aE {
		L = 0
		goto o
	}
	fO = *(*float64)(unsafe.Add(a, uint32(D)))
	fP = *(*float64)(unsafe.Add(a, uint32(u)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(fO) == base.I32_trunc_sat_f64_u(fP))
	goto o
A:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	Fn2649(m, b+1280, b+608, 69560, 1234664)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	goto h
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = base.I32_wrap_i64(bl)
	if aH&-129 != 67 {
		goto aB
	}
	if aG&-129 == 67 {
		d6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l))) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = d9
		cj = Fn2631(m, l+16, l)
		a = m.M
		N = cj
		goto p
	}
aB:
	if aH != aG {
		N = 0
		goto p
	}
	fS = *(*float64)(unsafe.Add(a, uint32(E)))
	fT = *(*float64)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(fS) == base.I32_trunc_sat_f64_u(fT))
	goto p
ax:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eh
	Fn1565(m, b+1472, b+640, 69560, b+624, 1234592, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto A
Y:
	cz = Fn2540(m, aK, 7)
	a = m.M
	P = cz
	goto Z
aa:
	aN = aL
	goto ab
B:
	ah = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bE)) | -2251799813685248
	goto y
x:
	fU = *(*float64)(unsafe.Add(a, uint32(R)))
	bE = fU
	goto B
ac:
	n = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(n, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		bE = n
		goto B
	}
aC:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
aD:
	ah = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto y
ad:
	bp = 9221120237041090560
	goto ae
C:
	cE = 0
	aO = Fn2518(m, cE, 4)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = aO + cF
	bq = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(n, float64(0))
	if uint64(bq) < 4294967296 {
		goto aE
	}
	aP = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aP
	aQ = aO
	goto aD
aE:
	aP = 1
	goto aF
af:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eW
	Fn1565(m, b+1112, b+208, 87656, b+192, 1236104, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eY
	goto v
i:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	Fn1565(m, b+1016, b+16, 70904, b, 1236392, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto f
Q:
	Fn2538(m, 42, 67144)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
T:
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aS+cW)))
	if p == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bv
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bv
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2519(m, d+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
V:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto u
U:
	fa = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fb
	Fn1317(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	fX = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fX))
	goto u
W:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	Fn1565(m, b+1032, b+48, 87688, b+32, 1236320, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto f
L:
	aU = int32(fs)
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = b + 996
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aX == 0 {
		goto D
	}
	if aW == 0 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c5 == aW {
		goto aG
	}
	ad = 0
aH:
	if ad != 0 {
		goto aI
	}
	Fn21(m, ac, aV)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ai = ad
	aj = aV
	goto E
D:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ad = aX
	goto aH
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, ce, cf, cg, ch, k, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, Z, aZ, cv, cw, cx, cy, a0, a1, cz, cA, cB, a2, a3 int64
	var a4, aa, cC, cD, cE, cF, B, cG, cH, cI, cJ, a5, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, a6, cT, cU, cV, C, cW, cX, cY, cZ, a7, c0 int64
	var D, c1, c2, c3, c4, a8, c5, c6, c7, a9, ba, c8, c9, da, db, l int64
	var bb, dc, dd, bc, de, df, dg, E, dh, di, dj, dk, bd, dl, F, dm int64
	var dn, do, dp, be, dq int64
	var dr, b, n, bf, ds, bg, dt, bh, du, bi, bj, ab, G, dv, dw, dx int32
	var dy, c, dz, bk, H, bl, bm, dA, I, J, ac, ad, ae, bn, bo, dB int32
	var bp, dC, af, K, L, ag, ah, ai, bq, br, dD, dE, aj, dF, bs, dG int32
	var ak, bt, bu, bv, dH, dI, N, O, al, am, an, bw, bx, dJ, by, dK int32
	var ao, P, ap, h, i, bz, dL, Q, R, u, bA, bB, v, aq, bC, bD int32
	var ar, bE, bF, bG, e, bH, bI, as, at, au, dM, bJ, av, bK, dN, dO int32
	var dP, dQ, dR, bL, bM, bN, aw, w, ax, x, dS, dT, bO, o, S, ay int32
	var az, aA, bP, bQ, dU, dV, aB, dW, aC, aD, bR, aE, dX, aF, aG, bS int32
	var bT, bU, bV, bW, y, z, A, p, dY, dZ, d0, d1, bX, bY, bZ, d2 int32
	var b0, b1, aH, d3, b2, q, T, aI, aJ, aK, b3, b4, d4, d5, aL, d6 int32
	var b5, aM, b6, aN, U, aO, d7, f, b7, r, V, aP, aQ, aR, b8, b9 int32
	var d8, d9, aS, ea int32
	var eb, aT, aU, aV, ca, aW, cb, aX, cc, W, g, s, ec, ed, X, t float64
	var d, ee, ef, eg, j, eh, ei, cd, ej, ek, el, em, Y, en, eo, ep float64
	var eq float64
	aY = 0
	dr = m.G0
	b = dr - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aY
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eb) != bf) == bf {
		goto c
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	Fn1198(m, b+944, b+688, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k == 1 {
		goto g
	}
	if base.I32_wrap_i64(k) != 6 {
		goto F
	}
	bg = base.I32_trunc_sat_f64_u(aT)
	if bg != 62856 {
		bh = bg
		goto n
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	Fn1246(m, l0, b+96, b+80, b+64)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
h:
	m.G0 = b + 960
	return
G:
	Fn2538(m, 42, 33952)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[4]))))
	ab = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	if uint32(dv) <= uint32(G) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))) = G + bj
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = 72
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(G)>>4)))) = uint8(dx)
	c = G
I:
	dz = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bk + c
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	bl = c + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, bk+bl, int32(0), int32(32))
	aU = base.F64_convert_i32_u(c)
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = Z & 4294967295
	if aZ != 0 {
		goto J
	}
	bm = base.I32_trunc_sat_f64_u(aV)
	if bm == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	if bm == 0 {
		goto L
	}
M:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
	Fn1023(m, b+944, b+656)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
N:
	ca = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if 9218868437227405311 < base.I64_reinterpret_f64(ca)&9223372036854775807 {
		W = float64(0)
		goto O
	}
	aW = base.F64_trunc(ca)
	cb = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(aW, base.F64_mul(base.F64_trunc(base.F64_mul(aW, float64(2.3283064365386963e-10))), cb)), aW)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto P
	}
	cc = aX
Q:
	W = cc
O:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = W
	if n != 0 {
		s = W
		goto o
	}
	if base.F64_ne(W, float64(0)) != 0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = J + c
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ad) <= uint32(I) {
		af = J
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ae) <= uint32(I) {
		af = J
		goto p
	}
	if uint32(ad) < uint32(ae) {
		goto R
	}
	bn = ae
S:
	bo = (bn - I) << 3
	if bo == 0 {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bp = 0
	base.MemoryFill(m, J+dB+bp, bp, bo)
T:
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	af = dC
p:
	*(*int32)(unsafe.Add(a, uint32(af+c))) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aU
	goto h
a:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn1723(m, l0, b+48, b+32, b+16, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto h
n:
	if k != 7 {
		goto g
	}
	if bh == 0 {
		goto c
	}
	goto g
F:
	if k == 0 {
		goto c
	}
	bh = base.I32_trunc_sat_f64_u(aT)
	goto n
H:
	dy = Fn2540(m, bj, 72)
	a = m.M
	c = dy
	goto I
q:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cF
	if base.F64_ne(s, float64(0)) != 0 {
		goto U
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	al = O + c
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) <= uint32(N) {
		ao = O
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(an) <= uint32(N) {
		ao = O
		goto r
	}
	if uint32(am) < uint32(an) {
		goto V
	}
	bw = an
W:
	bx = (bw - N) << 3
	if bx == 0 {
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	by = 0
	base.MemoryFill(m, O+dJ+by, by, bx)
X:
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = dK
r:
	*(*int32)(unsafe.Add(a, uint32(ao+c))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
Y:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	Fn1016(m, b+944, b+640)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto q
j:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = *(*int32)(unsafe.Add(a, uint32(bv+c)+4))
	*(*int64)(unsafe.Add(a, uint32(bv+dH))) = aa
	*(*float64)(unsafe.Add(a, uint32(l0))) = aU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto h
k:
	aa = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aa:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	bu = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ab:
	aa = base.I64_extend_i32_u(bu) | -2212217395085312
	goto j
ac:
	a2 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a2) {
		goto ad
	}
	a3 = a2
ae:
	aa = a3
	goto j
o:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz&4294967167 != 67 {
		goto Y
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	goto q
i:
	K = 1
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = L + c
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ah) <= uint32(K) {
		aj = L
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(ai) <= uint32(K) {
		aj = L
		goto t
	}
	if uint32(ah) < uint32(ai) {
		goto af
	}
	bq = ai
ag:
	br = (bq - K) << 3
	if br == 0 {
		goto ah
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	base.MemoryFill(m, L+dD+8, int32(0), br)
ah:
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = dE
t:
	*(*int32)(unsafe.Add(a, uint32(aj+c))) = K
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto k
	}
	switch base.I32_wrap_i64(a1) {
	default:
		goto ac
	case 1, 2:
		goto k
	case 3:
		goto Z
	}
u:
	s = float64(4.294967295e+09)
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if n == 0 {
		goto i
	}
	goto u
L:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if n != 0 {
		goto u
	}
	goto i
J:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	if aZ != 1 {
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	goto N
P:
	cc = base.F64_add(aX, cb)
	goto Q
R:
	bn = ad
	goto S
af:
	bq = ah
	goto ag
ad:
	a3 = 9221120237041090560
	goto ae
s:
	dF = 0
	bs = Fn2518(m, dF, 4)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bs + dG
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.F64_lt(g, float64(0))
	if uint64(a4) < 4294967296 {
		goto ai
	}
	bt = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bt
	bu = bs
	goto ab
ai:
	bt = 1
	goto aj
U:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = P + base.I32_trunc_sat_f64_u(ec)
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = P + base.I32_trunc_sat_f64_u(ed)
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if bz != -1 {
		e = bz
		goto v
	}
	X = float64(0)
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(P+(dL-Q)+-4)))
	if R < 0 {
		d = X
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= u {
		goto ak
	}
	v = 1
l:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aq {
		goto al
	}
	if R < Q {
		d = X
		goto e
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(v)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ar = base.I32_trunc_sat_f64_s(t)
am:
	if ar < 0 {
		d = X
		goto e
	}
	bE = ar
an:
	d = base.F64_convert_i32_u(bE)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto x
	}
	e = base.I32_trunc_sat_f64_s(d)
v:
	switch e {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if e <= h {
		goto aq
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn2623(m, b+944, c, b+112)
	a = m.M
	el = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(el)
b:
	b7 = 0
	if b7 < f {
		goto ar
	}
	r = b7
as:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = V + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(r) {
		aS = V
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(r) {
		aS = V
		goto y
	}
	if uint32(aQ) < uint32(aR) {
		goto at
	}
	b8 = aR
au:
	b9 = (b8 - r) << 3
	if b9 == 0 {
		goto av
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, V+d8+r<<3, int32(0), b9)
av:
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = d9
y:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
V:
	bw = am
	goto W
ak:
	if !(85 <= uint32(u)) {
		v = 2
		goto l
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto l
	}
	if u == 90 {
		goto aw
	}
	bA = 8
ax:
	if u == 89 {
		goto ay
	}
	bB = bA
az:
	v = bB
	goto l
aw:
	bA = 4
	goto ax
ay:
	bB = 2
	goto az
w:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aA
	}
	bC = 2147483647
aB:
	if base.F64_ne(t, t) != 0 {
		goto aC
	}
	bD = bC
aD:
	ar = bD
	goto am
al:
	if aq*v+Q <= R {
		bE = aq
		goto an
	}
	d = X
	goto e
aA:
	bC = -2147483648
	goto aB
aC:
	bD = 0
	goto aD
x:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aE
	}
	bF = 2147483647
aF:
	if base.F64_ne(d, d) != 0 {
		goto aG
	}
	bG = bF
aH:
	e = bG
	goto v
aE:
	bF = -2147483648
	goto aF
aG:
	bG = 0
	goto aH
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 67 {
		goto aI
	}
	if bK != 195 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if dN < 1 {
		goto aK
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(dO)
aL:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bN = base.I32_trunc_sat_f64_s(j)
aM:
	if 1 <= h {
		goto aN
	}
	cd = float64(0)
	aE = 0
aO:
	if base.F64_gt(s, base.F64_convert_i32_s(aE)) == 0 {
		f = aE
		goto b
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(h)
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	Fn1596(m, b+944, b+400, b+384, b+368)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	Fn2623(m, b+944, c, b+352)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(ek)
	goto b
ao:
	bH = 0
	if h < 1 {
		f = bH
		goto b
	}
	if base.F64_gt(s, float64(0)) == 0 {
		f = bH
		goto b
	}
	bI = 0
	as = bI
	at = bI
aP:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(at)
	au = at + 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(au)
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn1596(m, b+944, b+624, b+608, b+592)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	Fn2623(m, b+944, c, b+576)
	a = m.M
	if h <= au {
		goto aQ
	}
	bJ = as + 1
	if bJ < as {
		goto aR
	}
	av = bJ
aS:
	if base.F64_gt(s, base.F64_convert_i32_s(av)) != 0 {
		as = av
		at = au
		goto aP
	}
aQ:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(ef)
	goto b
aR:
	av = 2147483647
	goto aS
A:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = eg
	goto aL
aI:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cS
	Fn1097(m, b+944, b+560, b+544)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto A
aJ:
	Fn2538(m, 42, 33952)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cO
	Fn1593(m, b+944, b+528, b+512)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto A
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aT
	}
	bL = 2147483647
aU:
	if base.F64_ne(j, j) != 0 {
		goto aV
	}
	bM = bL
aW:
	bN = bM
	goto aM
aT:
	bL = -2147483648
	goto aU
aV:
	bM = 0
	goto aW
aN:
	aw = 0
	w = aw
	ax = aw
	x = aw
aX:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ap+4+w))))
	if bN != dS {
		aC = ax
		aD = x
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(x)
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cV
	dT = Fn2642(m, b+496, b+480)
	a = m.M
	if 1 < uint32(dT) {
		goto aY
	}
	bO = 0
	if bO < x {
		goto aZ
	}
	o = bO
a0:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = S + c
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) <= uint32(o) {
		aB = S
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(aA) <= uint32(o) {
		aB = S
		goto C
	}
	if uint32(az) < uint32(aA) {
		goto a1
	}
	bP = aA
a2:
	bQ = (bP - o) << 3
	if bQ == 0 {
		goto a3
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	base.MemoryFill(m, S+dU+o<<3, int32(0), bQ)
a3:
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dV
C:
	*(*int32)(unsafe.Add(a, uint32(aB+c))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
a4:
	cd = base.F64_convert_i32_s(aC)
	aE = aD
	goto aO
B:
	bR = w + 1
	if bR < h {
		w = bR
		ax = aC
		x = aD
		goto aX
	}
	goto a4
aY:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(w)
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cW
	Fn1596(m, b+944, b+464, b+448, b+432)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	Fn2623(m, b+944, c, b+416)
	a = m.M
	ei = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aC = w + 1
	aD = base.I32_trunc_sat_f64_s(ei)
	goto B
aZ:
	o = x
	goto a0
a1:
	bP = az
	goto a2
aq:
	aF = 0
	aG = h - e
	if aG < aF {
		U = aF
		aO = aF
		goto m
	}
	bS = 1
	if bS < e {
		goto a5
	}
	bT = bS
a6:
	bU = 4
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = bV
	z = bV
a7:
	A = z
a8:
	if 1 <= e {
		goto a9
	}
	aH = z
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(y)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	de = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dg
	d3 = Fn2642(m, b+272, b+256)
	a = m.M
	if 1 < uint32(d3) {
		goto bb
	}
	b2 = 0
	if b2 < y {
		goto bc
	}
	q = b2
bd:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = T + c
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) <= uint32(q) {
		aL = T
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(aK) <= uint32(q) {
		aL = T
		goto D
	}
	if uint32(aJ) < uint32(aK) {
		goto be
	}
	b3 = aK
bf:
	b4 = (b3 - q) << 3
	if b4 == 0 {
		goto bg
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	base.MemoryFill(m, T+d4+q<<3, int32(0), b4)
bg:
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = d5
D:
	*(*int32)(unsafe.Add(a, uint32(aL+c))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
m:
	if base.F64_gt(s, base.F64_convert_i32_s(U)) == 0 {
		f = U
		goto b
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(h)
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	dp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	Fn1596(m, b+944, b+176, b+160, b+144)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	dq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	Fn2623(m, b+944, c, b+128)
	a = m.M
	eq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(eq)
	goto b
a5:
	bT = e
	goto a6
bh:
	U = y
	aO = z
	goto m
f:
	b6 = A + 1
	if b6 < A {
		goto bi
	}
	aN = b6
bj:
	if aN <= aG {
		A = aN
		goto a8
	}
	goto bh
a9:
	if base.B2i32(bW|128 == 195) == 0 {
		goto G
	}
	p = 0
bk:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bU+A+p))))
	if bW != 195 {
		goto bl
	}
	a9 = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if dZ <= p {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		l = a9
		goto E
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bU+p))))
	Y = base.F64_convert_i32_u(d0)
	l = a9
E:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = Y
	bX = dY & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bX)
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	dc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	bY = Fn2644(m, b+304, b+288)
	a = m.M
	if bY != 2 {
		b0 = bY
		goto bm
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if bX != 0 {
		goto f
	}
	bZ = base.I32_trunc_sat_f64_u(Y)
	if bZ == 0 {
		goto bn
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P+bZ)))
	b0 = base.B2i32(d2 == 0)
bm:
	if b0 == 0 {
		goto f
	}
bn:
	b1 = p + 1
	if bT != b1 {
		p = b1
		goto bk
	}
	aH = A
	goto ba
bl:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(p)
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	Fn1097(m, b+944, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	em = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Y = em
	l = db
	goto E
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aU
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(aH)
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	dk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn1596(m, b+944, b+240, b+224, b+208)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	en = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	dl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dl
	Fn2623(m, b+944, c, b+192)
	a = m.M
	eo = *(*float64)(unsafe.Add(a, uint32(b)+944))
	b5 = base.I32_trunc_sat_f64_s(eo)
	aM = aH + e
	if aM <= aG {
		y = b5
		z = aM
		goto a7
	}
	U = b5
	aO = aM
	goto m
bc:
	q = y
	goto bd
be:
	b3 = aJ
	goto bf
bi:
	aN = 2147483647
	goto bj
ar:
	r = f
	goto as
at:
	b8 = aQ
	goto au
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, bY, bZ, b0, b1, ar, O, as, at, b2, b3, b4, j, b5, b6, b7 int64
	var b8, au, av, b9, ca, P, aw, ax, cb, cc, cd, k, ce, cf, cg, ch int64
	var ay, ci, az, cj, ck, aA, cl, cm, cn, co, cp, Q, aB, aC, cq, cr int64
	var cs, l, ct, cu, cv, cw, aD, aE, cx, aF, cy, cz, aG, aH, aI, cA int64
	var cB, aJ, aK, cC, cD, aL, cE, cF, aM, aN, cG, cH, aO, cI, cJ, cK int64
	var cL, cM, n, aP, cN, aQ, cO, cP, cQ, cR, aR, aS, cS, cT, aT, aU int64
	var cU, b, o, d, cV, aV, cW, cX, cY, cZ, aW, c0, c1, c2, c3, c4 int32
	var aX, c5, e, c6, aY, A, c7, c8, c9, aZ, R, da, db, dc, dd, de int32
	var a0, a1, S, df, dg, dh, di, dj, dk, dl, dm, a2, T, a3, i, B int32
	var U, a4, a5, a6, a7, a8, V, p, W, a9, ba, bb, bc, X, C, q int32
	var bd, be, bf, Y, Z, bg, bh, bi, bj, bk, aa, D, bl, bm, dn, bn int32
	var E, ab, do, bo, ac, bp, bq, r, br, bs, s, bt, f, ad, dp, ae int32
	var t, bu, bv, bw, bx, F, by, dq, dr, bz, bA, u, af, ds, bB, dt int32
	var bC, bD, du, bE, G, dv, ag, ah, H, bF, bG, dw, I, ai, J, dx int32
	var bH, v, bI, bJ, dy, bK, bL, dz, bM, aj, dA, dB, bN, ak, bO, bP int32
	var w, bQ, dC, dD, al, am, an, dE, bR, dF, g, c, dG, dH, dI, h int32
	var bS, dJ, dK, dL, bT, dM, bU, dN, dO, dP, dQ, dR, dS int32
	var dT, ao, dU, K, dV, ap, dW, L, dX, aq, dY, N, bV, bW, dZ, d0 float64
	var bX, x, d1, y, d2 float64
	_ = dJ
	z = 0
	cU = m.G0
	b = cU - 608
	m.G0 = b
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	dT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = base.I32_trunc_sat_f64_u(dT)
	if o == 0 {
		goto w
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	d = base.I32_wrap_i64(ar)
	if d != 33 {
		goto x
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(O) != 7 {
		j = O
		K = ao
		goto j
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		j = O
		K = ao
		goto j
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn1161(m, b+576, b+64, b+48)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+576))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	j = b4
	K = dU
j:
	aV = base.I32_wrap_i64(j)
	if aV != 5 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = K
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn1177(m, b+592, b+16, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(dV, float64(0)) != 0 {
		goto b
	}
	Fn2538(m, 42, 46704)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2538(m, 42, 3216)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 608
	return
l:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cM
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if a2 == 5 {
		s = 0
		goto m
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	T = base.I32_trunc_sat_f64_u(d0)
	a3 = 2147483647
	if uint32(T) < uint32(a3) {
		goto A
	}
	i = a3
B:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(B+T)))
	if a2 != 67 {
		goto C
	}
	a4 = 1
	a5 = U << (uint(a4) % 32)
	if a4 <= a5 {
		goto D
	}
	r = 374761393
f:
	br = (int32(uint32(r)>>15) ^ r) * -2048144777
	bs = (int32(uint32(br)>>13) ^ br) * -1028477379
	s = int32(uint32(bs)>>16) ^ bs
m:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bt = base.I32_trunc_sat_f64_u(bX)
	if bt == 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+536))
	x = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bX
	cN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	Fn1538(m, b+592, b+192)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = f + bt
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = dp * 20
	t = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bu = ae + t
	if base.I32_wrap_i64(n) != 5 {
		goto E
	}
	if ae < 1 {
		goto b
	}
	bv = base.I32_trunc_sat_f64_u(x)
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto F
	}
	bx = bw
G:
	F = t
H:
	by = f + F
	dq = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if dq != bx {
		goto I
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(by+18))))
	if dr&255 == 5 {
		g = F
		goto d
	}
I:
	bz = F + 20
	if bz < bu {
		F = bz
		goto H
	}
	goto b
c:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	Fn1163(m, b+592, b+208)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	cI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	if base.I32_wrap_i64(aO) != 7 {
		goto b
	}
	goto l
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+o)))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	S = Fn1117(m, b+448)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if S == -1 {
		goto J
	}
	if S < a1 {
		goto K
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
e:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dk != 0 {
		goto L
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(dZ) == 0 {
		goto c
	}
L:
	Fn2538(m, 42, 3216)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2538(m, 42, 3136)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 11 < uint32(d+-80) {
		goto M
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(P) != 7 {
		k = P
		L = ap
		goto n
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		k = P
		L = ap
		goto n
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	ax = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn1161(m, b+576, b+272, b+256)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	k = cd
	L = dW
n:
	aW = base.I32_wrap_i64(k)
	if aW != 5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = L
o:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	if ay&4294967167 == 67 {
		goto O
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
P:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	if base.I32_wrap_i64(aA) != 1 {
		goto c
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	Fn1125(m, b+592, b+96, b+80)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(dX, float64(0)) != 0 {
		goto b
	}
	Fn2538(m, 42, 3176)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = K
	if aV&-129 == 67 {
		b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
		goto k
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn1016(m, b+576, b+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto k
M:
	if 66 < d {
		goto Q
	}
	if d == 7 {
		goto l
	}
	if d != 36 {
		goto c
	}
	goto g
N:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = L
	if aW&-129 == 67 {
		ce = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
		goto o
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	Fn1016(m, b+576, b+240)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto o
O:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	Fn1639(m, b+592, b+224)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto P
Q:
	switch d + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto R
	default:
	}
	if d == 195 {
		goto g
	}
	goto c
R:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(Q) != 7 {
		l = Q
		N = aq
		goto p
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		l = Q
		N = aq
		goto p
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	Fn1161(m, b+576, b+336, b+320)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	l = cs
	N = dY
p:
	aX = base.I32_wrap_i64(l)
	if aX != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = N
q:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	e = Fn1117(m, b+288)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aY + o
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(c7) <= uint32(e) {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(c8) <= uint32(e) {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cx = *(*int64)(unsafe.Add(a, uint32(aY+c9+e<<3)))
	if cx == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aZ + o
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(da) <= uint32(e) {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(db) <= uint32(e) {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(aZ+dc+e<<3))) = 0
r:
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = N
	if aX&-129 == 67 {
		ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cu
		goto q
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	Fn1016(m, b+576, b+304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto q
h:
	dd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dd != 0 {
		goto c
	}
	goto b
J:
	if base.I32_wrap_i64(aF) != 195 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bV
	di = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(bV))))
	if di != 6 {
		goto i
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	aM = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	dj = Fn2631(m, b+368, b+352)
	a = m.M
	if dj == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(a1)
	goto e
K:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(o)
	bW = base.F64_convert_i32_s(S)
	if ar&4294967295 != 195 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bW
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cB
	Fn1120(m, b+496, b+400, b+384)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
T:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bW
	aJ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	cC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	cD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	Fn1120(m, b+496, b+432, b+416)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto e
i:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	goto e
A:
	i = T
	goto B
C:
	aa = i + U
	if U < 4 {
		E = i
		ab = 374761393
		goto U
	}
	D = i
	bl = 374761393
V:
	bm = D + 4
	dn = *(*int32)(unsafe.Add(a, uint32(B+4+D)))
	bn = base.I32_rotl(dn*-1028477379+bl, int32(17)) * 668265263
	if D+8 <= aa {
		D = bm
		bl = bn
		goto V
	}
	E = bm
	ab = bn
U:
	if aa == E {
		ac = ab
		goto W
	}
	do = *(*int32)(unsafe.Add(a, uint32(B+E)+4))
	bo = -1
	ac = base.I32_rotl(do&int32(int64(bo<<(uint((aa-E)<<3)%32))^int64(bo))*-1028477379+ab, int32(17)) * 668265263
W:
	bp = (int32(uint32(ac)>>15) ^ ac) * -2048144777
	bq = (int32(uint32(bp)>>13) ^ bp) * -1028477379
	s = int32(uint32(bq)>>16) ^ bq
	goto m
D:
	a6 = a5 + i
	a7 = 0
	a8 = a7
	V = a7
	p = i + 2
	W = 374761393
X:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(B+p+2))))
	ba = int32(int64(a9&255<<(uint(V)%32)) | int64(a8))
	bb = V + 8
	if bb != 32 {
		X = ba
		C = bb
		q = W
		goto Y
	}
	bc = 0
	X = bc
	C = bc
	q = base.I32_rotl(ba*-1028477379+W, int32(17)) * 668265263
Y:
	bd = int32(uint32(a9) >> 8)
	if bd == 0 {
		Y = X
		Z = C
		goto Z
	}
	be = int32(int64(bd<<(uint(C)%32)) | int64(X))
	bf = C + 8
	if bf == 32 {
		goto aa
	}
	Y = be
	Z = bf
Z:
	if a6 <= p {
		goto ab
	}
	bi = Y
	bj = Z
	bk = q
ac:
	a8 = bi
	V = bj
	p = p + 2
	W = bk
	goto X
ab:
	if Z == 0 {
		r = q
		goto f
	}
	r = base.I32_rotl(Y*-1028477379+q, int32(17)) * 668265263
	goto f
aa:
	bg = base.I32_rotl(be*-1028477379+q, int32(17)) * 668265263
	bh = 0
	if p < a6 {
		bi = bh
		bj = bh
		bk = bg
		goto ac
	}
	r = bg
	goto f
d:
	if g == 0 {
		goto b
	}
	c = f + g
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dG&2 == 0 {
		goto z
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = dI + 1
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = f + base.I32_trunc_sat_f64_u(d2)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bS&16 == dH {
		bT = bS
		goto ad
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = dK + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bT = dL
ad:
	if bT&8 != 0 {
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = dM + -1
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g != bU*20+dN {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+15)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	goto b
E:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if bA&8 != 0 {
		goto ae
	}
	if ae < 1 {
		goto b
	}
	u = t
af:
	af = f + u
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if ds != s {
		goto ag
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if bB == base.I32_trunc_sat_f64_u(x) {
		g = u
		goto d
	}
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(af+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(bB)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	dt = Fn2631(m, b+128, b+112)
	a = m.M
	if dt != 0 {
		g = u
		goto d
	}
ag:
	bC = u + 20
	if bC < bu {
		u = bC
		goto af
	}
	goto b
F:
	bx = bv
	goto G
ae:
	if bA&32 == 0 {
		goto ah
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	bD = b + 592
	du = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	d1 = *(*float64)(unsafe.Add(a, uint32(b+176)))
	G = bE + base.I32_trunc_sat_f64_u(d1)
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ag = bE + dv
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+19)))
	H = ah & 31
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	bG = int32(1) << (uint(ah) % 32)
	if bG < 16 {
		I = du
		goto t
	}
	if 15 < uint32(H) {
		goto ai
	}
	y = base.F64_convert_i32_u(int32(5) << (uint(H) % 32))
aj:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto u
	}
	I = base.I32_trunc_sat_f64_s(y)
t:
	ai = int32(int64(ag) + int64(int32(20)<<(uint(ah)%32)))
	if I == 0 {
		goto ak
	}
	base.MemoryFill(m, ai, int32(0), I)
ak:
	if bF < 1 {
		goto al
	}
	J = 0
am:
	dx = *(*int32)(unsafe.Add(a, uint32(ag+J*20)))
	bH = dx
an:
	v = bH & int32(int64(int32(2)<<(uint(H)%32))+int64(int32(-1)))
	if bG < 32769 {
		goto ao
	}
	bI = 2
	bJ = ai + int32(uint32(v)>>(uint(bI)%32))*20 + v<<(uint(bI)%32)&12
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dy != 0 {
		goto v
	}
	bK = J + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	aj = bK
ap:
	if aj != bF {
		J = aj
		goto am
	}
al:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(bD))) = aR
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aR
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	dB = dA & 223
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(dB)
ah:
	bN = f + t
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+19)))
	bO = int32(int64(bN) + int64(int32(20)<<(uint(ak)%32)))
	bP = s
aq:
	w = bP & int32(int64(int32(2)<<(uint(ak)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ak)%32) < 32769 {
		goto ar
	}
	bQ = 2
	dC = *(*int32)(unsafe.Add(a, uint32(bO+int32(uint32(w)>>(uint(bQ)%32))*20+w<<(uint(bQ)%32)&12)))
	al = dC
as:
	if al == 0 {
		goto b
	}
	am = t + -20 + al*20
	an = f + am
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if dE != s {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bR == base.I32_trunc_sat_f64_u(x) {
		g = am
		goto d
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(bR)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	cS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cT
	dF = Fn2631(m, b+160, b+144)
	a = m.M
	if dF != 0 {
		g = am
		goto d
	}
at:
	bP = w + 1
	goto aq
u:
	dw = Fn2527(m, y)
	a = m.M
	I = dw
	goto t
ai:
	y = base.F64_convert_i32_s(int32(10) << (uint(H) % 32))
	goto aj
au:
	bM = J + 1
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(bM)
	aj = bM
	goto ap
v:
	bH = v + 1
	goto an
ao:
	bL = ai + v>>3*20 + v<<1&14
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if dz == 0 {
		goto au
	}
	goto v
ar:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bO+w>>3*20+w<<1&14))))
	al = dD
	goto as
s:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	dO = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dO)
	dP = 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	dR = dQ | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(dR)
	goto b
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aH, d5, d6, d7, d8, d9, ea, q, aI, v, aJ, aK, aL, ap, w, eb int64
	var B, aM, aN, ec, ed, ee, aO, aP, aQ, aR, aS, O, aT, ef, eg, aU int64
	var aV, aW, aX, aY, P, aZ, a0, Q, a1, eh, ei, ej, ek, C, R, a2 int64
	var S, el, em, en, a3, x, a4, a5, a6, a7, a8, eo, ep, a9, ba, bb int64
	var bc, eq, er, es, et, bd, y, be, eu, ev, bf, bg, ew, ex, ey, bh int64
	var bi, bj, bk, bl, T, bm, ez, eA, bn, bo, bp, bq, br, U, bs, bt int64
	var V, bu, eB, eC, eD, eE, bv, eF, eG, eH, eI, bw, eJ, eK, eL, eM int64
	var bx, by, eN, eO, eP, bz, bA, bB, bC, bD, W, bE, eQ, eR, bF, bG int64
	var bH, bI, bJ, X, bK, bL, Y, bM, eS, eT, eU, eV, bN, z, bO, bP int64
	var bQ, bR, bS, eW, eX, eY, eZ, bT, bU, e0, e1, e2, bV, bW, bX, bY int64
	var bZ, Z, b0, e3, e4, b1, b2, b3, b4, b5, aa, b6, b7, ab, b8, e5 int64
	var e6, e7, e8, b9 int64
	var e9, b, fa, fb, D, E, I, fc, fd, ca, fe, J, ff, fg, cb, fh int32
	var fi, cc, fj, cd, fk, aq, ce, cf, cg, ch, fl, ci, fm, ar, cj, ck int32
	var cl, fn, c, cm, F, fo, fp, fq, cn, co, cp, ac, fr, fs, ft, fu int32
	var cq, cr, cs, ct, as, ad, fv, fw, fx, fy, K, fz, cu, ae, cv, cw int32
	var cx, at, af, fA, fB, fC, fD, d, fE, ag, cy, cz, fF, cA, fG, cB int32
	var cC, fH, r, fI, cD, fJ, cE, cF, fK, fL, cG, fM, fN, cH, fO, cI int32
	var cJ, fP, fQ, fR, fS, cK, fT, cL, au, fU, fV, fW, cM, fX, fY, cN int32
	var fZ, cO, f0, av, cP, cQ, cR, cS, f1, cT, f2, aw, cU, cV, cW, f3 int32
	var L, cX, cY, ax, ah, f4, f5, f6, f7, e, f8, ai, cZ, c0, f9, c1 int32
	var ga, c2, c3, gb, s, gc, gd, c4, ge, c5, c6, gf, gg, c7, gh, gi int32
	var c8, gj, c9, da, gk, gl, gm, gn, db, dc, gp, dd, de, df, ay, aj int32
	var gq, gr, gs, gt, f, gu, ak, dg, dh, gv, di, gw, dj, dk, gx, t int32
	var gy, dl, gz, dm, dn, gA, gB, do, gC, gD, dp, gE, dq, dr, gF, gG int32
	var gH, ds, gI, dt, gJ, gK, du, gL, dv, gM, az, dw, dx, dy, dz, gN int32
	var dA, gO, aA, dB, dC, dD, gP, aB, gQ, gR, gS, dE, dF, dG, aC, al int32
	var gT, gU, gV, gW, g, gX, am, dH, dI, gY, dJ, gZ, dK, dL, g0, u int32
	var g1, dM, g2, dN, dO, g3, g4, dP, g5, g6, dQ, g7, dR, dS, g8, g9 int32
	var ha, hb, dT, hc, dU, hd, he, dV, hf, dW, hg, aD, dX, dY, dZ, d0 int32
	var hh, d1, hi, aE, d2, d3, d4, hj, hk, hl, hm, hn, ho int32
	var an, hp, aF, hq, G, h, i, aG, N, hr, H, A, ao, hs, j, k float64
	var l, n, ht, o, p float64
	_ = gc
	aH = 0
	e9 = m.G0
	b = e9 - 928
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aH
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fa != 6 {
		goto P
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ea
	Fn1716(m, b+912, b+672, b+656, b+640)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+920))
	an = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if l7 != 3 {
		goto Q
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	hp = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = D + base.I32_trunc_sat_f64_u(hp)
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(I) < 2 {
		goto R
	}
	fc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 1 < uint32(fc) {
		goto S
	}
R:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	J = I
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	aF = float64(0)
	ap = 0
	if uint32(J) < 3 {
		B = ap
		G = aF
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(ff) < 3 {
		B = ap
		G = aF
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	w = *(*int64)(unsafe.Add(a, uint32(D+fg)+16))
	if w == 0 {
		B = ap
		G = aF
		goto b
	}
	if 18444492273895866367 < uint64(w) {
		goto T
	}
	B = 1
	G = base.F64_reinterpret_i64(w)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aM = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aN
	ec = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	Fn1155(m, b+912, b+112, b+96)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if fi != 6 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35]))) = 2
	*(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))) = 4506417125916672
	ed = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ee
	cc = b + 80
	h = *(*float64)(unsafe.Add(a, uint32(cc)))
	aO = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	aP = aO + -1
	if 3 < uint64(aP) {
		goto h
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	aQ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aQ) {
		goto W
	}
	aR = aQ
X:
	O = aR
u:
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[36]))) = 1
	if O == 0 {
		goto Y
	}
	aT = O
Z:
	*(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[37]))) = aT
	ef = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	ch = b + 64
	i = *(*float64)(unsafe.Add(a, uint32(ch)))
	aU = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto i
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	aW = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aW) {
		goto ab
	}
	aX = aW
ac:
	P = aX
v:
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[36]))) = 2
	if P == 0 {
		goto ad
	}
	aZ = P
ae:
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[38]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))) = 2
	a0 = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	eh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn2483(m, b+784, b+48, b+32, b+16, b)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
j:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	m.G0 = b + 928
	return
af:
	Fn2538(m, 42, 38216)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2538(m, 42, 38216)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2538(m, 42, 38216)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2538(m, 42, 38216)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2538(m, 42, 39456)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
Q:
	aG = float64(0)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	cm = base.I32_trunc_sat_f64_u(N)
	F = c + cm
	fo = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(fo) < 2 {
		H = aG
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(fp) < 2 {
		H = aG
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+fq)+8))
	if C == 0 {
		H = aG
		goto c
	}
	if 18444492273895866367 < uint64(C) {
		goto ai
	}
	H = base.F64_reinterpret_i64(C)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	co = base.I32_trunc_sat_f64_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(co)
	A = base.F64_convert_i32_s(l6)
	if -1 < l6 {
		ac = l6
		goto aj
	}
	if base.F64_gt(A, float64(0)) != 0 {
		goto ak
	}
	cp = 0
al:
	ac = cp
aj:
	if 2147483646 < uint32(ac) {
		goto w
	}
	if base.F64_ne(A, base.F64_convert_i32_u(ac)) != 0 {
		goto w
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	Fn2615(m, co, ac, b+576)
	a = m.M
am:
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if fs == 0 {
		goto an
	}
	ft = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ft != 0 {
		goto ao
	}
an:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a6
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	Fn2641(m, b+800, b+560, b+544)
	a = m.M
	eo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ep
	cr = 0
	Fn2615(m, cm, cr, b+528)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[4]))))
	as = cs * 12
	ad = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	if uint32(fv) <= uint32(ad) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5]))) = ad + ct
	fw = *(*int32)(unsafe.Add(a, _consts[7]))
	fx = 72
	*(*uint8)(unsafe.Add(a, uint32(fw+int32(uint32(ad)>>4)))) = uint8(fx)
	K = ad
aq:
	fz = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = cu + K
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = fz
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 4
	cv = K + 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	base.MemoryFill(m, cu+cv, int32(0), int32(32))
	a9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn2615(m, K, 0, b+512)
	a = m.M
	ao = base.F64_convert_i32_u(K)
	switch l7 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	ht = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = c + base.I32_trunc_sat_f64_u(ht)
	gQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(gQ) < 2 {
		goto at
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 < uint32(gR) {
		goto au
	}
at:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bN
f:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dF<<1)+uint32(_consts[4]))))
	aC = dF * 12
	al = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	gT = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	if uint32(gT) <= uint32(al) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5]))) = al + dG
	gU = *(*int32)(unsafe.Add(a, _consts[7]))
	gV = 37
	*(*uint8)(unsafe.Add(a, uint32(gU+int32(uint32(al)>>4)))) = uint8(gV)
	g = al
aw:
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gX+g))) = 0
	am = g + 32
	dH = 0
ax:
	dI = 0
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = gY + am
	*(*uint8)(unsafe.Add(a, uint32(dJ+-16))) = uint8(dI)
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(dJ+-24))) = bS
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = gZ + am
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(dK+-8))) = bS
	dL = dH + 2
	if 4 != dL {
		am = am + 32
		dH = dL
		goto ax
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g0+g)+4)) = 4
	u = c + g
	*(*uint8)(unsafe.Add(a, uint32(u)+48)) = uint8(bR)
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = N
	if uint32(base.I32_wrap_i64(bR)) < 3 {
		goto k
	}
	g1 = 0
	dM = *(*int32)(unsafe.Add(a, _consts[14]))
	if dM == g1 {
		goto k
	}
	if uint32(g) < uint32(dM) {
		goto ay
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[16]))
	dN = int32(uint32(g) >> 5)
	dO = g2 + dN&134217472 + dN&224
	eW = *(*int64)(unsafe.Add(a, uint32(dO)))
	eX = *(*int64)(unsafe.Add(a, uint32(dO)+16))
	if eW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eX^-1) == 0 {
		goto k
	}
ay:
	g3 = *(*int32)(unsafe.Add(a, _consts[15]))
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g3+int32(uint32(g)>>9)))) = uint8(g4)
k:
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+64)) = uint8(dP)
	*(*float64)(unsafe.Add(a, uint32(u)+56)) = A
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4613937818241073152
	g5 = 72
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(g5)
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = ao
	g6 = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if dQ == g6 {
		goto x
	}
	if uint32(g) < uint32(dQ) {
		goto az
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[16]))
	dR = int32(uint32(g) >> 5)
	dS = g7 + dR&134217472 + dR&224
	eY = *(*int64)(unsafe.Add(a, uint32(dS)))
	eZ = *(*int64)(unsafe.Add(a, uint32(dS)+16))
	if eY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eZ^-1) == 0 {
		goto x
	}
az:
	g8 = *(*int32)(unsafe.Add(a, _consts[15]))
	g9 = 1
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(g)>>9)))) = uint8(g9)
x:
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[40]))
	dT = Fn2518(m, ha, 6)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = dT + hc
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(dU))) = hb + 9
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = an
	bT = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(dT)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bU
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	Fn1155(m, b+912, b+240, b+224)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if he != 6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 4506417125916672
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e2
	dV = b + 208
	o = *(*float64)(unsafe.Add(a, uint32(dV)))
	bV = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	bW = bV + -1
	if 3 < uint64(bW) {
		goto l
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aA
	}
	bX = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bX) {
		goto aB
	}
	bY = bX
aC:
	Z = bY
y:
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[36]))) = 1
	if Z == 0 {
		goto aD
	}
	b0 = Z
aE:
	*(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[37]))) = b0
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	d0 = b + 192
	p = *(*float64)(unsafe.Add(a, uint32(d0)))
	b1 = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto m
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aF
	}
	b3 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(b3) {
		goto aG
	}
	b4 = b3
aH:
	aa = b4
z:
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[36]))) = 2
	if aa == 0 {
		goto aI
	}
	b6 = aa
aJ:
	*(*int64)(unsafe.Add(a, uint32(d4)+uint32(_consts[38]))) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 2
	b7 = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b7
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	Fn2483(m, b+688, b+176, b+160, b+144, b+128)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto j
S:
	fd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v = *(*int64)(unsafe.Add(a, uint32(D+fd)+8))
	if v == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = aJ
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = aJ
		J = I
		goto d
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
		J = I
		goto d
	}
	if v&4398046511104 != 0 {
		ca = b + 912
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		fe = *(*int32)(unsafe.Add(a, uint32(E)))
		J = fe
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	J = I
	goto d
T:
	if w&4398046511104 != 0 {
		cb = b + 912
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		eb = *(*int64)(unsafe.Add(a, uint32(b)+920))
		hq = *(*float64)(unsafe.Add(a, uint32(b)+912))
		B = eb
		G = hq
		goto b
	}
	B = int64(uint64(w)>>43) & 255
	G = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto b
h:
	O = aO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
aK:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cf = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aL:
	O = base.I64_extend_i32_u(cf) | -2212217395085312
	goto u
W:
	aR = 9221120237041090560
	goto X
A:
	fj = 0
	cd = Fn2518(m, fj, 4)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = cd + fk
	aS = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(h, float64(0))
	if uint64(aS) < 4294967296 {
		goto aM
	}
	ce = 2
aN:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ce
	cf = cd
	goto aL
aM:
	ce = 1
	goto aN
Y:
	aT = -2243003720663040
	goto Z
i:
	P = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
aO:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	ck = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aP:
	P = base.I64_extend_i32_u(ck) | -2212217395085312
	goto v
ab:
	aX = 9221120237041090560
	goto ac
B:
	fl = 0
	ci = Fn2518(m, fl, 4)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = ci + fm
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(i, float64(0))
	if uint64(aY) < 4294967296 {
		goto aQ
	}
	cj = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cj
	ck = ci
	goto aP
aQ:
	cj = 1
	goto aR
ad:
	aZ = -2243003720663040
	goto ae
ai:
	if C&4398046511104 != 0 {
		cn = b + 912
		*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		hr = *(*float64)(unsafe.Add(a, uint32(b)+912))
		H = hr
		goto c
	}
	H = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto c
ak:
	cp = -1
	goto al
w:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = A
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a2
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	el = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	en = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = en
	Fn1160(m, b+912, b+624, b+608, b+592)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto am
ao:
	fu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+fu)))
	if x == 0 {
		a4 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = a4
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = a4
		goto e
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
		goto e
	}
	if x&4398046511104 != 0 {
		cq = b + 912
		*(*int64)(unsafe.Add(a, uint32(cq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto e
ap:
	fy = Fn2540(m, ct, 72)
	a = m.M
	K = fy
	goto aq
as:
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX<<1)+uint32(_consts[4]))))
	ax = cX * 12
	ah = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	if uint32(f4) <= uint32(ah) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5]))) = ah + cY
	f5 = *(*int32)(unsafe.Add(a, _consts[7]))
	f6 = 37
	*(*uint8)(unsafe.Add(a, uint32(f5+int32(uint32(ah)>>4)))) = uint8(f6)
	e = ah
aT:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f8+e))) = 0
	ai = e + 32
	cZ = 0
aU:
	c0 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = f9 + ai
	*(*uint8)(unsafe.Add(a, uint32(c1+-16))) = uint8(c0)
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c1+-24))) = bv
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = ga + ai
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(c2+-8))) = bv
	c3 = cZ + 2
	if 4 != c3 {
		ai = ai + 32
		cZ = c3
		goto aU
	}
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gb+e)+4)) = 4
	s = c + e
	*(*uint8)(unsafe.Add(a, uint32(s)+48)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(s)+40)) = N
	gc = base.B2i32(uint32(L) < 3)
	if uint32(L) < 3 {
		goto n
	}
	gd = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c4 == gd {
		goto n
	}
	if uint32(e) < uint32(c4) {
		goto aV
	}
	ge = *(*int32)(unsafe.Add(a, _consts[16]))
	c5 = int32(uint32(e) >> 5)
	c6 = ge + c5&134217472 + c5&224
	eF = *(*int64)(unsafe.Add(a, uint32(c6)))
	eG = *(*int64)(unsafe.Add(a, uint32(c6)+16))
	if eF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(eG^-1) == 0 {
		goto n
	}
aV:
	gf = *(*int32)(unsafe.Add(a, _consts[15]))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(e)>>9)))) = uint8(gg)
n:
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+64)) = uint8(c7)
	*(*float64)(unsafe.Add(a, uint32(s)+56)) = A
	*(*uint8)(unsafe.Add(a, uint32(s)+32)) = uint8(c7)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4607182418800017408
	gh = 72
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gh)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = ao
	gi = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c8 == gi {
		goto C
	}
	if uint32(e) < uint32(c8) {
		goto aW
	}
	gj = *(*int32)(unsafe.Add(a, _consts[16]))
	c9 = int32(uint32(e) >> 5)
	da = gj + c9&134217472 + c9&224
	eH = *(*int64)(unsafe.Add(a, uint32(da)))
	eI = *(*int64)(unsafe.Add(a, uint32(da)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(eI^-1) == 0 {
		goto C
	}
aW:
	gk = *(*int32)(unsafe.Add(a, _consts[15]))
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(e)>>9)))) = uint8(gl)
C:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[40]))
	db = gn + 9
	dc = Fn2518(m, gm, 6)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = dc + gp
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(dd))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(dc)
	de = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[4]))))
	ay = de * 12
	aj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[5])))
	gq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	if uint32(gq) <= uint32(aj) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[5]))) = aj + df
	gr = *(*int32)(unsafe.Add(a, _consts[7]))
	gs = 37
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(aj)>>4)))) = uint8(gs)
	f = aj
aY:
	gu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gu+f))) = 0
	ak = f + 32
	dg = 0
aZ:
	dh = 0
	gv = *(*int32)(unsafe.Add(a, _consts[1]))
	di = gv + ak
	*(*uint8)(unsafe.Add(a, uint32(di+-16))) = uint8(dh)
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(di+-24))) = bw
	gw = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = gw + ak
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(dj+-8))) = bw
	dk = dg + 2
	if 4 != dk {
		ak = ak + 32
		dg = dk
		goto aZ
	}
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gx+f)+4)) = 4
	t = c + f
	*(*uint8)(unsafe.Add(a, uint32(t)+48)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = N
	if uint32(L) < 3 {
		goto o
	}
	gy = 0
	dl = *(*int32)(unsafe.Add(a, _consts[14]))
	if dl == gy {
		goto o
	}
	if uint32(f) < uint32(dl) {
		goto a0
	}
	gz = *(*int32)(unsafe.Add(a, _consts[16]))
	dm = int32(uint32(f) >> 5)
	dn = gz + dm&134217472 + dm&224
	eJ = *(*int64)(unsafe.Add(a, uint32(dn)))
	eK = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if eJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(eK^-1) == 0 {
		goto o
	}
a0:
	gA = *(*int32)(unsafe.Add(a, _consts[15]))
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(f)>>9)))) = uint8(gB)
o:
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+64)) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(t)+56)) = A
	*(*uint8)(unsafe.Add(a, uint32(t)+32)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4611686018427387904
	gC = 72
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(gC)
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = ao
	gD = 0
	dp = *(*int32)(unsafe.Add(a, _consts[14]))
	if dp == gD {
		goto D
	}
	if uint32(f) < uint32(dp) {
		goto a1
	}
	gE = *(*int32)(unsafe.Add(a, _consts[16]))
	dq = int32(uint32(f) >> 5)
	dr = gE + dq&134217472 + dq&224
	eL = *(*int64)(unsafe.Add(a, uint32(dr)))
	eM = *(*int64)(unsafe.Add(a, uint32(dr)+16))
	if eL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(eM^-1) == 0 {
		goto D
	}
a1:
	gF = *(*int32)(unsafe.Add(a, _consts[15]))
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(gF+int32(uint32(f)>>9)))) = uint8(gG)
D:
	gH = 0
	ds = Fn2518(m, gH, 6)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = ds + gI
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(dt))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ds)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = an
	bx = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = by
	eN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	Fn1155(m, b+912, b+496, b+480)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if gK != 6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 4506417125916672
	eO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eP
	du = b + 464
	l = *(*float64)(unsafe.Add(a, uint32(du)))
	bz = *(*int64)(unsafe.Add(a, uint32(du)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto p
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto a2
	}
	bB = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bB) {
		goto a3
	}
	bC = bB
a4:
	W = bC
E:
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[36]))) = 1
	if W == 0 {
		goto a5
	}
	bE = W
a6:
	*(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[37]))) = bE
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eR
	dz = b + 448
	n = *(*float64)(unsafe.Add(a, uint32(dz)))
	bF = *(*int64)(unsafe.Add(a, uint32(dz)+8))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto q
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto a7
	}
	bH = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bH) {
		goto a8
	}
	bI = bH
a9:
	X = bI
F:
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[36]))) = 2
	if X == 0 {
		goto ba
	}
	bK = X
bb:
	*(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[38]))) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 2
	bL = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bL
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	eS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	Fn2483(m, b+832, b+432, b+416, b+400, b+384)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto j
ar:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[4]))))
	at = cw * 12
	af = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5])))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	if uint32(fA) <= uint32(af) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5]))) = af + cx
	fB = *(*int32)(unsafe.Add(a, _consts[7]))
	fC = 37
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(af)>>4)))) = uint8(fC)
	d = af
bd:
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(fE+d))) = 0
	ag = d + 32
	cy = 0
be:
	cz = 0
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = fF + ag
	*(*uint8)(unsafe.Add(a, uint32(cA+-16))) = uint8(cz)
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(cA+-24))) = bc
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = fG + ag
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(cz)
	*(*int64)(unsafe.Add(a, uint32(cB+-8))) = bc
	cC = cy + 2
	if 4 != cC {
		ag = ag + 32
		cy = cC
		goto be
	}
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(fH+d)+4)) = 4
	r = c + d
	*(*uint8)(unsafe.Add(a, uint32(r)+48)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = N
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto r
	}
	fI = 0
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	if cD == fI {
		goto r
	}
	if uint32(d) < uint32(cD) {
		goto bf
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[16]))
	cE = int32(uint32(d) >> 5)
	cF = fJ + cE&134217472 + cE&224
	eq = *(*int64)(unsafe.Add(a, uint32(cF)))
	er = *(*int64)(unsafe.Add(a, uint32(cF)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(er^-1) == 0 {
		goto r
	}
bf:
	fK = *(*int32)(unsafe.Add(a, _consts[15]))
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(d)>>9)))) = uint8(fL)
r:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+64)) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(r)+56)) = A
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	fM = 72
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(fM)
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = ao
	fN = 0
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	if cH == fN {
		goto G
	}
	if uint32(d) < uint32(cH) {
		goto bg
	}
	fO = *(*int32)(unsafe.Add(a, _consts[16]))
	cI = int32(uint32(d) >> 5)
	cJ = fO + cI&134217472 + cI&224
	es = *(*int64)(unsafe.Add(a, uint32(cJ)))
	et = *(*int64)(unsafe.Add(a, uint32(cJ)+16))
	if es&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(et^-1) == 0 {
		goto G
	}
bg:
	fP = *(*int32)(unsafe.Add(a, _consts[15]))
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(d)>>9)))) = uint8(fQ)
G:
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[40]))
	cK = Fn2518(m, fR, 6)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, _consts[1]))
	cL = cK + fT
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(cL))) = fS + 9
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(cK)
	hs = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = c + base.I32_trunc_sat_f64_u(hs)
	fU = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(fU) < 3 {
		goto bh
	}
	fV = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if 2 < uint32(fV) {
		goto bi
	}
bh:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bd
g:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ev
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	bf = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	Fn1155(m, b+912, b+368, b+352)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if fY != 6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 4506417125916672
	ex = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ey
	cN = b + 336
	j = *(*float64)(unsafe.Add(a, uint32(cN)))
	bh = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	bi = bh + -1
	if 3 < uint64(bi) {
		goto s
	}
	switch base.I32_wrap_i64(bi) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bj
	}
	bj = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bj) {
		goto bk
	}
	bk = bj
bl:
	T = bk
H:
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[36]))) = 1
	if T == 0 {
		goto bm
	}
	bm = T
bn:
	*(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[37]))) = bm
	ez = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eA
	cS = b + 320
	k = *(*float64)(unsafe.Add(a, uint32(cS)))
	bn = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto t
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bo
	}
	bp = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bp) {
		goto bp
	}
	bq = bp
bq:
	U = bq
I:
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[36]))) = 2
	if U == 0 {
		goto br
	}
	bs = U
bs:
	*(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[38]))) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = 2
	bt = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bt
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	eB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	Fn2483(m, b+832, b+304, b+288, b+272, b+256)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto j
bc:
	fD = Fn2540(m, cx, 37)
	a = m.M
	d = fD
	goto bd
bi:
	fW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+fW)+16))
	if y == 0 {
		be = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = be
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = be
		goto g
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
		goto g
	}
	if y&4398046511104 != 0 {
		cM = b + 912
		*(*int64)(unsafe.Add(a, uint32(cM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
s:
	T = bh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto H
bj:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto s
	}
bt:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	cQ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bu:
	T = base.I64_extend_i32_u(cQ) | -2212217395085312
	goto H
bk:
	bk = 9221120237041090560
	goto bl
J:
	fZ = 0
	cO = Fn2518(m, fZ, 4)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = cO + f0
	bl = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(j, float64(0))
	if uint64(bl) < 4294967296 {
		goto bv
	}
	cP = 2
bw:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cP
	cQ = cO
	goto bu
bv:
	cP = 1
	goto bw
bm:
	bm = -2243003720663040
	goto bn
t:
	U = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto I
bo:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto t
	}
bx:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	cV = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
by:
	U = base.I64_extend_i32_u(cV) | -2212217395085312
	goto I
bp:
	bq = 9221120237041090560
	goto bq
K:
	f1 = 0
	cT = Fn2518(m, f1, 4)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cT + f2
	br = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(k, float64(0))
	if uint64(br) < 4294967296 {
		goto bz
	}
	cU = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cU
	cV = cT
	goto by
bz:
	cU = 1
	goto bA
br:
	bs = -2243003720663040
	goto bs
aS:
	f7 = Fn2540(m, cY, 37)
	a = m.M
	e = f7
	goto aT
aX:
	gt = Fn2540(m, df, 37)
	a = m.M
	f = gt
	goto aY
p:
	W = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto E
a2:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto p
	}
bB:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	dx = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bC:
	W = base.I64_extend_i32_u(dx) | -2212217395085312
	goto E
a3:
	bC = 9221120237041090560
	goto a4
L:
	gL = 0
	dv = Fn2518(m, gL, 4)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, _consts[1]))
	az = dv + gM
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(l, float64(0))
	if uint64(bD) < 4294967296 {
		goto bD
	}
	dw = 2
bE:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dw
	dx = dv
	goto bC
bD:
	dw = 1
	goto bE
a5:
	bE = -2243003720663040
	goto a6
q:
	X = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto F
a7:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bF
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto q
	}
bF:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	dC = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bG:
	X = base.I64_extend_i32_u(dC) | -2212217395085312
	goto F
a8:
	bI = 9221120237041090560
	goto a9
M:
	gN = 0
	dA = Fn2518(m, gN, 4)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = dA + gO
	bJ = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(n, float64(0))
	if uint64(bJ) < 4294967296 {
		goto bH
	}
	dB = 2
bI:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dB
	dC = dA
	goto bG
bH:
	dB = 1
	goto bI
ba:
	bK = -2243003720663040
	goto bb
au:
	gS = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+gS)+8))
	if z == 0 {
		bO = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = bO
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = bO
		goto f
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = z
		goto f
	}
	if z&4398046511104 != 0 {
		dE = b + 912
		*(*int64)(unsafe.Add(a, uint32(dE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto f
av:
	gW = Fn2540(m, dG, 37)
	a = m.M
	g = gW
	goto aw
l:
	Z = bV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto y
aA:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bJ
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto l
	}
bJ:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dY = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bK:
	Z = base.I64_extend_i32_u(dY) | -2212217395085312
	goto y
aB:
	bY = 9221120237041090560
	goto aC
N:
	hf = 0
	dW = Fn2518(m, hf, 4)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = dW + hg
	bZ = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(o, float64(0))
	if uint64(bZ) < 4294967296 {
		goto bL
	}
	dX = 2
bM:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = dX
	dY = dW
	goto bK
bL:
	dX = 1
	goto bM
aD:
	b0 = -2243003720663040
	goto aE
m:
	aa = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto z
aF:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bN
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto m
	}
bN:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	d3 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bO:
	aa = base.I64_extend_i32_u(d3) | -2212217395085312
	goto z
aG:
	b4 = 9221120237041090560
	goto aH
O:
	hh = 0
	d1 = Fn2518(m, hh, 4)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = d1 + hi
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(p, float64(0))
	if uint64(b5) < 4294967296 {
		goto bP
	}
	d2 = 2
bQ:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = d2
	d3 = d1
	goto bO
bP:
	d2 = 1
	goto bQ
aI:
	b6 = -2243003720663040
	goto aJ
}
func Fn1449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, bu, b, ak, G, H, I, e, h, f, al, bv, am, an, ao, bw int32
	var bx, by, ap, aq, bz, bA, ar, W, X, z, as, bB, bC, at, bD, au int32
	var bE, av, aw, j, k, ax, bF, bG, bH, bI, bJ, bK, bL, ay, az, aA int32
	var aB, A, bM, c, bN, J, bO, aC, bP, bQ, p, q, aD, aE, bR, bS int32
	var g, bT, K, L, Y, aF, Z, aG, bU, bV, bW, aH, aI, aa, bX, bY int32
	var aJ, ab, ac, B, aK, bZ, b0, aL, b1, aM, b2, aN, aO, t, N, aP int32
	var C, b3, b4, b5, b6, b7, ad, b8, b9, ca, aQ, cb, cc, aR, aS, cd int32
	var ce, aT, ae, af, D, aU, cf, cg, aV, ch, aW, ci, aX, aY, O, P int32
	var aZ, cj, ck, cl, cm, cn, l, i, co, a0, E, n, a1, ag, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, a2, a3, ah, a4, a5, cz, ai, cA int32
	var cB, cC, cD int32
	var d, u, cE, cF, v, cG, cH, w, cI, cJ, cK, cL, cM, a6, cN, a7 int64
	var o, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, x, a8, a9, y, ba int64
	var bb, bc, cY, cZ, c0, c1, c2, c3, bd, Q, c4, c5, R, c6, c7, c8 int64
	var c9, da, db, dc, dd, r, de, df, be, bf, bg, S, dg, dh, di, dj int64
	var bh, bi, bj, bk, bl, s, bm, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, T, dG, dH int64
	var dI, dJ, bn, bo, bp, U, dK, dL, dM, bq int64
	var dN, br, dO, bs, dP, dQ, dR, aj, dS, dT, bt, V, dU float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bA, bB, bG, bJ, bP, bW, bY, bZ, b4, b6, cc, ce, cf, ck, cm
	F = 0
	bu = m.G0
	b = bu - 1072
	m.G0 = b
	ak = -1
	G = F
	H = F
	I = F
	e = F
x:
	switch ak + -1 {
	case 0:
		j = G
		k = H
		ax = I
		goto h
	case 1:
		t = G
		N = H
		aP = I
		C = e
		goto i
	case 2:
		O = G
		P = H
		aZ = I
		goto j
	default:
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	f = h + l1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if al != 11 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	Fn2523(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	m.G0 = b + 1072
	return
a:
	cy = int32(m.ExcTag)
	dM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cy == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
e:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bp
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	dK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	Fn1716(m, b+640, b+104, b+88, b+72)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
f:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	goto e
g:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i)+33)))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+904))
	if co != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	if base.F64_ne(bt, float64(0)) != 0 {
		goto C
	}
	V = float64(2)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = V
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	switch a0 + -67 {
	case 0:
		goto k
	case 1, 2, 3, 4:
		goto E
	case 5:
		goto F
	default:
	}
	if a0 == 195 {
		goto k
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	Fn1155(m, b+864, b+328, b+312)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
l:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	dI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	Fn1716(m, b+560, b+296, b+280, b+264)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
j:
	if aZ != 0 {
		goto G
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bg
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dh
	Fn1716(m, b+624, b+504, b+488, b+472)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cl + -1
	di = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4607182418800017408
	bh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	dS = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	l = O
	i = P
	goto g
H:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = df
	if al != 0 {
		goto I
	}
	aj = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aj
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if cb != 6 {
		l = h
		i = f
		goto g
	}
	cc = 0
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aS
	cd = *(*int32)(unsafe.Add(a, _consts[28]))
	if aR < cd {
		aW = aS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	ce = 0
	aT = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	if aT <= ae {
		aU = ae
		goto K
	}
	af = ae
L:
	if af != 0 {
		goto M
	}
	D = 8
N:
	if D < aT {
		af = D
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = D
	aU = D
K:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[29]))
	aV = Fn933(m, cg, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = aV
	if aV != 0 {
		goto O
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if aP != 0 {
		goto P
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = t
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	Fn2483(m, b+688, b+56, b+40, b+24, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b5 + -1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = p
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	aD = b + 720
	aE = b + 120
	bR = 0
	bS = m.G0
	g = bS - 48
	m.G0 = g
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn2617(m, bR, 2)
	a = m.M
	L = bT + K
	dQ = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = dQ
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*uint8)(unsafe.Add(a, uint32(L)+32)) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto Q
	}
	Fn2567(m, K)
	a = m.M
Q:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	aF = 0
	Z = Fn2609(m, aF, Y)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[40]))
	bU = Fn2616(m, aG+Y, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(bU)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c4
	Fn2615(m, Z, aF, g+16)
	a = m.M
	bV = Fn2616(m, aG+3, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = c5
	Fn2615(m, Z, 1, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(Z)
	m.G0 = g + 48
	bW = 0
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	aI = aH + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	dR = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aa = base.I32_trunc_sat_f64_u(dR)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aa)
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	if aH < bX {
		aM = aI
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = p
	bY = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	if aJ <= ab {
		aK = ab
		goto R
	}
	ac = ab
S:
	if ac != 0 {
		goto T
	}
	B = 8
U:
	if B < aJ {
		ac = B
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = B
	aK = B
R:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = Fn933(m, b0, aK*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = aL
	if aL != 0 {
		goto V
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if ax != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	Fn1312(m, b+784, b+216)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bH + -1
	br = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = br
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a6
	bI = *(*int32)(unsafe.Add(a, _consts[41]))
	if bI != 0 {
		a7 = a6
		bs = br
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	bJ = Fn1363(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+976)))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+984))
	a7 = cN
	bs = dO
X:
	if base.I32_wrap_i64(a7) != 6 {
		p = j
		q = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(bs) != 57624 {
		p = j
		q = k
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	bL = 0
	ay = Fn1251(m, b+200, b+184, bL)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	az = 1
	aA = Fn1251(m, b+168, b+152, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	aB = b + 736
	A = b + 136
	bM = m.G0
	c = bM - 96
	m.G0 = c
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = *(*float64)(unsafe.Add(a, uint32(A)))
	J = bN + base.I32_trunc_sat_f64_u(dP)
	*(*uint8)(unsafe.Add(a, uint32(J)+34)) = uint8(az)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	switch bO {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	y = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18444492273895866367 < uint64(y) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
o:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	Fn1252(m, c+64, aA, c)
	a = m.M
p:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bc
	m.G0 = c + 96
	goto b
y:
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	if 18444492273895866367 < uint64(u) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u
q:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	v = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 18444492273895866367 < uint64(v) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
r:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cH
	w = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18444492273895866367 < uint64(w) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
s:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
	bw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bw != 1 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bx != 6 {
		p = h
		q = f
		goto c
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(dN) != 62552 {
		p = h
		q = f
		goto c
	}
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if cK != 32 {
		p = h
		q = f
		goto c
	}
	by = 0
	ap = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = ap + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aq
	bz = *(*int32)(unsafe.Add(a, _consts[28]))
	if ap < bz {
		au = aq
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	bA = 0
	ar = *(*int32)(unsafe.Add(a, _consts[27]))
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	if ar <= W {
		as = W
		goto ae
	}
	X = W
af:
	if X != 0 {
		goto ag
	}
	z = 8
ah:
	if z < ar {
		X = z
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = z
	as = z
ae:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	at = Fn933(m, bC, as*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = at
	if at != 0 {
		goto ai
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if u&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
		am = b + 832
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
ac:
	if v&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
		an = b + 816
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto r
ad:
	if w&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
		ao = b + 800
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto s
t:
	bE = *(*int32)(unsafe.Add(a, _consts[29]))
	av = bE + au*164 + -164
	aw = b + 524
	if aw == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	j = h
	k = f
	ax = 0
	goto h
ai:
	bD = *(*int32)(unsafe.Add(a, _consts[27]))
	au = bD
	goto t
ag:
	z = X << 1
	goto ah
aj:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	Fn1073(m, b+1040, b+248, b+232)
	a = m.M
	goto b
Z:
	x = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18444492273895866367 < uint64(x) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = x
u:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a8
	Fn1252(m, c+64, ay, c+48)
	a = m.M
	goto p
Y:
	cU = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cV
	aC = c + 80
	Fn1620(m, aC, c+32, ay)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cX
	Fn1566(m, aC, c+16, aA)
	a = m.M
	goto p
ak:
	if x&4398046511104 != 0 {
		Fn2519(m, c+64, x)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto u
aa:
	if y&4398046511104 != 0 {
		Fn2519(m, c+64, y)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto o
n:
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	aN = b2 + aM*164 + -164
	aO = b + 524
	if aO == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	t = p
	N = q
	aP = 0
	C = aa
	goto i
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	aM = b1
	goto n
T:
	B = ac << 1
	goto U
al:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b7 + -1
	dc = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dd
	ad = t + C
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(b8) < 2 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(b9) <= 1 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	r = *(*int64)(unsafe.Add(a, uint32(t+ca)+8))
	if r == 0 {
		goto f
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
		goto e
	}
	if r&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = N
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = t
		aQ = b + 672
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
I:
	aj = float64(0)
	goto J
m:
	ci = *(*int32)(unsafe.Add(a, _consts[29]))
	aX = ci + aW*164 + -164
	aY = b + 524
	if aY == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	O = h
	P = f
	aZ = 0
	goto j
O:
	ch = *(*int32)(unsafe.Add(a, _consts[27]))
	aW = ch
	goto m
M:
	D = af << 1
	goto N
am:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cn + -1
	bi = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 0
	bk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	dT = *(*float64)(unsafe.Add(a, uint32(b)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	l = O
	i = P
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
	Fn1120(m, b+864, b+392, b+376)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto l
B:
	if base.F64_eq(bt, float64(0)) != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	du = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dx
	Fn1250(m, b+544, b+424, b+408)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
C:
	V = float64(1)
	goto D
F:
	E = base.I32_trunc_sat_f64_u(V)
	if 2147483646 < uint32(E) {
		goto v
	}
	if base.F64_ne(V, base.F64_convert_i32_u(E)) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	n = b + 848
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = a1 + base.I32_trunc_sat_f64_u(dU)
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(cp) <= uint32(E) {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(E) < uint32(cq) {
		goto ap
	}
ao:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(n))) = bl
d:
	do = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dp
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	Fn1155(m, b+848, b+360, b+344)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(a1+cr+E<<3)))
	if s == 0 {
		bm = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bm
		*(*int64)(unsafe.Add(a, uint32(n))) = bm
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn2519(m, n, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dB
	Fn1073(m, b+528, b+456, b+440)
	a = m.M
	goto b
z:
	a2 = int32(dM)
	m.G0 = b
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = b + 524
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if a5 == 0 {
		goto w
	}
	if a4 == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cz == a4 {
		goto aq
	}
	ai = 0
ar:
	if ai != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		cB = *(*int32)(unsafe.Add(a, uint32(b)+1064))
		cC = *(*int32)(unsafe.Add(a, uint32(b)+1060))
		ak = ai
		G = cA
		H = cB
		I = a3
		e = cC
		goto x
	}
	Fn21(m, ah, a3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ai = a5
	goto ar
}
func Fn1530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, bP, b, aS, x, Z, aa, ab, aE, bQ, bR, d, g, c, bS, bT int32
	var bU, aT, aU, aF, y, aV, ac, bV, bW, aW, bX, ad, bY, bZ, aX, b0 int32
	var aY, aZ, b1, b2, a0, aG, aH, R, a1, b3, b4, a2, b5, a3, b6, a4 int32
	var a5, o, e, h, i, a6, b7, b8, b9, a7, ca, cb, a8, a9, cc, cd int32
	var ba, aI, aJ, S, bb, ce, cf, bc, cg, bd, ch, be, bf, E, F, G int32
	var H, bg, ci, cj, ck, ae, af, ag, ah, cl, cm, cn, T, I, co, t int32
	var bh, bi, cp, ai, cq, cr, cs, ct, cu, aj, ak, al, U, cv, cw, am int32
	var an, ao, ap, bj, cx, bk, bl, aK, aq, cy, cz, cA, cB, ar, cC, cD int32
	var as, bm, bn, bo, cE, cF, cG, bp, bq, aL, br, bs, cH, aM, cI, cJ int32
	var cK, cL, cM int32
	var bt, j, p, aN, cN, cO, bu, f, bv, aO, cP, z, cQ, u, k, q float64
	var aP, cR, V, J, K, at, W, cS, cT, cU, cV, au, av, aw, ax, cW float64
	var bw, cX, cY float64
	var bx, l, r, v, cZ, c0, A, by, c1, aQ, B, c2, C, D, c3, w int64
	var n, s, aR, L, c4, X, bz, N, c5, c6, O, P, c7, c8, ay, Y int64
	var c9, da, bA, bB, az, db, dc, bC, dd, de, df, dg, dh, di, dj, dk int64
	var dl, bD, bE, bF, bG, dm, dn, aA, aB, bH, bI, aC, aD, bJ, bK, bL int64
	var bM, do, dp, dq, bN, bO, dr, ds, dt, du, dv, dw, dx int64
	_, _, _, _, _, _, _, _ = b0, b2, b3, cb, cd, ce, cj, cm
	Q = 0
	bt = float64(0)
	bx = 0
	bP = m.G0
	b = bP - 832
	m.G0 = b
	aS = -1
	j = bt
	l = bx
	p = bt
	r = bx
	x = Q
	Z = Q
	aa = Q
	ab = Q
	aE = Q
s:
	switch aS + -1 {
	case 0:
		k = j
		n = l
		q = p
		s = r
		o = x
		e = Z
		h = aa
		i = ab
		a6 = aE
		goto i
	case 1:
		J = j
		O = l
		K = p
		P = r
		E = x
		F = Z
		G = aa
		H = ab
		bg = aE
		goto j
	default:
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ab
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn1529(m, b+576, b+312)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aN = float64(0)
	bR = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = base.I32_trunc_sat_f64_u(cN)
	c = d + g
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS == bR {
		f = aN
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT == 0 {
		f = aN
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+bU)))
	if A == 0 {
		f = aN
		goto b
	}
	if 18444492273895866367 < uint64(A) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	f = base.F64_reinterpret_i64(A)
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	y = x
	aV = base.I32_trunc_sat_f64_s(f)
u:
	switch aV {
	case 0:
		bv = float64(3)
		goto v
	default:
	case 3:
		aw = j
		aC = l
		ax = p
		aD = r
		am = y
		an = c
		ao = d
		ap = g
		goto l
	}
	bv = float64(2)
v:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	Fn2615(m, g, 0, b+296)
	a = m.M
	aO = float64(0)
	aQ = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ac) < 3 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bV) < 3 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+bW)+16))
	if B == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(B) {
		goto w
	}
	z = base.F64_reinterpret_i64(B)
	C = 1
	ad = ac
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = z
	if uint32(ad) < 6 {
		u = aO
		w = aQ
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bY) < 6 {
		u = aO
		w = aQ
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+bZ)+40))
	if D == 0 {
		u = aO
		w = aQ
		goto c
	}
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	u = base.F64_reinterpret_i64(D)
	w = 1
c:
	b0 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[27]))
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = u
	b1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if aY < b1 {
		a3 = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	b2 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	if a0 <= aG {
		a1 = aG
		goto y
	}
	aH = aG
z:
	if aH != 0 {
		goto A
	}
	R = 8
B:
	if R < a0 {
		aH = R
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = R
	a1 = R
y:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[29]))
	a2 = Fn933(m, b4, a1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = a2
	if a2 != 0 {
		goto C
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 832
	return
a:
	cG = int32(m.ExcTag)
	dv = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cG == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
l:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	bj = b + 752
	cx = 2
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[4]))))
	aK = bk * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5])))
	cy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	if uint32(cy) <= uint32(aq) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))) = aq + bl
	cz = *(*int32)(unsafe.Add(a, _consts[7]))
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(aq)>>4)))) = uint8(cA)
	ar = aq
H:
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_convert_i32_u(ar)
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	as = cD + ar
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(cx)
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 65536
	bm = ar + 16
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto I
	}
	bo = bn
J:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bo
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	cW = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bw = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cW))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	do = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	dp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	Fn1176(m, b+720, b+88, b+72, b+56, 344506837)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	bO = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	dr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	dt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	Fn1176(m, b+688, b+40, b+24, b+8, 931225541)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto D
g:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cw + -1
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn2615(m, U, cv, b+104)
	a = m.M
	aw = au
	aC = aA
	ax = av
	aD = aB
	am = aj
	an = ak
	ao = al
	ap = U
	goto l
n:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ct + -1
	bD = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	Fn2615(m, i, cs, b+280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	dm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	Fn2536(m, b+264)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto n
L:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cn + -1
	bA = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	db = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	T = b + 200
	I = b + 184
	co = m.G0
	t = co - 32
	m.G0 = t
	bC = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bC != 1 {
		goto M
	}
	dd = *(*int64)(unsafe.Add(a, uint32(I)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(T)))
	cT = *(*float64)(unsafe.Add(a, uint32(I)))
	ai = base.B2i32(dd == 1) & base.F64_eq(cS, cT)
h:
	m.G0 = t + 32
	if ai != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	di = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	Fn1503(m, b+400, b+168)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	dk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	Fn2536(m, b+152)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto n
o:
	if base.I32_wrap_i64(Y) != 0 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		au = at
		aA = ay
		av = W
		aB = Y
		aj = ae
		ak = af
		al = ag
		U = ah
		goto g
	}
O:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ah
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = da
	Fn1017(m, b+384, b+120)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	au = at
	aA = ay
	av = W
	aB = Y
	aj = ae
	ak = af
	al = ag
	U = ah
	goto g
j:
	if bg != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	Fn1017(m, b+448, b+136)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ck + -1
	at = J
	ay = O
	W = K
	Y = P
	ae = E
	af = F
	ag = G
	ah = H
	goto o
i:
	if a6 != 0 {
		goto K
	}
	aP = float64(0)
	aR = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b7) < 7 {
		V = aP
		X = aR
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b8) < 7 {
		V = aP
		X = aR
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int64)(unsafe.Add(a, uint32(h+b9)+48))
	if L == 0 {
		V = aP
		X = aR
		goto d
	}
	if uint64(L) <= 18444492273895866367 {
		goto p
	}
	if L&4398046511104 == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	a7 = b + 512
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+520)))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	V = cR
	X = c4
d:
	if X != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto Q
	}
p:
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	Fn1531(m, b+464, b+248, b+232, b+216)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	au = k
	aA = n
	av = q
	aB = s
	aj = o
	ak = e
	al = h
	U = i
	goto g
t:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aT = b + 560
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		cO = *(*float64)(unsafe.Add(a, uint32(b)+560))
		f = cO
		goto b
	}
	bu = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	f = bu
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	if base.F64_lt(f, float64(0)) != 0 {
		goto R
	}
	aU = 2147483647
S:
	if base.F64_ne(f, f) != 0 {
		goto T
	}
	aF = aU
U:
	y = aF
	aV = aF
	goto u
R:
	aU = -2147483648
	goto S
T:
	aF = 0
	goto U
e:
	z = float64(0)
	C = 0
	ad = ac
	goto f
w:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aW = b + 544
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		bX = *(*int32)(unsafe.Add(a, uint32(c)))
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
		cP = *(*float64)(unsafe.Add(a, uint32(b)+544))
		z = cP
		C = c2
		ad = bX
		goto f
	}
	z = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	C = int64(uint64(B)>>43) & 255
	ad = ac
	goto f
x:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aX = b + 528
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
		u = cQ
		w = c3
		goto c
	}
	u = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	w = int64(uint64(D)>>43) & 255
	goto c
m:
	b6 = *(*int32)(unsafe.Add(a, _consts[29]))
	a4 = b6 + a3*164 + -164
	a5 = b + 332
	if a5 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	k = u
	n = w
	q = z
	s = C
	o = y
	e = c
	h = d
	i = g
	a6 = 0
	goto i
C:
	b5 = *(*int32)(unsafe.Add(a, _consts[27]))
	a3 = b5
	goto m
A:
	R = aH << 1
	goto B
V:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if base.I32_wrap_i64(n) != 0 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		at = k
		ay = n
		W = q
		Y = s
		ae = o
		af = e
		ag = h
		ah = i
		goto o
	}
W:
	cb = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[27]))
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = a9
	cc = *(*int32)(unsafe.Add(a, _consts[28]))
	if a8 < cc {
		bd = a9
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	cd = 0
	ba = *(*int32)(unsafe.Add(a, _consts[27]))
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	if ba <= aI {
		bb = aI
		goto X
	}
	aJ = aI
Y:
	if aJ != 0 {
		goto Z
	}
	S = 8
aa:
	if S < ba {
		aJ = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = S
	bb = S
X:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[29]))
	bc = Fn933(m, cf, bb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = bc
	if bc != 0 {
		goto ab
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	V = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	X = int64(uint64(L)>>43) & 255
	goto d
q:
	ch = *(*int32)(unsafe.Add(a, _consts[29]))
	be = ch + bd*164 + -164
	bf = b + 332
	if bf == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	J = k
	O = n
	K = q
	P = s
	E = o
	F = e
	G = h
	H = i
	bg = 0
	goto j
ab:
	cg = *(*int32)(unsafe.Add(a, _consts[27]))
	bd = cg
	goto q
Z:
	S = aJ << 1
	goto aa
ac:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bi = base.I32_wrap_i64(bC)
	if bi&-129 != 67 {
		goto ad
	}
	if bh&-129 == 67 {
		de = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = de
		df = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(t))) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dh
		cp = Fn2631(m, t+16, t)
		a = m.M
		ai = cp
		goto h
	}
ad:
	if bi != bh {
		ai = 0
		goto h
	}
	cU = *(*float64)(unsafe.Add(a, uint32(T)))
	cV = *(*float64)(unsafe.Add(a, uint32(I)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(cU) == base.I32_trunc_sat_f64_u(cV))
	goto h
G:
	cB = Fn2540(m, bl, 7)
	a = m.M
	ar = cB
	goto H
I:
	bo = bm
	goto J
E:
	bp = int32(dv)
	m.G0 = b
	bq = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = b + 332
	bs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bs == 0 {
		goto r
	}
	if br == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cH == br {
		goto ae
	}
	aM = 0
af:
	if aM != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(b)+828))
		cJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
		cK = *(*int32)(unsafe.Add(a, uint32(b)+820))
		cL = *(*int32)(unsafe.Add(a, uint32(b)+816))
		dw = *(*int64)(unsafe.Add(a, uint32(b)+808))
		cX = *(*float64)(unsafe.Add(a, uint32(b)+800))
		dx = *(*int64)(unsafe.Add(a, uint32(b)+792))
		cY = *(*float64)(unsafe.Add(a, uint32(b)+784))
		aS = aM
		j = cY
		l = dx
		p = cX
		r = dw
		x = cL
		Z = cK
		aa = cJ
		ab = cI
		aE = bq
		goto s
	}
	Fn21(m, aL, bq)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aM = bs
	goto af
}
func Fn1707(m *base.Module) {
	a := m.M
	var ub, b, uc, dE, rA, ud, hW, hX, c, ue, uf, ug, hY, uh, rB, hZ int32
	var ui, h0, uj, uk, h1, h2, d, ul, um, un, h3, uo, e, up, dF, rC int32
	var uq, h4, h5, f, ur, us, ut, h6, uu, g, uv, dG, rD, uw, h7, h8 int32
	var h, ux, uy, uz, h9, uA, i, uB, dH, rE, uC, ia, ib, j, uD, uE int32
	var uF, ic, uG, rF, id, uH, ie, uI, uJ, ig, ih, k, uK, uL, uM, ii int32
	var uN, l, uO, dI, rG, uP, ij, ik, n, uQ, uR, uS, il, uT, o, uU int32
	var dJ, rH, uV, im, in, p, uW, uX, uY, io, uZ, q, u0, dK, rI, u1 int32
	var ip, iq, r, u2, u3, u4, ir, u5, s, u6, dL, rJ, u7, is, it, t int32
	var u8, u9, va, iu, vb, u, vc, dM, rK, vd, iv, iw, v, ve, vf, vg int32
	var ix, vh, w, vi, dN, rL, vj, iy, iz, x, vk, vl, vm, iA, vn, y int32
	var vo, dO, rM, vp, iB, iC, z, vq, vr, vs, iD, vt, A, vu, dP, rN int32
	var vv, iE, iF, B, vw, vx, vy, iG, vz, C, vA, dQ, rO, vB, iH, iI int32
	var D, vC, vD, vE, iJ, vF, E, vG, dR, rP, vH, iK, iL, F, vI, vJ int32
	var vK, iM, vL, G, vM, dS, rQ, vN, iN, iO, H, vO, vP, vQ, iP, vR int32
	var I, vS, dT, rR, vT, iQ, iR, J, vU, vV, vW, iS, vX, K, vY, dU int32
	var rS, vZ, iT, iU, L, v0, v1, v2, iV, v3, N, v4, dV, rT, v5, iW int32
	var iX, O, v6, v7, v8, iY, v9, P, wa, dW, rU, wb, iZ, i0, Q, wc int32
	var wd, we, i1, wf, R, wg, dX, rV, wh, i2, i3, S, wi, wj, wk, i4 int32
	var wl, T, wm, dY, rW, wn, i5, i6, U, wo, wp, wq, i7, wr, V, ws int32
	var dZ, rX, wt, i8, i9, W, wu, wv, ww, ja, wx, X, wy, d0, rY, wz int32
	var jb, jc, Y, wA, wB, wC, jd, wD, Z, wE, d1, rZ, wF, je, jf, aa int32
	var wG, wH, wI, jg, wJ, ab, wK, d2, r0, wL, jh, ji, ac, wM, wN, wO int32
	var jj, wP, ad, wQ, d3, r1, wR, jk, jl, ae, wS, wT, wU, jm, wV, af int32
	var wW, d4, r2, wX, jn, jo, ag, wY, wZ, w0, jp, w1, ah, w2, d5, r3 int32
	var w3, jq, jr, ai, w4, w5, w6, js, w7, aj, w8, d6, r4, w9, jt, ju int32
	var ak, xa, xb, xc, jv, xd, al, xe, d7, r5, xf, jw, jx, am, xg, xh int32
	var xi, jy, xj, an, xk, d8, r6, xl, jz, jA, ao, xm, xn, xo, jB, xp int32
	var ap, xq, d9, r7, xr, jC, jD, aq, xs, xt, xu, jE, xv, ar, xw, ea int32
	var r8, xx, jF, jG, as, xy, xz, xA, jH, xB, at, xC, eb, r9, xD, jI int32
	var jJ, au, xE, xF, xG, jK, xH, av, xI, ec, sa, xJ, jL, jM, aw, xK int32
	var xL, xM, jN, xN, ax, xO, ed, sb, xP, jO, jP, ay, xQ, xR, xS, jQ int32
	var xT, az, xU, ee, sc, xV, jR, jS, aA, xW, xX, xY, jT, xZ, aB, x0 int32
	var ef, sd, x1, jU, jV, aC, x2, x3, x4, jW, x5, aD, x6, eg, se, x7 int32
	var jX, jY, aE, x8, x9, ya, jZ, yb, aF, yc, eh, sf, yd, j0, j1, aG int32
	var ye, yf, yg, j2, yh, sg, j3, yi, j4, yj, yk, j5, j6, aH, yl, ym int32
	var yn, j7, yo, aI, yp, ei, sh, yq, j8, j9, aJ, yr, ys, yt, ka, yu int32
	var si, kb, yv, kc, yw, yx, kd, ke, aK, yy, yz, yA, kf, yB, aL, yC int32
	var ej, sj, yD, kg, kh, aM, yE, yF, yG, ki, yH, aN, yI, ek, sk, yJ int32
	var kj, kk, aO, yK, yL, yM, kl, yN, aP, yO, el, sl, yP, km, kn, aQ int32
	var yQ, yR, yS, ko, yT, aR, yU, em, sm, yV, kp, kq, aS, yW, yX, yY int32
	var kr, yZ, aT, y0, en, sn, y1, ks, kt, aU, y2, y3, y4, ku, y5, aV int32
	var y6, eo, so, y7, kv, kw, aW, y8, y9, za, kx, zb, aX, zc, ep, sp int32
	var zd, ky, kz, aY, ze, zf, zg, kA, zh, aZ, zi, eq, sq, zj, kB, kC int32
	var a0, zk, zl, zm, kD, zn, sr, kE, zo, kF, zp, zq, kG, kH, a1, zr int32
	var zs, zt, kI, zu, a2, zv, er, ss, zw, kJ, kK, a3, zx, zy, zz, kL int32
	var zA, a4, zB, es, st, zC, kM, kN, a5, zD, zE, zF, kO, zG, a6, zH int32
	var et, su, zI, kP, kQ, a7, zJ, zK, zL, kR, zM, a8, zN, eu, sv, zO int32
	var kS, kT, a9, zP, zQ, zR, kU, zS, ba, zT, ev, sw, zU, kV, kW, bb int32
	var zV, zW, zX, kX, zY, bc, zZ, ew, sx, z0, kY, kZ, bd, z1, z2, z3 int32
	var k0, z4, be, z5, ex, sy, z6, k1, k2, bf, z7, z8, z9, k3, Aa, bg int32
	var Ab, ey, sz, Ac, k4, k5, bh, Ad, Ae, Af, k6, Ag, sA, k7, Ah, k8 int32
	var Ai, Aj, k9, la, bi, Ak, Al, Am, lb, An, bj, Ao, ez, sB, Ap, lc int32
	var ld, bk, Aq, Ar, As, le, At, bl, Au, eA, sC, Av, lf, lg, bm, Aw int32
	var Ax, Ay, lh, Az, bn, AA, eB, sD, AB, li, lj, bo, AC, AD, AE, lk int32
	var AF, bp, AG, eC, sE, AH, ll, lm, bq, AI, AJ, AK, ln, AL, br, AM int32
	var eD, sF, AN, lo, lp, bs, AO, AP, AQ, lq, AR, bt, AS, eE, sG, AT int32
	var lr, ls, bu, AU, AV, AW, lt, AX, bv, AY, eF, sH, AZ, lu, lv, bw int32
	var A0, A1, A2, lw, A3, bx, A4, eG, sI, A5, lx, ly, by, A6, A7, A8 int32
	var lz, A9, bz, Ba, eH, sJ, Bb, lA, lB, bA, Bc, Bd, Be, lC, Bf, bB int32
	var Bg, eI, sK, Bh, lD, lE, bC, Bi, Bj, Bk, lF, Bl, bD, Bm, eJ, sL int32
	var Bn, lG, lH, bE, Bo, Bp, Bq, lI, Br, bF, Bs, eK, sM, Bt, lJ, lK int32
	var bG, Bu, Bv, Bw, lL, Bx, bH, By, eL, sN, Bz, lM, lN, bI, BA, BB int32
	var BC, lO, BD, bJ, BE, eM, sO, BF, lP, lQ, bK, BG, BH, BI, lR, BJ int32
	var bL, BK, eN, sP, BL, lS, lT, bM, BM, BN, BO, lU, BP, bN, BQ, eO int32
	var sQ, BR, lV, lW, bO, BS, BT, BU, lX, BV, bP, BW, eP, sR, BX, lY int32
	var lZ, bQ, BY, BZ, B0, l0, B1, bR, B2, eQ, sS, B3, l1, l2, bS, B4 int32
	var B5, B6, l3, B7, bT, B8, eR, sT, B9, l4, l5, bU, Ca, Cb, Cc, l6 int32
	var Cd, bV, Ce, eS, sU, Cf, l7, l8, bW, Cg, Ch, Ci, l9, Cj, bX, Ck int32
	var eT, sV, Cl, ma, mb, bY, Cm, Cn, Co, mc, Cp, bZ, Cq, eU, sW, Cr int32
	var md, me, b0, Cs, Ct, Cu, mf, Cv, b1, Cw, eV, sX, Cx, mg, mh, b2 int32
	var Cy, Cz, CA, mi, CB, sY, mj, CC, mk, CD, CE, ml, mm, b3, CF, CG int32
	var CH, mn, CI, sZ, mo, CJ, mp, CK, CL, mq, mr, b4, CM, CN, CO, ms int32
	var CP, s0, mt, CQ, mu, CR, CS, mv, mw, b5, CT, CU, CV, mx, CW, b6 int32
	var CX, eW, s1, CY, my, mz, b7, CZ, C0, C1, mA, C2, b8, C3, eX, s2 int32
	var C4, mB, mC, b9, C5, C6, C7, mD, C8, ca, C9, eY, s3, Da, mE, mF int32
	var cb, Db, Dc, Dd, mG, De, cc, Df, eZ, s4, Dg, mH, mI, cd, Dh, Di int32
	var Dj, mJ, Dk, ce, Dl, e0, s5, Dm, mK, mL, cf, Dn, Do, Dp, mM, Dq int32
	var s6, mN, Dr, mO, Ds, Dt, mP, mQ, cg, Du, Dv, Dw, mR, Dx, ch, Dy int32
	var e1, s7, Dz, mS, mT, ci, DA, DB, DC, mU, DD, cj, DE, e2, s8, DF int32
	var mV, mW, ck, DG, DH, DI, mX, DJ, cl, DK, e3, s9, DL, mY, mZ, cm int32
	var DM, DN, DO, m0, DP, cn, DQ, e4, ta, DR, m1, m2, co, DS, DT, DU int32
	var m3, DV, cp, DW, e5, tb, DX, m4, m5, cq, DY, DZ, D0, m6, D1, cr int32
	var D2, e6, tc, D3, m7, m8, cs, D4, D5, D6, m9, D7, ct, D8, e7, td int32
	var D9, na, nb, cu, Ea, Eb, Ec, nc, Ed, cv, Ee, e8, te, Ef, nd, ne int32
	var cw, Eg, Eh, Ei, nf, Ej, tf, ng, Ek, nh, El, Em, ni, nj, cx, En int32
	var Eo, Ep, nk, Eq, tg, nl, Er, nm, Es, Et, nn, no, cy, Eu, Ev, Ew int32
	var np, Ex, th, nq, Ey, nr, Ez, EA, ns, nt, cz, EB, EC, ED, nu, EE int32
	var ti, nv, EF, nw, EG, EH, nx, ny, cA, EI, EJ, EK, nz, EL, tj, nA int32
	var EM, nB, EN, EO, nC, nD, cB, EP, EQ, ER, nE, ES, cC, ET, e9, tk int32
	var EU, nF, nG, cD, EV, EW, EX, nH, EY, tl, nI, EZ, nJ, E0, E1, nK int32
	var nL, cE, E2, E3, E4, nM, E5, tm, nN, E6, nO, E7, E8, nP, nQ, cF int32
	var E9, Fa, Fb, nR, Fc, tn, nS, Fd, nT, Fe, Ff, nU, nV, cG, Fg, Fh int32
	var Fi, nW, Fj, to, nX, Fk, nY, Fl, Fm, nZ, n0, cH, Fn, Fo, Fp, n1 int32
	var Fq, tp, n2, Fr, n3, Fs, Ft, n4, n5, cI, Fu, Fv, Fw, n6, Fx, tq int32
	var n7, Fy, n8, Fz, FA, n9, oa, cJ, FB, FC, FD, ob, FE, tr, oc, FF int32
	var od, FG, FH, oe, of, cK, FI, FJ, FK, og, FL, ts, oh, FM, oi, FN int32
	var FO, oj, ok, cL, FP, FQ, FR, ol, FS, tt, om, FT, on, FU, FV, oo int32
	var op, cM, FW, FX, FY, oq, FZ, tu, or, F0, os, F1, F2, ot, ou, cN int32
	var F3, F4, F5, ov, F6, tv, ow, F7, ox, F8, F9, oy, oz, cO, Ga, Gb int32
	var Gc, oA, Gd, tw, oB, Ge, oC, Gf, Gg, oD, oE, cP, Gh, Gi, Gj, oF int32
	var Gk, tx, oG, Gl, oH, Gm, Gn, oI, oJ, cQ, Go, Gp, Gq, oK, Gr, ty int32
	var oL, Gs, oM, Gt, Gu, oN, oO, cR, Gv, Gw, Gx, oP, Gy, tz, oQ, Gz int32
	var oR, GA, GB, oS, oT, cS, GC, GD, GE, oU, GF, tA, oV, GG, oW, GH int32
	var GI, oX, oY, cT, GJ, GK, GL, oZ, GM, tB, o0, GN, o1, GO, GP, o2 int32
	var o3, cU, GQ, GR, GS, o4, GT, tC, o5, GU, o6, GV, GW, o7, o8, cV int32
	var GX, GY, GZ, o9, G0, tD, pa, G1, pb, G2, G3, pc, pd, cW, G4, G5 int32
	var G6, pe, G7, tE, pf, G8, pg, G9, Ha, ph, pi, cX, Hb, Hc, Hd, pj int32
	var He, tF, pk, Hf, pl, Hg, Hh, pm, pn, cY, Hi, Hj, Hk, po, Hl, tG int32
	var pp, Hm, pq, Hn, Ho, pr, ps, cZ, Hp, Hq, Hr, pt, Hs, tH, pu, Ht int32
	var pv, Hu, Hv, pw, px, c0, Hw, Hx, Hy, py, Hz, tI, pz, HA, pA, HB int32
	var HC, pB, pC, c1, HD, HE, HF, pD, HG, tJ, pE, HH, pF, HI, HJ, pG int32
	var pH, c2, HK, HL, HM, pI, HN, tK, pJ, HO, pK, HP, HQ, pL, pM, c3 int32
	var HR, HS, HT, pN, HU, tL, pO, HV, pP, HW, HX, pQ, pR, c4, HY, HZ int32
	var H0, pS, H1, c5, H2, fa, tM, H3, pT, pU, c6, H4, H5, H6, pV, H7 int32
	var tN, pW, H8, pX, H9, Ia, pY, pZ, c7, Ib, Ic, Id, p0, Ie, tO, p1 int32
	var If, p2, Ig, Ih, p3, p4, c8, Ii, Ij, Ik, p5, Il, tP, p6, Im, p7 int32
	var In, Io, p8, p9, c9, Ip, Iq, Ir, qa, Is, tQ, qb, It, qc, Iu, Iv int32
	var qd, qe, da, Iw, Ix, Iy, qf, Iz, tR, qg, IA, qh, IB, IC, qi, qj int32
	var db, ID, IE, IF, qk, IG, tS, ql, IH, qm, II, IJ, qn, qo, dc, IK int32
	var IL, IM, qp, IN, tT, qq, IO, qr, IP, IQ, qs, qt, dd, IR, IS, IT int32
	var qu, IU, tU, qv, IV, qw, IW, IX, qx, qy, de, IY, IZ, I0, qz, I1 int32
	var tV, qA, I2, qB, I3, I4, qC, qD, df, I5, I6, I7, qE, I8, tW, qF int32
	var I9, qG, Ja, Jb, qH, qI, dg, Jc, Jd, Je, qJ, Jf, tX, qK, Jg, qL int32
	var Jh, Ji, qM, qN, dh, Jj, Jk, Jl, qO, Jm, tY, qP, Jn, qQ, Jo, Jp int32
	var qR, qS, di, Jq, Jr, Js, qT, Jt, tZ, qU, Ju, qV, Jv, Jw, qW, qX int32
	var dj, Jx, Jy, Jz, qY, JA, t0, qZ, JB, q0, JC, JD, q1, q2, dk, JE int32
	var JF, JG, q3, JH, t1, q4, JI, q5, JJ, JK, q6, q7, dl, JL, JM, JN int32
	var q8, JO, dm, JP, fb, t2, JQ, q9, ra, dn, JR, JS, JT, rb, JU, do int32
	var JV, fc, t3, JW, rc, rd, dp, JX, JY, JZ, re, J0, dq, J1, fd, t4 int32
	var J2, rf, rg, dr, J3, J4, J5, rh, J6, ds, J7, fe, t5, J8, ri, rj int32
	var dt, J9, Ka, Kb, rk, Kc, du, Kd, ff, t6, Ke, rl, rm, dv, Kf, Kg int32
	var Kh, rn, Ki, dw, Kj, fg, t7, Kk, ro, rp, dx, Kl, Km, Kn, rq, Ko int32
	var dy, Kp, fh, t8, Kq, rr, rs, dz, Kr, Ks, Kt, rt, Ku, dA, Kv, fi int32
	var t9, Kw, ru, rv, dB, Kx, Ky, Kz, rw, KA, dC, KB, fj, ua, KC, rx int32
	var ry, dD, KD, KE, KF, rz int32
	var fk, KG, fl, KH, fm, KI, fn, KJ, fo, KK, fp, KL, fq, KM, fr, KN float64
	var fs, KO, ft, KP, fu, KQ, fv, KR, fw, KS, fx, KT, fy, KU, fz, KV float64
	var fA, KW, fB, KX, fC, KY, fD, KZ, fE, K0, fF, K1, fG, K2, fH, K3 float64
	var fI, K4, fJ, K5, fK, K6, fL, K7, fM, K8, fN, K9, fO, La, fP, Lb float64
	var fQ, Lc, fR, Ld, fS, Le, fT, Lf, fU, Lg, fV, Lh, fW, Li, fX, Lj float64
	var fY, Lk, fZ, Ll, f0, Lm, f1, Ln, f2, Lo, f3, Lp, f4, Lq, f5, Lr float64
	var f6, Ls, f7, Lt, f8, Lu, f9, Lv, ga, Lw, gb, Lx, gc, Ly, gd, Lz float64
	var ge, LA, gf, LB, gg, LC, gh, LD, gi, LE, gj, LF, gk, LG, gl, LH float64
	var gm, LI, gn, LJ, gp, LK, gq, LL, gr, LM, gs, LN, gt, LO, gu, LP float64
	var gv, LQ, gw, LR, gx, LS, gy, LT, gz, LU, gA, LV, gB, LW, gC, LX float64
	var gD, LY, gE, LZ, gF, L0, gG, L3, gH, L6, gI, L7, gJ, L9, gK, Ma float64
	var gL, Mb, gM, Mc, gN, Md, gO, Me, gP, Mf, gQ, Mg, gR, Mh, gS, Mi float64
	var gT, Mj, gU, Mk, gV, Ml, gW, Mm, gX, Mn, gY, Mo, gZ, Mp, g0, Mq float64
	var g1, Mr, g2, Ms, g3, Mt, g4, Mu, g5, Mv, g6, Mw, g7, Mx, g8, My float64
	var g9, Mz, ha, MA, hb, MB, hc, MC, hd, MD, he, ME, hf, MF, hg, MG float64
	var hh, MH, hi, MI, hj, MJ, hk, MK, hl, ML, hm, MM, hn, MN, ho, MO float64
	var hp, MP, hq, MQ, hr, MR, hs, MS, ht, MT, hu, MU, hv, MV, hw, MW float64
	var hx, MX, hy, MY, hz, MZ, hA, M0, hB, M1, hC, M2, hD, M3, hE, M4 float64
	var hF, M5, hG, M6, hH, M7, hI, M8, hJ, M9, hK, Na, hL, Nb, hM, Nc float64
	var hN, Nd, hO, Ne, hP, Nf, hQ, Ng, hR, Nh, hS, Ni, hT, Nj, hU, Nk float64
	var hV, Nl float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ub, ud, uk, uo, uq, uu, uw, uA, uC, uJ, uN, uP, uT, uV, uZ, u1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u5, u7, vb, vd, vh, vj, vn, vp, vt, vv, vz, vB, vF, vH, vL, vN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vR, vT, vX, vZ, v3, v5, v9, wb, wf, wh, wl, wn, wr, wt, wx, wz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wD, wF, wJ, wL, wP, wR, wV, wX, w1, w3, w7, w9, xd, xf, xj, xl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xp, xr, xv, xx, xB, xD, xH, xJ, xN, xP, xT, xV, xZ, x1, x5, x7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yb, yd, yk, yo, yq, yx, yB, yD, yH, yJ, yN, yP, yT, yV, yZ, y1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y5, y7, zb, zd, zh, zj, zq, zu, zw, zA, zC, zG, zI, zM, zO, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zU, zY, z0, z4, z6, Aa, Ac, Aj, An, Ap, At, Av, Az, AB, AF, AH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AL, AN, AR, AT, AX, AZ, A3, A5, A9, Bb, Bf, Bh, Bl, Bn, Br, Bt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bx, Bz, BD, BF, BJ, BL, BP, BR, BV, BX, B1, B3, B7, B9, Cd, Cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cj, Cl, Cp, Cr, Cv, Cx, CE, CL, CS, CW, CY, C2, C4, C8, Da, De
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dg, Dk, Dm, Dt, Dx, Dz, DD, DF, DJ, DL, DP, DR, DV, DX, D1, D3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D7, D9, Ed, Ef, Em, Et, EA, EH, EO, ES, EU, E1, E8, Ff, Fm, Ft
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FA, FH, FO, FV, F2, F9, Gg, Gn, Gu, GB, GI, GP, GW, G3, Ha, Hh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ho, Hv, HC, HJ, HQ, HX, H1, H3, Ia, Ih, Io, Iv, IC, IJ, IQ, IX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I4, Jb, Ji, Jp, Jw, JD, JK, JO, JQ, JU, JW, J0, J2, J6, J8, Kc
	_, _, _, _, _, _, _, _, _ = Ke, Ki, Kk, Ko, Kq, Ku, Kw, KA, KC
	ub = 0
	fk = *(*float64)(unsafe.Add(a, _consts[42]))
	b = *(*int32)(unsafe.Add(a, _consts[43]))
	uc = *(*int32)(unsafe.Add(a, _consts[44]))
	if uc != 0 {
		goto dB
	}
	Fn2553(m, fk, b)
	a = m.M
bV:
	uh = 0
	rB = *(*int32)(unsafe.Add(a, _consts[50]))
	if rB == uh {
		goto a
	}
	fl = base.F64_convert_i32_u(rB)
	hZ = 7
	ui = *(*int32)(unsafe.Add(a, _consts[44]))
	if ui != 0 {
		goto dC
	}
	Fn2553(m, fl, hZ)
	a = m.M
a:
	uo = 0
	fm = *(*float64)(unsafe.Add(a, _consts[51]))
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	up = *(*int32)(unsafe.Add(a, _consts[44]))
	if up != 0 {
		goto dD
	}
	Fn2553(m, fm, e)
	a = m.M
bW:
	uu = 0
	fn = *(*float64)(unsafe.Add(a, _consts[53]))
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	uv = *(*int32)(unsafe.Add(a, _consts[44]))
	if uv != 0 {
		goto dE
	}
	Fn2553(m, fn, g)
	a = m.M
bX:
	uA = 0
	fo = *(*float64)(unsafe.Add(a, _consts[55]))
	i = *(*int32)(unsafe.Add(a, _consts[56]))
	uB = *(*int32)(unsafe.Add(a, _consts[44]))
	if uB != 0 {
		goto dF
	}
	Fn2553(m, fo, i)
	a = m.M
bY:
	uG = 0
	rF = *(*int32)(unsafe.Add(a, _consts[57]))
	if rF == uG {
		goto b
	}
	fp = base.F64_convert_i32_u(rF)
	id = 7
	uH = *(*int32)(unsafe.Add(a, _consts[44]))
	if uH != 0 {
		goto dG
	}
	Fn2553(m, fp, id)
	a = m.M
b:
	uN = 0
	fq = *(*float64)(unsafe.Add(a, _consts[58]))
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	uO = *(*int32)(unsafe.Add(a, _consts[44]))
	if uO != 0 {
		goto dH
	}
	Fn2553(m, fq, l)
	a = m.M
bZ:
	uT = 0
	fr = *(*float64)(unsafe.Add(a, _consts[60]))
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	uU = *(*int32)(unsafe.Add(a, _consts[44]))
	if uU != 0 {
		goto dI
	}
	Fn2553(m, fr, o)
	a = m.M
b0:
	uZ = 0
	fs = *(*float64)(unsafe.Add(a, _consts[62]))
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	u0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if u0 != 0 {
		goto dJ
	}
	Fn2553(m, fs, q)
	a = m.M
b1:
	u5 = 0
	ft = *(*float64)(unsafe.Add(a, _consts[64]))
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	u6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if u6 != 0 {
		goto dK
	}
	Fn2553(m, ft, s)
	a = m.M
b2:
	vb = 0
	fu = *(*float64)(unsafe.Add(a, _consts[66]))
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	vc = *(*int32)(unsafe.Add(a, _consts[44]))
	if vc != 0 {
		goto dL
	}
	Fn2553(m, fu, u)
	a = m.M
b3:
	vh = 0
	fv = *(*float64)(unsafe.Add(a, _consts[68]))
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	vi = *(*int32)(unsafe.Add(a, _consts[44]))
	if vi != 0 {
		goto dM
	}
	Fn2553(m, fv, w)
	a = m.M
b4:
	vn = 0
	fw = *(*float64)(unsafe.Add(a, _consts[70]))
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	vo = *(*int32)(unsafe.Add(a, _consts[44]))
	if vo != 0 {
		goto dN
	}
	Fn2553(m, fw, y)
	a = m.M
b5:
	vt = 0
	fx = *(*float64)(unsafe.Add(a, _consts[72]))
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	vu = *(*int32)(unsafe.Add(a, _consts[44]))
	if vu != 0 {
		goto dO
	}
	Fn2553(m, fx, A)
	a = m.M
b6:
	vz = 0
	fy = *(*float64)(unsafe.Add(a, _consts[74]))
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	vA = *(*int32)(unsafe.Add(a, _consts[44]))
	if vA != 0 {
		goto dP
	}
	Fn2553(m, fy, C)
	a = m.M
b7:
	vF = 0
	fz = *(*float64)(unsafe.Add(a, _consts[76]))
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	vG = *(*int32)(unsafe.Add(a, _consts[44]))
	if vG != 0 {
		goto dQ
	}
	Fn2553(m, fz, E)
	a = m.M
b8:
	vL = 0
	fA = *(*float64)(unsafe.Add(a, _consts[78]))
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	vM = *(*int32)(unsafe.Add(a, _consts[44]))
	if vM != 0 {
		goto dR
	}
	Fn2553(m, fA, G)
	a = m.M
b9:
	vR = 0
	fB = *(*float64)(unsafe.Add(a, _consts[80]))
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	vS = *(*int32)(unsafe.Add(a, _consts[44]))
	if vS != 0 {
		goto dS
	}
	Fn2553(m, fB, I)
	a = m.M
ca:
	vX = 0
	fC = *(*float64)(unsafe.Add(a, _consts[82]))
	K = *(*int32)(unsafe.Add(a, _consts[83]))
	vY = *(*int32)(unsafe.Add(a, _consts[44]))
	if vY != 0 {
		goto dT
	}
	Fn2553(m, fC, K)
	a = m.M
cb:
	v3 = 0
	fD = *(*float64)(unsafe.Add(a, _consts[84]))
	N = *(*int32)(unsafe.Add(a, _consts[85]))
	v4 = *(*int32)(unsafe.Add(a, _consts[44]))
	if v4 != 0 {
		goto dU
	}
	Fn2553(m, fD, N)
	a = m.M
cc:
	v9 = 0
	fE = *(*float64)(unsafe.Add(a, _consts[86]))
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	wa = *(*int32)(unsafe.Add(a, _consts[44]))
	if wa != 0 {
		goto dV
	}
	Fn2553(m, fE, P)
	a = m.M
cd:
	wf = 0
	fF = *(*float64)(unsafe.Add(a, _consts[88]))
	R = *(*int32)(unsafe.Add(a, _consts[89]))
	wg = *(*int32)(unsafe.Add(a, _consts[44]))
	if wg != 0 {
		goto dW
	}
	Fn2553(m, fF, R)
	a = m.M
ce:
	wl = 0
	fG = *(*float64)(unsafe.Add(a, _consts[90]))
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	wm = *(*int32)(unsafe.Add(a, _consts[44]))
	if wm != 0 {
		goto dX
	}
	Fn2553(m, fG, T)
	a = m.M
cf:
	wr = 0
	fH = *(*float64)(unsafe.Add(a, _consts[92]))
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	ws = *(*int32)(unsafe.Add(a, _consts[44]))
	if ws != 0 {
		goto dY
	}
	Fn2553(m, fH, V)
	a = m.M
cg:
	wx = 0
	fI = *(*float64)(unsafe.Add(a, _consts[94]))
	X = *(*int32)(unsafe.Add(a, _consts[95]))
	wy = *(*int32)(unsafe.Add(a, _consts[44]))
	if wy != 0 {
		goto dZ
	}
	Fn2553(m, fI, X)
	a = m.M
ch:
	wD = 0
	fJ = *(*float64)(unsafe.Add(a, _consts[96]))
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	wE = *(*int32)(unsafe.Add(a, _consts[44]))
	if wE != 0 {
		goto d0
	}
	Fn2553(m, fJ, Z)
	a = m.M
ci:
	wJ = 0
	fK = *(*float64)(unsafe.Add(a, _consts[98]))
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	wK = *(*int32)(unsafe.Add(a, _consts[44]))
	if wK != 0 {
		goto d1
	}
	Fn2553(m, fK, ab)
	a = m.M
cj:
	wP = 0
	fL = *(*float64)(unsafe.Add(a, _consts[100]))
	ad = *(*int32)(unsafe.Add(a, _consts[101]))
	wQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if wQ != 0 {
		goto d2
	}
	Fn2553(m, fL, ad)
	a = m.M
ck:
	wV = 0
	fM = *(*float64)(unsafe.Add(a, _consts[102]))
	af = *(*int32)(unsafe.Add(a, _consts[103]))
	wW = *(*int32)(unsafe.Add(a, _consts[44]))
	if wW != 0 {
		goto d3
	}
	Fn2553(m, fM, af)
	a = m.M
cl:
	w1 = 0
	fN = *(*float64)(unsafe.Add(a, _consts[104]))
	ah = *(*int32)(unsafe.Add(a, _consts[105]))
	w2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if w2 != 0 {
		goto d4
	}
	Fn2553(m, fN, ah)
	a = m.M
cm:
	w7 = 0
	fO = *(*float64)(unsafe.Add(a, _consts[106]))
	aj = *(*int32)(unsafe.Add(a, _consts[107]))
	w8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if w8 != 0 {
		goto d5
	}
	Fn2553(m, fO, aj)
	a = m.M
cn:
	xd = 0
	fP = *(*float64)(unsafe.Add(a, _consts[108]))
	al = *(*int32)(unsafe.Add(a, _consts[109]))
	xe = *(*int32)(unsafe.Add(a, _consts[44]))
	if xe != 0 {
		goto d6
	}
	Fn2553(m, fP, al)
	a = m.M
co:
	xj = 0
	fQ = *(*float64)(unsafe.Add(a, _consts[110]))
	an = *(*int32)(unsafe.Add(a, _consts[111]))
	xk = *(*int32)(unsafe.Add(a, _consts[44]))
	if xk != 0 {
		goto d7
	}
	Fn2553(m, fQ, an)
	a = m.M
cp:
	xp = 0
	fR = *(*float64)(unsafe.Add(a, _consts[112]))
	ap = *(*int32)(unsafe.Add(a, _consts[113]))
	xq = *(*int32)(unsafe.Add(a, _consts[44]))
	if xq != 0 {
		goto d8
	}
	Fn2553(m, fR, ap)
	a = m.M
cq:
	xv = 0
	fS = *(*float64)(unsafe.Add(a, _consts[114]))
	ar = *(*int32)(unsafe.Add(a, _consts[115]))
	xw = *(*int32)(unsafe.Add(a, _consts[44]))
	if xw != 0 {
		goto d9
	}
	Fn2553(m, fS, ar)
	a = m.M
cr:
	xB = 0
	fT = *(*float64)(unsafe.Add(a, _consts[116]))
	at = *(*int32)(unsafe.Add(a, _consts[117]))
	xC = *(*int32)(unsafe.Add(a, _consts[44]))
	if xC != 0 {
		goto ea
	}
	Fn2553(m, fT, at)
	a = m.M
cs:
	xH = 0
	fU = *(*float64)(unsafe.Add(a, _consts[118]))
	av = *(*int32)(unsafe.Add(a, _consts[119]))
	xI = *(*int32)(unsafe.Add(a, _consts[44]))
	if xI != 0 {
		goto eb
	}
	Fn2553(m, fU, av)
	a = m.M
ct:
	xN = 0
	fV = *(*float64)(unsafe.Add(a, _consts[120]))
	ax = *(*int32)(unsafe.Add(a, _consts[121]))
	xO = *(*int32)(unsafe.Add(a, _consts[44]))
	if xO != 0 {
		goto ec
	}
	Fn2553(m, fV, ax)
	a = m.M
cu:
	xT = 0
	fW = *(*float64)(unsafe.Add(a, _consts[122]))
	az = *(*int32)(unsafe.Add(a, _consts[123]))
	xU = *(*int32)(unsafe.Add(a, _consts[44]))
	if xU != 0 {
		goto ed
	}
	Fn2553(m, fW, az)
	a = m.M
cv:
	xZ = 0
	fX = *(*float64)(unsafe.Add(a, _consts[124]))
	aB = *(*int32)(unsafe.Add(a, _consts[125]))
	x0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if x0 != 0 {
		goto ee
	}
	Fn2553(m, fX, aB)
	a = m.M
cw:
	x5 = 0
	fY = *(*float64)(unsafe.Add(a, _consts[126]))
	aD = *(*int32)(unsafe.Add(a, _consts[127]))
	x6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if x6 != 0 {
		goto ef
	}
	Fn2553(m, fY, aD)
	a = m.M
cx:
	yb = 0
	fZ = *(*float64)(unsafe.Add(a, _consts[128]))
	aF = *(*int32)(unsafe.Add(a, _consts[129]))
	yc = *(*int32)(unsafe.Add(a, _consts[44]))
	if yc != 0 {
		goto eg
	}
	Fn2553(m, fZ, aF)
	a = m.M
cy:
	yh = 0
	sg = *(*int32)(unsafe.Add(a, _consts[130]))
	if sg == yh {
		goto c
	}
	f0 = base.F64_convert_i32_u(sg)
	j3 = 7
	yi = *(*int32)(unsafe.Add(a, _consts[44]))
	if yi != 0 {
		goto eh
	}
	Fn2553(m, f0, j3)
	a = m.M
c:
	yo = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[131]))
	aI = *(*int32)(unsafe.Add(a, _consts[132]))
	yp = *(*int32)(unsafe.Add(a, _consts[44]))
	if yp != 0 {
		goto ei
	}
	Fn2553(m, f1, aI)
	a = m.M
cz:
	yu = 0
	si = *(*int32)(unsafe.Add(a, _consts[133]))
	if si == yu {
		goto d
	}
	f2 = base.F64_convert_i32_u(si)
	kb = 6
	yv = *(*int32)(unsafe.Add(a, _consts[44]))
	if yv != 0 {
		goto ej
	}
	Fn2553(m, f2, kb)
	a = m.M
d:
	yB = 0
	f3 = *(*float64)(unsafe.Add(a, _consts[134]))
	aL = *(*int32)(unsafe.Add(a, _consts[135]))
	yC = *(*int32)(unsafe.Add(a, _consts[44]))
	if yC != 0 {
		goto ek
	}
	Fn2553(m, f3, aL)
	a = m.M
cA:
	yH = 0
	f4 = *(*float64)(unsafe.Add(a, _consts[136]))
	aN = *(*int32)(unsafe.Add(a, _consts[137]))
	yI = *(*int32)(unsafe.Add(a, _consts[44]))
	if yI != 0 {
		goto el
	}
	Fn2553(m, f4, aN)
	a = m.M
cB:
	yN = 0
	f5 = *(*float64)(unsafe.Add(a, _consts[138]))
	aP = *(*int32)(unsafe.Add(a, _consts[139]))
	yO = *(*int32)(unsafe.Add(a, _consts[44]))
	if yO != 0 {
		goto em
	}
	Fn2553(m, f5, aP)
	a = m.M
cC:
	yT = 0
	f6 = *(*float64)(unsafe.Add(a, _consts[140]))
	aR = *(*int32)(unsafe.Add(a, _consts[141]))
	yU = *(*int32)(unsafe.Add(a, _consts[44]))
	if yU != 0 {
		goto en
	}
	Fn2553(m, f6, aR)
	a = m.M
cD:
	yZ = 0
	f7 = *(*float64)(unsafe.Add(a, _consts[142]))
	aT = *(*int32)(unsafe.Add(a, _consts[143]))
	y0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if y0 != 0 {
		goto eo
	}
	Fn2553(m, f7, aT)
	a = m.M
cE:
	y5 = 0
	f8 = *(*float64)(unsafe.Add(a, _consts[144]))
	aV = *(*int32)(unsafe.Add(a, _consts[145]))
	y6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if y6 != 0 {
		goto ep
	}
	Fn2553(m, f8, aV)
	a = m.M
cF:
	zb = 0
	f9 = *(*float64)(unsafe.Add(a, _consts[146]))
	aX = *(*int32)(unsafe.Add(a, _consts[147]))
	zc = *(*int32)(unsafe.Add(a, _consts[44]))
	if zc != 0 {
		goto eq
	}
	Fn2553(m, f9, aX)
	a = m.M
cG:
	zh = 0
	ga = *(*float64)(unsafe.Add(a, _consts[148]))
	aZ = *(*int32)(unsafe.Add(a, _consts[149]))
	zi = *(*int32)(unsafe.Add(a, _consts[44]))
	if zi != 0 {
		goto er
	}
	Fn2553(m, ga, aZ)
	a = m.M
cH:
	zn = 0
	sr = *(*int32)(unsafe.Add(a, _consts[150]))
	if sr == zn {
		goto e
	}
	gb = base.F64_convert_i32_u(sr)
	kE = 7
	zo = *(*int32)(unsafe.Add(a, _consts[44]))
	if zo != 0 {
		goto es
	}
	Fn2553(m, gb, kE)
	a = m.M
e:
	zu = 0
	gc = *(*float64)(unsafe.Add(a, _consts[151]))
	a2 = *(*int32)(unsafe.Add(a, _consts[152]))
	zv = *(*int32)(unsafe.Add(a, _consts[44]))
	if zv != 0 {
		goto et
	}
	Fn2553(m, gc, a2)
	a = m.M
cI:
	zA = 0
	gd = *(*float64)(unsafe.Add(a, _consts[153]))
	a4 = *(*int32)(unsafe.Add(a, _consts[154]))
	zB = *(*int32)(unsafe.Add(a, _consts[44]))
	if zB != 0 {
		goto eu
	}
	Fn2553(m, gd, a4)
	a = m.M
cJ:
	zG = 0
	ge = *(*float64)(unsafe.Add(a, _consts[155]))
	a6 = *(*int32)(unsafe.Add(a, _consts[156]))
	zH = *(*int32)(unsafe.Add(a, _consts[44]))
	if zH != 0 {
		goto ev
	}
	Fn2553(m, ge, a6)
	a = m.M
cK:
	zM = 0
	gf = *(*float64)(unsafe.Add(a, _consts[157]))
	a8 = *(*int32)(unsafe.Add(a, _consts[158]))
	zN = *(*int32)(unsafe.Add(a, _consts[44]))
	if zN != 0 {
		goto ew
	}
	Fn2553(m, gf, a8)
	a = m.M
cL:
	zS = 0
	gg = *(*float64)(unsafe.Add(a, _consts[159]))
	ba = *(*int32)(unsafe.Add(a, _consts[160]))
	zT = *(*int32)(unsafe.Add(a, _consts[44]))
	if zT != 0 {
		goto ex
	}
	Fn2553(m, gg, ba)
	a = m.M
cM:
	zY = 0
	gh = *(*float64)(unsafe.Add(a, _consts[161]))
	bc = *(*int32)(unsafe.Add(a, _consts[162]))
	zZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if zZ != 0 {
		goto ey
	}
	Fn2553(m, gh, bc)
	a = m.M
cN:
	z4 = 0
	gi = *(*float64)(unsafe.Add(a, _consts[163]))
	be = *(*int32)(unsafe.Add(a, _consts[164]))
	z5 = *(*int32)(unsafe.Add(a, _consts[44]))
	if z5 != 0 {
		goto ez
	}
	Fn2553(m, gi, be)
	a = m.M
cO:
	Aa = 0
	gj = *(*float64)(unsafe.Add(a, _consts[165]))
	bg = *(*int32)(unsafe.Add(a, _consts[166]))
	Ab = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ab != 0 {
		goto eA
	}
	Fn2553(m, gj, bg)
	a = m.M
cP:
	Ag = 0
	sA = *(*int32)(unsafe.Add(a, _consts[167]))
	if sA == Ag {
		goto f
	}
	gk = base.F64_convert_i32_u(sA)
	k7 = 7
	Ah = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ah != 0 {
		goto eB
	}
	Fn2553(m, gk, k7)
	a = m.M
f:
	An = 0
	gl = *(*float64)(unsafe.Add(a, _consts[168]))
	bj = *(*int32)(unsafe.Add(a, _consts[169]))
	Ao = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ao != 0 {
		goto eC
	}
	Fn2553(m, gl, bj)
	a = m.M
cQ:
	At = 0
	gm = *(*float64)(unsafe.Add(a, _consts[170]))
	bl = *(*int32)(unsafe.Add(a, _consts[171]))
	Au = *(*int32)(unsafe.Add(a, _consts[44]))
	if Au != 0 {
		goto eD
	}
	Fn2553(m, gm, bl)
	a = m.M
cR:
	Az = 0
	gn = *(*float64)(unsafe.Add(a, _consts[172]))
	bn = *(*int32)(unsafe.Add(a, _consts[173]))
	AA = *(*int32)(unsafe.Add(a, _consts[44]))
	if AA != 0 {
		goto eE
	}
	Fn2553(m, gn, bn)
	a = m.M
cS:
	AF = 0
	gp = *(*float64)(unsafe.Add(a, _consts[174]))
	bp = *(*int32)(unsafe.Add(a, _consts[175]))
	AG = *(*int32)(unsafe.Add(a, _consts[44]))
	if AG != 0 {
		goto eF
	}
	Fn2553(m, gp, bp)
	a = m.M
cT:
	AL = 0
	gq = *(*float64)(unsafe.Add(a, _consts[176]))
	br = *(*int32)(unsafe.Add(a, _consts[177]))
	AM = *(*int32)(unsafe.Add(a, _consts[44]))
	if AM != 0 {
		goto eG
	}
	Fn2553(m, gq, br)
	a = m.M
cU:
	AR = 0
	gr = *(*float64)(unsafe.Add(a, _consts[178]))
	bt = *(*int32)(unsafe.Add(a, _consts[179]))
	AS = *(*int32)(unsafe.Add(a, _consts[44]))
	if AS != 0 {
		goto eH
	}
	Fn2553(m, gr, bt)
	a = m.M
cV:
	AX = 0
	gs = *(*float64)(unsafe.Add(a, _consts[180]))
	bv = *(*int32)(unsafe.Add(a, _consts[181]))
	AY = *(*int32)(unsafe.Add(a, _consts[44]))
	if AY != 0 {
		goto eI
	}
	Fn2553(m, gs, bv)
	a = m.M
cW:
	A3 = 0
	gt = *(*float64)(unsafe.Add(a, _consts[182]))
	bx = *(*int32)(unsafe.Add(a, _consts[183]))
	A4 = *(*int32)(unsafe.Add(a, _consts[44]))
	if A4 != 0 {
		goto eJ
	}
	Fn2553(m, gt, bx)
	a = m.M
cX:
	A9 = 0
	gu = *(*float64)(unsafe.Add(a, _consts[184]))
	bz = *(*int32)(unsafe.Add(a, _consts[185]))
	Ba = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ba != 0 {
		goto eK
	}
	Fn2553(m, gu, bz)
	a = m.M
cY:
	Bf = 0
	gv = *(*float64)(unsafe.Add(a, _consts[186]))
	bB = *(*int32)(unsafe.Add(a, _consts[187]))
	Bg = *(*int32)(unsafe.Add(a, _consts[44]))
	if Bg != 0 {
		goto eL
	}
	Fn2553(m, gv, bB)
	a = m.M
cZ:
	Bl = 0
	gw = *(*float64)(unsafe.Add(a, _consts[188]))
	bD = *(*int32)(unsafe.Add(a, _consts[189]))
	Bm = *(*int32)(unsafe.Add(a, _consts[44]))
	if Bm != 0 {
		goto eM
	}
	Fn2553(m, gw, bD)
	a = m.M
c0:
	Br = 0
	gx = *(*float64)(unsafe.Add(a, _consts[190]))
	bF = *(*int32)(unsafe.Add(a, _consts[191]))
	Bs = *(*int32)(unsafe.Add(a, _consts[44]))
	if Bs != 0 {
		goto eN
	}
	Fn2553(m, gx, bF)
	a = m.M
c1:
	Bx = 0
	gy = *(*float64)(unsafe.Add(a, _consts[192]))
	bH = *(*int32)(unsafe.Add(a, _consts[193]))
	By = *(*int32)(unsafe.Add(a, _consts[44]))
	if By != 0 {
		goto eO
	}
	Fn2553(m, gy, bH)
	a = m.M
c2:
	BD = 0
	gz = *(*float64)(unsafe.Add(a, _consts[194]))
	bJ = *(*int32)(unsafe.Add(a, _consts[195]))
	BE = *(*int32)(unsafe.Add(a, _consts[44]))
	if BE != 0 {
		goto eP
	}
	Fn2553(m, gz, bJ)
	a = m.M
c3:
	BJ = 0
	gA = *(*float64)(unsafe.Add(a, _consts[196]))
	bL = *(*int32)(unsafe.Add(a, _consts[197]))
	BK = *(*int32)(unsafe.Add(a, _consts[44]))
	if BK != 0 {
		goto eQ
	}
	Fn2553(m, gA, bL)
	a = m.M
c4:
	BP = 0
	gB = *(*float64)(unsafe.Add(a, _consts[198]))
	bN = *(*int32)(unsafe.Add(a, _consts[199]))
	BQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if BQ != 0 {
		goto eR
	}
	Fn2553(m, gB, bN)
	a = m.M
c5:
	BV = 0
	gC = *(*float64)(unsafe.Add(a, _consts[200]))
	bP = *(*int32)(unsafe.Add(a, _consts[201]))
	BW = *(*int32)(unsafe.Add(a, _consts[44]))
	if BW != 0 {
		goto eS
	}
	Fn2553(m, gC, bP)
	a = m.M
c6:
	B1 = 0
	gD = *(*float64)(unsafe.Add(a, _consts[202]))
	bR = *(*int32)(unsafe.Add(a, _consts[203]))
	B2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if B2 != 0 {
		goto eT
	}
	Fn2553(m, gD, bR)
	a = m.M
c7:
	B7 = 0
	gE = *(*float64)(unsafe.Add(a, _consts[204]))
	bT = *(*int32)(unsafe.Add(a, _consts[205]))
	B8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if B8 != 0 {
		goto eU
	}
	Fn2553(m, gE, bT)
	a = m.M
c8:
	Cd = 0
	gF = *(*float64)(unsafe.Add(a, _consts[206]))
	bV = *(*int32)(unsafe.Add(a, _consts[207]))
	Ce = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ce != 0 {
		goto eV
	}
	Fn2553(m, gF, bV)
	a = m.M
c9:
	Cj = 0
	gG = *(*float64)(unsafe.Add(a, _consts[208]))
	bX = *(*int32)(unsafe.Add(a, _consts[209]))
	Ck = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ck != 0 {
		goto eW
	}
	Fn2553(m, gG, bX)
	a = m.M
da:
	Cp = 0
	gH = *(*float64)(unsafe.Add(a, _consts[210]))
	bZ = *(*int32)(unsafe.Add(a, _consts[211]))
	Cq = *(*int32)(unsafe.Add(a, _consts[44]))
	if Cq != 0 {
		goto eX
	}
	Fn2553(m, gH, bZ)
	a = m.M
db:
	Cv = 0
	gI = *(*float64)(unsafe.Add(a, _consts[212]))
	b1 = *(*int32)(unsafe.Add(a, _consts[213]))
	Cw = *(*int32)(unsafe.Add(a, _consts[44]))
	if Cw != 0 {
		goto eY
	}
	Fn2553(m, gI, b1)
	a = m.M
dc:
	CB = 0
	sY = *(*int32)(unsafe.Add(a, _consts[214]))
	if sY == CB {
		goto g
	}
	gJ = base.F64_convert_i32_u(sY)
	mj = 7
	CC = *(*int32)(unsafe.Add(a, _consts[44]))
	if CC != 0 {
		goto eZ
	}
	Fn2553(m, gJ, mj)
	a = m.M
g:
	CI = 0
	sZ = *(*int32)(unsafe.Add(a, _consts[215]))
	if sZ == CI {
		goto h
	}
	gK = base.F64_convert_i32_u(sZ)
	mo = 6
	CJ = *(*int32)(unsafe.Add(a, _consts[44]))
	if CJ != 0 {
		goto e0
	}
	Fn2553(m, gK, mo)
	a = m.M
h:
	CP = 0
	s0 = *(*int32)(unsafe.Add(a, _consts[216]))
	if s0 == CP {
		goto i
	}
	gL = base.F64_convert_i32_u(s0)
	mt = 6
	CQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if CQ != 0 {
		goto e1
	}
	Fn2553(m, gL, mt)
	a = m.M
i:
	CW = 0
	gM = *(*float64)(unsafe.Add(a, _consts[217]))
	b6 = *(*int32)(unsafe.Add(a, _consts[218]))
	CX = *(*int32)(unsafe.Add(a, _consts[44]))
	if CX != 0 {
		goto e2
	}
	Fn2553(m, gM, b6)
	a = m.M
dd:
	C2 = 0
	gN = *(*float64)(unsafe.Add(a, _consts[219]))
	b8 = *(*int32)(unsafe.Add(a, _consts[220]))
	C3 = *(*int32)(unsafe.Add(a, _consts[44]))
	if C3 != 0 {
		goto e3
	}
	Fn2553(m, gN, b8)
	a = m.M
de:
	C8 = 0
	gO = *(*float64)(unsafe.Add(a, _consts[221]))
	ca = *(*int32)(unsafe.Add(a, _consts[222]))
	C9 = *(*int32)(unsafe.Add(a, _consts[44]))
	if C9 != 0 {
		goto e4
	}
	Fn2553(m, gO, ca)
	a = m.M
df:
	De = 0
	gP = *(*float64)(unsafe.Add(a, _consts[223]))
	cc = *(*int32)(unsafe.Add(a, _consts[224]))
	Df = *(*int32)(unsafe.Add(a, _consts[44]))
	if Df != 0 {
		goto e5
	}
	Fn2553(m, gP, cc)
	a = m.M
dg:
	Dk = 0
	gQ = *(*float64)(unsafe.Add(a, _consts[225]))
	ce = *(*int32)(unsafe.Add(a, _consts[226]))
	Dl = *(*int32)(unsafe.Add(a, _consts[44]))
	if Dl != 0 {
		goto e6
	}
	Fn2553(m, gQ, ce)
	a = m.M
dh:
	Dq = 0
	s6 = *(*int32)(unsafe.Add(a, _consts[41]))
	if s6 == Dq {
		goto j
	}
	gR = base.F64_convert_i32_u(s6)
	mN = 6
	Dr = *(*int32)(unsafe.Add(a, _consts[44]))
	if Dr != 0 {
		goto e7
	}
	Fn2553(m, gR, mN)
	a = m.M
j:
	Dx = 0
	gS = *(*float64)(unsafe.Add(a, _consts[227]))
	ch = *(*int32)(unsafe.Add(a, _consts[228]))
	Dy = *(*int32)(unsafe.Add(a, _consts[44]))
	if Dy != 0 {
		goto e8
	}
	Fn2553(m, gS, ch)
	a = m.M
di:
	DD = 0
	gT = *(*float64)(unsafe.Add(a, _consts[229]))
	cj = *(*int32)(unsafe.Add(a, _consts[230]))
	DE = *(*int32)(unsafe.Add(a, _consts[44]))
	if DE != 0 {
		goto e9
	}
	Fn2553(m, gT, cj)
	a = m.M
dj:
	DJ = 0
	gU = *(*float64)(unsafe.Add(a, _consts[231]))
	cl = *(*int32)(unsafe.Add(a, _consts[232]))
	DK = *(*int32)(unsafe.Add(a, _consts[44]))
	if DK != 0 {
		goto fa
	}
	Fn2553(m, gU, cl)
	a = m.M
dk:
	DP = 0
	gV = *(*float64)(unsafe.Add(a, _consts[233]))
	cn = *(*int32)(unsafe.Add(a, _consts[234]))
	DQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if DQ != 0 {
		goto fb
	}
	Fn2553(m, gV, cn)
	a = m.M
dl:
	DV = 0
	gW = *(*float64)(unsafe.Add(a, _consts[32]))
	cp = *(*int32)(unsafe.Add(a, _consts[33]))
	DW = *(*int32)(unsafe.Add(a, _consts[44]))
	if DW != 0 {
		goto fc
	}
	Fn2553(m, gW, cp)
	a = m.M
dm:
	D1 = 0
	gX = *(*float64)(unsafe.Add(a, _consts[235]))
	cr = *(*int32)(unsafe.Add(a, _consts[236]))
	D2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if D2 != 0 {
		goto fd
	}
	Fn2553(m, gX, cr)
	a = m.M
dn:
	D7 = 0
	gY = *(*float64)(unsafe.Add(a, _consts[237]))
	ct = *(*int32)(unsafe.Add(a, _consts[238]))
	D8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if D8 != 0 {
		goto fe
	}
	Fn2553(m, gY, ct)
	a = m.M
do:
	Ed = 0
	gZ = *(*float64)(unsafe.Add(a, _consts[239]))
	cv = *(*int32)(unsafe.Add(a, _consts[240]))
	Ee = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ee != 0 {
		goto ff
	}
	Fn2553(m, gZ, cv)
	a = m.M
dp:
	Ej = 0
	tf = *(*int32)(unsafe.Add(a, _consts[241]))
	if tf == Ej {
		goto k
	}
	g0 = base.F64_convert_i32_u(tf)
	ng = 7
	Ek = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ek != 0 {
		goto fg
	}
	Fn2553(m, g0, ng)
	a = m.M
k:
	Eq = 0
	tg = *(*int32)(unsafe.Add(a, _consts[242]))
	if tg == Eq {
		goto l
	}
	g1 = base.F64_convert_i32_u(tg)
	nl = 6
	Er = *(*int32)(unsafe.Add(a, _consts[44]))
	if Er != 0 {
		goto fh
	}
	Fn2553(m, g1, nl)
	a = m.M
l:
	Ex = 0
	th = *(*int32)(unsafe.Add(a, _consts[243]))
	if th == Ex {
		goto m
	}
	g2 = base.F64_convert_i32_u(th)
	nq = 6
	Ey = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ey != 0 {
		goto fi
	}
	Fn2553(m, g2, nq)
	a = m.M
m:
	EE = 0
	ti = *(*int32)(unsafe.Add(a, _consts[244]))
	if ti == EE {
		goto n
	}
	g3 = base.F64_convert_i32_u(ti)
	nv = 6
	EF = *(*int32)(unsafe.Add(a, _consts[44]))
	if EF != 0 {
		goto fj
	}
	Fn2553(m, g3, nv)
	a = m.M
n:
	EL = 0
	tj = *(*int32)(unsafe.Add(a, _consts[245]))
	if tj == EL {
		goto o
	}
	g4 = base.F64_convert_i32_u(tj)
	nA = 6
	EM = *(*int32)(unsafe.Add(a, _consts[44]))
	if EM != 0 {
		goto fk
	}
	Fn2553(m, g4, nA)
	a = m.M
o:
	ES = 0
	g5 = *(*float64)(unsafe.Add(a, _consts[246]))
	cC = *(*int32)(unsafe.Add(a, _consts[247]))
	ET = *(*int32)(unsafe.Add(a, _consts[44]))
	if ET != 0 {
		goto fl
	}
	Fn2553(m, g5, cC)
	a = m.M
dq:
	EY = 0
	tl = *(*int32)(unsafe.Add(a, _consts[248]))
	if tl == EY {
		goto p
	}
	g6 = base.F64_convert_i32_u(tl)
	nI = 7
	EZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if EZ != 0 {
		goto fm
	}
	Fn2553(m, g6, nI)
	a = m.M
p:
	E5 = 0
	tm = *(*int32)(unsafe.Add(a, _consts[249]))
	if tm == E5 {
		goto q
	}
	g7 = base.F64_convert_i32_u(tm)
	nN = 7
	E6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if E6 != 0 {
		goto fn
	}
	Fn2553(m, g7, nN)
	a = m.M
q:
	Fc = 0
	tn = *(*int32)(unsafe.Add(a, _consts[250]))
	if tn == Fc {
		goto r
	}
	g8 = base.F64_convert_i32_u(tn)
	nS = 7
	Fd = *(*int32)(unsafe.Add(a, _consts[44]))
	if Fd != 0 {
		goto fo
	}
	Fn2553(m, g8, nS)
	a = m.M
r:
	Fj = 0
	to = *(*int32)(unsafe.Add(a, _consts[251]))
	if to == Fj {
		goto s
	}
	g9 = base.F64_convert_i32_u(to)
	nX = 7
	Fk = *(*int32)(unsafe.Add(a, _consts[44]))
	if Fk != 0 {
		goto fp
	}
	Fn2553(m, g9, nX)
	a = m.M
s:
	Fq = 0
	tp = *(*int32)(unsafe.Add(a, _consts[252]))
	if tp == Fq {
		goto t
	}
	ha = base.F64_convert_i32_u(tp)
	n2 = 7
	Fr = *(*int32)(unsafe.Add(a, _consts[44]))
	if Fr != 0 {
		goto fq
	}
	Fn2553(m, ha, n2)
	a = m.M
t:
	Fx = 0
	tq = *(*int32)(unsafe.Add(a, _consts[253]))
	if tq == Fx {
		goto u
	}
	hb = base.F64_convert_i32_u(tq)
	n7 = 7
	Fy = *(*int32)(unsafe.Add(a, _consts[44]))
	if Fy != 0 {
		goto fr
	}
	Fn2553(m, hb, n7)
	a = m.M
u:
	FE = 0
	tr = *(*int32)(unsafe.Add(a, _consts[254]))
	if tr == FE {
		goto v
	}
	hc = base.F64_convert_i32_u(tr)
	oc = 7
	FF = *(*int32)(unsafe.Add(a, _consts[44]))
	if FF != 0 {
		goto fs
	}
	Fn2553(m, hc, oc)
	a = m.M
v:
	FL = 0
	ts = *(*int32)(unsafe.Add(a, _consts[255]))
	if ts == FL {
		goto w
	}
	hd = base.F64_convert_i32_u(ts)
	oh = 7
	FM = *(*int32)(unsafe.Add(a, _consts[44]))
	if FM != 0 {
		goto ft
	}
	Fn2553(m, hd, oh)
	a = m.M
w:
	FS = 0
	tt = *(*int32)(unsafe.Add(a, _consts[256]))
	if tt == FS {
		goto x
	}
	he = base.F64_convert_i32_u(tt)
	om = 7
	FT = *(*int32)(unsafe.Add(a, _consts[44]))
	if FT != 0 {
		goto fu
	}
	Fn2553(m, he, om)
	a = m.M
x:
	FZ = 0
	tu = *(*int32)(unsafe.Add(a, _consts[257]))
	if tu == FZ {
		goto y
	}
	hf = base.F64_convert_i32_u(tu)
	or = 7
	F0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if F0 != 0 {
		goto fv
	}
	Fn2553(m, hf, or)
	a = m.M
y:
	F6 = 0
	tv = *(*int32)(unsafe.Add(a, _consts[258]))
	if tv == F6 {
		goto z
	}
	hg = base.F64_convert_i32_u(tv)
	ow = 7
	F7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if F7 != 0 {
		goto fw
	}
	Fn2553(m, hg, ow)
	a = m.M
z:
	Gd = 0
	tw = *(*int32)(unsafe.Add(a, _consts[259]))
	if tw == Gd {
		goto A
	}
	hh = base.F64_convert_i32_u(tw)
	oB = 7
	Ge = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ge != 0 {
		goto fx
	}
	Fn2553(m, hh, oB)
	a = m.M
A:
	Gk = 0
	tx = *(*int32)(unsafe.Add(a, _consts[260]))
	if tx == Gk {
		goto B
	}
	hi = base.F64_convert_i32_u(tx)
	oG = 7
	Gl = *(*int32)(unsafe.Add(a, _consts[44]))
	if Gl != 0 {
		goto fy
	}
	Fn2553(m, hi, oG)
	a = m.M
B:
	Gr = 0
	ty = *(*int32)(unsafe.Add(a, _consts[261]))
	if ty == Gr {
		goto C
	}
	hj = base.F64_convert_i32_u(ty)
	oL = 7
	Gs = *(*int32)(unsafe.Add(a, _consts[44]))
	if Gs != 0 {
		goto fz
	}
	Fn2553(m, hj, oL)
	a = m.M
C:
	Gy = 0
	tz = *(*int32)(unsafe.Add(a, _consts[262]))
	if tz == Gy {
		goto D
	}
	hk = base.F64_convert_i32_u(tz)
	oQ = 7
	Gz = *(*int32)(unsafe.Add(a, _consts[44]))
	if Gz != 0 {
		goto fA
	}
	Fn2553(m, hk, oQ)
	a = m.M
D:
	GF = 0
	tA = *(*int32)(unsafe.Add(a, _consts[263]))
	if tA == GF {
		goto E
	}
	hl = base.F64_convert_i32_u(tA)
	oV = 7
	GG = *(*int32)(unsafe.Add(a, _consts[44]))
	if GG != 0 {
		goto fB
	}
	Fn2553(m, hl, oV)
	a = m.M
E:
	GM = 0
	tB = *(*int32)(unsafe.Add(a, _consts[264]))
	if tB == GM {
		goto F
	}
	hm = base.F64_convert_i32_u(tB)
	o0 = 7
	GN = *(*int32)(unsafe.Add(a, _consts[44]))
	if GN != 0 {
		goto fC
	}
	Fn2553(m, hm, o0)
	a = m.M
F:
	GT = 0
	tC = *(*int32)(unsafe.Add(a, _consts[265]))
	if tC == GT {
		goto G
	}
	hn = base.F64_convert_i32_u(tC)
	o5 = 7
	GU = *(*int32)(unsafe.Add(a, _consts[44]))
	if GU != 0 {
		goto fD
	}
	Fn2553(m, hn, o5)
	a = m.M
G:
	G0 = 0
	tD = *(*int32)(unsafe.Add(a, _consts[266]))
	if tD == G0 {
		goto H
	}
	ho = base.F64_convert_i32_u(tD)
	pa = 7
	G1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if G1 != 0 {
		goto fE
	}
	Fn2553(m, ho, pa)
	a = m.M
H:
	G7 = 0
	tE = *(*int32)(unsafe.Add(a, _consts[267]))
	if tE == G7 {
		goto I
	}
	hp = base.F64_convert_i32_u(tE)
	pf = 7
	G8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if G8 != 0 {
		goto fF
	}
	Fn2553(m, hp, pf)
	a = m.M
I:
	He = 0
	tF = *(*int32)(unsafe.Add(a, _consts[268]))
	if tF == He {
		goto J
	}
	hq = base.F64_convert_i32_u(tF)
	pk = 7
	Hf = *(*int32)(unsafe.Add(a, _consts[44]))
	if Hf != 0 {
		goto fG
	}
	Fn2553(m, hq, pk)
	a = m.M
J:
	Hl = 0
	tG = *(*int32)(unsafe.Add(a, _consts[269]))
	if tG == Hl {
		goto K
	}
	hr = base.F64_convert_i32_u(tG)
	pp = 7
	Hm = *(*int32)(unsafe.Add(a, _consts[44]))
	if Hm != 0 {
		goto fH
	}
	Fn2553(m, hr, pp)
	a = m.M
K:
	Hs = 0
	tH = *(*int32)(unsafe.Add(a, _consts[270]))
	if tH == Hs {
		goto L
	}
	hs = base.F64_convert_i32_u(tH)
	pu = 7
	Ht = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ht != 0 {
		goto fI
	}
	Fn2553(m, hs, pu)
	a = m.M
L:
	Hz = 0
	tI = *(*int32)(unsafe.Add(a, _consts[271]))
	if tI == Hz {
		goto M
	}
	ht = base.F64_convert_i32_u(tI)
	pz = 7
	HA = *(*int32)(unsafe.Add(a, _consts[44]))
	if HA != 0 {
		goto fJ
	}
	Fn2553(m, ht, pz)
	a = m.M
M:
	HG = 0
	tJ = *(*int32)(unsafe.Add(a, _consts[272]))
	if tJ == HG {
		goto N
	}
	hu = base.F64_convert_i32_u(tJ)
	pE = 7
	HH = *(*int32)(unsafe.Add(a, _consts[44]))
	if HH != 0 {
		goto fK
	}
	Fn2553(m, hu, pE)
	a = m.M
N:
	HN = 0
	tK = *(*int32)(unsafe.Add(a, _consts[273]))
	if tK == HN {
		goto O
	}
	hv = base.F64_convert_i32_u(tK)
	pJ = 7
	HO = *(*int32)(unsafe.Add(a, _consts[44]))
	if HO != 0 {
		goto fL
	}
	Fn2553(m, hv, pJ)
	a = m.M
O:
	HU = 0
	tL = *(*int32)(unsafe.Add(a, _consts[274]))
	if tL == HU {
		goto P
	}
	hw = base.F64_convert_i32_u(tL)
	pO = 6
	HV = *(*int32)(unsafe.Add(a, _consts[44]))
	if HV != 0 {
		goto fM
	}
	Fn2553(m, hw, pO)
	a = m.M
P:
	H1 = 0
	hx = *(*float64)(unsafe.Add(a, _consts[275]))
	c5 = *(*int32)(unsafe.Add(a, _consts[276]))
	H2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if H2 != 0 {
		goto fN
	}
	Fn2553(m, hx, c5)
	a = m.M
dr:
	H7 = 0
	tN = *(*int32)(unsafe.Add(a, _consts[277]))
	if tN == H7 {
		goto Q
	}
	hy = base.F64_convert_i32_u(tN)
	pW = 6
	H8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if H8 != 0 {
		goto fO
	}
	Fn2553(m, hy, pW)
	a = m.M
Q:
	Ie = 0
	tO = *(*int32)(unsafe.Add(a, _consts[278]))
	if tO == Ie {
		goto R
	}
	hz = base.F64_convert_i32_u(tO)
	p1 = 6
	If = *(*int32)(unsafe.Add(a, _consts[44]))
	if If != 0 {
		goto fP
	}
	Fn2553(m, hz, p1)
	a = m.M
R:
	Il = 0
	tP = *(*int32)(unsafe.Add(a, _consts[279]))
	if tP == Il {
		goto S
	}
	hA = base.F64_convert_i32_u(tP)
	p6 = 6
	Im = *(*int32)(unsafe.Add(a, _consts[44]))
	if Im != 0 {
		goto fQ
	}
	Fn2553(m, hA, p6)
	a = m.M
S:
	Is = 0
	tQ = *(*int32)(unsafe.Add(a, _consts[280]))
	if tQ == Is {
		goto T
	}
	hB = base.F64_convert_i32_u(tQ)
	qb = 6
	It = *(*int32)(unsafe.Add(a, _consts[44]))
	if It != 0 {
		goto fR
	}
	Fn2553(m, hB, qb)
	a = m.M
T:
	Iz = 0
	tR = *(*int32)(unsafe.Add(a, _consts[281]))
	if tR == Iz {
		goto U
	}
	hC = base.F64_convert_i32_u(tR)
	qg = 6
	IA = *(*int32)(unsafe.Add(a, _consts[44]))
	if IA != 0 {
		goto fS
	}
	Fn2553(m, hC, qg)
	a = m.M
U:
	IG = 0
	tS = *(*int32)(unsafe.Add(a, _consts[282]))
	if tS == IG {
		goto V
	}
	hD = base.F64_convert_i32_u(tS)
	ql = 6
	IH = *(*int32)(unsafe.Add(a, _consts[44]))
	if IH != 0 {
		goto fT
	}
	Fn2553(m, hD, ql)
	a = m.M
V:
	IN = 0
	tT = *(*int32)(unsafe.Add(a, _consts[283]))
	if tT == IN {
		goto W
	}
	hE = base.F64_convert_i32_u(tT)
	qq = 6
	IO = *(*int32)(unsafe.Add(a, _consts[44]))
	if IO != 0 {
		goto fU
	}
	Fn2553(m, hE, qq)
	a = m.M
W:
	IU = 0
	tU = *(*int32)(unsafe.Add(a, _consts[284]))
	if tU == IU {
		goto X
	}
	hF = base.F64_convert_i32_u(tU)
	qv = 6
	IV = *(*int32)(unsafe.Add(a, _consts[44]))
	if IV != 0 {
		goto fV
	}
	Fn2553(m, hF, qv)
	a = m.M
X:
	I1 = 0
	tV = *(*int32)(unsafe.Add(a, _consts[285]))
	if tV == I1 {
		goto Y
	}
	hG = base.F64_convert_i32_u(tV)
	qA = 6
	I2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if I2 != 0 {
		goto fW
	}
	Fn2553(m, hG, qA)
	a = m.M
Y:
	I8 = 0
	tW = *(*int32)(unsafe.Add(a, _consts[286]))
	if tW == I8 {
		goto Z
	}
	hH = base.F64_convert_i32_u(tW)
	qF = 6
	I9 = *(*int32)(unsafe.Add(a, _consts[44]))
	if I9 != 0 {
		goto fX
	}
	Fn2553(m, hH, qF)
	a = m.M
Z:
	Jf = 0
	tX = *(*int32)(unsafe.Add(a, _consts[287]))
	if tX == Jf {
		goto aa
	}
	hI = base.F64_convert_i32_u(tX)
	qK = 6
	Jg = *(*int32)(unsafe.Add(a, _consts[44]))
	if Jg != 0 {
		goto fY
	}
	Fn2553(m, hI, qK)
	a = m.M
aa:
	Jm = 0
	tY = *(*int32)(unsafe.Add(a, _consts[288]))
	if tY == Jm {
		goto ab
	}
	hJ = base.F64_convert_i32_u(tY)
	qP = 6
	Jn = *(*int32)(unsafe.Add(a, _consts[44]))
	if Jn != 0 {
		goto fZ
	}
	Fn2553(m, hJ, qP)
	a = m.M
ab:
	Jt = 0
	tZ = *(*int32)(unsafe.Add(a, _consts[289]))
	if tZ == Jt {
		goto ac
	}
	hK = base.F64_convert_i32_u(tZ)
	qU = 6
	Ju = *(*int32)(unsafe.Add(a, _consts[44]))
	if Ju != 0 {
		goto f0
	}
	Fn2553(m, hK, qU)
	a = m.M
ac:
	JA = 0
	t0 = *(*int32)(unsafe.Add(a, _consts[290]))
	if t0 == JA {
		goto ad
	}
	hL = base.F64_convert_i32_u(t0)
	qZ = 6
	JB = *(*int32)(unsafe.Add(a, _consts[44]))
	if JB != 0 {
		goto f1
	}
	Fn2553(m, hL, qZ)
	a = m.M
ad:
	JH = 0
	t1 = *(*int32)(unsafe.Add(a, _consts[291]))
	if t1 == JH {
		goto ae
	}
	hM = base.F64_convert_i32_u(t1)
	q4 = 6
	JI = *(*int32)(unsafe.Add(a, _consts[44]))
	if JI != 0 {
		goto f2
	}
	Fn2553(m, hM, q4)
	a = m.M
ae:
	JO = 0
	hN = *(*float64)(unsafe.Add(a, _consts[292]))
	dm = *(*int32)(unsafe.Add(a, _consts[293]))
	JP = *(*int32)(unsafe.Add(a, _consts[44]))
	if JP != 0 {
		goto f3
	}
	Fn2553(m, hN, dm)
	a = m.M
ds:
	JU = 0
	hO = *(*float64)(unsafe.Add(a, _consts[294]))
	do = *(*int32)(unsafe.Add(a, _consts[295]))
	JV = *(*int32)(unsafe.Add(a, _consts[44]))
	if JV != 0 {
		goto f4
	}
	Fn2553(m, hO, do)
	a = m.M
dt:
	J0 = 0
	hP = *(*float64)(unsafe.Add(a, _consts[296]))
	dq = *(*int32)(unsafe.Add(a, _consts[297]))
	J1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if J1 != 0 {
		goto f5
	}
	Fn2553(m, hP, dq)
	a = m.M
du:
	J6 = 0
	hQ = *(*float64)(unsafe.Add(a, _consts[298]))
	ds = *(*int32)(unsafe.Add(a, _consts[299]))
	J7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if J7 != 0 {
		goto f6
	}
	Fn2553(m, hQ, ds)
	a = m.M
dv:
	Kc = 0
	hR = *(*float64)(unsafe.Add(a, _consts[300]))
	du = *(*int32)(unsafe.Add(a, _consts[301]))
	Kd = *(*int32)(unsafe.Add(a, _consts[44]))
	if Kd != 0 {
		goto f7
	}
	Fn2553(m, hR, du)
	a = m.M
dw:
	Ki = 0
	hS = *(*float64)(unsafe.Add(a, _consts[302]))
	dw = *(*int32)(unsafe.Add(a, _consts[303]))
	Kj = *(*int32)(unsafe.Add(a, _consts[44]))
	if Kj != 0 {
		goto f8
	}
	Fn2553(m, hS, dw)
	a = m.M
dx:
	Ko = 0
	hT = *(*float64)(unsafe.Add(a, _consts[304]))
	dy = *(*int32)(unsafe.Add(a, _consts[305]))
	Kp = *(*int32)(unsafe.Add(a, _consts[44]))
	if Kp != 0 {
		goto f9
	}
	Fn2553(m, hT, dy)
	a = m.M
dy:
	Ku = 0
	hU = *(*float64)(unsafe.Add(a, _consts[306]))
	dA = *(*int32)(unsafe.Add(a, _consts[307]))
	Kv = *(*int32)(unsafe.Add(a, _consts[44]))
	if Kv != 0 {
		goto ga
	}
	Fn2553(m, hU, dA)
	a = m.M
dz:
	KA = 0
	hV = *(*float64)(unsafe.Add(a, _consts[308]))
	dC = *(*int32)(unsafe.Add(a, _consts[309]))
	KB = *(*int32)(unsafe.Add(a, _consts[44]))
	if KB != 0 {
		goto gb
	}
	Fn2553(m, hV, dC)
	a = m.M
dA:
	return
dB:
	dE = base.I32_trunc_sat_f64_s(fk)
	if dE != 0 {
		goto gc
	}
	if b != 4 {
		goto af
	}
gc:
	rA = *(*int32)(unsafe.Add(a, _consts[14]))
	if b&-129 != 67 {
		goto gd
	}
	if uint32(dE) < uint32(rA) {
		goto af
	}
gd:
	if dE < 1 {
		goto ge
	}
	if !(uint32(dE) < uint32(rA)) {
	}
ge:
	ud = 0
	hW = *(*int32)(unsafe.Add(a, _consts[45]))
	hX = *(*int32)(unsafe.Add(a, _consts[46]))
	if hX != 16 {
		goto gf
	}
	c = hW << 4
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = ue
	uf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = b
	KG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = fk
	*(*int32)(unsafe.Add(a, _consts[45])) = (hW + 1) & 15
	Fn2553(m, KG, uf)
	a = m.M
	goto bV
af:
	goto bV
gf:
	ug = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = hX + 1
	hY = (hW + hX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[47]))) = ug
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[48]))) = b
	*(*float64)(unsafe.Add(a, uint32(hY)+uint32(_consts[49]))) = fk
	goto af
dC:
	h0 = base.I32_trunc_sat_f64_s(fl)
	if h0 != 0 {
		goto gg
	}
gh:
	goto a
gg:
	uj = *(*int32)(unsafe.Add(a, _consts[14]))
	if h0 < 1 {
		goto gi
	}
	if !(uint32(h0) < uint32(uj)) {
	}
gi:
	uk = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[45]))
	h2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if h2 == 16 {
		d = h1 << 4
		ul = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = ul
		um = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = hZ
		KH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = fl
		*(*int32)(unsafe.Add(a, _consts[45])) = (h1 + 1) & 15
		Fn2553(m, KH, um)
		a = m.M
		goto a
	}
	un = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = h2 + 1
	h3 = (h1 + h2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[47]))) = un
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[48]))) = hZ
	*(*float64)(unsafe.Add(a, uint32(h3)+uint32(_consts[49]))) = fl
	goto gh
dD:
	dF = base.I32_trunc_sat_f64_s(fm)
	if dF != 0 {
		goto gj
	}
	if e != 4 {
		goto ag
	}
gj:
	rC = *(*int32)(unsafe.Add(a, _consts[14]))
	if e&-129 != 67 {
		goto gk
	}
	if uint32(dF) < uint32(rC) {
		goto ag
	}
gk:
	if dF < 1 {
		goto gl
	}
	if !(uint32(dF) < uint32(rC)) {
	}
gl:
	uq = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[45]))
	h5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if h5 != 16 {
		goto gm
	}
	f = h4 << 4
	ur = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = ur
	us = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = e
	KI = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = fm
	*(*int32)(unsafe.Add(a, _consts[45])) = (h4 + 1) & 15
	Fn2553(m, KI, us)
	a = m.M
	goto bW
ag:
	goto bW
gm:
	ut = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = h5 + 1
	h6 = (h4 + h5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[47]))) = ut
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[48]))) = e
	*(*float64)(unsafe.Add(a, uint32(h6)+uint32(_consts[49]))) = fm
	goto ag
dE:
	dG = base.I32_trunc_sat_f64_s(fn)
	if dG != 0 {
		goto gn
	}
	if g != 4 {
		goto ah
	}
gn:
	rD = *(*int32)(unsafe.Add(a, _consts[14]))
	if g&-129 != 67 {
		goto gp
	}
	if uint32(dG) < uint32(rD) {
		goto ah
	}
gp:
	if dG < 1 {
		goto gq
	}
	if !(uint32(dG) < uint32(rD)) {
	}
gq:
	uw = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[45]))
	h8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if h8 != 16 {
		goto gr
	}
	h = h7 << 4
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = g
	KJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = fn
	*(*int32)(unsafe.Add(a, _consts[45])) = (h7 + 1) & 15
	Fn2553(m, KJ, uy)
	a = m.M
	goto bX
ah:
	goto bX
gr:
	uz = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = h8 + 1
	h9 = (h7 + h8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[47]))) = uz
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[48]))) = g
	*(*float64)(unsafe.Add(a, uint32(h9)+uint32(_consts[49]))) = fn
	goto ah
dF:
	dH = base.I32_trunc_sat_f64_s(fo)
	if dH != 0 {
		goto gs
	}
	if i != 4 {
		goto ai
	}
gs:
	rE = *(*int32)(unsafe.Add(a, _consts[14]))
	if i&-129 != 67 {
		goto gt
	}
	if uint32(dH) < uint32(rE) {
		goto ai
	}
gt:
	if dH < 1 {
		goto gu
	}
	if !(uint32(dH) < uint32(rE)) {
	}
gu:
	uC = 0
	ia = *(*int32)(unsafe.Add(a, _consts[45]))
	ib = *(*int32)(unsafe.Add(a, _consts[46]))
	if ib != 16 {
		goto gv
	}
	j = ia << 4
	uD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = i
	KK = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = fo
	*(*int32)(unsafe.Add(a, _consts[45])) = (ia + 1) & 15
	Fn2553(m, KK, uE)
	a = m.M
	goto bY
ai:
	goto bY
gv:
	uF = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ib + 1
	ic = (ia + ib) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[47]))) = uF
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[48]))) = i
	*(*float64)(unsafe.Add(a, uint32(ic)+uint32(_consts[49]))) = fo
	goto ai
dG:
	ie = base.I32_trunc_sat_f64_s(fp)
	if ie != 0 {
		goto gw
	}
gx:
	goto b
gw:
	uI = *(*int32)(unsafe.Add(a, _consts[14]))
	if ie < 1 {
		goto gy
	}
	if !(uint32(ie) < uint32(uI)) {
	}
gy:
	uJ = 0
	ig = *(*int32)(unsafe.Add(a, _consts[45]))
	ih = *(*int32)(unsafe.Add(a, _consts[46]))
	if ih == 16 {
		k = ig << 4
		uK = 0
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47]))) = uK
		uL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))) = id
		KL = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = fp
		*(*int32)(unsafe.Add(a, _consts[45])) = (ig + 1) & 15
		Fn2553(m, KL, uL)
		a = m.M
		goto b
	}
	uM = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ih + 1
	ii = (ig + ih) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[47]))) = uM
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[48]))) = id
	*(*float64)(unsafe.Add(a, uint32(ii)+uint32(_consts[49]))) = fp
	goto gx
dH:
	dI = base.I32_trunc_sat_f64_s(fq)
	if dI != 0 {
		goto gz
	}
	if l != 4 {
		goto aj
	}
gz:
	rG = *(*int32)(unsafe.Add(a, _consts[14]))
	if l&-129 != 67 {
		goto gA
	}
	if uint32(dI) < uint32(rG) {
		goto aj
	}
gA:
	if dI < 1 {
		goto gB
	}
	if !(uint32(dI) < uint32(rG)) {
	}
gB:
	uP = 0
	ij = *(*int32)(unsafe.Add(a, _consts[45]))
	ik = *(*int32)(unsafe.Add(a, _consts[46]))
	if ik != 16 {
		goto gC
	}
	n = ij << 4
	uQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))) = l
	KM = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))) = fq
	*(*int32)(unsafe.Add(a, _consts[45])) = (ij + 1) & 15
	Fn2553(m, KM, uR)
	a = m.M
	goto bZ
aj:
	goto bZ
gC:
	uS = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ik + 1
	il = (ij + ik) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[47]))) = uS
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[48]))) = l
	*(*float64)(unsafe.Add(a, uint32(il)+uint32(_consts[49]))) = fq
	goto aj
dI:
	dJ = base.I32_trunc_sat_f64_s(fr)
	if dJ != 0 {
		goto gD
	}
	if o != 4 {
		goto ak
	}
gD:
	rH = *(*int32)(unsafe.Add(a, _consts[14]))
	if o&-129 != 67 {
		goto gE
	}
	if uint32(dJ) < uint32(rH) {
		goto ak
	}
gE:
	if dJ < 1 {
		goto gF
	}
	if !(uint32(dJ) < uint32(rH)) {
	}
gF:
	uV = 0
	im = *(*int32)(unsafe.Add(a, _consts[45]))
	in = *(*int32)(unsafe.Add(a, _consts[46]))
	if in != 16 {
		goto gG
	}
	p = im << 4
	uW = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47]))) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48]))) = o
	KN = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = fr
	*(*int32)(unsafe.Add(a, _consts[45])) = (im + 1) & 15
	Fn2553(m, KN, uX)
	a = m.M
	goto b0
ak:
	goto b0
gG:
	uY = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = in + 1
	io = (im + in) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[47]))) = uY
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[48]))) = o
	*(*float64)(unsafe.Add(a, uint32(io)+uint32(_consts[49]))) = fr
	goto ak
dJ:
	dK = base.I32_trunc_sat_f64_s(fs)
	if dK != 0 {
		goto gH
	}
	if q != 4 {
		goto al
	}
gH:
	rI = *(*int32)(unsafe.Add(a, _consts[14]))
	if q&-129 != 67 {
		goto gI
	}
	if uint32(dK) < uint32(rI) {
		goto al
	}
gI:
	if dK < 1 {
		goto gJ
	}
	if !(uint32(dK) < uint32(rI)) {
	}
gJ:
	u1 = 0
	ip = *(*int32)(unsafe.Add(a, _consts[45]))
	iq = *(*int32)(unsafe.Add(a, _consts[46]))
	if iq != 16 {
		goto gK
	}
	r = ip << 4
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47]))) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48]))) = q
	KO = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = fs
	*(*int32)(unsafe.Add(a, _consts[45])) = (ip + 1) & 15
	Fn2553(m, KO, u3)
	a = m.M
	goto b1
al:
	goto b1
gK:
	u4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iq + 1
	ir = (ip + iq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[47]))) = u4
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[48]))) = q
	*(*float64)(unsafe.Add(a, uint32(ir)+uint32(_consts[49]))) = fs
	goto al
dK:
	dL = base.I32_trunc_sat_f64_s(ft)
	if dL != 0 {
		goto gL
	}
	if s != 4 {
		goto am
	}
gL:
	rJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if s&-129 != 67 {
		goto gM
	}
	if uint32(dL) < uint32(rJ) {
		goto am
	}
gM:
	if dL < 1 {
		goto gN
	}
	if !(uint32(dL) < uint32(rJ)) {
	}
gN:
	u7 = 0
	is = *(*int32)(unsafe.Add(a, _consts[45]))
	it = *(*int32)(unsafe.Add(a, _consts[46]))
	if it != 16 {
		goto gO
	}
	t = is << 4
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47]))) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48]))) = s
	KP = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))) = ft
	*(*int32)(unsafe.Add(a, _consts[45])) = (is + 1) & 15
	Fn2553(m, KP, u9)
	a = m.M
	goto b2
am:
	goto b2
gO:
	va = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = it + 1
	iu = (is + it) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[47]))) = va
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(iu)+uint32(_consts[49]))) = ft
	goto am
dL:
	dM = base.I32_trunc_sat_f64_s(fu)
	if dM != 0 {
		goto gP
	}
	if u != 4 {
		goto an
	}
gP:
	rK = *(*int32)(unsafe.Add(a, _consts[14]))
	if u&-129 != 67 {
		goto gQ
	}
	if uint32(dM) < uint32(rK) {
		goto an
	}
gQ:
	if dM < 1 {
		goto gR
	}
	if !(uint32(dM) < uint32(rK)) {
	}
gR:
	vd = 0
	iv = *(*int32)(unsafe.Add(a, _consts[45]))
	iw = *(*int32)(unsafe.Add(a, _consts[46]))
	if iw != 16 {
		goto gS
	}
	v = iv << 4
	ve = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))) = ve
	vf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48]))) = u
	KQ = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[49]))) = fu
	*(*int32)(unsafe.Add(a, _consts[45])) = (iv + 1) & 15
	Fn2553(m, KQ, vf)
	a = m.M
	goto b3
an:
	goto b3
gS:
	vg = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iw + 1
	ix = (iv + iw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[47]))) = vg
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[48]))) = u
	*(*float64)(unsafe.Add(a, uint32(ix)+uint32(_consts[49]))) = fu
	goto an
dM:
	dN = base.I32_trunc_sat_f64_s(fv)
	if dN != 0 {
		goto gT
	}
	if w != 4 {
		goto ao
	}
gT:
	rL = *(*int32)(unsafe.Add(a, _consts[14]))
	if w&-129 != 67 {
		goto gU
	}
	if uint32(dN) < uint32(rL) {
		goto ao
	}
gU:
	if dN < 1 {
		goto gV
	}
	if !(uint32(dN) < uint32(rL)) {
	}
gV:
	vj = 0
	iy = *(*int32)(unsafe.Add(a, _consts[45]))
	iz = *(*int32)(unsafe.Add(a, _consts[46]))
	if iz != 16 {
		goto gW
	}
	x = iy << 4
	vk = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47]))) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48]))) = w
	KR = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[49]))) = fv
	*(*int32)(unsafe.Add(a, _consts[45])) = (iy + 1) & 15
	Fn2553(m, KR, vl)
	a = m.M
	goto b4
ao:
	goto b4
gW:
	vm = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iz + 1
	iA = (iy + iz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[47]))) = vm
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[48]))) = w
	*(*float64)(unsafe.Add(a, uint32(iA)+uint32(_consts[49]))) = fv
	goto ao
dN:
	dO = base.I32_trunc_sat_f64_s(fw)
	if dO != 0 {
		goto gX
	}
	if y != 4 {
		goto ap
	}
gX:
	rM = *(*int32)(unsafe.Add(a, _consts[14]))
	if y&-129 != 67 {
		goto gY
	}
	if uint32(dO) < uint32(rM) {
		goto ap
	}
gY:
	if dO < 1 {
		goto gZ
	}
	if !(uint32(dO) < uint32(rM)) {
	}
gZ:
	vp = 0
	iB = *(*int32)(unsafe.Add(a, _consts[45]))
	iC = *(*int32)(unsafe.Add(a, _consts[46]))
	if iC != 16 {
		goto g0
	}
	z = iB << 4
	vq = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47]))) = vq
	vr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48]))) = y
	KS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[49]))) = fw
	*(*int32)(unsafe.Add(a, _consts[45])) = (iB + 1) & 15
	Fn2553(m, KS, vr)
	a = m.M
	goto b5
ap:
	goto b5
g0:
	vs = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iC + 1
	iD = (iB + iC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[47]))) = vs
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[48]))) = y
	*(*float64)(unsafe.Add(a, uint32(iD)+uint32(_consts[49]))) = fw
	goto ap
dO:
	dP = base.I32_trunc_sat_f64_s(fx)
	if dP != 0 {
		goto g1
	}
	if A != 4 {
		goto aq
	}
g1:
	rN = *(*int32)(unsafe.Add(a, _consts[14]))
	if A&-129 != 67 {
		goto g2
	}
	if uint32(dP) < uint32(rN) {
		goto aq
	}
g2:
	if dP < 1 {
		goto g3
	}
	if !(uint32(dP) < uint32(rN)) {
	}
g3:
	vv = 0
	iE = *(*int32)(unsafe.Add(a, _consts[45]))
	iF = *(*int32)(unsafe.Add(a, _consts[46]))
	if iF != 16 {
		goto g4
	}
	B = iE << 4
	vw = 0
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47]))) = vw
	vx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48]))) = A
	KT = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[49]))) = fx
	*(*int32)(unsafe.Add(a, _consts[45])) = (iE + 1) & 15
	Fn2553(m, KT, vx)
	a = m.M
	goto b6
aq:
	goto b6
g4:
	vy = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iF + 1
	iG = (iE + iF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[47]))) = vy
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[48]))) = A
	*(*float64)(unsafe.Add(a, uint32(iG)+uint32(_consts[49]))) = fx
	goto aq
dP:
	dQ = base.I32_trunc_sat_f64_s(fy)
	if dQ != 0 {
		goto g5
	}
	if C != 4 {
		goto ar
	}
g5:
	rO = *(*int32)(unsafe.Add(a, _consts[14]))
	if C&-129 != 67 {
		goto g6
	}
	if uint32(dQ) < uint32(rO) {
		goto ar
	}
g6:
	if dQ < 1 {
		goto g7
	}
	if !(uint32(dQ) < uint32(rO)) {
	}
g7:
	vB = 0
	iH = *(*int32)(unsafe.Add(a, _consts[45]))
	iI = *(*int32)(unsafe.Add(a, _consts[46]))
	if iI != 16 {
		goto g8
	}
	D = iH << 4
	vC = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47]))) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48]))) = C
	KU = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[49]))) = fy
	*(*int32)(unsafe.Add(a, _consts[45])) = (iH + 1) & 15
	Fn2553(m, KU, vD)
	a = m.M
	goto b7
ar:
	goto b7
g8:
	vE = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iI + 1
	iJ = (iH + iI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[47]))) = vE
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[48]))) = C
	*(*float64)(unsafe.Add(a, uint32(iJ)+uint32(_consts[49]))) = fy
	goto ar
dQ:
	dR = base.I32_trunc_sat_f64_s(fz)
	if dR != 0 {
		goto g9
	}
	if E != 4 {
		goto as
	}
g9:
	rP = *(*int32)(unsafe.Add(a, _consts[14]))
	if E&-129 != 67 {
		goto ha
	}
	if uint32(dR) < uint32(rP) {
		goto as
	}
ha:
	if dR < 1 {
		goto hb
	}
	if !(uint32(dR) < uint32(rP)) {
	}
hb:
	vH = 0
	iK = *(*int32)(unsafe.Add(a, _consts[45]))
	iL = *(*int32)(unsafe.Add(a, _consts[46]))
	if iL != 16 {
		goto hc
	}
	F = iK << 4
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[47]))) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48]))) = E
	KV = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[49]))) = fz
	*(*int32)(unsafe.Add(a, _consts[45])) = (iK + 1) & 15
	Fn2553(m, KV, vJ)
	a = m.M
	goto b8
as:
	goto b8
hc:
	vK = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iL + 1
	iM = (iK + iL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[47]))) = vK
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[48]))) = E
	*(*float64)(unsafe.Add(a, uint32(iM)+uint32(_consts[49]))) = fz
	goto as
dR:
	dS = base.I32_trunc_sat_f64_s(fA)
	if dS != 0 {
		goto hd
	}
	if G != 4 {
		goto at
	}
hd:
	rQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if G&-129 != 67 {
		goto he
	}
	if uint32(dS) < uint32(rQ) {
		goto at
	}
he:
	if dS < 1 {
		goto hf
	}
	if !(uint32(dS) < uint32(rQ)) {
	}
hf:
	vN = 0
	iN = *(*int32)(unsafe.Add(a, _consts[45]))
	iO = *(*int32)(unsafe.Add(a, _consts[46]))
	if iO != 16 {
		goto hg
	}
	H = iN << 4
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47]))) = vO
	vP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48]))) = G
	KW = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[49]))) = fA
	*(*int32)(unsafe.Add(a, _consts[45])) = (iN + 1) & 15
	Fn2553(m, KW, vP)
	a = m.M
	goto b9
at:
	goto b9
hg:
	vQ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iO + 1
	iP = (iN + iO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[47]))) = vQ
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[48]))) = G
	*(*float64)(unsafe.Add(a, uint32(iP)+uint32(_consts[49]))) = fA
	goto at
dS:
	dT = base.I32_trunc_sat_f64_s(fB)
	if dT != 0 {
		goto hh
	}
	if I != 4 {
		goto au
	}
hh:
	rR = *(*int32)(unsafe.Add(a, _consts[14]))
	if I&-129 != 67 {
		goto hi
	}
	if uint32(dT) < uint32(rR) {
		goto au
	}
hi:
	if dT < 1 {
		goto hj
	}
	if !(uint32(dT) < uint32(rR)) {
	}
hj:
	vT = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[45]))
	iR = *(*int32)(unsafe.Add(a, _consts[46]))
	if iR != 16 {
		goto hk
	}
	J = iQ << 4
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[47]))) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48]))) = I
	KX = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = fB
	*(*int32)(unsafe.Add(a, _consts[45])) = (iQ + 1) & 15
	Fn2553(m, KX, vV)
	a = m.M
	goto ca
au:
	goto ca
hk:
	vW = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iR + 1
	iS = (iQ + iR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[47]))) = vW
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[48]))) = I
	*(*float64)(unsafe.Add(a, uint32(iS)+uint32(_consts[49]))) = fB
	goto au
dT:
	dU = base.I32_trunc_sat_f64_s(fC)
	if dU != 0 {
		goto hl
	}
	if K != 4 {
		goto av
	}
hl:
	rS = *(*int32)(unsafe.Add(a, _consts[14]))
	if K&-129 != 67 {
		goto hm
	}
	if uint32(dU) < uint32(rS) {
		goto av
	}
hm:
	if dU < 1 {
		goto hn
	}
	if !(uint32(dU) < uint32(rS)) {
	}
hn:
	vZ = 0
	iT = *(*int32)(unsafe.Add(a, _consts[45]))
	iU = *(*int32)(unsafe.Add(a, _consts[46]))
	if iU != 16 {
		goto ho
	}
	L = iT << 4
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47]))) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48]))) = K
	KY = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[49]))) = fC
	*(*int32)(unsafe.Add(a, _consts[45])) = (iT + 1) & 15
	Fn2553(m, KY, v1)
	a = m.M
	goto cb
av:
	goto cb
ho:
	v2 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iU + 1
	iV = (iT + iU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[47]))) = v2
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[48]))) = K
	*(*float64)(unsafe.Add(a, uint32(iV)+uint32(_consts[49]))) = fC
	goto av
dU:
	dV = base.I32_trunc_sat_f64_s(fD)
	if dV != 0 {
		goto hp
	}
	if N != 4 {
		goto aw
	}
hp:
	rT = *(*int32)(unsafe.Add(a, _consts[14]))
	if N&-129 != 67 {
		goto hq
	}
	if uint32(dV) < uint32(rT) {
		goto aw
	}
hq:
	if dV < 1 {
		goto hr
	}
	if !(uint32(dV) < uint32(rT)) {
	}
hr:
	v5 = 0
	iW = *(*int32)(unsafe.Add(a, _consts[45]))
	iX = *(*int32)(unsafe.Add(a, _consts[46]))
	if iX != 16 {
		goto hs
	}
	O = iW << 4
	v6 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47]))) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[48]))) = N
	KZ = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[49]))) = fD
	*(*int32)(unsafe.Add(a, _consts[45])) = (iW + 1) & 15
	Fn2553(m, KZ, v7)
	a = m.M
	goto cc
aw:
	goto cc
hs:
	v8 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = iX + 1
	iY = (iW + iX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[47]))) = v8
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[48]))) = N
	*(*float64)(unsafe.Add(a, uint32(iY)+uint32(_consts[49]))) = fD
	goto aw
dV:
	dW = base.I32_trunc_sat_f64_s(fE)
	if dW != 0 {
		goto ht
	}
	if P != 4 {
		goto ax
	}
ht:
	rU = *(*int32)(unsafe.Add(a, _consts[14]))
	if P&-129 != 67 {
		goto hu
	}
	if uint32(dW) < uint32(rU) {
		goto ax
	}
hu:
	if dW < 1 {
		goto hv
	}
	if !(uint32(dW) < uint32(rU)) {
	}
hv:
	wb = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[45]))
	i0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if i0 != 16 {
		goto hw
	}
	Q = iZ << 4
	wc = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[47]))) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48]))) = P
	K0 = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[49]))) = fE
	*(*int32)(unsafe.Add(a, _consts[45])) = (iZ + 1) & 15
	Fn2553(m, K0, wd)
	a = m.M
	goto cd
ax:
	goto cd
hw:
	we = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = i0 + 1
	i1 = (iZ + i0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[47]))) = we
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[48]))) = P
	*(*float64)(unsafe.Add(a, uint32(i1)+uint32(_consts[49]))) = fE
	goto ax
dW:
	dX = base.I32_trunc_sat_f64_s(fF)
	if dX != 0 {
		goto hx
	}
	if R != 4 {
		goto ay
	}
hx:
	rV = *(*int32)(unsafe.Add(a, _consts[14]))
	if R&-129 != 67 {
		goto hy
	}
	if uint32(dX) < uint32(rV) {
		goto ay
	}
hy:
	if dX < 1 {
		goto hz
	}
	if !(uint32(dX) < uint32(rV)) {
	}
hz:
	wh = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[45]))
	i3 = *(*int32)(unsafe.Add(a, _consts[46]))
	if i3 != 16 {
		goto hA
	}
	S = i2 << 4
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[47]))) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[48]))) = R
	K1 = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[49]))) = fF
	*(*int32)(unsafe.Add(a, _consts[45])) = (i2 + 1) & 15
	Fn2553(m, K1, wj)
	a = m.M
	goto ce
ay:
	goto ce
hA:
	wk = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = i3 + 1
	i4 = (i2 + i3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[47]))) = wk
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[48]))) = R
	*(*float64)(unsafe.Add(a, uint32(i4)+uint32(_consts[49]))) = fF
	goto ay
dX:
	dY = base.I32_trunc_sat_f64_s(fG)
	if dY != 0 {
		goto hB
	}
	if T != 4 {
		goto az
	}
hB:
	rW = *(*int32)(unsafe.Add(a, _consts[14]))
	if T&-129 != 67 {
		goto hC
	}
	if uint32(dY) < uint32(rW) {
		goto az
	}
hC:
	if dY < 1 {
		goto hD
	}
	if !(uint32(dY) < uint32(rW)) {
	}
hD:
	wn = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[45]))
	i6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if i6 != 16 {
		goto hE
	}
	U = i5 << 4
	wo = 0
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47]))) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48]))) = T
	K2 = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[49]))) = fG
	*(*int32)(unsafe.Add(a, _consts[45])) = (i5 + 1) & 15
	Fn2553(m, K2, wp)
	a = m.M
	goto cf
az:
	goto cf
hE:
	wq = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = i6 + 1
	i7 = (i5 + i6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[47]))) = wq
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[48]))) = T
	*(*float64)(unsafe.Add(a, uint32(i7)+uint32(_consts[49]))) = fG
	goto az
dY:
	dZ = base.I32_trunc_sat_f64_s(fH)
	if dZ != 0 {
		goto hF
	}
	if V != 4 {
		goto aA
	}
hF:
	rX = *(*int32)(unsafe.Add(a, _consts[14]))
	if V&-129 != 67 {
		goto hG
	}
	if uint32(dZ) < uint32(rX) {
		goto aA
	}
hG:
	if dZ < 1 {
		goto hH
	}
	if !(uint32(dZ) < uint32(rX)) {
	}
hH:
	wt = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[45]))
	i9 = *(*int32)(unsafe.Add(a, _consts[46]))
	if i9 != 16 {
		goto hI
	}
	W = i8 << 4
	wu = 0
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47]))) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48]))) = V
	K3 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[49]))) = fH
	*(*int32)(unsafe.Add(a, _consts[45])) = (i8 + 1) & 15
	Fn2553(m, K3, wv)
	a = m.M
	goto cg
aA:
	goto cg
hI:
	ww = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = i9 + 1
	ja = (i8 + i9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[47]))) = ww
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[48]))) = V
	*(*float64)(unsafe.Add(a, uint32(ja)+uint32(_consts[49]))) = fH
	goto aA
dZ:
	d0 = base.I32_trunc_sat_f64_s(fI)
	if d0 != 0 {
		goto hJ
	}
	if X != 4 {
		goto aB
	}
hJ:
	rY = *(*int32)(unsafe.Add(a, _consts[14]))
	if X&-129 != 67 {
		goto hK
	}
	if uint32(d0) < uint32(rY) {
		goto aB
	}
hK:
	if d0 < 1 {
		goto hL
	}
	if !(uint32(d0) < uint32(rY)) {
	}
hL:
	wz = 0
	jb = *(*int32)(unsafe.Add(a, _consts[45]))
	jc = *(*int32)(unsafe.Add(a, _consts[46]))
	if jc != 16 {
		goto hM
	}
	Y = jb << 4
	wA = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47]))) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48]))) = X
	K4 = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[49]))) = fI
	*(*int32)(unsafe.Add(a, _consts[45])) = (jb + 1) & 15
	Fn2553(m, K4, wB)
	a = m.M
	goto ch
aB:
	goto ch
hM:
	wC = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jc + 1
	jd = (jb + jc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[47]))) = wC
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[48]))) = X
	*(*float64)(unsafe.Add(a, uint32(jd)+uint32(_consts[49]))) = fI
	goto aB
d0:
	d1 = base.I32_trunc_sat_f64_s(fJ)
	if d1 != 0 {
		goto hN
	}
	if Z != 4 {
		goto aC
	}
hN:
	rZ = *(*int32)(unsafe.Add(a, _consts[14]))
	if Z&-129 != 67 {
		goto hO
	}
	if uint32(d1) < uint32(rZ) {
		goto aC
	}
hO:
	if d1 < 1 {
		goto hP
	}
	if !(uint32(d1) < uint32(rZ)) {
	}
hP:
	wF = 0
	je = *(*int32)(unsafe.Add(a, _consts[45]))
	jf = *(*int32)(unsafe.Add(a, _consts[46]))
	if jf != 16 {
		goto hQ
	}
	aa = je << 4
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[47]))) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48]))) = Z
	K5 = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[49]))) = fJ
	*(*int32)(unsafe.Add(a, _consts[45])) = (je + 1) & 15
	Fn2553(m, K5, wH)
	a = m.M
	goto ci
aC:
	goto ci
hQ:
	wI = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jf + 1
	jg = (je + jf) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[47]))) = wI
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[48]))) = Z
	*(*float64)(unsafe.Add(a, uint32(jg)+uint32(_consts[49]))) = fJ
	goto aC
d1:
	d2 = base.I32_trunc_sat_f64_s(fK)
	if d2 != 0 {
		goto hR
	}
	if ab != 4 {
		goto aD
	}
hR:
	r0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ab&-129 != 67 {
		goto hS
	}
	if uint32(d2) < uint32(r0) {
		goto aD
	}
hS:
	if d2 < 1 {
		goto hT
	}
	if !(uint32(d2) < uint32(r0)) {
	}
hT:
	wL = 0
	jh = *(*int32)(unsafe.Add(a, _consts[45]))
	ji = *(*int32)(unsafe.Add(a, _consts[46]))
	if ji != 16 {
		goto hU
	}
	ac = jh << 4
	wM = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47]))) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48]))) = ab
	K6 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49]))) = fK
	*(*int32)(unsafe.Add(a, _consts[45])) = (jh + 1) & 15
	Fn2553(m, K6, wN)
	a = m.M
	goto cj
aD:
	goto cj
hU:
	wO = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ji + 1
	jj = (jh + ji) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[47]))) = wO
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[48]))) = ab
	*(*float64)(unsafe.Add(a, uint32(jj)+uint32(_consts[49]))) = fK
	goto aD
d2:
	d3 = base.I32_trunc_sat_f64_s(fL)
	if d3 != 0 {
		goto hV
	}
	if ad != 4 {
		goto aE
	}
hV:
	r1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad&-129 != 67 {
		goto hW
	}
	if uint32(d3) < uint32(r1) {
		goto aE
	}
hW:
	if d3 < 1 {
		goto hX
	}
	if !(uint32(d3) < uint32(r1)) {
	}
hX:
	wR = 0
	jk = *(*int32)(unsafe.Add(a, _consts[45]))
	jl = *(*int32)(unsafe.Add(a, _consts[46]))
	if jl != 16 {
		goto hY
	}
	ae = jk << 4
	wS = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[47]))) = wS
	wT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48]))) = ad
	K7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[49]))) = fL
	*(*int32)(unsafe.Add(a, _consts[45])) = (jk + 1) & 15
	Fn2553(m, K7, wT)
	a = m.M
	goto ck
aE:
	goto ck
hY:
	wU = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jl + 1
	jm = (jk + jl) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[47]))) = wU
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[48]))) = ad
	*(*float64)(unsafe.Add(a, uint32(jm)+uint32(_consts[49]))) = fL
	goto aE
d3:
	d4 = base.I32_trunc_sat_f64_s(fM)
	if d4 != 0 {
		goto hZ
	}
	if af != 4 {
		goto aF
	}
hZ:
	r2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if af&-129 != 67 {
		goto h0
	}
	if uint32(d4) < uint32(r2) {
		goto aF
	}
h0:
	if d4 < 1 {
		goto h1
	}
	if !(uint32(d4) < uint32(r2)) {
	}
h1:
	wX = 0
	jn = *(*int32)(unsafe.Add(a, _consts[45]))
	jo = *(*int32)(unsafe.Add(a, _consts[46]))
	if jo != 16 {
		goto h2
	}
	ag = jn << 4
	wY = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47]))) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48]))) = af
	K8 = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[49]))) = fM
	*(*int32)(unsafe.Add(a, _consts[45])) = (jn + 1) & 15
	Fn2553(m, K8, wZ)
	a = m.M
	goto cl
aF:
	goto cl
h2:
	w0 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jo + 1
	jp = (jn + jo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[47]))) = w0
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[48]))) = af
	*(*float64)(unsafe.Add(a, uint32(jp)+uint32(_consts[49]))) = fM
	goto aF
d4:
	d5 = base.I32_trunc_sat_f64_s(fN)
	if d5 != 0 {
		goto h3
	}
	if ah != 4 {
		goto aG
	}
h3:
	r3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ah&-129 != 67 {
		goto h4
	}
	if uint32(d5) < uint32(r3) {
		goto aG
	}
h4:
	if d5 < 1 {
		goto h5
	}
	if !(uint32(d5) < uint32(r3)) {
	}
h5:
	w3 = 0
	jq = *(*int32)(unsafe.Add(a, _consts[45]))
	jr = *(*int32)(unsafe.Add(a, _consts[46]))
	if jr != 16 {
		goto h6
	}
	ai = jq << 4
	w4 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[47]))) = w4
	w5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[48]))) = ah
	K9 = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[49]))) = fN
	*(*int32)(unsafe.Add(a, _consts[45])) = (jq + 1) & 15
	Fn2553(m, K9, w5)
	a = m.M
	goto cm
aG:
	goto cm
h6:
	w6 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jr + 1
	js = (jq + jr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[47]))) = w6
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[48]))) = ah
	*(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[49]))) = fN
	goto aG
d5:
	d6 = base.I32_trunc_sat_f64_s(fO)
	if d6 != 0 {
		goto h7
	}
	if aj != 4 {
		goto aH
	}
h7:
	r4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if aj&-129 != 67 {
		goto h8
	}
	if uint32(d6) < uint32(r4) {
		goto aH
	}
h8:
	if d6 < 1 {
		goto h9
	}
	if !(uint32(d6) < uint32(r4)) {
	}
h9:
	w9 = 0
	jt = *(*int32)(unsafe.Add(a, _consts[45]))
	ju = *(*int32)(unsafe.Add(a, _consts[46]))
	if ju != 16 {
		goto ia
	}
	ak = jt << 4
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[47]))) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48]))) = aj
	La = *(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[49]))) = fO
	*(*int32)(unsafe.Add(a, _consts[45])) = (jt + 1) & 15
	Fn2553(m, La, xb)
	a = m.M
	goto cn
aH:
	goto cn
ia:
	xc = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ju + 1
	jv = (jt + ju) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[47]))) = xc
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[48]))) = aj
	*(*float64)(unsafe.Add(a, uint32(jv)+uint32(_consts[49]))) = fO
	goto aH
d6:
	d7 = base.I32_trunc_sat_f64_s(fP)
	if d7 != 0 {
		goto ib
	}
	if al != 4 {
		goto aI
	}
ib:
	r5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if al&-129 != 67 {
		goto ic
	}
	if uint32(d7) < uint32(r5) {
		goto aI
	}
ic:
	if d7 < 1 {
		goto id
	}
	if !(uint32(d7) < uint32(r5)) {
	}
id:
	xf = 0
	jw = *(*int32)(unsafe.Add(a, _consts[45]))
	jx = *(*int32)(unsafe.Add(a, _consts[46]))
	if jx != 16 {
		goto ie
	}
	am = jw << 4
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47]))) = xg
	xh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48]))) = al
	Lb = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[49]))) = fP
	*(*int32)(unsafe.Add(a, _consts[45])) = (jw + 1) & 15
	Fn2553(m, Lb, xh)
	a = m.M
	goto co
aI:
	goto co
ie:
	xi = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jx + 1
	jy = (jw + jx) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[47]))) = xi
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[48]))) = al
	*(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[49]))) = fP
	goto aI
d7:
	d8 = base.I32_trunc_sat_f64_s(fQ)
	if d8 != 0 {
		goto ig
	}
	if an != 4 {
		goto aJ
	}
ig:
	r6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if an&-129 != 67 {
		goto ih
	}
	if uint32(d8) < uint32(r6) {
		goto aJ
	}
ih:
	if d8 < 1 {
		goto ii
	}
	if !(uint32(d8) < uint32(r6)) {
	}
ii:
	xl = 0
	jz = *(*int32)(unsafe.Add(a, _consts[45]))
	jA = *(*int32)(unsafe.Add(a, _consts[46]))
	if jA != 16 {
		goto ij
	}
	ao = jz << 4
	xm = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[47]))) = xm
	xn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[48]))) = an
	Lc = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[49]))) = fQ
	*(*int32)(unsafe.Add(a, _consts[45])) = (jz + 1) & 15
	Fn2553(m, Lc, xn)
	a = m.M
	goto cp
aJ:
	goto cp
ij:
	xo = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jA + 1
	jB = (jz + jA) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[47]))) = xo
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[48]))) = an
	*(*float64)(unsafe.Add(a, uint32(jB)+uint32(_consts[49]))) = fQ
	goto aJ
d8:
	d9 = base.I32_trunc_sat_f64_s(fR)
	if d9 != 0 {
		goto ik
	}
	if ap != 4 {
		goto aK
	}
ik:
	r7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ap&-129 != 67 {
		goto il
	}
	if uint32(d9) < uint32(r7) {
		goto aK
	}
il:
	if d9 < 1 {
		goto im
	}
	if !(uint32(d9) < uint32(r7)) {
	}
im:
	xr = 0
	jC = *(*int32)(unsafe.Add(a, _consts[45]))
	jD = *(*int32)(unsafe.Add(a, _consts[46]))
	if jD != 16 {
		goto in
	}
	aq = jC << 4
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[47]))) = xs
	xt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48]))) = ap
	Ld = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[49]))) = fR
	*(*int32)(unsafe.Add(a, _consts[45])) = (jC + 1) & 15
	Fn2553(m, Ld, xt)
	a = m.M
	goto cq
aK:
	goto cq
in:
	xu = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jD + 1
	jE = (jC + jD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[47]))) = xu
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[48]))) = ap
	*(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[49]))) = fR
	goto aK
d9:
	ea = base.I32_trunc_sat_f64_s(fS)
	if ea != 0 {
		goto io
	}
	if ar != 4 {
		goto aL
	}
io:
	r8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ar&-129 != 67 {
		goto ip
	}
	if uint32(ea) < uint32(r8) {
		goto aL
	}
ip:
	if ea < 1 {
		goto iq
	}
	if !(uint32(ea) < uint32(r8)) {
	}
iq:
	xx = 0
	jF = *(*int32)(unsafe.Add(a, _consts[45]))
	jG = *(*int32)(unsafe.Add(a, _consts[46]))
	if jG != 16 {
		goto ir
	}
	as = jF << 4
	xy = 0
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47]))) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48]))) = ar
	Le = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[49]))) = fS
	*(*int32)(unsafe.Add(a, _consts[45])) = (jF + 1) & 15
	Fn2553(m, Le, xz)
	a = m.M
	goto cr
aL:
	goto cr
ir:
	xA = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jG + 1
	jH = (jF + jG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[47]))) = xA
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[48]))) = ar
	*(*float64)(unsafe.Add(a, uint32(jH)+uint32(_consts[49]))) = fS
	goto aL
ea:
	eb = base.I32_trunc_sat_f64_s(fT)
	if eb != 0 {
		goto is
	}
	if at != 4 {
		goto aM
	}
is:
	r9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if at&-129 != 67 {
		goto it
	}
	if uint32(eb) < uint32(r9) {
		goto aM
	}
it:
	if eb < 1 {
		goto iu
	}
	if !(uint32(eb) < uint32(r9)) {
	}
iu:
	xD = 0
	jI = *(*int32)(unsafe.Add(a, _consts[45]))
	jJ = *(*int32)(unsafe.Add(a, _consts[46]))
	if jJ != 16 {
		goto iv
	}
	au = jI << 4
	xE = 0
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[47]))) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[48]))) = at
	Lf = *(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[49]))) = fT
	*(*int32)(unsafe.Add(a, _consts[45])) = (jI + 1) & 15
	Fn2553(m, Lf, xF)
	a = m.M
	goto cs
aM:
	goto cs
iv:
	xG = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jJ + 1
	jK = (jI + jJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[47]))) = xG
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[48]))) = at
	*(*float64)(unsafe.Add(a, uint32(jK)+uint32(_consts[49]))) = fT
	goto aM
eb:
	ec = base.I32_trunc_sat_f64_s(fU)
	if ec != 0 {
		goto iw
	}
	if av != 4 {
		goto aN
	}
iw:
	sa = *(*int32)(unsafe.Add(a, _consts[14]))
	if av&-129 != 67 {
		goto ix
	}
	if uint32(ec) < uint32(sa) {
		goto aN
	}
ix:
	if ec < 1 {
		goto iy
	}
	if !(uint32(ec) < uint32(sa)) {
	}
iy:
	xJ = 0
	jL = *(*int32)(unsafe.Add(a, _consts[45]))
	jM = *(*int32)(unsafe.Add(a, _consts[46]))
	if jM != 16 {
		goto iz
	}
	aw = jL << 4
	xK = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[47]))) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48]))) = av
	Lg = *(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[49]))) = fU
	*(*int32)(unsafe.Add(a, _consts[45])) = (jL + 1) & 15
	Fn2553(m, Lg, xL)
	a = m.M
	goto ct
aN:
	goto ct
iz:
	xM = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jM + 1
	jN = (jL + jM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[47]))) = xM
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[48]))) = av
	*(*float64)(unsafe.Add(a, uint32(jN)+uint32(_consts[49]))) = fU
	goto aN
ec:
	ed = base.I32_trunc_sat_f64_s(fV)
	if ed != 0 {
		goto iA
	}
	if ax != 4 {
		goto aO
	}
iA:
	sb = *(*int32)(unsafe.Add(a, _consts[14]))
	if ax&-129 != 67 {
		goto iB
	}
	if uint32(ed) < uint32(sb) {
		goto aO
	}
iB:
	if ed < 1 {
		goto iC
	}
	if !(uint32(ed) < uint32(sb)) {
	}
iC:
	xP = 0
	jO = *(*int32)(unsafe.Add(a, _consts[45]))
	jP = *(*int32)(unsafe.Add(a, _consts[46]))
	if jP != 16 {
		goto iD
	}
	ay = jO << 4
	xQ = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[47]))) = xQ
	xR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48]))) = ax
	Lh = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[49]))) = fV
	*(*int32)(unsafe.Add(a, _consts[45])) = (jO + 1) & 15
	Fn2553(m, Lh, xR)
	a = m.M
	goto cu
aO:
	goto cu
iD:
	xS = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jP + 1
	jQ = (jO + jP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[47]))) = xS
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[48]))) = ax
	*(*float64)(unsafe.Add(a, uint32(jQ)+uint32(_consts[49]))) = fV
	goto aO
ed:
	ee = base.I32_trunc_sat_f64_s(fW)
	if ee != 0 {
		goto iE
	}
	if az != 4 {
		goto aP
	}
iE:
	sc = *(*int32)(unsafe.Add(a, _consts[14]))
	if az&-129 != 67 {
		goto iF
	}
	if uint32(ee) < uint32(sc) {
		goto aP
	}
iF:
	if ee < 1 {
		goto iG
	}
	if !(uint32(ee) < uint32(sc)) {
	}
iG:
	xV = 0
	jR = *(*int32)(unsafe.Add(a, _consts[45]))
	jS = *(*int32)(unsafe.Add(a, _consts[46]))
	if jS != 16 {
		goto iH
	}
	aA = jR << 4
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[47]))) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[48]))) = az
	Li = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[49]))) = fW
	*(*int32)(unsafe.Add(a, _consts[45])) = (jR + 1) & 15
	Fn2553(m, Li, xX)
	a = m.M
	goto cv
aP:
	goto cv
iH:
	xY = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jS + 1
	jT = (jR + jS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[47]))) = xY
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[48]))) = az
	*(*float64)(unsafe.Add(a, uint32(jT)+uint32(_consts[49]))) = fW
	goto aP
ee:
	ef = base.I32_trunc_sat_f64_s(fX)
	if ef != 0 {
		goto iI
	}
	if aB != 4 {
		goto aQ
	}
iI:
	sd = *(*int32)(unsafe.Add(a, _consts[14]))
	if aB&-129 != 67 {
		goto iJ
	}
	if uint32(ef) < uint32(sd) {
		goto aQ
	}
iJ:
	if ef < 1 {
		goto iK
	}
	if !(uint32(ef) < uint32(sd)) {
	}
iK:
	x1 = 0
	jU = *(*int32)(unsafe.Add(a, _consts[45]))
	jV = *(*int32)(unsafe.Add(a, _consts[46]))
	if jV != 16 {
		goto iL
	}
	aC = jU << 4
	x2 = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[47]))) = x2
	x3 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[48]))) = aB
	Lj = *(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[49]))) = fX
	*(*int32)(unsafe.Add(a, _consts[45])) = (jU + 1) & 15
	Fn2553(m, Lj, x3)
	a = m.M
	goto cw
aQ:
	goto cw
iL:
	x4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jV + 1
	jW = (jU + jV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[47]))) = x4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[48]))) = aB
	*(*float64)(unsafe.Add(a, uint32(jW)+uint32(_consts[49]))) = fX
	goto aQ
ef:
	eg = base.I32_trunc_sat_f64_s(fY)
	if eg != 0 {
		goto iM
	}
	if aD != 4 {
		goto aR
	}
iM:
	se = *(*int32)(unsafe.Add(a, _consts[14]))
	if aD&-129 != 67 {
		goto iN
	}
	if uint32(eg) < uint32(se) {
		goto aR
	}
iN:
	if eg < 1 {
		goto iO
	}
	if !(uint32(eg) < uint32(se)) {
	}
iO:
	x7 = 0
	jX = *(*int32)(unsafe.Add(a, _consts[45]))
	jY = *(*int32)(unsafe.Add(a, _consts[46]))
	if jY != 16 {
		goto iP
	}
	aE = jX << 4
	x8 = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[47]))) = x8
	x9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[48]))) = aD
	Lk = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[49]))) = fY
	*(*int32)(unsafe.Add(a, _consts[45])) = (jX + 1) & 15
	Fn2553(m, Lk, x9)
	a = m.M
	goto cx
aR:
	goto cx
iP:
	ya = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = jY + 1
	jZ = (jX + jY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[47]))) = ya
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[48]))) = aD
	*(*float64)(unsafe.Add(a, uint32(jZ)+uint32(_consts[49]))) = fY
	goto aR
eg:
	eh = base.I32_trunc_sat_f64_s(fZ)
	if eh != 0 {
		goto iQ
	}
	if aF != 4 {
		goto aS
	}
iQ:
	sf = *(*int32)(unsafe.Add(a, _consts[14]))
	if aF&-129 != 67 {
		goto iR
	}
	if uint32(eh) < uint32(sf) {
		goto aS
	}
iR:
	if eh < 1 {
		goto iS
	}
	if !(uint32(eh) < uint32(sf)) {
	}
iS:
	yd = 0
	j0 = *(*int32)(unsafe.Add(a, _consts[45]))
	j1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if j1 != 16 {
		goto iT
	}
	aG = j0 << 4
	ye = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[47]))) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[48]))) = aF
	Ll = *(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[49]))) = fZ
	*(*int32)(unsafe.Add(a, _consts[45])) = (j0 + 1) & 15
	Fn2553(m, Ll, yf)
	a = m.M
	goto cy
aS:
	goto cy
iT:
	yg = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = j1 + 1
	j2 = (j0 + j1) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[47]))) = yg
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[48]))) = aF
	*(*float64)(unsafe.Add(a, uint32(j2)+uint32(_consts[49]))) = fZ
	goto aS
eh:
	j4 = base.I32_trunc_sat_f64_s(f0)
	if j4 != 0 {
		goto iU
	}
iV:
	goto c
iU:
	yj = *(*int32)(unsafe.Add(a, _consts[14]))
	if j4 < 1 {
		goto iW
	}
	if !(uint32(j4) < uint32(yj)) {
	}
iW:
	yk = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[45]))
	j6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if j6 == 16 {
		aH = j5 << 4
		yl = 0
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[47]))) = yl
		ym = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[48]))) = j3
		Lm = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[49]))) = f0
		*(*int32)(unsafe.Add(a, _consts[45])) = (j5 + 1) & 15
		Fn2553(m, Lm, ym)
		a = m.M
		goto c
	}
	yn = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = j6 + 1
	j7 = (j5 + j6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[47]))) = yn
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[48]))) = j3
	*(*float64)(unsafe.Add(a, uint32(j7)+uint32(_consts[49]))) = f0
	goto iV
ei:
	ei = base.I32_trunc_sat_f64_s(f1)
	if ei != 0 {
		goto iX
	}
	if aI != 4 {
		goto aT
	}
iX:
	sh = *(*int32)(unsafe.Add(a, _consts[14]))
	if aI&-129 != 67 {
		goto iY
	}
	if uint32(ei) < uint32(sh) {
		goto aT
	}
iY:
	if ei < 1 {
		goto iZ
	}
	if !(uint32(ei) < uint32(sh)) {
	}
iZ:
	yq = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[45]))
	j9 = *(*int32)(unsafe.Add(a, _consts[46]))
	if j9 != 16 {
		goto i0
	}
	aJ = j8 << 4
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47]))) = yr
	ys = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48]))) = aI
	Ln = *(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49]))) = f1
	*(*int32)(unsafe.Add(a, _consts[45])) = (j8 + 1) & 15
	Fn2553(m, Ln, ys)
	a = m.M
	goto cz
aT:
	goto cz
i0:
	yt = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = j9 + 1
	ka = (j8 + j9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[47]))) = yt
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[48]))) = aI
	*(*float64)(unsafe.Add(a, uint32(ka)+uint32(_consts[49]))) = f1
	goto aT
ej:
	kc = base.I32_trunc_sat_f64_s(f2)
	if kc != 0 {
		goto i1
	}
i2:
	goto d
i1:
	yw = *(*int32)(unsafe.Add(a, _consts[14]))
	if kc < 1 {
		goto i3
	}
	if !(uint32(kc) < uint32(yw)) {
	}
i3:
	yx = 0
	kd = *(*int32)(unsafe.Add(a, _consts[45]))
	ke = *(*int32)(unsafe.Add(a, _consts[46]))
	if ke == 16 {
		aK = kd << 4
		yy = 0
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[47]))) = yy
		yz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48]))) = kb
		Lo = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[49]))) = f2
		*(*int32)(unsafe.Add(a, _consts[45])) = (kd + 1) & 15
		Fn2553(m, Lo, yz)
		a = m.M
		goto d
	}
	yA = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ke + 1
	kf = (kd + ke) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[47]))) = yA
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[48]))) = kb
	*(*float64)(unsafe.Add(a, uint32(kf)+uint32(_consts[49]))) = f2
	goto i2
ek:
	ej = base.I32_trunc_sat_f64_s(f3)
	if ej != 0 {
		goto i4
	}
	if aL != 4 {
		goto aU
	}
i4:
	sj = *(*int32)(unsafe.Add(a, _consts[14]))
	if aL&-129 != 67 {
		goto i5
	}
	if uint32(ej) < uint32(sj) {
		goto aU
	}
i5:
	if ej < 1 {
		goto i6
	}
	if !(uint32(ej) < uint32(sj)) {
	}
i6:
	yD = 0
	kg = *(*int32)(unsafe.Add(a, _consts[45]))
	kh = *(*int32)(unsafe.Add(a, _consts[46]))
	if kh != 16 {
		goto i7
	}
	aM = kg << 4
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[47]))) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48]))) = aL
	Lp = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[49]))) = f3
	*(*int32)(unsafe.Add(a, _consts[45])) = (kg + 1) & 15
	Fn2553(m, Lp, yF)
	a = m.M
	goto cA
aU:
	goto cA
i7:
	yG = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kh + 1
	ki = (kg + kh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[47]))) = yG
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[48]))) = aL
	*(*float64)(unsafe.Add(a, uint32(ki)+uint32(_consts[49]))) = f3
	goto aU
el:
	ek = base.I32_trunc_sat_f64_s(f4)
	if ek != 0 {
		goto i8
	}
	if aN != 4 {
		goto aV
	}
i8:
	sk = *(*int32)(unsafe.Add(a, _consts[14]))
	if aN&-129 != 67 {
		goto i9
	}
	if uint32(ek) < uint32(sk) {
		goto aV
	}
i9:
	if ek < 1 {
		goto ja
	}
	if !(uint32(ek) < uint32(sk)) {
	}
ja:
	yJ = 0
	kj = *(*int32)(unsafe.Add(a, _consts[45]))
	kk = *(*int32)(unsafe.Add(a, _consts[46]))
	if kk != 16 {
		goto jb
	}
	aO = kj << 4
	yK = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[47]))) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[48]))) = aN
	Lq = *(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[49]))) = f4
	*(*int32)(unsafe.Add(a, _consts[45])) = (kj + 1) & 15
	Fn2553(m, Lq, yL)
	a = m.M
	goto cB
aV:
	goto cB
jb:
	yM = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kk + 1
	kl = (kj + kk) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[47]))) = yM
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[48]))) = aN
	*(*float64)(unsafe.Add(a, uint32(kl)+uint32(_consts[49]))) = f4
	goto aV
em:
	el = base.I32_trunc_sat_f64_s(f5)
	if el != 0 {
		goto jc
	}
	if aP != 4 {
		goto aW
	}
jc:
	sl = *(*int32)(unsafe.Add(a, _consts[14]))
	if aP&-129 != 67 {
		goto jd
	}
	if uint32(el) < uint32(sl) {
		goto aW
	}
jd:
	if el < 1 {
		goto je
	}
	if !(uint32(el) < uint32(sl)) {
	}
je:
	yP = 0
	km = *(*int32)(unsafe.Add(a, _consts[45]))
	kn = *(*int32)(unsafe.Add(a, _consts[46]))
	if kn != 16 {
		goto jf
	}
	aQ = km << 4
	yQ = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[47]))) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48]))) = aP
	Lr = *(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[49]))) = f5
	*(*int32)(unsafe.Add(a, _consts[45])) = (km + 1) & 15
	Fn2553(m, Lr, yR)
	a = m.M
	goto cC
aW:
	goto cC
jf:
	yS = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kn + 1
	ko = (km + kn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[47]))) = yS
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[48]))) = aP
	*(*float64)(unsafe.Add(a, uint32(ko)+uint32(_consts[49]))) = f5
	goto aW
en:
	em = base.I32_trunc_sat_f64_s(f6)
	if em != 0 {
		goto jg
	}
	if aR != 4 {
		goto aX
	}
jg:
	sm = *(*int32)(unsafe.Add(a, _consts[14]))
	if aR&-129 != 67 {
		goto jh
	}
	if uint32(em) < uint32(sm) {
		goto aX
	}
jh:
	if em < 1 {
		goto ji
	}
	if !(uint32(em) < uint32(sm)) {
	}
ji:
	yV = 0
	kp = *(*int32)(unsafe.Add(a, _consts[45]))
	kq = *(*int32)(unsafe.Add(a, _consts[46]))
	if kq != 16 {
		goto jj
	}
	aS = kp << 4
	yW = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[47]))) = yW
	yX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48]))) = aR
	Ls = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[49]))) = f6
	*(*int32)(unsafe.Add(a, _consts[45])) = (kp + 1) & 15
	Fn2553(m, Ls, yX)
	a = m.M
	goto cD
aX:
	goto cD
jj:
	yY = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kq + 1
	kr = (kp + kq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[47]))) = yY
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[48]))) = aR
	*(*float64)(unsafe.Add(a, uint32(kr)+uint32(_consts[49]))) = f6
	goto aX
eo:
	en = base.I32_trunc_sat_f64_s(f7)
	if en != 0 {
		goto jk
	}
	if aT != 4 {
		goto aY
	}
jk:
	sn = *(*int32)(unsafe.Add(a, _consts[14]))
	if aT&-129 != 67 {
		goto jl
	}
	if uint32(en) < uint32(sn) {
		goto aY
	}
jl:
	if en < 1 {
		goto jm
	}
	if !(uint32(en) < uint32(sn)) {
	}
jm:
	y1 = 0
	ks = *(*int32)(unsafe.Add(a, _consts[45]))
	kt = *(*int32)(unsafe.Add(a, _consts[46]))
	if kt != 16 {
		goto jn
	}
	aU = ks << 4
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[47]))) = y2
	y3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48]))) = aT
	Lt = *(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[49]))) = f7
	*(*int32)(unsafe.Add(a, _consts[45])) = (ks + 1) & 15
	Fn2553(m, Lt, y3)
	a = m.M
	goto cE
aY:
	goto cE
jn:
	y4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kt + 1
	ku = (ks + kt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[47]))) = y4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[48]))) = aT
	*(*float64)(unsafe.Add(a, uint32(ku)+uint32(_consts[49]))) = f7
	goto aY
ep:
	eo = base.I32_trunc_sat_f64_s(f8)
	if eo != 0 {
		goto jo
	}
	if aV != 4 {
		goto aZ
	}
jo:
	so = *(*int32)(unsafe.Add(a, _consts[14]))
	if aV&-129 != 67 {
		goto jp
	}
	if uint32(eo) < uint32(so) {
		goto aZ
	}
jp:
	if eo < 1 {
		goto jq
	}
	if !(uint32(eo) < uint32(so)) {
	}
jq:
	y7 = 0
	kv = *(*int32)(unsafe.Add(a, _consts[45]))
	kw = *(*int32)(unsafe.Add(a, _consts[46]))
	if kw != 16 {
		goto jr
	}
	aW = kv << 4
	y8 = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[47]))) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[48]))) = aV
	Lu = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[49]))) = f8
	*(*int32)(unsafe.Add(a, _consts[45])) = (kv + 1) & 15
	Fn2553(m, Lu, y9)
	a = m.M
	goto cF
aZ:
	goto cF
jr:
	za = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kw + 1
	kx = (kv + kw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[47]))) = za
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[48]))) = aV
	*(*float64)(unsafe.Add(a, uint32(kx)+uint32(_consts[49]))) = f8
	goto aZ
eq:
	ep = base.I32_trunc_sat_f64_s(f9)
	if ep != 0 {
		goto js
	}
	if aX != 4 {
		goto a0
	}
js:
	sp = *(*int32)(unsafe.Add(a, _consts[14]))
	if aX&-129 != 67 {
		goto jt
	}
	if uint32(ep) < uint32(sp) {
		goto a0
	}
jt:
	if ep < 1 {
		goto ju
	}
	if !(uint32(ep) < uint32(sp)) {
	}
ju:
	zd = 0
	ky = *(*int32)(unsafe.Add(a, _consts[45]))
	kz = *(*int32)(unsafe.Add(a, _consts[46]))
	if kz != 16 {
		goto jv
	}
	aY = ky << 4
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[47]))) = ze
	zf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[48]))) = aX
	Lv = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[49]))) = f9
	*(*int32)(unsafe.Add(a, _consts[45])) = (ky + 1) & 15
	Fn2553(m, Lv, zf)
	a = m.M
	goto cG
a0:
	goto cG
jv:
	zg = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kz + 1
	kA = (ky + kz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[47]))) = zg
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[48]))) = aX
	*(*float64)(unsafe.Add(a, uint32(kA)+uint32(_consts[49]))) = f9
	goto a0
er:
	eq = base.I32_trunc_sat_f64_s(ga)
	if eq != 0 {
		goto jw
	}
	if aZ != 4 {
		goto a1
	}
jw:
	sq = *(*int32)(unsafe.Add(a, _consts[14]))
	if aZ&-129 != 67 {
		goto jx
	}
	if uint32(eq) < uint32(sq) {
		goto a1
	}
jx:
	if eq < 1 {
		goto jy
	}
	if !(uint32(eq) < uint32(sq)) {
	}
jy:
	zj = 0
	kB = *(*int32)(unsafe.Add(a, _consts[45]))
	kC = *(*int32)(unsafe.Add(a, _consts[46]))
	if kC != 16 {
		goto jz
	}
	a0 = kB << 4
	zk = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[47]))) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[48]))) = aZ
	Lw = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[49]))) = ga
	*(*int32)(unsafe.Add(a, _consts[45])) = (kB + 1) & 15
	Fn2553(m, Lw, zl)
	a = m.M
	goto cH
a1:
	goto cH
jz:
	zm = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kC + 1
	kD = (kB + kC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[47]))) = zm
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[48]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(kD)+uint32(_consts[49]))) = ga
	goto a1
es:
	kF = base.I32_trunc_sat_f64_s(gb)
	if kF != 0 {
		goto jA
	}
jB:
	goto e
jA:
	zp = *(*int32)(unsafe.Add(a, _consts[14]))
	if kF < 1 {
		goto jC
	}
	if !(uint32(kF) < uint32(zp)) {
	}
jC:
	zq = 0
	kG = *(*int32)(unsafe.Add(a, _consts[45]))
	kH = *(*int32)(unsafe.Add(a, _consts[46]))
	if kH == 16 {
		a1 = kG << 4
		zr = 0
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47]))) = zr
		zs = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[48]))) = kE
		Lx = *(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[49]))) = gb
		*(*int32)(unsafe.Add(a, _consts[45])) = (kG + 1) & 15
		Fn2553(m, Lx, zs)
		a = m.M
		goto e
	}
	zt = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kH + 1
	kI = (kG + kH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[47]))) = zt
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[48]))) = kE
	*(*float64)(unsafe.Add(a, uint32(kI)+uint32(_consts[49]))) = gb
	goto jB
et:
	er = base.I32_trunc_sat_f64_s(gc)
	if er != 0 {
		goto jD
	}
	if a2 != 4 {
		goto a2
	}
jD:
	ss = *(*int32)(unsafe.Add(a, _consts[14]))
	if a2&-129 != 67 {
		goto jE
	}
	if uint32(er) < uint32(ss) {
		goto a2
	}
jE:
	if er < 1 {
		goto jF
	}
	if !(uint32(er) < uint32(ss)) {
	}
jF:
	zw = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[45]))
	kK = *(*int32)(unsafe.Add(a, _consts[46]))
	if kK != 16 {
		goto jG
	}
	a3 = kJ << 4
	zx = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47]))) = zx
	zy = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48]))) = a2
	Ly = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[49]))) = gc
	*(*int32)(unsafe.Add(a, _consts[45])) = (kJ + 1) & 15
	Fn2553(m, Ly, zy)
	a = m.M
	goto cI
a2:
	goto cI
jG:
	zz = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kK + 1
	kL = (kJ + kK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[47]))) = zz
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[48]))) = a2
	*(*float64)(unsafe.Add(a, uint32(kL)+uint32(_consts[49]))) = gc
	goto a2
eu:
	es = base.I32_trunc_sat_f64_s(gd)
	if es != 0 {
		goto jH
	}
	if a4 != 4 {
		goto a3
	}
jH:
	st = *(*int32)(unsafe.Add(a, _consts[14]))
	if a4&-129 != 67 {
		goto jI
	}
	if uint32(es) < uint32(st) {
		goto a3
	}
jI:
	if es < 1 {
		goto jJ
	}
	if !(uint32(es) < uint32(st)) {
	}
jJ:
	zC = 0
	kM = *(*int32)(unsafe.Add(a, _consts[45]))
	kN = *(*int32)(unsafe.Add(a, _consts[46]))
	if kN != 16 {
		goto jK
	}
	a5 = kM << 4
	zD = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47]))) = zD
	zE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48]))) = a4
	Lz = *(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[49]))) = gd
	*(*int32)(unsafe.Add(a, _consts[45])) = (kM + 1) & 15
	Fn2553(m, Lz, zE)
	a = m.M
	goto cJ
a3:
	goto cJ
jK:
	zF = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kN + 1
	kO = (kM + kN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[47]))) = zF
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[48]))) = a4
	*(*float64)(unsafe.Add(a, uint32(kO)+uint32(_consts[49]))) = gd
	goto a3
ev:
	et = base.I32_trunc_sat_f64_s(ge)
	if et != 0 {
		goto jL
	}
	if a6 != 4 {
		goto a4
	}
jL:
	su = *(*int32)(unsafe.Add(a, _consts[14]))
	if a6&-129 != 67 {
		goto jM
	}
	if uint32(et) < uint32(su) {
		goto a4
	}
jM:
	if et < 1 {
		goto jN
	}
	if !(uint32(et) < uint32(su)) {
	}
jN:
	zI = 0
	kP = *(*int32)(unsafe.Add(a, _consts[45]))
	kQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if kQ != 16 {
		goto jO
	}
	a7 = kP << 4
	zJ = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47]))) = zJ
	zK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[48]))) = a6
	LA = *(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[49]))) = ge
	*(*int32)(unsafe.Add(a, _consts[45])) = (kP + 1) & 15
	Fn2553(m, LA, zK)
	a = m.M
	goto cK
a4:
	goto cK
jO:
	zL = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kQ + 1
	kR = (kP + kQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[47]))) = zL
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[48]))) = a6
	*(*float64)(unsafe.Add(a, uint32(kR)+uint32(_consts[49]))) = ge
	goto a4
ew:
	eu = base.I32_trunc_sat_f64_s(gf)
	if eu != 0 {
		goto jP
	}
	if a8 != 4 {
		goto a5
	}
jP:
	sv = *(*int32)(unsafe.Add(a, _consts[14]))
	if a8&-129 != 67 {
		goto jQ
	}
	if uint32(eu) < uint32(sv) {
		goto a5
	}
jQ:
	if eu < 1 {
		goto jR
	}
	if !(uint32(eu) < uint32(sv)) {
	}
jR:
	zO = 0
	kS = *(*int32)(unsafe.Add(a, _consts[45]))
	kT = *(*int32)(unsafe.Add(a, _consts[46]))
	if kT != 16 {
		goto jS
	}
	a9 = kS << 4
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47]))) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48]))) = a8
	LB = *(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[49]))) = gf
	*(*int32)(unsafe.Add(a, _consts[45])) = (kS + 1) & 15
	Fn2553(m, LB, zQ)
	a = m.M
	goto cL
a5:
	goto cL
jS:
	zR = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kT + 1
	kU = (kS + kT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[47]))) = zR
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[48]))) = a8
	*(*float64)(unsafe.Add(a, uint32(kU)+uint32(_consts[49]))) = gf
	goto a5
ex:
	ev = base.I32_trunc_sat_f64_s(gg)
	if ev != 0 {
		goto jT
	}
	if ba != 4 {
		goto a6
	}
jT:
	sw = *(*int32)(unsafe.Add(a, _consts[14]))
	if ba&-129 != 67 {
		goto jU
	}
	if uint32(ev) < uint32(sw) {
		goto a6
	}
jU:
	if ev < 1 {
		goto jV
	}
	if !(uint32(ev) < uint32(sw)) {
	}
jV:
	zU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[45]))
	kW = *(*int32)(unsafe.Add(a, _consts[46]))
	if kW != 16 {
		goto jW
	}
	bb = kV << 4
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[47]))) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[48]))) = ba
	LC = *(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[49]))) = gg
	*(*int32)(unsafe.Add(a, _consts[45])) = (kV + 1) & 15
	Fn2553(m, LC, zW)
	a = m.M
	goto cM
a6:
	goto cM
jW:
	zX = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kW + 1
	kX = (kV + kW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[47]))) = zX
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[48]))) = ba
	*(*float64)(unsafe.Add(a, uint32(kX)+uint32(_consts[49]))) = gg
	goto a6
ey:
	ew = base.I32_trunc_sat_f64_s(gh)
	if ew != 0 {
		goto jX
	}
	if bc != 4 {
		goto a7
	}
jX:
	sx = *(*int32)(unsafe.Add(a, _consts[14]))
	if bc&-129 != 67 {
		goto jY
	}
	if uint32(ew) < uint32(sx) {
		goto a7
	}
jY:
	if ew < 1 {
		goto jZ
	}
	if !(uint32(ew) < uint32(sx)) {
	}
jZ:
	z0 = 0
	kY = *(*int32)(unsafe.Add(a, _consts[45]))
	kZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if kZ != 16 {
		goto j0
	}
	bd = kY << 4
	z1 = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[47]))) = z1
	z2 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[48]))) = bc
	LD = *(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[49]))) = gh
	*(*int32)(unsafe.Add(a, _consts[45])) = (kY + 1) & 15
	Fn2553(m, LD, z2)
	a = m.M
	goto cN
a7:
	goto cN
j0:
	z3 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = kZ + 1
	k0 = (kY + kZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[47]))) = z3
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[48]))) = bc
	*(*float64)(unsafe.Add(a, uint32(k0)+uint32(_consts[49]))) = gh
	goto a7
ez:
	ex = base.I32_trunc_sat_f64_s(gi)
	if ex != 0 {
		goto j1
	}
	if be != 4 {
		goto a8
	}
j1:
	sy = *(*int32)(unsafe.Add(a, _consts[14]))
	if be&-129 != 67 {
		goto j2
	}
	if uint32(ex) < uint32(sy) {
		goto a8
	}
j2:
	if ex < 1 {
		goto j3
	}
	if !(uint32(ex) < uint32(sy)) {
	}
j3:
	z6 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[45]))
	k2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if k2 != 16 {
		goto j4
	}
	bf = k1 << 4
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[47]))) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48]))) = be
	LE = *(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[49]))) = gi
	*(*int32)(unsafe.Add(a, _consts[45])) = (k1 + 1) & 15
	Fn2553(m, LE, z8)
	a = m.M
	goto cO
a8:
	goto cO
j4:
	z9 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = k2 + 1
	k3 = (k1 + k2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[47]))) = z9
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[48]))) = be
	*(*float64)(unsafe.Add(a, uint32(k3)+uint32(_consts[49]))) = gi
	goto a8
eA:
	ey = base.I32_trunc_sat_f64_s(gj)
	if ey != 0 {
		goto j5
	}
	if bg != 4 {
		goto a9
	}
j5:
	sz = *(*int32)(unsafe.Add(a, _consts[14]))
	if bg&-129 != 67 {
		goto j6
	}
	if uint32(ey) < uint32(sz) {
		goto a9
	}
j6:
	if ey < 1 {
		goto j7
	}
	if !(uint32(ey) < uint32(sz)) {
	}
j7:
	Ac = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[45]))
	k5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if k5 != 16 {
		goto j8
	}
	bh = k4 << 4
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[47]))) = Ad
	Ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48]))) = bg
	LF = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[49]))) = gj
	*(*int32)(unsafe.Add(a, _consts[45])) = (k4 + 1) & 15
	Fn2553(m, LF, Ae)
	a = m.M
	goto cP
a9:
	goto cP
j8:
	Af = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = k5 + 1
	k6 = (k4 + k5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[47]))) = Af
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[48]))) = bg
	*(*float64)(unsafe.Add(a, uint32(k6)+uint32(_consts[49]))) = gj
	goto a9
eB:
	k8 = base.I32_trunc_sat_f64_s(gk)
	if k8 != 0 {
		goto j9
	}
ka:
	goto f
j9:
	Ai = *(*int32)(unsafe.Add(a, _consts[14]))
	if k8 < 1 {
		goto kb
	}
	if !(uint32(k8) < uint32(Ai)) {
	}
kb:
	Aj = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[45]))
	la = *(*int32)(unsafe.Add(a, _consts[46]))
	if la == 16 {
		bi = k9 << 4
		Ak = 0
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[47]))) = Ak
		Al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48]))) = k7
		LG = *(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[49]))) = gk
		*(*int32)(unsafe.Add(a, _consts[45])) = (k9 + 1) & 15
		Fn2553(m, LG, Al)
		a = m.M
		goto f
	}
	Am = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = la + 1
	lb = (k9 + la) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[47]))) = Am
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[48]))) = k7
	*(*float64)(unsafe.Add(a, uint32(lb)+uint32(_consts[49]))) = gk
	goto ka
eC:
	ez = base.I32_trunc_sat_f64_s(gl)
	if ez != 0 {
		goto kc
	}
	if bj != 4 {
		goto ba
	}
kc:
	sB = *(*int32)(unsafe.Add(a, _consts[14]))
	if bj&-129 != 67 {
		goto kd
	}
	if uint32(ez) < uint32(sB) {
		goto ba
	}
kd:
	if ez < 1 {
		goto ke
	}
	if !(uint32(ez) < uint32(sB)) {
	}
ke:
	Ap = 0
	lc = *(*int32)(unsafe.Add(a, _consts[45]))
	ld = *(*int32)(unsafe.Add(a, _consts[46]))
	if ld != 16 {
		goto kf
	}
	bk = lc << 4
	Aq = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[47]))) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48]))) = bj
	LH = *(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[49]))) = gl
	*(*int32)(unsafe.Add(a, _consts[45])) = (lc + 1) & 15
	Fn2553(m, LH, Ar)
	a = m.M
	goto cQ
ba:
	goto cQ
kf:
	As = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ld + 1
	le = (lc + ld) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[47]))) = As
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[48]))) = bj
	*(*float64)(unsafe.Add(a, uint32(le)+uint32(_consts[49]))) = gl
	goto ba
eD:
	eA = base.I32_trunc_sat_f64_s(gm)
	if eA != 0 {
		goto kg
	}
	if bl != 4 {
		goto bb
	}
kg:
	sC = *(*int32)(unsafe.Add(a, _consts[14]))
	if bl&-129 != 67 {
		goto kh
	}
	if uint32(eA) < uint32(sC) {
		goto bb
	}
kh:
	if eA < 1 {
		goto ki
	}
	if !(uint32(eA) < uint32(sC)) {
	}
ki:
	Av = 0
	lf = *(*int32)(unsafe.Add(a, _consts[45]))
	lg = *(*int32)(unsafe.Add(a, _consts[46]))
	if lg != 16 {
		goto kj
	}
	bm = lf << 4
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[47]))) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48]))) = bl
	LI = *(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[49]))) = gm
	*(*int32)(unsafe.Add(a, _consts[45])) = (lf + 1) & 15
	Fn2553(m, LI, Ax)
	a = m.M
	goto cR
bb:
	goto cR
kj:
	Ay = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lg + 1
	lh = (lf + lg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[47]))) = Ay
	*(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[48]))) = bl
	*(*float64)(unsafe.Add(a, uint32(lh)+uint32(_consts[49]))) = gm
	goto bb
eE:
	eB = base.I32_trunc_sat_f64_s(gn)
	if eB != 0 {
		goto kk
	}
	if bn != 4 {
		goto bc
	}
kk:
	sD = *(*int32)(unsafe.Add(a, _consts[14]))
	if bn&-129 != 67 {
		goto kl
	}
	if uint32(eB) < uint32(sD) {
		goto bc
	}
kl:
	if eB < 1 {
		goto km
	}
	if !(uint32(eB) < uint32(sD)) {
	}
km:
	AB = 0
	li = *(*int32)(unsafe.Add(a, _consts[45]))
	lj = *(*int32)(unsafe.Add(a, _consts[46]))
	if lj != 16 {
		goto kn
	}
	bo = li << 4
	AC = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[47]))) = AC
	AD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[48]))) = bn
	LJ = *(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[49]))) = gn
	*(*int32)(unsafe.Add(a, _consts[45])) = (li + 1) & 15
	Fn2553(m, LJ, AD)
	a = m.M
	goto cS
bc:
	goto cS
kn:
	AE = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lj + 1
	lk = (li + lj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[47]))) = AE
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[48]))) = bn
	*(*float64)(unsafe.Add(a, uint32(lk)+uint32(_consts[49]))) = gn
	goto bc
eF:
	eC = base.I32_trunc_sat_f64_s(gp)
	if eC != 0 {
		goto ko
	}
	if bp != 4 {
		goto bd
	}
ko:
	sE = *(*int32)(unsafe.Add(a, _consts[14]))
	if bp&-129 != 67 {
		goto kp
	}
	if uint32(eC) < uint32(sE) {
		goto bd
	}
kp:
	if eC < 1 {
		goto kq
	}
	if !(uint32(eC) < uint32(sE)) {
	}
kq:
	AH = 0
	ll = *(*int32)(unsafe.Add(a, _consts[45]))
	lm = *(*int32)(unsafe.Add(a, _consts[46]))
	if lm != 16 {
		goto kr
	}
	bq = ll << 4
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[47]))) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48]))) = bp
	LK = *(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[49]))) = gp
	*(*int32)(unsafe.Add(a, _consts[45])) = (ll + 1) & 15
	Fn2553(m, LK, AJ)
	a = m.M
	goto cT
bd:
	goto cT
kr:
	AK = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lm + 1
	ln = (ll + lm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[47]))) = AK
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[48]))) = bp
	*(*float64)(unsafe.Add(a, uint32(ln)+uint32(_consts[49]))) = gp
	goto bd
eG:
	eD = base.I32_trunc_sat_f64_s(gq)
	if eD != 0 {
		goto ks
	}
	if br != 4 {
		goto be
	}
ks:
	sF = *(*int32)(unsafe.Add(a, _consts[14]))
	if br&-129 != 67 {
		goto kt
	}
	if uint32(eD) < uint32(sF) {
		goto be
	}
kt:
	if eD < 1 {
		goto ku
	}
	if !(uint32(eD) < uint32(sF)) {
	}
ku:
	AN = 0
	lo = *(*int32)(unsafe.Add(a, _consts[45]))
	lp = *(*int32)(unsafe.Add(a, _consts[46]))
	if lp != 16 {
		goto kv
	}
	bs = lo << 4
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[47]))) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[48]))) = br
	LL = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[49]))) = gq
	*(*int32)(unsafe.Add(a, _consts[45])) = (lo + 1) & 15
	Fn2553(m, LL, AP)
	a = m.M
	goto cU
be:
	goto cU
kv:
	AQ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lp + 1
	lq = (lo + lp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[47]))) = AQ
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[48]))) = br
	*(*float64)(unsafe.Add(a, uint32(lq)+uint32(_consts[49]))) = gq
	goto be
eH:
	eE = base.I32_trunc_sat_f64_s(gr)
	if eE != 0 {
		goto kw
	}
	if bt != 4 {
		goto bf
	}
kw:
	sG = *(*int32)(unsafe.Add(a, _consts[14]))
	if bt&-129 != 67 {
		goto kx
	}
	if uint32(eE) < uint32(sG) {
		goto bf
	}
kx:
	if eE < 1 {
		goto ky
	}
	if !(uint32(eE) < uint32(sG)) {
	}
ky:
	AT = 0
	lr = *(*int32)(unsafe.Add(a, _consts[45]))
	ls = *(*int32)(unsafe.Add(a, _consts[46]))
	if ls != 16 {
		goto kz
	}
	bu = lr << 4
	AU = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[47]))) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[48]))) = bt
	LM = *(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[49]))) = gr
	*(*int32)(unsafe.Add(a, _consts[45])) = (lr + 1) & 15
	Fn2553(m, LM, AV)
	a = m.M
	goto cV
bf:
	goto cV
kz:
	AW = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ls + 1
	lt = (lr + ls) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[47]))) = AW
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[48]))) = bt
	*(*float64)(unsafe.Add(a, uint32(lt)+uint32(_consts[49]))) = gr
	goto bf
eI:
	eF = base.I32_trunc_sat_f64_s(gs)
	if eF != 0 {
		goto kA
	}
	if bv != 4 {
		goto bg
	}
kA:
	sH = *(*int32)(unsafe.Add(a, _consts[14]))
	if bv&-129 != 67 {
		goto kB
	}
	if uint32(eF) < uint32(sH) {
		goto bg
	}
kB:
	if eF < 1 {
		goto kC
	}
	if !(uint32(eF) < uint32(sH)) {
	}
kC:
	AZ = 0
	lu = *(*int32)(unsafe.Add(a, _consts[45]))
	lv = *(*int32)(unsafe.Add(a, _consts[46]))
	if lv != 16 {
		goto kD
	}
	bw = lu << 4
	A0 = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[47]))) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[48]))) = bv
	LN = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[49]))) = gs
	*(*int32)(unsafe.Add(a, _consts[45])) = (lu + 1) & 15
	Fn2553(m, LN, A1)
	a = m.M
	goto cW
bg:
	goto cW
kD:
	A2 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lv + 1
	lw = (lu + lv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[47]))) = A2
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[48]))) = bv
	*(*float64)(unsafe.Add(a, uint32(lw)+uint32(_consts[49]))) = gs
	goto bg
eJ:
	eG = base.I32_trunc_sat_f64_s(gt)
	if eG != 0 {
		goto kE
	}
	if bx != 4 {
		goto bh
	}
kE:
	sI = *(*int32)(unsafe.Add(a, _consts[14]))
	if bx&-129 != 67 {
		goto kF
	}
	if uint32(eG) < uint32(sI) {
		goto bh
	}
kF:
	if eG < 1 {
		goto kG
	}
	if !(uint32(eG) < uint32(sI)) {
	}
kG:
	A5 = 0
	lx = *(*int32)(unsafe.Add(a, _consts[45]))
	ly = *(*int32)(unsafe.Add(a, _consts[46]))
	if ly != 16 {
		goto kH
	}
	by = lx << 4
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47]))) = A6
	A7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[48]))) = bx
	LO = *(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[49]))) = gt
	*(*int32)(unsafe.Add(a, _consts[45])) = (lx + 1) & 15
	Fn2553(m, LO, A7)
	a = m.M
	goto cX
bh:
	goto cX
kH:
	A8 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ly + 1
	lz = (lx + ly) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[47]))) = A8
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[48]))) = bx
	*(*float64)(unsafe.Add(a, uint32(lz)+uint32(_consts[49]))) = gt
	goto bh
eK:
	eH = base.I32_trunc_sat_f64_s(gu)
	if eH != 0 {
		goto kI
	}
	if bz != 4 {
		goto bi
	}
kI:
	sJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if bz&-129 != 67 {
		goto kJ
	}
	if uint32(eH) < uint32(sJ) {
		goto bi
	}
kJ:
	if eH < 1 {
		goto kK
	}
	if !(uint32(eH) < uint32(sJ)) {
	}
kK:
	Bb = 0
	lA = *(*int32)(unsafe.Add(a, _consts[45]))
	lB = *(*int32)(unsafe.Add(a, _consts[46]))
	if lB != 16 {
		goto kL
	}
	bA = lA << 4
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47]))) = Bc
	Bd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[48]))) = bz
	LP = *(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[49]))) = gu
	*(*int32)(unsafe.Add(a, _consts[45])) = (lA + 1) & 15
	Fn2553(m, LP, Bd)
	a = m.M
	goto cY
bi:
	goto cY
kL:
	Be = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lB + 1
	lC = (lA + lB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[47]))) = Be
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[48]))) = bz
	*(*float64)(unsafe.Add(a, uint32(lC)+uint32(_consts[49]))) = gu
	goto bi
eL:
	eI = base.I32_trunc_sat_f64_s(gv)
	if eI != 0 {
		goto kM
	}
	if bB != 4 {
		goto bj
	}
kM:
	sK = *(*int32)(unsafe.Add(a, _consts[14]))
	if bB&-129 != 67 {
		goto kN
	}
	if uint32(eI) < uint32(sK) {
		goto bj
	}
kN:
	if eI < 1 {
		goto kO
	}
	if !(uint32(eI) < uint32(sK)) {
	}
kO:
	Bh = 0
	lD = *(*int32)(unsafe.Add(a, _consts[45]))
	lE = *(*int32)(unsafe.Add(a, _consts[46]))
	if lE != 16 {
		goto kP
	}
	bC = lD << 4
	Bi = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[47]))) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[48]))) = bB
	LQ = *(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[49]))) = gv
	*(*int32)(unsafe.Add(a, _consts[45])) = (lD + 1) & 15
	Fn2553(m, LQ, Bj)
	a = m.M
	goto cZ
bj:
	goto cZ
kP:
	Bk = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lE + 1
	lF = (lD + lE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[47]))) = Bk
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[48]))) = bB
	*(*float64)(unsafe.Add(a, uint32(lF)+uint32(_consts[49]))) = gv
	goto bj
eM:
	eJ = base.I32_trunc_sat_f64_s(gw)
	if eJ != 0 {
		goto kQ
	}
	if bD != 4 {
		goto bk
	}
kQ:
	sL = *(*int32)(unsafe.Add(a, _consts[14]))
	if bD&-129 != 67 {
		goto kR
	}
	if uint32(eJ) < uint32(sL) {
		goto bk
	}
kR:
	if eJ < 1 {
		goto kS
	}
	if !(uint32(eJ) < uint32(sL)) {
	}
kS:
	Bn = 0
	lG = *(*int32)(unsafe.Add(a, _consts[45]))
	lH = *(*int32)(unsafe.Add(a, _consts[46]))
	if lH != 16 {
		goto kT
	}
	bE = lG << 4
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[47]))) = Bo
	Bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[48]))) = bD
	LR = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[49]))) = gw
	*(*int32)(unsafe.Add(a, _consts[45])) = (lG + 1) & 15
	Fn2553(m, LR, Bp)
	a = m.M
	goto c0
bk:
	goto c0
kT:
	Bq = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lH + 1
	lI = (lG + lH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[47]))) = Bq
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[48]))) = bD
	*(*float64)(unsafe.Add(a, uint32(lI)+uint32(_consts[49]))) = gw
	goto bk
eN:
	eK = base.I32_trunc_sat_f64_s(gx)
	if eK != 0 {
		goto kU
	}
	if bF != 4 {
		goto bl
	}
kU:
	sM = *(*int32)(unsafe.Add(a, _consts[14]))
	if bF&-129 != 67 {
		goto kV
	}
	if uint32(eK) < uint32(sM) {
		goto bl
	}
kV:
	if eK < 1 {
		goto kW
	}
	if !(uint32(eK) < uint32(sM)) {
	}
kW:
	Bt = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[45]))
	lK = *(*int32)(unsafe.Add(a, _consts[46]))
	if lK != 16 {
		goto kX
	}
	bG = lJ << 4
	Bu = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[47]))) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[48]))) = bF
	LS = *(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[49]))) = gx
	*(*int32)(unsafe.Add(a, _consts[45])) = (lJ + 1) & 15
	Fn2553(m, LS, Bv)
	a = m.M
	goto c1
bl:
	goto c1
kX:
	Bw = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lK + 1
	lL = (lJ + lK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[47]))) = Bw
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[48]))) = bF
	*(*float64)(unsafe.Add(a, uint32(lL)+uint32(_consts[49]))) = gx
	goto bl
eO:
	eL = base.I32_trunc_sat_f64_s(gy)
	if eL != 0 {
		goto kY
	}
	if bH != 4 {
		goto bm
	}
kY:
	sN = *(*int32)(unsafe.Add(a, _consts[14]))
	if bH&-129 != 67 {
		goto kZ
	}
	if uint32(eL) < uint32(sN) {
		goto bm
	}
kZ:
	if eL < 1 {
		goto k0
	}
	if !(uint32(eL) < uint32(sN)) {
	}
k0:
	Bz = 0
	lM = *(*int32)(unsafe.Add(a, _consts[45]))
	lN = *(*int32)(unsafe.Add(a, _consts[46]))
	if lN != 16 {
		goto k1
	}
	bI = lM << 4
	BA = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[47]))) = BA
	BB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[48]))) = bH
	LT = *(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[49]))) = gy
	*(*int32)(unsafe.Add(a, _consts[45])) = (lM + 1) & 15
	Fn2553(m, LT, BB)
	a = m.M
	goto c2
bm:
	goto c2
k1:
	BC = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lN + 1
	lO = (lM + lN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[47]))) = BC
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[48]))) = bH
	*(*float64)(unsafe.Add(a, uint32(lO)+uint32(_consts[49]))) = gy
	goto bm
eP:
	eM = base.I32_trunc_sat_f64_s(gz)
	if eM != 0 {
		goto k2
	}
	if bJ != 4 {
		goto bn
	}
k2:
	sO = *(*int32)(unsafe.Add(a, _consts[14]))
	if bJ&-129 != 67 {
		goto k3
	}
	if uint32(eM) < uint32(sO) {
		goto bn
	}
k3:
	if eM < 1 {
		goto k4
	}
	if !(uint32(eM) < uint32(sO)) {
	}
k4:
	BF = 0
	lP = *(*int32)(unsafe.Add(a, _consts[45]))
	lQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if lQ != 16 {
		goto k5
	}
	bK = lP << 4
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47]))) = BG
	BH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48]))) = bJ
	LU = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[49]))) = gz
	*(*int32)(unsafe.Add(a, _consts[45])) = (lP + 1) & 15
	Fn2553(m, LU, BH)
	a = m.M
	goto c3
bn:
	goto c3
k5:
	BI = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lQ + 1
	lR = (lP + lQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[47]))) = BI
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[48]))) = bJ
	*(*float64)(unsafe.Add(a, uint32(lR)+uint32(_consts[49]))) = gz
	goto bn
eQ:
	eN = base.I32_trunc_sat_f64_s(gA)
	if eN != 0 {
		goto k6
	}
	if bL != 4 {
		goto bo
	}
k6:
	sP = *(*int32)(unsafe.Add(a, _consts[14]))
	if bL&-129 != 67 {
		goto k7
	}
	if uint32(eN) < uint32(sP) {
		goto bo
	}
k7:
	if eN < 1 {
		goto k8
	}
	if !(uint32(eN) < uint32(sP)) {
	}
k8:
	BL = 0
	lS = *(*int32)(unsafe.Add(a, _consts[45]))
	lT = *(*int32)(unsafe.Add(a, _consts[46]))
	if lT != 16 {
		goto k9
	}
	bM = lS << 4
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[47]))) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[48]))) = bL
	LV = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[49]))) = gA
	*(*int32)(unsafe.Add(a, _consts[45])) = (lS + 1) & 15
	Fn2553(m, LV, BN)
	a = m.M
	goto c4
bo:
	goto c4
k9:
	BO = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lT + 1
	lU = (lS + lT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[47]))) = BO
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[48]))) = bL
	*(*float64)(unsafe.Add(a, uint32(lU)+uint32(_consts[49]))) = gA
	goto bo
eR:
	eO = base.I32_trunc_sat_f64_s(gB)
	if eO != 0 {
		goto la
	}
	if bN != 4 {
		goto bp
	}
la:
	sQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if bN&-129 != 67 {
		goto lb
	}
	if uint32(eO) < uint32(sQ) {
		goto bp
	}
lb:
	if eO < 1 {
		goto lc
	}
	if !(uint32(eO) < uint32(sQ)) {
	}
lc:
	BR = 0
	lV = *(*int32)(unsafe.Add(a, _consts[45]))
	lW = *(*int32)(unsafe.Add(a, _consts[46]))
	if lW != 16 {
		goto ld
	}
	bO = lV << 4
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[47]))) = BS
	BT = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[48]))) = bN
	LW = *(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[49]))) = gB
	*(*int32)(unsafe.Add(a, _consts[45])) = (lV + 1) & 15
	Fn2553(m, LW, BT)
	a = m.M
	goto c5
bp:
	goto c5
ld:
	BU = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lW + 1
	lX = (lV + lW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[47]))) = BU
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[48]))) = bN
	*(*float64)(unsafe.Add(a, uint32(lX)+uint32(_consts[49]))) = gB
	goto bp
eS:
	eP = base.I32_trunc_sat_f64_s(gC)
	if eP != 0 {
		goto le
	}
	if bP != 4 {
		goto bq
	}
le:
	sR = *(*int32)(unsafe.Add(a, _consts[14]))
	if bP&-129 != 67 {
		goto lf
	}
	if uint32(eP) < uint32(sR) {
		goto bq
	}
lf:
	if eP < 1 {
		goto lg
	}
	if !(uint32(eP) < uint32(sR)) {
	}
lg:
	BX = 0
	lY = *(*int32)(unsafe.Add(a, _consts[45]))
	lZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if lZ != 16 {
		goto lh
	}
	bQ = lY << 4
	BY = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[47]))) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[48]))) = bP
	LX = *(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49]))) = gC
	*(*int32)(unsafe.Add(a, _consts[45])) = (lY + 1) & 15
	Fn2553(m, LX, BZ)
	a = m.M
	goto c6
bq:
	goto c6
lh:
	B0 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = lZ + 1
	l0 = (lY + lZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = B0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = bP
	*(*float64)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = gC
	goto bq
eT:
	eQ = base.I32_trunc_sat_f64_s(gD)
	if eQ != 0 {
		goto li
	}
	if bR != 4 {
		goto br
	}
li:
	sS = *(*int32)(unsafe.Add(a, _consts[14]))
	if bR&-129 != 67 {
		goto lj
	}
	if uint32(eQ) < uint32(sS) {
		goto br
	}
lj:
	if eQ < 1 {
		goto lk
	}
	if !(uint32(eQ) < uint32(sS)) {
	}
lk:
	B3 = 0
	l1 = *(*int32)(unsafe.Add(a, _consts[45]))
	l2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if l2 != 16 {
		goto ll
	}
	bS = l1 << 4
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[47]))) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[48]))) = bR
	LY = *(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[49]))) = gD
	*(*int32)(unsafe.Add(a, _consts[45])) = (l1 + 1) & 15
	Fn2553(m, LY, B5)
	a = m.M
	goto c7
br:
	goto c7
ll:
	B6 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = l2 + 1
	l3 = (l1 + l2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[47]))) = B6
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[48]))) = bR
	*(*float64)(unsafe.Add(a, uint32(l3)+uint32(_consts[49]))) = gD
	goto br
eU:
	eR = base.I32_trunc_sat_f64_s(gE)
	if eR != 0 {
		goto lm
	}
	if bT != 4 {
		goto bs
	}
lm:
	sT = *(*int32)(unsafe.Add(a, _consts[14]))
	if bT&-129 != 67 {
		goto ln
	}
	if uint32(eR) < uint32(sT) {
		goto bs
	}
ln:
	if eR < 1 {
		goto lo
	}
	if !(uint32(eR) < uint32(sT)) {
	}
lo:
	B9 = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[45]))
	l5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if l5 != 16 {
		goto lp
	}
	bU = l4 << 4
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47]))) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[48]))) = bT
	LZ = *(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[49]))) = gE
	*(*int32)(unsafe.Add(a, _consts[45])) = (l4 + 1) & 15
	Fn2553(m, LZ, Cb)
	a = m.M
	goto c8
bs:
	goto c8
lp:
	Cc = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = l5 + 1
	l6 = (l4 + l5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[47]))) = Cc
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[48]))) = bT
	*(*float64)(unsafe.Add(a, uint32(l6)+uint32(_consts[49]))) = gE
	goto bs
eV:
	eS = base.I32_trunc_sat_f64_s(gF)
	if eS != 0 {
		goto lq
	}
	if bV != 4 {
		goto bt
	}
lq:
	sU = *(*int32)(unsafe.Add(a, _consts[14]))
	if bV&-129 != 67 {
		goto lr
	}
	if uint32(eS) < uint32(sU) {
		goto bt
	}
lr:
	if eS < 1 {
		goto ls
	}
	if !(uint32(eS) < uint32(sU)) {
	}
ls:
	Cf = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[45]))
	l8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if l8 != 16 {
		goto lt
	}
	bW = l7 << 4
	Cg = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[47]))) = Cg
	Ch = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[48]))) = bV
	L0 = *(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[49]))) = gF
	*(*int32)(unsafe.Add(a, _consts[45])) = (l7 + 1) & 15
	Fn2553(m, L0, Ch)
	a = m.M
	goto c9
bt:
	goto c9
lt:
	Ci = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = l8 + 1
	l9 = (l7 + l8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[47]))) = Ci
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[48]))) = bV
	*(*float64)(unsafe.Add(a, uint32(l9)+uint32(_consts[49]))) = gF
	goto bt
eW:
	eT = base.I32_trunc_sat_f64_s(gG)
	if eT != 0 {
		goto lu
	}
	if bX != 4 {
		goto bu
	}
lu:
	sV = *(*int32)(unsafe.Add(a, _consts[14]))
	if bX&-129 != 67 {
		goto lv
	}
	if uint32(eT) < uint32(sV) {
		goto bu
	}
lv:
	if eT < 1 {
		goto lw
	}
	if !(uint32(eT) < uint32(sV)) {
	}
lw:
	Cl = 0
	ma = *(*int32)(unsafe.Add(a, _consts[45]))
	mb = *(*int32)(unsafe.Add(a, _consts[46]))
	if mb != 16 {
		goto lx
	}
	bY = ma << 4
	Cm = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[47]))) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[48]))) = bX
	L3 = *(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[49]))) = gG
	*(*int32)(unsafe.Add(a, _consts[45])) = (ma + 1) & 15
	Fn2553(m, L3, Cn)
	a = m.M
	goto da
bu:
	goto da
lx:
	Co = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mb + 1
	mc = (ma + mb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[47]))) = Co
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[48]))) = bX
	*(*float64)(unsafe.Add(a, uint32(mc)+uint32(_consts[49]))) = gG
	goto bu
eX:
	eU = base.I32_trunc_sat_f64_s(gH)
	if eU != 0 {
		goto ly
	}
	if bZ != 4 {
		goto bv
	}
ly:
	sW = *(*int32)(unsafe.Add(a, _consts[14]))
	if bZ&-129 != 67 {
		goto lz
	}
	if uint32(eU) < uint32(sW) {
		goto bv
	}
lz:
	if eU < 1 {
		goto lA
	}
	if !(uint32(eU) < uint32(sW)) {
	}
lA:
	Cr = 0
	md = *(*int32)(unsafe.Add(a, _consts[45]))
	me = *(*int32)(unsafe.Add(a, _consts[46]))
	if me != 16 {
		goto lB
	}
	b0 = md << 4
	Cs = 0
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[47]))) = Cs
	Ct = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[48]))) = bZ
	L6 = *(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[49]))) = gH
	*(*int32)(unsafe.Add(a, _consts[45])) = (md + 1) & 15
	Fn2553(m, L6, Ct)
	a = m.M
	goto db
bv:
	goto db
lB:
	Cu = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = me + 1
	mf = (md + me) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[47]))) = Cu
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[48]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(mf)+uint32(_consts[49]))) = gH
	goto bv
eY:
	eV = base.I32_trunc_sat_f64_s(gI)
	if eV != 0 {
		goto lC
	}
	if b1 != 4 {
		goto bw
	}
lC:
	sX = *(*int32)(unsafe.Add(a, _consts[14]))
	if b1&-129 != 67 {
		goto lD
	}
	if uint32(eV) < uint32(sX) {
		goto bw
	}
lD:
	if eV < 1 {
		goto lE
	}
	if !(uint32(eV) < uint32(sX)) {
	}
lE:
	Cx = 0
	mg = *(*int32)(unsafe.Add(a, _consts[45]))
	mh = *(*int32)(unsafe.Add(a, _consts[46]))
	if mh != 16 {
		goto lF
	}
	b2 = mg << 4
	Cy = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[47]))) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[48]))) = b1
	L7 = *(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[49]))) = gI
	*(*int32)(unsafe.Add(a, _consts[45])) = (mg + 1) & 15
	Fn2553(m, L7, Cz)
	a = m.M
	goto dc
bw:
	goto dc
lF:
	CA = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mh + 1
	mi = (mg + mh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[47]))) = CA
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[48]))) = b1
	*(*float64)(unsafe.Add(a, uint32(mi)+uint32(_consts[49]))) = gI
	goto bw
eZ:
	mk = base.I32_trunc_sat_f64_s(gJ)
	if mk != 0 {
		goto lG
	}
lH:
	goto g
lG:
	CD = *(*int32)(unsafe.Add(a, _consts[14]))
	if mk < 1 {
		goto lI
	}
	if !(uint32(mk) < uint32(CD)) {
	}
lI:
	CE = 0
	ml = *(*int32)(unsafe.Add(a, _consts[45]))
	mm = *(*int32)(unsafe.Add(a, _consts[46]))
	if mm == 16 {
		b3 = ml << 4
		CF = 0
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[47]))) = CF
		CG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[48]))) = mj
		L9 = *(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[49]))) = gJ
		*(*int32)(unsafe.Add(a, _consts[45])) = (ml + 1) & 15
		Fn2553(m, L9, CG)
		a = m.M
		goto g
	}
	CH = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mm + 1
	mn = (ml + mm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[47]))) = CH
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[48]))) = mj
	*(*float64)(unsafe.Add(a, uint32(mn)+uint32(_consts[49]))) = gJ
	goto lH
e0:
	mp = base.I32_trunc_sat_f64_s(gK)
	if mp != 0 {
		goto lJ
	}
lK:
	goto h
lJ:
	CK = *(*int32)(unsafe.Add(a, _consts[14]))
	if mp < 1 {
		goto lL
	}
	if !(uint32(mp) < uint32(CK)) {
	}
lL:
	CL = 0
	mq = *(*int32)(unsafe.Add(a, _consts[45]))
	mr = *(*int32)(unsafe.Add(a, _consts[46]))
	if mr == 16 {
		b4 = mq << 4
		CM = 0
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[47]))) = CM
		CN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[48]))) = mo
		Ma = *(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[49]))) = gK
		*(*int32)(unsafe.Add(a, _consts[45])) = (mq + 1) & 15
		Fn2553(m, Ma, CN)
		a = m.M
		goto h
	}
	CO = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mr + 1
	ms = (mq + mr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[47]))) = CO
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[48]))) = mo
	*(*float64)(unsafe.Add(a, uint32(ms)+uint32(_consts[49]))) = gK
	goto lK
e1:
	mu = base.I32_trunc_sat_f64_s(gL)
	if mu != 0 {
		goto lM
	}
lN:
	goto i
lM:
	CR = *(*int32)(unsafe.Add(a, _consts[14]))
	if mu < 1 {
		goto lO
	}
	if !(uint32(mu) < uint32(CR)) {
	}
lO:
	CS = 0
	mv = *(*int32)(unsafe.Add(a, _consts[45]))
	mw = *(*int32)(unsafe.Add(a, _consts[46]))
	if mw == 16 {
		b5 = mv << 4
		CT = 0
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47]))) = CT
		CU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48]))) = mt
		Mb = *(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[49]))) = gL
		*(*int32)(unsafe.Add(a, _consts[45])) = (mv + 1) & 15
		Fn2553(m, Mb, CU)
		a = m.M
		goto i
	}
	CV = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mw + 1
	mx = (mv + mw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[47]))) = CV
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[48]))) = mt
	*(*float64)(unsafe.Add(a, uint32(mx)+uint32(_consts[49]))) = gL
	goto lN
e2:
	eW = base.I32_trunc_sat_f64_s(gM)
	if eW != 0 {
		goto lP
	}
	if b6 != 4 {
		goto bx
	}
lP:
	s1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b6&-129 != 67 {
		goto lQ
	}
	if uint32(eW) < uint32(s1) {
		goto bx
	}
lQ:
	if eW < 1 {
		goto lR
	}
	if !(uint32(eW) < uint32(s1)) {
	}
lR:
	CY = 0
	my = *(*int32)(unsafe.Add(a, _consts[45]))
	mz = *(*int32)(unsafe.Add(a, _consts[46]))
	if mz != 16 {
		goto lS
	}
	b7 = my << 4
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[47]))) = CZ
	C0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[48]))) = b6
	Mc = *(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[49]))) = gM
	*(*int32)(unsafe.Add(a, _consts[45])) = (my + 1) & 15
	Fn2553(m, Mc, C0)
	a = m.M
	goto dd
bx:
	goto dd
lS:
	C1 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mz + 1
	mA = (my + mz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[47]))) = C1
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[48]))) = b6
	*(*float64)(unsafe.Add(a, uint32(mA)+uint32(_consts[49]))) = gM
	goto bx
e3:
	eX = base.I32_trunc_sat_f64_s(gN)
	if eX != 0 {
		goto lT
	}
	if b8 != 4 {
		goto by
	}
lT:
	s2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b8&-129 != 67 {
		goto lU
	}
	if uint32(eX) < uint32(s2) {
		goto by
	}
lU:
	if eX < 1 {
		goto lV
	}
	if !(uint32(eX) < uint32(s2)) {
	}
lV:
	C4 = 0
	mB = *(*int32)(unsafe.Add(a, _consts[45]))
	mC = *(*int32)(unsafe.Add(a, _consts[46]))
	if mC != 16 {
		goto lW
	}
	b9 = mB << 4
	C5 = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[47]))) = C5
	C6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[48]))) = b8
	Md = *(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[49]))) = gN
	*(*int32)(unsafe.Add(a, _consts[45])) = (mB + 1) & 15
	Fn2553(m, Md, C6)
	a = m.M
	goto de
by:
	goto de
lW:
	C7 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mC + 1
	mD = (mB + mC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[47]))) = C7
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[48]))) = b8
	*(*float64)(unsafe.Add(a, uint32(mD)+uint32(_consts[49]))) = gN
	goto by
e4:
	eY = base.I32_trunc_sat_f64_s(gO)
	if eY != 0 {
		goto lX
	}
	if ca != 4 {
		goto bz
	}
lX:
	s3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ca&-129 != 67 {
		goto lY
	}
	if uint32(eY) < uint32(s3) {
		goto bz
	}
lY:
	if eY < 1 {
		goto lZ
	}
	if !(uint32(eY) < uint32(s3)) {
	}
lZ:
	Da = 0
	mE = *(*int32)(unsafe.Add(a, _consts[45]))
	mF = *(*int32)(unsafe.Add(a, _consts[46]))
	if mF != 16 {
		goto l0
	}
	cb = mE << 4
	Db = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[47]))) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[48]))) = ca
	Me = *(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[49]))) = gO
	*(*int32)(unsafe.Add(a, _consts[45])) = (mE + 1) & 15
	Fn2553(m, Me, Dc)
	a = m.M
	goto df
bz:
	goto df
l0:
	Dd = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mF + 1
	mG = (mE + mF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[47]))) = Dd
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[48]))) = ca
	*(*float64)(unsafe.Add(a, uint32(mG)+uint32(_consts[49]))) = gO
	goto bz
e5:
	eZ = base.I32_trunc_sat_f64_s(gP)
	if eZ != 0 {
		goto l1
	}
	if cc != 4 {
		goto bA
	}
l1:
	s4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if cc&-129 != 67 {
		goto l2
	}
	if uint32(eZ) < uint32(s4) {
		goto bA
	}
l2:
	if eZ < 1 {
		goto l3
	}
	if !(uint32(eZ) < uint32(s4)) {
	}
l3:
	Dg = 0
	mH = *(*int32)(unsafe.Add(a, _consts[45]))
	mI = *(*int32)(unsafe.Add(a, _consts[46]))
	if mI != 16 {
		goto l4
	}
	cd = mH << 4
	Dh = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[47]))) = Dh
	Di = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[48]))) = cc
	Mf = *(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[49]))) = gP
	*(*int32)(unsafe.Add(a, _consts[45])) = (mH + 1) & 15
	Fn2553(m, Mf, Di)
	a = m.M
	goto dg
bA:
	goto dg
l4:
	Dj = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mI + 1
	mJ = (mH + mI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[47]))) = Dj
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[48]))) = cc
	*(*float64)(unsafe.Add(a, uint32(mJ)+uint32(_consts[49]))) = gP
	goto bA
e6:
	e0 = base.I32_trunc_sat_f64_s(gQ)
	if e0 != 0 {
		goto l5
	}
	if ce != 4 {
		goto bB
	}
l5:
	s5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ce&-129 != 67 {
		goto l6
	}
	if uint32(e0) < uint32(s5) {
		goto bB
	}
l6:
	if e0 < 1 {
		goto l7
	}
	if !(uint32(e0) < uint32(s5)) {
	}
l7:
	Dm = 0
	mK = *(*int32)(unsafe.Add(a, _consts[45]))
	mL = *(*int32)(unsafe.Add(a, _consts[46]))
	if mL != 16 {
		goto l8
	}
	cf = mK << 4
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47]))) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[48]))) = ce
	Mg = *(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[49]))) = gQ
	*(*int32)(unsafe.Add(a, _consts[45])) = (mK + 1) & 15
	Fn2553(m, Mg, Do)
	a = m.M
	goto dh
bB:
	goto dh
l8:
	Dp = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mL + 1
	mM = (mK + mL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[47]))) = Dp
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[48]))) = ce
	*(*float64)(unsafe.Add(a, uint32(mM)+uint32(_consts[49]))) = gQ
	goto bB
e7:
	mO = base.I32_trunc_sat_f64_s(gR)
	if mO != 0 {
		goto l9
	}
ma:
	goto j
l9:
	Ds = *(*int32)(unsafe.Add(a, _consts[14]))
	if mO < 1 {
		goto mb
	}
	if !(uint32(mO) < uint32(Ds)) {
	}
mb:
	Dt = 0
	mP = *(*int32)(unsafe.Add(a, _consts[45]))
	mQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if mQ == 16 {
		cg = mP << 4
		Du = 0
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[47]))) = Du
		Dv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48]))) = mN
		Mh = *(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[49]))) = gR
		*(*int32)(unsafe.Add(a, _consts[45])) = (mP + 1) & 15
		Fn2553(m, Mh, Dv)
		a = m.M
		goto j
	}
	Dw = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mQ + 1
	mR = (mP + mQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[47]))) = Dw
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[48]))) = mN
	*(*float64)(unsafe.Add(a, uint32(mR)+uint32(_consts[49]))) = gR
	goto ma
e8:
	e1 = base.I32_trunc_sat_f64_s(gS)
	if e1 != 0 {
		goto mc
	}
	if ch != 4 {
		goto bC
	}
mc:
	s7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ch&-129 != 67 {
		goto md
	}
	if uint32(e1) < uint32(s7) {
		goto bC
	}
md:
	if e1 < 1 {
		goto me
	}
	if !(uint32(e1) < uint32(s7)) {
	}
me:
	Dz = 0
	mS = *(*int32)(unsafe.Add(a, _consts[45]))
	mT = *(*int32)(unsafe.Add(a, _consts[46]))
	if mT != 16 {
		goto mf
	}
	ci = mS << 4
	DA = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[47]))) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[48]))) = ch
	Mi = *(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[49]))) = gS
	*(*int32)(unsafe.Add(a, _consts[45])) = (mS + 1) & 15
	Fn2553(m, Mi, DB)
	a = m.M
	goto di
bC:
	goto di
mf:
	DC = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mT + 1
	mU = (mS + mT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[47]))) = DC
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[48]))) = ch
	*(*float64)(unsafe.Add(a, uint32(mU)+uint32(_consts[49]))) = gS
	goto bC
e9:
	e2 = base.I32_trunc_sat_f64_s(gT)
	if e2 != 0 {
		goto mg
	}
	if cj != 4 {
		goto bD
	}
mg:
	s8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if cj&-129 != 67 {
		goto mh
	}
	if uint32(e2) < uint32(s8) {
		goto bD
	}
mh:
	if e2 < 1 {
		goto mi
	}
	if !(uint32(e2) < uint32(s8)) {
	}
mi:
	DF = 0
	mV = *(*int32)(unsafe.Add(a, _consts[45]))
	mW = *(*int32)(unsafe.Add(a, _consts[46]))
	if mW != 16 {
		goto mj
	}
	ck = mV << 4
	DG = 0
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[47]))) = DG
	DH = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[48]))) = cj
	Mj = *(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[49]))) = gT
	*(*int32)(unsafe.Add(a, _consts[45])) = (mV + 1) & 15
	Fn2553(m, Mj, DH)
	a = m.M
	goto dj
bD:
	goto dj
mj:
	DI = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mW + 1
	mX = (mV + mW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[47]))) = DI
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[48]))) = cj
	*(*float64)(unsafe.Add(a, uint32(mX)+uint32(_consts[49]))) = gT
	goto bD
fa:
	e3 = base.I32_trunc_sat_f64_s(gU)
	if e3 != 0 {
		goto mk
	}
	if cl != 4 {
		goto bE
	}
mk:
	s9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if cl&-129 != 67 {
		goto ml
	}
	if uint32(e3) < uint32(s9) {
		goto bE
	}
ml:
	if e3 < 1 {
		goto mm
	}
	if !(uint32(e3) < uint32(s9)) {
	}
mm:
	DL = 0
	mY = *(*int32)(unsafe.Add(a, _consts[45]))
	mZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if mZ != 16 {
		goto mn
	}
	cm = mY << 4
	DM = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[47]))) = DM
	DN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[48]))) = cl
	Mk = *(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[49]))) = gU
	*(*int32)(unsafe.Add(a, _consts[45])) = (mY + 1) & 15
	Fn2553(m, Mk, DN)
	a = m.M
	goto dk
bE:
	goto dk
mn:
	DO = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = mZ + 1
	m0 = (mY + mZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[47]))) = DO
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[48]))) = cl
	*(*float64)(unsafe.Add(a, uint32(m0)+uint32(_consts[49]))) = gU
	goto bE
fb:
	e4 = base.I32_trunc_sat_f64_s(gV)
	if e4 != 0 {
		goto mo
	}
	if cn != 4 {
		goto bF
	}
mo:
	ta = *(*int32)(unsafe.Add(a, _consts[14]))
	if cn&-129 != 67 {
		goto mp
	}
	if uint32(e4) < uint32(ta) {
		goto bF
	}
mp:
	if e4 < 1 {
		goto mq
	}
	if !(uint32(e4) < uint32(ta)) {
	}
mq:
	DR = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[45]))
	m2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if m2 != 16 {
		goto mr
	}
	co = m1 << 4
	DS = 0
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[47]))) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[48]))) = cn
	Ml = *(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[49]))) = gV
	*(*int32)(unsafe.Add(a, _consts[45])) = (m1 + 1) & 15
	Fn2553(m, Ml, DT)
	a = m.M
	goto dl
bF:
	goto dl
mr:
	DU = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = m2 + 1
	m3 = (m1 + m2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[47]))) = DU
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[48]))) = cn
	*(*float64)(unsafe.Add(a, uint32(m3)+uint32(_consts[49]))) = gV
	goto bF
fc:
	e5 = base.I32_trunc_sat_f64_s(gW)
	if e5 != 0 {
		goto ms
	}
	if cp != 4 {
		goto bG
	}
ms:
	tb = *(*int32)(unsafe.Add(a, _consts[14]))
	if cp&-129 != 67 {
		goto mt
	}
	if uint32(e5) < uint32(tb) {
		goto bG
	}
mt:
	if e5 < 1 {
		goto mu
	}
	if !(uint32(e5) < uint32(tb)) {
	}
mu:
	DX = 0
	m4 = *(*int32)(unsafe.Add(a, _consts[45]))
	m5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if m5 != 16 {
		goto mv
	}
	cq = m4 << 4
	DY = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[47]))) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[48]))) = cp
	Mm = *(*float64)(unsafe.Add(a, uint32(cq)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cq)+uint32(_consts[49]))) = gW
	*(*int32)(unsafe.Add(a, _consts[45])) = (m4 + 1) & 15
	Fn2553(m, Mm, DZ)
	a = m.M
	goto dm
bG:
	goto dm
mv:
	D0 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = m5 + 1
	m6 = (m4 + m5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[47]))) = D0
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[48]))) = cp
	*(*float64)(unsafe.Add(a, uint32(m6)+uint32(_consts[49]))) = gW
	goto bG
fd:
	e6 = base.I32_trunc_sat_f64_s(gX)
	if e6 != 0 {
		goto mw
	}
	if cr != 4 {
		goto bH
	}
mw:
	tc = *(*int32)(unsafe.Add(a, _consts[14]))
	if cr&-129 != 67 {
		goto mx
	}
	if uint32(e6) < uint32(tc) {
		goto bH
	}
mx:
	if e6 < 1 {
		goto my
	}
	if !(uint32(e6) < uint32(tc)) {
	}
my:
	D3 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[45]))
	m8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if m8 != 16 {
		goto mz
	}
	cs = m7 << 4
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[47]))) = D4
	D5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[48]))) = cr
	Mn = *(*float64)(unsafe.Add(a, uint32(cs)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cs)+uint32(_consts[49]))) = gX
	*(*int32)(unsafe.Add(a, _consts[45])) = (m7 + 1) & 15
	Fn2553(m, Mn, D5)
	a = m.M
	goto dn
bH:
	goto dn
mz:
	D6 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = m8 + 1
	m9 = (m7 + m8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[47]))) = D6
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[48]))) = cr
	*(*float64)(unsafe.Add(a, uint32(m9)+uint32(_consts[49]))) = gX
	goto bH
fe:
	e7 = base.I32_trunc_sat_f64_s(gY)
	if e7 != 0 {
		goto mA
	}
	if ct != 4 {
		goto bI
	}
mA:
	td = *(*int32)(unsafe.Add(a, _consts[14]))
	if ct&-129 != 67 {
		goto mB
	}
	if uint32(e7) < uint32(td) {
		goto bI
	}
mB:
	if e7 < 1 {
		goto mC
	}
	if !(uint32(e7) < uint32(td)) {
	}
mC:
	D9 = 0
	na = *(*int32)(unsafe.Add(a, _consts[45]))
	nb = *(*int32)(unsafe.Add(a, _consts[46]))
	if nb != 16 {
		goto mD
	}
	cu = na << 4
	Ea = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[47]))) = Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48]))) = ct
	Mo = *(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[49]))) = gY
	*(*int32)(unsafe.Add(a, _consts[45])) = (na + 1) & 15
	Fn2553(m, Mo, Eb)
	a = m.M
	goto do
bI:
	goto do
mD:
	Ec = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nb + 1
	nc = (na + nb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[47]))) = Ec
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[48]))) = ct
	*(*float64)(unsafe.Add(a, uint32(nc)+uint32(_consts[49]))) = gY
	goto bI
ff:
	e8 = base.I32_trunc_sat_f64_s(gZ)
	if e8 != 0 {
		goto mE
	}
	if cv != 4 {
		goto bJ
	}
mE:
	te = *(*int32)(unsafe.Add(a, _consts[14]))
	if cv&-129 != 67 {
		goto mF
	}
	if uint32(e8) < uint32(te) {
		goto bJ
	}
mF:
	if e8 < 1 {
		goto mG
	}
	if !(uint32(e8) < uint32(te)) {
	}
mG:
	Ef = 0
	nd = *(*int32)(unsafe.Add(a, _consts[45]))
	ne = *(*int32)(unsafe.Add(a, _consts[46]))
	if ne != 16 {
		goto mH
	}
	cw = nd << 4
	Eg = 0
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[47]))) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[48]))) = cv
	Mp = *(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[49]))) = gZ
	*(*int32)(unsafe.Add(a, _consts[45])) = (nd + 1) & 15
	Fn2553(m, Mp, Eh)
	a = m.M
	goto dp
bJ:
	goto dp
mH:
	Ei = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ne + 1
	nf = (nd + ne) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[47]))) = Ei
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[48]))) = cv
	*(*float64)(unsafe.Add(a, uint32(nf)+uint32(_consts[49]))) = gZ
	goto bJ
fg:
	nh = base.I32_trunc_sat_f64_s(g0)
	if nh != 0 {
		goto mI
	}
mJ:
	goto k
mI:
	El = *(*int32)(unsafe.Add(a, _consts[14]))
	if nh < 1 {
		goto mK
	}
	if !(uint32(nh) < uint32(El)) {
	}
mK:
	Em = 0
	ni = *(*int32)(unsafe.Add(a, _consts[45]))
	nj = *(*int32)(unsafe.Add(a, _consts[46]))
	if nj == 16 {
		cx = ni << 4
		En = 0
		*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[47]))) = En
		Eo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48]))) = ng
		Mq = *(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[49]))) = g0
		*(*int32)(unsafe.Add(a, _consts[45])) = (ni + 1) & 15
		Fn2553(m, Mq, Eo)
		a = m.M
		goto k
	}
	Ep = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nj + 1
	nk = (ni + nj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[47]))) = Ep
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[48]))) = ng
	*(*float64)(unsafe.Add(a, uint32(nk)+uint32(_consts[49]))) = g0
	goto mJ
fh:
	nm = base.I32_trunc_sat_f64_s(g1)
	if nm != 0 {
		goto mL
	}
mM:
	goto l
mL:
	Es = *(*int32)(unsafe.Add(a, _consts[14]))
	if nm < 1 {
		goto mN
	}
	if !(uint32(nm) < uint32(Es)) {
	}
mN:
	Et = 0
	nn = *(*int32)(unsafe.Add(a, _consts[45]))
	no = *(*int32)(unsafe.Add(a, _consts[46]))
	if no == 16 {
		cy = nn << 4
		Eu = 0
		*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47]))) = Eu
		Ev = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48]))) = nl
		Mr = *(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[49]))) = g1
		*(*int32)(unsafe.Add(a, _consts[45])) = (nn + 1) & 15
		Fn2553(m, Mr, Ev)
		a = m.M
		goto l
	}
	Ew = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = no + 1
	np = (nn + no) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[47]))) = Ew
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[48]))) = nl
	*(*float64)(unsafe.Add(a, uint32(np)+uint32(_consts[49]))) = g1
	goto mM
fi:
	nr = base.I32_trunc_sat_f64_s(g2)
	if nr != 0 {
		goto mO
	}
mP:
	goto m
mO:
	Ez = *(*int32)(unsafe.Add(a, _consts[14]))
	if nr < 1 {
		goto mQ
	}
	if !(uint32(nr) < uint32(Ez)) {
	}
mQ:
	EA = 0
	ns = *(*int32)(unsafe.Add(a, _consts[45]))
	nt = *(*int32)(unsafe.Add(a, _consts[46]))
	if nt == 16 {
		cz = ns << 4
		EB = 0
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[47]))) = EB
		EC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[48]))) = nq
		Ms = *(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[49]))) = g2
		*(*int32)(unsafe.Add(a, _consts[45])) = (ns + 1) & 15
		Fn2553(m, Ms, EC)
		a = m.M
		goto m
	}
	ED = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nt + 1
	nu = (ns + nt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[47]))) = ED
	*(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[48]))) = nq
	*(*float64)(unsafe.Add(a, uint32(nu)+uint32(_consts[49]))) = g2
	goto mP
fj:
	nw = base.I32_trunc_sat_f64_s(g3)
	if nw != 0 {
		goto mR
	}
mS:
	goto n
mR:
	EG = *(*int32)(unsafe.Add(a, _consts[14]))
	if nw < 1 {
		goto mT
	}
	if !(uint32(nw) < uint32(EG)) {
	}
mT:
	EH = 0
	nx = *(*int32)(unsafe.Add(a, _consts[45]))
	ny = *(*int32)(unsafe.Add(a, _consts[46]))
	if ny == 16 {
		cA = nx << 4
		EI = 0
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[47]))) = EI
		EJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[48]))) = nv
		Mt = *(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[49]))) = g3
		*(*int32)(unsafe.Add(a, _consts[45])) = (nx + 1) & 15
		Fn2553(m, Mt, EJ)
		a = m.M
		goto n
	}
	EK = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ny + 1
	nz = (nx + ny) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[47]))) = EK
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[48]))) = nv
	*(*float64)(unsafe.Add(a, uint32(nz)+uint32(_consts[49]))) = g3
	goto mS
fk:
	nB = base.I32_trunc_sat_f64_s(g4)
	if nB != 0 {
		goto mU
	}
mV:
	goto o
mU:
	EN = *(*int32)(unsafe.Add(a, _consts[14]))
	if nB < 1 {
		goto mW
	}
	if !(uint32(nB) < uint32(EN)) {
	}
mW:
	EO = 0
	nC = *(*int32)(unsafe.Add(a, _consts[45]))
	nD = *(*int32)(unsafe.Add(a, _consts[46]))
	if nD == 16 {
		cB = nC << 4
		EP = 0
		*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[47]))) = EP
		EQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[48]))) = nA
		Mu = *(*float64)(unsafe.Add(a, uint32(cB)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cB)+uint32(_consts[49]))) = g4
		*(*int32)(unsafe.Add(a, _consts[45])) = (nC + 1) & 15
		Fn2553(m, Mu, EQ)
		a = m.M
		goto o
	}
	ER = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nD + 1
	nE = (nC + nD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[47]))) = ER
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[48]))) = nA
	*(*float64)(unsafe.Add(a, uint32(nE)+uint32(_consts[49]))) = g4
	goto mV
fl:
	e9 = base.I32_trunc_sat_f64_s(g5)
	if e9 != 0 {
		goto mX
	}
	if cC != 4 {
		goto bK
	}
mX:
	tk = *(*int32)(unsafe.Add(a, _consts[14]))
	if cC&-129 != 67 {
		goto mY
	}
	if uint32(e9) < uint32(tk) {
		goto bK
	}
mY:
	if e9 < 1 {
		goto mZ
	}
	if !(uint32(e9) < uint32(tk)) {
	}
mZ:
	EU = 0
	nF = *(*int32)(unsafe.Add(a, _consts[45]))
	nG = *(*int32)(unsafe.Add(a, _consts[46]))
	if nG != 16 {
		goto m0
	}
	cD = nF << 4
	EV = 0
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[47]))) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[48]))) = cC
	Mv = *(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[49]))) = g5
	*(*int32)(unsafe.Add(a, _consts[45])) = (nF + 1) & 15
	Fn2553(m, Mv, EW)
	a = m.M
	goto dq
bK:
	goto dq
m0:
	EX = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nG + 1
	nH = (nF + nG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[47]))) = EX
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[48]))) = cC
	*(*float64)(unsafe.Add(a, uint32(nH)+uint32(_consts[49]))) = g5
	goto bK
fm:
	nJ = base.I32_trunc_sat_f64_s(g6)
	if nJ != 0 {
		goto m1
	}
m2:
	goto p
m1:
	E0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if nJ < 1 {
		goto m3
	}
	if !(uint32(nJ) < uint32(E0)) {
	}
m3:
	E1 = 0
	nK = *(*int32)(unsafe.Add(a, _consts[45]))
	nL = *(*int32)(unsafe.Add(a, _consts[46]))
	if nL == 16 {
		cE = nK << 4
		E2 = 0
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47]))) = E2
		E3 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48]))) = nI
		Mw = *(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[49]))) = g6
		*(*int32)(unsafe.Add(a, _consts[45])) = (nK + 1) & 15
		Fn2553(m, Mw, E3)
		a = m.M
		goto p
	}
	E4 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nL + 1
	nM = (nK + nL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[47]))) = E4
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[48]))) = nI
	*(*float64)(unsafe.Add(a, uint32(nM)+uint32(_consts[49]))) = g6
	goto m2
fn:
	nO = base.I32_trunc_sat_f64_s(g7)
	if nO != 0 {
		goto m4
	}
m5:
	goto q
m4:
	E7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if nO < 1 {
		goto m6
	}
	if !(uint32(nO) < uint32(E7)) {
	}
m6:
	E8 = 0
	nP = *(*int32)(unsafe.Add(a, _consts[45]))
	nQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if nQ == 16 {
		cF = nP << 4
		E9 = 0
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[47]))) = E9
		Fa = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[48]))) = nN
		Mx = *(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[49]))) = g7
		*(*int32)(unsafe.Add(a, _consts[45])) = (nP + 1) & 15
		Fn2553(m, Mx, Fa)
		a = m.M
		goto q
	}
	Fb = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nQ + 1
	nR = (nP + nQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[47]))) = Fb
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[48]))) = nN
	*(*float64)(unsafe.Add(a, uint32(nR)+uint32(_consts[49]))) = g7
	goto m5
fo:
	nT = base.I32_trunc_sat_f64_s(g8)
	if nT != 0 {
		goto m7
	}
m8:
	goto r
m7:
	Fe = *(*int32)(unsafe.Add(a, _consts[14]))
	if nT < 1 {
		goto m9
	}
	if !(uint32(nT) < uint32(Fe)) {
	}
m9:
	Ff = 0
	nU = *(*int32)(unsafe.Add(a, _consts[45]))
	nV = *(*int32)(unsafe.Add(a, _consts[46]))
	if nV == 16 {
		cG = nU << 4
		Fg = 0
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[47]))) = Fg
		Fh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[48]))) = nS
		My = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[49]))) = g8
		*(*int32)(unsafe.Add(a, _consts[45])) = (nU + 1) & 15
		Fn2553(m, My, Fh)
		a = m.M
		goto r
	}
	Fi = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = nV + 1
	nW = (nU + nV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[47]))) = Fi
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[48]))) = nS
	*(*float64)(unsafe.Add(a, uint32(nW)+uint32(_consts[49]))) = g8
	goto m8
fp:
	nY = base.I32_trunc_sat_f64_s(g9)
	if nY != 0 {
		goto na
	}
nb:
	goto s
na:
	Fl = *(*int32)(unsafe.Add(a, _consts[14]))
	if nY < 1 {
		goto nc
	}
	if !(uint32(nY) < uint32(Fl)) {
	}
nc:
	Fm = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[45]))
	n0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if n0 == 16 {
		cH = nZ << 4
		Fn = 0
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[47]))) = Fn
		Fo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[48]))) = nX
		Mz = *(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[49]))) = g9
		*(*int32)(unsafe.Add(a, _consts[45])) = (nZ + 1) & 15
		Fn2553(m, Mz, Fo)
		a = m.M
		goto s
	}
	Fp = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = n0 + 1
	n1 = (nZ + n0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[47]))) = Fp
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[48]))) = nX
	*(*float64)(unsafe.Add(a, uint32(n1)+uint32(_consts[49]))) = g9
	goto nb
fq:
	n3 = base.I32_trunc_sat_f64_s(ha)
	if n3 != 0 {
		goto nd
	}
ne:
	goto t
nd:
	Fs = *(*int32)(unsafe.Add(a, _consts[14]))
	if n3 < 1 {
		goto nf
	}
	if !(uint32(n3) < uint32(Fs)) {
	}
nf:
	Ft = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[45]))
	n5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if n5 == 16 {
		cI = n4 << 4
		Fu = 0
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[47]))) = Fu
		Fv = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48]))) = n2
		MA = *(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[49]))) = ha
		*(*int32)(unsafe.Add(a, _consts[45])) = (n4 + 1) & 15
		Fn2553(m, MA, Fv)
		a = m.M
		goto t
	}
	Fw = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = n5 + 1
	n6 = (n4 + n5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[47]))) = Fw
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[48]))) = n2
	*(*float64)(unsafe.Add(a, uint32(n6)+uint32(_consts[49]))) = ha
	goto ne
fr:
	n8 = base.I32_trunc_sat_f64_s(hb)
	if n8 != 0 {
		goto ng
	}
nh:
	goto u
ng:
	Fz = *(*int32)(unsafe.Add(a, _consts[14]))
	if n8 < 1 {
		goto ni
	}
	if !(uint32(n8) < uint32(Fz)) {
	}
ni:
	FA = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[45]))
	oa = *(*int32)(unsafe.Add(a, _consts[46]))
	if oa == 16 {
		cJ = n9 << 4
		FB = 0
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[47]))) = FB
		FC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[48]))) = n7
		MB = *(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[49]))) = hb
		*(*int32)(unsafe.Add(a, _consts[45])) = (n9 + 1) & 15
		Fn2553(m, MB, FC)
		a = m.M
		goto u
	}
	FD = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oa + 1
	ob = (n9 + oa) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[47]))) = FD
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[48]))) = n7
	*(*float64)(unsafe.Add(a, uint32(ob)+uint32(_consts[49]))) = hb
	goto nh
fs:
	od = base.I32_trunc_sat_f64_s(hc)
	if od != 0 {
		goto nj
	}
nk:
	goto v
nj:
	FG = *(*int32)(unsafe.Add(a, _consts[14]))
	if od < 1 {
		goto nl
	}
	if !(uint32(od) < uint32(FG)) {
	}
nl:
	FH = 0
	oe = *(*int32)(unsafe.Add(a, _consts[45]))
	of = *(*int32)(unsafe.Add(a, _consts[46]))
	if of == 16 {
		cK = oe << 4
		FI = 0
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[47]))) = FI
		FJ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48]))) = oc
		MC = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[49]))) = hc
		*(*int32)(unsafe.Add(a, _consts[45])) = (oe + 1) & 15
		Fn2553(m, MC, FJ)
		a = m.M
		goto v
	}
	FK = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = of + 1
	og = (oe + of) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[47]))) = FK
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[48]))) = oc
	*(*float64)(unsafe.Add(a, uint32(og)+uint32(_consts[49]))) = hc
	goto nk
ft:
	oi = base.I32_trunc_sat_f64_s(hd)
	if oi != 0 {
		goto nm
	}
nn:
	goto w
nm:
	FN = *(*int32)(unsafe.Add(a, _consts[14]))
	if oi < 1 {
		goto no
	}
	if !(uint32(oi) < uint32(FN)) {
	}
no:
	FO = 0
	oj = *(*int32)(unsafe.Add(a, _consts[45]))
	ok = *(*int32)(unsafe.Add(a, _consts[46]))
	if ok == 16 {
		cL = oj << 4
		FP = 0
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[47]))) = FP
		FQ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48]))) = oh
		MD = *(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[49]))) = hd
		*(*int32)(unsafe.Add(a, _consts[45])) = (oj + 1) & 15
		Fn2553(m, MD, FQ)
		a = m.M
		goto w
	}
	FR = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ok + 1
	ol = (oj + ok) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[47]))) = FR
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[48]))) = oh
	*(*float64)(unsafe.Add(a, uint32(ol)+uint32(_consts[49]))) = hd
	goto nn
fu:
	on = base.I32_trunc_sat_f64_s(he)
	if on != 0 {
		goto np
	}
nq:
	goto x
np:
	FU = *(*int32)(unsafe.Add(a, _consts[14]))
	if on < 1 {
		goto nr
	}
	if !(uint32(on) < uint32(FU)) {
	}
nr:
	FV = 0
	oo = *(*int32)(unsafe.Add(a, _consts[45]))
	op = *(*int32)(unsafe.Add(a, _consts[46]))
	if op == 16 {
		cM = oo << 4
		FW = 0
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[47]))) = FW
		FX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[48]))) = om
		ME = *(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[49]))) = he
		*(*int32)(unsafe.Add(a, _consts[45])) = (oo + 1) & 15
		Fn2553(m, ME, FX)
		a = m.M
		goto x
	}
	FY = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = op + 1
	oq = (oo + op) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[47]))) = FY
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[48]))) = om
	*(*float64)(unsafe.Add(a, uint32(oq)+uint32(_consts[49]))) = he
	goto nq
fv:
	os = base.I32_trunc_sat_f64_s(hf)
	if os != 0 {
		goto ns
	}
nt:
	goto y
ns:
	F1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if os < 1 {
		goto nu
	}
	if !(uint32(os) < uint32(F1)) {
	}
nu:
	F2 = 0
	ot = *(*int32)(unsafe.Add(a, _consts[45]))
	ou = *(*int32)(unsafe.Add(a, _consts[46]))
	if ou == 16 {
		cN = ot << 4
		F3 = 0
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[47]))) = F3
		F4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48]))) = or
		MF = *(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[49]))) = hf
		*(*int32)(unsafe.Add(a, _consts[45])) = (ot + 1) & 15
		Fn2553(m, MF, F4)
		a = m.M
		goto y
	}
	F5 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ou + 1
	ov = (ot + ou) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[47]))) = F5
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[48]))) = or
	*(*float64)(unsafe.Add(a, uint32(ov)+uint32(_consts[49]))) = hf
	goto nt
fw:
	ox = base.I32_trunc_sat_f64_s(hg)
	if ox != 0 {
		goto nv
	}
nw:
	goto z
nv:
	F8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ox < 1 {
		goto nx
	}
	if !(uint32(ox) < uint32(F8)) {
	}
nx:
	F9 = 0
	oy = *(*int32)(unsafe.Add(a, _consts[45]))
	oz = *(*int32)(unsafe.Add(a, _consts[46]))
	if oz == 16 {
		cO = oy << 4
		Ga = 0
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[47]))) = Ga
		Gb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[48]))) = ow
		MG = *(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[49]))) = hg
		*(*int32)(unsafe.Add(a, _consts[45])) = (oy + 1) & 15
		Fn2553(m, MG, Gb)
		a = m.M
		goto z
	}
	Gc = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oz + 1
	oA = (oy + oz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[47]))) = Gc
	*(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[48]))) = ow
	*(*float64)(unsafe.Add(a, uint32(oA)+uint32(_consts[49]))) = hg
	goto nw
fx:
	oC = base.I32_trunc_sat_f64_s(hh)
	if oC != 0 {
		goto ny
	}
nz:
	goto A
ny:
	Gf = *(*int32)(unsafe.Add(a, _consts[14]))
	if oC < 1 {
		goto nA
	}
	if !(uint32(oC) < uint32(Gf)) {
	}
nA:
	Gg = 0
	oD = *(*int32)(unsafe.Add(a, _consts[45]))
	oE = *(*int32)(unsafe.Add(a, _consts[46]))
	if oE == 16 {
		cP = oD << 4
		Gh = 0
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[47]))) = Gh
		Gi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[48]))) = oB
		MH = *(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[49]))) = hh
		*(*int32)(unsafe.Add(a, _consts[45])) = (oD + 1) & 15
		Fn2553(m, MH, Gi)
		a = m.M
		goto A
	}
	Gj = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oE + 1
	oF = (oD + oE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[47]))) = Gj
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[48]))) = oB
	*(*float64)(unsafe.Add(a, uint32(oF)+uint32(_consts[49]))) = hh
	goto nz
fy:
	oH = base.I32_trunc_sat_f64_s(hi)
	if oH != 0 {
		goto nB
	}
nC:
	goto B
nB:
	Gm = *(*int32)(unsafe.Add(a, _consts[14]))
	if oH < 1 {
		goto nD
	}
	if !(uint32(oH) < uint32(Gm)) {
	}
nD:
	Gn = 0
	oI = *(*int32)(unsafe.Add(a, _consts[45]))
	oJ = *(*int32)(unsafe.Add(a, _consts[46]))
	if oJ == 16 {
		cQ = oI << 4
		Go = 0
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[47]))) = Go
		Gp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[48]))) = oG
		MI = *(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[49]))) = hi
		*(*int32)(unsafe.Add(a, _consts[45])) = (oI + 1) & 15
		Fn2553(m, MI, Gp)
		a = m.M
		goto B
	}
	Gq = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oJ + 1
	oK = (oI + oJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[47]))) = Gq
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[48]))) = oG
	*(*float64)(unsafe.Add(a, uint32(oK)+uint32(_consts[49]))) = hi
	goto nC
fz:
	oM = base.I32_trunc_sat_f64_s(hj)
	if oM != 0 {
		goto nE
	}
nF:
	goto C
nE:
	Gt = *(*int32)(unsafe.Add(a, _consts[14]))
	if oM < 1 {
		goto nG
	}
	if !(uint32(oM) < uint32(Gt)) {
	}
nG:
	Gu = 0
	oN = *(*int32)(unsafe.Add(a, _consts[45]))
	oO = *(*int32)(unsafe.Add(a, _consts[46]))
	if oO == 16 {
		cR = oN << 4
		Gv = 0
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[47]))) = Gv
		Gw = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48]))) = oL
		MJ = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[49]))) = hj
		*(*int32)(unsafe.Add(a, _consts[45])) = (oN + 1) & 15
		Fn2553(m, MJ, Gw)
		a = m.M
		goto C
	}
	Gx = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oO + 1
	oP = (oN + oO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[47]))) = Gx
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[48]))) = oL
	*(*float64)(unsafe.Add(a, uint32(oP)+uint32(_consts[49]))) = hj
	goto nF
fA:
	oR = base.I32_trunc_sat_f64_s(hk)
	if oR != 0 {
		goto nH
	}
nI:
	goto D
nH:
	GA = *(*int32)(unsafe.Add(a, _consts[14]))
	if oR < 1 {
		goto nJ
	}
	if !(uint32(oR) < uint32(GA)) {
	}
nJ:
	GB = 0
	oS = *(*int32)(unsafe.Add(a, _consts[45]))
	oT = *(*int32)(unsafe.Add(a, _consts[46]))
	if oT == 16 {
		cS = oS << 4
		GC = 0
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[47]))) = GC
		GD = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[48]))) = oQ
		MK = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[49]))) = hk
		*(*int32)(unsafe.Add(a, _consts[45])) = (oS + 1) & 15
		Fn2553(m, MK, GD)
		a = m.M
		goto D
	}
	GE = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oT + 1
	oU = (oS + oT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[47]))) = GE
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[48]))) = oQ
	*(*float64)(unsafe.Add(a, uint32(oU)+uint32(_consts[49]))) = hk
	goto nI
fB:
	oW = base.I32_trunc_sat_f64_s(hl)
	if oW != 0 {
		goto nK
	}
nL:
	goto E
nK:
	GH = *(*int32)(unsafe.Add(a, _consts[14]))
	if oW < 1 {
		goto nM
	}
	if !(uint32(oW) < uint32(GH)) {
	}
nM:
	GI = 0
	oX = *(*int32)(unsafe.Add(a, _consts[45]))
	oY = *(*int32)(unsafe.Add(a, _consts[46]))
	if oY == 16 {
		cT = oX << 4
		GJ = 0
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[47]))) = GJ
		GK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48]))) = oV
		ML = *(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[49]))) = hl
		*(*int32)(unsafe.Add(a, _consts[45])) = (oX + 1) & 15
		Fn2553(m, ML, GK)
		a = m.M
		goto E
	}
	GL = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = oY + 1
	oZ = (oX + oY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[47]))) = GL
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[48]))) = oV
	*(*float64)(unsafe.Add(a, uint32(oZ)+uint32(_consts[49]))) = hl
	goto nL
fC:
	o1 = base.I32_trunc_sat_f64_s(hm)
	if o1 != 0 {
		goto nN
	}
nO:
	goto F
nN:
	GO = *(*int32)(unsafe.Add(a, _consts[14]))
	if o1 < 1 {
		goto nP
	}
	if !(uint32(o1) < uint32(GO)) {
	}
nP:
	GP = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[45]))
	o3 = *(*int32)(unsafe.Add(a, _consts[46]))
	if o3 == 16 {
		cU = o2 << 4
		GQ = 0
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[47]))) = GQ
		GR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48]))) = o0
		MM = *(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[49]))) = hm
		*(*int32)(unsafe.Add(a, _consts[45])) = (o2 + 1) & 15
		Fn2553(m, MM, GR)
		a = m.M
		goto F
	}
	GS = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = o3 + 1
	o4 = (o2 + o3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[47]))) = GS
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[48]))) = o0
	*(*float64)(unsafe.Add(a, uint32(o4)+uint32(_consts[49]))) = hm
	goto nO
fD:
	o6 = base.I32_trunc_sat_f64_s(hn)
	if o6 != 0 {
		goto nQ
	}
nR:
	goto G
nQ:
	GV = *(*int32)(unsafe.Add(a, _consts[14]))
	if o6 < 1 {
		goto nS
	}
	if !(uint32(o6) < uint32(GV)) {
	}
nS:
	GW = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[45]))
	o8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if o8 == 16 {
		cV = o7 << 4
		GX = 0
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[47]))) = GX
		GY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[48]))) = o5
		MN = *(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[49]))) = hn
		*(*int32)(unsafe.Add(a, _consts[45])) = (o7 + 1) & 15
		Fn2553(m, MN, GY)
		a = m.M
		goto G
	}
	GZ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = o8 + 1
	o9 = (o7 + o8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[47]))) = GZ
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[48]))) = o5
	*(*float64)(unsafe.Add(a, uint32(o9)+uint32(_consts[49]))) = hn
	goto nR
fE:
	pb = base.I32_trunc_sat_f64_s(ho)
	if pb != 0 {
		goto nT
	}
nU:
	goto H
nT:
	G2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if pb < 1 {
		goto nV
	}
	if !(uint32(pb) < uint32(G2)) {
	}
nV:
	G3 = 0
	pc = *(*int32)(unsafe.Add(a, _consts[45]))
	pd = *(*int32)(unsafe.Add(a, _consts[46]))
	if pd == 16 {
		cW = pc << 4
		G4 = 0
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[47]))) = G4
		G5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48]))) = pa
		MO = *(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[49]))) = ho
		*(*int32)(unsafe.Add(a, _consts[45])) = (pc + 1) & 15
		Fn2553(m, MO, G5)
		a = m.M
		goto H
	}
	G6 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pd + 1
	pe = (pc + pd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[47]))) = G6
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[48]))) = pa
	*(*float64)(unsafe.Add(a, uint32(pe)+uint32(_consts[49]))) = ho
	goto nU
fF:
	pg = base.I32_trunc_sat_f64_s(hp)
	if pg != 0 {
		goto nW
	}
nX:
	goto I
nW:
	G9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if pg < 1 {
		goto nY
	}
	if !(uint32(pg) < uint32(G9)) {
	}
nY:
	Ha = 0
	ph = *(*int32)(unsafe.Add(a, _consts[45]))
	pi = *(*int32)(unsafe.Add(a, _consts[46]))
	if pi == 16 {
		cX = ph << 4
		Hb = 0
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47]))) = Hb
		Hc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48]))) = pf
		MP = *(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[49]))) = hp
		*(*int32)(unsafe.Add(a, _consts[45])) = (ph + 1) & 15
		Fn2553(m, MP, Hc)
		a = m.M
		goto I
	}
	Hd = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pi + 1
	pj = (ph + pi) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[47]))) = Hd
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[48]))) = pf
	*(*float64)(unsafe.Add(a, uint32(pj)+uint32(_consts[49]))) = hp
	goto nX
fG:
	pl = base.I32_trunc_sat_f64_s(hq)
	if pl != 0 {
		goto nZ
	}
n0:
	goto J
nZ:
	Hg = *(*int32)(unsafe.Add(a, _consts[14]))
	if pl < 1 {
		goto n1
	}
	if !(uint32(pl) < uint32(Hg)) {
	}
n1:
	Hh = 0
	pm = *(*int32)(unsafe.Add(a, _consts[45]))
	pn = *(*int32)(unsafe.Add(a, _consts[46]))
	if pn == 16 {
		cY = pm << 4
		Hi = 0
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[47]))) = Hi
		Hj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[48]))) = pk
		MQ = *(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[49]))) = hq
		*(*int32)(unsafe.Add(a, _consts[45])) = (pm + 1) & 15
		Fn2553(m, MQ, Hj)
		a = m.M
		goto J
	}
	Hk = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pn + 1
	po = (pm + pn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[47]))) = Hk
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[48]))) = pk
	*(*float64)(unsafe.Add(a, uint32(po)+uint32(_consts[49]))) = hq
	goto n0
fH:
	pq = base.I32_trunc_sat_f64_s(hr)
	if pq != 0 {
		goto n2
	}
n3:
	goto K
n2:
	Hn = *(*int32)(unsafe.Add(a, _consts[14]))
	if pq < 1 {
		goto n4
	}
	if !(uint32(pq) < uint32(Hn)) {
	}
n4:
	Ho = 0
	pr = *(*int32)(unsafe.Add(a, _consts[45]))
	ps = *(*int32)(unsafe.Add(a, _consts[46]))
	if ps == 16 {
		cZ = pr << 4
		Hp = 0
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[47]))) = Hp
		Hq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[48]))) = pp
		MR = *(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[49]))) = hr
		*(*int32)(unsafe.Add(a, _consts[45])) = (pr + 1) & 15
		Fn2553(m, MR, Hq)
		a = m.M
		goto K
	}
	Hr = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ps + 1
	pt = (pr + ps) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[47]))) = Hr
	*(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[48]))) = pp
	*(*float64)(unsafe.Add(a, uint32(pt)+uint32(_consts[49]))) = hr
	goto n3
fI:
	pv = base.I32_trunc_sat_f64_s(hs)
	if pv != 0 {
		goto n5
	}
n6:
	goto L
n5:
	Hu = *(*int32)(unsafe.Add(a, _consts[14]))
	if pv < 1 {
		goto n7
	}
	if !(uint32(pv) < uint32(Hu)) {
	}
n7:
	Hv = 0
	pw = *(*int32)(unsafe.Add(a, _consts[45]))
	px = *(*int32)(unsafe.Add(a, _consts[46]))
	if px == 16 {
		c0 = pw << 4
		Hw = 0
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[47]))) = Hw
		Hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48]))) = pu
		MS = *(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[49]))) = hs
		*(*int32)(unsafe.Add(a, _consts[45])) = (pw + 1) & 15
		Fn2553(m, MS, Hx)
		a = m.M
		goto L
	}
	Hy = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = px + 1
	py = (pw + px) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[47]))) = Hy
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[48]))) = pu
	*(*float64)(unsafe.Add(a, uint32(py)+uint32(_consts[49]))) = hs
	goto n6
fJ:
	pA = base.I32_trunc_sat_f64_s(ht)
	if pA != 0 {
		goto n8
	}
n9:
	goto M
n8:
	HB = *(*int32)(unsafe.Add(a, _consts[14]))
	if pA < 1 {
		goto oa
	}
	if !(uint32(pA) < uint32(HB)) {
	}
oa:
	HC = 0
	pB = *(*int32)(unsafe.Add(a, _consts[45]))
	pC = *(*int32)(unsafe.Add(a, _consts[46]))
	if pC == 16 {
		c1 = pB << 4
		HD = 0
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[47]))) = HD
		HE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[48]))) = pz
		MT = *(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[49]))) = ht
		*(*int32)(unsafe.Add(a, _consts[45])) = (pB + 1) & 15
		Fn2553(m, MT, HE)
		a = m.M
		goto M
	}
	HF = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pC + 1
	pD = (pB + pC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[47]))) = HF
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[48]))) = pz
	*(*float64)(unsafe.Add(a, uint32(pD)+uint32(_consts[49]))) = ht
	goto n9
fK:
	pF = base.I32_trunc_sat_f64_s(hu)
	if pF != 0 {
		goto ob
	}
oc:
	goto N
ob:
	HI = *(*int32)(unsafe.Add(a, _consts[14]))
	if pF < 1 {
		goto od
	}
	if !(uint32(pF) < uint32(HI)) {
	}
od:
	HJ = 0
	pG = *(*int32)(unsafe.Add(a, _consts[45]))
	pH = *(*int32)(unsafe.Add(a, _consts[46]))
	if pH == 16 {
		c2 = pG << 4
		HK = 0
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[47]))) = HK
		HL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[48]))) = pE
		MU = *(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[49]))) = hu
		*(*int32)(unsafe.Add(a, _consts[45])) = (pG + 1) & 15
		Fn2553(m, MU, HL)
		a = m.M
		goto N
	}
	HM = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pH + 1
	pI = (pG + pH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[47]))) = HM
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[48]))) = pE
	*(*float64)(unsafe.Add(a, uint32(pI)+uint32(_consts[49]))) = hu
	goto oc
fL:
	pK = base.I32_trunc_sat_f64_s(hv)
	if pK != 0 {
		goto oe
	}
of:
	goto O
oe:
	HP = *(*int32)(unsafe.Add(a, _consts[14]))
	if pK < 1 {
		goto og
	}
	if !(uint32(pK) < uint32(HP)) {
	}
og:
	HQ = 0
	pL = *(*int32)(unsafe.Add(a, _consts[45]))
	pM = *(*int32)(unsafe.Add(a, _consts[46]))
	if pM == 16 {
		c3 = pL << 4
		HR = 0
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[47]))) = HR
		HS = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48]))) = pJ
		MV = *(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[49]))) = hv
		*(*int32)(unsafe.Add(a, _consts[45])) = (pL + 1) & 15
		Fn2553(m, MV, HS)
		a = m.M
		goto O
	}
	HT = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pM + 1
	pN = (pL + pM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[47]))) = HT
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[48]))) = pJ
	*(*float64)(unsafe.Add(a, uint32(pN)+uint32(_consts[49]))) = hv
	goto of
fM:
	pP = base.I32_trunc_sat_f64_s(hw)
	if pP != 0 {
		goto oh
	}
oi:
	goto P
oh:
	HW = *(*int32)(unsafe.Add(a, _consts[14]))
	if pP < 1 {
		goto oj
	}
	if !(uint32(pP) < uint32(HW)) {
	}
oj:
	HX = 0
	pQ = *(*int32)(unsafe.Add(a, _consts[45]))
	pR = *(*int32)(unsafe.Add(a, _consts[46]))
	if pR == 16 {
		c4 = pQ << 4
		HY = 0
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[47]))) = HY
		HZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[48]))) = pO
		MW = *(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[49]))) = hw
		*(*int32)(unsafe.Add(a, _consts[45])) = (pQ + 1) & 15
		Fn2553(m, MW, HZ)
		a = m.M
		goto P
	}
	H0 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pR + 1
	pS = (pQ + pR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[47]))) = H0
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[48]))) = pO
	*(*float64)(unsafe.Add(a, uint32(pS)+uint32(_consts[49]))) = hw
	goto oi
fN:
	fa = base.I32_trunc_sat_f64_s(hx)
	if fa != 0 {
		goto ok
	}
	if c5 != 4 {
		goto bL
	}
ok:
	tM = *(*int32)(unsafe.Add(a, _consts[14]))
	if c5&-129 != 67 {
		goto ol
	}
	if uint32(fa) < uint32(tM) {
		goto bL
	}
ol:
	if fa < 1 {
		goto om
	}
	if !(uint32(fa) < uint32(tM)) {
	}
om:
	H3 = 0
	pT = *(*int32)(unsafe.Add(a, _consts[45]))
	pU = *(*int32)(unsafe.Add(a, _consts[46]))
	if pU != 16 {
		goto on
	}
	c6 = pT << 4
	H4 = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[47]))) = H4
	H5 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[48]))) = c5
	MX = *(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[49]))) = hx
	*(*int32)(unsafe.Add(a, _consts[45])) = (pT + 1) & 15
	Fn2553(m, MX, H5)
	a = m.M
	goto dr
bL:
	goto dr
on:
	H6 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pU + 1
	pV = (pT + pU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[47]))) = H6
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[48]))) = c5
	*(*float64)(unsafe.Add(a, uint32(pV)+uint32(_consts[49]))) = hx
	goto bL
fO:
	pX = base.I32_trunc_sat_f64_s(hy)
	if pX != 0 {
		goto oo
	}
op:
	goto Q
oo:
	H9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if pX < 1 {
		goto oq
	}
	if !(uint32(pX) < uint32(H9)) {
	}
oq:
	Ia = 0
	pY = *(*int32)(unsafe.Add(a, _consts[45]))
	pZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if pZ == 16 {
		c7 = pY << 4
		Ib = 0
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[47]))) = Ib
		Ic = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48]))) = pW
		MY = *(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[49]))) = hy
		*(*int32)(unsafe.Add(a, _consts[45])) = (pY + 1) & 15
		Fn2553(m, MY, Ic)
		a = m.M
		goto Q
	}
	Id = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = pZ + 1
	p0 = (pY + pZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[47]))) = Id
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[48]))) = pW
	*(*float64)(unsafe.Add(a, uint32(p0)+uint32(_consts[49]))) = hy
	goto op
fP:
	p2 = base.I32_trunc_sat_f64_s(hz)
	if p2 != 0 {
		goto or
	}
os:
	goto R
or:
	Ig = *(*int32)(unsafe.Add(a, _consts[14]))
	if p2 < 1 {
		goto ot
	}
	if !(uint32(p2) < uint32(Ig)) {
	}
ot:
	Ih = 0
	p3 = *(*int32)(unsafe.Add(a, _consts[45]))
	p4 = *(*int32)(unsafe.Add(a, _consts[46]))
	if p4 == 16 {
		c8 = p3 << 4
		Ii = 0
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[47]))) = Ii
		Ij = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48]))) = p1
		MZ = *(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[49]))) = hz
		*(*int32)(unsafe.Add(a, _consts[45])) = (p3 + 1) & 15
		Fn2553(m, MZ, Ij)
		a = m.M
		goto R
	}
	Ik = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = p4 + 1
	p5 = (p3 + p4) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[47]))) = Ik
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[48]))) = p1
	*(*float64)(unsafe.Add(a, uint32(p5)+uint32(_consts[49]))) = hz
	goto os
fQ:
	p7 = base.I32_trunc_sat_f64_s(hA)
	if p7 != 0 {
		goto ou
	}
ov:
	goto S
ou:
	In = *(*int32)(unsafe.Add(a, _consts[14]))
	if p7 < 1 {
		goto ow
	}
	if !(uint32(p7) < uint32(In)) {
	}
ow:
	Io = 0
	p8 = *(*int32)(unsafe.Add(a, _consts[45]))
	p9 = *(*int32)(unsafe.Add(a, _consts[46]))
	if p9 == 16 {
		c9 = p8 << 4
		Ip = 0
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[47]))) = Ip
		Iq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[48]))) = p6
		M0 = *(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[49]))) = hA
		*(*int32)(unsafe.Add(a, _consts[45])) = (p8 + 1) & 15
		Fn2553(m, M0, Iq)
		a = m.M
		goto S
	}
	Ir = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = p9 + 1
	qa = (p8 + p9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[47]))) = Ir
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[48]))) = p6
	*(*float64)(unsafe.Add(a, uint32(qa)+uint32(_consts[49]))) = hA
	goto ov
fR:
	qc = base.I32_trunc_sat_f64_s(hB)
	if qc != 0 {
		goto ox
	}
oy:
	goto T
ox:
	Iu = *(*int32)(unsafe.Add(a, _consts[14]))
	if qc < 1 {
		goto oz
	}
	if !(uint32(qc) < uint32(Iu)) {
	}
oz:
	Iv = 0
	qd = *(*int32)(unsafe.Add(a, _consts[45]))
	qe = *(*int32)(unsafe.Add(a, _consts[46]))
	if qe == 16 {
		da = qd << 4
		Iw = 0
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[47]))) = Iw
		Ix = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[48]))) = qb
		M1 = *(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[49]))) = hB
		*(*int32)(unsafe.Add(a, _consts[45])) = (qd + 1) & 15
		Fn2553(m, M1, Ix)
		a = m.M
		goto T
	}
	Iy = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qe + 1
	qf = (qd + qe) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[47]))) = Iy
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[48]))) = qb
	*(*float64)(unsafe.Add(a, uint32(qf)+uint32(_consts[49]))) = hB
	goto oy
fS:
	qh = base.I32_trunc_sat_f64_s(hC)
	if qh != 0 {
		goto oA
	}
oB:
	goto U
oA:
	IB = *(*int32)(unsafe.Add(a, _consts[14]))
	if qh < 1 {
		goto oC
	}
	if !(uint32(qh) < uint32(IB)) {
	}
oC:
	IC = 0
	qi = *(*int32)(unsafe.Add(a, _consts[45]))
	qj = *(*int32)(unsafe.Add(a, _consts[46]))
	if qj == 16 {
		db = qi << 4
		ID = 0
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[47]))) = ID
		IE = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48]))) = qg
		M2 = *(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[49]))) = hC
		*(*int32)(unsafe.Add(a, _consts[45])) = (qi + 1) & 15
		Fn2553(m, M2, IE)
		a = m.M
		goto U
	}
	IF = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qj + 1
	qk = (qi + qj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[47]))) = IF
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[48]))) = qg
	*(*float64)(unsafe.Add(a, uint32(qk)+uint32(_consts[49]))) = hC
	goto oB
fT:
	qm = base.I32_trunc_sat_f64_s(hD)
	if qm != 0 {
		goto oD
	}
oE:
	goto V
oD:
	II = *(*int32)(unsafe.Add(a, _consts[14]))
	if qm < 1 {
		goto oF
	}
	if !(uint32(qm) < uint32(II)) {
	}
oF:
	IJ = 0
	qn = *(*int32)(unsafe.Add(a, _consts[45]))
	qo = *(*int32)(unsafe.Add(a, _consts[46]))
	if qo == 16 {
		dc = qn << 4
		IK = 0
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[47]))) = IK
		IL = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[48]))) = ql
		M3 = *(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[49]))) = hD
		*(*int32)(unsafe.Add(a, _consts[45])) = (qn + 1) & 15
		Fn2553(m, M3, IL)
		a = m.M
		goto V
	}
	IM = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qo + 1
	qp = (qn + qo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[47]))) = IM
	*(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[48]))) = ql
	*(*float64)(unsafe.Add(a, uint32(qp)+uint32(_consts[49]))) = hD
	goto oE
fU:
	qr = base.I32_trunc_sat_f64_s(hE)
	if qr != 0 {
		goto oG
	}
oH:
	goto W
oG:
	IP = *(*int32)(unsafe.Add(a, _consts[14]))
	if qr < 1 {
		goto oI
	}
	if !(uint32(qr) < uint32(IP)) {
	}
oI:
	IQ = 0
	qs = *(*int32)(unsafe.Add(a, _consts[45]))
	qt = *(*int32)(unsafe.Add(a, _consts[46]))
	if qt == 16 {
		dd = qs << 4
		IR = 0
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47]))) = IR
		IS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48]))) = qq
		M4 = *(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[49]))) = hE
		*(*int32)(unsafe.Add(a, _consts[45])) = (qs + 1) & 15
		Fn2553(m, M4, IS)
		a = m.M
		goto W
	}
	IT = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qt + 1
	qu = (qs + qt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[47]))) = IT
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[48]))) = qq
	*(*float64)(unsafe.Add(a, uint32(qu)+uint32(_consts[49]))) = hE
	goto oH
fV:
	qw = base.I32_trunc_sat_f64_s(hF)
	if qw != 0 {
		goto oJ
	}
oK:
	goto X
oJ:
	IW = *(*int32)(unsafe.Add(a, _consts[14]))
	if qw < 1 {
		goto oL
	}
	if !(uint32(qw) < uint32(IW)) {
	}
oL:
	IX = 0
	qx = *(*int32)(unsafe.Add(a, _consts[45]))
	qy = *(*int32)(unsafe.Add(a, _consts[46]))
	if qy == 16 {
		de = qx << 4
		IY = 0
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[47]))) = IY
		IZ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[48]))) = qv
		M5 = *(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[49]))) = hF
		*(*int32)(unsafe.Add(a, _consts[45])) = (qx + 1) & 15
		Fn2553(m, M5, IZ)
		a = m.M
		goto X
	}
	I0 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qy + 1
	qz = (qx + qy) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[47]))) = I0
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[48]))) = qv
	*(*float64)(unsafe.Add(a, uint32(qz)+uint32(_consts[49]))) = hF
	goto oK
fW:
	qB = base.I32_trunc_sat_f64_s(hG)
	if qB != 0 {
		goto oM
	}
oN:
	goto Y
oM:
	I3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if qB < 1 {
		goto oO
	}
	if !(uint32(qB) < uint32(I3)) {
	}
oO:
	I4 = 0
	qC = *(*int32)(unsafe.Add(a, _consts[45]))
	qD = *(*int32)(unsafe.Add(a, _consts[46]))
	if qD == 16 {
		df = qC << 4
		I5 = 0
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[47]))) = I5
		I6 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[48]))) = qA
		M6 = *(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[49]))) = hG
		*(*int32)(unsafe.Add(a, _consts[45])) = (qC + 1) & 15
		Fn2553(m, M6, I6)
		a = m.M
		goto Y
	}
	I7 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qD + 1
	qE = (qC + qD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[47]))) = I7
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[48]))) = qA
	*(*float64)(unsafe.Add(a, uint32(qE)+uint32(_consts[49]))) = hG
	goto oN
fX:
	qG = base.I32_trunc_sat_f64_s(hH)
	if qG != 0 {
		goto oP
	}
oQ:
	goto Z
oP:
	Ja = *(*int32)(unsafe.Add(a, _consts[14]))
	if qG < 1 {
		goto oR
	}
	if !(uint32(qG) < uint32(Ja)) {
	}
oR:
	Jb = 0
	qH = *(*int32)(unsafe.Add(a, _consts[45]))
	qI = *(*int32)(unsafe.Add(a, _consts[46]))
	if qI == 16 {
		dg = qH << 4
		Jc = 0
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[47]))) = Jc
		Jd = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[48]))) = qF
		M7 = *(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[49]))) = hH
		*(*int32)(unsafe.Add(a, _consts[45])) = (qH + 1) & 15
		Fn2553(m, M7, Jd)
		a = m.M
		goto Z
	}
	Je = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qI + 1
	qJ = (qH + qI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[47]))) = Je
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[48]))) = qF
	*(*float64)(unsafe.Add(a, uint32(qJ)+uint32(_consts[49]))) = hH
	goto oQ
fY:
	qL = base.I32_trunc_sat_f64_s(hI)
	if qL != 0 {
		goto oS
	}
oT:
	goto aa
oS:
	Jh = *(*int32)(unsafe.Add(a, _consts[14]))
	if qL < 1 {
		goto oU
	}
	if !(uint32(qL) < uint32(Jh)) {
	}
oU:
	Ji = 0
	qM = *(*int32)(unsafe.Add(a, _consts[45]))
	qN = *(*int32)(unsafe.Add(a, _consts[46]))
	if qN == 16 {
		dh = qM << 4
		Jj = 0
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[47]))) = Jj
		Jk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[48]))) = qK
		M8 = *(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[49]))) = hI
		*(*int32)(unsafe.Add(a, _consts[45])) = (qM + 1) & 15
		Fn2553(m, M8, Jk)
		a = m.M
		goto aa
	}
	Jl = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qN + 1
	qO = (qM + qN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[47]))) = Jl
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[48]))) = qK
	*(*float64)(unsafe.Add(a, uint32(qO)+uint32(_consts[49]))) = hI
	goto oT
fZ:
	qQ = base.I32_trunc_sat_f64_s(hJ)
	if qQ != 0 {
		goto oV
	}
oW:
	goto ab
oV:
	Jo = *(*int32)(unsafe.Add(a, _consts[14]))
	if qQ < 1 {
		goto oX
	}
	if !(uint32(qQ) < uint32(Jo)) {
	}
oX:
	Jp = 0
	qR = *(*int32)(unsafe.Add(a, _consts[45]))
	qS = *(*int32)(unsafe.Add(a, _consts[46]))
	if qS == 16 {
		di = qR << 4
		Jq = 0
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[47]))) = Jq
		Jr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[48]))) = qP
		M9 = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[49]))) = hJ
		*(*int32)(unsafe.Add(a, _consts[45])) = (qR + 1) & 15
		Fn2553(m, M9, Jr)
		a = m.M
		goto ab
	}
	Js = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qS + 1
	qT = (qR + qS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[47]))) = Js
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[48]))) = qP
	*(*float64)(unsafe.Add(a, uint32(qT)+uint32(_consts[49]))) = hJ
	goto oW
f0:
	qV = base.I32_trunc_sat_f64_s(hK)
	if qV != 0 {
		goto oY
	}
oZ:
	goto ac
oY:
	Jv = *(*int32)(unsafe.Add(a, _consts[14]))
	if qV < 1 {
		goto o0
	}
	if !(uint32(qV) < uint32(Jv)) {
	}
o0:
	Jw = 0
	qW = *(*int32)(unsafe.Add(a, _consts[45]))
	qX = *(*int32)(unsafe.Add(a, _consts[46]))
	if qX == 16 {
		dj = qW << 4
		Jx = 0
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[47]))) = Jx
		Jy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[48]))) = qU
		Na = *(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[49]))) = hK
		*(*int32)(unsafe.Add(a, _consts[45])) = (qW + 1) & 15
		Fn2553(m, Na, Jy)
		a = m.M
		goto ac
	}
	Jz = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = qX + 1
	qY = (qW + qX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[47]))) = Jz
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[48]))) = qU
	*(*float64)(unsafe.Add(a, uint32(qY)+uint32(_consts[49]))) = hK
	goto oZ
f1:
	q0 = base.I32_trunc_sat_f64_s(hL)
	if q0 != 0 {
		goto o1
	}
o2:
	goto ad
o1:
	JC = *(*int32)(unsafe.Add(a, _consts[14]))
	if q0 < 1 {
		goto o3
	}
	if !(uint32(q0) < uint32(JC)) {
	}
o3:
	JD = 0
	q1 = *(*int32)(unsafe.Add(a, _consts[45]))
	q2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if q2 == 16 {
		dk = q1 << 4
		JE = 0
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[47]))) = JE
		JF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[48]))) = qZ
		Nb = *(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[49]))) = hL
		*(*int32)(unsafe.Add(a, _consts[45])) = (q1 + 1) & 15
		Fn2553(m, Nb, JF)
		a = m.M
		goto ad
	}
	JG = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = q2 + 1
	q3 = (q1 + q2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[47]))) = JG
	*(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[48]))) = qZ
	*(*float64)(unsafe.Add(a, uint32(q3)+uint32(_consts[49]))) = hL
	goto o2
f2:
	q5 = base.I32_trunc_sat_f64_s(hM)
	if q5 != 0 {
		goto o4
	}
o5:
	goto ae
o4:
	JJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if q5 < 1 {
		goto o6
	}
	if !(uint32(q5) < uint32(JJ)) {
	}
o6:
	JK = 0
	q6 = *(*int32)(unsafe.Add(a, _consts[45]))
	q7 = *(*int32)(unsafe.Add(a, _consts[46]))
	if q7 == 16 {
		dl = q6 << 4
		JL = 0
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[47]))) = JL
		JM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[48]))) = q4
		Nc = *(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[49]))) = hM
		*(*int32)(unsafe.Add(a, _consts[45])) = (q6 + 1) & 15
		Fn2553(m, Nc, JM)
		a = m.M
		goto ae
	}
	JN = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = q7 + 1
	q8 = (q6 + q7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[47]))) = JN
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[48]))) = q4
	*(*float64)(unsafe.Add(a, uint32(q8)+uint32(_consts[49]))) = hM
	goto o5
f3:
	fb = base.I32_trunc_sat_f64_s(hN)
	if fb != 0 {
		goto o7
	}
	if dm != 4 {
		goto bM
	}
o7:
	t2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if dm&-129 != 67 {
		goto o8
	}
	if uint32(fb) < uint32(t2) {
		goto bM
	}
o8:
	if fb < 1 {
		goto o9
	}
	if !(uint32(fb) < uint32(t2)) {
	}
o9:
	JQ = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[45]))
	ra = *(*int32)(unsafe.Add(a, _consts[46]))
	if ra != 16 {
		goto pa
	}
	dn = q9 << 4
	JR = 0
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[47]))) = JR
	JS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[48]))) = dm
	Nd = *(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[49]))) = hN
	*(*int32)(unsafe.Add(a, _consts[45])) = (q9 + 1) & 15
	Fn2553(m, Nd, JS)
	a = m.M
	goto ds
bM:
	goto ds
pa:
	JT = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ra + 1
	rb = (q9 + ra) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[47]))) = JT
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[48]))) = dm
	*(*float64)(unsafe.Add(a, uint32(rb)+uint32(_consts[49]))) = hN
	goto bM
f4:
	fc = base.I32_trunc_sat_f64_s(hO)
	if fc != 0 {
		goto pb
	}
	if do != 4 {
		goto bN
	}
pb:
	t3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if do&-129 != 67 {
		goto pc
	}
	if uint32(fc) < uint32(t3) {
		goto bN
	}
pc:
	if fc < 1 {
		goto pd
	}
	if !(uint32(fc) < uint32(t3)) {
	}
pd:
	JW = 0
	rc = *(*int32)(unsafe.Add(a, _consts[45]))
	rd = *(*int32)(unsafe.Add(a, _consts[46]))
	if rd != 16 {
		goto pe
	}
	dp = rc << 4
	JX = 0
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[47]))) = JX
	JY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[48]))) = do
	Ne = *(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[49]))) = hO
	*(*int32)(unsafe.Add(a, _consts[45])) = (rc + 1) & 15
	Fn2553(m, Ne, JY)
	a = m.M
	goto dt
bN:
	goto dt
pe:
	JZ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rd + 1
	re = (rc + rd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[47]))) = JZ
	*(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[48]))) = do
	*(*float64)(unsafe.Add(a, uint32(re)+uint32(_consts[49]))) = hO
	goto bN
f5:
	fd = base.I32_trunc_sat_f64_s(hP)
	if fd != 0 {
		goto pf
	}
	if dq != 4 {
		goto bO
	}
pf:
	t4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if dq&-129 != 67 {
		goto pg
	}
	if uint32(fd) < uint32(t4) {
		goto bO
	}
pg:
	if fd < 1 {
		goto ph
	}
	if !(uint32(fd) < uint32(t4)) {
	}
ph:
	J2 = 0
	rf = *(*int32)(unsafe.Add(a, _consts[45]))
	rg = *(*int32)(unsafe.Add(a, _consts[46]))
	if rg != 16 {
		goto pi
	}
	dr = rf << 4
	J3 = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[47]))) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[48]))) = dq
	Nf = *(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[49]))) = hP
	*(*int32)(unsafe.Add(a, _consts[45])) = (rf + 1) & 15
	Fn2553(m, Nf, J4)
	a = m.M
	goto du
bO:
	goto du
pi:
	J5 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rg + 1
	rh = (rf + rg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[47]))) = J5
	*(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[48]))) = dq
	*(*float64)(unsafe.Add(a, uint32(rh)+uint32(_consts[49]))) = hP
	goto bO
f6:
	fe = base.I32_trunc_sat_f64_s(hQ)
	if fe != 0 {
		goto pj
	}
	if ds != 4 {
		goto bP
	}
pj:
	t5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ds&-129 != 67 {
		goto pk
	}
	if uint32(fe) < uint32(t5) {
		goto bP
	}
pk:
	if fe < 1 {
		goto pl
	}
	if !(uint32(fe) < uint32(t5)) {
	}
pl:
	J8 = 0
	ri = *(*int32)(unsafe.Add(a, _consts[45]))
	rj = *(*int32)(unsafe.Add(a, _consts[46]))
	if rj != 16 {
		goto pm
	}
	dt = ri << 4
	J9 = 0
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[47]))) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[48]))) = ds
	Ng = *(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[49]))) = hQ
	*(*int32)(unsafe.Add(a, _consts[45])) = (ri + 1) & 15
	Fn2553(m, Ng, Ka)
	a = m.M
	goto dv
bP:
	goto dv
pm:
	Kb = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rj + 1
	rk = (ri + rj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[47]))) = Kb
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[48]))) = ds
	*(*float64)(unsafe.Add(a, uint32(rk)+uint32(_consts[49]))) = hQ
	goto bP
f7:
	ff = base.I32_trunc_sat_f64_s(hR)
	if ff != 0 {
		goto pn
	}
	if du != 4 {
		goto bQ
	}
pn:
	t6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if du&-129 != 67 {
		goto po
	}
	if uint32(ff) < uint32(t6) {
		goto bQ
	}
po:
	if ff < 1 {
		goto pp
	}
	if !(uint32(ff) < uint32(t6)) {
	}
pp:
	Ke = 0
	rl = *(*int32)(unsafe.Add(a, _consts[45]))
	rm = *(*int32)(unsafe.Add(a, _consts[46]))
	if rm != 16 {
		goto pq
	}
	dv = rl << 4
	Kf = 0
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[47]))) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[48]))) = du
	Nh = *(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[49]))) = hR
	*(*int32)(unsafe.Add(a, _consts[45])) = (rl + 1) & 15
	Fn2553(m, Nh, Kg)
	a = m.M
	goto dw
bQ:
	goto dw
pq:
	Kh = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rm + 1
	rn = (rl + rm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[47]))) = Kh
	*(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[48]))) = du
	*(*float64)(unsafe.Add(a, uint32(rn)+uint32(_consts[49]))) = hR
	goto bQ
f8:
	fg = base.I32_trunc_sat_f64_s(hS)
	if fg != 0 {
		goto pr
	}
	if dw != 4 {
		goto bR
	}
pr:
	t7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if dw&-129 != 67 {
		goto ps
	}
	if uint32(fg) < uint32(t7) {
		goto bR
	}
ps:
	if fg < 1 {
		goto pt
	}
	if !(uint32(fg) < uint32(t7)) {
	}
pt:
	Kk = 0
	ro = *(*int32)(unsafe.Add(a, _consts[45]))
	rp = *(*int32)(unsafe.Add(a, _consts[46]))
	if rp != 16 {
		goto pu
	}
	dx = ro << 4
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[47]))) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48]))) = dw
	Ni = *(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[49]))) = hS
	*(*int32)(unsafe.Add(a, _consts[45])) = (ro + 1) & 15
	Fn2553(m, Ni, Km)
	a = m.M
	goto dx
bR:
	goto dx
pu:
	Kn = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rp + 1
	rq = (ro + rp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[47]))) = Kn
	*(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[48]))) = dw
	*(*float64)(unsafe.Add(a, uint32(rq)+uint32(_consts[49]))) = hS
	goto bR
f9:
	fh = base.I32_trunc_sat_f64_s(hT)
	if fh != 0 {
		goto pv
	}
	if dy != 4 {
		goto bS
	}
pv:
	t8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if dy&-129 != 67 {
		goto pw
	}
	if uint32(fh) < uint32(t8) {
		goto bS
	}
pw:
	if fh < 1 {
		goto px
	}
	if !(uint32(fh) < uint32(t8)) {
	}
px:
	Kq = 0
	rr = *(*int32)(unsafe.Add(a, _consts[45]))
	rs = *(*int32)(unsafe.Add(a, _consts[46]))
	if rs != 16 {
		goto py
	}
	dz = rr << 4
	Kr = 0
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[47]))) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[48]))) = dy
	Nj = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[49]))) = hT
	*(*int32)(unsafe.Add(a, _consts[45])) = (rr + 1) & 15
	Fn2553(m, Nj, Ks)
	a = m.M
	goto dy
bS:
	goto dy
py:
	Kt = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rs + 1
	rt = (rr + rs) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[47]))) = Kt
	*(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[48]))) = dy
	*(*float64)(unsafe.Add(a, uint32(rt)+uint32(_consts[49]))) = hT
	goto bS
ga:
	fi = base.I32_trunc_sat_f64_s(hU)
	if fi != 0 {
		goto pz
	}
	if dA != 4 {
		goto bT
	}
pz:
	t9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if dA&-129 != 67 {
		goto pA
	}
	if uint32(fi) < uint32(t9) {
		goto bT
	}
pA:
	if fi < 1 {
		goto pB
	}
	if !(uint32(fi) < uint32(t9)) {
	}
pB:
	Kw = 0
	ru = *(*int32)(unsafe.Add(a, _consts[45]))
	rv = *(*int32)(unsafe.Add(a, _consts[46]))
	if rv != 16 {
		goto pC
	}
	dB = ru << 4
	Kx = 0
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47]))) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48]))) = dA
	Nk = *(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[49]))) = hU
	*(*int32)(unsafe.Add(a, _consts[45])) = (ru + 1) & 15
	Fn2553(m, Nk, Ky)
	a = m.M
	goto dz
bT:
	goto dz
pC:
	Kz = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = rv + 1
	rw = (ru + rv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[47]))) = Kz
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[48]))) = dA
	*(*float64)(unsafe.Add(a, uint32(rw)+uint32(_consts[49]))) = hU
	goto bT
gb:
	fj = base.I32_trunc_sat_f64_s(hV)
	if fj != 0 {
		goto pD
	}
	if dC != 4 {
		goto bU
	}
pD:
	ua = *(*int32)(unsafe.Add(a, _consts[14]))
	if dC&-129 != 67 {
		goto pE
	}
	if uint32(fj) < uint32(ua) {
		goto bU
	}
pE:
	if fj < 1 {
		goto pF
	}
	if !(uint32(fj) < uint32(ua)) {
	}
pF:
	KC = 0
	rx = *(*int32)(unsafe.Add(a, _consts[45]))
	ry = *(*int32)(unsafe.Add(a, _consts[46]))
	if ry != 16 {
		goto pG
	}
	dD = rx << 4
	KD = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[47]))) = KD
	KE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[48]))) = dC
	Nl = *(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[49]))) = hV
	*(*int32)(unsafe.Add(a, _consts[45])) = (rx + 1) & 15
	Fn2553(m, Nl, KE)
	a = m.M
	goto dA
bU:
	goto dA
pG:
	KF = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ry + 1
	rz = (rx + ry) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[47]))) = KF
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[48]))) = dC
	*(*float64)(unsafe.Add(a, uint32(rz)+uint32(_consts[49]))) = hV
	goto bU
}
func Fn2548(m *base.Module, l0 int32) {
	a := m.M
	var gF, b, gG, gH, gI, gJ, y, R, aq, ar, gK, gL, as, at, cg, S int32
	var z, gM, gN, ch, ci, gO, gP, cj, ck, cl, bd, gQ, gR, T, cm, au int32
	var cn, co, cp, U, A, gS, cq, gT, av, aw, gU, cr, cs, B, ax, gV int32
	var V, be, ct, ay, cu, cv, cw, bf, q, cx, az, n, aA, W, cy, cz int32
	var cA, cB, C, aB, gW, X, bg, cC, aC, cD, cE, cF, bh, r, cG, aD int32
	var o, aE, Y, cH, cI, cJ, cK, D, aF, gX, Z, bi, cL, aG, cM, cN int32
	var cO, bj, s, cP, aH, p, aI, aa, cQ, cR, cS, cT, cU, cV, gY, gZ int32
	var cW, aJ, g0, cX, bk, cY, g1, g2, g3, g4, cZ, ab, g5, aK, c0, g6 int32
	var bl, bm, ac, g7, g8, g9, bn, c1, ha, c2, c3, hb, bo, aL, c4, bp int32
	var c5, E, hc, aM, c6, hd, bq, br, ad, he, hf, hg, bs, hh, hi, hj int32
	var bt, aN, c7, hk, c8, bu, c9, hl, hm, hn, bv, ho, bw, hp, hq, bx int32
	var by, ae, hr, hs, ht, bz, da, hu, hv, af, hw, db, dc, dd, hx, de int32
	var hy, df, hz, hA, hB, dg, hC, dh, di, hD, hE, ag, hF, aO, dj, hG int32
	var bA, bB, ah, hH, hI, hJ, bC, hK, ai, hL, aP, dk, hM, bD, bE, aj int32
	var hN, hO, hP, bF, dl, hQ, dm, hR, dn, hS, hT, hU, do, hV, dp, dq int32
	var hW, hX, hY, dr, ds, dt, hZ, bG, aQ, h0, bH, ak, h1, h2, h3, h4 int32
	var du, h5, dv, h6, dw, h7, h8, h9, dx, ia, dy, dz, ib, ic, id, ie int32
	var dA, dB, ig, ih, ii, ij, ik, il, im, in, e, io, ip, dC, iq, dD int32
	var ir, dE, is, it, dF, iu, iv, iw, dG, dH, ix, dI, iy, iz, iA, bI int32
	var dJ, iB, dK, iC, dL, dM, iD, dN, iE, dO, iF, iG, iH, dP, iI, dQ int32
	var dR, iJ, iK, dS, bJ, dT, iL, iM, iN, d, iO, dU, dV, iP, dW, g int32
	var aR, k, dX, dY, iQ, dZ, F, d0, d1, d2, aS, d3, iR, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, iS, bK, ec, ed, G, aT, iT, iU, iV, iW, bL int32
	var ee, ef, bM, iX, iY, eg, bN, iZ, t, eh, i0, i1, ei, i2, i3, ej int32
	var i4, i5, ek, el, i6, i7, em, en, i8, i9, H, ja, eo, h, bO, ep int32
	var I, aU, jb, jc, jd, je, bP, eq, bQ, er, jf, jg, es, bR, jh, u int32
	var et, ji, jj, eu, jk, jl, ev, jm, jn, ew, jo, jp, ex, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, f, jz, jA, ey, jB, ez, jC, eA, jD, jE int32
	var eB, jF, jG, jH, eC, eD, jI, eE, jJ, jK, jL, bS, eF, jM, eG, jN int32
	var eH, eI, jO, eJ, jP, eK, jQ, jR, jS, eL, jT, eM, eN, jU, aV, eO int32
	var jV, eP, al, J, eQ, jW, am, eR, jX, aW, jY, eS, jZ, eT, j0, j1 int32
	var j2, eU, j3, j4, j5, eV, j6, j7, bT, eW, bU, eX, j8, eY, j9, ka int32
	var eZ, e0, kb, bV, e1, e2, e3, e4, e5, kc, kd, e6, e7, ke, kf, e8 int32
	var bW, kg, e9, c, bX, kh, ki, kj, kk, kl, fa, fb, i, aX, l, fc int32
	var fd, fe, km, ff, K, fg, fh, fi, aY, fj, kn, fk, fl, fm, fn, fo int32
	var fp, fq, fr, ko, bY, fs, ft, L, aZ, kp, kq, kr, ks, bZ, fu, fv int32
	var b0, kt, ku, fw, b1, kv, v, fx, kw, kx, fy, ky, kz, fz, kA, kB int32
	var fA, fB, kC, kD, kE, fC, fD, kF, N, kG, fE, j, b2, fF, O, a0 int32
	var kH, kI, kJ, kK, b3, fG, b4, fH, kL, kM, fI, b5, kN, w, fJ, kO int32
	var kP, fK, kQ, kR, fL, fM, kS, fN, b6, kT, a1, kU, fO, kV, kW, a2 int32
	var kX, kY, fP, fQ, kZ, k0, x, fR, fS, fT, k1, b7, an, k2, k3, fU int32
	var k4, k5, fV, fW, fX, k6, fY, fZ, k7, b8, b9, f0, f1, f2, f3, ca int32
	var k8, f4, f5, k9, cb, cc, f6, f7, f8, f9, cd, ga int32
	var a3, la, gb, lb, lc, ce, gc, ld, gd, le, lf, ge, a4, a5, a6, ao int64
	var lg, gf, lh, P, li, lj, cf, gg, lk, gh, gi, ll, gj, lm, ln, gk int64
	var gl, lo, gm, lp, lq, lr, gn, ls, Q, lt, lu, gp, gq, lv, lw, gr int64
	var lx, gs, gt, ly, lz, gu, gv, lA, lB, lC, gw, lD, lE, ap, gx, gy int64
	var gz, lF, lG, a7, lH, lI, lJ, gA, gB, lK, gC, lL, gD, gE, lM int64
	var a8, lN, a9, lO, ba, lP, lQ, bb, lR, bc, lS, lT, lU, lV, lW, lX float64
	var lY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gT, gU, g1, g6, hd, hh, hl, hq, hx, hC, hE, hG, hK, hM, hQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hV, hX, h5, ia, ic, ig, iq, iw, iy, iD, iI, iL, i8, jm, jr, jB
	_, _, _, _, _, _, _ = jH, jJ, jO, jT, ke, kE, k6
	gF = m.G0
	b = gF - 32
	m.G0 = b
	gG = *(*int32)(unsafe.Add(a, _consts[310]))
	if gG != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[311])) = 1
t:
	m.G0 = b + 32
	return
U:
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[14]))
	if gI == gH {
		goto t
	}
	gJ = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, _consts[312])) = a3
	*(*int64)(unsafe.Add(a, _consts[313])) = a3
	*(*int64)(unsafe.Add(a, _consts[314])) = a3
	*(*int64)(unsafe.Add(a, _consts[315])) = a3
	y = gJ
V:
	R = y * 12
	if 23 < uint32(y+-32) {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[316])))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(ar) <= uint32(aq) {
		U = aq
		A = ar
		goto c
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[4]))))
	gL = *(*int32)(unsafe.Add(a, _consts[16]))
	as = aq
X:
	at = gL + int32(uint32(as)>>5)&134217696
	la = *(*int64)(unsafe.Add(a, uint32(at)))
	gb = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(as)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(at))) = la | gb
	lb = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = lb | gb
	cg = as + gK
	if uint32(cg) < uint32(ar) {
		as = cg
		goto X
	}
	U = aq
	A = ar
c:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[316]))) = A
	gS = 0
	lf = *(*int64)(unsafe.Add(a, _consts[317]))
	*(*int64)(unsafe.Add(a, _consts[317])) = lf + base.I64_extend_i32_u(A-U)
	cq = y + 1
	if cq != 56 {
		y = cq
		goto V
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[318])) = l0
	av = *(*int32)(unsafe.Add(a, _consts[319]))
	aw = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[44])) = base.B2i32(33554432 < uint32(av-aw))
	if l0 != 0 {
		goto a
	}
	gU = 0
	ge = 0
	*(*int64)(unsafe.Add(a, _consts[320])) = ge
	*(*int64)(unsafe.Add(a, _consts[321])) = ge
	cr = *(*int32)(unsafe.Add(a, _consts[322]))
	if uint32(av) <= uint32(cr) {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[323]))
	if uint32(cs) <= uint32(aw) {
		goto u
	}
	B = int32(uint32(aw) >> 10)
	ax = int32(uint32(int32(uint32(cr)>>4)+63) >> 6)
	if uint32(ax) <= uint32(B) {
		goto v
	}
	gV = 0
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	be = (ax - B) & 3
	if be == gV {
		bf = B
		goto Y
	}
	ct = 2
	ay = B << (uint(ct) % 32)
	cu = be << (uint(ct) % 32)
Z:
	cv = 3
	*(*int64)(unsafe.Add(a, uint32(V+ay&536870880<<(uint(cv)%32)+ay&28<<(uint(cv)%32)+8))) = 0
	cw = cu + -4
	if cw != 0 {
		ay = ay + 4
		cu = cw
		goto Z
	}
	bf = B + be
Y:
	if 4294967292 < uint32(B-ax) {
		goto v
	}
	q = bf << 2
	cx = ax - bf
aa:
	az = 536870880
	n = 3
	aA = 28
	W = 8
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(V+q&az<<(uint(n)%32)+q&aA<<(uint(n)%32)+W))) = a4
	cy = q + 4
	*(*int64)(unsafe.Add(a, uint32(V+cy&az<<(uint(n)%32)+cy&aA<<(uint(n)%32)+W))) = a4
	cz = q + W
	*(*int64)(unsafe.Add(a, uint32(V+cz&az<<(uint(n)%32)+cz&aA<<(uint(n)%32)+W))) = a4
	cA = q + 12
	*(*int64)(unsafe.Add(a, uint32(V+cA&az<<(uint(n)%32)+cA&aA<<(uint(n)%32)+W))) = a4
	cB = cx + -4
	if cB != 0 {
		q = q + 16
		cx = cB
		goto aa
	}
v:
	C = int32(uint32(cs) >> 10)
	aB = int32(uint32(int32(uint32(av)>>4)+63) >> 6)
	if uint32(aB) <= uint32(C) {
		goto a
	}
	gW = 0
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	bg = (aB - C) & 3
	if bg == gW {
		bh = C
		goto ab
	}
	cC = 2
	aC = C << (uint(cC) % 32)
	cD = bg << (uint(cC) % 32)
ac:
	cE = 3
	*(*int64)(unsafe.Add(a, uint32(X+aC&536870880<<(uint(cE)%32)+aC&28<<(uint(cE)%32)+8))) = 0
	cF = cD + -4
	if cF != 0 {
		aC = aC + 4
		cD = cF
		goto ac
	}
	bh = C + bg
ab:
	if 4294967292 < uint32(C-aB) {
		goto a
	}
	r = bh << 2
	cG = aB - bh
ad:
	aD = 536870880
	o = 3
	aE = 28
	Y = 8
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(X+r&aD<<(uint(o)%32)+r&aE<<(uint(o)%32)+Y))) = a5
	cH = r + 4
	*(*int64)(unsafe.Add(a, uint32(X+cH&aD<<(uint(o)%32)+cH&aE<<(uint(o)%32)+Y))) = a5
	cI = r + Y
	*(*int64)(unsafe.Add(a, uint32(X+cI&aD<<(uint(o)%32)+cI&aE<<(uint(o)%32)+Y))) = a5
	cJ = r + 12
	*(*int64)(unsafe.Add(a, uint32(X+cJ&aD<<(uint(o)%32)+cJ&aE<<(uint(o)%32)+Y))) = a5
	cK = cG + -4
	if cK != 0 {
		r = r + 16
		cG = cK
		goto ad
	}
a:
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[324])) = cU
	cV = *(*int32)(unsafe.Add(a, _consts[325]))
	if cV == cU {
		goto w
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[326]))
	cW = gZ << 3
	if cW == gY {
		goto w
	}
	base.MemoryFill(m, cV, int32(0), cW)
w:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[327])) = aJ
	*(*int32)(unsafe.Add(a, _consts[328])) = aJ
	*(*int32)(unsafe.Add(a, _consts[329])) = aJ
	*(*int32)(unsafe.Add(a, _consts[330])) = aJ
	g0 = *(*int32)(unsafe.Add(a, _consts[331]))
	if g0 < 1 {
		goto ae
	}
	cX = 0
	bk = cX
	cY = cX
af:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[332]))
	g3 = *(*int32)(unsafe.Add(a, _consts[333]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+bk)))
	cZ = g2 + g4<<4
	a8 = *(*float64)(unsafe.Add(a, uint32(cZ)))
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	g5 = *(*int32)(unsafe.Add(a, _consts[44]))
	if g5 != 0 {
		goto ag
	}
	Fn2553(m, a8, ab)
	a = m.M
x:
	c1 = cY + 1
	ha = *(*int32)(unsafe.Add(a, _consts[331]))
	if c1 < ha {
		bk = bk + 4
		cY = c1
		goto af
	}
ae:
	c2 = *(*int32)(unsafe.Add(a, _consts[334]))
	if c2 < 1 {
		goto ah
	}
	c3 = 0
	hb = *(*int32)(unsafe.Add(a, _consts[335]))
	bo = c3
	aL = hb
	c4 = c3
	bp = c2
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(aL+bo)))
	if uint64(ao) < 18444492273895866368 {
		bt = aL
		aN = bp
		goto y
	}
	if ao&4398046511104 == 0 {
		goto aj
	}
	c5 = b + 16
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gf = lg
ak:
	E = base.I32_wrap_i64(gf)
	if uint32(E) < 3 {
		bt = aL
		aN = bp
		goto y
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	hc = *(*int32)(unsafe.Add(a, _consts[44]))
	if hc != 0 {
		goto al
	}
	Fn2553(m, a9, E)
	a = m.M
z:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[334]))
	hj = *(*int32)(unsafe.Add(a, _consts[335]))
	bt = hj
	aN = hi
y:
	c7 = c4 + 1
	if c7 < aN {
		bo = bo + 8
		aL = bt
		c4 = c7
		bp = aN
		goto ai
	}
ah:
	hk = *(*int32)(unsafe.Add(a, _consts[336]))
	if hk < 1 {
		goto am
	}
	c8 = 0
	bu = c8
	c9 = c8
an:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[337]))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+bu)))
	ba = base.F64_convert_i32_u(hn)
	bv = 29
	ho = *(*int32)(unsafe.Add(a, _consts[44]))
	if ho != 0 {
		goto ao
	}
	Fn2553(m, ba, bv)
	a = m.M
A:
	da = c9 + 1
	hu = *(*int32)(unsafe.Add(a, _consts[336]))
	if da < hu {
		bu = bu + 4
		c9 = da
		goto an
	}
am:
	hv = m.G0
	af = hv - 16
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	hw = *(*int32)(unsafe.Add(a, _consts[338]))
	if uint32(hw) <= uint32(af+8) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[338])) = af + 8
ap:
	db = *(*int32)(unsafe.Add(a, _consts[27]))
	if db < 1 {
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn2605(m, dc, dc+db*164)
	a = m.M
aq:
	Fn2582(m)
	a = m.M
	Fn1711(m)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, _consts[328]))
	if dd < 1 {
		goto ar
	}
	hx = 0
	de = dd + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = de
	hy = *(*int32)(unsafe.Add(a, _consts[339]))
	df = hy + de<<3
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	hA = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Fn2552(m, hz, hA)
	a = m.M
	goto B
W:
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[316])))
	if uint32(S) <= uint32(z) {
		U = z
		A = S
		goto c
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[340]))
	ch = int32(uint32(z) >> 13)
	ci = gN + ch*12
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	if gO&8 == gM {
		cj = ch
		goto as
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = gP
as:
	ck = 4
	cl = int32(uint32(z) >> (uint(ck) % 32))
	bd = int32(uint32(S) >> (uint(ck) % 32))
	if uint32(bd) <= uint32(cl) {
		U = z
		A = S
		goto c
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[341]))))
	gR = *(*int32)(unsafe.Add(a, _consts[16]))
	T = cl
at:
	cm = int32(uint32(T) >> 1)
	au = gR + cm&2147483392 + cm&224
	lc = *(*int64)(unsafe.Add(a, uint32(au)))
	ce = -1
	cn = T & -64
	co = bd - cn
	if uint32(co) < 64 {
		goto au
	}
	gc = ce
av:
	ld = *(*int64)(unsafe.Add(a, uint32(gQ<<3+33762592+int32(uint32(T-cj<<9&268434944)>>3)&536870904)))
	gd = gc & (int64(-1) << (uint(base.I64_extend_i32_u(T)) % 64)) & ld
	*(*int64)(unsafe.Add(a, uint32(au))) = lc | gd
	le = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = le | gd
	cp = cn + 64
	if uint32(cp) < uint32(bd) {
		T = cp
		goto at
	}
	U = z
	A = S
	goto c
au:
	gc = ce<<(uint(base.I64_extend_i32_u(co))%64) ^ ce
	goto av
u:
	D = int32(uint32(aw) >> 10)
	aF = int32(uint32(int32(uint32(av)>>4)+63) >> 6)
	if uint32(aF) <= uint32(D) {
		goto a
	}
	gX = 0
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	bi = (aF - D) & 3
	if bi == gX {
		bj = D
		goto aw
	}
	cL = 2
	aG = D << (uint(cL) % 32)
	cM = bi << (uint(cL) % 32)
ax:
	cN = 3
	*(*int64)(unsafe.Add(a, uint32(Z+aG&536870880<<(uint(cN)%32)+aG&28<<(uint(cN)%32)+8))) = 0
	cO = cM + -4
	if cO != 0 {
		aG = aG + 4
		cM = cO
		goto ax
	}
	bj = D + bi
aw:
	if 4294967292 < uint32(D-aF) {
		goto a
	}
	s = bj << 2
	cP = aF - bj
ay:
	aH = 536870880
	p = 3
	aI = 28
	aa = 8
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(Z+s&aH<<(uint(p)%32)+s&aI<<(uint(p)%32)+aa))) = a6
	cQ = s + 4
	*(*int64)(unsafe.Add(a, uint32(Z+cQ&aH<<(uint(p)%32)+cQ&aI<<(uint(p)%32)+aa))) = a6
	cR = s + aa
	*(*int64)(unsafe.Add(a, uint32(Z+cR&aH<<(uint(p)%32)+cR&aI<<(uint(p)%32)+aa))) = a6
	cS = s + 12
	*(*int64)(unsafe.Add(a, uint32(Z+cS&aH<<(uint(p)%32)+cS&aI<<(uint(p)%32)+aa))) = a6
	cT = cP + -4
	if cT != 0 {
		s = s + 16
		cP = cT
		goto ay
	}
	goto a
ag:
	aK = base.I32_trunc_sat_f64_s(a8)
	if aK != 0 {
		goto az
	}
	if ab != 4 {
		goto i
	}
az:
	c0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if ab&-129 != 67 {
		goto aA
	}
	if uint32(aK) < uint32(c0) {
		goto i
	}
aA:
	if aK < 1 {
		goto aB
	}
	if !(uint32(aK) < uint32(c0)) {
	}
aB:
	g6 = 0
	bl = *(*int32)(unsafe.Add(a, _consts[45]))
	bm = *(*int32)(unsafe.Add(a, _consts[46]))
	if bm != 16 {
		goto aC
	}
	ac = bl << 4
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47]))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48]))) = ab
	lN = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49]))) = a8
	*(*int32)(unsafe.Add(a, _consts[45])) = (bl + 1) & 15
	Fn2553(m, lN, g8)
	a = m.M
	goto x
i:
	goto x
aC:
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bm + 1
	bn = (bl + bm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[47]))) = g9
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[48]))) = ab
	*(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[49]))) = a8
	goto i
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	gf = int64(uint64(ao)>>43) & 255
	goto ak
al:
	aM = base.I32_trunc_sat_f64_s(a9)
	if aM != 0 {
		goto aD
	}
	if E != 4 {
		goto j
	}
aD:
	c6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if E&-129 != 67 {
		goto aE
	}
	if uint32(aM) < uint32(c6) {
		goto j
	}
aE:
	if aM < 1 {
		goto aF
	}
	if !(uint32(aM) < uint32(c6)) {
	}
aF:
	hd = 0
	bq = *(*int32)(unsafe.Add(a, _consts[45]))
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	if br != 16 {
		goto aG
	}
	ad = bq << 4
	he = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[47]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[48]))) = E
	lO = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[49]))) = a9
	*(*int32)(unsafe.Add(a, _consts[45])) = (bq + 1) & 15
	Fn2553(m, lO, hf)
	a = m.M
	goto z
j:
	goto z
aG:
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = br + 1
	bs = (bq + br) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[47]))) = hg
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[48]))) = E
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[49]))) = a9
	goto j
ao:
	bw = base.I32_trunc_sat_f64_s(ba)
	if bw != 0 {
		goto aH
	}
aI:
	goto A
aH:
	hp = *(*int32)(unsafe.Add(a, _consts[14]))
	if bw < 1 {
		goto aJ
	}
	if !(uint32(bw) < uint32(hp)) {
	}
aJ:
	hq = 0
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	by = *(*int32)(unsafe.Add(a, _consts[46]))
	if by == 16 {
		ae = bx << 4
		hr = 0
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[47]))) = hr
		hs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[48]))) = bv
		lP = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[49]))) = ba
		*(*int32)(unsafe.Add(a, _consts[45])) = (bx + 1) & 15
		Fn2553(m, lP, hs)
		a = m.M
		goto A
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = by + 1
	bz = (bx + by) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[47]))) = ht
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[48]))) = bv
	*(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[49]))) = ba
	goto aI
aK:
	hE = 0
	bb = *(*float64)(unsafe.Add(a, _consts[31]))
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	hF = *(*int32)(unsafe.Add(a, _consts[44]))
	if hF != 0 {
		goto aL
	}
	Fn2553(m, bb, ag)
	a = m.M
C:
	hK = 0
	bc = *(*float64)(unsafe.Add(a, _consts[342]))
	ai = *(*int32)(unsafe.Add(a, _consts[343]))
	hL = *(*int32)(unsafe.Add(a, _consts[44]))
	if hL != 0 {
		goto aM
	}
	Fn2553(m, bc, ai)
	a = m.M
D:
	Fn1707(m)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, _consts[328]))
	if dl < 1 {
		goto aN
	}
	hQ = 0
	dm = dl + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = dm
	hR = *(*int32)(unsafe.Add(a, _consts[339]))
	dn = hR + dm<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dn)))
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	Fn2552(m, hS, hT)
	a = m.M
	goto E
aO:
	m.G0 = af + 16
	goto aK
ar:
	hB = 0
	dg = *(*int32)(unsafe.Add(a, _consts[46]))
	if dg == hB {
		goto aO
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = dg + -1
	dh = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (dh + 1) & 15
	di = dh << 4
	lQ = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[49])))
	hD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[48])))
	Fn2553(m, lQ, hD)
	a = m.M
	goto B
aL:
	aO = base.I32_trunc_sat_f64_s(bb)
	if aO != 0 {
		goto aP
	}
	if ag != 4 {
		goto k
	}
aP:
	dj = *(*int32)(unsafe.Add(a, _consts[14]))
	if ag&-129 != 67 {
		goto aQ
	}
	if uint32(aO) < uint32(dj) {
		goto k
	}
aQ:
	if aO < 1 {
		goto aR
	}
	if !(uint32(aO) < uint32(dj)) {
	}
aR:
	hG = 0
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	bB = *(*int32)(unsafe.Add(a, _consts[46]))
	if bB != 16 {
		goto aS
	}
	ah = bA << 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[47]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48]))) = ag
	lR = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[49]))) = bb
	*(*int32)(unsafe.Add(a, _consts[45])) = (bA + 1) & 15
	Fn2553(m, lR, hI)
	a = m.M
	goto C
k:
	goto C
aS:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bB + 1
	bC = (bA + bB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[47]))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[48]))) = ag
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[49]))) = bb
	goto k
aM:
	aP = base.I32_trunc_sat_f64_s(bc)
	if aP != 0 {
		goto aT
	}
	if ai != 4 {
		goto l
	}
aT:
	dk = *(*int32)(unsafe.Add(a, _consts[14]))
	if ai&-129 != 67 {
		goto aU
	}
	if uint32(aP) < uint32(dk) {
		goto l
	}
aU:
	if aP < 1 {
		goto aV
	}
	if !(uint32(aP) < uint32(dk)) {
	}
aV:
	hM = 0
	bD = *(*int32)(unsafe.Add(a, _consts[45]))
	bE = *(*int32)(unsafe.Add(a, _consts[46]))
	if bE != 16 {
		goto aW
	}
	aj = bD << 4
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48]))) = ai
	lS = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[49]))) = bc
	*(*int32)(unsafe.Add(a, _consts[45])) = (bD + 1) & 15
	Fn2553(m, lS, hO)
	a = m.M
	goto D
l:
	goto D
aW:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bE + 1
	bF = (bD + bE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[47]))) = hP
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[48]))) = ai
	*(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[49]))) = bc
	goto l
aX:
	if l0 == 0 {
		goto aY
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[14]))
	dr = 9
	ds = int32(uint32(hY) >> (uint(dr) % 32))
	dt = ds & 8388600
	hZ = *(*int32)(unsafe.Add(a, _consts[319]))
	bG = int32(uint32(hZ) >> (uint(dr) % 32))
	if uint32(bG) <= uint32(dt) {
		goto F
	}
	aQ = dt
aZ:
	h0 = *(*int32)(unsafe.Add(a, _consts[15]))
	lh = *(*int64)(unsafe.Add(a, uint32(h0+aQ)))
	if lh == 0 {
		goto G
	}
	bH = 0
a0:
	ak = bH | aQ
	if uint32(ak) < uint32(ds) {
		goto d
	}
	if uint32(bG) <= uint32(ak) {
		goto d
	}
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[15]))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+ak))))
	if h3 == h1 {
		goto d
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[344])) = h4
	Fn2607(m, ak)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, _consts[328]))
	if du < 1 {
		goto a1
	}
	h5 = 0
	dv = du + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = dv
	h6 = *(*int32)(unsafe.Add(a, _consts[339]))
	dw = h6 + dv<<3
	h7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn2552(m, h7, h8)
	a = m.M
	goto H
aN:
	hU = 0
	do = *(*int32)(unsafe.Add(a, _consts[46]))
	if do == hU {
		goto aX
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = do + -1
	dp = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (dp + 1) & 15
	dq = dp << 4
	lT = *(*float64)(unsafe.Add(a, uint32(dq)+uint32(_consts[49])))
	hW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[48])))
	Fn2553(m, lT, hW)
	a = m.M
	goto E
b:
	ga = 0
	lM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[345])) = lM
	base.MemoryFill(m, int32(33844880), ga, int32(672))
	*(*int64)(unsafe.Add(a, _consts[317])) = 0
	*(*int32)(unsafe.Add(a, _consts[318])) = ga
	goto t
I:
	k8 = 0
	lL = *(*int64)(unsafe.Add(a, _consts[320]))
	*(*int64)(unsafe.Add(a, _consts[320])) = lL + gC
	*(*int32)(unsafe.Add(a, _consts[346])) = k8
	f4 = *(*int32)(unsafe.Add(a, _consts[319]))
	f5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(f4) <= uint32(f5) {
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[347]))
	cb = f4
	cc = k9
a2:
	f6 = int32(uint32(cb)>>13) + -1
	gD = int64(1) << (uint(base.I64_extend_i32_u(f6)) % 64)
	f7 = int32(uint32(f6)>>3) & 536870904
	gE = *(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[348])))
	if gD&gE == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[348]))) = gE & (gD ^ -1)
	if cc != 0 {
		goto a3
	}
	f9 = 0
a4:
	cd = cb + -8192
	*(*int32)(unsafe.Add(a, _consts[319])) = cd
	if uint32(f5) < uint32(cd) {
		cb = cd
		cc = f9
		goto a2
	}
	goto b
a5:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gC = lK
	goto I
aY:
	jr = 0
	js = *(*int32)(unsafe.Add(a, _consts[9]))
	jt = *(*int32)(unsafe.Add(a, _consts[349]))
	Fn2590(m, js, jt)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[350]))
	Fn2574(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[351]))
	Fn2574(m, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[352]))
	Fn2574(m, jw)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[353]))
	Fn2594(m, jx)
	a = m.M
	Fn1001(m)
	a = m.M
	jy = m.G0
	f = jy - 32
	m.G0 = f
	jz = Fn2598(m)
	a = m.M
	jA = Fn1709(m)
	a = m.M
	if jz|jA == 0 {
		goto J
	}
m:
	ey = *(*int32)(unsafe.Add(a, _consts[328]))
	if ey < 1 {
		goto a6
	}
	jB = 0
	ez = ey + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = ez
	jC = *(*int32)(unsafe.Add(a, _consts[339]))
	eA = jC + ez<<3
	jD = *(*int32)(unsafe.Add(a, uint32(eA)))
	jE = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Fn2552(m, jD, jE)
	a = m.M
	goto m
a7:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[9]))
	ii = *(*int32)(unsafe.Add(a, _consts[349]))
	Fn2590(m, ih, ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[350]))
	Fn2574(m, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[351]))
	Fn2574(m, ik)
	a = m.M
	il = *(*int32)(unsafe.Add(a, _consts[352]))
	Fn2574(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[353]))
	Fn2594(m, im)
	a = m.M
	Fn1001(m)
	a = m.M
	in = m.G0
	e = in - 32
	m.G0 = e
	io = Fn2598(m)
	a = m.M
	ip = Fn1709(m)
	a = m.M
	if io|ip == 0 {
		goto K
	}
n:
	dC = *(*int32)(unsafe.Add(a, _consts[328]))
	if dC < 1 {
		goto a8
	}
	iq = 0
	dD = dC + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = dD
	ir = *(*int32)(unsafe.Add(a, _consts[339]))
	dE = ir + dD<<3
	is = *(*int32)(unsafe.Add(a, uint32(dE)))
	it = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Fn2552(m, is, it)
	a = m.M
	goto n
F:
	goto a7
G:
	dB = aQ + 8
	if uint32(dB) < uint32(bG) {
		aQ = dB
		goto aZ
	}
	goto F
d:
	dA = bH + 1
	if dA != 8 {
		bH = dA
		goto a0
	}
	goto G
a9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[15]))
	ie = *(*int32)(unsafe.Add(a, _consts[344]))
	*(*uint8)(unsafe.Add(a, uint32(id+ak))) = uint8(ie)
	goto d
a1:
	h9 = 0
	dx = *(*int32)(unsafe.Add(a, _consts[46]))
	if dx == h9 {
		goto a9
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = dx + -1
	dy = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (dy + 1) & 15
	dz = dy << 4
	lU = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
	ib = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[48])))
	Fn2553(m, lU, ib)
	a = m.M
	goto H
o:
	dM = *(*int32)(unsafe.Add(a, _consts[328]))
	if dM < 1 {
		goto ba
	}
	iD = 0
	dN = dM + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = dN
	iE = *(*int32)(unsafe.Add(a, _consts[339]))
	dO = iE + dN<<3
	iF = *(*int32)(unsafe.Add(a, uint32(dO)))
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Fn2552(m, iF, iG)
	a = m.M
	goto o
K:
	Fn2599(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[329]))
	if dI < 1 {
		goto bb
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[354]))
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = iz
	dJ = dI
bc:
	iB = *(*int32)(unsafe.Add(a, uint32(bI)))
	dK = iA + iB
	P = *(*int64)(unsafe.Add(a, uint32(dK)))
	if 18444492273895866367 < uint64(P) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
L:
	li = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = lj
	iC = Fn2597(m, e)
	a = m.M
	if iC != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(dK))) = -2251799813685248
be:
	dL = dJ + -1
	if dL != 0 {
		bI = bI + 4
		dJ = dL
		goto bc
	}
bb:
	Fn2602(m)
	a = m.M
	Fn1710(m)
	a = m.M
	m.G0 = e + 32
	goto o
a8:
	dF = *(*int32)(unsafe.Add(a, _consts[46]))
	if dF != 0 {
		goto bf
	}
	iu = Fn2598(m)
	a = m.M
	iv = Fn1709(m)
	a = m.M
	if iu|iv == 0 {
		goto K
	}
	goto n
bf:
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = dF + -1
	dG = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (dG + 1) & 15
	dH = dG << 4
	lV = *(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[49])))
	ix = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[48])))
	Fn2553(m, lV, ix)
	a = m.M
	goto n
bd:
	if P&4398046511104 != 0 {
		Fn2519(m, e+16, P)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto L
bg:
	Fn1004(m)
	a = m.M
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	iK = *(*int32)(unsafe.Add(a, _consts[346]))
	if iK < 1 {
		gC = cf
		goto I
	}
	dS = 0
	bJ = dS
	dT = dS
bh:
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[355]))
	iN = *(*int32)(unsafe.Add(a, _consts[356]))
	d = *(*int32)(unsafe.Add(a, uint32(iN+bJ)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iM+d))))
	switch iO + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
M:
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[340]))
	ew = jn + d*12
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+2)))
	jp = jo & 254
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(jp)
	ex = dT + 1
	jq = *(*int32)(unsafe.Add(a, _consts[346]))
	if jq <= ex {
		goto a5
	}
	bJ = bJ + 4
	dT = ex
	goto bh
ba:
	iH = 0
	dP = *(*int32)(unsafe.Add(a, _consts[46]))
	if dP == iH {
		goto bg
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = dP + -1
	dQ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (dQ + 1) & 15
	dR = dQ << 4
	lW = *(*float64)(unsafe.Add(a, uint32(dR)+uint32(_consts[49])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[48])))
	Fn2553(m, lW, iJ)
	a = m.M
	goto o
bj:
	em = 8
	en = b + em
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[16]))
	H = i9 + d<<(uint(em)%32)&134217472
	gk = *(*int64)(unsafe.Add(a, uint32(H)+16))
	gl = gk & 1
	ja = *(*int32)(unsafe.Add(a, _consts[340]))
	eo = ja + d*12
	h = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if base.I32_wrap_i64(gl) != 0 {
		goto bk
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lo + base.I64_extend_i32_u(h)<<13
N:
	goto M
bi:
	dU = 1
	dV = b + 8
	iP = 0
	dW = *(*int32)(unsafe.Add(a, _consts[340]))
	g = dW + d*12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[357]))))
	dX = k << 3
	if uint32(dU) < uint32(dX) {
		goto bl
	}
	dY = dU
bm:
	iQ = *(*int32)(unsafe.Add(a, _consts[16]))
	gg = int64(*(*uint16)(unsafe.Add(a, uint32(g))))
	dZ = iP
	F = iQ + d<<8
	d0 = dY
bn:
	lk = *(*int64)(unsafe.Add(a, uint32(F)))
	d1 = F + 16
	gh = *(*int64)(unsafe.Add(a, uint32(d1)))
	d2 = F + 8
	gi = *(*int64)(unsafe.Add(a, uint32(d2)))
	ll = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = base.I64_popcnt(gh&gi)*gg + ll
	*(*int64)(unsafe.Add(a, uint32(d2))) = 0
	gj = lk & (gi | (gh ^ -1))
	*(*int64)(unsafe.Add(a, uint32(F))) = gj
	*(*int64)(unsafe.Add(a, uint32(d1))) = 0
	aS = dZ + base.I32_wrap_i64(base.I64_popcnt(gj))
	d3 = d0 + -1
	if d3 != 0 {
		dZ = aS
		F = F + 32
		d0 = d3
		goto bn
	}
	if aS != 0 {
		goto bo
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if iR&4 == 0 {
		goto p
	}
	d4 = aR << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[358])))
	if d5 == 0 {
		goto p
	}
	d6 = d5 + -1
	if d6 != d {
		goto bp
	}
	eb = d4 + 33845552
bq:
	iS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = iS
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
p:
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bK)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bK)
	ec = 3
	ed = k & ec
	if uint32((k+-1)&255) < uint32(ec) {
		ee = bK
		goto br
	}
	G = 0
bs:
	aT = 0
	iT = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(iT+d+G))) = uint8(aT)
	iU = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(iU+d+G+1))) = uint8(aT)
	iV = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(iV+d+G+2))) = uint8(aT)
	iW = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(iW+d+G+3))) = uint8(aT)
	bL = G + 4
	if k&252 != bL {
		G = bL
		goto bs
	}
	if ed == 0 {
		goto bt
	}
	ee = bL
br:
	ef = ed
	bM = ee + d
bu:
	iX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(iY+bM))) = uint8(iX)
	eg = ef + -1
	if eg != 0 {
		ef = eg
		bM = bM + 1
		goto bu
	}
bt:
	if 15 <= uint32((k+-2)&255) {
		goto O
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[359]))))
	if 7 < uint32(bN) {
		goto O
	}
	iZ = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[359]))) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(k<<5+bN<<2)+uint32(_consts[360]))) = d
bv:
	goto M
bl:
	dY = dX
	goto bm
e:
	goto bv
bo:
	i4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(i4)
	ln = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ln + base.I64_extend_i32_u(aS)*gg
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[361]))))
	if uint32(i5) <= uint32(aS) {
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ek&4 != 0 {
		goto e
	}
	el = aR << 2
	i6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i6
	i7 = ek | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[358]))) = d + 1
	goto e
bp:
	d7 = d6
bw:
	d8 = dW + d7*12
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if d9 == 0 {
		goto p
	}
	ea = d9 + -1
	if ea != d {
		d7 = ea
		goto bw
	}
	eb = d8 + 8
	goto bq
O:
	t = d
	eh = k
bx:
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(i1+t))) = uint8(i0)
	ei = int32(uint32(t)>>3) & 536870904
	lm = *(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[348]))) = int64(1)<<(uint(base.I64_extend_i32_u(t))%64) | lm
	i2 = *(*int32)(unsafe.Add(a, _consts[347]))
	*(*int32)(unsafe.Add(a, _consts[347])) = i2 + 1
	i3 = *(*int32)(unsafe.Add(a, _consts[362]))
	if uint32(i3) <= uint32(t) {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[362])) = t
by:
	ej = eh + -1
	if ej != 0 {
		t = t + 1
		eh = ej
		goto bx
	}
	goto e
bk:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = gk & -2
	gm = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if base.I32_wrap_i64(gm)&1 != 0 {
		goto bz
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(eo)+2)) = uint8(bO)
	lp = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = lp & -2
	if h == bO {
		goto f
	}
	ep = h & 3
	if uint32(h) < 4 {
		eq = bO
		goto bA
	}
	I = 0
bB:
	aU = 0
	jb = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(jb+d+I))) = uint8(aU)
	jc = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(jc+d+I+1))) = uint8(aU)
	jd = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(jd+d+I+2))) = uint8(aU)
	je = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(je+d+I+3))) = uint8(aU)
	bP = I + 4
	if h&-4 != bP {
		I = bP
		goto bB
	}
	if ep == 0 {
		goto bC
	}
	eq = bP
bA:
	bQ = eq + d
	er = ep
bD:
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(jg+bQ))) = uint8(jf)
	es = er + -1
	if es != 0 {
		bQ = bQ + 1
		er = es
		goto bD
	}
bC:
	if 15 <= uint32(h+-2) {
		goto P
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[359]))))
	if 7 < uint32(bR) {
		goto P
	}
	jh = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[359]))) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(h<<5+bR<<2)+uint32(_consts[360]))) = d
	goto N
f:
	goto N
bz:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gm & -2
	lr = *(*int64)(unsafe.Add(a, uint32(b)))
	gn = base.I64_extend_i32_u(h) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = lr + gn
	if gl == 0 {
		goto f
	}
	ls = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(en))) = ls + gn
	goto f
P:
	u = d
	et = h
bE:
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(jj+u))) = uint8(ji)
	eu = int32(uint32(u)>>3) & 536870904
	lq = *(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[348]))) = int64(1)<<(uint(base.I64_extend_i32_u(u))%64) | lq
	jk = *(*int32)(unsafe.Add(a, _consts[347]))
	*(*int32)(unsafe.Add(a, _consts[347])) = jk + 1
	jl = *(*int32)(unsafe.Add(a, _consts[362]))
	if uint32(jl) <= uint32(u) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[362])) = u
bF:
	ev = et + -1
	if ev != 0 {
		u = u + 1
		et = ev
		goto bE
	}
	goto f
q:
	eI = *(*int32)(unsafe.Add(a, _consts[328]))
	if eI < 1 {
		goto bG
	}
	jO = 0
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, _consts[328])) = eJ
	jP = *(*int32)(unsafe.Add(a, _consts[339]))
	eK = jP + eJ<<3
	jQ = *(*int32)(unsafe.Add(a, uint32(eK)))
	jR = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	Fn2552(m, jQ, jR)
	a = m.M
	goto q
J:
	Fn2599(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[329]))
	if eE < 1 {
		goto bH
	}
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[354]))
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = jK
	eF = eE
bI:
	jM = *(*int32)(unsafe.Add(a, uint32(bS)))
	eG = jL + jM
	Q = *(*int64)(unsafe.Add(a, uint32(eG)))
	if 18444492273895866367 < uint64(Q) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
Q:
	lt = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = lu
	jN = Fn2597(m, f)
	a = m.M
	if jN != 0 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(eG))) = -2251799813685248
bK:
	eH = eF + -1
	if eH != 0 {
		bS = bS + 4
		eF = eH
		goto bI
	}
bH:
	Fn2602(m)
	a = m.M
	Fn1710(m)
	a = m.M
	m.G0 = f + 32
	goto q
a6:
	eB = *(*int32)(unsafe.Add(a, _consts[46]))
	if eB != 0 {
		goto bL
	}
	jF = Fn2598(m)
	a = m.M
	jG = Fn1709(m)
	a = m.M
	if jF|jG == 0 {
		goto J
	}
	goto m
bL:
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = eB + -1
	eC = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (eC + 1) & 15
	eD = eC << 4
	lX = *(*float64)(unsafe.Add(a, uint32(eD)+uint32(_consts[49])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[48])))
	Fn2553(m, lX, jI)
	a = m.M
	goto m
bJ:
	if Q&4398046511104 != 0 {
		Fn2519(m, f+16, Q)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto Q
bM:
	Fn1004(m)
	a = m.M
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	aV = *(*int32)(unsafe.Add(a, _consts[346]))
	if aV < 1 {
		goto R
	}
	eO = aV & 3
	jV = 0
	eP = *(*int32)(unsafe.Add(a, _consts[356]))
	al = *(*int32)(unsafe.Add(a, _consts[340]))
	if uint32(aV) < 4 {
		eW = jV
		goto bN
	}
	J = eP
	eQ = 0
bO:
	jW = *(*int32)(unsafe.Add(a, uint32(J)))
	am = 12
	eR = al + jW*am
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+2)))
	aW = 254
	jY = jX & aW
	*(*uint8)(unsafe.Add(a, uint32(eR)+2)) = uint8(jY)
	eS = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(J+eS)))
	eT = al + jZ*am
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+2)))
	j1 = j0 & aW
	*(*uint8)(unsafe.Add(a, uint32(eT)+2)) = uint8(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	eU = al + j2*am
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+2)))
	j4 = j3 & aW
	*(*uint8)(unsafe.Add(a, uint32(eU)+2)) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(J+am)))
	eV = al + j5*am
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+2)))
	j7 = j6 & aW
	*(*uint8)(unsafe.Add(a, uint32(eV)+2)) = uint8(j7)
	bT = eQ + eS
	if aV&2147483644 != bT {
		J = J + 16
		eQ = bT
		goto bO
	}
	if eO == 0 {
		goto R
	}
	eW = bT
bN:
	bU = eP + eW<<2
	eX = eO
bP:
	j8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	eY = al + j8*12
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+2)))
	ka = j9 & 254
	*(*uint8)(unsafe.Add(a, uint32(eY)+2)) = uint8(ka)
	eZ = eX + -1
	if eZ != 0 {
		bU = bU + 4
		eX = eZ
		goto bP
	}
R:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[346])) = e0
	kb = *(*int32)(unsafe.Add(a, _consts[340]))
	bV = e0
bQ:
	e1 = bV << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[358])))
	if e2 == 0 {
		goto bR
	}
	e3 = e2
bS:
	e4 = kb + e3*12
	e5 = e4 + -10
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	kd = kc & 251
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(kd)
	e6 = *(*int32)(unsafe.Add(a, uint32(e4+-4)))
	if e6 != 0 {
		e3 = e6
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[358]))) = 0
	e7 = bV + 1
	if e7 != 56 {
		bV = e7
		goto bQ
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[14]))
	e8 = 13
	bW = int32(uint32(kf) >> (uint(e8) % 32))
	kg = *(*int32)(unsafe.Add(a, _consts[319]))
	e9 = int32(uint32(kg) >> (uint(e8) % 32))
	if uint32(e9) <= uint32(bW) {
		ap = 0
		goto bT
	}
	c = bW
	bX = bW*12 | 2
bU:
	kh = *(*int32)(unsafe.Add(a, _consts[355]))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh+c))))
	switch ki + -1 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
r:
	fM = c + 1
	if e9 != fM {
		c = fM
		bX = bX + 12
		goto bU
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)))
	ap = lE
bT:
	kS = 0
	*(*int64)(unsafe.Add(a, _consts[363])) = ap
	fN = 16
	b6 = b + fN
	kT = m.G0
	a1 = kT - fN
	m.G0 = a1
	kU = *(*int32)(unsafe.Add(a, _consts[364]))
	fO = Fn1078(m, kU, 1, a1+8)
	a = m.M
	if fO == kS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[365])) = fO
bY:
	m.G0 = a1 + 16
	lG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kW = base.I32_div_s(kV, int32(1000000))
	a7 = base.I64_div_s(lG*1000+base.I64_extend_i32_s(kW), int64(125))
	a2 = base.I32_wrap_i64(a7) & 7 << 3
	lH = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[366])))
	if a7 != lH {
		goto bZ
	}
	lI = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[367])))
	if uint64(lI) <= uint64(ap) {
		goto b0
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[367]))) = ap
b0:
	kX = 0
	*(*int64)(unsafe.Add(a, _consts[368])) = a7
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[366]))) = a7
	*(*int64)(unsafe.Add(a, _consts[369])) = ap
	kY = *(*int32)(unsafe.Add(a, _consts[319]))
	fP = *(*int32)(unsafe.Add(a, _consts[14]))
	fQ = int32(uint32(kY-fP)>>9) + 1
	if fQ == kX {
		goto b1
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[15]))
	base.MemoryFill(m, k0+int32(uint32(fP)>>9), kZ, fQ)
b1:
	x = 2
b2:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[359]))))
	if fR == 0 {
		goto b3
	}
	fS = fR
b4:
	fT = fS + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[359]))) = uint8(fT)
	k1 = *(*int32)(unsafe.Add(a, uint32(x<<5+33844336+fT&255<<2)))
	b7 = 0
b5:
	an = k1 + b7
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(an+k3))) = uint8(k2)
	fU = int32(uint32(an)>>3) & 536870904
	lJ = *(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[348]))) = int64(1)<<(uint(base.I64_extend_i32_u(an))%64) | lJ
	k4 = *(*int32)(unsafe.Add(a, _consts[347]))
	*(*int32)(unsafe.Add(a, _consts[347])) = k4 + 1
	k5 = *(*int32)(unsafe.Add(a, _consts[362]))
	if uint32(k5) <= uint32(an) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[362])) = an
b6:
	fV = b7 + 1
	if x != fV {
		b7 = fV
		goto b5
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[359]))))
	if fW != 0 {
		fS = fW
		goto b4
	}
b3:
	fX = x + 1
	if fX != 17 {
		x = fX
		goto b2
	}
	k6 = 0
	fY = *(*int32)(unsafe.Add(a, _consts[319]))
	fZ = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(fY) <= uint32(fZ) {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[347]))
	b8 = fY
	b9 = k7
b7:
	f0 = int32(uint32(b8)>>13) + -1
	gA = int64(1) << (uint(base.I64_extend_i32_u(f0)) % 64)
	f1 = int32(uint32(f0)>>3) & 536870904
	gB = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[348])))
	if gA&gB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[348]))) = gB & (gA ^ -1)
	if b9 != 0 {
		goto b8
	}
	f3 = 0
b9:
	ca = b8 + -8192
	*(*int32)(unsafe.Add(a, _consts[319])) = ca
	if uint32(ca) <= uint32(fZ) {
		goto b
	}
	b8 = ca
	b9 = f3
	goto b7
bG:
	jS = 0
	eL = *(*int32)(unsafe.Add(a, _consts[46]))
	if eL == jS {
		goto bM
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = eL + -1
	eM = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (eM + 1) & 15
	eN = eM << 4
	lY = *(*float64)(unsafe.Add(a, uint32(eN)+uint32(_consts[49])))
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[48])))
	Fn2553(m, lY, jU)
	a = m.M
	goto q
bW:
	kE = 0
	fC = 8
	fD = b + fC
	kF = *(*int32)(unsafe.Add(a, _consts[16]))
	N = kF + c<<(uint(fC)%32)&134217472
	gu = *(*int64)(unsafe.Add(a, uint32(N)+16))
	kG = *(*int32)(unsafe.Add(a, _consts[340]))
	fE = kG + c*12
	j = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gu & -2
	gv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if base.I32_wrap_i64(gv)&1 != 0 {
		goto ca
	}
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(fE)+2)) = uint8(b2)
	lA = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = lA & -2
	if j == b2 {
		goto g
	}
	fF = j & 3
	if uint32(j) < 4 {
		fG = b2
		goto cb
	}
	O = 0
cc:
	a0 = 0
	kH = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kH+c+O))) = uint8(a0)
	kI = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kI+c+O+1))) = uint8(a0)
	kJ = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kJ+c+O+2))) = uint8(a0)
	kK = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kK+c+O+3))) = uint8(a0)
	b3 = O + 4
	if j&-4 != b3 {
		O = b3
		goto cc
	}
	if fF == 0 {
		goto cd
	}
	fG = b3
cb:
	b4 = fG + c
	fH = fF
ce:
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kM+b4))) = uint8(kL)
	fI = fH + -1
	if fI != 0 {
		b4 = b4 + 1
		fH = fI
		goto ce
	}
cd:
	if 15 <= uint32(j+-2) {
		goto S
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[359]))))
	if 7 < uint32(b5) {
		goto S
	}
	kN = b5 + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[359]))) = uint8(kN)
	*(*int32)(unsafe.Add(a, uint32(j<<5+b5<<2)+uint32(_consts[360]))) = c
cf:
	goto r
bV:
	kj = *(*int32)(unsafe.Add(a, _consts[340]))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+bX))))
	if kk&8 != 0 {
		goto r
	}
	kl = 0
	fa = b + 8
	fb = *(*int32)(unsafe.Add(a, _consts[340]))
	i = fb + c*12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[357]))))
	fc = l << 3
	fd = 1
	if uint32(fd) < uint32(fc) {
		goto cg
	}
	fe = fd
ch:
	km = *(*int32)(unsafe.Add(a, _consts[16]))
	gq = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
	ff = kl
	K = km + c<<8
	fg = fe
ci:
	lv = *(*int64)(unsafe.Add(a, uint32(K)))
	fh = K + 16
	lw = *(*int64)(unsafe.Add(a, uint32(fh)))
	fi = K + 8
	gr = *(*int64)(unsafe.Add(a, uint32(fi)))
	lx = *(*int64)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(fa))) = base.I64_popcnt(lw&gr)*gq + lx
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(fi))) = gs
	gt = lv & (gr | gs)
	*(*int64)(unsafe.Add(a, uint32(K))) = gt
	*(*int64)(unsafe.Add(a, uint32(fh))) = 0
	aY = ff + base.I32_wrap_i64(base.I64_popcnt(gt))
	fj = fg + -1
	if fj != 0 {
		ff = aY
		K = K + 32
		fg = fj
		goto ci
	}
	if aY != 0 {
		goto cj
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if kn&4 == 0 {
		goto s
	}
	fk = aX << 2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[358])))
	if fl == 0 {
		goto s
	}
	fm = fl + -1
	if fm != c {
		goto ck
	}
	fr = fk + 33845552
cl:
	ko = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ko
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
s:
	bY = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bY)
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bY)
	fs = 3
	ft = l & fs
	if uint32((l+-1)&255) < uint32(fs) {
		fu = bY
		goto cm
	}
	L = 0
cn:
	aZ = 0
	kp = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kp+c+L))) = uint8(aZ)
	kq = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kq+c+L+1))) = uint8(aZ)
	kr = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kr+c+L+2))) = uint8(aZ)
	ks = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(ks+c+L+3))) = uint8(aZ)
	bZ = L + 4
	if l&252 != bZ {
		L = bZ
		goto cn
	}
	if ft == 0 {
		goto co
	}
	fu = bZ
cm:
	fv = ft
	b0 = fu + c
cp:
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(ku+b0))) = uint8(kt)
	fw = fv + -1
	if fw != 0 {
		fv = fw
		b0 = b0 + 1
		goto cp
	}
co:
	if 15 <= uint32((l+-2)&255) {
		goto T
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[359]))))
	if 7 < uint32(b1) {
		goto T
	}
	kv = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[359]))) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(l<<5+b1<<2)+uint32(_consts[360]))) = c
cq:
	goto r
cg:
	fe = fc
	goto ch
h:
	goto cq
cj:
	kA = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(kA)
	lz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lz + base.I64_extend_i32_u(aY)*gq
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[361]))))
	if uint32(kB) <= uint32(aY) {
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fA&4 != 0 {
		goto h
	}
	fB = aX << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = kC
	kD = fA | 4
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(kD)
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[358]))) = c + 1
	goto h
ck:
	fn = fm
cr:
	fo = fb + fn*12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if fp == 0 {
		goto s
	}
	fq = fp + -1
	if fq != c {
		fn = fq
		goto cr
	}
	fr = fo + 8
	goto cl
T:
	v = c
	fx = l
cs:
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kx+v))) = uint8(kw)
	fy = int32(uint32(v)>>3) & 536870904
	ly = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[348]))) = int64(1)<<(uint(base.I64_extend_i32_u(v))%64) | ly
	ky = *(*int32)(unsafe.Add(a, _consts[347]))
	*(*int32)(unsafe.Add(a, _consts[347])) = ky + 1
	kz = *(*int32)(unsafe.Add(a, _consts[362]))
	if uint32(kz) <= uint32(v) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[362])) = v
ct:
	fz = fx + -1
	if fz != 0 {
		v = v + 1
		fx = fz
		goto cs
	}
	goto h
g:
	goto cf
ca:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gv & -2
	lC = *(*int64)(unsafe.Add(a, uint32(b)))
	gw = base.I64_extend_i32_u(j) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = lC + gw
	if gu&1 == 0 {
		goto g
	}
	lD = *(*int64)(unsafe.Add(a, uint32(fD)))
	*(*int64)(unsafe.Add(a, uint32(fD))) = lD + gw
	goto g
S:
	w = c
	fJ = j
cu:
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[355]))
	*(*uint8)(unsafe.Add(a, uint32(kP+w))) = uint8(kO)
	fK = int32(uint32(w)>>3) & 536870904
	lB = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[348]))) = int64(1)<<(uint(base.I64_extend_i32_u(w))%64) | lB
	kQ = *(*int32)(unsafe.Add(a, _consts[347]))
	*(*int32)(unsafe.Add(a, _consts[347])) = kQ + 1
	kR = *(*int32)(unsafe.Add(a, _consts[362]))
	if uint32(kR) <= uint32(w) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[362])) = w
cv:
	fL = fJ + -1
	if fL != 0 {
		w = w + 1
		fJ = fL
		goto cu
	}
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = 0
	gx = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	gy = 1000000000
	gz = base.I64_div_u_s(gx, gy)
	*(*int64)(unsafe.Add(a, uint32(b6))) = gz
	lF = gx - gz*gy
	*(*uint32)(unsafe.Add(a, uint32(b6)+8)) = uint32(lF)
	goto bY
b8:
	f2 = b9 + -1
	*(*int32)(unsafe.Add(a, _consts[347])) = f2
	f3 = f2
	goto b9
a3:
	f8 = cc + -1
	*(*int32)(unsafe.Add(a, _consts[347])) = f8
	f9 = f8
	goto a4
}
