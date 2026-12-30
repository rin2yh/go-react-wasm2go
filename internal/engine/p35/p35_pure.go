package p35

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p34"
	"math"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, r, s int32
	var t, am, an, ao, ap, aq, u, ar, as, at, au, av, aw, ax, ay, az int32
	var v, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX, aY, aZ, y, a0, a1 int32
	var c, a2, a3, a4, a5, a6, a7, a8, a9, ba, n, o, bb, bc, bd, be int64
	var bf, bg, bh, bi, z, bj, bk, bl, bm, bn, bo, A, bp, bq, br, bs int64
	var bt, B, bu, e, bv, bw, bx, by, bz, bA, bB, bC, C, D, f, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, E, F, g, bL, bM, bN, bO, bP, bQ int64
	var G, H, bR, bS, bT, bU, I, k, J, bV, bW, bX, bY, bZ, b0, K int64
	var b1, b2, h, b3, b4, b5, b6, b7, b8, l, L, b9, ca, cb, cc, p int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, i, co, cp, cq, cr int64
	var cs, ct, cu, cv, d, N, cw, cx, cy, cz, cA, cB, O int64
	var cC, P, Q, j, R, q, S, cD, cE, T, U, V, W, X, Y float64
	Z = m.G0
	b = Z - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+1376)) < 131073 {
		goto e
	}
	Fn936(m, b+1376)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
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
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
	Fn2647(m, b+1152, b+912, 87808, 1350224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if a4 != 1 {
		goto f
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(cC, float64(30)) != 0 {
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a6
	Fn2647(m, b+1344, b+896, 87880, 1350296)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ba
	Fn2647(m, b+1152, b+880, 88000, 1350368)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	Fn839(m, b+1312, l2, b+864, b+848)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	Fn2647(m, b+1152, b+832, 30584, 1350440)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	Fn2647(m, b+1264, b+816, 88320, 1350512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(z+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
h:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	Fn2647(m, b+1232, b+768, 95008, 1350656)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = H
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	Fn48(m, b+1296, l2, b+752, b+736)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	aD = Fn2628(m, b+720, 98464, 4)
	a = m.M
	if aD != 0 {
		goto n
	}
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	Fn51(m, b+1136, l2, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(K+-1) {
		goto o
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto i
	}
j:
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ct
	Fn2647(m, b+1152, b+384, 87864, 1352024)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cv
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = Fn2516(m, aW, 6)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	y = aY + aZ
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 580
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	Fn52(m, b+1280, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto p
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
q:
	m.G0 = b + 3424
	return
a:
	return
f:
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn2647(m, b+1152, b+288, 88032, 1352096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bp
	if A == 1 {
		r = b + 1344
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	Fn1034(m, b+1152, b+272)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = b + 1152
r:
	j = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
t:
	if t&33554432 == 0 {
		goto u
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	Fn2647(m, b+1280, b+256, 87864, 1352168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = B
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bu
	if base.I32_wrap_i64(B) != 7 {
		goto v
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cD) == 0 {
		goto b
	}
v:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn2516(m, an, 6)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	u = ap + aq
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 582
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	Fn54(m, b+1152, b+240, l2, b+224, b+208, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn2647(m, b+1152, b+160, 87832, 1352240)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = D
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l5))) = D
w:
	at = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if at != 7 {
		goto x
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cE) == 0 {
		goto b
	}
x:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	Fn54(m, b+1152, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	Fn2647(m, b+1152, b+64, 87832, 1352240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = F
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = F
	goto w
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
	Fn2647(m, b+1232, b+784, 107576, 1350584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto m
l:
	if z == 0 {
		goto h
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	ai = Fn2522(m, b+800)
	a = m.M
	if ai == 0 {
		goto h
	}
	goto g
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		s = 0
		goto y
	}
	R = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), R)), j)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	S = q
A:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
y:
	t = s
	goto t
z:
	S = base.F64_add(q, R)
	goto A
u:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = Fn2516(m, aw, 6)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	v = ay + az
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 581
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn53(m, b+1152, b+48, l2, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
n:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = Fn2516(m, aQ, 6)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	x = aS + aT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 581
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	co = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	Fn53(m, b+1344, b+704, l2, b+688, b+672, b+656)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
i:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = Fn2516(m, aG, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	w = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 581
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	Fn53(m, b+1152, b+544, l2, b+528, b+512, b+496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	Fn2647(m, b+1152, b+480, 88320, 1351880)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	if 1 < uint64(l+-1) {
		goto B
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
k:
	p = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cd
	if 1 < uint64(p+-1) {
		goto C
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto d
	}
	goto b
o:
	if K == 0 {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	aF = Fn2522(m, b+560)
	a = m.M
	if aF == 0 {
		goto j
	}
	goto i
c:
	cb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cc
	goto k
B:
	if l == 0 {
		goto c
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	aM = Fn2522(m, b+464)
	a = m.M
	if aM != 0 {
		goto k
	}
	goto c
d:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ch
	Fn2647(m, b+1200, b+432, 108568, 1351952)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	Fn845(m, b+1152, l2, b+416, b+400)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cn
	goto b
C:
	if p == 0 {
		goto d
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	aN = Fn2522(m, b+448)
	a = m.M
	if aN != 0 {
		goto b
	}
	goto d
p:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto q
}
func Fn77(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aH, b, aI, aJ, O, e, p, P, s, aK, aL, aM, aN, aO, aP, t int32
	var aQ, Q, aR, aS, aT, aU, aV, aW, R, y, S, u, z, aX, T, U int32
	var A, aY, aZ, i, j, B, a0, a1, a2, V, a3, a4, a5, a6, a7, a8 int32
	var C, a9, ba, bb, bc, bd, o, be, d, W, X, bf, D, bg, Y, Z int32
	var aa, k, ab, E, bh, bi, bj, ac, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, ad, bt, ae, bu, af, bv, bw, bx, by, ag, v, ah, bz, w, bA int32
	var bB, bC, bD, bE int32
	var c, bF, bG, ai, bH, bI, bJ, bK, f, l, aj, ak, bL, bM, bN, bO int64
	var bP, bQ, al, bR, bS, bT, bU, bV, bW, q, am, bX, bY, bZ, b0, n int64
	var b1, F, an, b2, b3, G, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ao int64
	var ct, cu, cv, cw, cx, x, ap, cy, cz, aq, H, cA, cB, cC, g, ar int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, h, cP, cQ, as int64
	var at, au, cR, cS, cT, cU, I, cV, cW, cX, cY, cZ, av, aw, c0, c1 int64
	var c2, c3, c4, c5, ax int64
	var c6, c7, ay, az, c8, c9, da, aA, db, r, dc, dd, aB, de, J, df float64
	var aC, aD, dg, K, aE, L, aF, dh, di, N, aG float64
	_, _ = aM, aT
	aH = m.G0
	b = aH - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+848)) < 131073 {
		goto j
	}
	Fn936(m, b+848)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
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
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bG
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	if ai != 7 {
		t = O
		goto g
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	p = base.I32_trunc_sat_f64_u(c6)
	P = e + p
	s = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if s == 0 {
		t = p
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bI
	aK = Fn1191(m, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		t = p
		goto g
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO+s*24)+22)))
	if aP == 0 {
		goto v
	}
	t = p
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	Fn1038(m, b+2896, b+560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	Q = base.I32_trunc_sat_f64_u(c7)
	aR = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	R = O
	y = t
	S = Q
	u = 65536
	z = aR
w:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto x
	}
	T = e + l1
	U = e + y
	A = e + S
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	i = R + e + 9
	j = aY
	B = e
	f = 0
y:
	if u != 65536 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(a0) <= uint32(j) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(a1) <= uint32(j) {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(B+a2)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = l
i:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bM
B:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if u == a5 {
		goto d
	}
	if ai != 7 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a6 == aX {
		goto d
	}
C:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	Fn1556(m, b+688, b+544, b+528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(al+-1) {
		goto D
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+688))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto d
	}
	h = f
b:
	af = j + 1
	if z != af {
		i = i + 12
		j = af
		B = B + 8
		f = h
		goto y
	}
x:
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	Fn2647(m, b+832, b+128, 92912, 1183904)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if as == 0 {
		goto k
	}
	if as != 7 {
		goto E
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(di) == 0 {
		goto k
	}
E:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw == 0 {
		goto F
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn1564(m, b+816, b+112, 92896, b+96, 1183976, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	Fn2647(m, b+2896, b+80, 93944, 1184048)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cV
	ag = e + l1
	N = *(*float64)(unsafe.Add(a, uint32(ag)+1976))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = N
	aG = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if I != 1 {
		goto G
	}
	w = base.B2i32(v == 1) & base.F64_eq(aG, N)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(w)
	if w == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto H
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	Fn1564(m, b+2896, b+32, 93944, b+16, 1184120, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
m:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	Fn47(m, b+2896, l1, b)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		ax = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
		*(*int64)(unsafe.Add(a, uint32(l0))) = ax
		m.G0 = b + 2912
		return
	}
a:
	return
v:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV+s*24)+8))
	R = aW + 8
	y = p
	S = 0
	u = s
	z = aS
	goto w
h:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ak
	goto i
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if a3&4 == 0 {
		h = f
		goto b
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aj == 5 {
		h = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aj
	a4 = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a4)
	goto B
A:
	if l&4398046511104 != 0 {
		V = b + 2896
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
d:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if C == 72 {
		goto I
	}
	if C != 7 {
		goto J
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if y != base.I32_trunc_sat_f64_u(c8) {
		goto c
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if u != a9 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if ba != base.I32_trunc_sat_f64_u(c9) {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+808))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bb != bc {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if bd&1 != 0 {
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	o = b + 768
	be = m.G0
	d = be - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	da = *(*float64)(unsafe.Add(a, uint32(b+448)))
	X = W + base.I32_trunc_sat_f64_u(da)
	bf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = W + bf
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if bg != 0 {
		goto K
	}
	Y = D + j*20
	aA = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if q != 58 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	am = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	Fn2626(m, d+32, d)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = bY
n:
	m.G0 = d + 48
M:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	Fn2647(m, b+2896, b+368, 67040, 1469168)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = df
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ct = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	Fn1715(m, b+2896, b+352, b+336, b+320)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	if 1 < uint64(x+-1) {
		goto N
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
p:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+752))
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aE
	if uint64(H+-1) < 2 {
		L = aE
		goto q
	}
	if H == 0 {
		h = f
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	br = Fn2522(m, b+288)
	a = m.M
	if br != 0 {
		goto r
	}
	h = f
	goto b
D:
	if al == 0 {
		h = f
		goto b
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	a8 = Fn2522(m, b+512)
	a = m.M
	if a8 == 0 {
		h = f
		goto b
	}
	goto d
e:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cm
	goto M
c:
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ci
	Fn1716(m, b+2896, b+432, b+416)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ck
	goto e
J:
	if C&-129 != 67 {
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b8 != 1 {
		goto c
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	Fn1119(m, b+2896, b+400, b+384)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	goto e
I:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if b0 != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_u(r)
O:
	if 2147483646 < uint32(k) {
		goto t
	}
	if base.F64_ne(r, base.F64_convert_i32_u(k)) != 0 {
		goto t
	}
	dc = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = base.I32_trunc_sat_f64_u(dc)
	E = e + ab
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bh) <= uint32(k) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bi) <= uint32(k) {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bj+k<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto P
	}
	G = 1
	J = base.F64_reinterpret_i64(n)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = J
	goto e
K:
	Z = j << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(D+j+Z&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bZ
	db = *(*float64)(unsafe.Add(a, uint32(D+Z+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = db
	goto n
L:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(o))) = aA
	goto n
s:
	if base.F64_gt(r, float64(0)) != 0 {
		goto Q
	}
	aa = 0
R:
	k = aa
	goto O
Q:
	aa = -1
	goto R
t:
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b7
	Fn1716(m, b+752, b+496, b+480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ab)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	Fn1616(m, b+2896, b+464, k)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	de = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	G = b3
	J = de
	goto u
P:
	if n&4398046511104 == 0 {
		goto S
	}
	ac = b + 2896
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	F = b1
	aB = dd
T:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		J = aB
		goto u
	}
	goto f
S:
	F = int64(uint64(n)>>43) & 255
	aB = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto T
r:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cC
	dh = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dh
	if f == 6 {
		goto U
	}
	bs = 0
	ad = Fn2516(m, bs, 6)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = ad + bt
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 701
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ad)
U:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	cL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	Fn901(m, b+2896, b+272, l1, b+256, b+240, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	h = 6
	goto b
q:
	aF = float64(0)
	if base.F64_gt(L, aF)|base.F64_lt(L, aF) != 1 {
		h = f
		goto b
	}
	goto r
o:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if base.B2i32(aq == 0) == 0 {
		goto V
	}
	K = float64(0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = K
	L = K
	goto q
N:
	if x == 0 {
		goto p
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	bq = Fn2522(m, b+304)
	a = m.M
	if bq == 0 {
		goto p
	}
	goto o
V:
	dg = *(*float64)(unsafe.Add(a, uint32(b)+784))
	K = base.F64_convert_i32_u(base.B2i32(aq != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dg) != 0))
	goto W
H:
	Fn2536(m, 42, 67584)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2536(m, 42, 67584)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ah = base.I32_wrap_i64(I)
	if ah&-129 != 67 {
		goto X
	}
	if v&127 == 67 {
		cW = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
		cX = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
		bz = Fn2629(m, b+64, b+48)
		a = m.M
		w = bz
		goto l
	}
X:
	if ah != v {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
		goto m
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(N))
	goto l
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aS, b, aT, aU, K, d, r, aV, aW, aX, aY, aZ, s, t, u, a0 int32
	var a1, a2, a3, L, N, a4, a5, v, w, x, a6, l, O, a7, a8, a9 int32
	var ba, bb, bc, y, z, A, bd, be, bf, bg, bh, P, Q, bi, bj, bk int32
	var bl, bm, bn, R, S, T, B, n, bo, bp, bq, j, o, U, br, V int32
	var bs, C, W, X, bt, bu, Y, bv, bw, D, E, F int32
	var c, Z, aa, bx, by, ab, ac, bz, bA, ad, ae, bB, bC, bD, bE, bF int64
	var bG, bH, bI, af, bJ, bK, bL, bM, G, bN, ag, bO, bP, bQ, bR, ah int64
	var ai, bS, bT, bU, bV, aj, bW, bX, bY, ak, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, al, am int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, an, p, cv, cw int64
	var cx, cy, cz, cA, cB, H, cC, h, cD, cE, ao, ap, cF, cG, cH, cI int64
	var aq, cJ, cK, ar, cL, cM, as, at, au, av, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, aw, ax, cV, cW, cX, cY, cZ, c0, c1, c2, c3, ay, az, aA int64
	var aB, aC, q, aD, aE, aF, aG, c4, c5, c6, c7, e, c8, c9, da, db int64
	var dc, dd, de, df int64
	var k, aH, dg, aI, aJ, aK, aL, dh, di, I, aM, dj, J, aN, dk, dl float64
	var dm, dn, i, do, aO, aP, dp, aQ, aR, dq, f, dr, g, ds float64
	_ = aV
	aS = m.G0
	b = aS - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+1168)) < 131073 {
		goto i
	}
	Fn936(m, b+1168)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
i:
	c = 0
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
	k = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	d = K + l2
	aH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	aV = base.B2i32(r != 1)
	if r != 1 {
		goto v
	}
	if base.F64_eq(aH, float64(0)) != 0 {
		goto j
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = k
	if r != 1 {
		goto w
	}
	if base.F64_eq(aH, float64(5)) != 0 {
		goto j
	}
w:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aW == 0 {
		goto x
	}
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aa
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn1564(m, b+1136, b+80, 90776, b+64, 1143656, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ac
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1564(m, b+1120, b+48, 90792, b+32, 1143728, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ == 0 {
		goto y
	}
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	s = b + 16
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto k
	}
	if t&2147483519 == 67 {
		goto k
	}
	dg = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dg) != 0) != 0 {
		u = s
		goto z
	}
k:
	u = b
z:
	bD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
c:
	m.G0 = b + 3232
	return
a:
	return
d:
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = k
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2592)))
	di = *(*float64)(unsafe.Add(a, uint32(d)+2584))
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = di
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	I = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = I
	aM = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ak != 1 {
		goto A
	}
	if l != 1 {
		goto e
	}
	if base.F64_ne(aM, I) != 0 {
		goto e
	}
l:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b4
B:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b8
	Fn2647(m, b+3216, b+656, 90544, 1261304)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	J = base.F64_convert_i32_u(base.B2i32(a9 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dj) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = J
	aN = float64(0)
	if base.F64_gt(J, aN)|base.F64_lt(J, aN) != 0 {
		goto C
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ca
	Fn2647(m, b+1040, b+640, 90568, 1261376)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.B2i32(cb != 1) | base.F64_ne(dk, float64(-1)))
C:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	Fn444(m, b+1088, l2, b+624, b+608, b+592)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if ci != 1 {
		goto m
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_ne(dl, float64(0)) != 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc == 0 {
		goto D
	}
	al = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	y = b + 576
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto n
	}
	if z&2147483519 == 67 {
		goto n
	}
	dm = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dm) != 0) != 0 {
		A = y
		goto E
	}
n:
	A = b + 560
E:
	cl = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	goto c
x:
	Fn2536(m, 42, 67584)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	Fn2647(m, b+1152, b+800, 90776, 1143800)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bI
	Fn96(m, b+944, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(af+-1) {
		goto F
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto o
	}
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
o:
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	Fn2647(m, b+3216, b+768, 90776, 1261232)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = G
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bN
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if G != 1 {
		goto G
	}
	if ag != 1 {
		goto f
	}
	if base.F64_eq(aL, aK) != 0 {
		goto d
	}
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 == 0 {
		goto H
	}
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bT
	v = b + 720
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w < 6 {
		goto p
	}
	if w&2147483519 == 67 {
		goto p
	}
	dh = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dh) != 0) != 0 {
		x = v
		goto I
	}
p:
	x = b + 704
I:
	bU = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto c
F:
	if af == 0 {
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bK
	a2 = Fn2522(m, b+784)
	a = m.M
	if a2 == 0 {
		goto d
	}
	goto o
G:
	L = base.I32_wrap_i64(ag)
	N = base.I32_wrap_i64(G)
	if N&-129 != 67 {
		goto J
	}
	if L&-129 == 67 {
		goto K
	}
J:
	if N != L {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aL) == base.I32_trunc_sat_f64_u(aK) {
		goto d
	}
	goto f
K:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	a4 = Fn2629(m, b+752, b+736)
	a = m.M
	if a4 != 0 {
		goto d
	}
	goto f
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	goto B
A:
	O = base.I32_wrap_i64(ak)
	if O&-129 != 67 {
		goto L
	}
	if l&127 == 67 {
		goto M
	}
L:
	if O != l {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aM) == base.I32_trunc_sat_f64_u(I) {
		goto l
	}
	goto e
M:
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b2
	a7 = Fn2629(m, b+688, b+672)
	a = m.M
	if a7 == 0 {
		goto e
	}
	goto l
m:
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	Fn86(m, b+3216, l2, b+544, b+528, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = k
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cu
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2336)))
	dn = *(*float64)(unsafe.Add(a, uint32(d)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dn
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	Fn1726(m, b+1072, b+496, b+480)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	Fn101(m, b+3216, l2, b+464, b+448)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	Fn2647(m, b+3216, b+432, 90776, 1261448)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = H
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cC
	i = float64(0)
	h = 7
	if H == 0 {
		g = i
		e = h
		goto b
	}
	if H != 7 {
		goto N
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		g = i
		e = h
		goto b
	}
N:
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	Fn2647(m, b+1136, b+416, 90776, 1261520)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if ap != 1 {
		goto O
	}
	if ao != 1 {
		g = i
		e = h
		goto b
	}
	if base.F64_eq(aO, aP) != 0 {
		goto g
	}
	g = i
	e = h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw == 0 {
		goto P
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	D = b + 112
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto q
	}
	if E&2147483519 == 67 {
		goto q
	}
	ds = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ds) != 0) != 0 {
		F = D
		goto Q
	}
q:
	F = b + 96
Q:
	dc = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	dp = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dp
	if aq != 6 {
		goto R
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cK
	Fn1540(m, b+880, b+288)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(ar+-1) {
		goto S
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto r
	}
s:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	S = 72
	T = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[12]))))
	B = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	bo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	if uint32(bo) <= uint32(n) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13]))) = n + T
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(n)>>4)))) = uint8(S)
	j = n
U:
	o = K + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	U = b + 176
	f = *(*float64)(unsafe.Add(a, uint32(U)))
	ay = *(*int64)(unsafe.Add(a, uint32(U)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto h
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	aA = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aA) {
		goto W
	}
	aB = aA
X:
	q = aB
t:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bu + j
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if q == 0 {
		goto Y
	}
	aD = q
Z:
	*(*int64)(unsafe.Add(a, uint32(Y+bt)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(j)
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aF
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	Fn1171(m, b+1056, b+160, b+144, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
aa:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	g = dr
	e = c7
	goto b
O:
	P = base.I32_wrap_i64(ao)
	Q = base.I32_wrap_i64(ap)
	if Q&-129 != 67 {
		goto ab
	}
	if P&-129 == 67 {
		goto ac
	}
ab:
	if Q != P {
		g = i
		e = h
		goto b
	}
	if base.I32_trunc_sat_f64_u(aO) == base.I32_trunc_sat_f64_u(aP) {
		goto g
	}
	g = i
	e = h
	goto b
ac:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	bi = Fn2629(m, b+400, b+384)
	a = m.M
	if bi == 0 {
		g = i
		e = h
		goto b
	}
	goto g
R:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	Fn2647(m, b+1008, b+368, 69360, 1475216)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn1722(m, b+3216, b+352, b+336, b+320, b+304)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	g = dq
	e = c1
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	Fn2647(m, b+1024, b+256, 69360, 1261592)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	Fn1722(m, b+1056, b+240, b+224, b+208, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto aa
S:
	if ar == 0 {
		goto s
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cM
	bj = Fn2522(m, b+272)
	a = m.M
	if bj == 0 {
		goto s
	}
	goto r
T:
	bq = Fn2538(m, T, S)
	a = m.M
	j = bq
	goto U
h:
	q = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
V:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
ad:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ae:
	q = base.I64_extend_i32_u(X) | -2212217395085312
	goto t
W:
	aB = 9221120237041090560
	goto X
u:
	br = 0
	V = Fn2516(m, br, 4)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	C = V + bs
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(f, float64(0))
	if uint64(aC) < 4294967296 {
		goto af
	}
	W = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W
	X = V
	goto ae
af:
	W = 1
	goto ag
Y:
	aD = -2243003720663040
	goto Z
P:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto c
}
func Fn182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, o, N, O, P, p, f int32
	var q, Q, R, c, r, k, S, T, U, s, V, W, X, l int32
	var d, Y, Z, g, aa, ab, i, ac, ad, n, ae, af, ag, ah, ai, aj int64
	var ak, al, t, am, an, ao, u, e, v, w, ap, aq, ar, as, at, x int64
	var y, au, av, aw int64
	var h, z, j, A, B, ax, C, ay, az, aA, aB float64
	D = m.G0
	b = D - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+320)) < 131073 {
		goto f
	}
	Fn936(m, b+320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn2647(m, b+2368, b+160, 85056, 1347056)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = h
	if 1 < uint64(g+-1) {
		goto l
	}
	z = float64(0)
	if base.F64_gt(h, z)|base.F64_lt(h, z) != 1 {
		goto d
	}
	j = h
	i = g
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = j
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn2647(m, b+288, b+128, 85072, 1347128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ae
	if 1 < uint64(n+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto e
	}
h:
	if i == 1 {
		C = j
		goto n
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn1034(m, b+208, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+208))
	C = ax
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if aj == 1 {
		o = b + 2368
		goto o
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	Fn1034(m, b+192, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = b + 192
o:
	ay = *(*float64)(unsafe.Add(a, uint32(o)))
	N = Fn1393(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(N)
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn2647(m, b+256, b+64, 108104, 1070216)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch p {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 33:
		goto v
	case 67:
		goto i
	default:
	}
	if p == 195 {
		goto i
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665148671816368128
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	V = Fn2628(m, b+32, 2784, 6)
	a = m.M
	if V != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	l = b + 224
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	aB = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_mul(base.F64_mul(C, ay), aB), float64(0.25))
	m.G0 = b + 2384
	return
a:
	return
d:
	j = float64(100)
	i = 1
	goto g
l:
	if g == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	H = Fn2522(m, b+144)
	a = m.M
	if H != 0 {
		j = h
		i = g
		goto g
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4636737291354636288
	goto h
m:
	if n == 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	J = Fn2522(m, b+112)
	a = m.M
	if J != 0 {
		goto h
	}
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4642648265865560064
	goto b
v:
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	f = b + 240
	q = 48
	Q = 0
	R = m.G0
	c = R - q
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*float64)(unsafe.Add(a, uint32(b+q)))
	k = r + base.I32_trunc_sat_f64_u(az)
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S == Q {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if T != 0 {
		goto y
	}
x:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
c:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	s = base.I32_wrap_i64(w)
	if s == 33 {
		goto z
	}
	if s != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
k:
	m.G0 = c + 48
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679409337628622848
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665131079630323712
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4657900691166068736
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679408238116995072
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658340495817179136
	goto b
y:
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(r+U)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn2517(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto k
z:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	aA = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aA))
	goto k
w:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4682165263523643392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn1543(m, b+224, b+16, -42305111)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if au == 1 {
		l = b + 224
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn1034(m, b+208, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = b + 208
	goto j
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cc, b, cd, ce, t, d, cf, cg, ch, ao, ci, cj, ap, aq, v, L int32
	var ck, f, ar, cl, as, N, cm, cn, co, cp, cq, cr, cs, at, ct, au int32
	var av, O, z, cu, cv, cw, cx, A, cy, cz, B, aw, ax, ay, cA, cB int32
	var cC, az, cD, P, aA, aB, cE, aC, cF, Q, aD, aE, cG, cH, cI, aF int32
	var cJ, aG, aH, R, C, cK, cL, cM, cN, D, cO, cP, E, aI, aJ, aK int32
	var h, cQ, cR, aL, cS, cT, o, cU, w, S, aM, T, cV, cW, cX, U int32
	var V, W, cY, cZ, aN, aO, c0, c1, c2, c3, X, u, c4, c5, e, aP int32
	var Y, c6, c7, c8, aQ, c9, da, db, dc, aR, aS, x, Z, dd, g, aT int32
	var de, aU, aa, df, dg, dh, di, dj, dk, dl, aV, dm, aW, aX, ab, F int32
	var dn, do, dp, dq, G, dr, ds, H, aY, aZ, a0, dt, du, dv, a1, dw int32
	var ac, a2, a3, dx, a4, dy, ad, a5, a6, dz, dA, dB, a7, dC, a8, a9 int32
	var ae, I, dD, dE, dF, dG, J, dH, dI, K, ba, bb, bc, i, dJ, dK int32
	var bd, dL, dM, p, dN, y, af, be, ag, dO, dP, dQ, ah, ai, aj, dR int32
	var dS, bf, bg, dT, dU, dV, dW, dX int32
	var c, bh, dY, bi, dZ, d0, d1, d2, bj, d3, bk, bl, bm, q, bn, bo int64
	var bp, bq, d4, d5, d6, d7, d8, d9, ea, eb, br, bs, bt, ak, bu, bv int64
	var bw, al, bx, by, ec, ed, bz, ee, ef, eg, eh, bA, bB, ei, ej, bC int64
	var bD, ek, bE, el, em, en, bF, bG, eo, ep, eq, er, es, et, eu, ev int64
	var bH, r, bI, bJ, ew, ex, ey, ez, eA, bK, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, bL, s, bM, bN, bO, bP, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, bQ, bR, bS, am, bT, bU, bV, an, bW, bX, eS, eT, eU, bY, eV int64
	var eW, eX, bZ, b0, eY, b1, eZ, e0, e1, b2, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, b3 int64
	var fb, b4, b5, fc, fd, j, k, fe, ff, b6, b7, fg, fh, fi, fj, fk float64
	var fl, fm, fn, fo, b8, b9, fp, l, n, fq, fr, ca, cb, fs, ft, fu float64
	var fv, fw, fx, fy float64
	cc = m.G0
	b = cc - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cd-(b+1056)) < 131073 {
		goto f
	}
	Fn936(m, b+1056)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
f:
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
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	d = t + l1
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	fb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dY
	Fn2647(m, b+1024, b+608, 82224, 1176200)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(bi+-1) {
		goto x
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto g
	}
h:
	fm = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = fm
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(X)
	if X != 33 {
		goto y
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ev
	u = b + 672
	c4 = 0
	c5 = m.G0
	e = c5 - 48
	m.G0 = e
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	fn = *(*float64)(unsafe.Add(a, uint32(b+320)))
	Y = aP + base.I32_trunc_sat_f64_u(fn)
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if c6 == c4 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if c7 != 0 {
		goto A
	}
z:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bH
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bH
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bJ
	ew = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ew
	aQ = base.I32_wrap_i64(bJ)
	if aQ == 33 {
		goto B
	}
	if aQ != 6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665131079630323712
i:
	m.G0 = e + 48
	ez = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eA
	c9 = Fn2628(m, b+304, 7648, 8)
	a = m.M
	b9 = base.F64_convert_i32_s(c9)
D:
	if base.F64_eq(b9, float64(0)) != 0 {
		goto c
	}
	fp = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fp
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	eB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eB
	Fn2647(m, b+928, b+288, 82480, 1177640)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	Fn1726(m, b+752, b+272, b+256)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	Fn2647(m, b+912, b+240, 95968, 1177712)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+40))
	n = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	x = b + 656
	Z = b + 224
	dd = m.G0
	g = dd - 48
	m.G0 = g
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aT == 6 {
		goto E
	}
	if aT != 33 {
		goto F
	}
	de = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	fq = *(*float64)(unsafe.Add(a, uint32(Z)))
	aa = aU + base.I32_trunc_sat_f64_u(fq)
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if df == de {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if dg != 0 {
		goto H
	}
G:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bL
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bL
d:
	bN = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(g))) = bO
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bN
	Fn1254(m, x, g)
	a = m.M
j:
	m.G0 = g + 48
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(bP+-1) {
		goto I
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+656))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto k
	}
l:
	Fn2536(m, 42, 68128)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dW == 0 {
		goto J
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fa
K:
	m.G0 = b + 3104
	return
g:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = t + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[18]))))
	if ci != 1 {
		goto L
	}
	fc = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto c
	}
L:
	d1 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d2
	Fn2647(m, b+752, b+576, 95968, 1176272)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bj
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	j = *(*float64)(unsafe.Add(a, uint32(d)+24))
	k = *(*float64)(unsafe.Add(a, uint32(d)+40))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = j
	bk = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bk
	bl = base.I64_extend_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bl
	v = b + 736
	L = b + 560
	ck = m.G0
	f = ck - 48
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ar == 6 {
		goto M
	}
	if ar != 33 {
		goto N
	}
	cl = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	fe = *(*float64)(unsafe.Add(a, uint32(L)))
	N = as + base.I32_trunc_sat_f64_u(fe)
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if cm == cl {
		goto O
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cn != 0 {
		goto P
	}
O:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bm
e:
	bo = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bo
	Fn1254(m, v, f)
	a = m.M
m:
	m.G0 = f + 48
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(bq+-1) {
		goto Q
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto n
	}
o:
	Fn2536(m, 42, 68128)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if bi == 0 {
		goto h
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d0
	cg = Fn2522(m, b+592)
	a = m.M
	if cg == 0 {
		goto h
	}
	goto g
M:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	ff = *(*float64)(unsafe.Add(a, uint32(L)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(ff))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(cr)>>4) & 1)
	goto m
N:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto m
P:
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = *(*int64)(unsafe.Add(a, uint32(as+co)))
	if q == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bn
		goto e
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = q
		goto e
	}
	if q&4398046511104 != 0 {
		Fn2517(m, f+32, q)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
n:
	at = b + 896
	ct = 4
	au = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[12]))))
	O = au * 12
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	cu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	if uint32(cu) <= uint32(z) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13]))) = z + av
	cv = *(*int32)(unsafe.Add(a, _consts[15]))
	cw = 7
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(z)>>4)))) = uint8(cw)
	A = z
S:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(A)
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	B = cz + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(ct)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cy)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aw = A + 16
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto T
	}
	ay = ax
U:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ay
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d7
	Fn2647(m, b+880, b+528, 328, 1176344)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eb
	Fn1181(m, b+752, b+512, b+496)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	switch ap + -1 {
	case 0:
		goto V
	default:
	case 3:
		goto W
	}
X:
	ak = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ak
	switch aq + -1 {
	case 0:
		goto Y
	default:
	case 3:
		goto Z
	}
aa:
	al = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	bx = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	ec = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	Fn1751(m, b+992, b+480, b+464, b+448, 2, b+720)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	fg = *(*float64)(unsafe.Add(a, uint32(d)+56))
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	fh = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ee
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fg
	ef = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	eh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eh
	Fn2647(m, b+752, b+432, 73928, 1177568)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bA
	fi = *(*float64)(unsafe.Add(a, uint32(d)+72))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	aF = b + 864
	cJ = 4
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[12]))))
	R = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	if uint32(cK) <= uint32(C) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13]))) = C + aH
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	cM = 7
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(C)>>4)))) = uint8(cM)
	D = C
ac:
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_convert_i32_u(D)
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	E = cP + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(cO)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	aI = D + 16
	aJ = 2147483647
	if uint32(aI) < uint32(aJ) {
		goto ad
	}
	aK = aJ
ae:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aK
	fj = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = t + base.I32_trunc_sat_f64_u(fj)
	fk = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fk
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ei = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ei)
	fl = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fl
	ej = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ej)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cI)
	cR = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cR)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fi
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	if aL != 0 {
		goto af
	}
	cS = 0
	cT = m.G0
	o = cT - 32
	m.G0 = o
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
	S = Fn2607(m, w, w)
	a = m.M
	aM = w << 3
	if aM == cS {
		goto ag
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	cV = *(*int32)(unsafe.Add(a, uint32(T+S)+4))
	base.MemoryCopy(m, T+cV, T+96264, aM)
ag:
	if w < 1 {
		goto ah
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	U = 96264
	V = cW
	W = cX
ai:
	bC = *(*int64)(unsafe.Add(a, uint32(W+U)))
	if bC&-8796093022208 != -1618481116086272 {
		aN = W
		goto aj
	}
	cY = Fn2616(m, base.I32_wrap_i64(bC))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(cY)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bD
	ek = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = ek
	Fn2613(m, S, V, o)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = cZ
aj:
	aO = V + 1
	if w != aO {
		U = U + 8
		V = aO
		W = aN
		goto ai
	}
ah:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(S)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	el = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = en
	Fn1489(m, b+752, b+416, 1062368, b+400)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
ak:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bF
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bG
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	es = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = et
	Fn169(m, b+752, c1, b+384, b+368, b+352, b+336)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
Q:
	if bq == 0 {
		goto o
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d5
	cs = Fn2522(m, b+544)
	a = m.M
	if cs == 0 {
		goto o
	}
	goto n
R:
	cx = Fn2538(m, av, 7)
	a = m.M
	A = cx
	goto S
T:
	ay = aw
	goto U
W:
	if base.F64_ge(j, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto X
	}
al:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
am:
	ak = base.I64_extend_i32_u(aB) | -2212217395085312
	goto p
V:
	br = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(br) {
		goto an
	}
	bs = br
ao:
	ak = bs
	goto p
an:
	bs = 9221120237041090560
	goto ao
r:
	cC = 0
	az = Fn2516(m, cC, 4)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[2]))
	P = az + cD
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(j, float64(0))
	if uint64(bt) < 4294967296 {
		goto ap
	}
	aA = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aA
	aB = az
	goto am
ap:
	aA = 1
	goto aq
Z:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto aa
	}
ar:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
as:
	al = base.I64_extend_i32_u(aE) | -2212217395085312
	goto q
Y:
	bu = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bu) {
		goto at
	}
	bv = bu
au:
	al = bv
	goto q
at:
	bv = 9221120237041090560
	goto au
s:
	cE = 0
	aC = Fn2516(m, cE, 4)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = aC + cF
	bw = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(k, float64(0))
	if uint64(bw) < 4294967296 {
		goto av
	}
	aD = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aD
	aE = aC
	goto as
av:
	aD = 1
	goto aw
ab:
	cN = Fn2538(m, aH, 7)
	a = m.M
	D = cN
	goto ac
ad:
	aK = aI
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aL)
	goto ak
y:
	if X == 6 {
		goto ax
	}
	b8 = float64(0)
ay:
	b9 = b8
	goto D
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aP+c8)))
	if r == 0 {
		bI = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bI
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bI
		goto b
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
		goto b
	}
	if r&4398046511104 != 0 {
		Fn2517(m, e+32, r)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665148671816368128
	goto i
B:
	ex = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ey
	Fn1316(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	fo = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fo))
	goto i
ax:
	b8 = float64(1)
	goto ay
E:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	fr = *(*float64)(unsafe.Add(a, uint32(Z)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+base.I32_trunc_sat_f64_u(fr))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(int32(uint32(dk)>>4) & 1)
	goto j
F:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto j
H:
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aU+dh)))
	if s == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = bM
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bM
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn2517(m, g+32, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
k:
	aV = b + 848
	dm = 4
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[12]))))
	ab = aW * 12
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	if uint32(dn) <= uint32(F) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13]))) = F + aX
	do = *(*int32)(unsafe.Add(a, _consts[15]))
	dp = 7
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(F)>>4)))) = uint8(dp)
	G = F
aA:
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_convert_i32_u(G)
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[2]))
	H = ds + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(dm)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(dr)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	aY = G + 16
	aZ = 2147483647
	if uint32(aY) < uint32(aZ) {
		goto aB
	}
	a0 = aZ
aC:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a0
	eM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn2647(m, b+832, b+192, 328, 1177784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	Fn1181(m, b+752, b+176, b+160)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	switch aR + -1 {
	case 0:
		goto aD
	default:
	case 3:
		goto aE
	}
aF:
	am = base.I64_extend_i32_u(aR)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
t:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	switch aS + -1 {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	an = base.I64_extend_i32_u(aS)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
u:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bX
	eS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn1751(m, b+992, b+144, b+128, b+112, 2, b+640)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fs
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	ft = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ft
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	eV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	fu = *(*float64)(unsafe.Add(a, uint32(b)+992))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	Fn2647(m, b+752, b+96, 73928, 1177856)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+752))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	fw = *(*float64)(unsafe.Add(a, uint32(d)+72))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	a7 = b + 784
	dC = 4
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[12]))))
	ae = a8 * 12
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	dD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	if uint32(dD) <= uint32(I) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))) = I + a9
	dE = *(*int32)(unsafe.Add(a, _consts[15]))
	dF = 7
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(I)>>4)))) = uint8(dF)
	J = I
aK:
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_convert_i32_u(J)
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[2]))
	K = dI + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(dC)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(dH)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	ba = J + 16
	bb = 2147483647
	if uint32(ba) < uint32(bb) {
		goto aL
	}
	bc = bb
aM:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bc
	fx = *(*float64)(unsafe.Add(a, uint32(b)+784))
	i = t + base.I32_trunc_sat_f64_u(fx)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(eX)
	dJ = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(dB)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fu
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = fv
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = fw
	dK = 4
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dK)
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	if bd != 0 {
		goto aN
	}
	dL = 0
	dM = m.G0
	p = dM - 32
	m.G0 = p
	dN = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[25])))
	af = Fn2607(m, y, y)
	a = m.M
	be = y << 3
	if be == dL {
		goto aO
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	dO = *(*int32)(unsafe.Add(a, uint32(ag+af)+4))
	base.MemoryCopy(m, ag+dO, ag+96312, be)
aO:
	if y < 1 {
		goto aP
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = 96312
	ai = dP
	aj = dQ
aQ:
	bZ = *(*int64)(unsafe.Add(a, uint32(aj+ah)))
	if bZ&-8796093022208 != -1618481116086272 {
		bf = aj
		goto aR
	}
	dR = Fn2616(m, base.I32_wrap_i64(bZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = base.F64_convert_i32_u(dR)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = b0
	eY = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = eY
	Fn2613(m, af, ai, p)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = dS
aR:
	bg = ai + 1
	if y != bg {
		ah = ah + 8
		ai = bg
		aj = bf
		goto aQ
	}
aP:
	m.G0 = p + 32
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(af)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e1
	Fn1489(m, b+752, b+80, 1062440, b+64)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
aS:
	fy = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = fy
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b2
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = e8
	Fn169(m, b+752, dU, b+48, b+32, b+16, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto c
I:
	if bP == 0 {
		goto l
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eL
	dl = Fn2522(m, b+208)
	a = m.M
	if dl == 0 {
		goto l
	}
	goto k
az:
	dq = Fn2538(m, aX, 7)
	a = m.M
	G = dq
	goto aA
aB:
	a0 = aY
	goto aC
aE:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto aF
	}
aT:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	a3 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
aU:
	am = base.I64_extend_i32_u(a3) | -2212217395085312
	goto t
aD:
	bQ = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bQ) {
		goto aV
	}
	bR = bQ
aW:
	am = bR
	goto t
aV:
	bR = 9221120237041090560
	goto aW
v:
	dv = 0
	a1 = Fn2516(m, dv, 4)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = a1 + dw
	bS = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(n, float64(0))
	if uint64(bS) < 4294967296 {
		goto aX
	}
	a2 = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a2
	a3 = a1
	goto aU
aX:
	a2 = 1
	goto aY
aH:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto aI
	}
aZ:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
a0:
	an = base.I64_extend_i32_u(a6) | -2212217395085312
	goto u
aG:
	bT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bT) {
		goto a1
	}
	bU = bT
a2:
	an = bU
	goto u
a1:
	bU = 9221120237041090560
	goto a2
w:
	dx = 0
	a4 = Fn2516(m, dx, 4)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = a4 + dy
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(l, float64(0))
	if uint64(bV) < 4294967296 {
		goto a3
	}
	a5 = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a5
	a6 = a4
	goto a0
a3:
	a5 = 1
	goto a4
aJ:
	dG = Fn2538(m, a9, 7)
	a = m.M
	J = dG
	goto aK
aL:
	bc = ba
	goto aM
aN:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bd)
	goto aS
J:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto K
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, s, t, u, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, v int32
	var a3, w, x, k, h, a4, a5, a6, a7, i, a8, a9, j, y, z, A int32
	var B, e, ba, C, bb, bc, d, bd, g, l, D, n, be, bf, bg, o int32
	var p, q, bh, bi, E, F, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt int32
	var c, G, H, bu, bv, bw, bx, by, I, bz, bA, bB, bC, bD, J, K int64
	var L, bE, bF, bG, bH, bI, bJ, bK, bL, N, O, bM, bN, P, Q, bO int64
	var bP, R, S, bQ, bR, T, U, bS, bT, V, W, bU, bV, X, Y, bW int64
	var bX, Z, aa, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ab, ac, co int64
	var cp, ad, ae, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, af int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, ag, ah, c0, ai, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db int64
	var f, aj, r, ak, al, dc, dd, de, df float64
	am = m.G0
	b = am - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+1360)) < 131073 {
		goto b
	}
	Fn936(m, b+1360)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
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
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto e
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = G
	H = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = H
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	Fn1172(m, b+1328, b+880, b+864, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if bw == 1 {
		s = b + 1328
		goto f
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	Fn1034(m, b+1072, b+848)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = b + 1072
f:
	f = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
h:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(u & 1206910978)
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	Fn1564(m, b+1104, b+832, 32888, b+816, 1393424, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bD
	Fn2647(m, b+1104, b+800, 87848, 1393496)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	al = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = al
	if base.I32_wrap_i64(J) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto c
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = L
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	Fn1564(m, b+1104, b+272, 88048, b+256, 1393568, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	Fn1564(m, b+1312, b+240, 88064, b+224, 1393640, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = O
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn1564(m, b+1104, b+208, 87864, b+192, 1393712, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Q
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	Fn1564(m, b+1296, b+176, 88032, b+160, 1393784, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = S
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn1564(m, b+1280, b+144, 88000, b+128, 1393856, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	Fn1564(m, b+1104, b+112, 87960, b+96, 1393928, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn1564(m, b+1264, b+80, 87984, b+64, 1394000, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Y
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn1564(m, b+1248, b+48, 87944, b+32, 1394072, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	Fn1564(m, b+1104, b+16, 87880, b, 1394144, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	m.G0 = b + 3408
	return
a:
	return
j:
	Fn2536(m, 42, 67584)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2536(m, 42, 67584)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2536(m, 42, 67584)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 67584)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2536(m, 42, 67584)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2536(m, 42, 67584)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2536(m, 42, 67584)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2536(m, 42, 67584)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2536(m, 42, 67584)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		t = 0
		goto r
	}
	aj = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aj)), f)
	if base.F64_lt(r, float64(0)) != 0 {
		goto s
	}
	ak = r
t:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
r:
	u = t
	goto h
s:
	ak = base.F64_add(r, aj)
	goto t
c:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	Fn2647(m, b+1312, b+784, 88048, 1394216)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if aE == 0 {
		goto q
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	Fn1564(m, b+1104, b+768, 88048, b+752, 1394288, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	Fn2647(m, b+1280, b+736, 88064, 1394360)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aH == 0 {
		goto p
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	Fn1564(m, b+1104, b+720, 88064, b+704, 1394432, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	Fn2647(m, b+1248, b+688, 87864, 1394504)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aK == 0 {
		goto o
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	Fn1564(m, b+1104, b+672, 87864, b+656, 1394576, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ac
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	Fn1564(m, b+1104, b+640, 88032, b+624, 1394648, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	Fn1564(m, b+1104, b+608, 87816, b+592, 1394720, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ct
	Fn2647(m, b+1232, b+576, 88000, 1394792)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto n
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	Fn1564(m, b+1104, b+560, 88000, b+544, 1394864, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cz
	Fn2647(m, b+1216, b+528, 87960, 1394936)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto m
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	Fn1564(m, b+1104, b+512, 87960, b+496, 1395008, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cF
	Fn2647(m, b+1200, b+480, 87984, 1395080)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto l
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cJ
	Fn1564(m, b+1104, b+464, 87984, b+448, 1395152, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cL
	Fn2647(m, b+1184, b+432, 68472, 1395224)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto k
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cP
	Fn1564(m, b+1104, b+416, 68472, b+400, 1395296, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cR
	Fn2647(m, b+1168, b+384, 87944, 1395368)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = af
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cS
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if base.I32_wrap_i64(af) != 7 {
		goto d
	}
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dc) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 0
u:
	if cT == 0 {
		goto j
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c9
	Fn1564(m, b+1104, b+304, 87944, b+288, 1395584, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto i
d:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	Fn2647(m, b+1104, b+368, 88064, 1395440)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	Fn2647(m, b+1104, b+352, 88080, 1395512)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	v = b + 1136
	a3 = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[12]))))
	k = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if uint32(a4) <= uint32(h) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = h + x
	a5 = *(*int32)(unsafe.Add(a, _consts[15]))
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(h)>>4)))) = uint8(a6)
	i = h
w:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(i)
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	j = a9 + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(a3)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	y = i + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto x
	}
	A = z
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	df = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	e = B + base.I32_trunc_sat_f64_u(df)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cZ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = de
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dd
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ba)
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	if C != 0 {
		goto z
	}
	bb = 0
	bc = m.G0
	d = bc - 32
	m.G0 = d
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[28])))
	l = Fn2607(m, g, g)
	a = m.M
	D = g << 3
	if D == bb {
		goto A
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+be, n+109704, D)
A:
	if g < 1 {
		goto B
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	o = 109704
	p = bf
	q = bg
C:
	ag = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if ag&-8796093022208 != -1618481116086272 {
		E = q
		goto D
	}
	bh = Fn2616(m, base.I32_wrap_i64(ag))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bh)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = c0
	Fn2613(m, l, p, d)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	E = bi
D:
	F = p + 1
	if g != F {
		o = o + 8
		p = F
		q = E
		goto C
	}
B:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	Fn1489(m, b+1104, b+336, 1071512, b+320)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
E:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c5
	goto u
v:
	a7 = Fn2538(m, x, 7)
	a = m.M
	i = a7
	goto w
x:
	A = y
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(C)
	goto E
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cr, b, cs, ct, cu, c, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var ao, cF, ap, aq, cG, cH, u, ar, cI, cJ, as, cK, at, au, av, aw int32
	var cL, v, cM, cN, ax, cO, ay, w, L, az, aA, aB, x, aC, aD, aE int32
	var aF, N, y, z, aG, aH, O, aI, aJ, A, aK, aL, aM, aN, aO, cP int32
	var aP, aQ, aR, aS, cQ, cR, aT, aU, aV, g, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aW, aX, aY, aZ, a0 int32
	var a1, a2, c9, da, db, a3, a4, h, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, a5, a6, a7, a8, a9, ba, dt int32
	var du, bb, dv, bc, bd, dw, dx int32
	var o, dy, be, dz, dA, dB, dC, bf, bg, dD, dE, dF, dG, dH, bh, dI int64
	var dJ, dK, dL, bi, bj, dM, dN, dO, dP, dQ, bk, dR, dS, dT, dU, bl int64
	var bm, dV, dW, dX, dY, bn, dZ, d0, bo, bp, B, bq, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, br, bs, d9, ea, eb, ec, bt, C, ed, ee, ef, bu int64
	var eg, eh, ei, r, P, p, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, Q, R, S, T, bG, bH, U, V, D, W, bI, X, bJ, E, bK int64
	var ej, bL, F, ek, el, em, en, eo, ep, G, eq, er, es, et, eu, ev int64
	var ew, bM, H, ex, ey, ez, eA, bN int64
	var eB, eC, Y, bO, eD, eE, eF, bP, eG, eH, eI, bQ, eJ, eK, Z, bR float64
	var eL, eM, eN, j, d, bS, aa, bT, bU, bV, ab, bW, eO, eP, e, eQ float64
	var i, I, bX, bY, s, bZ, f, b0, b1, ac, b2, b3, b4, ad, b5, b6 float64
	var ae, b7, b8, af, b9, eR, k, eS, q, ca, ag, cb, J, eT, l, cc float64
	var ah, cd, t, ce, ai, cf, cg, aj, ch, eU, eV, ci, ak, cj, K, eW float64
	var n, ck, al, cl, cm, am, cn, co, an, cp, cq float64
	cr = m.G0
	b = cr - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cs-(b+736)) < 131073 {
		goto f
	}
	Fn936(m, b+736)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	c = cu + l1
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dy
	eB = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eB
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	eC = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eC
	Y = base.F64_convert_i32_u(l1)
	if be != 1 {
		goto o
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dA
p:
	bO = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(cw)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(bO, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bO
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	eD = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	dD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	dG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dG
	Fn1718(m, b+608, b+496, b+480, b+464)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dH
	eE = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eE
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bh
	eF = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eF
	if bh != 1 {
		goto q
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dJ
r:
	bP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(cz)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(bP, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bP
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	eG = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = eG
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bj
	dM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	dP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
	Fn1718(m, b+608, b+432, b+416, b+400)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dQ
	eH = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eH
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	eI = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eI
	if bk != 1 {
		goto s
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dS
t:
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(cC)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(bQ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bQ
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	dV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	dY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dY
	Fn1718(m, b+608, b+368, b+352, b+336)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1928)) = eK
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(bn)
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto c
	}
	cE = 0
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	if ao == cE {
		goto c
	}
	if uint32(l1) < uint32(ao) {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = int32(uint32(l1) >> 5)
	aq = cF + ap&134217472 + ap&224
	dZ = *(*int64)(unsafe.Add(a, uint32(aq)))
	d0 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if dZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(d0^-1) == 0 {
		goto c
	}
u:
	cG = *(*int32)(unsafe.Add(a, _consts[31]))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(l1)>>9)))) = uint8(cH)
c:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	bo = 255
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(u) & bo
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	bR = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	eL = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eL
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bR
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	bq = base.I64_extend_i32_u(ar) & bo
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	Fn1715(m, b+704, b+320, b+304, b+288)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if d3 == 1 {
		as = b + 704
		goto v
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d5
	Fn1034(m, b+608, b+272)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	as = b + 608
v:
	eM = *(*float64)(unsafe.Add(a, uint32(as)))
	if ar&255 == 1 {
		j = bR
		goto w
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d7
	Fn1034(m, b+608, b+256)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+608))
	j = eN
w:
	d = base.F64_add(base.F64_sub(float64(32), eM), float64(-1))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
y:
	bU = base.F64_abs(d)
	if base.F64_lt(bU, float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
A:
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if d8 != 1 {
		goto B
	}
	eO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(eO, float64(1))
C:
	v = au & base.I32_rotl(int32(-2), aw)
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	eP = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bt
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	ed = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ef
	Fn1715(m, b+608, b+208, b+192, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	eg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eg
	if bu == 1 {
		ax = b + 704
		goto D
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	Fn1034(m, b+608, b+160)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ax = b + 608
D:
	e = base.F64_convert_i32_s(v)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	eQ = *(*float64)(unsafe.Add(a, uint32(ax)))
	i = base.F64_add(d, base.F64_sub(float64(32), eQ))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	if base.F64_gt(i, float64(30)) == 0 {
		goto E
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto d
	}
	cO = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(5))
	bZ = base.F64_convert_i32_s(cO)
F:
	f = base.F64_sub(d, bZ)
	b0 = base.F64_abs(e)
	if base.F64_lt(b0, float64(9.223372036854776e+18)) != 0 {
		aL = v
		goto G
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aK = 0
		goto H
	}
	b1 = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), b1)), e)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto I
	}
	b2 = ac
J:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
H:
	aL = aK
G:
	b3 = base.F64_abs(f)
	if base.F64_lt(b3, float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
L:
	aO = -1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aL & int32(int64(aO<<(uint(aN)%32))^int64(aO)))
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	bK = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	ej = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	Fn1441(m, b+624, b+128, b+112)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if base.F64_lt(b0, float64(9.223372036854776e+18)) != 0 {
		aQ = v
		goto M
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aP = 0
		goto N
	}
	b6 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), b6)), e)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto O
	}
	b7 = ae
P:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b7))
N:
	aQ = aP
M:
	if base.F64_lt(b3, float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
R:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Y
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	eR = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eR
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	ek = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	k = base.F64_sub(d, f)
	Fn1715(m, b+688, b+96, b+80, b+64)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if en == 1 {
		aT = b + 688
		goto S
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ep
	Fn1034(m, b+608, b+48)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aT = b + 608
S:
	eS = *(*float64)(unsafe.Add(a, uint32(aT)))
	q = base.F64_add(k, base.F64_sub(float64(32), eS))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
U:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if G&-129 != 67 {
		goto V
	}
	g = base.I32_trunc_sat_f64_u(J)
	cS = *(*int32)(unsafe.Add(a, _consts[32]))
	if cS != g {
		goto W
	}
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = cT
W:
	cU = *(*int32)(unsafe.Add(a, _consts[34]))
	if cU != g {
		goto X
	}
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = cV
X:
	cW = *(*int32)(unsafe.Add(a, _consts[36]))
	if cW != g {
		goto Y
	}
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = cX
Y:
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	if cY != g {
		goto Z
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = cZ
Z:
	c0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c0 != g {
		goto aa
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = c1
aa:
	c2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if c2 != g {
		goto ab
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = c3
ab:
	c4 = *(*int32)(unsafe.Add(a, _consts[44]))
	if c4 != g {
		goto ac
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = c5
ac:
	c6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if c6 != g {
		goto ad
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = c7
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = J
ae:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	Fn1034(m, b+608, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+608))
	l = eT
af:
	aW = aQ >> (uint(aS) % 32)
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ah:
	t = base.F64_convert_i32_s(aW)
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aj:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) != 0 {
		a2 = aW
		goto ak
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a1 = 0
		goto al
	}
	cg = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cg)), t)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto am
	}
	ch = aj
an:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
al:
	a2 = a1
ak:
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(c9)
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = base.F64_convert_i32_s(int32(int64(aY<<(uint(a0)%32))|int64(int32(1)<<(uint(aV)%32))) | a2)
	es = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if es != 1 {
		goto g
	}
	if u&255 != 1 {
		goto g
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+624))
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(da)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = base.F64_add(eU, Z)
e:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	m.G0 = b + 2784
	return
a:
	return
o:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dC
	Fn1022(m, b+688, b+512)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto p
q:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dL
	Fn1022(m, b+608, b+448)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto r
s:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dU
	Fn1022(m, b+608, b+384)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto t
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		at = 0
		goto ao
	}
	bS = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bS)), j)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto ap
	}
	bT = aa
aq:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bT))
ao:
	au = at
	goto y
ap:
	bT = base.F64_add(aa, bS)
	goto aq
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		av = 0
		goto ar
	}
	bV = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), bV)), d)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto as
	}
	bW = ab
at:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
ar:
	aw = av
	goto A
as:
	bW = base.F64_add(ab, bV)
	goto at
B:
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d9
	Fn1037(m, b+608, b+240, b+224)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ec
	goto C
h:
	du = 0
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	if bb == du {
		goto i
	}
	if uint32(l1) < uint32(bb) {
		goto au
	}
	dv = *(*int32)(unsafe.Add(a, _consts[30]))
	bc = int32(uint32(l1) >> 5)
	bd = dv + bc&134217472 + bc&224
	ez = *(*int64)(unsafe.Add(a, uint32(bd)))
	eA = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if ez&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eA^-1) == 0 {
		goto i
	}
au:
	dw = *(*int32)(unsafe.Add(a, _consts[31]))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(l1)>>9)))) = uint8(dx)
i:
	goto e
E:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aw:
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if H&-129 != 67 {
		goto ax
	}
	h = base.I32_trunc_sat_f64_u(K)
	dc = *(*int32)(unsafe.Add(a, _consts[32]))
	if dc != h {
		goto ay
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dd
ay:
	de = *(*int32)(unsafe.Add(a, _consts[34]))
	if de != h {
		goto az
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = df
az:
	dg = *(*int32)(unsafe.Add(a, _consts[36]))
	if dg != h {
		goto aA
	}
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = dh
aA:
	di = *(*int32)(unsafe.Add(a, _consts[38]))
	if di != h {
		goto aB
	}
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = dj
aB:
	dk = *(*int32)(unsafe.Add(a, _consts[40]))
	if dk != h {
		goto aC
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = dl
aC:
	dm = *(*int32)(unsafe.Add(a, _consts[42]))
	if dm != h {
		goto aD
	}
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = dn
aD:
	do = *(*int32)(unsafe.Add(a, _consts[44]))
	if do != h {
		goto aE
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = dp
aE:
	dq = *(*int32)(unsafe.Add(a, _consts[46]))
	if dq != h {
		goto aF
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = dr
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
aG:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ey
	Fn1034(m, b+608, b+144)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = eW
aH:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aJ:
	if base.F64_lt(bU, float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
aL:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		ba = v
		goto aM
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		a9 = 0
		goto aN
	}
	co = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), co)), e)
	if base.F64_lt(an, float64(0)) != 0 {
		goto aO
	}
	cp = an
aP:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
aN:
	ba = a9
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	cq = base.F64_convert_i32_s(int32(int64(a6<<(uint(a8)%32))|int64(int32(1)<<(uint(a4)%32))) | ba)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cq
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = Z
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(dt)
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = cq
	if uint32(u&255) < 3 {
		goto e
	}
	goto h
d:
	I = float64(5)
	r = base.I64_reinterpret_f64(I)
	P = r << 1
	if P == 0 {
		goto j
	}
	if base.F64_ne(I, I) != 0 {
		goto j
	}
	p = base.I64_reinterpret_f64(d)
	ay = 2047
	w = base.I32_wrap_i64(int64(uint64(p)>>52)) & ay
	if w != ay {
		goto aQ
	}
j:
	bX = base.F64_mul(d, I)
	s = base.F64_div(bX, bX)
b:
	bZ = s
	goto F
aQ:
	bv = p << 1
	if uint64(P) < uint64(bv) {
		goto aR
	}
	if bv == P {
		goto aS
	}
	bY = d
aT:
	s = bY
	goto b
aR:
	L = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if w != 0 {
		goto aU
	}
	az = 0
	bw = p << 12
	if bw < 0 {
		x = az
		goto aV
	}
	bx = bw
	aA = az
aW:
	aB = aA + -1
	by = bx << 1
	if -1 < by {
		bx = by
		aA = aB
		goto aW
	}
	x = aB
aV:
	bz = p << (uint(base.I64_extend_i32_u(1-x)) % 64)
	if L != 0 {
		bB = bz
		aC = x
		goto k
	}
	bC = bz
	aD = x
aX:
	bD = r << 12
	if 0 <= bD {
		goto aY
	}
	N = 0
aZ:
	Q = r << (uint(base.I64_extend_i32_u(1-N)) % 64)
	R = bC
	y = aD
	z = N
a0:
	if y <= z {
		U = R
		O = y
		goto l
	}
	S = R
	aG = y
a1:
	T = S - Q
	if T <= -1 {
		bG = S
		goto m
	}
	if T != 0 {
		bG = T
		goto m
	}
	s = base.F64_mul(d, float64(0))
	goto b
aS:
	bY = base.F64_mul(d, float64(0))
	goto aT
k:
	Q = r&4503599627370495 | 4503599627370496
	R = bB
	y = aC
	z = L
	goto a0
aU:
	bA = p&4503599627370495 | 4503599627370496
	if L == 0 {
		bC = bA
		aD = w
		goto aX
	}
	bB = bA
	aC = w
	goto k
aY:
	bE = bD
	aE = 0
a2:
	aF = aE + -1
	bF = bE << 1
	if -1 < bF {
		bE = bF
		aE = aF
		goto a2
	}
	N = aF
	goto aZ
l:
	V = U - Q
	if V <= -1 {
		D = U
		goto n
	}
	if V != 0 {
		D = V
		goto n
	}
	s = base.F64_mul(d, float64(0))
	goto b
a3:
	U = bH
	O = z
	goto l
m:
	bH = bG << 1
	aH = aG + -1
	if z < aH {
		S = bH
		aG = aH
		goto a1
	}
	goto a3
n:
	if 4503599627370495 < uint64(D) {
		X = D
		A = O
		goto a4
	}
	W = D
	aI = O
a5:
	aJ = aI + -1
	bI = W << 1
	if uint64(W) < 2251799813685248 {
		W = bI
		aI = aJ
		goto a5
	}
	X = bI
	A = aJ
a4:
	if A <= 0 {
		goto a6
	}
	bJ = X + -4503599627370496 | base.I64_extend_i32_u(A)<<52
a7:
	s = base.F64_reinterpret_i64(bJ | p&int64(-9223372036854775807-1))
	goto b
a6:
	bJ = int64(uint64(X) >> (uint(base.I64_extend_i32_u(1-A)) % 64))
	goto a7
I:
	b2 = base.F64_add(ac, b1)
	goto J
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aM = 0
		goto a8
	}
	b4 = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b4)), f)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto a9
	}
	b5 = ad
ba:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b5))
a8:
	aN = aM
	goto L
a9:
	b5 = base.F64_add(ad, b4)
	goto ba
O:
	b7 = base.F64_add(ae, b6)
	goto P
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aR = 0
		goto bb
	}
	b8 = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b8)), f)
	if base.F64_lt(af, float64(0)) != 0 {
		goto bc
	}
	b9 = af
bd:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b9))
bb:
	aS = aR
	goto R
bc:
	b9 = base.F64_add(af, b8)
	goto bd
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aU = 0
		goto be
	}
	ca = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ca)), q)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto bf
	}
	cb = ag
bg:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
be:
	aV = aU
	goto U
bf:
	cb = base.F64_add(ag, ca)
	goto bg
V:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	if G == 1 {
		l = J
		goto af
	}
	goto ae
ag:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aX = 0
		goto bh
	}
	cc = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cc)), l)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto bi
	}
	cd = ah
bj:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
bh:
	aY = aX
	goto ah
bi:
	cd = base.F64_add(ah, cc)
	goto bj
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aZ = 0
		goto bk
	}
	ce = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ce)), k)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bl
	}
	cf = ai
bm:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
bk:
	a0 = aZ
	goto aj
bl:
	cf = base.F64_add(ai, ce)
	goto bm
am:
	ch = base.F64_add(aj, cg)
	goto an
g:
	et = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew
	Fn1534(m, b+720, b+16, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = eV
	if 3 <= uint32(base.I32_wrap_i64(bM)) {
		goto h
	}
	goto e
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		a3 = 0
		goto bn
	}
	ci = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ci)), i)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bo
	}
	cj = ak
bp:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
bn:
	a4 = a3
	goto aw
bo:
	cj = base.F64_add(ak, ci)
	goto bp
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	if H == 1 {
		n = K
		goto aH
	}
	goto aG
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		a5 = 0
		goto bq
	}
	ck = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ck)), n)
	if base.F64_lt(al, float64(0)) != 0 {
		goto br
	}
	cl = al
bs:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bq:
	a6 = a5
	goto aJ
br:
	cl = base.F64_add(al, ck)
	goto bs
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		a7 = 0
		goto bt
	}
	cm = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), cm)), d)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bu
	}
	cn = am
bv:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
bt:
	a8 = a7
	goto aL
bu:
	cn = base.F64_add(am, cm)
	goto bv
aO:
	cp = base.F64_add(an, co)
	goto aP
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a6, b, a7, a8, n, e, a9, ba, Q, bb, R, S, bc, bd, C, o int32
	var be, bf, c, T, D, bg, bh, bi, U, bj, bk, V, p, bl, bm, d int32
	var W, E, bn, bo, bp, X, bq, br, bs, bt, bu, bv, bw, F, q, bx int32
	var by, bz, Y, Z, G, t, bA, bB, bC, bD, r, bE, aa, u, ab, ac int32
	var bF, ad, bG, ae, af, bH, bI, v, ag, bJ, bK, bL, bM, bN, ah, i int32
	var bO, bP, bQ, ai, bR, bS, bT, bU, bV, aj, bW, bX, bY, ak, al, H int32
	var w, bZ, b0, b1, s, x, am, b2, an, b3, I, ao, ap, b4, b5, aq int32
	var b6, b7, b8, b9, ca int32
	var f, ar, cb, as, cc, cd, at, ce, cf, au, j, av, aw, cg, ch, ci int64
	var cj, ck, cl, cm, ax, cn, co, cp, ay, k, az, aA, cq, cr, cs, ct int64
	var cu, J, cv, cw, cx, cy, cz, cA, cB, aB, aC, cC, cD, cE, cF, cG int64
	var K, aD, cH, cI, aE, aF, cJ, cK, cL, cM, cN, cO, aG, aH, cP, cQ int64
	var cR, cS, cT, cU, cV, aI, cW, cX, cY, cZ, c0, l, c1, L, aJ, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, y, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aK, aL, aM, aN int64
	var aO, z, aP, aQ, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, N int64
	var A, dF, dG, dH, dI, dJ, dK, dL, aR int64
	var dM, dN, dO, dP, O, dQ, B, aS, dR, dS, aT, aU, aV, aW, dT, aX float64
	var dU, dV, aY, aZ, a0, a1, dW, a2, a3, dX, g, dY, dZ, a4, d0, P float64
	var d1, h, a5 float64
	_ = bJ
	a6 = m.G0
	b = a6 - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+928)) < 131073 {
		goto m
	}
	Fn936(m, b+928)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
m:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	e = n + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2336)))
	dM = *(*float64)(unsafe.Add(a, uint32(e)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	cb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	Fn1726(m, b+896, b+688, b+672)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+2312)) = dN
	as = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+2320)) = uint8(as)
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto f
	}
	ba = 0
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	if Q == ba {
		goto f
	}
	if uint32(l1) < uint32(Q) {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	R = int32(uint32(l1) >> 5)
	S = bb + R&134217472 + R&224
	cc = *(*int64)(unsafe.Add(a, uint32(S)))
	cd = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if cc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cd^-1) == 0 {
		goto f
	}
A:
	bc = *(*int32)(unsafe.Add(a, _consts[31]))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(l1)>>9)))) = uint8(bd)
f:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	C = base.I32_wrap_i64(at)
	if C != 33 {
		goto B
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	o = b + 784
	be = 0
	bf = m.G0
	c = bf - 48
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	dO = *(*float64)(unsafe.Add(a, uint32(b+656)))
	D = T + base.I32_trunc_sat_f64_u(dO)
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if bg == be {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bh != 0 {
		goto D
	}
C:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
b:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	cg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cg
	U = base.I32_wrap_i64(aw)
	if U == 33 {
		goto E
	}
	if U != 6 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665131079630323712
n:
	m.G0 = c + 48
	cj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ck
	bj = Fn2628(m, b+640, 7664, 6)
	a = m.M
	O = base.F64_convert_i32_s(bj)
G:
	if base.F64_eq(O, float64(0)) != 0 {
		B = O
		goto H
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	B = base.F64_convert_i32_u(base.B2i32(at&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dQ) != 0))
H:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = B
	aS = float64(0)
	if base.F64_gt(B, aS)|base.F64_lt(B, aS) != 1 {
		goto I
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	Fn2647(m, b+2976, b+624, 31320, 1111112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ax
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cn
	V = base.I32_wrap_i64(ax)
	if V != 33 {
		goto J
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cp
	p = b + 768
	bl = 0
	bm = m.G0
	d = bm - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = *(*float64)(unsafe.Add(a, uint32(b+608)))
	E = W + base.I32_trunc_sat_f64_u(dR)
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if bn == bl {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bo != 0 {
		goto L
	}
K:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
c:
	aA = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA
	cq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cq
	X = base.I32_wrap_i64(aA)
	if X == 33 {
		goto M
	}
	if X != 6 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665131079630323712
o:
	m.G0 = d + 48
	ct = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	bq = Fn2628(m, b+592, 7648, 8)
	a = m.M
	aU = base.F64_convert_i32_s(bq)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aU
I:
	J = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cv
	if 1 < uint64(J+-1) {
		goto P
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto p
	}
g:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2304)))
	if bt != 7 {
		goto Q
	}
	dT = *(*float64)(unsafe.Add(a, uint32(e)+2296))
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto q
	}
Q:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aB
	aX = *(*float64)(unsafe.Add(a, uint32(e)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aX
	if aB != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto q
	}
h:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2304)))
	dU = *(*float64)(unsafe.Add(a, uint32(e)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	cC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	cE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	Fn317(m, b+2976, b+528, b+512)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	Fn2647(m, b+2976, b+496, 4208, 1111616)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	dV = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_wrap_i64(K) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(dV) != 0 {
		goto h
	}
q:
	aY = base.F64_convert_i32_u(l1)
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cI
	Fn2647(m, b+2976, b+480, 69344, 1111688)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aE
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aZ
	F = base.I32_trunc_sat_f64_u(aZ)
	q = base.I32_wrap_i64(aE)
	if q != 7 {
		goto R
	}
	if F == 0 {
		goto i
	}
R:
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aF
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a0
	if aF != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto S
	}
j:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	Fn317(m, b+2976, b+464, b+448)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	Fn2647(m, b+2976, b+432, 4208, 1111760)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a1
	if base.I32_wrap_i64(aG) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(a1) != 0 {
		goto j
	}
S:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2256)))
	if bz != 1 {
		goto T
	}
	dW = *(*float64)(unsafe.Add(a, uint32(e)+2248))
	if base.F64_eq(dW, float64(0)) != 0 {
		goto i
	}
T:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2304)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a2
	if aH != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aY
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[12]))))
	G = Y * 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	if uint32(bA) <= uint32(t) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))) = t + Z
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(t)>>4)))) = uint8(bC)
	r = t
V:
	bE = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	u = aa + r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	ab = r + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, aa+ab, int32(0), int32(32))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(n+r))) = ac
	a3 = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a3
	*(*float64)(unsafe.Add(a, uint32(e)+2296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	bF = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+2304)) = uint8(bF)
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	if ad == ac {
		goto s
	}
	if uint32(l1) < uint32(ad) {
		goto W
	}
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	ae = int32(uint32(l1) >> 5)
	af = bG + ae&134217472 + ae&224
	cP = *(*int64)(unsafe.Add(a, uint32(af)))
	cQ = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if cP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cQ^-1) == 0 {
		goto s
	}
W:
	bH = *(*int32)(unsafe.Add(a, _consts[31]))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(l1)>>9)))) = uint8(bI)
s:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cS
r:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	v = n + F
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	bJ = base.B2i32(q != 72)
	g = float64(0)
k:
	if q != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bK)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = g
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aI
	cW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cW != aI {
		goto Z
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_lt(g, dY) != 0 {
		goto t
	}
i:
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+2360))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2368)))
	if N != 7 {
		goto aa
	}
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto ab
	}
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	dF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	Fn1722(m, b+2976, b+48, b+32, b+16, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ca == 0 {
		goto ac
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
ad:
	m.G0 = b + 2992
	return
a:
	return
B:
	O = base.F64_convert_i32_u(base.B2i32(2 < uint32(C&-5)) & base.B2i32(C&-129 != 67))
	goto G
D:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(T+bi)))
	if j == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		Fn2517(m, c+32, j)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665148671816368128
	goto n
E:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	dP = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dP))
	goto n
J:
	if V == 6 {
		goto ae
	}
	aT = float64(0)
af:
	aU = aT
	goto O
L:
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(W+bp)))
	if k == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = az
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = az
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		Fn2517(m, d+32, k)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665148671816368128
	goto o
M:
	cr = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	dS = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dS))
	goto o
ae:
	aT = float64(1)
	goto af
p:
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	Fn737(m, b+2976, l1, b+560, b+544)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto g
P:
	if J == 0 {
		goto g
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	br = Fn2522(m, b+576)
	a = m.M
	if br == 0 {
		goto g
	}
	goto p
U:
	bD = Fn2538(m, Z, 72)
	a = m.M
	r = bD
	goto V
X:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	Fn1723(m, b+912, b+416)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto Y
t:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = g
	if q != 72 {
		goto ag
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto u
	}
	i = base.I32_trunc_sat_f64_u(g)
ah:
	if 2147483646 < uint32(i) {
		goto v
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bO) <= uint32(i) {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bP) <= uint32(i) {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(n+bQ+i<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto ai
	}
	y = 1
	P = base.F64_reinterpret_i64(l)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	dg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	di = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	Fn1729(m, b+736, b+256, b+240)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	dj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aj = base.B2i32(dj == 1) & base.F64_eq(d1, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aj)
	if aj != 1 {
		goto x
	}
	if cT != 72 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(dX))+12))
	if bW == 0 {
		goto ak
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	Fn2647(m, b+832, b+160, 68536, 1111832)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dr
	Fn1715(m, b+2976, b+144, b+128, b+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto k
Z:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c0
	bM = Fn2641(m, b+400, b+384)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		goto i
	}
	goto t
e:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	y = df
	P = d0
	goto w
ag:
	if q&-129 != 67 {
		goto al
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	Fn1119(m, b+2976, b+336, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto e
u:
	if base.F64_gt(g, float64(0)) != 0 {
		goto am
	}
	ah = 0
an:
	i = ah
	goto ah
am:
	ah = -1
	goto an
v:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	Fn1716(m, b+2976, b+304, b+288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(F)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c2
	Fn1616(m, b+2976, b+272, i)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto e
ai:
	if l&4398046511104 == 0 {
		goto ao
	}
	ai = b + 2976
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	L = c1
	a4 = dZ
ap:
	if base.I32_wrap_i64(L) != 0 {
		y = L
		P = a4
		goto w
	}
	goto d
ao:
	L = int64(uint64(l)>>43) & 255
	a4 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto ap
al:
	db = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = de
	Fn1716(m, b+2976, b+368, b+352)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
x:
	g = base.F64_add(g, float64(1))
	goto k
aj:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	Fn2647(m, b+816, b+224, 68536, 1468376)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dE
	Fn1715(m, b+2976, b+208, b+192, b+176)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto x
ak:
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[12]))))
	H = ag * 12
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	if uint32(bZ) <= uint32(w) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13]))) = w + al
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(w)>>4)))) = uint8(ak)
	s = w
ar:
	x = n + s
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ds = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	am = b + 96
	h = *(*float64)(unsafe.Add(a, uint32(am)))
	aK = *(*int64)(unsafe.Add(a, uint32(am)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto l
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto as
	}
	aM = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aM) {
		goto at
	}
	aN = aM
au:
	z = aN
y:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = b5 + s
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if z == 0 {
		goto av
	}
	aP = z
aw:
	*(*int64)(unsafe.Add(a, uint32(aq+b4)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(s)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	du = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	Fn1169(m, b+2976, b+80, b+64)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto k
aq:
	b1 = Fn2538(m, al, ak)
	a = m.M
	s = b1
	goto ar
l:
	z = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto y
as:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
ax:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ay:
	z = base.I64_extend_i32_u(ap) | -2212217395085312
	goto y
at:
	aN = 9221120237041090560
	goto au
z:
	b2 = 0
	an = Fn2516(m, b2, 4)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	I = an + b3
	aO = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(h, float64(0))
	if uint64(aO) < 4294967296 {
		goto az
	}
	ao = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ao
	ap = an
	goto ay
az:
	ao = 1
	goto aA
av:
	aP = -2243003720663040
	goto aw
ac:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto ad
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bS, b, bT, bU, i, ah, ai, O, B, bV, bW, bX, bY, g, bZ, C int32
	var aj, ak, b0, al, b1, am, an, b2, n, v, b3, ao, b4, ap, aq, b5 int32
	var b6, b7, w, b8, b9, c, ar, P, ca, cb, cc, as, cd, x, ce, cf int32
	var d, at, Q, cg, ch, ci, au, cj, ck, av, cl, cm, R, cn, co, aw int32
	var j, ax, cp, cq, cr, cs, ay, S, f, az, ct, cu, aA, cv, cw, T int32
	var cx, cy, cz, aB, cA, k, D, cB, aC, cC, aD, aE, cD, cE, cF, aF int32
	var cG, cH, cI, cJ, cK, cL, cM, aG, cN, cO, aH, aI, aJ, U, E, cP int32
	var cQ, cR, cS, y, cT, aK, cU, aL, cV, aM, cW, aN, cX, aO, aP, aQ int32
	var cY, aR, aS, aT, cZ, c0, F, aU, c1, aV, aW, V, G, c2, c3, c4 int32
	var c5, H, c6, c7, I, aX, aY, aZ, z, c8, c9, a0, da, db, o, dc int32
	var A, W, a1, X, dd, de, df, Y, Z, aa, dg, dh, a2, a3, di, dj int32
	var dk, dl, h, a4, ab, dm, dn, do, dp, dq int32
	var e, a5, a6, dr, ds, a7, dt, du, dv, dw, a8, q, a9, ba, dx, dy int64
	var dz, dA, dB, dC, dD, bb, r, bc, bd, dE, dF, dG, dH, dI, J, be int64
	var dJ, dK, dL, bf, bg, dM, dN, dO, dP, dQ, dR, bh, dS, dT, dU, s int64
	var dV, ac, bi, dW, dX, bj, dY, dZ, ad, t, bk, bl, d0, d1, p, d2 int64
	var d3, bm, d4, d5, bn, d6, d7, bo, bp, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, bq, ei, ej, ek, el, em, en, eo, br, bs, ep, eq, er int64
	var es, ae, et, eu, bt, ev, ew, ex, ey, ez, eA, eB, K, bu, eC, eD int64
	var eE, eF, eG, bv, eH, eI, eJ, eK, bw, bx, eL, by, eM, eN, eO, L int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, bz, u, bA, eY, eZ, e0, e1 int64
	var e2, e3 int64
	var e4, bB, bC, e5, e6, bD, e7, e8, bE, bF, e9, fa, fb, fc, bG, fd float64
	var bH, af, fe, bI, bJ, l, ff, bK, bL, fg, ag, bM, bN, fh, fi, bO float64
	var bP, bQ, bR, fj, N, fk, fl, fm float64
	_, _, _ = cn, dk, dp
	bS = m.G0
	b = bS - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+1024)) < 131073 {
		goto q
	}
	Fn936(m, b+1024)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[12]))))
	O = ah * 12
	B = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	if uint32(bV) <= uint32(B) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13]))) = B + ai
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	bX = 37
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(B)>>4)))) = uint8(bX)
	g = B
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bZ+g))) = l1
	C = g + 32
	aj = 0
C:
	ak = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	al = b0 + C
	*(*uint8)(unsafe.Add(a, uint32(al+-16))) = uint8(ak)
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(al+-24))) = a5
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	am = b1 + C
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(am+-8))) = a5
	an = aj + 2
	if 2 != an {
		C = C + 32
		aj = an
		goto C
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b2+g)+4)) = 2
	n = i + g
	e4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = e4
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(a6)
	v = base.I32_wrap_i64(a6)
	if uint32(v) < 3 {
		goto i
	}
	b3 = 0
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	if ao == b3 {
		goto i
	}
	if uint32(g) < uint32(ao) {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = int32(uint32(g) >> 5)
	aq = b4 + ap&134217472 + ap&224
	dr = *(*int64)(unsafe.Add(a, uint32(aq)))
	ds = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if dr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(ds^-1) == 0 {
		goto i
	}
D:
	b5 = *(*int32)(unsafe.Add(a, _consts[31]))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(g)>>9)))) = uint8(b6)
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(a7+-1) {
		goto E
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto r
	}
j:
	if v != 33 {
		goto F
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dD
	x = b + 832
	ce = 0
	cf = m.G0
	d = cf - 48
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b+656)))
	Q = at + base.I32_trunc_sat_f64_u(e7)
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cg == ce {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ch != 0 {
		goto H
	}
G:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bb
c:
	bd = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bd
	dE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dE
	au = base.I32_wrap_i64(bd)
	if au == 33 {
		goto I
	}
	if au != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
s:
	m.G0 = d + 48
	dH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dI
	cj = Fn2628(m, b+640, 7648, 8)
	a = m.M
	bF = base.F64_convert_i32_s(cj)
K:
	if base.F64_eq(bF, float64(0)) != 0 {
		goto k
	}
L:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	av = i + ck
	e9 = *(*float64)(unsafe.Add(a, uint32(av)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e9
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	be = int64(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dL
	Fn1715(m, b+992, b+624, b+608, b+592)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bf
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if bg == 72 {
		goto M
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dN
	Fn1545(m, b+976, b+576)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dP
	R = b + 560
	cn = 0
	co = m.G0
	aw = 48
	j = co - aw
	m.G0 = j
	fa = *(*float64)(unsafe.Add(a, uint32(R)))
	dQ = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dR
	ax = base.I32_trunc_sat_f64_u(fa)
	Fn2613(m, ax, 4, j+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, _consts[51]))
	cq = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_s(cp - cq)
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bh
	dS = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = dS
	Fn2613(m, ax, 5, j)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, _consts[49])) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, _consts[50])) = dU
	m.G0 = j + aw
M:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	fb = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ay = base.I32_trunc_sat_f64_u(fb)
	S = i + ay
	f = cr
b:
	if bg != 72 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if az <= f {
		goto l
	}
	if uint32(az) <= uint32(f) {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(ct) <= uint32(f) {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = *(*int64)(unsafe.Add(a, uint32(i+cu+f<<3)))
	if s == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(s) {
		goto O
	}
	p = 1
	k = f + 1
	l = base.F64_reinterpret_i64(s)
e:
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = l
	D = base.I32_wrap_i64(p)
	if uint32(D) < 3 {
		goto m
	}
	cB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC == cB {
		goto m
	}
	if uint32(g) < uint32(aC) {
		goto P
	}
	cC = *(*int32)(unsafe.Add(a, _consts[30]))
	aD = int32(uint32(g) >> 5)
	aE = cC + aD&134217472 + aD&224
	d2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	d3 = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if d2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(d3^-1) == 0 {
		goto m
	}
P:
	cD = *(*int32)(unsafe.Add(a, _consts[31]))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(g)>>9)))) = uint8(cE)
m:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = i + cF
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bm
	ff = *(*float64)(unsafe.Add(a, uint32(aF)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ff
	if bm != 6 {
		goto Q
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d5
	Fn1540(m, b+768, b+400)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(bn+-1) {
		goto R
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto t
	}
u:
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ep
	Fn1715(m, b+3072, b+288, b+272, b+256)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
v:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ae
	if 1 < uint64(ae+-1) {
		goto S
	}
	bM = float64(0)
	if base.F64_gt(ag, bM)|base.F64_lt(ag, bM) == 1 {
		f = k
		goto b
	}
w:
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if p != 1 {
		goto T
	}
	if bt != 1 {
		goto f
	}
	if base.F64_eq(l, bN) != 0 {
		f = k
		goto b
	}
f:
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = i + cO
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	fh = *(*float64)(unsafe.Add(a, uint32(aH)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = fh
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eB
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[12]))))
	U = aI * 12
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	cP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	if uint32(cP) <= uint32(E) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))) = E + aJ
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cR = 37
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(E)>>4)))) = uint8(cR)
	y = E
V:
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cT+y))) = g
	aK = 0
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = cU + y + aK
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aL)+16)) = uint8(aK)
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cV+y)+4)) = 1
	aM = i + y
	*(*uint8)(unsafe.Add(a, uint32(aM)+16)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(aM)+8)) = l
	cW = 0
	aN = Fn2516(m, cW, 6)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = aN + cX
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aO))) = cs + 5
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = i + aP
	fi = *(*float64)(unsafe.Add(a, uint32(aQ)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aP)
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	eC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	Fn1722(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bv+-1) {
		goto W
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l5)))
	bP = float64(0)
	aR = base.F64_gt(bO, bP) | base.F64_lt(bO, bP)
	if aR != 0 {
		goto x
	}
	if aR != 0 {
		goto X
	}
	bQ = float64(1)
Y:
	N = bQ
	F = 2
n:
	aU = b + 864
	c1 = 2
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[12]))))
	V = aV * 12
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	if uint32(c2) <= uint32(G) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))) = G + aW
	c3 = *(*int32)(unsafe.Add(a, _consts[15]))
	c4 = 7
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(G)>>4)))) = uint8(c4)
	H = G
aa:
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_convert_i32_u(H)
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[2]))
	I = c7 + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(c1)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	aX = H + 16
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto ab
	}
	aZ = aY
ac:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aZ
	fk = *(*float64)(unsafe.Add(a, uint32(b)+864))
	z = i + base.I32_trunc_sat_f64_u(fk)
	c8 = 6
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = base.F64_convert_i32_u(aN)
	c9 = 2
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(c9)
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	if a0 != 0 {
		goto ad
	}
	da = 0
	db = m.G0
	o = db - 32
	m.G0 = o
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[55])))
	W = Fn2607(m, A, A)
	a = m.M
	a1 = A << 3
	if a1 == da {
		goto ae
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	dd = *(*int32)(unsafe.Add(a, uint32(X+W)+4))
	base.MemoryCopy(m, X+dd, X+67088, a1)
ae:
	if A < 1 {
		goto af
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = 67088
	Z = de
	aa = df
ag:
	bw = *(*int64)(unsafe.Add(a, uint32(aa+Y)))
	if bw&-8796093022208 != -1618481116086272 {
		a2 = aa
		goto ah
	}
	dg = Fn2616(m, base.I32_wrap_i64(bw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(dg)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bx
	eL = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = eL
	Fn2613(m, W, Z, o)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = dh
ah:
	a3 = Z + 1
	if A != a3 {
		Y = Y + 8
		Z = a3
		aa = a2
		goto ag
	}
af:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(W)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	eM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eO
	Fn1489(m, b+3072, b+96, 1052288, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
ai:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	eP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eW
	Fn2474(m, b+3072, b+64, b+48, b+32, b+16, b)
	a = m.M
	dj = m.ExcPending
	if dj == 0 {
		f = k
		goto b
	}
a:
	return
A:
	bY = Fn2538(m, ai, 37)
	a = m.M
	g = bY
	goto B
k:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	m.G0 = b + 3088
	return
r:
	if v != 33 {
		goto aj
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dw
	w = b + 848
	b8 = 0
	b9 = m.G0
	c = b9 - 48
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	e5 = *(*float64)(unsafe.Add(a, uint32(b+688)))
	P = ar + base.I32_trunc_sat_f64_u(e5)
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if ca == b8 {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if cb != 0 {
		goto al
	}
ak:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a8
g:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
	dx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dx
	as = base.I32_wrap_i64(ba)
	if as == 33 {
		goto am
	}
	if as != 6 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
y:
	m.G0 = c + 48
	dA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dB
	cd = Fn2628(m, b+672, 7664, 6)
	a = m.M
	bD = base.F64_convert_i32_s(cd)
ao:
	if base.F64_ne(bD, float64(0)) != 0 {
		goto L
	}
	goto j
E:
	if a7 == 0 {
		goto j
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	b7 = Fn2522(m, b+704)
	a = m.M
	if b7 == 0 {
		goto j
	}
	goto r
aj:
	bD = base.F64_convert_i32_u(base.B2i32(2 < uint32(v&-5)) & base.B2i32(v&-129 != 67))
	goto ao
al:
	cc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ar+cc)))
	if q == 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a9
		goto g
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto g
	}
	if q&4398046511104 != 0 {
		Fn2517(m, c+32, q)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
an:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto y
am:
	dy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dz
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	e6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e6))
	goto y
F:
	if v == 6 {
		goto ap
	}
	bE = float64(0)
aq:
	bF = bE
	goto K
H:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	r = *(*int64)(unsafe.Add(a, uint32(at+ci)))
	if r == 0 {
		bc = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bc
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bc
		goto c
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto c
	}
	if r&4398046511104 != 0 {
		Fn2517(m, d+32, r)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto s
I:
	dF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dG
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	e8 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e8))
	goto s
ap:
	bE = float64(1)
	goto aq
l:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if eX != 0 {
		goto ar
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(fl) == 0 {
		goto k
	}
ar:
	dk = 0
	dl = m.G0
	h = dl - 16
	m.G0 = h
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	fm = *(*float64)(unsafe.Add(a, _consts[50]))
	ab = a4 + base.I32_trunc_sat_f64_u(fm)
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(dm) < 5 {
		goto as
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 4 < uint32(dn) {
		goto at
	}
as:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(h))) = bz
h:
	dp = 0
	eY = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[49])) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[50])) = eZ
	m.G0 = h + 16
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e1
	Fn1016(m, b+3072, b+512)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto k
N:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	Fn1121(m, b+3072, b+544)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	af = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+976))
	T = i + base.I32_trunc_sat_f64_u(fe)
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cx) < 3 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cy) <= 2 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t = *(*int64)(unsafe.Add(a, uint32(i+cz)+16))
	if t == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(t) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
p:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(bl+-1) {
		goto av
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		p = ad
		k = f
		l = af
		goto e
	}
	goto l
z:
	p = bj
	k = f + 1
	l = bH
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ay)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	dW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dW
	Fn1616(m, b+3072, b+496, f)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bj = dX
	bH = fd
	goto z
O:
	if s&4398046511104 == 0 {
		goto aw
	}
	aA = b + 3072
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	fc = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	ac = dV
	bG = fc
ax:
	if base.I32_wrap_i64(ac) != 0 {
		bj = ac
		bH = bG
		goto z
	}
	goto d
aw:
	ac = int64(uint64(s)>>43) & 255
	bG = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto ax
o:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bk
	goto p
au:
	if t&4398046511104 != 0 {
		aB = b + 784
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
av:
	if bl == 0 {
		p = ad
		k = f
		l = af
		goto e
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	cA = Fn2522(m, b+528)
	a = m.M
	if cA != 0 {
		goto l
	}
	p = ad
	k = f
	l = af
	goto e
Q:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	Fn2647(m, b+3072, b+480, 67064, 1466648)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = fg
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	ei = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	Fn1722(m, b+3072, b+464, b+448, b+432, b+416)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto v
t:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	Fn2647(m, b+912, b+368, 67064, 1074536)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ec
	Fn1722(m, b+3072, b+352, b+336, b+320, b+304)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto v
R:
	if bn == 0 {
		goto u
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d7
	cG = Fn2522(m, b+384)
	a = m.M
	if cG == 0 {
		goto u
	}
	goto t
S:
	if ae == 0 {
		goto w
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eu
	cM = Fn2522(m, b+240)
	a = m.M
	if cM != 0 {
		f = k
		goto b
	}
	goto w
T:
	aG = base.I32_wrap_i64(bt)
	if D&-129 != 67 {
		goto ay
	}
	if aG&-129 == 67 {
		goto az
	}
ay:
	if D != aG {
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(bN) {
		f = k
		goto b
	}
	goto f
az:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ey
	cN = Fn2629(m, b+224, b+208)
	a = m.M
	if cN != 0 {
		f = k
		goto b
	}
	goto f
U:
	cS = Fn2538(m, aJ, 37)
	a = m.M
	y = cS
	goto V
x:
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	Fn2647(m, b+3072, b+112, 6248, 1074608)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3080)))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	N = fj
	F = c0
	goto n
W:
	aS = 2
	if base.B2i32(bv == 0) == 0 {
		goto aA
	}
	N = float64(1)
	F = aS
	goto n
X:
	bQ = float64(0)
	goto Y
aA:
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eI
	aT = Fn2522(m, b+128)
	a = m.M
	if aT != 0 {
		goto x
	}
	if aT != 0 {
		goto aB
	}
	bR = float64(1)
aC:
	N = bR
	F = aS
	goto n
aB:
	bR = float64(0)
	goto aC
Z:
	c5 = Fn2538(m, aW, 7)
	a = m.M
	H = c5
	goto aa
ab:
	aZ = aX
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(a0)
	goto ai
at:
	do = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = *(*int64)(unsafe.Add(a, uint32(a4+do)+32))
	if u == 0 {
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = bA
		*(*int64)(unsafe.Add(a, uint32(h))) = bA
		goto h
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = u
		goto h
	}
	if u&4398046511104 != 0 {
		Fn2517(m, h, u)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto h
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, aL, b, W, E, h, F, G, H, X, aM, aN, aO, s, k, I int32
	var t, u, aP, aQ, aR, aS, Y, Z, aT, aU, aa, J, K, v, ab, aV int32
	var aW, ac, aX, ad, aY, ae, af, e, f, c, d, ag, aZ, a0, a1, a2 int32
	var ah, a3, a4, a5, a6, L, a7, a8, a9, ai, ba, aj, ak, bb, bc, bd int32
	var be, al, bf, am, an, bg, bh, bi, bj, ao, A, ap, i, bk, bl, bm int32
	var bn, bo, N, n, q, bp, bq, br, aq, bs, bt, bu, w, bv, l, bw int32
	var bx, by, ar, as, O, at, au, bz, P, bA, bB, bC, bD, bE, bF, bG int32
	var Q, R, B, av, g, bH, bI, x, aw, bJ, ax, y, ay, bK, j, az float64
	var bL, aA, bM, S, bN, aB, bO float64
	var r, bP, bQ, C, bR, bS, bT, bU, bV, bW, D, bX, bY, bZ, b0, aC int64
	var aD, aE, aF, T, b1, b2, b3, aG, b4, b5, b6, b7, b8, b9, z, ca int64
	var cb, cc, cd, aH, aI, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, o int64
	var co, U, aJ, cp, cq, V, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, aK int64
	_, _, _ = aU, aV, a1
	p = 0
	aL = m.G0
	b = aL - 2800
	m.G0 = b
	W = -1
	E = p
	h = p
	F = p
	G = p
	H = p
	Q = float64(0)
	X = p
v:
	if W == 1 {
		e = E
		f = F
		c = G
		d = H
		g = Q
		ag = X
		goto g
	}
	if 33030144 <= uint32(b+640) {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aM-(b+640)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = Q
	Fn936(m, b+640)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = aO
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	k = s + l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+992)))
	R = *(*float64)(unsafe.Add(a, uint32(k)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = base.I64_extend_i32_u(I) & 255
	t = k + 992
	u = k + 984
	B = base.F64_convert_i32_u(l1)
	if 1 < uint32((I+-1)&255) {
		goto w
	}
	av = float64(0)
	if base.F64_gt(R, av)|base.F64_lt(R, av) == 1 {
		goto i
	}
j:
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(u))) = 4607182418800017408
	aS = 0
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[51])) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	if Y < aT {
		ad = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = B
	aU = 0
	aa = *(*int32)(unsafe.Add(a, _consts[51]))
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	if aa <= J {
		ab = J
		goto x
	}
	K = J
y:
	if K != 0 {
		goto z
	}
	v = 8
A:
	if v < aa {
		K = v
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = v
	ab = v
x:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = Fn932(m, aW, ab*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = ac
	if ac != 0 {
		goto B
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 2800
	return
D:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if bG != 2 {
		goto E
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	goto d
a:
	by = int32(m.ExcTag)
	cH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if by == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
g:
	if ag != 0 {
		goto H
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	Fn1715(m, b+552, b+272, b+256, b+240)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 2
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	ah = a0
I:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ah + -1
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	if a4 != 7 {
		goto e
	}
	bH = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1024)))
	if a5 != 7 {
		goto e
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+1016))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		l = h
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	Fn395(m, b+504, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = x
	T = base.I64_extend_i32_u(L) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = T
	if 1 < uint32((L+-1)&255) {
		goto J
	}
	aw = float64(0)
	if base.F64_gt(x, aw)|base.F64_lt(x, aw) == 1 {
		goto l
	}
	y = x
	z = T
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = z
	if 1 < uint64(z+-1) {
		goto K
	}
	ay = float64(0)
	if base.F64_gt(y, ay)|base.F64_lt(y, ay) == 1 {
		goto n
	}
	l = h
b:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if bw != 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	Fn2534(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto C
i:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = B
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bW
	Fn1722(m, l0, b+336, b+320, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
w:
	if I&255 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = B
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	aP = Fn2522(m, b+352)
	a = m.M
	if aP == 0 {
		goto j
	}
	goto i
k:
	aY = *(*int32)(unsafe.Add(a, _consts[57]))
	ae = aY + ad*164 + -164
	af = b + 372
	if af == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	e = t
	f = u
	c = k
	d = s
	g = B
	ag = 0
	goto g
B:
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = aX
	goto k
z:
	v = K << 1
	goto A
L:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[51]))
	aE = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 1
	ah = a2
	goto I
l:
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b3
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	*(*float64)(unsafe.Add(a, uint32(l3))) = bJ
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1024)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aG
	ax = *(*float64)(unsafe.Add(a, uint32(c)+1016))
	*(*float64)(unsafe.Add(a, uint32(l2))) = ax
	a8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1008)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(c)+1000)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	a9 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	if ai == a9 {
		goto o
	}
	if uint32(l1) < uint32(ai) {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, _consts[30]))
	aj = int32(uint32(l1) >> 5)
	ak = ba + aj&134217472 + aj&224
	b4 = *(*int64)(unsafe.Add(a, uint32(ak)))
	b5 = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if b4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b5^-1) == 0 {
		goto o
	}
M:
	bb = *(*int32)(unsafe.Add(a, _consts[31]))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(l1)>>9)))) = uint8(bc)
o:
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1024)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(c)+1016)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	be = 0
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	if al == be {
		goto p
	}
	if uint32(l1) < uint32(al) {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, _consts[30]))
	am = int32(uint32(l1) >> 5)
	an = bf + am&134217472 + am&224
	b6 = *(*int64)(unsafe.Add(a, uint32(an)))
	b7 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b7^-1) == 0 {
		goto p
	}
N:
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(l1)>>9)))) = uint8(bh)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	Fn168(m, b+488, l1, b+208)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = ax
	z = aG
	goto m
J:
	if L&255 == 0 {
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	a7 = Fn2522(m, b+224)
	a = m.M
	if a7 == 0 {
		y = x
		z = T
		goto m
	}
	goto l
n:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = base.I32_trunc_sat_f64_u(bK)
	A = d + ao
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = h
	j = float64(0)
O:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	if ap == 72 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	Fn1723(m, b+472, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+472))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = az
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aI
	if aH != aI {
		goto Q
	}
	if base.F64_lt(j, az) == 0 {
		l = i
		goto b
	}
R:
	if ap&-129 != 67 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	Fn1119(m, b+408, b+96, b+80)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	w = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	Fn168(m, b+376, l1, b+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	bN = *(*float64)(unsafe.Add(a, uint32(b)+584))
	aB = base.F64_add(bN, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l3))) = aB
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	i = w
	j = aB
	goto O
K:
	if z == 0 {
		l = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cb
	bj = Fn2522(m, b+192)
	a = m.M
	if bj == 0 {
		l = h
		goto b
	}
	goto n
S:
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	Fn1716(m, b+392, b+128, b+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cA
	w = i
	goto f
q:
	if 2147483646 < uint32(n) {
		goto r
	}
	if base.F64_ne(j, base.F64_convert_i32_u(n)) != 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bp) <= uint32(n) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bq) <= uint32(n) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+br+n<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto T
	}
	S = base.F64_reinterpret_i64(o)
	V = 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = S
	w = q
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	if base.F64_gt(j, float64(0)) != 0 {
		goto U
	}
	N = 0
V:
	n = N
	q = N
	goto q
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	bm = Fn2641(m, b+160, b+144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		l = i
		goto b
	}
	goto R
P:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(j, base.F64_convert_i32_u(bl)) == 0 {
		l = i
		goto b
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto t
	}
	n = base.I32_trunc_sat_f64_u(j)
	q = i
	goto q
U:
	N = -1
	goto V
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	Fn1716(m, b+584, b+64, b+48)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	w = q
	goto f
c:
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	cp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	Fn1616(m, b+440, b+32, n)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+440))
	S = bM
	V = cq
	goto s
T:
	if o&4398046511104 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = g
	aq = b + 456
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+464))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+456))
	aA = bL
	U = co
X:
	if base.I32_wrap_i64(U) != 0 {
		S = aA
		V = U
		goto s
	}
	goto c
W:
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	U = int64(uint64(o)>>43) & 255
	goto X
F:
	ar = int32(cH)
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	O = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = b + 372
	au = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if au == 0 {
		goto u
	}
	if at == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if bz == at {
		goto Y
	}
	P = 0
Z:
	if P != 0 {
		bO = *(*float64)(unsafe.Add(a, uint32(b)+2792))
		bA = *(*int32)(unsafe.Add(a, uint32(b)+2788))
		bB = *(*int32)(unsafe.Add(a, uint32(b)+2784))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+2780))
		bD = *(*int32)(unsafe.Add(a, uint32(b)+2776))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+2772))
		W = P
		E = bD
		h = bE
		F = bC
		G = bB
		H = bA
		Q = bO
		X = as
		goto v
	}
	Fn21(m, O, as)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	P = au
	goto Z
E:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto d
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, aU, aV, D, k, R, aW, aX, S, aY, aZ, a0 int32
	var a1, T, U, E, z, a2, a3, a4, w, A, V, a5, W, a6, F, X int32
	var Y, a7, a8, Z, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, G, bj int32
	var bk, aa, bl, bm, bn, bo, bp, bq, br, ab, bs, bt, bu, ac, bv, ad int32
	var bw, bx, by, bz, H, I, J int32
	var d, K, p, e, q, bA, bB, bC, bD, bE, bF, ae, bG, bH, bI, bJ int64
	var bK, bL, af, bM, bN, bO, bP, bQ, bR, bS, ag, ah, ai, aj, ak, B int64
	var al, am, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, L, ca, cb, cc, cd, ce, cf, N, cg, ch, r, ci, cj int64
	var an, ao, ck, cl, cm, cn, co, cp, ap, cq, cr, aq, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, ar, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, as, cO, cP, cQ, cR, at, cS, C, cT, cU, cV, cW, cX int64
	var cY, x, cZ, c0, s, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, O int64
	var db, au, dc, dd, g, h, l, de, df, av, aw, ax, dg, dh, di, dj int64
	var dk, dl, dm, dn int64
	var ay, az, do, f, t, c, dp, dq, dr, ds, o, dt, aA, aB, aC, P float64
	var aD, aE, u, v, du, dv, aF, dw, dx, dy, aG, dz, dA, dB, aH, aI float64
	var Q, aJ, y, aK, aL, aM, i, j, n, aN, aO, aP, dC float64
	_ = aU
	aQ = m.G0
	b = aQ - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+960)) < 131073 {
		goto h
	}
	Fn936(m, b+960)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	ay = float64(0)
	az = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aT != 7 {
		goto t
	}
	do = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		aw = d
		ax = K
		aO = ay
		aP = az
		goto u
	}
t:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	k = D + l2
	R = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	p = d
	e = K
	f = ay
	t = az
	c = float64(0)
	q = 0
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	Fn2647(m, b+3008, b+720, 87808, 1335608)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if bC != 1 {
		goto j
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_ne(dp, float64(5)) != 0 {
		goto j
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	Fn2647(m, b+3008, b+704, 87880, 1335680)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bF
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dq
	dr = *(*float64)(unsafe.Add(a, uint32(l8)))
	S = base.I32_trunc_sat_f64_u(dr)
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if ae != 7 {
		goto v
	}
	if S == 0 {
		goto w
	}
v:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bH
	Fn495(m, b+912, b, b+688)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ae != 72 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D+S)+12))
	if aZ == 0 {
		goto y
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	Fn2647(m, b+3008, b+608, 68536, 1336976)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ds
	af = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l8)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	Fn1715(m, b+896, b+592, b+576, b+560)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	Fn2647(m, b+3008, b+496, 82640, 1337048)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dt
	if 1 < uint64(L+-1) {
		goto z
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto d
	}
	r = e
	u = f
	v = c
c:
	bh = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+3632)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(k)+3624)) = 4607182418800017408
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3664)))
	if bi != 1 {
		goto l
	}
	du = *(*float64)(unsafe.Add(a, uint32(k)+3656))
	if base.F64_ne(du, float64(0)) != 0 {
		goto l
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cj
m:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	Fn496(m, b+3008, b+320, b+304, b+288)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(k)+3656))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(k)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = dx
	if ar != 1 {
		goto A
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
B:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	dy = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aG = base.F64_add(dy, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aG
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+3664)) = uint8(bo)
	*(*float64)(unsafe.Add(a, uint32(k)+3656)) = aG
	g = p
	h = r
	i = u
	j = t
	n = v
	l = q
b:
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	Fn2647(m, b+3008, b+32, 87832, 1338632)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = av
	*(*float64)(unsafe.Add(a, uint32(l5))) = aN
	if base.I32_wrap_i64(av) != 7 {
		p = g
		e = h
		f = i
		t = j
		c = n
		q = l
		goto i
	}
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		p = g
		e = h
		f = i
		t = j
		c = n
		q = l
		goto i
	}
	aw = g
	ax = h
	aO = i
	aP = j
u:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aP
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz == 0 {
		goto C
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	H = b + 16
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto n
	}
	if I&2147483519 == 67 {
		goto n
	}
	dC = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dC) != 0) != 0 {
		J = H
		goto D
	}
n:
	J = b
D:
	dk = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
E:
	m.G0 = b + 3024
	return
a:
	return
j:
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	Fn2647(m, b+3008, b+256, 87808, 1338344)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if cL != 1 {
		goto o
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.F64_ne(dz, float64(22)) != 0 {
		goto o
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	Fn2647(m, b+3008, b+240, 87960, 1338416)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cO
	if base.I32_wrap_i64(as) != 7 {
		g = p
		h = e
		i = f
		j = t
		n = c
		l = q
		goto b
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dA) != 0 {
		g = p
		h = e
		i = f
		j = t
		n = c
		l = q
		goto b
	}
o:
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	Fn2647(m, b+3008, b+224, 87808, 1338488)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cR
	at = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	dB = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ab = base.B2i32(at == 1) & base.F64_eq(dB, float64(30))
	aH = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aH
	if ab != 1 {
		Q = aH
		goto F
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cS
	C = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	aI = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = aI
	if 2 <= uint64(C+-1) {
		goto G
	}
	Q = aI
F:
	aJ = float64(0)
	if base.F64_gt(Q, aJ)|base.F64_lt(Q, aJ) != 1 {
		goto e
	}
	g = p
	h = e
	i = f
	j = t
	n = c
	l = q
	goto b
d:
	aE = float64(1)
	r = 2
	u = aE
	v = aE
	goto c
w:
	aC = float64(0)
	if base.F64_gt(c, aC)|base.F64_lt(c, aC) != 0 {
		r = e
		u = f
		v = c
		goto c
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	Fn495(m, b+896, b, b+464)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	Fn2647(m, b+880, b+448, 82640, 1337120)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+880))
	N = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = P
	if 1 < uint64(N+-1) {
		goto H
	}
	aD = float64(0)
	if base.F64_gt(P, aD)|base.F64_lt(P, aD) == 1 {
		goto d
	}
	r = e
	u = f
	v = c
	goto c
x:
	bY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	Fn2647(m, b+848, b+672, 68536, 1478960)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	Fn1715(m, b+3008, b+656, b+640, b+624)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto k
y:
	T = 72
	U = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[12]))))
	E = R * 12
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if uint32(a2) <= uint32(z) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = z + U
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(z)>>4)))) = uint8(T)
	w = z
J:
	A = D + w
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	bR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	V = b + 544
	o = *(*float64)(unsafe.Add(a, uint32(V)))
	ag = *(*int64)(unsafe.Add(a, uint32(V)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto f
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	ai = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ai) {
		goto L
	}
	aj = ai
M:
	B = aj
p:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = a8 + w
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	if B == 0 {
		goto N
	}
	al = B
O:
	*(*int64)(unsafe.Add(a, uint32(Z+a7)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(w)
	bT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l8)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn1169(m, b+3008, b+528, b+512)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bX
	goto k
I:
	a4 = Fn2538(m, U, T)
	a = m.M
	w = a4
	goto J
f:
	B = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto p
K:
	if base.F64_ge(o, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
Q:
	B = base.I64_extend_i32_u(Y) | -2212217395085312
	goto p
L:
	aj = 9221120237041090560
	goto M
q:
	a5 = 0
	W = Fn2516(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	F = W + a6
	ak = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(o, float64(0))
	if uint64(ak) < 4294967296 {
		goto R
	}
	X = 2
S:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	Y = W
	goto Q
R:
	X = 1
	goto S
N:
	al = -2243003720663040
	goto O
z:
	if L == 0 {
		r = e
		u = f
		v = c
		goto c
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	bd = Fn2522(m, b+480)
	a = m.M
	if bd != 0 {
		goto d
	}
	r = e
	u = f
	v = c
	goto c
H:
	if N == 0 {
		r = e
		u = f
		v = c
		goto c
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ch
	bg = Fn2522(m, b+432)
	a = m.M
	if bg == 0 {
		r = e
		u = f
		v = c
		goto c
	}
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if G < 6 {
		goto g
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dv) == 0) != 0 {
		goto g
	}
	if G|128 == 195 {
		goto g
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	ao = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ao
	ck = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	Fn1160(m, b+3008, b+416, b+400)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
T:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cr
	aq = 4681549537012088832
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	Fn1201(m, b+864, b+384, b+368)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3664)))
	aF = *(*float64)(unsafe.Add(a, uint32(k)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(aa) & 255
	cs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cs != 1 {
		goto r
	}
	if aa&255 != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	dw = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(aF, dw)
	goto m
g:
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cp
	goto T
r:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cw
	Fn1534(m, b+3008, b+352, b+336)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	goto m
A:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	Fn1022(m, b+768, b+272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto B
e:
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	Fn2647(m, b+3008, b+192, 87864, 1338560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cY
	if q == 6 {
		x = p
		y = t
		goto U
	}
	bu = 0
	ac = Fn2516(m, bu, 6)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = ac + bv
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 579
	x = 6
	y = base.F64_convert_i32_u(ac)
U:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	Fn494(m, b+3008, b+176, l2, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	db = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = db
	if 1 < uint64(O+-1) {
		goto V
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto s
	}
	g = x
	h = e
	i = f
	j = y
	n = c
	l = 6
	goto b
G:
	if C == 0 {
		goto e
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	bs = Fn2522(m, b+208)
	a = m.M
	if bs != 0 {
		g = p
		h = e
		i = f
		j = t
		n = c
		l = q
		goto b
	}
	goto e
s:
	aM = float64(1)
	g = x
	h = 2
	i = aM
	j = y
	n = aM
	l = 6
	goto b
V:
	au = 6
	if O == 0 {
		g = x
		h = e
		i = f
		j = y
		n = c
		l = au
		goto b
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	bx = Fn2522(m, b+48)
	a = m.M
	if bx == 0 {
		g = x
		h = e
		i = f
		j = y
		n = c
		l = au
		goto b
	}
	goto s
C:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto E
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, j, aq, ar, n, o, d, as, at, au, v, av, aw int32
	var ax, ay, w, g, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, p int32
	var aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, a4, r, s, t int32
	var c, y, z, a5, a6, a7, a8, A, B, a9, ba, C, h, D, E, bb int64
	var F, bc, G, H, I, J, K, L, N, O, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, P, Q, bv int64
	var R, bw, bx, by, bz, bA, bB, bC, S, T, U, V, W, X, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ, bR, bS int64
	var bT, bU, aa, ab, bV, bW, ac, bX, ad, ae, bY, bZ, b0, b1, b2, b3 int64
	var af, ag, b4, b5, b6, b7, k, b8, b9, ca, cb, cc, ah, cd, ai, ce int64
	var cf, aj, cg, ch, ak, ci, cj, al, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, f, cw, cx, u, am, cy, cz, l, cA, cB, cC float64
	an = m.G0
	b = an - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+960)) < 131073 {
		goto k
	}
	Fn936(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn1160(m, b+928, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = 4679687514070450176
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn1201(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(ct)
	d = n + o
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(as) < 2 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(at) {
		goto t
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn1616(m, b+912, b+528, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	Fn1585(m, b+768, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	K = 4679689713093705728
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn1200(m, b+896, b+496, b+480)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O&4294967167 != 67 {
		goto v
	}
	if N&4294967167 != 67 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn2622(m, b+880, b+432, b+416)
	a = m.M
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < 3 {
		am = float64(2)
		goto w
	}
	f = float64(2)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(g) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(g) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+aB+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1616(m, b+768, b+368, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn1585(m, b+768, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 4679690812605333504
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn1200(m, b+864, b+336, b+320)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+872))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if X&4294967167 != 67 {
		goto C
	}
	if W&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn2622(m, b+848, b+272, b+256)
	a = m.M
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	u = base.F64_add(f, float64(1))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(aG)) != 0 {
		f = u
		goto x
	}
	am = u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
s:
	if j < 6 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn1160(m, b+768, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
D:
	aa = 4679691912116961280
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn1201(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	p = base.I32_wrap_i64(ac)
	if p < 6 {
		goto j
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn1160(m, b+768, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
E:
	af = 4679694111140216832
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1201(m, b+768, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto F
	}
	e = base.I32_trunc_sat_f64_u(l)
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	if aL != e {
		goto G
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = aM
G:
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	if aN != e {
		goto H
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = aO
H:
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	if aP != e {
		goto I
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aQ
I:
	aR = *(*int32)(unsafe.Add(a, _consts[38]))
	if aR != e {
		goto J
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = aS
J:
	aT = *(*int32)(unsafe.Add(a, _consts[40]))
	if aT != e {
		goto K
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aU
K:
	aV = *(*int32)(unsafe.Add(a, _consts[42]))
	if aV != e {
		goto L
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = aW
L:
	aX = *(*int32)(unsafe.Add(a, _consts[44]))
	if aX != e {
		goto M
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = aY
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ != e {
		goto N
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = a0
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn1534(m, b+768, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	q = base.I32_wrap_i64(ah)
	if q < 6 {
		goto c
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn1160(m, b+832, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	al = 4679695210651844608
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn1201(m, b+816, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		t = r
		goto Q
	}
q:
	t = b
Q:
	co = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
R:
	m.G0 = b + 3008
	return
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+au)+8))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		v = b + 768
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn1037(m, b+768, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto l
v:
	if O != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cu, cv)
	goto l
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto y
S:
	w = -1
	goto T
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	goto g
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn1154(m, b+768, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	goto B
z:
	if i&4398046511104 != 0 {
		x = b + 768
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn1037(m, b+768, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	goto o
C:
	if X != 1 {
		goto h
	}
	if W != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cw, cx)
	goto o
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	goto D
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	goto E
c:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	goto O
F:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b8 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cA)
	goto c
P:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto R
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aS, b, aT, aU, i, d, aV, aW, u, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, v, a7, a8, a9, ba, K, bb, L, N, w, l, bc, bd int32
	var be, bf, n, bg, bh, o, O, P, Q, h, R, S, bi, bj, f, bk int32
	var j, x, T, y, bl, bm, bn, z, A, B, bo, bp, U, V, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, W, bE, X, Y int32
	var C, p, bF, bG, bH, bI, q, bJ, bK, r, Z, aa, ab, e, bL, bM int32
	var bN, ac, bO, bP, g, bQ, k, D, ad, E, bR, bS, bT, F, G, H int32
	var bU, bV, ae, af, bW, bX, bY int32
	var c, ag, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ah, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, I, co, cp, cq int64
	var ai, aj, cr, cs, ct, ak, al, cu, cv, am, cw, cx, an, ao, cy, cz int64
	var cA, cB, cC, cD, cE, cF, s, ap, cG, cH, cI, cJ, aq, ar, cK, as int64
	var cL, cM, cN, cO, t, cP, cQ, cR, cS, cT, at, cU, cV, cW, J, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, au, av, c6, c7, c8, c9, da, db int64
	var aw, ax, ay, dc, dd, de, az, aA, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, aB, aC, du, aD, dv, dw, dx, aE, aF int64
	var dy, dz, dA, dB, dC, dD, aG int64
	var aH, dE, dF, aI, aJ, aK, aL, aM, aN, dG, aO, aP, dH, dI, dJ, dK float64
	var aQ, aR, dL, dM, dN float64
	aS = m.G0
	b = aS - 5328
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+1184)) < 131073 {
		goto g
	}
	Fn936(m, b+1184)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	aH = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	d = i + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
	dE = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bZ
	Fn2647(m, b+1136, b+832, 72328, 1304000)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	Fn1722(m, b+3280, b+816, b+800, b+784, b+768)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	dF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dF
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto n
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto h
	}
b:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bY == 0 {
		goto o
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
p:
	m.G0 = b + 5328
	return
a:
	return
h:
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ah+-1) {
		goto q
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto i
	}
	goto b
n:
	if u&255 == 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b9
	aX = Fn2522(m, b+752)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto h
i:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	Fn165(m, b+1168, l1, b+720)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	Fn2647(m, b+1152, b+704, 104504, 1304072)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	Fn187(m, b+1088, l1, b+688)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	Fn1713(m, b+1072, b+672, b+656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = I
	co = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = co
	if 1 < uint64(I+-1) {
		goto r
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto c
	}
	goto b
q:
	if ah == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cb
	aY = Fn2522(m, b+736)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto i
c:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	Fn2647(m, b+3280, b+624, 97912, 1304144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cs
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 33030144 <= uint32(b+3280) {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+3280)) < 131073 {
		goto j
	}
	Fn936(m, b+3280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
j:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ak
	v = base.I32_wrap_i64(ct)
	if v < 6 {
		goto d
	}
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dG) == 0) != 0 {
		goto d
	}
	if v|128 == 195 {
		goto d
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = al
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	am = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	Fn1160(m, b+3264, b+608, b+592)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
s:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = an
	ao = 4681497859965583360
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	Fn1201(m, b+1056, b+576, b+560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cF
	Fn1715(m, b+3280, b+544, b+528, b+512)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = s
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	if 1 < uint64(s+-1) {
		goto t
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto e
	}
k:
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	W = b + 1024
	bE = 4
	X = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[12]))))
	C = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	if uint32(bF) <= uint32(p) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))) = p + Y
	bG = *(*int32)(unsafe.Add(a, _consts[15]))
	bH = 7
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(p)>>4)))) = uint8(bH)
	q = p
v:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(q)
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	r = bK + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bJ)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Z = q + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto w
	}
	ab = aa
x:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e = i + base.I32_trunc_sat_f64_u(dN)
	bL = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(dt)
	bM = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bM)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dM
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4679756233547186176
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	bN = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bN)
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	if ac != 0 {
		goto y
	}
	bO = 0
	bP = m.G0
	g = bP - 32
	m.G0 = g
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	D = Fn2607(m, k, k)
	a = m.M
	ad = k << 3
	if ad == bO {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	bR = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bR, E+104608, ad)
z:
	if k < 1 {
		goto A
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	F = 104608
	G = bS
	H = bT
B:
	aB = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aB&-8796093022208 != -1618481116086272 {
		ae = H
		goto C
	}
	bU = Fn2616(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bU)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aC
	du = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = du
	Fn2613(m, D, G, g)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = bV
C:
	af = G + 1
	if k != af {
		F = F + 8
		G = af
		H = ae
		goto B
	}
A:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	Fn1489(m, b+3280, b+64, 1067480, b+48)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
D:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aF
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dB
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn1720(m, b+3280, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
r:
	if I == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cq
	a3 = Fn2522(m, b+640)
	a = m.M
	if a3 != 0 {
		goto b
	}
	goto c
d:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cx
	goto s
e:
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	dH = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dH
	dI = *(*float64)(unsafe.Add(a, uint32(l4)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = b + 1008
	bb = 2
	L = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[12]))))
	w = L * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	if uint32(bc) <= uint32(l) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))) = l + N
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l)>>4)))) = uint8(be)
	n = l
F:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(n)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	o = bh + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	O = n + 16
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto G
	}
	Q = P
H:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	h = i + base.I32_trunc_sat_f64_u(dJ)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cJ)
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dI
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	if S != 0 {
		goto I
	}
	bi = 0
	bj = m.G0
	f = bj - 32
	m.G0 = f
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[67])))
	x = Fn2607(m, j, j)
	a = m.M
	T = j << 3
	if T == bi {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	bl = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bl, y+104576, T)
J:
	if j < 1 {
		goto K
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	z = 104576
	A = bm
	B = bn
L:
	aq = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aq&-8796093022208 != -1618481116086272 {
		U = B
		goto M
	}
	bo = Fn2616(m, base.I32_wrap_i64(aq))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bo)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ar
	cK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	Fn2613(m, x, A, f)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	U = bp
M:
	V = A + 1
	if j != V {
		z = z + 8
		A = V
		B = U
		goto L
	}
K:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(x)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	Fn1489(m, b+3280, b+480, 1067408, b+464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
N:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = t
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cT
	Fn1722(m, l4, b+448, b+432, b+416, b+400)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dK
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	Fn1713(m, l5, b+384, b+368)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cX
	if 1 < uint64(J+-1) {
		goto O
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto l
	}
f:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	Fn2647(m, b+960, b+304, 69760, 1304216)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	au = 4679756233547186176
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c9
	Fn1715(m, b+3280, b+288, b+272, b+256)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = db
	if 33030144 <= uint32(b+3280) {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bx-(b+3280)) < 131073 {
		goto m
	}
	Fn936(m, b+3280)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
m:
	dL = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = dL
	aw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aw
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ax
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ay
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	de = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = de
	Fn1718(m, b+3232, b+240, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	az = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	df = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	Fn300(m, b+3280, l1, b+192, b+176, b+160)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dk
	Fn2647(m, b+944, b+144, 88288, 1304288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	Fn2647(m, b+928, b+128, 97312, 1304360)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	Fn1715(m, b+1040, b+112, b+96, b+80)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto k
t:
	if s == 0 {
		goto e
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cH
	ba = Fn2522(m, b+496)
	a = m.M
	if ba != 0 {
		goto k
	}
	goto e
E:
	bf = Fn2538(m, N, 7)
	a = m.M
	n = bf
	goto F
G:
	Q = O
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(S)
	goto N
l:
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c3
	Fn558(m, b+976, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
O:
	if J == 0 {
		goto f
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cZ
	bt = Fn2522(m, b+352)
	a = m.M
	if bt == 0 {
		goto f
	}
	goto l
u:
	bI = Fn2538(m, Y, 7)
	a = m.M
	q = bI
	goto v
w:
	ab = Z
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ac)
	goto D
o:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto p
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, l, n int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, w, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, o, p, aE, aF, aG, x, aH, aI, y int32
	var z, aJ, aK, A, aL, aM, aN, aO, B, aP, aQ, aR int32
	var c, aS, aT, h, aU, aV, aW, C, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, q, r, be, bf, D, E, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s, bs, bt, bu, bv int64
	var bw, bx, by, bz, t, F, d, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, G, e, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, H, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, i, j, I, J, cd, ce, cf, cg, ch, ci, u, K, L, N, cj int64
	var ck, cl, cm, cn, co, cp, cq, f, cr, cs, ct, cu, cv, cw, O int64
	var k, cx, P, Q, cy, v, R, cz, S, T, cA, cB, U, cC, cD, cE float64
	var g float64
	_ = Z
	V = m.G0
	b = V - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+1056)) < 131073 {
		goto f
	}
	Fn936(m, b+1056)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aT
	Fn2647(m, b+3104, b+832, 87808, 1197224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	h = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	Z = base.B2i32(h != 1)
	if h != 1 {
		goto g
	}
	if base.F64_ne(k, float64(5))&base.F64_ne(k, float64(6)) != 0 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	Fn2647(m, b+3104, b+816, 87880, 1197296)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aW
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cx
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(C+-1) {
		goto n
	}
	P = *(*float64)(unsafe.Add(a, uint32(l6)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto h
	}
i:
	bY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	Fn2647(m, b+3104, b+608, 72696, 1197800)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if b0 != 1 {
		goto j
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.F64_ne(cA, float64(9)) != 0 {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b2
	Fn2647(m, b+992, b+592, 88296, 1197872)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = b + 992
o:
	i = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = i
	j = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	Fn2647(m, b+976, b+512, 97312, 1198160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cg
	Fn1715(m, b+3104, b+496, b+480, b+464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ci
	Fn2647(m, b+3104, b+448, 97344, 1198232)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	K = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = K
	*(*int64)(unsafe.Add(a, uint32(l7))) = K
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = u
	cB = *(*float64)(unsafe.Add(a, uint32(l7)))
	x = base.I32_trunc_sat_f64_u(cB)
	L = u & 4294967295
	if L != 7 {
		goto p
	}
	if x == 0 {
		goto k
	}
	g = float64(1)
	f = 2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = g
q:
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cu
	Fn208(m, b+3104, l2, b+384, b+368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	B = aO + l2
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+912)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(B)+904)) = 4607182418800017408
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 0 {
		goto r
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
s:
	m.G0 = b + 3120
	return
a:
	return
t:
	Fn2536(m, 42, 67584)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h != 1 {
		goto u
	}
	if base.F64_eq(k, float64(4)) != 0 {
		goto d
	}
u:
	if h != 1 {
		goto b
	}
	if base.F64_ne(k, float64(27)) != 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn208(m, b+3104, l2, b+352, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	Fn2647(m, b+1024, b+320, 68472, 1198448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn814(m, b+3104, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	s = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = v
	if 1 < uint64(s+-1) {
		goto v
	}
	R = float64(0)
	if base.F64_gt(v, R)|base.F64_lt(v, R) == 1 {
		goto l
	}
b:
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	Fn2647(m, b+3104, b+256, 87864, 1198592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	F = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = F
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l5))) = F
	if base.I32_wrap_i64(t) != 7 {
		goto w
	}
	cz = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		goto d
	}
w:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	as = Fn2516(m, aq, 6)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	w = as + at
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 573
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn825(m, b+3104, b+240, l2, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn2647(m, b+3104, b+128, 87832, 1198664)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	G = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l5))) = S
	if base.I32_wrap_i64(G) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto d
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	bM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	Fn825(m, b+3104, b+112, l2, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn2647(m, b+3104, b, 87832, 1198736)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	H = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l5))) = T
	if base.I32_wrap_i64(H) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto e
	}
	goto d
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	Fn2647(m, b+3104, b+784, 72696, 1197368)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if a1 != 1 {
		goto m
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.F64_ne(cy, float64(9)) != 0 {
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	Fn2647(m, b+992, b+768, 88296, 1197440)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = b + 992
x:
	q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	r = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	Fn2647(m, b+976, b+688, 97296, 1197728)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	D = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	Fn1722(m, b+1024, b+672, b+656, b+640, b+624)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto q
n:
	if C == 0 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aY
	ab = Fn2522(m, b+800)
	a = m.M
	if ab == 0 {
		goto i
	}
	goto h
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	Fn2647(m, b+992, b+752, 94312, 1197512)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
	af = Fn2628(m, b+736, 97024, 4)
	a = m.M
	if af == 0 {
		l = l7
		goto y
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	Fn2647(m, b+960, b+720, 94840, 1197584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	Fn2647(m, b+944, b+704, 88296, 1197656)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = b + 944
y:
	bc = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bd
	n = b + 976
	goto x
l:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	Fn2647(m, b+1008, b+272, 87880, 1198520)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l7))) = bx
	goto b
v:
	if s == 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	an = Fn2522(m, b+288)
	a = m.M
	if an == 0 {
		goto b
	}
	goto l
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	Fn2647(m, b+992, b+576, 94312, 1197944)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	aB = Fn2628(m, b+560, 97024, 4)
	a = m.M
	if aB == 0 {
		o = l7
		goto z
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	Fn2647(m, b+960, b+544, 94840, 1198016)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ca
	Fn2647(m, b+944, b+528, 88296, 1198088)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = b + 944
z:
	cb = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cc
	p = b + 976
	goto o
k:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ck
	Fn2647(m, b+3104, b+432, 93944, 1198304)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	y = 0
	z = base.B2i32(aI != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cC) != y)
	if z == y {
		goto A
	}
	g = base.F64_convert_i32_u(z)
	f = 2
	goto c
p:
	U = float64(1)
	N = 2
	if L != 0 {
		g = U
		f = N
		goto c
	}
	if x != 0 {
		g = U
		f = N
		goto c
	}
	goto k
A:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	A = aK + l2
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cl
	cD = *(*float64)(unsafe.Add(a, uint32(A)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cD
	aL = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aL == aJ {
		goto t
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	Fn1564(m, b+3104, b+416, 93944, b+400, 1198376, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	g = cE
	f = cq
	goto c
r:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto s
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, j, aq, ar, n, o, d, as, at, au, v, av, aw int32
	var ax, ay, w, g, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, p int32
	var aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, a4, r, s, t int32
	var c, y, z, a5, a6, a7, a8, A, B, a9, ba, C, h, D, E, bb int64
	var F, bc, G, H, I, J, K, L, N, O, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, P, Q, bv int64
	var R, bw, bx, by, bz, bA, bB, bC, S, T, U, V, W, X, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ, bR, bS int64
	var bT, bU, aa, ab, bV, bW, ac, bX, ad, ae, bY, bZ, b0, b1, b2, b3 int64
	var af, ag, b4, b5, b6, b7, k, b8, b9, ca, cb, cc, ah, cd, ai, ce int64
	var cf, aj, cg, ch, ak, ci, cj, al, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, f, cw, cx, u, am, cy, cz, l, cA, cB, cC float64
	an = m.G0
	b = an - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+960)) < 131073 {
		goto k
	}
	Fn936(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn1160(m, b+928, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = 4679687514070450176
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn1201(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(ct)
	d = n + o
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(as) < 2 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(at) {
		goto t
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn1616(m, b+912, b+528, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	Fn1585(m, b+768, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	K = 4679689713093705728
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn1200(m, b+896, b+496, b+480)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O&4294967167 != 67 {
		goto v
	}
	if N&4294967167 != 67 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn2622(m, b+880, b+432, b+416)
	a = m.M
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < 3 {
		am = float64(2)
		goto w
	}
	f = float64(2)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(g) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(g) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+aB+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1616(m, b+768, b+368, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn1585(m, b+768, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 4679690812605333504
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn1200(m, b+864, b+336, b+320)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+872))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if X&4294967167 != 67 {
		goto C
	}
	if W&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn2622(m, b+848, b+272, b+256)
	a = m.M
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	u = base.F64_add(f, float64(1))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(aG)) != 0 {
		f = u
		goto x
	}
	am = u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
s:
	if j < 6 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn1160(m, b+768, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
D:
	aa = 4679691912116961280
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn1201(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	p = base.I32_wrap_i64(ac)
	if p < 6 {
		goto j
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn1160(m, b+768, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
E:
	af = 4679694111140216832
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1201(m, b+768, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto F
	}
	e = base.I32_trunc_sat_f64_u(l)
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	if aL != e {
		goto G
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = aM
G:
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	if aN != e {
		goto H
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = aO
H:
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	if aP != e {
		goto I
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aQ
I:
	aR = *(*int32)(unsafe.Add(a, _consts[38]))
	if aR != e {
		goto J
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = aS
J:
	aT = *(*int32)(unsafe.Add(a, _consts[40]))
	if aT != e {
		goto K
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = aU
K:
	aV = *(*int32)(unsafe.Add(a, _consts[42]))
	if aV != e {
		goto L
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = aW
L:
	aX = *(*int32)(unsafe.Add(a, _consts[44]))
	if aX != e {
		goto M
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = aY
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ != e {
		goto N
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = a0
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn1534(m, b+768, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	q = base.I32_wrap_i64(ah)
	if q < 6 {
		goto c
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn1160(m, b+832, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	al = 4679695210651844608
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn1201(m, b+816, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		t = r
		goto Q
	}
q:
	t = b
Q:
	co = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
R:
	m.G0 = b + 3008
	return
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+au)+8))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		v = b + 768
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn1037(m, b+768, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto l
v:
	if O != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cu, cv)
	goto l
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto y
S:
	w = -1
	goto T
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	goto g
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn1154(m, b+768, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	goto B
z:
	if i&4398046511104 != 0 {
		x = b + 768
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn1037(m, b+768, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	goto o
C:
	if X != 1 {
		goto h
	}
	if W != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cw, cx)
	goto o
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	goto D
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	goto E
c:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	goto O
F:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b8 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cA)
	goto c
P:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto R
}
func Fn944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cv, b, cw, cx, Y, k, ay, x, az, aA, cy, o, r, cz, cA, cB int32
	var Z, cC, aB, aa, y, cD, cE, aC, cF, cG, cH, cI, aD, aE, ab, z int32
	var cJ, cK, cL, aF, cM, p, s, cN, cO, cP, ac, cQ, aG, ad, A, cR int32
	var cS, aH, cT, cU, cV, cW, B, cX, cY, aI, C, aJ, D, ae, aK, aL int32
	var cZ, aM, aN, aO, c0, E, aP, c1, aQ, aR, af, F, c2, c3, c4, c5 int32
	var G, c6, c7, aS, aT, H, ag, aU, aV, c8, aW, aX, aY, c9, da, db int32
	var dc, aZ, dd, a0, de, df, dg, dh, di, a1, dj, a2, dk, I, a3, a4 int32
	var ah, J, dl, dm, dn, do, t, dp, a5, K, a6, a7, dq, q, dr, ds int32
	var dt, du, a8, a9, ai, L, dv, dw, dx, u, N, ba, dy, bb, dz, aj int32
	var bc, bd, dA, dB, be, dC, dD, dE, bf, bg, ak, O, dF, dG, dH, v int32
	var P, bh, dI, bi, dJ, al, bj, bk, dK, dL, bl, dM, dN, bm, bn, am int32
	var Q, dO, dP, dQ, w, R, bo, dR, bp, dS, an, bq, br, dT, dU, bs int32
	var dV, dW, bt, dX, dY, dZ, d0, d1, d2, d3 int32
	var c, d4, d5, bu, ao, d6, d7, bv, bw, ap, bx, aq, by, bz, S, bA int64
	var bB, bC, d8, d9, ea, bD, ar, eb, ec, bE, bF, as, bG, at, bH, bI int64
	var T, bJ, bK, bL, ed, bM, ee, bN, bO, bP, bQ, l, ef, eg, bR, bS int64
	var bT, eh, ei, ej, n, ek, U, bU, au, bV, bW, bX, el, em, bY, en int64
	var eo, ep, eq, bZ, b0, b1, er, es, et, eu, b2, b3, b4, b5, b6, V int64
	var b7, h, b8, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var b9, eI, eJ, ca, cb, cc, cd, ce, W, cf, i, cg, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, ch, ci, cj, ck, cl, X, cm, cn, eT, eU, eV int64
	var eW, eX, co, cp, eY, eZ int64
	var e0, d, e1, cq, cr, cs, e2, av, aw, ax, ct, e3, j, e, f, g float64
	var cu, e4 float64
	_, _, _, _, _, _, _ = cA, cF, cI, cO, cT, cW, d1
	cv = m.G0
	b = cv - 6944
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cw-(b+800)) < 131073 {
		goto g
	}
	Fn936(m, b+800)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
g:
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
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = base.I32_trunc_sat_f64_u(e0) << 4
	d = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	k = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	switch ay {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	default:
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	if ay == 7 {
		goto R
	}
	cu = float64(0)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cu
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	eY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	Fn945(m, l0, b+16, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
b:
	m.G0 = b + 6944
	return
a:
	return
h:
	bt = 33030144
	if uint32(bt) <= uint32(b+2848) {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dX-(b+2848)) < 131073 {
		goto i
	}
	Fn936(m, b+2848)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
i:
	if uint32(bt) <= uint32(b+4896) {
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dZ-(b+4896)) < 131073 {
		goto j
	}
	Fn936(m, b+4896)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
j:
	*(*float64)(unsafe.Add(a, _consts[70])) = d
	d1 = 0
	*(*int64)(unsafe.Add(a, _consts[72])) = 6
	e4 = *(*float64)(unsafe.Add(a, _consts[73]))
	if 33030144 <= uint32(b+4896) {
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d2-(b+4896)) < 131073 {
		goto k
	}
	Fn936(m, b+4896)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
k:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(e4), int32(1))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = ct
	goto b
Q:
	if 33030144 <= uint32(b+4896) {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dg-(b+4896)) < 131073 {
		goto l
	}
	Fn936(m, b+4896)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
l:
	di = *(*int32)(unsafe.Add(a, _consts[74]))
	a1 = base.I32_trunc_sat_f64_u(d)
	if uint32(di) <= uint32(a1) {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int64)(unsafe.Add(a, uint32(dj+a1<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto T
	}
	ax = base.F64_reinterpret_i64(n)
	au = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*float64)(unsafe.Add(a, uint32(l0))) = ax
	goto b
P:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	eh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	Fn945(m, b+624, b+64, b+48)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	Fn2534(m, b+32)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if 33030144 <= uint32(b+4896) {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(da-(b+4896)) < 131073 {
		goto o
	}
	Fn936(m, b+4896)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
o:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	dc = *(*int32)(unsafe.Add(a, _consts[76]))
	aZ = base.I32_trunc_sat_f64_u(d)
	if uint32(dc) <= uint32(aZ) {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	l = *(*int64)(unsafe.Add(a, uint32(dd+aZ<<3)))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = l
p:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	cr = float64(0)
	if base.F64_ne(d, cr) != 0 {
		goto V
	}
	cs = cr
W:
	*(*float64)(unsafe.Add(a, uint32(l0))) = cs
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
I:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*float64)(unsafe.Add(a, uint32(l0))) = cq
	goto b
M:
	E = base.I32_trunc_sat_f64_u(d)
	aP = k + 4
	if uint32(aP) < 8193 {
		goto X
	}
	c1 = Fn2538(m, aP, 195)
	a = m.M
	G = c1
r:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = c7 + G
	*(*int32)(unsafe.Add(a, uint32(aS))) = k
	if k == c6 {
		goto Y
	}
	base.MemoryCopy(m, aS+4, E, k)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.F64_convert_i32_u(G)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	if E == 0 {
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(E+-8)))
	aT = int32(1) << (uint(base.I32_wrap_i64(bN)) % 32)
	H = E - aT
	ag = int32(int64(base.I32_wrap_i64(int64(uint64(bN)>>5))) + int64(aT))
	if 32768 < uint32(ag+4) {
		goto Z
	}
	aU = 32 - base.I32_clz(ag+3)
	aV = aU & 65535 << 2
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(H+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aU)&65535)%64))+-4))) = c8
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80]))) = H
aa:
	cq = e1
	bO = ee
	goto q
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
N:
	x = k << 1
	az = x + 4
	if uint32(az) < 8193 {
		goto ab
	}
	aA = 67
	cy = m.G0
	o = cy - 32
	m.G0 = o
	r = az
t:
	cz = *(*int32)(unsafe.Add(a, _consts[29]))
	if cz != 0 {
		goto ac
	}
	Fn2540(m)
	a = m.M
	goto t
c:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = cY + B
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	C = base.I32_trunc_sat_f64_u(d)
	if x == cX {
		goto ad
	}
	base.MemoryCopy(m, aI+4, C, x)
ad:
	if C == 0 {
		goto u
	}
	bM = *(*int64)(unsafe.Add(a, uint32(C+-8)))
	aJ = int32(1) << (uint(base.I32_wrap_i64(bM)) % 32)
	D = C - aJ
	ae = int32(int64(base.I32_wrap_i64(int64(uint64(bM)>>5))) + int64(aJ))
	if 32768 < uint32(ae+4) {
		goto ae
	}
	aK = 32 - base.I32_clz(ae+3)
	aL = aK & 65535 << 2
	cZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aK)&65535)%64))+-4))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[80]))) = D
af:
	cq = base.F64_convert_i32_u(B)
	bO = 67
	goto q
ab:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+11)>>3))+uint32(_consts[81]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[12]))))
	ab = aD * 12
	z = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	if uint32(cJ) <= uint32(z) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13]))) = z + aE
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	cL = 67
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(z)>>4)))) = uint8(cL)
	B = z
	goto c
ah:
	B = aC
	goto c
ai:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cG
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	d8 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d8) >> 20)
	cH = *(*int32)(unsafe.Add(a, _consts[84]))
	cI = Fn2510(m, cH, 33561962, o)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = o + 32
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[13]))) = y + aB
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(y)>>4)))) = uint8(aA)
	aC = y
	goto v
ac:
	cA = 0
	d4 = *(*int64)(unsafe.Add(a, _consts[85]))
	d5 = *(*int64)(unsafe.Add(a, _consts[86]))
	bu = d4 + d5
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	d6 = *(*int64)(unsafe.Add(a, _consts[88]))
	if d6 < 51 {
		aq = ao
		goto ak
	}
	d7 = *(*int64)(unsafe.Add(a, _consts[89]))
	bv = d7 << 1
	bw = 134217728
	if bv < bw {
		goto al
	}
	ap = bw
am:
	if ao < ap {
		goto an
	}
	bx = ao
ao:
	aq = bx
ak:
	by = 134217728
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	if uint64(bz) < uint64(by) {
		goto ap
	}
	S = 0
aq:
	bA = 1048576
	if uint64(bA) < uint64(S) {
		goto ar
	}
	bB = bA
as:
	if uint64(S) < uint64(aq) {
		goto at
	}
	bC = aq
au:
	if bu < bC {
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn2559(m, bu)
	a = m.M
av:
	if uint32(r) < 8193 {
		goto aw
	}
	cB = Fn2560(m, r, aA)
	a = m.M
	aC = cB
	goto v
al:
	ap = bv
	goto am
an:
	bx = ap
	goto ao
ap:
	S = int64(uint64(by-bz) >> 2)
	goto aq
ar:
	bB = S
	goto as
at:
	bC = bB
	goto au
aw:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[81]))))
	cC = Fn2558(m, Z)
	a = m.M
	if cC == 0 {
		goto ai
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[12]))))
	aa = Z * 12
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[13])))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	if uint32(cD) <= uint32(y) {
		r = aB
		goto t
	}
	goto aj
ag:
	aF = 67
	cM = m.G0
	p = cM - 32
	m.G0 = p
	s = aE
w:
	cN = *(*int32)(unsafe.Add(a, _consts[29]))
	if cN != 0 {
		goto ax
	}
	Fn2540(m)
	a = m.M
	goto w
ay:
	B = aH
	goto c
az:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cU
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	ed = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(ed) >> 20)
	cV = *(*int32)(unsafe.Add(a, _consts[84]))
	cW = Fn2510(m, cV, 33561962, p)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = p + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13]))) = A + aG
	cS = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(A)>>4)))) = uint8(aF)
	aH = A
	goto x
ax:
	cO = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[85]))
	ea = *(*int64)(unsafe.Add(a, _consts[86]))
	bD = d9 + ea
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	eb = *(*int64)(unsafe.Add(a, _consts[88]))
	if eb < 51 {
		at = ar
		goto aB
	}
	ec = *(*int64)(unsafe.Add(a, _consts[89]))
	bE = ec << 1
	bF = 134217728
	if bE < bF {
		goto aC
	}
	as = bF
aD:
	if ar < as {
		goto aE
	}
	bG = ar
aF:
	at = bG
aB:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	if uint64(bI) < uint64(bH) {
		goto aG
	}
	T = 0
aH:
	bJ = 1048576
	if uint64(bJ) < uint64(T) {
		goto aI
	}
	bK = bJ
aJ:
	if uint64(T) < uint64(at) {
		goto aK
	}
	bL = at
aL:
	if bD < bL {
		goto aM
	}
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	Fn2559(m, bD)
	a = m.M
aM:
	if uint32(s) < 8193 {
		goto aN
	}
	cP = Fn2560(m, s, aF)
	a = m.M
	aH = cP
	goto x
aC:
	as = bE
	goto aD
aE:
	bG = as
	goto aF
aG:
	T = int64(uint64(bH-bI) >> 2)
	goto aH
aI:
	bK = T
	goto aJ
aK:
	bL = bK
	goto aL
aN:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[81]))))
	cQ = Fn2558(m, ac)
	a = m.M
	if cQ == 0 {
		goto az
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[12]))))
	ad = ac * 12
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	if uint32(cR) <= uint32(A) {
		s = aG
		goto w
	}
	goto aA
u:
	goto af
ae:
	aM = 16
	aN = 32 - base.I32_clz(int32(uint32(ae+65543)>>(uint(aM)%32))+-1)
	aO = aN & 65535 << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aN)&65535)%64))<<(uint(aM)%32)+-4))) = c0
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[90]))) = D
	goto u
X:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+11)>>3))+uint32(_consts[81]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[12]))))
	af = aQ * 12
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	c2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	if !(uint32(c2) <= uint32(F)) {
		*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13]))) = F + aR
		c3 = *(*int32)(unsafe.Add(a, _consts[15]))
		c4 = 195
		*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(F)>>4)))) = uint8(c4)
		G = F
		goto r
	}
	c5 = Fn2538(m, aR, 195)
	a = m.M
	G = c5
	goto r
s:
	goto aa
Z:
	aW = 16
	aX = 32 - base.I32_clz(int32(uint32(ag+65543)>>(uint(aW)%32))+-1)
	aY = aX & 65535 << 2
	c9 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(H+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aX)&65535)%64))<<(uint(aW)%32)+-4))) = c9
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[90]))) = H
	goto s
V:
	cs = float64(1)
	goto W
U:
	if l&4398046511104 != 0 {
		a0 = b + 2848
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
aO:
	dk = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[12]))))
	ah = a3 * 12
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	dl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	if uint32(dl) <= uint32(J) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13]))) = J + a4
	dm = *(*int32)(unsafe.Add(a, _consts[15]))
	dn = 72
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(J)>>4)))) = uint8(dn)
	t = J
aQ:
	dp = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	K = a5 + t
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	a6 = t + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(K))) = dk
	base.MemoryFill(m, a5+a6, int32(0), int32(32))
	a7 = I + t
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bV = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	el = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	ct = base.F64_convert_i32_u(t)
	Fn946(m, b+768, b+464, b+448)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	em = *(*int64)(unsafe.Add(a, uint32(b)+776))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = j
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bY
	if em != bY {
		goto aR
	}
	if base.F64_lt(j, e3) != 0 {
		goto z
	}
	goto h
A:
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto aO
	}
	ax = aw
	au = bU
	goto n
B:
	if base.I32_wrap_i64(U) != 0 {
		ax = av
		au = U
		goto n
	}
	aw = av
	bU = U
	goto A
aS:
	av = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	U = int64(uint64(n)>>43) & 255
	goto B
m:
	aw = float64(0)
	bU = 0
	goto A
T:
	if n&4398046511104 == 0 {
		goto aS
	}
	a2 = b + 2848
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	av = e2
	U = ek
	goto B
aP:
	do = Fn2538(m, a4, 72)
	a = m.M
	t = do
	goto aQ
z:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ct
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if dt == 0 {
		goto aT
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	Fn2647(m, b+720, b+400, 64064, 1050480)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = j
	er = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = es
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[12]))))
	ai = q * 12
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	dv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	if uint32(dv) <= uint32(L) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))) = L + a9
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(L)>>4)))) = uint8(a8)
	u = L
aV:
	N = I + u
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	et = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	ba = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(ba)))
	b2 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	b3 = b2 + -1
	if 3 < uint64(b3) {
		goto d
	}
	switch base.I32_wrap_i64(b3) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aW
	}
	b4 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b4) {
		goto aX
	}
	b5 = b4
aY:
	V = b5
C:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	be = dB + u
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if V == 0 {
		goto aZ
	}
	b7 = V
a0:
	*(*int64)(unsafe.Add(a, uint32(be+dA)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	ev = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ex
	Fn1099(m, b+656, b+368, b+352, b+336, b+320)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	Fn946(m, b+640, b+304, b+288)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	Fn1715(m, b+752, b+272, b+256, b+240)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	j = base.F64_add(j, float64(1))
	goto y
aR:
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	dr = Fn2641(m, b+432, b+416)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != -1 {
		goto h
	}
	goto z
aT:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = j
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[12]))))
	ak = q * 12
	O = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[14])))
	if uint32(dF) <= uint32(O) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13]))) = O + bg
	dG = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(O)>>4)))) = uint8(bf)
	v = O
a2:
	P = I + v
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	eI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	bh = b + 224
	f = *(*float64)(unsafe.Add(a, uint32(bh)))
	ca = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cb = ca + -1
	if 3 < uint64(cb) {
		goto e
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto a3
	}
	cc = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cc) {
		goto a4
	}
	cd = cc
a5:
	W = cd
D:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[2]))
	bl = dL + v
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if W == 0 {
		goto a6
	}
	cf = W
a7:
	*(*int64)(unsafe.Add(a, uint32(bl+dK)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	eK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	Fn1099(m, b+704, b+208, b+192, b+176, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eQ
	Fn946(m, b+688, b+144, b+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bm = 72
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[12]))))
	am = q * 12
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[13])))
	dO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[14])))
	if uint32(dO) <= uint32(Q) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[13]))) = Q + bn
	dP = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(Q)>>4)))) = uint8(bm)
	w = Q
a9:
	R = I + w
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	eR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	bo = b + 112
	g = *(*float64)(unsafe.Add(a, uint32(bo)))
	ch = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto f
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ba
	}
	cj = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cj) {
		goto bb
	}
	ck = cj
bc:
	X = ck
E:
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = dU + w
	*(*int32)(unsafe.Add(a, uint32(bs))) = 1
	if X == 0 {
		goto bd
	}
	cm = X
be:
	*(*int64)(unsafe.Add(a, uint32(bs+dT)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(w)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	eT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	Fn1169(m, b+4896, b+96, b+80)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eX
	j = base.F64_add(j, float64(1))
	goto y
aU:
	dx = Fn2538(m, a9, a8)
	a = m.M
	u = dx
	goto aV
d:
	V = b2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto C
aW:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
bf:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bg:
	V = base.I64_extend_i32_u(bd) | -2212217395085312
	goto C
aX:
	b5 = 9221120237041090560
	goto aY
F:
	dy = 0
	bb = Fn2516(m, dy, 4)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = bb + dz
	b6 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(e, float64(0))
	if uint64(b6) < 4294967296 {
		goto bh
	}
	bc = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bc
	bd = bb
	goto bg
bh:
	bc = 1
	goto bi
aZ:
	b7 = -2243003720663040
	goto a0
a1:
	dH = Fn2538(m, bg, bf)
	a = m.M
	v = dH
	goto a2
e:
	W = ca<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto D
a3:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
bj:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bk:
	W = base.I64_extend_i32_u(bk) | -2212217395085312
	goto D
a4:
	cd = 9221120237041090560
	goto a5
G:
	dI = 0
	bi = Fn2516(m, dI, 4)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, _consts[2]))
	al = bi + dJ
	ce = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(f, float64(0))
	if uint64(ce) < 4294967296 {
		goto bl
	}
	bj = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bj
	bk = bi
	goto bk
bl:
	bj = 1
	goto bm
a6:
	cf = -2243003720663040
	goto a7
a8:
	dQ = Fn2538(m, bn, bm)
	a = m.M
	w = dQ
	goto a9
f:
	X = ch<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto E
ba:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
bn:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	br = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bo:
	X = base.I64_extend_i32_u(br) | -2212217395085312
	goto E
bb:
	ck = 9221120237041090560
	goto bc
H:
	dR = 0
	bp = Fn2516(m, dR, 4)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[2]))
	an = bp + dS
	cl = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(an))) = base.F64_lt(g, float64(0))
	if uint64(cl) < 4294967296 {
		goto bp
	}
	bq = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bq
	br = bp
	goto bo
bp:
	bq = 1
	goto bq
bd:
	cm = -2243003720663040
	goto be
R:
	cu = float64(1)
	goto S
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, d, r, e, s, t int32
	var u int32
	var v, w, x float64
	var y, f, g int64
	_ = n
	h = m.G0
	b = h - 4128
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+32) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+32)) < 131073 {
		goto b
	}
	Fn936(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2080) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+2080)) < 131073 {
		goto c
	}
	Fn936(m, b+2080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[70])) = v
	*(*int64)(unsafe.Add(a, _consts[72])) = 6
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.B2i32(33030144 <= uint32(b+2080))
	if 33030144 <= uint32(b+2080) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+2080)) < 131073 {
		goto d
	}
	Fn936(m, b+2080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	d = q + base.I32_trunc_sat_f64_u(w)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[91])) = r
	if y == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[92])) = e
	*(*float64)(unsafe.Add(a, _consts[93])) = base.F64_convert_i32_u(d + 4)
	x = *(*float64)(unsafe.Add(a, _consts[94]))
	if 33030144 <= uint32(b+2080) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2080)) < 131073 {
		goto e
	}
	Fn936(m, b+2080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(x), int32(2))
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn944(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 4128
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn1097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, y, bE, bF, bG, p, bH, bI, af, bJ, bK, ag, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, aB, bT, aC, bU int64
	var bV, b, ah, aD, C, bW, e, bX, aE, aF, c, h, P, ai, aG, aH int32
	var aI, aJ, aK, aL, D, t, aM, aN, aO, aj, f, bY, aP, aQ, Q, R int32
	var aR, aS, aT, bZ, aU, aV, aW, aX, i, aY, b0, aZ, a0, ak, z, al int32
	var a1, b1, E, a2, a3, b2, F, a4, a5, b3, am, S, a6, a7, an, g int32
	var G, ao, b4, a8, H, a9, ba, bb, ap, I, bc, bd, T, be, l, bf int32
	var U, b5, b6, bg, b7, b8, bh, b9, ca, bi, cb, cc int32
	var cd, A, u, V, j, J, bj, q, v, aq, K, ar, W, L, N, w float64
	var bk, X, as, r, at, n, bl, bm, au, B, av, aw, bn, ax, o, s float64
	var bo, ay, O, bp, az, bq, k, br, bs, bt, Y, Z, aa, ab, ac, ad float64
	var ae, ce, cf, bu, bv, bw, cg, ch, bx, by, bz, bA, aA, bB, x, bC float64
	var ci, bD float64
	d = 0
	bV = m.G0
	b = bV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = base.I32_trunc_sat_f64_u(cd)
	aD = 2147483647
	if uint32(ah) < uint32(aD) {
		goto x
	}
	C = aD
y:
	bW = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	A = base.F64_add(base.F64_convert_i32_u(C), base.F64_convert_i32_s(bX))
	if base.F64_gt(A, float64(-2.147483649e+09)) == bW {
		goto p
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c = base.I32_trunc_sat_f64_s(A)
z:
	h = e + C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch P + -43 {
	case 0, 2:
		goto A
	default:
	}
	J = math.Float64frombits(uint64(0x7ff8000000000000))
	t = C + 4
	if c < t {
		f = t
		q = J
		goto b
	}
	if uint32((P+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aM+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aN+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aO+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aj = -48
	bj = float64(10)
	f = t
	q = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(P*10+-480), base.F64_convert_i32_u(aM+aj)), bj), base.F64_convert_i32_u(aN+aj)), bj), base.F64_convert_i32_u(aO+aj))
b:
	if c <= f {
		v = float64(0)
		goto B
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	v = base.F64_convert_i32_u(bY)
B:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(v)
C:
	switch Q + -45 {
	case 0, 2:
		goto D
	default:
		i = f
		L = float64(0)
		N = float64(1)
	}
r:
	aY = i + 1
	if c <= aY {
		w = float64(0)
		goto E
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+i)+4)))
	w = base.F64_convert_i32_u(b0)
E:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ak = base.I32_trunc_sat_f64_s(w)
F:
	z = e + i
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if ak&-33 == 84 {
		goto t
	}
	if base.B2i32(ak == 32)&base.B2i32(uint32((al+-48)&255) < 10) != 0 {
		goto t
	}
	if Q == 47 {
		goto G
	}
	bk = float64(0)
H:
	X = float64(0)
	U = i
	Y = X
	Z = bk
	aa = X
	ab = X
	ac = X
h:
	if base.F64_gt(N, float64(31)) != 0 {
		goto f
	}
	if base.F64_lt(N, float64(1)) != 0 {
		goto f
	}
	if base.F64_gt(L, float64(11)) != 0 {
		goto f
	}
	if base.F64_lt(L, float64(0)) != 0 {
		goto f
	}
	if U == c {
		goto I
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
c:
	m.G0 = b + 368
	return
p:
	if base.F64_lt(A, float64(0)) != 0 {
		goto J
	}
	aE = 2147483647
K:
	if base.F64_ne(A, A) != 0 {
		goto L
	}
	aF = aE
M:
	c = aF
	goto z
x:
	C = ah
	goto y
J:
	aE = -2147483648
	goto K
L:
	aF = 0
	goto M
A:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	ai = C + 7
	if c < ai {
		j = u
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aG+-58)&255) < 246 {
		j = u
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aH+-58)&255) < 246 {
		j = u
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aI+-58)&255) < 246 {
		j = u
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32((aJ+-58)&255) < 246 {
		j = u
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if uint32((aK+-58)&255) < 246 {
		j = u
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if uint32((aL+-58)&255) < 246 {
		j = u
		goto d
	}
	D = -48
	V = float64(10)
	j = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(aG*10+-480), base.F64_convert_i32_u(aH+D)), V), base.F64_convert_i32_u(aI+D)), V), base.F64_convert_i32_u(aJ+D)), V), base.F64_convert_i32_u(aK+D)), V), base.F64_convert_i32_u(aL+D))
d:
	if P != 45 {
		f = ai
		q = j
		goto b
	}
	if base.F64_ne(j, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto c
	}
	f = ai
	q = base.F64_neg(j)
	goto b
q:
	if base.F64_lt(v, float64(0)) != 0 {
		goto N
	}
	aP = 2147483647
O:
	if base.F64_ne(v, v) != 0 {
		goto P
	}
	aQ = aP
Q:
	Q = aQ
	goto C
N:
	aP = -2147483648
	goto O
P:
	aQ = 0
	goto Q
D:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	R = f + 3
	if c < R {
		K = aq
		goto i
	}
	aR = e + f
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	if uint32((aS+-58)&255) < 246 {
		K = aq
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	if uint32((aT+-58)&255) < 246 {
		K = aq
		goto i
	}
	K = base.F64_add(base.F64_add(base.F64_convert_i32_u(aS*10+-480), base.F64_convert_i32_u(aT+-48)), float64(-1))
i:
	if c <= R {
		goto u
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+R)+4)))
	if Q != bZ {
		goto u
	}
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	aU = f + 6
	if uint32(c) < uint32(aU) {
		W = ar
		goto j
	}
	aV = e + f
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if uint32((aW+-58)&255) < 246 {
		W = ar
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if uint32((aX+-58)&255) < 246 {
		W = ar
		goto j
	}
	W = base.F64_add(base.F64_convert_i32_u(aW*10+-480), base.F64_convert_i32_u(aX+-48))
j:
	i = aU
	L = K
	N = W
	goto r
u:
	i = R
	L = K
	N = float64(1)
	goto r
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto R
	}
	aZ = 2147483647
S:
	if base.F64_ne(w, w) != 0 {
		goto T
	}
	a0 = aZ
U:
	ak = a0
	goto F
R:
	aZ = -2147483648
	goto S
T:
	a0 = 0
	goto U
t:
	as = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < i+3 {
		r = as
		goto k
	}
	if uint32((al+-58)&255) < 246 {
		r = as
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY)+5)))
	if uint32((a1+-58)&255) < 246 {
		r = as
		goto k
	}
	r = base.F64_add(base.F64_convert_i32_u(al*10+-480), base.F64_convert_i32_u(a1+-48))
k:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if b1 == 58 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
G:
	bk = float64(1)
	goto H
V:
	at = math.Float64frombits(uint64(0x7ff8000000000000))
	E = i + 6
	if c < E {
		n = at
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if uint32((a2+-58)&255) < 246 {
		n = at
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if uint32((a3+-58)&255) < 246 {
		n = at
		goto l
	}
	n = base.F64_add(base.F64_convert_i32_u(a2*10+-480), base.F64_convert_i32_u(a3+-48))
l:
	if E < c {
		goto W
	}
	bl = float64(0)
	g = E
	o = bl
	s = bl
g:
	if base.F64_gt(r, float64(24)) != 0 {
		goto m
	}
	if base.F64_gt(n, float64(59)) != 0 {
		goto m
	}
	if base.F64_gt(o, float64(59)) != 0 {
		goto m
	}
	if base.F64_eq(r, float64(24))&base.F64_gt(base.F64_add(base.F64_add(n, o), s), float64(0)) == 0 {
		goto X
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
W:
	bm = float64(0)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+E)+4)))
	if b2&255 != 58 {
		g = E
		o = bm
		s = bm
		goto g
	}
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	F = i + 9
	if uint32(c) < uint32(F) {
		B = au
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z+11))))
	if uint32((a4+-58)&255) < 246 {
		B = au
		goto n
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	if uint32((a5+-58)&255) < 246 {
		B = au
		goto n
	}
	B = base.F64_add(base.F64_convert_i32_u(a4*10+-480), base.F64_convert_i32_u(a5+-48))
n:
	if !(uint32(F) < uint32(c)) {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+F)+4)))
	if b3&255 != 46 {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	am = i + 10
	if uint32(c) <= uint32(am) {
		goto Y
	}
	S = am
	av = float64(0)
	aw = float64(100)
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+S+4))))
	if uint32((a6+-58)&255) < 246 {
		an = S
		ax = av
		goto aa
	}
	bn = base.F64_add(base.F64_mul(base.F64_convert_i32_u(a6+-48), aw), av)
	a7 = S + 1
	if c != a7 {
		S = a7
		av = bn
		aw = base.F64_div(aw, float64(10))
		goto Z
	}
	an = c
	ax = bn
aa:
	if an != am {
		goto ab
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	g = an
	o = B
	s = base.F64_floor(ax)
	goto g
X:
	G = e + g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	b4 = base.B2i32(c <= g)
	if c <= g {
		goto v
	}
	if ao&-33&255 != 90 {
		goto v
	}
	bf = g + 1
	bt = n
ac:
	U = bf
	Y = r
	Z = float64(0)
	aa = bt
	ab = o
	ac = s
	goto h
v:
	bo = float64(1)
	if b4 != 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	a8 = ao & 255
	if base.B2i32(a8 == 43)|base.B2i32(a8 == 45) == 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	ay = math.Float64frombits(uint64(0x7ff8000000000000))
	H = g + 3
	if c < H {
		O = ay
		goto o
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	if uint32((a9+-58)&255) < 246 {
		O = ay
		goto o
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	if uint32((ba+-58)&255) < 246 {
		O = ay
		goto o
	}
	O = base.F64_add(base.F64_convert_i32_u(a9*10+-480), base.F64_convert_i32_u(ba+-48))
o:
	bp = float64(0)
	if c <= H {
		l = H
		k = bp
		goto a
	}
	bb = e + H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if ap != 58 {
		goto ad
	}
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	I = g + 6
	if c < I {
		l = I
		k = az
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if uint32((bc+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G+9))))
	if uint32((bd+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	l = I
	k = base.F64_add(base.F64_convert_i32_u(bc*10+-480), base.F64_convert_i32_u(bd+-48))
a:
	if base.F64_gt(O, float64(23)) != 0 {
		goto ae
	}
	if base.F64_gt(k, float64(59)) == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ad:
	if 9 < uint32((ap+-48)&255) {
		l = H
		k = bp
		goto a
	}
	bq = math.Float64frombits(uint64(0x7ff8000000000000))
	T = g + 5
	if c < T {
		l = T
		k = bq
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+5)))
	if uint32((be+-58)&255) < 246 {
		l = T
		k = bq
		goto a
	}
	l = T
	k = base.F64_add(base.F64_convert_i32_u(ap*10+-480), base.F64_convert_i32_u(be+-48))
	goto a
af:
	br = base.F64_add(base.F64_mul(O, float64(60)), k)
	if ao&255 == 43 {
		goto ag
	}
	bs = br
ah:
	bf = l
	bt = base.F64_add(n, bs)
	goto ac
ag:
	bs = base.F64_neg(br)
	goto ah
I:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = N
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	Fn1093(m, b+352, b+192, b+176, b+160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	ad = *(*float64)(unsafe.Add(a, uint32(b)+352))
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn1661(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bg = 1
	if base.I32_wrap_i64(af) != bg {
		bh = bg
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	if af != 1 {
		goto aj
	}
	bu = ad
	bv = ad
ak:
	bw = base.F64_sub(bv, bu)
	bh = base.F64_ne(bw, bw)
ai:
	if base.I32_wrap_i64(ag) != 1 {
		bi = 1
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	if ag != 1 {
		goto am
	}
	bx = ae
	by = ae
an:
	bz = base.F64_sub(by, bx)
	bi = base.F64_ne(bz, bz)
al:
	bA = math.Float64frombits(uint64(0x7ff8000000000000))
	if bi|bh != 0 {
		x = bA
		goto w
	}
	aA = base.F64_add(base.F64_mul(ad, float64(8.64e+07)), ae)
	bB = base.F64_sub(aA, aA)
	if base.F64_ne(bB, bB) != 0 {
		x = bA
		goto w
	}
	x = aA
w:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto ao
	}
	bC = base.F64_sub(x, x)
	if base.F64_eq(bC, bC) != 0 {
		goto ap
	}
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bD
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn1073(m, l0, b)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		goto c
	}
e:
	return
aj:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn1034(m, b+352, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	ce = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1034(m, b+336, b+64)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bu = cf
	bv = ce
	goto ak
am:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	Fn1034(m, b+352, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	cg = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1034(m, b+336, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bx = ch
	by = cg
	goto an
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = x
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	bU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn1073(m, l0, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto e
	}
	goto c
ap:
	ci = Fn2531(m, x, 0)
	a = m.M
	bD = base.F64_sub(x, ci)
	goto aq
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, ai, aj, bf, bg, bh, j, ak, bi, bj, bk, al, bl, k, am, bm int64
	var bn, bo, bp, bq, an, br, bs, bt, bu, bv, bw, bx, by, l, ao, bz int64
	var bA, bB, bC, bD, ap, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aq int64
	var bO, bP, bQ, bR, bS, ar, bT, bU, bV, bW, bX, bY, as, bZ, b0, b1 int64
	var b2, b3, b4, b5, at, au, av, aw, b6, b7, b8, b9, ca, n, ax, cb int64
	var cc, cd, ce, cf, ay, cg, ch, ci, cj, ck, az, cl, cm, cn, co, cp int64
	var aA, cq, cr, cs, ct, cu, cv, cw, cx, aB, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, aC, aD, aE, aF, cH, cI int64
	var cJ, b, d, x, y, p, aG, aH, aI, g, aJ, O, cK, aK, e, c int32
	var aL, q, cL, cM, cN, aM, cO, aN, aO, P, z, cP, cQ, cR, cS, A int32
	var cT, aP, B, aQ, cU, aR, r, cV, cW, cX, aS, cY, aT, s, cZ, c0 int32
	var c1, aU, c2, aV, C, c3, aW, D, c4, aX, aY, c5, Q, R, aZ, S int32
	var a0, c6, c7, c8, E, a1, a2, c9, a3, F, da, G, H, a4, v, a5 int32
	var a6, w, T, db, U, V, dc, a7, I, W, X, t, J, Y, Z, aa int32
	var a8, a9, dd, de, ab, h, ba, u, df, dg, dh, bb, di, dj, dk, ac int32
	var bc, K, dl, bd, ad, dm, dn, do int32
	var dp, dq, f, dr, ds, ae, af, dt, be, du, L, dv, N, i, dw, ag float64
	var ah float64
	_ = cU
	o = 0
	cJ = m.G0
	b = cJ - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(dp)
	y = *(*int32)(unsafe.Add(a, uint32(d+x)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(ai)
	if uint32(p+-11) < 2 {
		goto C
	}
	switch p + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto E
	case 5:
		goto d
	default:
	}
	if p == 195 {
		goto d
	}
E:
	if 4294967283 < uint32(p+-92) {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	Fn1545(m, b+800, b+48)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1035(m, b+800, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn1118(m, l0, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
e:
	m.G0 = b + 816
	return
D:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	Fn1545(m, b+800, b+544)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn1035(m, b+800, b+528)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	Fn1118(m, l0, b+512, b+496)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto e
d:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = d + base.I32_trunc_sat_f64_u(du)
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 != -1 {
		I = a1
		goto F
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	a2 = b + 224
	L = float64(0)
	c9 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	dv = *(*float64)(unsafe.Add(a, uint32(a2)))
	F = a3 + base.I32_trunc_sat_f64_u(dv)
	da = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(a3+(da-G)+-4)))
	if H < c9 {
		i = L
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < a4 {
		V = a4
		goto o
	}
	ca = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	v = base.I32_wrap_i64(ca)
	if 83 <= v {
		goto G
	}
	w = 1
f:
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < T {
		goto H
	}
	if H < G {
		i = L
		goto b
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto p
	}
	U = base.I32_trunc_sat_f64_s(N)
I:
	if U < 0 {
		i = L
		goto b
	}
	V = U
o:
	i = base.F64_convert_i32_u(V)
b:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	a7 = base.I32_trunc_sat_f64_s(i)
J:
	I = a7
F:
	W = 0
	X = I + y
	if W < X {
		goto K
	}
	t = W
L:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = J + x
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(t) {
		ab = J
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(t) {
		ab = J
		goto r
	}
	if uint32(Z) < uint32(aa) {
		goto M
	}
	a8 = aa
N:
	a9 = (a8 - t) << 3
	if a9 == 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, J+dd+t<<3, int32(0), a9)
O:
	de = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = de
r:
	*(*int32)(unsafe.Add(a, uint32(ab+x))) = t
	if I < 1 {
		goto P
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = W
Q:
	switch p + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if p == 195 {
		goto s
	}
R:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(h)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	Fn1154(m, b+800, b+144, b+128)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
t:
	ac = h + y
	ah = base.F64_convert_i32_s(ac)
	if -1 < ac {
		K = ac
		goto T
	}
	if base.F64_gt(ah, float64(0)) != 0 {
		goto U
	}
	bc = 0
V:
	K = bc
T:
	if 2147483646 < uint32(K) {
		goto u
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(K)) != 0 {
		goto u
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	Fn2613(m, base.I32_trunc_sat_f64_u(dw), K, b+64)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
W:
	bd = h + 1
	if bd < h {
		goto X
	}
	ad = bd
Y:
	if ad < I {
		h = ad
		goto Q
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(X)
	goto e
C:
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = d + base.I32_trunc_sat_f64_u(dq)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(aI)
	g = d + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		a0 = y
		goto Z
	}
	O = d + aI
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = aJ
	e = y
	c = 0
	f = float64(0)
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(d+cK+c<<3)))
	if bf == -1 {
		Q = aK
		R = e
		goto ab
	}
	if ai&4294967295 != 11 {
		goto ac
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	if -1 < c {
		q = c
		goto ad
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ae
	}
	aL = 0
af:
	q = aL
ad:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cL) <= uint32(q) {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cM) <= uint32(q) {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cN+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
h:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
ah:
	af = base.F64_convert_i32_s(e)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if -1 < e {
		D = e
		goto ai
	}
	if base.F64_gt(af, float64(0)) != 0 {
		goto aj
	}
	aW = 0
ak:
	D = aW
ai:
	if 2147483646 < uint32(D) {
		goto w
	}
	if base.F64_ne(af, base.F64_convert_i32_u(D)) != 0 {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	Fn2613(m, base.I32_trunc_sat_f64_u(dt), D, b+240)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
i:
	aX = e + 1
	if aX < e {
		goto al
	}
	aY = aX
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = c5
	R = aY
ab:
	aZ = c + 1
	if aZ < c {
		goto an
	}
	S = aZ
ao:
	be = base.F64_convert_i32_s(S)
	if base.F64_lt(be, base.F64_convert_i32_u(Q)) != 0 {
		aK = Q
		e = R
		c = S
		f = be
		goto aa
	}
	a0 = R
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(a0)
	goto e
g:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	goto h
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[12]))))
	P = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	if uint32(cP) <= uint32(z) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13]))) = z + aO
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(z)>>4)))) = uint8(cR)
	A = z
aq:
	cT = 0
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	B = aP + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aQ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aP+aQ, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(A)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	cU = base.B2i32(-1 < c)
	if -1 < c {
		r = c
		goto ar
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto as
	}
	aR = 0
at:
	r = aR
ar:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cV) <= uint32(r) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cW) <= uint32(r) {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cX+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
av:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	dr = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn2613(m, base.I32_trunc_sat_f64_u(dr), 0, b+448)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	if -1 < c {
		s = c
		goto aw
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ax
	}
	aT = 0
ay:
	s = aT
aw:
	if 2147483646 < uint32(s) {
		goto y
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cZ) <= uint32(s) {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c0) <= uint32(s) {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+c1+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
aA:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	ds = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn2613(m, base.I32_trunc_sat_f64_u(ds), 1, b+400)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	ae = base.F64_convert_i32_s(e)
	if -1 < e {
		C = e
		goto aB
	}
	if base.F64_gt(ae, float64(0)) != 0 {
		goto aC
	}
	aV = 0
aD:
	C = aV
aB:
	if 2147483646 < uint32(C) {
		goto z
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(C)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn2613(m, x, C, b+336)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	goto i
ae:
	aL = -1
	goto af
v:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = f
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	Fn1154(m, b+752, b+320, b+304)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ah
ag:
	if j&4398046511104 != 0 {
		aM = b + 704
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
a:
	return
ap:
	cS = Fn2538(m, aO, 72)
	a = m.M
	A = cS
	goto aq
as:
	aR = -1
	goto at
j:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	goto k
x:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = f
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn1154(m, b+704, b+480, b+464)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	goto av
au:
	if k&4398046511104 != 0 {
		aS = b + 704
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
ax:
	aT = -1
	goto ay
l:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	goto m
y:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = f
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	Fn1154(m, b+704, b+432, b+416)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	goto aA
az:
	if l&4398046511104 != 0 {
		aU = b + 704
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aC:
	aV = -1
	goto aD
z:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ae
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	Fn1159(m, b+768, b+384, b+368, b+352)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto i
aj:
	aW = -1
	goto ak
w:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn1159(m, b+736, b+288, b+272, b+256)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto i
al:
	aY = 2147483647
	goto am
an:
	S = 2147483647
	goto ao
G:
	if !(85 <= uint32(v)) {
		w = 2
		goto f
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto f
	}
	if v == 90 {
		goto aE
	}
	a5 = 8
aF:
	if v == 89 {
		goto aG
	}
	a6 = a5
aH:
	w = a6
	goto f
aE:
	a5 = 4
	goto aF
aG:
	a6 = 2
	goto aH
p:
	db = Fn2525(m, N)
	a = m.M
	U = db
	goto I
H:
	if T*w+G <= H {
		V = T
		goto o
	}
	i = L
	goto b
q:
	dc = Fn2525(m, i)
	a = m.M
	a7 = dc
	goto J
K:
	t = X
	goto L
M:
	a8 = Z
	goto N
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	goto t
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cr
	goto A
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	goto c
s:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(h)
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	Fn1119(m, b+800, b+208, b+192)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	goto t
S:
	ag = base.F64_convert_i32_s(h)
	if -1 < h {
		u = h
		goto aI
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto aJ
	}
	ba = 0
aK:
	u = ba
aI:
	if 2147483646 < uint32(u) {
		goto B
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(u)) != 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(df) <= uint32(u) {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dg) <= uint32(u) {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dh+u<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	goto c
aJ:
	ba = -1
	goto aK
B:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ag
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn1154(m, b+800, b+176, b+160)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	goto A
aL:
	if n&4398046511104 != 0 {
		bb = b + 800
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
U:
	bc = -1
	goto V
u:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ah
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	Fn1159(m, b+800, b+112, b+96, b+80)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	goto W
X:
	ad = 2147483647
	goto Y
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, cm, b, aA, cn, co, cp, aB, D, V, aC, n, E, W, aD, aE int32
	var aF, aG, X, aH, Y, u, aI, aJ, aK, aL, F, Z, v, aM, aN, aO int32
	var aa, ab, aP, aQ, aR, aS, aT, cq, ac, G, aU, aV, cr, aW, H, ad int32
	var cs, aX, ae, aY, aZ, w, a0, a1, i, c, e, o, I, ct, af, x int32
	var a2, a3, a4, a5, J, a6, cu, cv, a7, a8, y, ag, cw, a9, cx, ba int32
	var bb, cy, bc, K, cz, ah, ai, L, bd, be, cA, N, aj, O, cB, bf int32
	var z, bg, bh, cC, bi, bj, cD, bk, ak, cE, cF, bl, al, bm, bn, A int32
	var bo, cG, cH, am, an, ao, cI, bp, cJ, p, cK, bq, br, bs, cL, cM int32
	var cN, P, ap, cO, cP, bt, bu, bv, bw, bx, by, Q, cQ, aq, ar, cR int32
	var bz, bA, cS, R, bB, cT, bC, bD, cU, bE, d, bF, bG, S, bH, bI int32
	var T, bJ, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, f, c5, B, q int32
	var bK, c6, j, bL, as, bM, bN, bO, c7, c8, c9, da, db, dc, dd, de int32
	var df, g, k, r, dg, dh, di, bP, dj, bQ, bR, bS, bT, dk, dl, bU int32
	var dm, dn, do, bV, bW, bX, bY, bZ, dp, dq, dr, b0, b1, ds, b2, b3 int32
	var dt, du, dv, b4, dw, dx, at, dy, dz, dA, au, dB, dC, b5, dD, dE int32
	var dF, dG, dH, b6, b7, dI, b8, b9, dJ, dK, dL, ca, dM, dN, av, dO int32
	var dP, dQ, aw, dR, dS, cb, dT, dU, dV, dW, dX int32
	var cc, dY, dZ, d0, d1, d2, d3, ax, d4, ay, l, cd, d5, d6, d7, d8 int64
	var ce, cf, d9, ea, cg, eb, ec, ed, ch, ee, ef, ci, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, cj int64
	var eu, h, az, ev, C, s, ew, ex, ck, cl, ey, U float64
	_, _, _ = c4, dd, dh
	t = l5
	cm = m.G0
	b = cm - 320
	m.G0 = b
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = base.I32_wrap_i64(cc)
	if aA == 7 {
		ay = cc
		goto u
	}
	if aA != 36 {
		goto v
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d1
	Fn1550(m, b+256, b+240, b+224)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if co != 0 {
		goto j
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(eu) != 0 {
		goto j
	}
v:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d3
	Fn1162(m, b+304, b+208)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ax
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l1))) = d4
	if base.I32_wrap_i64(ax) != 7 {
		goto b
	}
	ay = ax
u:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = 0
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(l)
	if D == 5 {
		i = aB
		goto k
	}
	V = base.I32_trunc_sat_f64_u(h)
	aC = 2147483647
	if uint32(V) < uint32(aC) {
		goto w
	}
	n = aC
x:
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(E+V)))
	if D != 67 {
		goto y
	}
	aD = 1
	aE = W << (uint(aD) % 32)
	if aD <= aE {
		goto z
	}
	w = 374761393
h:
	a0 = (int32(uint32(w)>>15) ^ w) * -2048144777
	a1 = (int32(uint32(a0)>>13) ^ a0) * -1028477379
	i = int32(uint32(a1)>>16) ^ a1
k:
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(az)
	if c == 0 {
		d = aB
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	o = e + c
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if I != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	af = ct * 20
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = af + x
	if D != 5 {
		goto B
	}
	if af < 1 {
		goto f
	}
	a3 = base.I32_trunc_sat_f64_u(h)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto C
	}
	a5 = a4
D:
	J = x
E:
	a6 = e + J
	cu = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if cu != a5 {
		goto F
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a6+18))))
	if cv&255 == 5 {
		p = J
		goto e
	}
F:
	a7 = J + 20
	if a7 < a2 {
		J = a7
		goto E
	}
f:
	d = 0
a:
	ew = *(*float64)(unsafe.Add(a, uint32(l4)))
	bF = base.I32_trunc_sat_f64_u(ew)
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto G
	}
	S = bG
H:
	ex = *(*float64)(unsafe.Add(a, uint32(l3)))
	bH = base.I32_trunc_sat_f64_u(ex)
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto I
	}
	T = bI
J:
	if d != 0 {
		goto K
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	bJ = base.I32_wrap_i64(ch)
	if bJ == 7 {
		goto l
	}
	if bJ != 33 {
		goto L
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	Fn1278(m, b+304, b+64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(ci+-1) {
		goto M
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+304))
	cl = float64(0)
	U = base.F64_convert_i32_u(base.F64_gt(ck, cl) | base.F64_lt(ck, cl) ^ 1)
i:
	if base.F64_ne(U, float64(0)) != 0 {
		goto N
	}
O:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	c2 = Fn1547(m, b+16, b, i, t)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	g = c1
	k = c2
m:
	r = g + c
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if dg&16 == 0 {
		goto P
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = di + 1
P:
	bP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if dj != 0 {
		goto Q
	}
	bQ = g + k*20 + bP
	*(*int32)(unsafe.Add(a, uint32(bQ+12))) = S
	*(*int32)(unsafe.Add(a, uint32(bQ+8))) = T
R:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bV = g + dm
	bW = 20
S:
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW*k)))
	bY = 3
	bZ = int32(uint32(bX)>>(uint(bY)%32)) & 252
	dp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[96]))) = int32(int64(int32(1)<<(uint(bX)%32)) | int64(dp))
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dq) < uint32(bY) {
		goto d
	}
	if c == 0 {
		goto d
	}
	dr = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b0 == dr {
		goto d
	}
	b1 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b0) {
		goto T
	}
	ds = *(*int32)(unsafe.Add(a, _consts[30]))
	b2 = int32(uint32(c) >> 5)
	b3 = ds + b2&134217472 + b2&224
	eq = *(*int64)(unsafe.Add(a, uint32(b3)))
	er = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(b1))%64))&(er^-1) == 0 {
		goto U
	}
T:
	dt = *(*int32)(unsafe.Add(a, _consts[31]))
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(c)>>9)))) = uint8(du)
U:
	dv = *(*int32)(unsafe.Add(a, _consts[15]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dv+b1))))
	if b4 == 7 {
		goto d
	}
	if b4 == 246 {
		goto d
	}
	dw = 7
	dx = *(*int32)(unsafe.Add(a, _consts[97]))
	at = int32(uint32(c) >> 13)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+at))))
	switch dy + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
d:
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(dG) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	dH = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[29]))
	if b6 == dH {
		goto b
	}
	b7 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b6) {
		goto X
	}
	dI = *(*int32)(unsafe.Add(a, _consts[30]))
	b8 = int32(uint32(c) >> 5)
	b9 = dI + b8&134217472 + b8&224
	es = *(*int64)(unsafe.Add(a, uint32(b9)))
	et = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if es&(int64(1)<<(uint(base.I64_extend_i32_u(b7))%64))&(et^-1) == 0 {
		goto Y
	}
X:
	dJ = *(*int32)(unsafe.Add(a, _consts[31]))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(c)>>9)))) = uint8(dK)
Y:
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dL+b7))))
	if ca == 7 {
		goto b
	}
	if ca == 246 {
		goto b
	}
	dM = 7
	dN = *(*int32)(unsafe.Add(a, _consts[97]))
	av = int32(uint32(c) >> 13)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+av))))
	switch dO + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
b:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	m.G0 = b + 320
	return
g:
	Fn2536(m, 42, 6840)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2536(m, 42, 6872)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = W + n
	if W < 4 {
		H = n
		ad = 374761393
		goto ab
	}
	G = n
	aU = 374761393
ac:
	aV = G + 4
	cr = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	aW = base.I32_rotl(cr*-1028477379+aU, int32(17)) * 668265263
	if G+8 <= ac {
		G = aV
		aU = aW
		goto ac
	}
	H = aV
	ad = aW
ab:
	if ac == H {
		ae = ad
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	aX = -1
	ae = base.I32_rotl(cs&int32(int64(aX<<(uint((ac-H)<<3)%32))^int64(aX))*-1028477379+ad, int32(17)) * 668265263
ad:
	aY = (int32(uint32(ae)>>15) ^ ae) * -2048144777
	aZ = (int32(uint32(aY)>>13) ^ aY) * -1028477379
	i = int32(uint32(aZ)>>16) ^ aZ
	goto k
j:
	Fn2536(m, 42, 6840)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
w:
	n = V
	goto x
z:
	aF = aE + n
	aG = 0
	X = aG
	aH = aG
	Y = 374761393
	u = n + 2
ae:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+2))))
	aJ = int32(int64(aI&255<<(uint(X)%32)) | int64(aH))
	aK = X + 8
	if aK != 32 {
		F = aK
		Z = aJ
		v = Y
		goto af
	}
	aL = 0
	F = aL
	Z = aL
	v = base.I32_rotl(aJ*-1028477379+Y, int32(17)) * 668265263
af:
	aM = int32(uint32(aI) >> 8)
	if aM == 0 {
		aa = F
		ab = Z
		goto ag
	}
	aN = int32(int64(aM<<(uint(F)%32)) | int64(Z))
	aO = F + 8
	if aO == 32 {
		goto ah
	}
	aa = aO
	ab = aN
ag:
	if aF <= u {
		goto ai
	}
	aR = aa
	aS = ab
	aT = v
aj:
	X = aR
	aH = aS
	Y = aT
	u = u + 2
	goto ae
ai:
	if aa == 0 {
		w = v
		goto h
	}
	w = base.I32_rotl(ab*-1028477379+v, int32(17)) * 668265263
	goto h
ah:
	aP = base.I32_rotl(aN*-1028477379+v, int32(17)) * 668265263
	aQ = 0
	if u < aF {
		aR = aQ
		aS = aQ
		aT = aP
		goto aj
	}
	w = aP
	goto h
A:
	if D != 5 {
		goto ak
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bs != 0 {
		goto al
	}
	d = 0
	goto a
e:
	if p != 0 {
		goto am
	}
	d = 0
	goto a
B:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a8&8 != 0 {
		goto an
	}
	if af < 1 {
		goto f
	}
	y = x
ao:
	ag = e + y
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cw != i {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if a9 == base.I32_trunc_sat_f64_u(h) {
		p = y
		goto e
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ag+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	cx = Fn2629(m, b+112, b+96)
	a = m.M
	if cx != 0 {
		p = y
		goto e
	}
ap:
	ba = y + 20
	if ba < a2 {
		y = ba
		goto ao
	}
	goto f
C:
	a5 = a3
	goto D
an:
	if a8&32 == 0 {
		goto aq
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d8
	bb = b + 304
	cy = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	ev = *(*float64)(unsafe.Add(a, uint32(b+160)))
	K = bc + base.I32_trunc_sat_f64_u(ev)
	cz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ah = bc + cz
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+19)))
	L = ai & 31
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	be = int32(1) << (uint(ai) % 32)
	if be < 16 {
		N = cy
		goto n
	}
	if 15 < uint32(L) {
		goto ar
	}
	C = base.F64_convert_i32_u(int32(5) << (uint(L) % 32))
as:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto o
	}
	N = base.I32_trunc_sat_f64_s(C)
n:
	aj = int32(int64(ah) + int64(int32(20)<<(uint(ai)%32)))
	if N == 0 {
		goto at
	}
	base.MemoryFill(m, aj, int32(0), N)
at:
	if bd < 1 {
		goto au
	}
	O = 0
av:
	cB = *(*int32)(unsafe.Add(a, uint32(ah+O*20)))
	bf = cB
aw:
	z = bf & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if be < 32769 {
		goto ax
	}
	bg = 2
	bh = aj + int32(uint32(z)>>(uint(bg)%32))*20 + z<<(uint(bg)%32)&12
	cC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cC != 0 {
		goto p
	}
	bi = O + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ak = bi
ay:
	if ak != bd {
		O = ak
		goto av
	}
au:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = ce
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = ce
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	cF = cE & 223
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(cF)
aq:
	bl = e + x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	bm = int32(int64(bl) + int64(int32(20)<<(uint(al)%32)))
	bn = i
az:
	A = bn & int32(int64(int32(2)<<(uint(al)%32))+int64(int32(-1)))
	if int32(1)<<(uint(al)%32) < 32769 {
		goto aA
	}
	bo = 2
	cG = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(A)>>(uint(bo)%32))*20+A<<(uint(bo)%32)&12)))
	am = cG
aB:
	if am == 0 {
		goto f
	}
	an = x + -20 + am*20
	ao = e + an
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cI != i {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bp == base.I32_trunc_sat_f64_u(h) {
		p = an
		goto e
	}
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	cJ = Fn2629(m, b+144, b+128)
	a = m.M
	if cJ != 0 {
		p = an
		goto e
	}
aC:
	bn = A + 1
	goto az
o:
	cA = Fn2525(m, C)
	a = m.M
	N = cA
	goto n
ar:
	C = base.F64_convert_i32_s(int32(10) << (uint(L) % 32))
	goto as
aD:
	bk = O + 1
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	ak = bk
	goto ay
p:
	bf = z + 1
	goto aw
ax:
	bj = aj + z>>3*20 + z<<1&14
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if cD == 0 {
		goto aD
	}
	goto p
aA:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bm+A>>3*20+A<<1&14))))
	am = cH
	goto aB
am:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-cK), float64(20)), float64(1))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto aE
	}
	if base.F64_lt(s, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(s)
		goto a
	}
aE:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aF
	}
	bq = 2147483647
aG:
	if base.F64_ne(s, s) != 0 {
		goto aH
	}
	br = bq
aI:
	d = br
	goto a
aF:
	bq = -2147483648
	goto aG
aH:
	br = 0
	goto aI
aJ:
	d = ap + 1
	goto a
ak:
	if I != 1 {
		goto aK
	}
	d = 0
	goto a
al:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	cN = *(*int32)(unsafe.Add(a, uint32(e+cM+I*24)+8))
	P = cN + e + 17
	ap = cL
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(P+-5)))
	if cO != base.I32_trunc_sat_f64_u(h) {
		goto aM
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cP&255 == 5 {
		goto aJ
	}
aM:
	bt = ap + 1
	if bs != bt {
		P = P + 12
		ap = bt
		goto aL
	}
	d = 0
	goto a
aK:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	bw = I * 24
	bx = bv + bw
	by = e + bx
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if 11 < uint32(Q) {
		goto aN
	}
	if Q == 0 {
		d = bu
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aq = e + cQ + 8
	ar = 0
aO:
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cR == i {
		goto aP
	}
	bz = ar + 1
	if Q != bz {
		aq = aq + 12
		ar = bz
		goto aO
	}
	d = 0
	goto a
q:
	cT = *(*int32)(unsafe.Add(a, uint32(e+bB+bw)+8))
	bC = e + cT + R*12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD != base.I32_trunc_sat_f64_u(h) {
		goto aQ
	}
	d = R
	goto a
aP:
	R = ar + 1
	bB = bv
	goto q
aN:
	bA = Fn1618(m, bx, Q, i)
	a = m.M
	if bA == 0 {
		d = bu
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bA
	bB = cS
	goto q
aQ:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(bC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	eb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
	cU = Fn2629(m, b+192, b+176)
	a = m.M
	if cU != 0 {
		goto aR
	}
	bE = 0
aS:
	d = bE
	goto a
aR:
	bE = R
	goto aS
G:
	S = bF
	goto H
I:
	T = bH
	goto J
K:
	c4 = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	c5 = *(*int32)(unsafe.Add(a, _consts[3]))
	B = f + c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if q != 0 {
		goto aT
	}
	bK = B + 12
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	j = d + -1
	if q != 0 {
		goto aV
	}
	bL = 20
aW:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+c6+j*bL+16))))
	if as&2 != 0 {
		goto r
	}
	if as&5 != t&7 {
		goto g
	}
	if as&8 != 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if q != 0 {
		goto aX
	}
	bN = j*20 + 8
aY:
	bO = bN + f
	c7 = *(*int32)(unsafe.Add(a, uint32(bO+bM)+4))
	if c7 != S {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bO+bM)))
	if c8 != T {
		goto g
	}
	if t&8 != 0 {
		goto g
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = az
	if q == 0 {
		goto aZ
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[3]))
	da = *(*int32)(unsafe.Add(a, uint32(f+c9+q*24)+8))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f+da+j*12+16))))
	if t == db {
		g = f
		k = j
		goto m
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	Fn1537(m, b+304, b+80)
	a = m.M
aZ:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dc&16 == 0 {
		goto a0
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = de + 1
a0:
	df = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+df+j*20)+16)) = uint8(t)
	g = f
	k = j
	goto m
l:
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(ey))+4)))
	U = base.F64_convert_i32_u(c0 & 1)
	goto i
L:
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	Fn1162(m, b+288, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cY != 7 {
		goto O
	}
	goto l
M:
	if base.B2i32(ci == 0) != 0 {
		U = base.F64_convert_i32_u(int32(1))
		goto i
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	cW = Fn2522(m, b+48)
	a = m.M
	U = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto i
aT:
	bK = f + c5 + q*24 + 8
	goto aU
aV:
	bL = 12
	goto aW
aX:
	bN = j<<3 + j&-8 + 8
	goto aY
a1:
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	do = *(*int32)(unsafe.Add(a, uint32(g+dn+bU*24)+8))
	bV = g + do + 8
	bW = bR
	goto S
Q:
	bR = 12
	bS = k << 3
	bT = g + bS + k&-8 + bP
	*(*int32)(unsafe.Add(a, uint32(bT+bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = T
	dk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dl = 255
	*(*uint8)(unsafe.Add(a, uint32(g+dk+k+bS&-64))) = uint8(dl)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if bU != 0 {
		goto a1
	}
	goto R
s:
	dF = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(c)>>4)))) = uint8(dw)
	goto d
W:
	if c&8191 != 0 {
		goto d
	}
	goto s
V:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[98]))
	au = dA + at*12
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	if dB&8 == dz {
		b5 = at
		goto a2
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)+8))
	b5 = dC
a2:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	dE = base.I32_rem_u_s(c-b5<<13, dD)
	if dE == 0 {
		goto s
	}
	goto d
t:
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(c)>>4)))) = uint8(dM)
	goto b
aa:
	if c&8191 != 0 {
		goto b
	}
	goto t
Z:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[98]))
	aw = dQ + av*12
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dR&8 == dP {
		cb = av
		goto a3
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cb = dS
a3:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	dU = base.I32_rem_u_s(c-cb<<13, dT)
	if dU == 0 {
		goto t
	}
	goto b
	goto b
}
