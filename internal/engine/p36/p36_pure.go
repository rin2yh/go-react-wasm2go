package p36

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p35"
	"math"
	"unsafe"
)

func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, aU, aV, G, H, I, aW, J, aX, aY, aZ, a0, a1 int32
	var a2, K, a3, a4, a5, a6, a7, L, N, O, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, P, bj, bk, bl, bm, bn, bo, Q, bp, bq, br int32
	var bs, R, S, T, v, r, bt, bu, bv, o, s, U, bw, V, bx, w int32
	var W, X, by, bz, Y, bA, bB, bC int32
	var c, bD, bE, bF, bG, bH, bI, bJ, Z, aa, ab, x, p, e, bK, bL int64
	var bM, bN, bO, j, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ac, ad, cb, cc, cd, ce int64
	var y, z, A, cf, cg, ch, ae, af, ci, cj, ag, ah, ck, cl, ai, aj int64
	var cm, cn, co, cp, cq, cr, cs, ct, B, t, ak, al, cu, cv, cw, cx int64
	var cy, cz, C, cA, cB, cC, cD, cE, cF, cG, f, am, cH, cI, cJ, cK int64
	var an, g, h, cL, cM, ao, D, cN, cO, ap, aq, ar, as, at, au, av int64
	var aw, u, ax, k, ay, az, aA, cP, aB, aC, d, cQ, cR int64
	var l, aD, E, aE, aF, cS, cT, aG, cU, n, aH, F, aI, aJ, q, aK float64
	var aL, aM, cV, aN, aO, aP, aQ, i float64
	aR = m.G0
	b = aR - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1200)) < 131073 {
		goto f
	}
	Fn946(m, b+1200)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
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
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	Fn2673(m, b+1184, b+768, 87888, 1351952)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if bF == 1 {
		G = b + 1184
		goto n
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	Fn1125(m, b+1040, b+752)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = b + 1040
n:
	l = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
p:
	if I&18874368 == 0 {
		goto g
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	Fn2673(m, b+1040, b+736, 87720, 1352024)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Z
	*(*float64)(unsafe.Add(a, uint32(l5))) = aF
	aa = Z & 4294967295
	if aa != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto g
	}
q:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = 0
	x = aa
	p = ab
	e = ab
h:
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	Fn2673(m, b+1040, b+720, 87664, 1352096)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if bM != 1 {
		goto i
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(cS, float64(22)) != 0 {
		goto i
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	Fn2673(m, b+1040, b+704, 87816, 1352168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aZ != 7 {
		g = p
		h = e
		goto b
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(cT) != 0 {
		g = p
		h = e
		goto b
	}
i:
	if p != 6 {
		a0 = 0
		a1 = Fn2542(m, a0, 6)
		a = m.M
		a2 = *(*int32)(unsafe.Add(a, _consts[2]))
		K = a1 + a2
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(K))) = J + 578
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bS
	Fn61(m, b+1040, b+688, l2, b+672, b+656, b+640)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bU
	Fn2673(m, b+1040, b+624, 87664, 1352240)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aG = float64(0)
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if bV != 1 {
		q = aG
		goto j
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(cU, float64(30)) != 0 {
		q = aG
		goto j
	}
	if x != 9 {
		goto r
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	Fn1082(m, b+1152, b+592)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
s:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if b2 == 1 {
		L = b + 1152
		goto t
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	Fn1125(m, b+1040, b+576)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = b + 1040
t:
	n = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
v:
	if O&18874368 != 0 {
		goto w
	}
	aJ = float64(0)
x:
	q = aJ
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = q
	aK = float64(0)
	if base.F64_gt(q, aK)|base.F64_lt(q, aK) != 1 {
		goto y
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	Fn2673(m, b+1136, b+560, 87736, 1352384)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b8
	Fn2673(m, b+1120, b+544, 88176, 1352456)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ca
y:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(ac+-1) {
		goto z
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto k
	}
	an = e
A:
	g = 6
	h = an
b:
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn2673(m, b+1040, b, 87688, 1353032)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l5))) = aQ
	D = ao & 4294967295
	if D != 7 {
		x = D
		p = g
		e = h
		goto h
	}
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		x = D
		p = g
		e = h
		goto h
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br == 0 {
		goto B
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
C:
	m.G0 = b + 3248
	return
a:
	return
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		H = 0
		goto D
	}
	aD = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aD)), l)
	if base.F64_lt(E, float64(0)) != 0 {
		goto E
	}
	aE = E
F:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
D:
	I = H
	goto p
E:
	aE = base.F64_add(E, aD)
	goto F
c:
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	R = 72
	S = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[4]))))
	v = S * 12
	r = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if uint32(bt) <= uint32(r) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5]))) = r + T
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(r)>>4)))) = uint8(R)
	o = r
H:
	s = bs + o
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aq = 4647996290423062528
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	U = b + 160
	i = *(*float64)(unsafe.Add(a, uint32(U)))
	as = *(*int64)(unsafe.Add(a, uint32(U)+8))
	at = as + -1
	if 3 < uint64(at) {
		goto d
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	au = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(au) {
		goto J
	}
	av = au
K:
	u = av
l:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bz + o
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if u == 0 {
		goto L
	}
	ax = u
M:
	*(*int64)(unsafe.Add(a, uint32(Y+by)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = k
	ay = 4647996290423062528
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(o)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	cP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	Fn840(m, b+1040, b+144, b+128, b+112, b+96)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aC
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1108(m, b+912, b+80, b+64, b+48, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	Fn2560(m, b+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	Fn2673(m, b+1040, b+608, 32888, 1352312)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b1
	goto s
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		N = 0
		goto N
	}
	aH = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aH)), n)
	if base.F64_lt(F, float64(0)) != 0 {
		goto O
	}
	aI = F
P:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
N:
	O = N
	goto v
O:
	aI = base.F64_add(F, aH)
	goto P
w:
	aJ = float64(1)
	goto x
k:
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ce
	Fn2673(m, b+1040, b+512, 87856, 1352528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	Fn2673(m, b+1040, b+496, 320, 1352600)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = A
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cf
	if A == 0 {
		goto c
	}
	if A != 7 {
		goto Q
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto c
	}
Q:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	Fn2673(m, b+1040, b+480, 320, 1352672)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	be = Fn2654(m, b+464, 98400, 4)
	a = m.M
	if be != 0 {
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	Fn2673(m, b+1040, b+448, 320, 1352744)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cl
	Fn2673(m, b+1040, b+432, 30584, 1352816)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ai
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	Fn2673(m, b+1072, b+416, 107752, 1352888)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cr
	Fn56(m, b+1104, l2, b+400, b+384)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	P = Fn2654(m, b+368, 98320, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	if P != 0 {
		goto R
	}
	aN = float64(1)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aN
	B = 6
	if P != 0 {
		g = B
		h = e
		goto b
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = t
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = t
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn59(m, b+1040, l2, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cA
	if 1 < uint64(C+-1) {
		goto T
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto e
	}
	g = B
	h = e
	goto b
z:
	ad = 6
	if ac == 0 {
		g = ad
		h = e
		goto b
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cc
	ba = Fn2548(m, b+528)
	a = m.M
	if ba == 0 {
		g = ad
		h = e
		goto b
	}
	goto k
R:
	aN = float64(0)
	goto S
e:
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	Fn2673(m, b+1040, b+256, 87720, 1352960)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cG
	if e != 6 {
		bm = 0
		bn = Fn2542(m, bm, 6)
		a = m.M
		bo = *(*int32)(unsafe.Add(a, _consts[2]))
		Q = bn + bo
		*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(Q))) = J + 577
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Fn60(m, b+1040, b+240, l2, b+224, b+208, b+192, b+176)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	an = 6
	goto A
T:
	if C == 0 {
		goto e
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	bk = Fn2548(m, b+272)
	a = m.M
	if bk != 0 {
		g = B
		h = e
		goto b
	}
	goto e
B:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto C
G:
	bv = Fn2564(m, T, R)
	a = m.M
	o = bv
	goto H
d:
	u = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
I:
	if base.F64_ge(i, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
U:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
V:
	u = base.I64_extend_i32_u(X) | -2212217395085312
	goto l
J:
	av = 9221120237041090560
	goto K
m:
	bw = 0
	V = Fn2542(m, bw, 4)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	w = V + bx
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(i, float64(0))
	if uint64(aw) < 4294967296 {
		goto W
	}
	W = 2
X:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	X = V
	goto V
W:
	W = 1
	goto X
L:
	ax = -2243003720663040
	goto M
}
func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn946(m, b+848)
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
	aK = Fn1285(m, b+576)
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
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn1129(m, b+2896, b+560)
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
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn1213(m, b+688, b+544, b+528)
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
	Fn2673(m, b+832, b+128, 92768, 1183544)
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
	Fn1576(m, b+816, b+112, 92752, b+96, 1183616, 1)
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
	Fn2673(m, b+2896, b+80, 93800, 1183688)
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
	Fn1576(m, b+2896, b+32, 93800, b+16, 1183760, 1)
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
	Fn55(m, b+2896, l1, b)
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
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn2652(m, d+32, d)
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
	Fn2673(m, b+2896, b+368, 67120, 1470392)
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
	Fn1728(m, b+2896, b+352, b+336, b+320)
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
	br = Fn2548(m, b+288)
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
	a8 = Fn2548(m, b+512)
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
	Fn1729(m, b+2896, b+432, b+416)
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
	Fn1070(m, b+2896, b+400, b+384)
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
	Fn1729(m, b+752, b+496, b+480)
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
	Fn1554(m, b+2896, b+464, k)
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
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cC
	dh = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dh
	if f == 6 {
		goto U
	}
	bs = 0
	ad = Fn2542(m, bs, 6)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = ad + bt
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 698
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
	Fn911(m, b+2896, b+272, l1, b+256, b+240, b+224, b+208, b+192, b+176, b+160, b+144)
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
	bq = Fn2548(m, b+304)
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
	Fn2562(m, 42, 67664)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2562(m, 42, 67664)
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
		bz = Fn2655(m, b+64, b+48)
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
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, F, G, H, a3, a4, a5, a6, a7, a8, I int32
	var J, K, a9, L, ba, bb, N, O, bc, q, bd, be, bf, bg, P, Q int32
	var R, bh, bi, S, T, U, bj, bk, bl, bm, bn, V, W, X, bo, bp int32
	var bq, br, bs, bt, Y, Z, aa, bu, bv, d, ab, bw, ac, bx, ad, ae int32
	var by, bz, bA, bB, bC, bD, af, ag, ah, bE, bF int32
	var c, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, l int64
	var bU, bV, bW, bX, v, bY, bZ, w, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var ai, aj, b8, b9, ca, cb, n, r, cc, cd, ak, al, ce, cf, cg, ch int64
	var ci, am, cj, ck, cl, cm, cn, an, co, cp, cq, cr, cs, ct, x, cu int64
	var cv, ao, ap, cw, cx, aq, cy, cz, cA, ar, cB, cC, cD, as, cE, cF int64
	var at, au, cG, cH, av, cI, cJ, cK, aw, cL, cM, cN, cO, cP, ax, cQ int64
	var ay, az, cR, cS, aA, cT, cU, cV, aB, cW, cX, cY, aC int64
	var e, aD, y, aE, cZ, c0, f, aF, s, t, aG, aH, aI, aJ, o, p float64
	var u, aK, g, aL, z, aM, h, aN, A, aO, c1, B, aP, i, aQ, C float64
	var aR, aS, aT, j, aU, D, aV, c2, c3, k, aW, E, aX float64
	aY = m.G0
	b = aY - 2976
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+896)) < 131073 {
		goto i
	}
	Fn946(m, b+896)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	Fn2673(m, b+880, b+656, 87880, 1378520)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bI == 1 {
		F = b + 880
		goto q
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	Fn1125(m, b+2960, b+640)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = b + 2960
q:
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
s:
	if H&32 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a3 != 7 {
		goto j
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cZ) != 0 {
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	Fn90(m, b+864, b+448, b+432)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	u = c0
	r = bP
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = r
	if 1 < uint64(r+-1) {
		goto u
	}
	aK = float64(0)
	if base.F64_gt(u, aK)|base.F64_lt(u, aK) == 1 {
		goto k
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB == 0 {
		goto v
	}
	ay = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn1266(m, b+2960, b+64, b+48, -1554927784)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cT
	if aA == 1 {
		af = b + 816
		goto w
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	Fn1125(m, b+2944, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	af = b + 2944
w:
	k = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
y:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(ah & -16777217)
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn1576(m, b+2960, b+16, 32888, b, 1379528, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
b:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 2976
	return
a:
	return
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		G = 0
		goto z
	}
	aD = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aD)), e)
	if base.F64_lt(y, float64(0)) != 0 {
		goto A
	}
	aE = y
B:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
z:
	H = G
	goto s
A:
	aE = base.F64_add(y, aD)
	goto B
v:
	Fn2562(m, 42, 67664)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	Fn90(m, b+2960, b+624, b+608)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = f
	if 1 < uint64(l+-1) {
		goto C
	}
	aF = float64(0)
	if base.F64_gt(f, aF)|base.F64_lt(f, aF) == 1 {
		goto l
	}
	p = f
	n = l
e:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = p
	u = p
	r = n
	goto t
l:
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	Fn2673(m, b+2960, b+576, 88128, 1378880)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bZ
	Fn2673(m, b+2960, b+560, 88128, 1378952)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = t
	if v != 1 {
		goto D
	}
	I = base.B2i32(w != 1) | base.F64_ne(s, t)
	if I == 0 {
		goto f
	}
	o = base.F64_convert_i32_u(I)
c:
	p = o
	n = 2
	goto e
C:
	if l == 0 {
		p = f
		n = 0
		goto e
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	a6 = Fn2548(m, b+592)
	a = m.M
	if a6 == 0 {
		p = f
		n = l
		goto e
	}
	goto l
f:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b5
	Fn2673(m, b+848, b+512, 97544, 1379024)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	Fn2673(m, b+832, b+496, 97544, 1379096)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if aj != 1 {
		goto E
	}
	q = base.B2i32(ai != 1) | base.F64_ne(aI, aJ)
g:
	o = base.F64_convert_i32_u(q)
	goto c
D:
	J = base.I32_wrap_i64(w)
	K = base.I32_wrap_i64(v)
	if K&-129 != 67 {
		goto F
	}
	if J&-129 == 67 {
		goto G
	}
F:
	if K == J {
		goto H
	}
	o = float64(1)
	goto c
G:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	L = Fn2655(m, b+544, b+528)
	a = m.M
	if L != 0 {
		goto f
	}
	if L != 0 {
		goto I
	}
	aH = float64(1)
J:
	o = aH
	goto c
H:
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t))
	if a9 == 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto K
	}
	aG = float64(0)
L:
	o = aG
	goto c
K:
	aG = float64(1)
	goto L
I:
	aH = float64(0)
	goto J
E:
	N = base.I32_wrap_i64(ai)
	O = base.I32_wrap_i64(aj)
	if O&-129 != 67 {
		goto M
	}
	if N&-129 == 67 {
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
		cb = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = cb
		bc = Fn2655(m, b+480, b+464)
		a = m.M
		q = base.B2i32(bc == 0)
		goto g
	}
M:
	if O != N {
		q = 1
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(aI) != base.I32_trunc_sat_f64_u(aJ))
	goto g
k:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == 0 {
		goto N
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	al = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	Fn1266(m, b+816, b+400, b+384, -1554927784)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cg == 1 {
		P = b + 816
		goto O
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ci
	Fn1125(m, b+2944, b+368)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	P = b + 2944
O:
	g = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
Q:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(R | 16777216)
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn1576(m, b+2960, b+352, 32888, b+336, 1379168, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if an == 1 {
		S = l6
		goto R
	}
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	Fn1125(m, b+2960, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	S = b + 2960
R:
	h = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
T:
	if an != 1 {
		goto b
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ne(c1, base.F64_convert_i32_u(U&335544128)) != 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	Fn2673(m, b+864, b+304, 87736, 1379240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	Fn2673(m, b+2960, b+288, 107424, 1379312)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = B
	if 1 < uint64(x+-1) {
		goto U
	}
	aP = float64(0)
	if base.F64_gt(B, aP)|base.F64_lt(B, aP) == 1 {
		goto m
	}
n:
	Fn91(m, b+2960, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(as+-1) {
		goto V
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto o
	}
p:
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	d = bv + l1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3376)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2432)) = uint8(ab)
	c2 = *(*float64)(unsafe.Add(a, uint32(d)+3368))
	*(*float64)(unsafe.Add(a, uint32(d)+2424)) = c2
	if uint32(ab) < 3 {
		goto h
	}
	bw = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	if ac == bw {
		goto h
	}
	if uint32(l1) < uint32(ac) {
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = int32(uint32(l1) >> 5)
	ae = bx + ad&134217472 + ad&224
	cO = *(*int64)(unsafe.Add(a, uint32(ae)))
	cP = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if cO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cP^-1) == 0 {
		goto h
	}
W:
	by = *(*int32)(unsafe.Add(a, _consts[14]))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(l1)>>9)))) = uint8(bz)
h:
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	Fn2560(m, b+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if r == 0 {
		goto d
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	bd = Fn2548(m, b+416)
	a = m.M
	if bd == 0 {
		goto d
	}
	goto k
N:
	Fn2562(m, 42, 67664)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		Q = 0
		goto X
	}
	aL = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aL)), g)
	if base.F64_lt(z, float64(0)) != 0 {
		goto Y
	}
	aM = z
Z:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
X:
	R = Q
	goto Q
Y:
	aM = base.F64_add(z, aL)
	goto Z
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		T = 0
		goto aa
	}
	aN = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aN)), h)
	if base.F64_lt(A, float64(0)) != 0 {
		goto ab
	}
	aO = A
ac:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
aa:
	U = T
	goto T
ab:
	aO = base.F64_add(A, aN)
	goto ac
m:
	ao = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	Fn1266(m, b+2960, b+256, b+240, -1554927784)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cy
	if aq == 1 {
		V = b + 816
		goto ad
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn1125(m, b+2944, b+224)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	V = b + 2944
ad:
	i = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
af:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(X | 8192)
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn1576(m, b+2960, b+208, 32888, b+192, 1379384, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
U:
	if x == 0 {
		goto n
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	bl = Fn2548(m, b+272)
	a = m.M
	if bl == 0 {
		goto n
	}
	goto m
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		W = 0
		goto ag
	}
	aQ = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aQ)), i)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ah
	}
	aR = C
ai:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
ag:
	X = W
	goto af
ah:
	aR = base.F64_add(C, aQ)
	goto ai
o:
	at = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn1266(m, b+2960, b+160, b+144, -1554927784)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	if av == 1 {
		Y = b + 816
		goto aj
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	Fn1125(m, b+2944, b+128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Y = b + 2944
aj:
	j = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
al:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aa | 8192)
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn1576(m, b+2960, b+112, 32888, b+96, 1379456, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
V:
	if as == 0 {
		goto p
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cF
	br = Fn2548(m, b+176)
	a = m.M
	if br == 0 {
		goto p
	}
	goto o
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Z = 0
		goto am
	}
	aU = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(D, float64(0)) != 0 {
		goto an
	}
	aV = D
ao:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
am:
	aa = Z
	goto al
an:
	aV = base.F64_add(D, aU)
	goto ao
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ag = 0
		goto ap
	}
	aW = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(E, float64(0)) != 0 {
		goto aq
	}
	aX = E
ar:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ap:
	ah = ag
	goto y
aq:
	aX = base.F64_add(E, aW)
	goto ar
}
func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, b, bk, bl, bm, bn, f, bo, I, J, K, bp, L, N, O, P int32
	var bq, Q, R, s, br, bs, bt, S, T, U, V, W, bu, bv, bw, X int32
	var Y, Z, bx, aa, ab, by, bz, bA, bB, ac, ad, ae, af, ag, bC, bD int32
	var ah, bE, bF, ai, aj, ak, al, bG, am, p, bH, bI, bJ, an, ao, ap int32
	var aq, bK, bL int32
	var q, bM, bN, bO, bP, bQ, bR, ar, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, as, at, b3, b4, b5, b6, b7, au, b8, b9, ca, av, aw int64
	var cb, cc, ax, cd, ce, cf, cg, ch, ay, ci, cj, ck, cl, t, cm, cn int64
	var az, aA, co, cp, cq, cr, cs, aB, ct, cu, cv, cw, cx, cy, cz, aC int64
	var aD, cA, cB, cC, aE, r, cD, cE, cF, aF, cG, cH, cI, aG, cJ, u int64
	var aH, aI, aJ, cK, cL, cM, cN, cO, aK, aL, aM, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aN int64
	var v, c4, g, aO, w, aP, h, aQ, x, aR, c5, i, aS, y, aT, j float64
	var aU, z, aV, d, k, aW, A, aX, aY, aZ, B, a0, l, a1, C, a2 float64
	var n, a3, D, a4, a5, a6, o, a7, E, a8, a9, F, ba, bb, bc, c6 float64
	var c7, c, bd, G, be, c8, c9, bf, da, e, bg, H, bh, bi, db float64
	bj = m.G0
	b = bj - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bk-(b+880)) < 131073 {
		goto c
	}
	Fn946(m, b+880)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	Fn147(m, b+864, l1, b+592, b+576)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	v = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	f = bn + l1
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	c4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bT
	if ar == 1 {
		I = b + 864
		goto i
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	Fn1125(m, b+800, b+560)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	I = b + 800
i:
	g = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	Fn1125(m, b+784, b+544)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
m:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(K & (N ^ -1))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = v
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))))
	c5 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b0
	i = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b2
	Fn1125(m, b+800, b+528)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
q:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	s = P & (R ^ -1)
	d = base.F64_convert_i32_s(s)
	*(*float64)(unsafe.Add(a, uint32(l3))) = d
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto r
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	at = 4680951952442392576
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	Fn1266(m, b+848, b+512, b+496, -1053101416)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if b5 == 1 {
		S = b + 848
		goto s
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	Fn1125(m, b+800, b+480)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	S = b + 800
s:
	k = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
u:
	aY = base.F64_abs(d)
	if base.F64_lt(aY, float64(9.223372036854776e+18)) != 0 {
		W = s
		goto v
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		V = 0
		goto w
	}
	aZ = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aZ)), d)
	if base.F64_lt(B, float64(0)) != 0 {
		goto x
	}
	a0 = B
y:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
w:
	W = V
v:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(W | U)
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	Fn1576(m, b+864, b+464, 90448, b+448, 1140848, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = 4680953601709834240
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn1266(m, b+800, b+432, b+416, 1918158314)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ax
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	if ax == 1 {
		X = b + 848
		goto z
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	Fn1125(m, b+784, b+400)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	X = b + 784
z:
	l = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
B:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	Fn1125(m, b+704, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
D:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(Z & (ab ^ -1))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	Fn1576(m, b+800, b+368, 90472, b+352, 1140920, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cl
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t
	if 1 < uint64(t+-1) {
		goto E
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto d
	}
b:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	Fn2673(m, b+800, b+240, 90592, 1141064)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aD
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l5))) = aD
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	bb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(bb, float64(0)) == 0 {
		goto e
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	ah = base.B2i32(cC == 1)
	bc = bb
F:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = v
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+640)))
	c6 = *(*float64)(unsafe.Add(a, uint32(f)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cF
	Fn1728(m, b+800, b+224, b+208, b+192)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cG
	if aF == 1 {
		ai = b + 832
		goto G
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn1125(m, b+800, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ai = b + 800
G:
	c7 = *(*float64)(unsafe.Add(a, uint32(ai)))
	c = base.F64_sub(float64(31), c7)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cJ
	al = base.I32_wrap_i64(aG)
	if al == 72 {
		goto J
	}
	if al != 0 {
		goto K
	}
	Fn2562(m, 42, 67664)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		J = 0
		goto L
	}
	aO = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aO)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto M
	}
	aP = w
N:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
L:
	K = J
	goto k
M:
	aP = base.F64_add(w, aO)
	goto N
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		L = 0
		goto O
	}
	aQ = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aQ)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto P
	}
	aR = x
Q:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
O:
	N = L
	goto m
P:
	aR = base.F64_add(x, aQ)
	goto Q
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		O = 0
		goto R
	}
	aS = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aS)), i)
	if base.F64_lt(y, float64(0)) != 0 {
		goto S
	}
	aT = y
T:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
R:
	P = O
	goto o
S:
	aT = base.F64_add(y, aS)
	goto T
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Q = 0
		goto U
	}
	aU = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aU)), j)
	if base.F64_lt(z, float64(0)) != 0 {
		goto V
	}
	aV = z
W:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
U:
	R = Q
	goto q
V:
	aV = base.F64_add(z, aU)
	goto W
r:
	Fn2562(m, 42, 67664)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		T = 0
		goto X
	}
	aW = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(A, float64(0)) != 0 {
		goto Y
	}
	aX = A
Z:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
X:
	U = T
	goto u
Y:
	aX = base.F64_add(A, aW)
	goto Z
x:
	a0 = base.F64_add(B, aZ)
	goto y
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Y = 0
		goto aa
	}
	a1 = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a1)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ab
	}
	a2 = C
ac:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
aa:
	Z = Y
	goto B
ab:
	a2 = base.F64_add(C, a1)
	goto ac
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aa = 0
		goto ad
	}
	a3 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a3)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ae
	}
	a4 = D
af:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
ad:
	ab = aa
	goto D
ae:
	a4 = base.F64_add(D, a3)
	goto af
d:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	aA = 4680960748535414784
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn1266(m, b+832, b+320, b+304, 602325391)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cq == 1 {
		ac = b + 832
		goto ag
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cs
	Fn1125(m, b+784, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ac = b + 784
ag:
	o = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
ai:
	if base.F64_lt(aY, float64(9.223372036854776e+18)) != 0 {
		ag = s
		goto aj
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		af = 0
		goto ak
	}
	a9 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a9)), d)
	if base.F64_lt(F, float64(0)) != 0 {
		goto al
	}
	ba = F
am:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
ak:
	ag = af
aj:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(ag | ae)
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn1576(m, b+800, b+272, 90576, b+256, 1140992, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	goto b
E:
	if t == 0 {
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	bz = Fn2548(m, b+336)
	a = m.M
	if bz == 0 {
		goto b
	}
	goto d
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ad = 0
		goto an
	}
	a7 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a7)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ao
	}
	a8 = E
ap:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
an:
	ae = ad
	goto ai
ao:
	a8 = base.F64_add(E, a7)
	goto ap
al:
	ba = base.F64_add(F, a9)
	goto am
e:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	db = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = base.B2i32(cX != 1) | base.F64_ne(db, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aq)
	if aq != 1 {
		goto aq
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	Fn149(m, b+800, l1, b+32, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
aq:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 2928
	return
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		aj = 0
		goto ar
	}
	bd = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bd)), c)
	if base.F64_lt(G, float64(0)) != 0 {
		goto as
	}
	be = G
at:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
ar:
	ak = aj
	goto I
as:
	be = base.F64_add(G, bd)
	goto at
f:
	if ah&1 != 0 {
		e = bc
		goto au
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	Fn1125(m, b+800, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = da
au:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	ap = ao & int32(int64(int32(1)<<(uint(ak)%32))^int64(int32(-1)))
	bi = base.F64_convert_i32_s(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bi
	if 0 < ap {
		ah = 1
		bc = bi
		goto F
	}
	goto e
K:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	Fn1253(m, b+800, b+96, b+80, b+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
	goto f
J:
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_u(c)
ax:
	if 2147483646 < uint32(p) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto h
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	aH = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn2639(m, base.I32_trunc_sat_f64_u(c8), p, b+112)
	a = m.M
	aK = u
	bf = float64(-1)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bf
	goto f
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto az
	}
	am = 0
aA:
	p = am
	goto ax
az:
	am = -1
	goto aA
h:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	aJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cK
	Fn1253(m, b+800, b+160, b+144, b+128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aK = cO
	bf = c9
	goto ay
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		an = 0
		goto aB
	}
	bg = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bg)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aC
	}
	bh = H
aD:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
aB:
	ao = an
	goto aw
aC:
	bh = base.F64_add(H, bg)
	goto aD
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bS, b, bT, bU, bV, ag, bW, F, G, k, q, bX, bY, bZ, b0, b1 int32
	var ah, ai, aj, H, r, b2, b3, b4, i, s, ak, b5, al, b6, I, am int32
	var an, b7, b8, ao, ap, b9, aq, ca, J, ar, as, cb, at, au, cc, av int32
	var cd, K, aw, ax, ce, ay, cf, L, az, aA, aB, cg, ch, N, O, P int32
	var ci, cj, aC, ck, aD, aE, Q, t, cl, cm, cn, co, u, cp, cq, v int32
	var aF, aG, aH, l, aI, aJ, cr, cs, g, ct, n, R, aK, S, cu, cv int32
	var cw, T, U, V, cx, cy, aL, aM, cz, cA, cB, cC, cD, aN, cE, aO int32
	var aP, W, w, cF, cG, cH, cI, x, cJ, cK, y, aQ, aR, aS, z, cL int32
	var aT, cM, cN, h, cO, o, X, aU, Y, cP, cQ, cR, Z, aa, ab, cS int32
	var cT, aV, aW, cU, cV, cW, cX int32
	var c, cY, cZ, A, aX, c0, c1, aY, c2, c3, aZ, a0, a1, a2, a3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, a4, a5, a6, a7, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, a8, dn, do, a9, ba, bb, bc, bd, B, be int64
	var dp, dq, bf, bg, bh, bi, bj, C, bk, dr, ds, bl, bm, bn, bo, bp int64
	var D, bq, br, bs, bt, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, bu, dF, dG, dH, dI, dJ, dK, dL, bv, bw, dM, bx, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, by, bz, bA, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, bB, bC, ee, bD, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, bE, bF int64
	var bG, eu, ev, ew, ex, ey, ez, eA, bH int64
	var ac, eB, bI, bJ, eC, d, e, f, eD, ad, bK, bL, bM, bN, ae, E float64
	var bO, bP, j, af, p, bQ, bR, eE, eF, eG, eH, eI, eJ float64
	_ = bW
	bS = m.G0
	b = bS - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bT-(b+1120)) < 131073 {
		goto h
	}
	Fn946(m, b+1120)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
h:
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
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	Fn301(m, b+3168, l1, b+880)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	A = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if A != 1 {
		goto w
	}
	if base.F64_ne(ac, float64(2)) != 0 {
		goto x
	}
y:
	F = 5232
	G = 5224
i:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	q = k + l1
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(q+F))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aX
	eB = *(*float64)(unsafe.Add(a, uint32(q+G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eB
	if aX != 6 {
		goto z
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c1
	Fn1552(m, b+1024, b+752)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aY+-1) {
		goto A
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto j
	}
k:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ai = 72
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[4]))))
	H = ah * 12
	r = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	if uint32(b2) <= uint32(r) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = r + aj
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(r)>>4)))) = uint8(ai)
	i = r
C:
	s = k + i
	a8 = 3
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	ak = b + 608
	d = *(*float64)(unsafe.Add(a, uint32(ak)))
	a9 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	ba = a9 + -1
	if uint64(a8) < uint64(ba) {
		goto c
	}
	switch base.I32_wrap_i64(ba) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	bb = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bb) {
		goto E
	}
	bc = bb
F:
	B = bc
l:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = b8 + i
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	if B == 0 {
		goto G
	}
	be = B
H:
	*(*int64)(unsafe.Add(a, uint32(ao+b7)+16)) = be
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	ap = b + 592
	e = *(*float64)(unsafe.Add(a, uint32(ap)))
	bf = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto d
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	bh = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bh) {
		goto J
	}
	bi = bh
K:
	C = bi
m:
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	at = cb + i
	*(*int32)(unsafe.Add(a, uint32(at))) = 2
	if C == 0 {
		goto L
	}
	bk = C
M:
	*(*int64)(unsafe.Add(a, uint32(at+8)+16)) = bk
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ds
	au = b + 576
	f = *(*float64)(unsafe.Add(a, uint32(au)))
	bl = *(*int64)(unsafe.Add(a, uint32(au)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto e
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto N
	}
	bn = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bn) {
		goto O
	}
	bo = bn
P:
	D = bo
n:
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = ce + i
	*(*int32)(unsafe.Add(a, uint32(ay))) = 3
	if D == 0 {
		goto Q
	}
	bq = D
R:
	*(*int64)(unsafe.Add(a, uint32(ay+16)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(i)
	bs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bt
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	dv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dv
	Fn1265(m, b+3168, b+560, b+544, b+528)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
o:
	eD = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dw
	*(*float64)(unsafe.Add(a, uint32(l4))) = eD
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1040)))
	ad = *(*float64)(unsafe.Add(a, uint32(q)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto S
	}
	bK = float64(0)
	az = base.F64_gt(ad, bK) | base.F64_lt(ad, bK)
	if az != 0 {
		goto p
	}
	if az != 0 {
		goto T
	}
	bL = float64(1)
U:
	j = bL
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = j
	af = float64(0)
	N = base.F64_gt(j, af) | base.F64_lt(j, af)
	if N != 0 {
		goto V
	}
	p = float64(1)
W:
	if N != 0 {
		goto X
	}
	O = 2
Y:
	if N != 0 {
		goto Z
	}
	P = 0
aa:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bu+-1) {
		goto ab
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto q
	}
r:
	if P&base.B2i32(base.I32_trunc_sat_f64_u(p) == 0) != 0 {
		goto ac
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ea
	Fn2673(m, b+3168, b+208, 81992, 1181312)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eb
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eH
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ed
	aN = b + 1040
	cE = 2
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[4]))))
	W = aO * 12
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	cF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	if uint32(cF) <= uint32(w) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5]))) = w + aP
	cG = *(*int32)(unsafe.Add(a, _consts[7]))
	cH = 7
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(w)>>4)))) = uint8(cH)
	x = w
ae:
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_convert_i32_u(x)
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	y = cK + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aQ = x + 16
	aR = 2147483647
	if uint32(aQ) < uint32(aR) {
		goto af
	}
	aS = aR
ag:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aS
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	z = k + base.I32_trunc_sat_f64_u(eI)
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = p
	cL = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cL)
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	if aT != 0 {
		goto ah
	}
	cM = 0
	cN = m.G0
	h = cN - 32
	m.G0 = h
	cO = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[21])))
	X = Fn2633(m, o, o)
	a = m.M
	aU = o << 3
	if aU == cM {
		goto ai
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	cP = *(*int32)(unsafe.Add(a, uint32(Y+X)+4))
	base.MemoryCopy(m, Y+cP, Y+96520, aU)
ai:
	if o < 1 {
		goto aj
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = 96520
	aa = cQ
	ab = cR
ak:
	bB = *(*int64)(unsafe.Add(a, uint32(ab+Z)))
	if bB&-8796093022208 != -1618481116086272 {
		aV = ab
		goto al
	}
	cS = Fn2642(m, base.I32_wrap_i64(bB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(cS)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bC
	ee = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ee
	Fn2639(m, X, aa, h)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = cT
al:
	aW = aa + 1
	if o != aW {
		Z = Z + 8
		aa = aW
		ab = aV
		goto ak
	}
aj:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(X)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	Fn1500(m, b+3168, b+192, 1062584, b+176)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
am:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = er
	Fn2500(m, b+3168, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
f:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	m.G0 = b + 3184
	return
a:
	return
g:
	F = 5264
	G = 5256
	goto i
s:
	F = 5248
	G = 5240
	goto i
x:
	if base.F64_ne(ac, float64(8)) != 0 {
		goto g
	}
	goto s
w:
	ag = base.I32_trunc_sat_f64_u(ac)
	bW = base.B2i32(base.I32_wrap_i64(A) != 1)
	if base.I32_wrap_i64(A) != 1 {
		goto an
	}
	if ag == 2 {
		goto y
	}
an:
	if base.I32_wrap_i64(A) != 1 {
		goto g
	}
	if ag == 8 {
		goto s
	}
	goto g
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	Fn2673(m, b+1056, b+864, 69440, 1472120)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a7
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dm
	Fn2501(m, b+3168, b+848, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto o
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	Fn2673(m, b+3168, b+720, 69440, 1181096)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eC
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a1
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dc
	Fn2501(m, b+3168, b+704, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto o
A:
	if aY == 0 {
		goto k
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c3
	bX = Fn2548(m, b+736)
	a = m.M
	if bX == 0 {
		goto k
	}
	goto j
B:
	b4 = Fn2564(m, aj, ai)
	a = m.M
	i = b4
	goto C
c:
	B = a9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
ao:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ap:
	B = base.I64_extend_i32_u(an) | -2212217395085312
	goto l
E:
	bc = 9221120237041090560
	goto F
t:
	b5 = 0
	al = Fn2542(m, b5, 4)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	I = al + b6
	bd = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(d, float64(0))
	if uint64(bd) < 4294967296 {
		goto aq
	}
	am = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = am
	an = al
	goto ap
aq:
	am = 1
	goto ar
G:
	be = -2243003720663040
	goto H
d:
	C = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
I:
	if base.F64_ge(e, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
as:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
at:
	C = base.I64_extend_i32_u(as) | -2212217395085312
	goto m
J:
	bi = 9221120237041090560
	goto K
u:
	b9 = 0
	aq = Fn2542(m, b9, 4)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	J = aq + ca
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(e, float64(0))
	if uint64(bj) < 4294967296 {
		goto au
	}
	ar = 2
av:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ar
	as = aq
	goto at
au:
	ar = 1
	goto av
L:
	bk = -2243003720663040
	goto M
e:
	D = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
N:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
aw:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ax:
	D = base.I64_extend_i32_u(ax) | -2212217395085312
	goto n
O:
	bo = 9221120237041090560
	goto P
v:
	cc = 0
	av = Fn2542(m, cc, 4)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	K = av + cd
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(f, float64(0))
	if uint64(bp) < 4294967296 {
		goto ay
	}
	aw = 2
az:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aw
	ax = av
	goto ax
ay:
	aw = 1
	goto az
Q:
	bq = -2243003720663040
	goto R
p:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	aB = Fn2654(m, b+496, 90008, 10)
	a = m.M
	if aB == 0 {
		goto aA
	}
	if aB != 0 {
		goto aB
	}
	bN = float64(1)
aC:
	E = bN
aD:
	bO = float64(0)
	if base.F64_gt(E, bO)|base.F64_lt(E, bO) != 1 {
		j = E
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	ch = Fn2654(m, b+464, 89456, 5)
	a = m.M
	if ch != 0 {
		goto aE
	}
	bP = float64(1)
aF:
	j = bP
	goto b
S:
	if L&255 != 0 {
		goto aG
	}
	j = float64(1)
	goto b
T:
	bL = float64(0)
	goto U
aG:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	aA = Fn2548(m, b+512)
	a = m.M
	if aA != 0 {
		goto p
	}
	if aA != 0 {
		goto aH
	}
	bM = float64(1)
aI:
	j = bM
	goto b
aH:
	bM = float64(0)
	goto aI
aA:
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	cg = Fn2654(m, b+480, 89952, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	if cg != 0 {
		goto aJ
	}
	ae = float64(1)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ae
	E = ae
	goto aD
aB:
	bN = float64(0)
	goto aC
aJ:
	ae = float64(0)
	goto aK
aE:
	bP = float64(0)
	goto aF
V:
	p = af
	goto W
X:
	O = 0
	goto Y
Z:
	P = -1
	goto aa
q:
	if P&base.B2i32(base.I32_trunc_sat_f64_u(p) == 0) != 0 {
		goto aL
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	Fn2673(m, b+3168, b+432, 81992, 1181168)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dJ
	eE = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eE
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dL
	aC = b + 1040
	ck = 2
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[4]))))
	Q = aD * 12
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	if uint32(cl) <= uint32(t) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))) = t + aE
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	cn = 7
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(t)>>4)))) = uint8(cn)
	u = t
aN:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(u)
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	v = cq + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ck)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aF = u + 16
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto aO
	}
	aH = aG
aP:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aH
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	l = k + base.I32_trunc_sat_f64_u(eF)
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	if aJ != 0 {
		goto aQ
	}
	cr = 0
	cs = m.G0
	g = cs - 32
	m.G0 = g
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[23])))
	R = Fn2633(m, n, n)
	a = m.M
	aK = n << 3
	if aK == cr {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*int32)(unsafe.Add(a, uint32(S+R)+4))
	base.MemoryCopy(m, S+cu, S+96488, aK)
aR:
	if n < 1 {
		goto aS
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[2]))
	T = 96488
	U = cv
	V = cw
aT:
	bv = *(*int64)(unsafe.Add(a, uint32(V+T)))
	if bv&-8796093022208 != -1618481116086272 {
		aL = V
		goto aU
	}
	cx = Fn2642(m, base.I32_wrap_i64(bv))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(cx)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bw
	dM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dM
	Fn2639(m, R, U, g)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = cy
aU:
	aM = U + 1
	if n != aM {
		T = T + 8
		U = aM
		V = aL
		goto aT
	}
aS:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(R)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
	Fn1500(m, b+3168, b+416, 1062512, b+400)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
aV:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	Fn2500(m, b+3168, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto f
ab:
	if bu == 0 {
		goto r
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dG
	ci = Fn2548(m, b+448)
	a = m.M
	if ci == 0 {
		goto r
	}
	goto q
aL:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d1
	Fn2673(m, b+3168, b+304, 81992, 1181240)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eG
	by = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = by
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	Fn2500(m, b+3168, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto f
aM:
	co = Fn2564(m, aE, 7)
	a = m.M
	u = co
	goto aN
aO:
	aH = aF
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aJ)
	goto aV
ac:
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	Fn2673(m, b+3168, b+80, 81992, 1181384)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eJ
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	Fn2500(m, b+3168, b+64, b+48, b+32, b+16, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto f
ad:
	cI = Fn2564(m, aP, 7)
	a = m.M
	x = cI
	goto ae
af:
	aS = aQ
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aT)
	goto am
}
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, aw, ax, d, c, ay, az, aA, aB, y, p, aC, P, e, Q int32
	var z, aD, aE, aF, R, aG, aH, aI, aJ, aK, A, S, f, T, B, aL int32
	var aM, aN, U, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, V int32
	var W, g, X, D, aZ, a0, a1, Y, a2, a3, a4, a5, a6, a7, a8 int32
	var q, Z, a9, ba, bb, aa, bc, bd, be, bf, bg, bh, bi, r, bj, bk int64
	var h, bl, E, ab, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, k, ac, bA, bB, i, bC, F, ad, bD, bE, G, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, s, bW int64
	var bX, bY, bZ, ae, b0, b1, b2, b3, b4, b5, b6, b7, af, H, j, b8 int64
	var I, ag, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var t, cn, co, cp, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, cz, cA int64
	var cB int64
	var cC, ah, ai, aj, u, ak, l, cD, al, cE, w, x, am, n, cF, an float64
	var cG, K, cH, L, ao, ap, aq, cI, cJ, ar, N, o, cK, as, cL, v float64
	var at, O, au float64
	_ = aC
	av = m.G0
	b = av - 2752
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+688)) < 131073 {
		goto p
	}
	Fn946(m, b+688)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	c = d + l1
	cC = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cC
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	Fn1729(m, b+672, b+544, b+528)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aa+-1) {
		goto I
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto q
	}
r:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	Fn2673(m, b+2736, b+496, 91632, 1156760)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	r = bi
	u = aj
J:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	if 1 < uint64(r+-1) {
		goto K
	}
	ak = float64(0)
	if base.F64_gt(u, ak)|base.F64_lt(u, ak) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2752
	return
a:
	return
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto g
I:
	if aa == 0 {
		goto r
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	az = Fn2548(m, b+512)
	a = m.M
	if az == 0 {
		goto r
	}
	goto q
s:
	l = *(*float64)(unsafe.Add(a, uint32(c)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(y) & 255
	p = base.I32_wrap_i64(r)
	aC = base.B2i32(p != 72)
	if p != 72 {
		goto L
	}
	if y&255 != 1 {
		goto h
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto u
	}
	e = base.I32_trunc_sat_f64_u(l)
M:
	if 2147483646 < uint32(e) {
		goto v
	}
	if base.F64_ne(l, base.F64_convert_i32_u(e)) != 0 {
		goto v
	}
	Q = base.I32_trunc_sat_f64_u(u)
	z = d + Q
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aD) <= uint32(e) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aE) <= uint32(e) {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aF+e<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	ac = 1
	x = base.F64_reinterpret_i64(h)
O:
	am = float64(0)
	if base.F64_gt(x, am)|base.F64_lt(x, am) != 1 {
		goto i
	}
	s = ac
	L = x
w:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	if 1 < uint64(s+-1) {
		goto P
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto x
	}
y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn2673(m, b+2736, b, 91632, 1157336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = au
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	r = cB
	u = au
	goto J
K:
	if r == 0 {
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	aB = Fn2548(m, b+480)
	a = m.M
	if aB == 0 {
		goto t
	}
	goto s
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(A) & 255
	if p != 72 {
		goto Q
	}
	if A&255 != 1 {
		goto j
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto z
	}
	f = base.I32_trunc_sat_f64_u(n)
R:
	if 2147483646 < uint32(f) {
		goto A
	}
	if base.F64_ne(n, base.F64_convert_i32_u(f)) != 0 {
		goto A
	}
	T = base.I32_trunc_sat_f64_u(u)
	B = d + T
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aL) <= uint32(f) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aN+f<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto S
	}
	G = 1
	K = base.F64_reinterpret_i64(i)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = K
k:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+608))
	s = bV
	L = cH
	goto w
T:
	if k == 0 {
		goto i
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	aK = Fn2548(m, b+352)
	a = m.M
	if aK != 0 {
		s = k
		L = w
		goto w
	}
	goto i
C:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k
	if 1 < uint64(k+-1) {
		goto T
	}
	ac = k
	x = w
	goto O
d:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	k = bz
	w = cE
	goto C
h:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = by
	Fn1729(m, b+2736, b+432, b+416)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
L:
	if p&-129 != 67 {
		goto h
	}
	if y&255 != 1 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	Fn1070(m, b+2736, b+464, b+448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
u:
	if base.F64_gt(l, float64(0)) != 0 {
		goto U
	}
	P = 0
V:
	e = P
	goto M
U:
	P = -1
	goto V
v:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	Fn1729(m, b+2736, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Q)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	Fn1554(m, b+2736, b+368, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
N:
	if h&4398046511104 == 0 {
		goto W
	}
	R = b + 2736
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	E = bl
	al = cD
X:
	if base.I32_wrap_i64(E) != 0 {
		k = E
		w = al
		goto C
	}
	goto b
W:
	E = int64(uint64(h)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto X
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	Fn1729(m, b+2736, b+304, b+288)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	goto k
Q:
	if p&-129 != 67 {
		goto j
	}
	if A&255 != 1 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	Fn1070(m, b+2736, b+336, b+320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	goto k
z:
	if base.F64_gt(n, float64(0)) != 0 {
		goto Y
	}
	S = 0
Z:
	f = S
	goto R
Y:
	S = -1
	goto Z
A:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	Fn1729(m, b+608, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(T)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	Fn1554(m, b+2736, b+240, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	G = bE
	K = cG
	goto B
S:
	if i&4398046511104 == 0 {
		goto aa
	}
	U = b + 2736
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	F = bC
	an = cF
ab:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		K = an
		goto B
	}
	goto c
aa:
	F = int64(uint64(i)>>43) & 255
	an = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ab
x:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn2673(m, b+2736, b+208, 87704, 1156832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aq
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	Fn2673(m, b+2736, b+192, 87720, 1156904)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	if aV != 7 {
		goto l
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(cI) != 0 {
		goto l
	}
	if base.I32_wrap_i64(ae) != 7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto m
	}
ac:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	Fn2673(m, b+624, b+176, 87720, 1156976)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aX != 7 {
		goto l
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto m
	}
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn382(m, b+2736, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b7
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if af != 7 {
		goto ad
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto m
	}
ad:
	H = af
	N = ar
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(C) & 255
	V = base.I32_wrap_i64(H)
	if V != 72 {
		goto ae
	}
	if C&255 != 1 {
		goto n
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto E
	}
	g = base.I32_trunc_sat_f64_u(o)
af:
	if 2147483646 < uint32(g) {
		goto F
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto F
	}
	X = base.I32_trunc_sat_f64_u(N)
	D = d + X
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aZ) <= uint32(g) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(a0) <= uint32(g) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+a1+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	t = 1
	v = base.F64_reinterpret_i64(j)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	if 1 < uint64(t+-1) {
		goto ah
	}
	at = float64(0)
	if base.F64_gt(v, at)|base.F64_lt(v, at) == 1 {
		goto o
	}
H:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	Fn382(m, b+2736, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cu
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if J != 7 {
		H = J
		N = O
		goto D
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		H = J
		N = O
		goto D
	}
m:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto g
P:
	if s == 0 {
		goto y
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	aS = Fn2548(m, b+224)
	a = m.M
	if aS == 0 {
		goto y
	}
	goto x
f:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	t = cm
	v = cL
	goto G
n:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	Fn1729(m, b+2736, b+112, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
ae:
	if V&-129 != 67 {
		goto n
	}
	if C&255 != 1 {
		goto n
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	Fn1070(m, b+2736, b+144, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
E:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ai
	}
	W = 0
aj:
	g = W
	goto af
ai:
	W = -1
	goto aj
F:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn1729(m, b+2736, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(X)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	Fn1554(m, b+2736, b+48, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto f
ag:
	if j&4398046511104 == 0 {
		goto ak
	}
	Y = b + 2736
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	I = b8
	as = cK
al:
	if base.I32_wrap_i64(I) != 0 {
		t = I
		v = as
		goto G
	}
	goto e
ak:
	I = int64(uint64(j)>>43) & 255
	as = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto al
o:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto g
ah:
	if t == 0 {
		goto H
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	a6 = Fn2548(m, b+32)
	a = m.M
	if a6 == 0 {
		goto H
	}
	goto o
	goto o
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, E, l, w, bm, c, F, bn, G, x, bo int32
	var bp, bq, br, bs, bt, bu, H, bv, I, J, y, n, bw, bx, by, bz int32
	var o, bA, bB, p, K, L, N, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var O, bL, bM, bN, bO, P, q, bP, bQ, bR, bS, bT, bU, bV, bW, Q int32
	var R, S, z, r, bX, bY, bZ, h, s, T, b0, U, b1, A, V, W int32
	var b2, b3, X, Y, b4, Z, b5, B, aa, ab, b6, ac, ad, b7, ae, b8 int32
	var C, af, ag, b9, ah, ca, cb, cc, cd, ce, cf int32
	var d, cg, ch, ai, ci, cj, ck, aj, cl, ak, i, al, am, an, ao, cm int64
	var cn, co, cp, cq, cr, cs, ct, ap, aq, cu, cv, cw, cx, cy, cz, ar int64
	var j, as, at, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, au, av, k int64
	var aw, ax, ay, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, D, cU, cV int64
	var cW, cX, cY, cZ, c0, az, c1, c2, aA, c3, c4, aB, aC, aD, aE, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, aF, aG, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aH, dv, dw, aI, aJ int64
	var aK, aL, aM, t, aN, dx, dy, aO, aP, aQ, aR, aS, u, aT, dz, dA int64
	var aU, aV, aW, aX, aY, v, aZ, a0, a1, a2, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, a3, a4, dK, dL, a5, a6, dM, dN, a7, a8, a9 int64
	var dO, dP, dQ, dR, ba, bb, dS, bc, bd, be, dT, bf, bg, e, f, g float64
	bh = m.G0
	b = bh - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1344)) < 131073 {
		goto j
	}
	Fn946(m, b+1344)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	Fn2673(m, b+1312, b+952, 105536, 1366064)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ai
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ci
	if base.I32_wrap_i64(ai) != 7 {
		goto k
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(dO) != 0 {
		goto k
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ck
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	E = bl + l1
	dP = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dP
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cl
	l = b + 1168
	w = b + 808
	bm = m.G0
	c = bm - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if F == 6 {
		goto x
	}
	if F != 33 {
		goto y
	}
	bn = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	dQ = *(*float64)(unsafe.Add(a, uint32(w)))
	x = G + base.I32_trunc_sat_f64_u(dQ)
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if bo == bn {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bp != 0 {
		goto A
	}
z:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
c:
	am = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	Fn1169(m, l, c)
	a = m.M
l:
	m.G0 = c + 48
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(ao+-1) {
		goto B
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto m
	}
n:
	Fn2562(m, 42, 68208)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	m.G0 = b + 3392
	return
o:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb != 32 {
		goto C
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	Fn1462(m, b+1152, b+40, b+24, b+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
p:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dH
	goto o
e:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	R = 72
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[4]))))
	z = Q * 12
	r = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	if uint32(bX) <= uint32(r) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5]))) = r + S
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(r)>>4)))) = uint8(R)
	h = r
E:
	s = P + h
	aH = 3
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dw
	T = b + 216
	e = *(*float64)(unsafe.Add(a, uint32(T)))
	aI = *(*int64)(unsafe.Add(a, uint32(T)+8))
	aJ = aI + -1
	if uint64(aH) < uint64(aJ) {
		goto f
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	aK = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aK) {
		goto G
	}
	aL = aK
H:
	t = aL
q:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	X = b3 + h
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	if t == 0 {
		goto I
	}
	aN = t
J:
	*(*int64)(unsafe.Add(a, uint32(X+b2)+16)) = aN
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dy
	Y = b + 200
	f = *(*float64)(unsafe.Add(a, uint32(Y)))
	aO = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	aP = aO + -1
	if 3 < uint64(aP) {
		goto g
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto K
	}
	aQ = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aQ) {
		goto L
	}
	aR = aQ
M:
	u = aR
r:
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = b6 + h
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	if u == 0 {
		goto N
	}
	aT = u
O:
	*(*int64)(unsafe.Add(a, uint32(ac+8)+16)) = aT
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dA
	ad = b + 184
	g = *(*float64)(unsafe.Add(a, uint32(ad)))
	aU = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto h
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	aW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aW) {
		goto Q
	}
	aX = aW
R:
	v = aX
s:
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = b9 + h
	*(*int32)(unsafe.Add(a, uint32(ah))) = 3
	if v == 0 {
		goto S
	}
	aZ = v
T:
	*(*int64)(unsafe.Add(a, uint32(ah+16)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = base.F64_convert_i32_u(h)
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a1
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	dD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	Fn1265(m, b+1152, b+168, b+152, b+136)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dF
	goto p
U:
	Fn2562(m, 42, 67664)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cT
	Fn1732(m, b+1152, b+552, b+536)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = D
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cU
	if 1 < uint64(D+-1) {
		goto V
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto i
	}
	goto b
k:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cJ
	Fn1726(m, b+1216, b+936, b+920)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if bK == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 0
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = *(*float64)(unsafe.Add(a, uint32(w)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(dR))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bt)>>4) & 1)
	goto l
y:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto l
A:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(G+bq)))
	if i == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = al
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2543(m, c+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
m:
	H = b + 1280
	bv = 4
	I = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[4]))))
	y = I * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(bw) <= uint32(n) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = n + J
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	by = 7
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(n)>>4)))) = uint8(by)
	o = n
Y:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(o)
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	p = bB + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	K = o + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto Z
	}
	N = L
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N
	co = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cp
	Fn2673(m, b+1264, b+776, 328, 1366136)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ct
	Fn1275(m, b+1152, b+760, b+744)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = -2251799813685248
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aq
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	Fn1764(m, b+1248, b+728, b+712, b+696, 0, b+1144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if bF == 0 {
		goto U
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cz
	Fn1576(m, b+1232, b+680, 105536, b+664, 1366208, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ar
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = j
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = j
	at = 4678165789977608192
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	Fn1411(m, b+1216, b+648, b+632, b+616)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cC
	Fn1733(m, b+1152, b+600, b+584, b+568)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
B:
	if ao == 0 {
		goto n
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cn
	bu = Fn2548(m, b+792)
	a = m.M
	if bu == 0 {
		goto n
	}
	goto m
X:
	bz = Fn2564(m, J, 7)
	a = m.M
	o = bz
	goto Y
Z:
	N = K
	goto aa
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	O = base.I32_trunc_sat_f64_u(dS)
	if O != 0 {
		goto ab
	}
	bc = float64(1)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bc
	if O != 0 {
		goto d
	}
	au = 4678165789977608192
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = au
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = av
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
	Fn1411(m, b+1152, b+904, b+888, b+872)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ay
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
	Fn1733(m, b+1152, b+856, b+840, b+824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cP
	goto d
ab:
	bc = float64(0)
	goto ac
i:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	q = P + l1
	bP = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = 4607182418800017408
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c0
	Fn1753(m, b+1152, b+504, b+488)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	az = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	dT = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dT
	if az != 6 {
		goto ad
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c2
	Fn1552(m, b+1032, b+360)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	if 1 < uint64(aA+-1) {
		goto ae
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1032))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto t
	}
	goto e
V:
	if D == 0 {
		goto i
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cW
	bO = Fn2548(m, b+520)
	a = m.M
	if bO != 0 {
		goto b
	}
	goto i
ad:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = di
	Fn2673(m, b+1184, b+472, 69440, 1481696)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aG
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ds
	Fn2501(m, b+1152, b+456, b+440, b+424, b+408, b+392, b+376)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = du
	goto o
t:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	Fn2673(m, b+1200, b+328, 69440, 1366496)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	Fn2501(m, b+1152, b+312, b+296, b+280, b+264, b+248, b+232)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dg
	goto p
ae:
	if aA == 0 {
		goto e
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c4
	bR = Fn2548(m, b+344)
	a = m.M
	if bR == 0 {
		goto e
	}
	goto t
D:
	bZ = Fn2564(m, S, R)
	a = m.M
	h = bZ
	goto E
f:
	t = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
af:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ag:
	t = base.I64_extend_i32_u(W) | -2212217395085312
	goto q
G:
	aL = 9221120237041090560
	goto H
u:
	b0 = 0
	U = Fn2542(m, b0, 4)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	A = U + b1
	aM = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(e, float64(0))
	if uint64(aM) < 4294967296 {
		goto ah
	}
	V = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	W = U
	goto ag
ah:
	V = 1
	goto ai
I:
	aN = -2243003720663040
	goto J
g:
	u = aO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
K:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ak:
	u = base.I64_extend_i32_u(ab) | -2212217395085312
	goto r
L:
	aR = 9221120237041090560
	goto M
v:
	b4 = 0
	Z = Fn2542(m, b4, 4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Z + b5
	aS = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(aS) < 4294967296 {
		goto al
	}
	aa = 2
am:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	ab = Z
	goto ak
al:
	aa = 1
	goto am
N:
	aT = -2243003720663040
	goto O
h:
	v = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
P:
	if base.F64_ge(g, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
an:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	ag = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ao:
	v = base.I64_extend_i32_u(ag) | -2212217395085312
	goto s
Q:
	aX = 9221120237041090560
	goto R
w:
	b7 = 0
	ae = Fn2542(m, b7, 4)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	C = ae + b8
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(g, float64(0))
	if uint64(aY) < 4294967296 {
		goto ap
	}
	af = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = af
	ag = ae
	goto ao
ap:
	af = 1
	goto aq
S:
	aZ = -2243003720663040
	goto T
C:
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	Fn2673(m, b+1152, b+120, 31320, 1481768)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn1735(m, b+1152, b+104, b+88, b+72, b+56)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, aC, aD, G, H, I, u, v, J, q int32
	var r, aE, aF, aG, aH, aI, K, h, aJ, aK, aL, L, aM, aN, aO, aP int32
	var aQ, N, aR, O, P, aS, aT, aU, aV, aW, aX, w, aY, aZ, s, a0 int32
	var a1, a2, a3, Q, a4, a5, a6, a7, a8, R, a9, S, T, ba, bb, bc int32
	var U, V, W, bd, be, bf, bg, X, bh, bi, bj, bk, bl, bm, Y, bn int32
	var bo int32
	var c, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var Z, aa, bE, bF, bG, bH, x, bI, bJ, bK, bL, i, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, ab, y, bZ, ac, b0, b1, ad int64
	var t, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ae, af, o, cc, cd int64
	var j, ce, cf, cg, z, A, ag, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var d, cq, cr, cs, ct, ah, ai, cu, cv, aj, cw, cx, cy, ak, cz, cA int64
	var cB, e, cC, cD, cE, cF, cG, cH, al, f, cI, cJ, cK, cL, am, cM int64
	var cN, an, ao int64
	var k, ap, B, aq, cO, g, cP, C, cQ, cR, D, ar, cS, p, l, as float64
	var E, at, n, au, F, av float64
	_, _ = aE, a0
	aw = m.G0
	b = aw - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+960)) < 131073 {
		goto g
	}
	Fn946(m, b+960)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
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
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bq
	Fn2673(m, b+928, b+672, 87672, 1249352)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bs
	aA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aA != 9 {
		goto p
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	Fn1082(m, b+3008, b+640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bw
q:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if bB == 1 {
		G = b + 928
		goto r
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	Fn1125(m, b+3008, b+624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = b + 3008
r:
	k = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
t:
	if I&16 == 0 {
		goto u
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = base.I32_trunc_sat_f64_u(cO)
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+952)))
	if Z != 7 {
		goto v
	}
	if u == 0 {
		goto h
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	J = v + l2
	q = v + u
	r = base.I32_wrap_i64(Z)
	aE = base.B2i32(r != 72)
	g = float64(0)
w:
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aa
	if r != 72 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	x = 1
	C = base.F64_convert_i32_u(aF)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = x
	if x != 1 {
		goto z
	}
	if base.F64_lt(g, C) != 0 {
		goto i
	}
h:
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	Fn542(m, b+3008, b+416)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
u:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	Fn2673(m, b+3008, b+400, 87720, 1249496)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = af
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l5))) = af
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aX + 622
	o = 0
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aY != 7 {
		goto B
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cS) == 0 {
		goto C
	}
B:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	Fn2673(m, b+3008, b+384, 87664, 1249568)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ce
	p = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if j != 1 {
		goto D
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(22)) != 0 {
		goto j
	}
k:
	if o != 6 {
		bk = 0
		bl = Fn2542(m, bk, 6)
		a = m.M
		bm = *(*int32)(unsafe.Add(a, _consts[2]))
		Y = bl + bm
		*(*int32)(unsafe.Add(a, uint32(Y)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(Y))) = w
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	Fn545(m, b+3008, b+368, l2, b+352, b+336, b+320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
l:
	am = 6
E:
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn2673(m, b+3008, b, 87688, 1249928)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		an = *(*int64)(unsafe.Add(a, uint32(b)+3016))
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+3008))
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = ao
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = an
		*(*int64)(unsafe.Add(a, uint32(l5))) = ao
		o = am
		goto A
	}
a:
	return
p:
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	Fn2673(m, b+3008, b+656, 32888, 1249424)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	goto q
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		H = 0
		goto F
	}
	ap = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ap)), k)
	if base.F64_lt(B, float64(0)) != 0 {
		goto G
	}
	aq = B
H:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
F:
	I = H
	goto t
G:
	aq = base.F64_add(B, ap)
	goto H
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	Fn1736(m, b+3008, b+608)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cP = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	x = bH
	C = cP
	goto y
i:
	if r != 72 {
		goto I
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto m
	}
	h = base.I32_trunc_sat_f64_u(g)
J:
	if 2147483646 < uint32(h) {
		goto n
	}
	if base.F64_ne(g, base.F64_convert_i32_u(h)) != 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aJ) <= uint32(h) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aK) <= uint32(h) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(v+aL+h<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bZ
	if base.I32_wrap_i64(y) != 0 {
		ad = y
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(u)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	Fn1554(m, b+864, b+464, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	ad = b1
L:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	t = ad
	D = cR
M:
	*(*uint8)(unsafe.Add(a, uint32(J)+3952)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(J)+3944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = D
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto e
	}
	aQ = 0
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	if N == aQ {
		goto e
	}
	if uint32(l2) < uint32(N) {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	O = int32(uint32(l2) >> 5)
	P = aR + O&134217472 + O&224
	b2 = *(*int64)(unsafe.Add(a, uint32(P)))
	b3 = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if b2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l2)>>4)))%64))&(b3^-1) == 0 {
		goto e
	}
N:
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(l2)>>9)))) = uint8(aT)
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	Fn81(m, b+3008, l2, b+448, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ar = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ar
	g = ar
	goto w
z:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	aH = Fn2667(m, b+592, b+576)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != -1 {
		goto h
	}
	goto i
c:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ab
	goto d
f:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	t = bY
	D = cQ
	goto M
I:
	if r&-129 != 67 {
		goto O
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	Fn1070(m, b+3008, b+528, b+512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
m:
	if base.F64_gt(g, float64(0)) != 0 {
		goto P
	}
	K = 0
Q:
	h = K
	goto J
P:
	K = -1
	goto Q
n:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	Fn1729(m, b+3008, b+496, b+480)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
K:
	if i&4398046511104 != 0 {
		L = b + 3008
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
O:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	Fn1729(m, b+3008, b+560, b+544)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
R:
	Fn2562(m, 42, 67664)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto S
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
T:
	m.G0 = b + 3024
	return
o:
	if T&2 == 0 {
		am = o
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ba == 0 {
		goto R
	}
	ah = 4680957999756345344
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	cu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn1266(m, b+3008, b+256, b+240, 1683317157)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cw
	if aj == 1 {
		U = b + 864
		goto U
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	Fn1125(m, b+752, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	U = b + 752
U:
	n = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
W:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(W & -3)
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	cz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	Fn1576(m, b+3008, b+208, 90536, b+192, 1249856, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if o != 6 {
		be = 0
		bf = Fn2542(m, be, 6)
		a = m.M
		bg = *(*int32)(unsafe.Add(a, _consts[2]))
		X = bf + bg
		*(*int32)(unsafe.Add(a, uint32(X)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(X))) = w
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	cC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	Fn545(m, b+3008, b+176, l2, b+160, b+144, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto l
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		S = 0
		goto Y
	}
	as = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), as)), l)
	if base.F64_lt(E, float64(0)) != 0 {
		goto Z
	}
	at = E
aa:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
Y:
	T = S
	goto o
b:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	Fn2673(m, b+896, b+112, 4488, 1249640)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	Fn539(m, b+3008, l2, float64(8), b+96, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if o != 6 {
		a6 = 0
		a7 = Fn2542(m, a6, 6)
		a = m.M
		a8 = *(*int32)(unsafe.Add(a, _consts[2]))
		R = a7 + a8
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(R))) = w
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	cq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	Fn545(m, b+3008, b+64, l2, b+48, b+32, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto l
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	Fn2673(m, b+3008, b+304, 87736, 1249712)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Fn2673(m, b+3008, b+288, 90536, 1249784)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	if ag == 1 {
		Q = b + 896
		goto ab
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	Fn1125(m, b+3008, b+272)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Q = b + 3008
ab:
	l = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
	goto o
D:
	s = base.I32_trunc_sat_f64_u(p)
	a0 = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto ac
	}
	if s == 0 {
		goto b
	}
ac:
	if base.I32_wrap_i64(j) != 1 {
		goto ad
	}
	if s == 11 {
		goto b
	}
ad:
	if base.I32_wrap_i64(j) != 1 {
		goto ae
	}
	if s == 15 {
		goto b
	}
ae:
	if base.I32_wrap_i64(j) != 1 {
		goto k
	}
	if s != 22 {
		goto k
	}
	goto j
Z:
	at = base.F64_add(E, as)
	goto aa
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		V = 0
		goto af
	}
	au = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), au)), n)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ag
	}
	av = F
ah:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
af:
	W = V
	goto W
ag:
	av = base.F64_add(F, au)
	goto ah
S:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto T
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bn, b, U, V, bo, bp, bq, br, bs, bt, W, z, bu, bv, bw, X int32
	var Y, bx, by, Z, A, B, k, aa, bz, bA, ab, bB, ac, bC, ad, ae int32
	var af, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ag int32
	var bR, ah, ai, C, n, bS, bT, bU, bV, o, bW, bX, p, aj, ak, al int32
	var q, d, bY, bZ, b0, am, b1, b2, g, b3, l, D, an, E, b4, b5 int32
	var b6, F, G, H, b7, b8, ao, ap, b9, ca, h, cb, cc, cd, ce, cf int32
	var aq, ar, as, I, r, cg, ch, ci, i, s, at, cj, au, ck, J, av int32
	var aw, cl, cm, ax, ay, cn, az, co, K, aA, aB, cp, aC, cq, cr, cs int32
	var aD, aE, L, t, ct, cu, cv, cw, j, aF, cx, u, cy, aG, cz, N int32
	var O, P, cA, aH, aI, Q, aJ, aK, cB, R, cC int32
	var c, v, cD, cE, cF, cG, cH, cI, aL, aM, w, cJ, cK, cL, cM, cN int64
	var cO, aN, aO, aP, aQ, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, S, db, dc, aR, aS int64
	var dd, aT, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, aU, dp, dq int64
	var aV, dr, ds, dt, du, aW, aX, aY, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, aZ, a0, a1, a2, dE, dF, dG, dH, dI, dJ, dK, dL, dM, a3, a4 int64
	var a5, a6, a7, x, a8, dN, dO, a9, ba, bb, bc, bd, y, be, bf, bg int64
	var bh, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bi, bj, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, T, bk, ec, ed, ee, ef, bl, bm, eg, eh, ei, ej, e, f, ek float64
	_, _, _, _, _ = bw, by, bz, bE, bH
	bn = m.G0
	b = bn - 3248
	m.G0 = b
	U = -1
	V = 0
s:
	if U == 1 {
		af = V
		goto e
	}
	if 33030144 <= uint32(b+1184) {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+1184)) < 131073 {
		goto f
	}
	Fn946(m, b+1184)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
f:
	c = 0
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
	Fn692(m, b+1168, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if br != 0 {
		goto t
	}
	eb = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(eb) == 0 {
		goto u
	}
t:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = v
	cD = *(*int64)(unsafe.Add(a, uint32(l6)))
	cE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = v
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	Fn1728(m, b+1152, b+712, b+696, b+680)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	W = bt + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2800)))
	T = *(*float64)(unsafe.Add(a, uint32(W)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto v
	}
	bk = float64(0)
	if base.F64_gt(T, bk)|base.F64_lt(T, bk) == 1 {
		goto g
	}
b:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cW
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if bL != 0 {
		goto w
	}
	Fn2562(m, 42, 67664)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 3248
	return
x:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto i
a:
	cA = int32(m.ExcTag)
	d8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cA == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
u:
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cU
	goto b
e:
	if af != 0 {
		goto A
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = w
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l6)))
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	Fn1728(m, b+928, b+600, b+584, b+568)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bF + -1
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aO
	Fn690(m, b+896, l1, b+552)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
g:
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	Fn690(m, b+960, l1, b+648)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 0
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = X + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = Y
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	if X < bx {
		ac = Y
		goto j
	}
	by = 0
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	if Z <= A {
		aa = A
		goto B
	}
	B = A
C:
	if B != 0 {
		goto D
	}
	k = 8
E:
	if k < Z {
		B = k
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = k
	aa = k
B:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = Fn942(m, bA, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = ab
	if ab != 0 {
		goto F
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if z&255 == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cI
	bu = Fn2548(m, b+664)
	a = m.M
	if bu == 0 {
		goto b
	}
	goto g
j:
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = bC + ac*164 + -164
	ae = b + 732
	if ae == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = 0
	goto e
F:
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	ac = bB
	goto j
D:
	k = B << 1
	goto E
G:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bI + -1
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	cP = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	Fn690(m, b+896, l1, b+632)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	Fn2560(m, b+616)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto h
w:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c0
	Fn1576(m, b+1104, b+536, 88664, b+520, 1135736, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if bO != 0 {
		goto H
	}
	Fn2562(m, 42, 67664)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto h
H:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c4
	Fn1576(m, b+1088, b+504, 87816, b+488, 1135808, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c8
	ag = b + 880
	bR = 5
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[4]))))
	C = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	if uint32(bS) <= uint32(n) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))) = n + ai
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(n)>>4)))) = uint8(bU)
	o = n
J:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(o)
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	p = bX + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aj = o + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto K
	}
	al = ak
L:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = da
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	d = q + base.I32_trunc_sat_f64_u(ec)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
	bY = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	bZ = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(bZ)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ed
	db = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(db)
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ee
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dc)
	b0 = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(b0)
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	if am != 0 {
		goto M
	}
	b1 = 0
	b2 = m.G0
	g = b2 - 32
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	D = Fn2633(m, l, l)
	a = m.M
	an = l << 3
	if an == b1 {
		goto N
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	b4 = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+b4, E+89112, an)
N:
	if l < 1 {
		goto O
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	F = 89112
	G = b5
	H = b6
P:
	aR = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aR&-8796093022208 != -1618481116086272 {
		ao = H
		goto Q
	}
	b7 = Fn2642(m, base.I32_wrap_i64(aR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(b7)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aS
	dd = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dd
	Fn2639(m, D, G, g)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = b8
Q:
	ap = G + 1
	if l != ap {
		F = F + 8
		G = ap
		H = ao
		goto P
	}
O:
	m.G0 = g + 32
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(D)
	de = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	Fn1500(m, b+848, b+472, 1058912, b+456)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
R:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l4))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dm
	Fn1576(m, b+1136, b+440, 88696, b+424, 1135880, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = do
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	h = q + l1
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3232)))
	ef = *(*float64)(unsafe.Add(a, uint32(h)+3224))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aU
	if aU != 6 {
		goto S
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	Fn1552(m, b+832, b+312)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aV+-1) {
		goto T
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto k
	}
l:
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dK
	ej = *(*float64)(unsafe.Add(a, uint32(h)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ej
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ar = 72
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[4]))))
	I = aq * 12
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	if uint32(cg) <= uint32(r) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5]))) = r + as
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(r)>>4)))) = uint8(ar)
	i = r
V:
	s = q + i
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dM
	at = b + 184
	e = *(*float64)(unsafe.Add(a, uint32(at)))
	a3 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto c
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto W
	}
	a5 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a5) {
		goto X
	}
	a6 = a5
Y:
	x = a6
m:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = cm + i
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	if x == 0 {
		goto Z
	}
	a8 = x
aa:
	*(*int64)(unsafe.Add(a, uint32(ax+cl)+16)) = a8
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dO
	ay = b + 168
	f = *(*float64)(unsafe.Add(a, uint32(ay)))
	a9 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	ba = a9 + -1
	if 3 < uint64(ba) {
		goto d
	}
	switch base.I32_wrap_i64(ba) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ab
	}
	bb = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bb) {
		goto ac
	}
	bc = bb
ad:
	y = bc
n:
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = cp + i
	*(*int32)(unsafe.Add(a, uint32(aC))) = 2
	if y == 0 {
		goto ae
	}
	be = y
af:
	*(*int64)(unsafe.Add(a, uint32(aC+8)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bg
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(i)
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	dR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn1265(m, b+1056, b+152, b+136, b+120)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
ag:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dT
ah:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	Fn1576(m, l4, b+104, 89032, b+88, 1063448, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = 2
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[4]))))
	L = aD * 12
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	ct = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	if uint32(ct) <= uint32(t) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5]))) = t + aE
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	cv = 72
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(t)>>4)))) = uint8(cv)
	j = t
aj:
	aF = 0
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	u = cx + j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	Fn2673(m, b+736, b+72, 87816, 1262240)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	aG = 0
	Fn2639(m, j, aG, b+56)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	Fn2639(m, j, 1, b+40)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(j)
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cz == aG {
		goto x
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5
	N = b + 24
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 6 {
		goto o
	}
	if O&2147483519 == 67 {
		goto o
	}
	ek = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ek) != 0) != 0 {
		P = N
		goto ak
	}
o:
	P = b + 8
ak:
	d6 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto i
I:
	bV = Fn2564(m, ai, 7)
	a = m.M
	o = bV
	goto J
K:
	al = aj
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(am)
	goto R
S:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dD
	Fn2673(m, b+768, b+408, 69440, 1476584)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	eh = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eh
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	ei = *(*float64)(unsafe.Add(a, uint32(h)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dJ
	Fn2500(m, b+1072, b+392, b+376, b+360, b+344, b+328)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ah
k:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = du
	Fn2673(m, b+1040, b+280, 69440, 1262168)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	eg = *(*float64)(unsafe.Add(a, uint32(h)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dB
	Fn2500(m, b+1056, b+264, b+248, b+232, b+216, b+200)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ag
T:
	if aV == 0 {
		goto l
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ds
	cb = Fn2548(m, b+296)
	a = m.M
	if cb == 0 {
		goto l
	}
	goto k
U:
	ci = Fn2564(m, as, ar)
	a = m.M
	i = ci
	goto V
c:
	x = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
W:
	if base.F64_ge(e, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
al:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
am:
	x = base.I64_extend_i32_u(aw) | -2212217395085312
	goto m
X:
	a6 = 9221120237041090560
	goto Y
p:
	cj = 0
	au = Fn2542(m, cj, 4)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, _consts[2]))
	J = au + ck
	a7 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(e, float64(0))
	if uint64(a7) < 4294967296 {
		goto an
	}
	av = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = av
	aw = au
	goto am
an:
	av = 1
	goto ao
Z:
	a8 = -2243003720663040
	goto aa
d:
	y = a9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
ab:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
ap:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aq:
	y = base.I64_extend_i32_u(aB) | -2212217395085312
	goto n
ac:
	bc = 9221120237041090560
	goto ad
q:
	cn = 0
	az = Fn2542(m, cn, 4)
	a = m.M
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	K = az + co
	bd = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(f, float64(0))
	if uint64(bd) < 4294967296 {
		goto ar
	}
	aA = 2
as:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aA
	aB = az
	goto aq
ar:
	aA = 1
	goto as
ae:
	be = -2243003720663040
	goto af
ai:
	cw = Fn2564(m, aE, 72)
	a = m.M
	j = cw
	goto aj
y:
	aH = int32(d8)
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = b + 732
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aK == 0 {
		goto r
	}
	if aJ == 0 {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cB == aJ {
		goto at
	}
	R = 0
au:
	if R != 0 {
		goto av
	}
	Fn21(m, Q, aI)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	U = R
	V = aI
	goto s
r:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	R = aK
	goto au
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aU, b, aV, aW, aX, aY, aZ, e, v, G, a0, a1, a2, H, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, l, w int32
	var bj, c, I, bk, J, x, bl, bm, bn, bo, bp, bq, br, K, bs, L int32
	var N, y, o, bt, bu, bv, bw, p, bx, by, q, O, P, Q, bz, bA int32
	var bB, R, bC, z, S, T, bD, bE, A, B, C, bF, bG, U, V, W int32
	var D, r, bH, bI, bJ, n, s, X, bK, Y, bL, E, Z, aa, bM, bN int32
	var ab, bO, bP, bQ int32
	var d, bR, bS, ac, bT, bU, ad, bV, bW, bX, ae, af, bY, bZ, b0, b1 int64
	var ag, ah, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, ai, aj, k, t, ak, al, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, am, cN, an, j, ao, ap, aq, ar, cO int64
	var cP, cQ, cR, cS, cT, as, at, cU, cV, au, av, aw, ax, ay, F, az int64
	var aA, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aB, aC, aD int64
	var aE, aF, aG, aH, u, aI, i, aJ, aK, aL, c8, f, c9, da, db, dc int64
	var aM, aN, dd, de, df, dg, aO, aP, aQ, dh, aR, di, dj, dk, dl, dm float64
	var dn, do, dp, dq, dr, ds, dt, aS, aT, g, du, h float64
	aU = m.G0
	b = aU - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+1216)) < 131073 {
		goto f
	}
	Fn946(m, b+1216)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	Fn738(m, b+3264, b+776)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(ac+-1) {
		goto s
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto g
	}
h:
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	U = 72
	V = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[4]))))
	D = V * 12
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	if uint32(bH) <= uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5]))) = r + W
	bI = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(r)>>4)))) = uint8(U)
	n = r
u:
	s = bG + n
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aB = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	X = b + 152
	h = *(*float64)(unsafe.Add(a, uint32(X)))
	aD = *(*int64)(unsafe.Add(a, uint32(X)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto d
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	aF = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aF) {
		goto w
	}
	aG = aF
x:
	u = aG
i:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = bN + n
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if u == 0 {
		goto y
	}
	aI = u
z:
	*(*int64)(unsafe.Add(a, uint32(ab+bM)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	aJ = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(n)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	Fn840(m, b+1200, b+136, b+120, b+104, b+88)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	Fn1108(m, b+960, b+72, b+56, b+40, b+24)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	Fn2560(m, b+8)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	e = aZ + l1
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bV
	dd = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dd
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bW
	de = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = de
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bX
	df = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = df
	dg = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = base.I32_trunc_sat_f64_u(dg)
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ae == 7 {
		goto A
	}
	G = base.B2i32(v != 0)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u((base.B2i32(ae != 0) | G) & 1)
C:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(af+-1) {
		goto D
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto j
	}
b:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	al = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	dp = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dp
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cn
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cB
	Fn775(m, l5, l1, b+584, b+568, b+552, b+536, b+520, b+504, b+488, b+472, b+456, b+440, b+424, b+408)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cC
	dq = *(*float64)(unsafe.Add(a, uint32(e)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dq
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	Fn2673(m, b+1088, b+392, 69896, 1314584)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	Fn1731(m, b+896, b+376, b+360, b+344)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	Fn302(m, b+896, l1, b+328)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dr
	am = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	l = b + 800
	w = b + 312
	bj = m.G0
	c = bj - 48
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if I == 6 {
		goto E
	}
	if I != 33 {
		goto F
	}
	bk = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	ds = *(*float64)(unsafe.Add(a, uint32(w)))
	x = J + base.I32_trunc_sat_f64_u(ds)
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if bl == bk {
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bm != 0 {
		goto H
	}
G:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
c:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	Fn1169(m, l, c)
	a = m.M
k:
	m.G0 = c + 48
	ar = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ar+-1) {
		goto I
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto l
	}
m:
	Fn2562(m, 42, 68208)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if ac == 0 {
		goto h
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bU
	aY = Fn2548(m, b+760)
	a = m.M
	if aY == 0 {
		goto h
	}
	goto g
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	if v != 0 {
		goto J
	}
	aO = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aO
	if v == 0 {
		goto C
	}
	G = 1
	goto B
J:
	aO = float64(1)
	goto K
j:
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	Fn2673(m, b+1104, b+728, 105512, 1309544)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if a2 == 2 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
n:
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b3
	Fn2673(m, b+1072, b+712, 98976, 1309616)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if a4 != 0 {
		goto M
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(di) == 0 {
		goto N
	}
M:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	Fn2673(m, b+896, b+696, 98976, 1309688)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	dj = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dj
N:
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b8
	Fn2673(m, b+896, b+680, 91384, 1309760)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if a7 != 0 {
		goto O
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		goto P
	}
O:
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ca
	Fn2673(m, b+896, b+664, 91384, 1309832)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cb
	dl = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dl
P:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	Fn2673(m, b+896, b+648, 91528, 1309904)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if ba != 0 {
		goto Q
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto R
	}
Q:
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	Fn2673(m, b+896, b+632, 91528, 1309976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cg
	dn = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = dn
R:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	Fn2673(m, b+896, b+616, 99368, 1310048)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bd != 0 {
		goto S
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		goto b
	}
S:
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ck
	Fn2673(m, b+1056, b+600, 99368, 1310120)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cm
	goto b
D:
	if af == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	a0 = Fn2548(m, b+744)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto j
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	H = base.I32_trunc_sat_f64_u(dh)
	if H == 1 {
		goto T
	}
	aR = float64(0)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aR
	if H != 1 {
		goto n
	}
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	goto n
T:
	aR = float64(1)
	goto U
E:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	dt = *(*float64)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(dt))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bq)>>4) & 1)
	goto k
F:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto k
H:
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(J+bn)))
	if j == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		Fn2543(m, c+32, j)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
l:
	K = b + 896
	bs = 2
	L = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[4]))))
	y = L * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(bt) <= uint32(o) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = o + N
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(o)>>4)))) = uint8(bv)
	p = o
W:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(p)
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	q = by + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	O = p + 16
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto X
	}
	Q = P
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	Fn2673(m, b+896, b+280, 328, 1314800)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = at
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	Fn1275(m, b+896, b+264, b+248)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto e
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Z
	}
	aw = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aw) {
		goto aa
	}
	ax = aw
ab:
	F = ax
o:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn1764(m, b+896, b+232, b+216, b+200, 1, b+792)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cZ
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE == 0 {
		goto ac
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	A = b + 184
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto p
	}
	if B&2147483519 == 67 {
		goto p
	}
	du = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(du) != 0) != 0 {
		C = A
		goto ad
	}
p:
	C = b + 168
ad:
	c4 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
ae:
	m.G0 = b + 3280
	return
I:
	if ar == 0 {
		goto m
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	br = Fn2548(m, b+296)
	a = m.M
	if br == 0 {
		goto m
	}
	goto l
V:
	bw = Fn2564(m, N, 7)
	a = m.M
	p = bw
	goto W
X:
	Q = O
	goto Y
e:
	F = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto o
Z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ag:
	F = base.I64_extend_i32_u(T) | -2212217395085312
	goto o
aa:
	ax = 9221120237041090560
	goto ab
q:
	bB = 0
	R = Fn2542(m, bB, 4)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	z = R + bC
	ay = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(g, float64(0))
	if uint64(ay) < 4294967296 {
		goto ah
	}
	S = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	T = R
	goto ag
ah:
	S = 1
	goto ai
ac:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto ae
t:
	bJ = Fn2564(m, W, U)
	a = m.M
	n = bJ
	goto u
d:
	u = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
v:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
aj:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ak:
	u = base.I64_extend_i32_u(aa) | -2212217395085312
	goto i
w:
	aG = 9221120237041090560
	goto x
r:
	bK = 0
	Y = Fn2542(m, bK, 4)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Y + bL
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(aH) < 4294967296 {
		goto al
	}
	Z = 2
am:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	aa = Y
	goto ak
al:
	Z = 1
	goto am
y:
	aI = -2243003720663040
	goto z
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, aS, aT, aU, aV, aW, y, z, aX, A, B, aY, aZ, a0, a1 int32
	var a2, a3, C, g, a4, a5, c, D, r, a6, a7, a8, E, a9, ba, bb int32
	var bc, bd, be, F, bf, G, H, s, j, bg, bh, bi, bj, k, bk, bl int32
	var l, I, J, K, L, h, bm, N, bn, bo, e, bp, i, t, O, u int32
	var bq, br, bs, v, w, x, bt, bu, P, Q, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH int32
	var d, bI, bJ, bK, bL, R, bM, bN, S, T, bO, bP, bQ, bR, U, V int64
	var bS, bT, bU, bV, W, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, X, f, Y, Z, ce, cf, cg, ch, ci int64
	var aa, n, cj, ck, cl, cm, cn, o, co, cp, cq, cr, cs, ct, ab, cu int64
	var cv, ac, ad, cw, cx, ae, af, ag, cy, cz, cA, cB, cC, cD, ah, ai int64
	var cE, aj, cF, cG, cH, cI, cJ, ak, al, cK, cL, am, cM, cN, cO, cP int64
	var cQ, cR, an, ao, cS, cT, ap, aq, p, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, ar, as, c4, c5, at, au, q, c6, c7, av, aw, c8, c9 int64
	var da, db, ax, ay, dc, dd, az, aA, de, df, dg, dh, aB, aC, di, dj int64
	var aD, aE, dk, dl, dm, dn int64
	var aF, aG, aH, aI, aJ, aK, do, dp, aL, aM, aN, aO, dq, dr, ds, aP float64
	var aQ float64
	_, _ = a1, a2
	aR = m.G0
	b = aR - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1200)) < 131073 {
		goto i
	}
	Fn946(m, b+1200)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU == 5 {
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	Fn960(m, b+3248, b+832, b+816)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(R+-1) {
		goto n
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto f
	}
j:
	a1 = 0
	b2 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b2
	a2 = 8
	b3 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	Fn1248(m, b+1152, b+784, b+768)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cb
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 33 {
		goto o
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	g = b + 1072
	a4 = 0
	a5 = m.G0
	c = a5 - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	do = *(*float64)(unsafe.Add(a, uint32(b+752)))
	r = D + base.I32_trunc_sat_f64_u(do)
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a6 == a4 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a7 != 0 {
		goto q
	}
p:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
e:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	ce = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ce
	E = base.I32_wrap_i64(Z)
	if E == 33 {
		goto r
	}
	if E != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
k:
	m.G0 = c + 48
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ci
	a9 = Fn2654(m, b+736, 64360, 8)
	a = m.M
	aM = base.F64_convert_i32_s(a9)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aM
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cn
	Fn1735(m, b+1104, b+720, b+704, b+688, b+672)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	co = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	Fn1735(m, b+1168, b+656, b+640, b+624, b+608)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(ab+-1) {
		goto u
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto g
	}
v:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	Fn1729(m, b+1184, b+576, b+560)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	Fn1729(m, b+3248, b+544, b+528)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	F = b + 992
	bf = 2
	G = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[4]))))
	s = G * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(bg) <= uint32(j) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = j + H
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(j)>>4)))) = uint8(bi)
	k = j
x:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(k)
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	l = bl + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bf)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	I = k + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto y
	}
	K = J
z:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	cA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cB
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	h = L + base.I32_trunc_sat_f64_u(dq)
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dr
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cC)
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ds
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cD)
	bm = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bm)
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	if N != 0 {
		goto A
	}
	bn = 0
	bo = m.G0
	e = bo - 32
	m.G0 = e
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	t = Fn2633(m, i, i)
	a = m.M
	O = i << 3
	if O == bn {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(u+t)+4))
	base.MemoryCopy(m, u+bq, u+64464, O)
B:
	if i < 1 {
		goto C
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	v = 64464
	w = br
	x = bs
D:
	ah = *(*int64)(unsafe.Add(a, uint32(x+v)))
	if ah&-8796093022208 != -1618481116086272 {
		P = x
		goto E
	}
	bt = Fn2642(m, base.I32_wrap_i64(ah))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bt)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ai
	cE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cE
	Fn2639(m, t, w, e)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	P = bu
E:
	Q = w + 1
	if i != Q {
		v = v + 8
		w = Q
		x = P
		goto D
	}
C:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(t)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cH
	Fn1500(m, b+992, b+512, 1049832, b+496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
F:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cJ
	ak = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	Fn1729(m, b+960, b+480, b+464)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(am+-1) {
		goto G
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto h
	}
l:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = db
	ax = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	Fn1729(m, b+992, b+208, b+192)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aA
	de = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn1576(m, b+992, b+176, 4392, b+160, 1050048, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dh
	aB = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	di = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	Fn1729(m, b+992, b+144, b+128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aE
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn1576(m, b+992, b+112, 6232, b+96, 1050120, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
H:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
m:
	m.G0 = b + 3264
	return
a:
	return
f:
	aH = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = *(*int64)(unsafe.Add(a, _consts[50]))
	aI = *(*float64)(unsafe.Add(a, _consts[51]))
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if T != 1 {
		goto I
	}
	if S != 1 {
		goto b
	}
	if base.F64_ne(aH, aI) != 0 {
		goto b
	}
c:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = W
J:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	goto m
n:
	if R == 0 {
		goto j
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bN
	aW = Fn2548(m, b+800)
	a = m.M
	if aW == 0 {
		goto j
	}
	goto f
d:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	Fn1268(m, b+1184, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto J
b:
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*int64)(unsafe.Add(a, _consts[52]))
	aK = *(*float64)(unsafe.Add(a, _consts[53]))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V != 1 {
		goto K
	}
	if U != 1 {
		goto d
	}
	if base.F64_ne(aJ, aK) != 0 {
		goto d
	}
	goto c
I:
	y = base.I32_wrap_i64(S)
	z = base.I32_wrap_i64(T)
	if z&-129 != 67 {
		goto L
	}
	if y&-129 == 67 {
		goto M
	}
L:
	if z != y {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aI) {
		goto b
	}
	goto c
M:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	aX = Fn2655(m, b+80, b+64)
	a = m.M
	if aX != 0 {
		goto c
	}
	goto b
K:
	A = base.I32_wrap_i64(U)
	B = base.I32_wrap_i64(V)
	if B&-129 != 67 {
		goto N
	}
	if A&-129 == 67 {
		goto O
	}
N:
	if B != A {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aJ) == base.I32_trunc_sat_f64_u(aK) {
		goto c
	}
	goto d
O:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	aY = 0
	bU = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	aZ = Fn2655(m, b+48, b+32)
	a = m.M
	if aZ == aY {
		goto d
	}
	goto c
o:
	if C == 6 {
		goto P
	}
	aL = float64(0)
Q:
	aM = aL
	goto t
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(D+a8)))
	if f == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = Y
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2543(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto k
r:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cg
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	dp = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dp))
	goto k
P:
	aL = float64(1)
	goto Q
g:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto m
u:
	if ab == 0 {
		goto g
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	bc = Fn2548(m, b+592)
	a = m.M
	if bc != 0 {
		goto v
	}
	goto g
w:
	bj = Fn2564(m, H, 7)
	a = m.M
	k = bj
	goto x
y:
	K = I
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(N)
	goto F
h:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cR
	an = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ao
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	Fn1729(m, b+992, b+432, b+416)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aq
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	Fn1728(m, b+1136, b+400, b+384, b+368)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cZ
	Fn1576(m, b+992, b+352, 63888, b+336, 1049904, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c3
	ar = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c5
	Fn1729(m, b+992, b+320, b+304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = au
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Fn1728(m, b+992, b+288, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aw
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn1576(m, b+992, b+240, 63880, b+224, 1049976, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto H
G:
	if am == 0 {
		goto l
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cN
	bx = Fn2548(m, b+448)
	a = m.M
	if bx == 0 {
		goto l
	}
	goto h
	goto h
}
func Fn989(m *base.Module, l0 int32) {
	a := m.M
	var b6, b, b7, b8, b9, aj, ca, O, g, s, t, ak, al, cb, i, n int32
	var cc, cd, ce, P, cf, am, Q, u, cg, ch, an, ci, cj, ck, cl, ao int32
	var ap, R, v, cm, cn, co, aq, cp, j, o, cq, cr, cs, S, ct, ar int32
	var T, w, cu, cv, as, cw, cx, cy, cz, x, cA, cB, at, cC, cD, au int32
	var cE, p, cF, av, cG, aw, cH, ax, ay, U, y, cI, cJ, cK, cL, z int32
	var cM, cN, A, az, aA, aB, cO, cP, cQ, aC, cR, aD, cS, aE, aF, V int32
	var B, cT, cU, cV, cW, C, cX, cY, aG, cZ, c0, c1, c2, W, aH, aI int32
	var aJ, aK, c3, aL, c4, X, aM, aN, c5, c6, c7, c8, c9, da, aO, db int32
	var aP, aQ, Y, D, dc, dd, de, df, E, dg, dh, F, aR, aS, aT, di int32
	var dj, dk, dl, dm, dn, aU, aV, aW, Z, G, do, dp, dq, dr, q, ds int32
	var aX, H, aY, aZ, a0, a1, dt, du, dv, dw, dx, a2, a3, aa, I, dy int32
	var dz, dA, r, J, a4, dB, a5, dC, ab, a6, a7, dD, dE, a8, dF, dG int32
	var dH, dI, dJ int32
	var c, dK, dL, a9, ac, dM, dN, ba, bb, ad, bc, ae, bd, be, K, bf int64
	var bg, bh, dO, dP, dQ, bi, af, dR, dS, bj, bk, ag, bl, ah, bm, bn int64
	var L, bo, bp, bq, dT, k, dU, dV, h, dW, dX, br, bs, bt, bu, dY int64
	var dZ, d0, d1, bv, bw, d2, d3, d4, d5, d6, d7, d8, d9, bx, by, bz int64
	var bA, bB, bC, bD, ai, ea, eb, bE, bF, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bG int64
	var bH, eO, eP, eQ, eR, eS, eT, eU, eV, bI, bJ, bK, bL, bM, N, bN int64
	var bO, eW, eX, eY, eZ, e0, bP, l, bQ, bR, e1, e2, e3, e4, bS, bT int64
	var e5, e6, e7, e8, e9, fa, bU int64
	var d, fb, e, bV, bW, bX, bY, bZ, b0, b1, b2, f, b3, b4, b5 float64
	_, _, _, _, _, _, _ = b9, cd, ci, cl, cr, cw, cz
	b6 = m.G0
	b = b6 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b7-(b+928)) < 131073 {
		goto g
	}
	Fn946(m, b+928)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
g:
	c = 0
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
	b9 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = aj + 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	ca = *(*int32)(unsafe.Add(a, _consts[63]))
	O = ca + aj<<4
	d = *(*float64)(unsafe.Add(a, uint32(O)+8))
	g = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	switch s + -4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 11:
		goto w
	}
	if s&-2 != 16 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, _consts[64]))
	p = base.I32_trunc_sat_f64_u(d)
	if uint32(cE) <= uint32(p) {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, _consts[65]))
	h = *(*int64)(unsafe.Add(a, uint32(cF+p<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
i:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dX
h:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cG != 0 {
		goto j
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(fb) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d
	if s != 16 {
		goto z
	}
	aw = b + 864
	cH = 2
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[4]))))
	U = ax * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	cI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	if uint32(cI) <= uint32(y) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5]))) = y + ay
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	cK = 7
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(y)>>4)))) = uint8(cK)
	z = y
B:
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_convert_i32_u(z)
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	A = cN + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cH)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	az = z + 16
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto C
	}
	aB = aA
D:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aB
	br = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = br
	bs = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	bu = 4683015186011914240
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	Fn1266(m, b+688, b+112, b+96, 132808088)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	Fn1275(m, b+704, b+80, b+64)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bv = 4683015186011914240
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
	bw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	Fn1761(m, b+896, b+48, b+32, b+16)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
E:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = by
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	c0 = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(p) < uint32(c0) {
		goto F
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[65]))
	W = p<<1 + 64
	aH = 3
	aI = Fn942(m, c2, W<<(uint(aH)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	aK = (W - aJ) << (uint(aH) % 32)
	if aK == c1 {
		goto G
	}
	base.MemoryFill(m, aI+aJ<<3, int32(0), aK)
G:
	*(*int32)(unsafe.Add(a, _consts[64])) = W
F:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto d
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	bB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bB) {
		goto I
	}
	bC = bB
J:
	ai = bC
k:
	c5 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(c5+p<<3))) = ai
j:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
b:
	m.G0 = b + 2976
	return
a:
	return
K:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto b
L:
	Fn989(m, b+896)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	bR = 4678153695349702656
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e2
	Fn1108(m, b+720, b+560, b+544, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e4
	Fn989(m, b+880)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	bT = 4679179539698417664
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e8
	Fn1269(m, b+704, b+496, b+480, b+464, 1390467095)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fa
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	b4 = float64(0)
	if base.F64_ne(d, b4) != 0 {
		goto O
	}
	b5 = b4
P:
	*(*float64)(unsafe.Add(a, uint32(l0))) = b5
	goto b
Q:
	dn = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[4]))))
	Z = aV * 12
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	do = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(do) <= uint32(G) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = G + aW
	dp = *(*int32)(unsafe.Add(a, _consts[7]))
	dq = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(G)>>4)))) = uint8(dq)
	q = G
S:
	ds = 0
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	H = aX + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aY = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(H))) = dn
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	aZ = aU + q
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	b0 = float64(0)
	b1 = base.F64_convert_i32_u(q)
	if base.F64_gt(d, b0) == a0 {
		goto T
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	b2 = b0
U:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = b1
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if dt == 0 {
		goto V
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn2673(m, b+848, b+448, 64144, 1051416)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn989(m, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	Fn1728(m, b+880, b+432, b+416, b+400)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
W:
	b3 = base.F64_add(b2, float64(1))
	if base.F64_lt(b3, d) != 0 {
		b2 = b3
		goto U
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = b1
	goto b
X:
	aO = b + 896
	db = 2
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[4]))))
	Y = aP * 12
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	if uint32(dc) <= uint32(D) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = D + aQ
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	de = 7
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(D)>>4)))) = uint8(de)
	E = D
Z:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(E)
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[2]))
	F = dh + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(db)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	aR = E + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto aa
	}
	aT = aS
ab:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	es = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = et
	bX = float64(0)
	if base.F64_gt(d, bX) == 0 {
		goto ac
	}
	bY = bX
ad:
	Fn989(m, b+736)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ex
	Fn989(m, b+864)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if dk != 1 {
		goto ae
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eD
	Fn1253(m, b+848, b+288, b+272, b+256)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
af:
	bZ = base.F64_add(bY, float64(1))
	if base.F64_lt(bZ, d) != 0 {
		bY = bZ
		goto ad
	}
ac:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	goto b
ag:
	Fn989(m, b+832)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn989(m, b+816)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn2673(m, b+880, b+240, 65080, 1051344)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ef
	Fn989(m, b+800)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	bV = float64(0)
	if base.F64_ne(d, bV) != 0 {
		goto ah
	}
	bW = bV
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	Fn2501(m, l0, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	Fn990(m, b+896, b+128)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto E
c:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto b
u:
	aC = b + 912
	cR = *(*int32)(unsafe.Add(a, _consts[69]))
	aD = g + 4
	if uint32(aD) < 8193 {
		goto aj
	}
	cS = Fn2564(m, aD, 195)
	a = m.M
	C = cS
l:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = cY + C
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	if g == cX {
		goto ak
	}
	base.MemoryCopy(m, aG+4, cR+base.I32_trunc_sat_f64_u(d), g)
ak:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(C)
	goto c
w:
	cD = *(*int32)(unsafe.Add(a, _consts[70]))
	k = *(*int64)(unsafe.Add(a, uint32(cD+base.I32_trunc_sat_f64_u(d)<<3)))
	if 18444492273895866367 < uint64(k) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
m:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dV
	goto c
v:
	t = g << 1
	ak = t + 4
	if uint32(ak) < 8193 {
		goto am
	}
	al = 67
	cb = m.G0
	i = cb - 32
	m.G0 = i
	n = ak
n:
	cc = *(*int32)(unsafe.Add(a, _consts[12]))
	if cc != 0 {
		goto an
	}
	Fn2566(m)
	a = m.M
	goto n
e:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	at = cB + x
	*(*int32)(unsafe.Add(a, uint32(at))) = g
	if t == cA {
		goto ao
	}
	cC = *(*int32)(unsafe.Add(a, _consts[69]))
	base.MemoryCopy(m, at+4, cC+base.I32_trunc_sat_f64_u(d), t)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(x)
	goto c
am:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+11)>>3))+uint32(_consts[71]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[4]))))
	R = ao * 12
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	if uint32(cm) <= uint32(v) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))) = v + ap
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = 67
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(v)>>4)))) = uint8(co)
	x = v
	goto e
aq:
	x = an
	goto e
ar:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	dO = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dO) >> 20)
	ck = *(*int32)(unsafe.Add(a, _consts[74]))
	cl = Fn2536(m, ck, 33561962, i)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))) = u + am
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(u)>>4)))) = uint8(al)
	an = u
	goto o
an:
	cd = 0
	dK = *(*int64)(unsafe.Add(a, _consts[75]))
	dL = *(*int64)(unsafe.Add(a, _consts[76]))
	a9 = dK + dL
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	dM = *(*int64)(unsafe.Add(a, _consts[78]))
	if dM < 51 {
		ae = ac
		goto at
	}
	dN = *(*int64)(unsafe.Add(a, _consts[79]))
	ba = dN << 1
	bb = 134217728
	if ba < bb {
		goto au
	}
	ad = bb
av:
	if ac < ad {
		goto aw
	}
	bc = ac
ax:
	ae = bc
at:
	bd = 134217728
	be = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(be) < uint64(bd) {
		goto ay
	}
	K = 0
az:
	bf = 1048576
	if uint64(bf) < uint64(K) {
		goto aA
	}
	bg = bf
aB:
	if uint64(K) < uint64(ae) {
		goto aC
	}
	bh = ae
aD:
	if a9 < bh {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, a9)
	a = m.M
aE:
	if uint32(n) < 8193 {
		goto aF
	}
	ce = Fn2586(m, n, al)
	a = m.M
	an = ce
	goto o
au:
	ad = ba
	goto av
aw:
	bc = ad
	goto ax
ay:
	K = int64(uint64(bd-be) >> 2)
	goto az
aA:
	bg = K
	goto aB
aC:
	bh = bg
	goto aD
aF:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[71]))))
	cf = Fn2584(m, P)
	a = m.M
	if cf == 0 {
		goto ar
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[4]))))
	Q = P * 12
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	if uint32(cg) <= uint32(u) {
		n = am
		goto n
	}
	goto as
ap:
	aq = 67
	cp = m.G0
	j = cp - 32
	m.G0 = j
	o = ap
p:
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	if cq != 0 {
		goto aG
	}
	Fn2566(m)
	a = m.M
	goto p
aH:
	x = as
	goto e
aI:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cx
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	dT = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dT) >> 20)
	cy = *(*int32)(unsafe.Add(a, _consts[74]))
	cz = Fn2536(m, cy, 33561962, j)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = j + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))) = w + ar
	cv = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(w)>>4)))) = uint8(aq)
	as = w
	goto q
aG:
	cr = 0
	dP = *(*int64)(unsafe.Add(a, _consts[75]))
	dQ = *(*int64)(unsafe.Add(a, _consts[76]))
	bi = dP + dQ
	af = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	dR = *(*int64)(unsafe.Add(a, _consts[78]))
	if dR < 51 {
		ah = af
		goto aK
	}
	dS = *(*int64)(unsafe.Add(a, _consts[79]))
	bj = dS << 1
	bk = 134217728
	if bj < bk {
		goto aL
	}
	ag = bk
aM:
	if af < ag {
		goto aN
	}
	bl = af
aO:
	ah = bl
aK:
	bm = 134217728
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(bn) < uint64(bm) {
		goto aP
	}
	L = 0
aQ:
	bo = 1048576
	if uint64(bo) < uint64(L) {
		goto aR
	}
	bp = bo
aS:
	if uint64(L) < uint64(ah) {
		goto aT
	}
	bq = ah
aU:
	if bi < bq {
		goto aV
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, bi)
	a = m.M
aV:
	if uint32(o) < 8193 {
		goto aW
	}
	cs = Fn2586(m, o, aq)
	a = m.M
	as = cs
	goto q
aL:
	ag = bj
	goto aM
aN:
	bl = ag
	goto aO
aP:
	L = int64(uint64(bm-bn) >> 2)
	goto aQ
aR:
	bp = L
	goto aS
aT:
	bq = bp
	goto aU
aW:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[71]))))
	ct = Fn2584(m, S)
	a = m.M
	if ct == 0 {
		goto aI
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[4]))))
	T = S * 12
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	if uint32(cu) <= uint32(w) {
		o = ar
		goto p
	}
	goto aJ
al:
	if k&4398046511104 != 0 {
		au = b + 704
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
x:
	switch s + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aX
	default:
		goto K
	case 11:
		goto Q
	case 12:
		goto X
	case 13:
		goto ag
	case 14:
		goto c
	case 17:
		goto L
	}
y:
	if h&4398046511104 != 0 {
		av = b + 704
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
A:
	cL = Fn2564(m, ay, 7)
	a = m.M
	z = cL
	goto B
C:
	aB = az
	goto D
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
aj:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+11)>>3))+uint32(_consts[71]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[4]))))
	V = aE * 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	if !(uint32(cT) <= uint32(B)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))) = B + aF
		cU = *(*int32)(unsafe.Add(a, _consts[7]))
		cV = 195
		*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(B)>>4)))) = uint8(cV)
		C = B
		goto l
	}
	cW = Fn2564(m, aF, 195)
	a = m.M
	C = cW
	goto l
d:
	ai = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
aY:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aZ:
	ai = base.I64_extend_i32_u(aN) | -2212217395085312
	goto k
I:
	bC = 9221120237041090560
	goto J
r:
	c3 = 0
	aL = Fn2542(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	X = aL + c4
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(e, float64(0))
	if uint64(bD) < 4294967296 {
		goto a0
	}
	aM = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM
	aN = aL
	goto aZ
a0:
	aM = 1
	goto a1
ah:
	bW = float64(1)
	goto ai
Y:
	df = Fn2564(m, aQ, 7)
	a = m.M
	E = df
	goto Z
aa:
	aT = aR
	goto ab
ae:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eJ
	Fn1253(m, b+704, b+336, b+320, b+304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eL
	goto af
R:
	dr = Fn2564(m, aW, 72)
	a = m.M
	q = dr
	goto S
V:
	Fn989(m, b+864)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a2 = 72
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[4]))))
	aa = a1 * 12
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	if uint32(dy) <= uint32(I) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = I + a3
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(I)>>4)))) = uint8(a2)
	r = I
a3:
	J = aU + r
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	eU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eV
	a4 = b + 384
	f = *(*float64)(unsafe.Add(a, uint32(a4)))
	bI = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	bJ = bI + -1
	if 3 < uint64(bJ) {
		goto f
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto a4
	}
	bK = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bK) {
		goto a5
	}
	bL = bK
a6:
	N = bL
s:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = dE + r
	*(*int32)(unsafe.Add(a, uint32(a8))) = 1
	if N == 0 {
		goto a7
	}
	bN = N
a8:
	*(*int64)(unsafe.Add(a, uint32(a8+dD)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(r)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	eW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eY
	Fn1263(m, b+704, b+368, b+352)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e0
	goto W
a2:
	dA = Fn2564(m, a3, a2)
	a = m.M
	r = dA
	goto a3
f:
	N = bI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
a4:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
a9:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ba:
	N = base.I64_extend_i32_u(a7) | -2212217395085312
	goto s
a5:
	bL = 9221120237041090560
	goto a6
t:
	dB = 0
	a5 = Fn2542(m, dB, 4)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = a5 + dC
	bM = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(f, float64(0))
	if uint64(bM) < 4294967296 {
		goto bb
	}
	a6 = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a6
	a7 = a5
	goto ba
bb:
	a6 = 1
	goto bc
a7:
	bN = -2243003720663040
	goto a8
O:
	b5 = float64(1)
	goto P
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, ad, aW, aX, aY, aZ, F, f, g, ae, af, a0, ag, ah, G int32
	var p, a1, a2, a3, a4, h, ai, aj, H, I, q, r, s, a5, ak, a6 int32
	var al, a7, a8, J, K, am, L, N, an, a9, ao, ba, bb, O, t, ap int32
	var P, bc, bd, aq, ar, e, be, Q, i, j, as, at, bf, au, av, R int32
	var u, bg, bh, bi, bj, k, aw, ax, S, T, v, w, x, bk, ay, bl int32
	var az, bm, bn, U, V, aA, W, X, aB, bo, aC, Y, aD, bp, aE, y int32
	var bq, z, A, aF, n, aG, aH, o, Z, br, aa, ab, bs, aI, ac, aJ int32
	var aK, aL, aM, aN, aO, aP, B, bt, bu, aQ int32
	var bv, bw, bx, by, bz, l, aR, aS, c, bA, bB, C, bC, D, d, aT float64
	var E float64
	var bD, bE, bF, bG, bH, bI, bJ, aU, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS int64
	aV = m.G0
	b = aV - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ad {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto q
	default:
	}
	if ad == 67 {
		goto g
	}
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD&4294967167 != 67 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bJ
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(bw)
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a0 = Fn2564(m, af, 67)
	a = m.M
	h = a0
h:
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	if g == 0 {
		goto i
	}
	ai = g & 3
	if uint32(g) < 4 {
		K = 0
		goto u
	}
	aj = 0
	H = h
	I = F
v:
	q = f + H
	r = 4
	s = f + I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a5)
	ak = 6
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a6)
	al = 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(a8)
	J = aj + r
	if g&-4 != J {
		aj = J
		H = H + al
		I = I + r
		goto v
	}
	if ai == 0 {
		goto i
	}
	K = J
u:
	am = 4
	L = K + F + f + am
	N = h + K<<1 + f + am
	an = ai
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a9)
	ao = an + -1
	if ao != 0 {
		L = L + 1
		N = N + 2
		an = ao
		goto w
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 0 {
		goto x
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l3))) = aU
x:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1460(m, b+64, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = base.I32_trunc_sat_f64_u(bx)
	P = *(*int32)(unsafe.Add(a, uint32(t+ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto y
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = by
z:
	aR = float64(0)
	if base.F64_gt(l, aR)|base.F64_lt(l, aR) != 1 {
		e = O
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto A
	}
	aS = base.F64_trunc(l)
	if base.F64_eq(aS, float64(0)) != 0 {
		e = O
		goto b
	}
	c = aS
A:
	if base.F64_le(c, float64(0)) != 0 {
		e = O
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(P)) != 0 {
		e = P
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_s(c)
b:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be != 195 {
		goto B
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bA)
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	as = j << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	bf = Fn2564(m, at, 67)
	a = m.M
	k = bf
k:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto l
	}
	aw = j & 3
	if uint32(j) < 4 {
		V = 0
		goto D
	}
	ax = 0
	S = k
	T = Q
E:
	v = i + S
	w = 4
	x = i + T
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bk)
	ay = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+ay))) = uint16(bl)
	az = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+ay))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bn)
	U = ax + w
	if j&-4 != U {
		ax = U
		S = S + az
		T = T + w
		goto E
	}
	if aw == 0 {
		goto l
	}
	V = U
D:
	aA = 4
	W = V + Q + i + aA
	X = k + V<<1 + i + aA
	aB = aw
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bo)
	aC = aB + -1
	if aC != 0 {
		W = W + 1
		X = X + 2
		aB = aC
		goto F
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
B:
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bB)
	aD = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aD != -1 {
		ac = aD
		goto G
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	C = float64(0)
	bp = 0
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aE + base.I32_trunc_sat_f64_u(bC)
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aE+(bq-z)+-4)))
	if A < bp {
		d = C
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aF {
		ab = aF
		goto m
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bS)
	if 83 <= n {
		goto H
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto I
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aa = base.I32_trunc_sat_f64_s(D)
J:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
m:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aI = base.I32_trunc_sat_f64_s(d)
K:
	ac = aI
G:
	aT = float64(0)
	if P-e < ac {
		E = aT
		goto e
	}
	aJ = 1
	aK = ac << (uint(aJ) % 32)
	if aJ <= aK {
		goto L
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto f
	}
	Fn2562(m, 42, 5344)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2562(m, 42, 5344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn1106(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[71]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[4]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	if !(uint32(a1) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5]))) = p + ah
		a2 = *(*int32)(unsafe.Add(a, _consts[7]))
		a3 = 67
		*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>4)))) = uint8(a3)
		h = p
		goto h
	}
	a4 = Fn2564(m, ah, 67)
	a = m.M
	h = a4
	goto h
y:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn1113(m, b+64, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bz
	goto z
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	aq = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	ar = aq
P:
	e = ar
	goto b
M:
	aq = -2147483648
	goto N
O:
	ar = 0
	goto P
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[71]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[4]))))
	R = au * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	if !(uint32(bg) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))) = u + av
		bh = *(*int32)(unsafe.Add(a, _consts[7]))
		bi = 67
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(u)>>4)))) = uint8(bi)
		k = u
		goto k
	}
	bj = Fn2564(m, av, 67)
	a = m.M
	k = bj
	goto k
H:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto Q
	}
	aG = 8
R:
	if n == 89 {
		goto S
	}
	aH = aG
T:
	o = aH
	goto d
Q:
	aG = 4
	goto R
S:
	aH = 2
	goto T
n:
	br = Fn2551(m, D)
	a = m.M
	aa = br
	goto J
I:
	if Z*o+z <= A {
		ab = Z
		goto m
	}
	d = C
	goto c
o:
	bs = Fn2551(m, d)
	a = m.M
	aI = bs
	goto K
L:
	aL = e<<1 + ap
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto U
	}
	aN = aM
V:
	aO = 2147483647
	if uint32(Y) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	B = 0
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t+4+B))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	if bt != bu {
		E = aT
		goto e
	}
	aQ = B + 2
	if aQ < aK {
		B = aQ
		goto Y
	}
	E = float64(1)
	goto e
U:
	aN = aL
	goto V
W:
	aP = Y
	goto X
}
func Fn1135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, dZ, d0, by, bz, bA, k, bB, d1, d2, d3, bC, d4, d5, l, bD int64
	var d6, d7, d8, d9, ea, bE, eb, ec, v, ed, ee, ef, eg, eh, ei, ej int64
	var ek, w, bF, Y, el, em, en, eo, bG, aD, ep, eq, bH, bI, aE, bJ int64
	var aF, bK, bL, Z, bM, bN, bO, er, es, et, bP, aG, eu, ev, bQ, bR int64
	var aH, bS, aI, bT, bU, aa, bV, bW, bX, ew, bY, ex, ey, ez, eA, bZ int64
	var aJ, n, b0, eB, eC, eD, eE, o, eF, aK, p, b1, eG, eH, eI, eJ int64
	var q, eK, aL int64
	var eL, b, b2, N, eM, eN, eO, aM, b3, b4, b5, aN, eP, eQ, aO, aP int32
	var b6, aQ, ab, ac, eR, b7, b8, b9, ca, aR, ad, cb, aS, cc, cd, aT int32
	var aU, ce, aV, cf, cg, ch, ci, aW, cj, ck, aX, ae, eS, eT, eU, eV int32
	var af, eW, cl, ag, cm, eX, cn, co, aY, ah, eY, eZ, e0, e1, ai, e2 int32
	var cp, aj, cq, e3, e4, cr, e5, e6, cs, aZ, e7, ct, r, e8, cu, ak int32
	var a0, x, e9, fa, fb, fc, fd, fe, ff, O, cv, a1, fg, cw, cx, fh int32
	var cy, d, fi, fj, cz, cA, s, cB, a2, t, al, cC, fk, fl, cD, fm int32
	var cE, cF, cG, a3, fn, fo, fp, cH, fq, fr, cI, y, fs, ft, fu, cJ int32
	var fv, fw, cK, cL, cM, cN, cO, fx, cP, am, a4, z, fy, fz, fA, fB int32
	var fC, fD, cQ, a5, cR, cS, an, fE, fF, ao, h, ap, fG, cT, fH, fI int32
	var fJ, cU, cV, a6, a7, cW, aq, cX, fK, cY, a8, cZ, fL, c0, c1, a9 int32
	var c2, c3, c4, fM, fN, c5, c6, c7, A, g, c8, fO, fP, c, c9, da int32
	var ar, fQ, fR, fS, db, dc, dd, ba, de, df, dg, fT, fU, B, dh, di int32
	var bb, dj, dk, dl, dm, bc, bd, fV, dn, do, dp, P, Q, dq, dr, fW int32
	var C, R, fX, fY, fZ, be, f0, as, bf, D, f1, f2, f3, f4, f5, bg int32
	var f6, f7, f8, f9, ds, at, bh, E, ga, gb, gc, gd, ge, F, S, gf int32
	var gg, gh, bi, gi, au, bj, G, gj, gk, gl, gm, gn, bk, gp, gq, gr int32
	var gs, T, dt, bl, du, bm, f, gt, gu, gv, av, dv, gw, dw, i, dx int32
	var dy, dz, bn, aw, ax, dA, ay, az, dB, gx, dC, dD, bo, aA, gy, gz int32
	var gA, gB, u, dE, dF, aB, dG, dH, j, aC, dI, gC, gD, dJ, gE, bp int32
	var gF, gG, gH, dK, gI, dL, dM, gJ, gK int32
	var gL, gM, U, dN, gN, gO, gP, bq, H, V, br, gQ, e, gR, dO, dP float64
	var dQ, dR, gS, gT, gU, gV, W, gW, gX, dS, dT, dU, gY, gZ, I, g0 float64
	var g1, g2, dV, bs, g3, bt, g4, g5, g6, dW, J, dX, bu, bv, g7, K float64
	var bw, g8, L, dY, bx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = e5, fh, fE, fF, fO, fY, f6, f9, gg, gp, gs, gJ
	X = 0
	eL = m.G0
	b = eL - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
	b2 = b + 384
	N = Fn1325(m, b+224, l1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	eO = m.G0
	aM = eO - 16
	m.G0 = aM
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	b4 = b3 + N*24
	gL = *(*float64)(unsafe.Add(a, _consts[80]))
	b5 = base.I32_trunc_sat_f64_u(gL)
	aN = b4 + b5
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eP != 6 {
		aO = eN
		aP = 65535
		goto J
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = 1
	aP = eQ
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if b6 == -1 {
		aV = aO
		cf = aP
		cg = b5
		goto K
	}
	aQ = b6
	ab = aO
	ac = aP
L:
	Fn1304(m, aM, aQ)
	a = m.M
	eR = 0
	gM = *(*float64)(unsafe.Add(a, _consts[80]))
	b7 = base.I32_trunc_sat_f64_u(gM)
	b8 = b3 + aQ*24 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	ca = int32(uint32(b9) >> 16)
	if ca == eR {
		aT = ab
		aU = ac
		goto M
	}
	aR = b9 & 65535
	if aR < ac {
		goto N
	}
	ad = ac
O:
	cb = ad + ab
	aS = aR + ca
	if aS < cb {
		goto P
	}
	cc = aS
Q:
	if ab != 0 {
		goto R
	}
	cd = aS
S:
	aT = cd - ad
	aU = ad
M:
	ce = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if ce != -1 {
		aQ = ce
		ab = aT
		ac = aU
		goto L
	}
	aV = aT
	cf = aU
	cg = b7
K:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b2))) = by
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = by
	if aV != 0 {
		goto T
	}
	ch = 0
U:
	ci = 16
	*(*int32)(unsafe.Add(a, uint32(b4+cg)+20)) = ch | aV<<(uint(ci)%32)
	m.G0 = aM + ci
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aW
	*(*int32)(unsafe.Add(a, _consts[82])) = aW
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[4]))))
	aX = cj * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	eS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	if uint32(eS) <= uint32(ae) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5]))) = ae + ck
	eT = *(*int32)(unsafe.Add(a, _consts[7]))
	eU = 72
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(ae)>>4)))) = uint8(eU)
	af = ae
W:
	eW = 0
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = cl + af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 16
	cm = af + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	base.MemoryFill(m, cl+cm, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[84])) = 72
	eX = 0
	*(*float64)(unsafe.Add(a, _consts[85])) = base.F64_convert_i32_u(af)
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[4]))))
	aY = cn * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[5])))
	eY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6])))
	if uint32(eY) <= uint32(ah) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[5]))) = ah + co
	eZ = *(*int32)(unsafe.Add(a, _consts[7]))
	e0 = 72
	*(*uint8)(unsafe.Add(a, uint32(eZ+int32(uint32(ah)>>4)))) = uint8(e0)
	ai = ah
Y:
	e2 = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = cp + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 16
	cq = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aj))) = eX
	base.MemoryFill(m, cp+cq, int32(0), int32(128))
	*(*int64)(unsafe.Add(a, _consts[86])) = 72
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[87])) = base.F64_convert_i32_u(ai)
	Fn1317(m, b+384, N, e3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cr = b + 384
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[81]))
	cs = e6 + 1
	aZ = *(*int32)(unsafe.Add(a, _consts[88]))
	if cs <= aZ {
		goto Z
	}
	if aZ != 0 {
		goto aa
	}
	U = float64(4096)
ab:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ct = base.I32_trunc_sat_f64_s(U)
ac:
	r = ct
ad:
	if r < cs {
		r = r << 1
		goto ad
	}
	if uint32(r) < 8193 {
		goto ae
	}
	e8 = Fn2564(m, r, 0)
	a = m.M
	O = e8
j:
	cv = 2147483647
	if uint32(O) < uint32(cv) {
		goto af
	}
	a1 = cv
ag:
	dN = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_eq(dN, float64(0)) != 0 {
		goto s
	}
	fg = 0
	cw = *(*int32)(unsafe.Add(a, _consts[81]))
	if cw == fg {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, cx+a1, cx+base.I32_trunc_sat_f64_u(dN), cw)
s:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	fh = 0
	*(*float64)(unsafe.Add(a, _consts[89])) = base.F64_convert_i32_u(a1)
	*(*int32)(unsafe.Add(a, _consts[88])) = r
Z:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(cr))) = bz
	cy = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	gN = *(*float64)(unsafe.Add(a, _consts[89]))
	fi = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gN)+fi))) = uint8(cy)
	fj = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fj + 1
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	gO = *(*float64)(unsafe.Add(a, _consts[85]))
	cz = base.I32_trunc_sat_f64_u(gO)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(cz)
	gP = *(*float64)(unsafe.Add(a, _consts[87]))
	cA = base.I32_trunc_sat_f64_u(gP)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(cA)
	s = d + cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB == cy {
		goto ah
	}
	a2 = d + cz
	t = 0
	al = d
	cC = cB
	bq = float64(0)
ai:
	if base.F64_ne(bq, base.F64_convert_i32_u(t)) != 0 {
		goto aj
	}
	if uint32(cC) <= uint32(t) {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fk) <= uint32(t) {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(al+fl)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
l:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
al:
	H = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto t
	}
	cG = base.I32_trunc_sat_f64_s(H)
am:
	a3 = t + 1
	if t == 2147483646 {
		goto an
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(fn) <= uint32(a3) {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(fo) <= uint32(a3) {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = *(*int64)(unsafe.Add(a, uint32(al+fp+8)))
	if l == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
n:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ec
ap:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if fr != 1 {
		goto aq
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto u
	}
	y = base.I32_trunc_sat_f64_u(V)
ar:
	if 2147483646 < uint32(y) {
		goto v
	}
	if base.F64_ne(V, base.F64_convert_i32_u(y)) != 0 {
		goto v
	}
	br = float64(0)
	fs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(fs) <= uint32(y) {
		e = br
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(ft) <= uint32(y) {
		e = br
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+fu+y<<3)))
	if v == 0 {
		e = br
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto as
	}
	e = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cM = base.I32_trunc_sat_f64_s(e)
at:
	gR = *(*float64)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gR)+cG))) = cM
	cN = t + 2
	dO = base.F64_convert_i32_u(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(dO, base.F64_convert_i32_u(cO)) != 0 {
		t = cN
		al = al + 16
		cC = cO
		bq = dO
		goto ai
	}
ah:
	fx = 0
	dP = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_ne(dP, float64(0)) != 0 {
		dR = dP
		goto au
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[4]))))
	a4 = cP * 12
	z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[5])))
	fy = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	if uint32(fy) <= uint32(z) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[5]))) = z + am
	fz = *(*int32)(unsafe.Add(a, _consts[7]))
	fA = -2
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(z)>>4)))) = uint8(fA)
	if am == 0 {
		cQ = z
		goto x
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, fC+z, fB, am)
	a5 = z
aw:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	cR = 2147483647
	if uint32(a5) < uint32(cR) {
		goto ax
	}
	cS = cR
ay:
	dQ = base.F64_convert_i32_u(cS)
	*(*float64)(unsafe.Add(a, _consts[91])) = dQ
	dR = dQ
au:
	an = d + base.I32_trunc_sat_f64_u(dR)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(an))) = w
	fE = 8
	bF = 2
	*(*int64)(unsafe.Add(a, _consts[93])) = bF
	fF = 0
	*(*int64)(unsafe.Add(a, _consts[94])) = w
	*(*int64)(unsafe.Add(a, _consts[95])) = bF
	*(*int64)(unsafe.Add(a, _consts[96])) = w
	Fn1319(m, b+384, N)
	a = m.M
	gS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	gT = *(*float64)(unsafe.Add(a, _consts[80]))
	h = ao + N*24 + base.I32_trunc_sat_f64_u(gT)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch ap + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		A = 1
		goto c
	default:
	}
	if ap&251 != 0 {
		goto aB
	}
	g = 0
b:
	c8 = b + 384
	fO = 0
	fP = m.G0
	c = fP - 64
	m.G0 = c
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	gX = *(*float64)(unsafe.Add(a, _consts[80]))
	da = N
aC:
	dS = float64(0)
	ar = c9 + base.I32_trunc_sat_f64_u(gX) + da*24
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch fQ + -4 {
	case 0:
		goto aD
	default:
		I = dS
	case 2, 5:
		goto aE
	case 4:
		goto aF
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(c8))) = I
	m.G0 = c + 64
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(g0, float64(0)) != 0 {
		P = 1
		Q = fx
		goto h
	}
	dg = 0
	if base.F64_eq(gS, float64(0)) != 0 {
		goto aG
	}
	P = dg
	Q = 0
h:
	dq = *(*int32)(unsafe.Add(a, _consts[81]))
	dr = dq + 40
	if uint32(dr) < 8193 {
		goto aH
	}
	fW = m.G0
	C = fW - 32
	m.G0 = C
	R = dr
y:
	fX = *(*int32)(unsafe.Add(a, _consts[12]))
	if fX != 0 {
		goto aI
	}
	Fn2566(m)
	a = m.M
	goto y
a:
	return 0
N:
	ad = aR
	goto O
P:
	cc = cb
	goto Q
R:
	cd = cc
	goto S
T:
	ch = cf
	goto U
V:
	eV = Fn2564(m, ck, 72)
	a = m.M
	af = eV
	goto W
X:
	e1 = Fn2564(m, co, 72)
	a = m.M
	ai = e1
	goto Y
r:
	e7 = Fn2551(m, U)
	a = m.M
	ct = e7
	goto ac
aa:
	U = base.F64_convert_i32_s(aZ)
	goto ab
ae:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[71]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[4]))))
	a0 = cu * 12
	x = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	if uint32(e9) <= uint32(x) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5]))) = x + ak
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[7]))
	fc = 254
	*(*uint8)(unsafe.Add(a, uint32(fb+int32(uint32(x)>>4)))) = uint8(fc)
	if ak == fa {
		O = x
		goto j
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, fe+x, fd, ak)
	O = x
	goto j
aJ:
	ff = Fn2564(m, ak, 0)
	a = m.M
	O = ff
	goto j
af:
	a1 = O
	goto ag
k:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	goto l
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bq
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d3
	Fn1248(m, b+320, b+208, b+192)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto al
ak:
	if k&4398046511104 != 0 {
		cD = b + 384
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
t:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aK
	}
	cE = 2147483647
aL:
	if base.F64_ne(H, H) != 0 {
		goto aM
	}
	cF = cE
aN:
	cG = cF
	goto am
aK:
	cE = -2147483648
	goto aL
aM:
	cF = 0
	goto aN
m:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	goto n
an:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(a3)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	Fn1248(m, b+384, b+176, b+160)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	goto ap
ao:
	if l&4398046511104 != 0 {
		cH = b + 384
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto n
o:
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = gQ
	goto d
aq:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn1248(m, b+384, b+144, b+128)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto o
u:
	if base.F64_gt(V, float64(0)) != 0 {
		goto aO
	}
	cI = 0
aP:
	y = cI
	goto ar
aO:
	cI = -1
	goto aP
v:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	Fn1248(m, b+384, b+112, b+96)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto o
as:
	if v&4398046511104 != 0 {
		cJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto o
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
w:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aQ
	}
	cK = 2147483647
aR:
	if base.F64_ne(e, e) != 0 {
		goto aS
	}
	cL = cK
aT:
	cM = cL
	goto at
aQ:
	cK = -2147483648
	goto aR
aS:
	cL = 0
	goto aT
x:
	a5 = cQ
	goto aw
av:
	fD = Fn2564(m, am, 0)
	a = m.M
	cQ = fD
	goto x
ax:
	cS = a5
	goto ay
c:
	g = A
	goto b
aA:
	fH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != 0 {
		goto aU
	}
	g = 65535
	goto b
az:
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 65535 < fG {
		goto aV
	}
	cT = 1
aW:
	g = cT
	goto b
aV:
	cT = 2
	goto aW
aU:
	gU = *(*float64)(unsafe.Add(a, _consts[97]))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(gU)+fI<<3)))
	if 65535 < fJ {
		goto aX
	}
	cU = 1
aY:
	g = cU
	goto b
aX:
	cU = 2
	goto aY
aB:
	if ap&253 == 5 {
		g = 0
		goto b
	}
	switch ap + -6 {
	case 0, 3:
		goto aZ
	default:
		A = 0
		goto c
	case 2:
		goto a0
	case 4:
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c4 == c3 {
		A = c3
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fN = Fn1318(m, fM)
	a = m.M
	c5 = fN * c4
	c6 = 65535
	if c5 < c6 {
		goto a1
	}
	c7 = c6
a2:
	A = c7
	goto c
aZ:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cY == -1 {
		A = 0
		goto c
	}
	a8 = cY
	cZ = 0
a3:
	fL = Fn1318(m, a8)
	a = m.M
	c0 = fL + cZ
	c1 = 65535
	if c0 < c1 {
		goto a4
	}
	a9 = c1
a5:
	gW = *(*float64)(unsafe.Add(a, _consts[80]))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+a8*24+base.I32_trunc_sat_f64_u(gW))+16))
	if c2 != -1 {
		a8 = c2
		cZ = a9
		goto a3
	}
	A = a9
	goto c
a0:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cV == -1 {
		goto z
	}
	a6 = cV
	a7 = 65535
a6:
	cW = Fn1318(m, a6)
	a = m.M
	if cW < a7 {
		goto a7
	}
	aq = a7
a8:
	gV = *(*float64)(unsafe.Add(a, _consts[80]))
	cX = *(*int32)(unsafe.Add(a, uint32(ao+a6*24+base.I32_trunc_sat_f64_u(gV))+16))
	if cX != -1 {
		a6 = cX
		a7 = aq
		goto a6
	}
	if aq == 65535 {
		goto z
	}
	W = base.F64_convert_i32_s(aq)
a9:
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_s(W)
	goto b
z:
	W = float64(0)
	goto a9
a7:
	aq = cW
	goto a8
A:
	fK = Fn2551(m, W)
	a = m.M
	g = fK
	goto b
a4:
	a9 = c0
	goto a5
a1:
	c7 = c5
	goto a2
ba:
	I = dS
	goto e
aE:
	df = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if df != -1 {
		da = df
		goto aC
	}
	goto ba
aF:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if dd != -1 {
		goto bb
	}
	I = float64(1)
	goto e
aD:
	fR = *(*int32)(unsafe.Add(a, _consts[98]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(fS)
	if fR&4 != 0 {
		goto bc
	}
	dT = float64(0)
bd:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = dT
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	el = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	db = Fn2668(m, c+16, c)
	a = m.M
	if db == 2 {
		goto be
	}
	dc = db
bf:
	I = base.F64_convert_i32_s(dc)
	goto e
bc:
	dT = float64(16)
	goto bd
be:
	dc = 0
	goto bf
bb:
	ba = dd
bg:
	Fn1303(m, c+48, ba)
	a = m.M
	dU = float64(0)
	gY = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(gY, dU) != 0 {
		I = dU
		goto e
	}
	gZ = *(*float64)(unsafe.Add(a, _consts[80]))
	de = *(*int32)(unsafe.Add(a, uint32(c9+ba*24+base.I32_trunc_sat_f64_u(gZ))+16))
	if de != -1 {
		ba = de
		goto bg
	}
	I = float64(1)
	goto e
aG:
	fT = 0
	g1 = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_ne(g1, float64(0)) != 0 {
		P = dg
		Q = fT
		goto h
	}
	fU = 0
	g2 = *(*float64)(unsafe.Add(a, _consts[91]))
	B = 1
	dh = fU
	di = -1
bh:
	bb = B + -1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(g2)+int32(uint32(bb)>>3)))))
	dk = int32(uint32(dj)>>(uint(bb&6)%32)) & 1
	if dk != 0 {
		goto bi
	}
	dl = di
bj:
	dm = int32(uint32(dj)>>(uint(B&7)%32)) & 1
	if dm != 0 {
		goto bk
	}
	bc = dl
bl:
	bd = dh + dk + dm
	if B != 255 {
		B = B + 2
		dh = bd
		di = bc
		goto bh
	}
	fV = 0
	dV = *(*float64)(unsafe.Add(a, _consts[94]))
	if bd != 1 {
		goto B
	}
	if base.F64_ne(dV, float64(0)) != 0 {
		goto B
	}
	P = 2
	Q = bc
	goto h
bi:
	dl = bb
	goto bj
bk:
	bc = B
	goto bl
B:
	dn = 3
	if base.F64_ne(dV, float64(0)) != 0 {
		goto bm
	}
	do = 0
bn:
	if bd != 0 {
		goto bo
	}
	dp = do
bp:
	P = dp
	Q = fV
	goto h
bm:
	do = dn
	goto bn
bo:
	dp = dn
	goto bp
i:
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	dt = 65535
	if g < dt {
		goto bq
	}
	bl = dt
br:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(bl)
	du = 2147483647
	if uint32(T) < uint32(du) {
		goto bs
	}
	bm = du
bt:
	f = d + bm
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	bs = float64(0)
	g3 = *(*float64)(unsafe.Add(a, _consts[94]))
	if base.F64_ne(g3, bs) != 0 {
		goto bu
	}
	bt = bs
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bt
	gt = base.I32_trunc_sat_f64_s(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(gt)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bl)
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gv)
	g4 = *(*float64)(unsafe.Add(a, _consts[91]))
	av = d + base.I32_trunc_sat_f64_u(g4)
	ex = *(*int64)(unsafe.Add(a, uint32(av)))
	ey = *(*int64)(unsafe.Add(a, uint32(av)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(av)+16))
	eA = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ex
	dv = *(*int32)(unsafe.Add(a, _consts[81]))
	if dv == gu {
		goto bw
	}
	g5 = *(*float64)(unsafe.Add(a, _consts[89]))
	base.MemoryCopy(m, f+40, d+base.I32_trunc_sat_f64_u(g5), dv)
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	gw = 0
	g6 = *(*float64)(unsafe.Add(a, _consts[99]))
	dw = base.I32_trunc_sat_f64_u(g6)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(dw)
	i = d + dw
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if dx == gw {
		aL = bY
		bx = bs
		goto C
	}
	dW = base.F64_div(base.F64_convert_i32_u(dx), float64(3))
	J = base.F64_add(dW, dW)
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bn = base.I32_trunc_sat_f64_s(J)
bx:
	aw = 0
	if aw < bn {
		goto by
	}
	ax = aw
bz:
	dA = 4
	if dA < ax {
		goto bA
	}
	ay = dA
bB:
	if 16777217 <= ax {
		goto bC
	}
	az = ay << 3
	dB = az + 16
	if uint32(dB) < 8193 {
		goto bD
	}
	gx = Fn2564(m, dB, 72)
	a = m.M
	u = gx
E:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = dF + u
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	dG = u + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aB))) = aw
	if az == dE {
		goto bE
	}
	base.MemoryFill(m, dF+dG, int32(0), az)
bE:
	dX = base.F64_convert_i32_u(u)
	bZ = 72
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if dH == 0 {
		aL = bZ
		bx = dX
		goto C
	}
	j = aw
	aC = d
	dI = dH
	bu = float64(0)
bF:
	if j == 2147483647 {
		goto F
	}
	if base.F64_ne(bu, base.F64_convert_i32_u(j)) != 0 {
		goto F
	}
	bv = float64(0)
	aJ = 0
	if uint32(dI) <= uint32(j) {
		K = bv
		o = aJ
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gC) <= uint32(j) {
		K = bv
		o = aJ
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aC+gD)))
	if n == 0 {
		K = bv
		o = aJ
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto bG
	}
	K = base.F64_reinterpret_i64(n)
	o = 1
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	eF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eF
	Fn2647(m, b+384, u, b+48)
	a = m.M
	bp = j + 1
	if j == 2147483646 {
		goto bH
	}
	bw = float64(0)
	aK = 0
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(gF) <= uint32(bp) {
		L = bw
		q = aK
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gG) <= uint32(bp) {
		L = bw
		q = aK
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aC+gH+8)))
	if p == 0 {
		L = bw
		q = aK
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto bI
	}
	L = base.F64_reinterpret_i64(p)
	q = 1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	eK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	Fn2647(m, b+384, u, b)
	a = m.M
	dL = j + 3
	dY = base.F64_convert_i32_u(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(dY, base.F64_convert_i32_u(dM)) != 0 {
		j = dL
		aC = aC + 24
		dI = dM
		bu = dY
		goto bF
	}
	aL = bZ
	bx = dX
C:
	*(*int64)(unsafe.Add(a, _consts[100])) = aL
	gJ = 0
	*(*float64)(unsafe.Add(a, _consts[101])) = bx
	gK = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[103])) = gK
	m.G0 = b + 400
	return bm
aH:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dq+47)>>3))+uint32(_consts[71]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[4]))))
	bh = ds * 12
	E = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	ga = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[6])))
	if uint32(ga) <= uint32(E) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5]))) = E + at
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[7]))
	gd = 254
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(E)>>4)))) = uint8(gd)
	if at == gb {
		T = E
		goto i
	}
	base.MemoryFill(m, d+E, int32(0), at)
	T = E
	goto i
bK:
	T = bg
	goto i
bL:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = f7
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	er = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(er) >> 20)
	f8 = *(*int32)(unsafe.Add(a, _consts[74]))
	f9 = Fn2536(m, f8, 33561962, C)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = C + 32
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5]))) = D + as
	f2 = *(*int32)(unsafe.Add(a, _consts[7]))
	f3 = -2
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(D)>>4)))) = uint8(f3)
	if as == 0 {
		bg = D
		goto p
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, f5+D, f4, as)
	bg = D
	goto p
aI:
	fY = 0
	en = *(*int64)(unsafe.Add(a, _consts[75]))
	eo = *(*int64)(unsafe.Add(a, _consts[76]))
	bG = en + eo
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	ep = *(*int64)(unsafe.Add(a, _consts[78]))
	if ep < 51 {
		aF = aD
		goto bN
	}
	eq = *(*int64)(unsafe.Add(a, _consts[79]))
	bH = eq << 1
	bI = 134217728
	if bH < bI {
		goto bO
	}
	aE = bI
bP:
	if aD < aE {
		goto bQ
	}
	bJ = aD
bR:
	aF = bJ
bN:
	bK = 134217728
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(bL) < uint64(bK) {
		goto bS
	}
	Z = 0
bT:
	bM = 1048576
	if uint64(bM) < uint64(Z) {
		goto bU
	}
	bN = bM
bV:
	if uint64(Z) < uint64(aF) {
		goto bW
	}
	bO = aF
bX:
	if bG < bO {
		goto bY
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, bG)
	a = m.M
bY:
	if uint32(R) < 8193 {
		goto bZ
	}
	fZ = Fn2586(m, R, 0)
	a = m.M
	bg = fZ
	goto p
bO:
	aE = bH
	goto bP
bQ:
	bJ = aE
	goto bR
bS:
	Z = int64(uint64(bK-bL) >> 2)
	goto bT
bU:
	bN = Z
	goto bV
bW:
	bO = bN
	goto bX
bZ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[71]))))
	f0 = Fn2584(m, be)
	a = m.M
	if f0 == 0 {
		goto bL
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[4]))))
	bf = be * 12
	D = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
	if uint32(f1) <= uint32(D) {
		R = as
		goto y
	}
	goto bM
bJ:
	ge = m.G0
	F = ge - 32
	m.G0 = F
	S = at
G:
	gf = *(*int32)(unsafe.Add(a, _consts[12]))
	if gf != 0 {
		goto b0
	}
	Fn2566(m)
	a = m.M
	goto G
b1:
	T = bk
	goto i
b2:
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(F+16))) = gq
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	ew = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = int64(uint64(ew) >> 20)
	gr = *(*int32)(unsafe.Add(a, _consts[74]))
	gs = Fn2536(m, gr, 33561962, F)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = F + 32
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5]))) = G + au
	gk = *(*int32)(unsafe.Add(a, _consts[7]))
	gl = -2
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(G)>>4)))) = uint8(gl)
	if au == 0 {
		bk = G
		goto q
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, gn+G, gm, au)
	bk = G
	goto q
b0:
	gg = 0
	es = *(*int64)(unsafe.Add(a, _consts[75]))
	et = *(*int64)(unsafe.Add(a, _consts[76]))
	bP = es + et
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	eu = *(*int64)(unsafe.Add(a, _consts[78]))
	if eu < 51 {
		aI = aG
		goto b4
	}
	ev = *(*int64)(unsafe.Add(a, _consts[79]))
	bQ = ev << 1
	bR = 134217728
	if bQ < bR {
		goto b5
	}
	aH = bR
b6:
	if aG < aH {
		goto b7
	}
	bS = aG
b8:
	aI = bS
b4:
	bT = 134217728
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(bU) < uint64(bT) {
		goto b9
	}
	aa = 0
ca:
	bV = 1048576
	if uint64(bV) < uint64(aa) {
		goto cb
	}
	bW = bV
cc:
	if uint64(aa) < uint64(aI) {
		goto cd
	}
	bX = aI
ce:
	if bP < bX {
		goto cf
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, bP)
	a = m.M
cf:
	if uint32(S) < 8193 {
		goto cg
	}
	gh = Fn2586(m, S, 0)
	a = m.M
	bk = gh
	goto q
b5:
	aH = bQ
	goto b6
b7:
	bS = aH
	goto b8
b9:
	aa = int64(uint64(bT-bU) >> 2)
	goto ca
cb:
	bW = aa
	goto cc
cd:
	bX = bW
	goto ce
cg:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[71]))))
	gi = Fn2584(m, bi)
	a = m.M
	if gi == 0 {
		goto b2
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[4]))))
	bj = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	if uint32(gj) <= uint32(G) {
		S = au
		goto G
	}
	goto b3
bq:
	bl = g
	goto br
bs:
	bm = T
	goto bt
bu:
	bt = float64(1)
	goto bv
D:
	if base.F64_lt(J, float64(0)) != 0 {
		goto ch
	}
	dy = 2147483647
ci:
	if base.F64_ne(J, J) != 0 {
		goto cj
	}
	dz = dy
ck:
	bn = dz
	goto bx
ch:
	dy = -2147483648
	goto ci
cj:
	dz = 0
	goto ck
by:
	ax = bn
	goto bz
bA:
	ay = ax
	goto bB
bC:
	Fn2632(m, base.I64_extend_i32_u(ay))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+23)>>3))+uint32(_consts[71]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[4]))))
	bo = dC * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	if !(uint32(gy) <= uint32(aA)) {
		*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5]))) = aA + dD
		gz = *(*int32)(unsafe.Add(a, _consts[7]))
		gA = 72
		*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(aA)>>4)))) = uint8(gA)
		u = aA
		goto E
	}
	gB = Fn2564(m, dD, 72)
	a = m.M
	u = gB
	goto E
H:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = g7
	o = eE
	goto f
F:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bu
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	eB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	eD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	Fn1248(m, b+384, b+80, b+64)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto H
bG:
	if n&4398046511104 != 0 {
		dJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto H
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto f
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	L = g8
	q = eJ
	goto g
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(bp)
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	eG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	eI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	Fn1248(m, b+384, b+32, b+16)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto I
bI:
	if p&4398046511104 != 0 {
		dK = b + 384
		*(*int64)(unsafe.Add(a, uint32(dK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto I
	}
	L = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	q = int64(uint64(p)>>43) & 255
	goto g
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eg, eh, b, c, a5, p, ca, ei, ai, aj, N, cb, cc, O, a6, cd int32
	var ce, a7, cf, cg, ch, g, ak, a8, ci, cj, a9, ba, bb, P, ck, ej int32
	var al, am, Q, cl, cm, R, bc, cn, co, bd, cp, cq, cr, q, be, cs int32
	var ek, r, S, el, em, en, bf, eo, an, bg, s, ep, eq, er, es, et int32
	var bh, eu, ev, ew, ex, ct, ao, bi, t, ey, ez, eA, eB, eC, u, T int32
	var eD, eE, eF, bj, eG, ap, bk, v, eH, eI, eJ, eK, eL, bl, eM, eN int32
	var eO, eP, aq, cu, cv, ar, bm, bn, as, cw, cx, cy, cz, j, w, h int32
	var x, eQ, cA, cB, d, eR, bo, bp, cC, bq, k, cD, eS, y, U, eT int32
	var eU, eV, br, eW, at, bs, z, eX, eY, eZ, e0, e1, bt, e2, e3, e4 int32
	var e5, cE, au, bu, A, e6, e7, e8, e9, fa, B, V, fb, fc, fd, bv int32
	var fe, av, bw, C, ff, fg, fh, fi, fj, bx, fk, fl, fm, fn, W, cF int32
	var aw, cG, by, ax, cH, fo, fp, X, Y, Z, cI, ay, fq, aa, cJ, cK int32
	var cL, fr, cM, fs, ft, cN, cO, fu, fv, cP, cQ, az, aA, aB, aC, aD int32
	var bz, bA, bB, bC, cR, aE, ab, bD, fw, fx, i, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bE, aF, cS, fO, D int32
	var ac, fP, fQ, fR, bF, fS, aG, bG, E, fT, fU, fV, fW, fX, bH, fY int32
	var fZ, f0, f1, cT, aH, bI, F, f2, f3, f4, f5, f6, G, ad, f7, f8 int32
	var f9, bJ, ga, aI, bK, H, gb, gc, gd, ge, gf, bL, gg, gh, gi, gj int32
	var ae, cU, aJ, cV, aK, cW, cX int32
	var gk, aL, I, e, gl, gm, aM, J, f, l, aN, cY, cZ, bM, af, K float64
	var c0, c1, gn, gp, gq, ag, c2, c3, aO, L, gr, gs, aP, c4, c5, aQ float64
	var gt, n, c6, aR, aS, bN, bO, c7, c8, c9, gu, da float64
	var bP, gv, gw, db, gx, dc, gy, gz, dd, bQ, gA, gB, de, df, bR, dg int64
	var bS, dh, di, aT, dj, dk, dl, gC, gD, gE, dm, bT, gF, gG, dn, do int64
	var bU, dp, bV, dq, dr, aU, ds, dt, du, gH, dv, o, gI, gJ, gK, gL int64
	var gM, gN, dw, bW, gO, gP, dx, dy, bX, dz, bY, dA, dB, aV, dC, dD int64
	var dE, gQ, gR, gS, dF, bZ, gT, gU, dG, dH, b0, dI, b1, dJ, dK, aW int64
	var dL, dM, dN, gV, dO, aX, gW, gX, gY, dP, aY, gZ, g0, g1, dQ, dR int64
	var g2, b2, dS, g3, g4, g5, ah, g6, g7, g8, g9, ha, hb, hc, hd, aZ int64
	var b3, he, hf, a0, dT, a1, hg, hh, hi, dU, a2, hj, hk, hl, dV, dW int64
	var hm, dX, hn, ho, dY, b4, hp, hq, dZ, d0, b5, d1, b6, d2, d3, a3 int64
	var d4, d5, d6, hr, hs, ht, d7, b7, hu, hv, d8, d9, b8, ea, b9, eb int64
	var ec, a4, ed, ee, ef, hw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = em, eu, ex, eE, eM, eP, eU, e2, e5, fc, fk, fn, fQ, fY, f1, f8
	_, _ = gg, gj
	eg = 0
	eh = m.G0
	b = eh - 432
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = base.I32_trunc_sat_f64_u(gk)
	p = c + a5
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if ca != -1 {
		g = ca
		goto s
	}
	aL = float64(0)
	ei = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c+(ei-ai)+-4)))
	if aj < 0 {
		e = aL
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= N {
		goto P
	}
	O = 1
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < a6 {
		goto Q
	}
	if aj < ai {
		e = aL
		goto b
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(O)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto t
	}
	a7 = base.I32_trunc_sat_f64_s(I)
R:
	if a7 < 0 {
		e = aL
		goto b
	}
	cf = a7
S:
	e = base.F64_convert_i32_u(cf)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto u
	}
	g = base.I32_trunc_sat_f64_s(e)
s:
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	gl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = c + base.I32_trunc_sat_f64_u(gl)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	if a8&33 != 32 {
		ba = eg
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cj = 0
	if cj < ci {
		goto T
	}
	a9 = cj
U:
	if a9 <= g {
		ba = a9
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
i:
	m.G0 = b + 432
	return
P:
	if !(85 <= uint32(N)) {
		O = 2
		goto h
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto h
	}
	if N == 90 {
		goto V
	}
	cb = 8
W:
	if N == 89 {
		goto X
	}
	cc = cb
Y:
	O = cc
	goto h
V:
	cb = 4
	goto W
X:
	cc = 2
	goto Y
t:
	if base.F64_lt(I, float64(0)) != 0 {
		goto Z
	}
	cd = 2147483647
aa:
	if base.F64_ne(I, I) != 0 {
		goto ab
	}
	ce = cd
ac:
	a7 = ce
	goto R
Q:
	if a6*O+ai <= aj {
		cf = a6
		goto S
	}
	e = aL
	goto b
Z:
	cd = -2147483648
	goto aa
ab:
	ce = 0
	goto ac
u:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ad
	}
	cg = 2147483647
ae:
	if base.F64_ne(e, e) != 0 {
		goto af
	}
	ch = cg
ag:
	g = ch
	goto s
ad:
	cg = -2147483648
	goto ae
af:
	ch = 0
	goto ag
v:
	db = 195
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dc = gx & 4294967295
	bb = base.B2i32(bP == db) & base.B2i32(dc == db)
	gm = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = c + base.I32_trunc_sat_f64_u(gm)
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if ck != -1 {
		q = ck
		goto w
	}
	aM = float64(0)
	ej = *(*int32)(unsafe.Add(a, uint32(P)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c+(ej-al)+-4)))
	if am < 0 {
		f = aM
		goto c
	}
	Q = base.I32_wrap_i64(dc)
	if 83 <= Q {
		goto ah
	}
	R = 1
j:
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if -1 < bc {
		goto ai
	}
	if am < al {
		f = aM
		goto c
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(am-al), base.F64_convert_i32_u(R)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bd = base.I32_trunc_sat_f64_s(J)
aj:
	if bd < 0 {
		f = aM
		goto c
	}
	cp = bd
ak:
	f = base.F64_convert_i32_u(cp)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto y
	}
	q = base.I32_trunc_sat_f64_s(f)
w:
	be = q + g
	if bb == 0 {
		l = float64(0)
		goto z
	}
	cs = be + 24
	if uint32(cs) < 8193 {
		goto al
	}
	ek = m.G0
	r = ek - 32
	m.G0 = r
	S = cs
A:
	el = *(*int32)(unsafe.Add(a, _consts[12]))
	if el != 0 {
		goto am
	}
	Fn2566(m)
	a = m.M
	goto A
T:
	a9 = ci
	goto U
ah:
	if !(85 <= uint32(Q)) {
		R = 2
		goto j
	}
	if !(87 <= uint32(Q)) {
		R = 4
		goto j
	}
	if Q == 90 {
		goto an
	}
	cl = 8
ao:
	if Q == 89 {
		goto ap
	}
	cm = cl
aq:
	R = cm
	goto j
an:
	cl = 4
	goto ao
ap:
	cm = 2
	goto aq
x:
	if base.F64_lt(J, float64(0)) != 0 {
		goto ar
	}
	cn = 2147483647
as:
	if base.F64_ne(J, J) != 0 {
		goto at
	}
	co = cn
au:
	bd = co
	goto aj
ai:
	if bc*R+al <= am {
		cp = bc
		goto ak
	}
	f = aM
	goto c
ar:
	cn = -2147483648
	goto as
at:
	co = 0
	goto au
y:
	if base.F64_lt(f, float64(0)) != 0 {
		goto av
	}
	cq = 2147483647
aw:
	if base.F64_ne(f, f) != 0 {
		goto ax
	}
	cr = cq
ay:
	q = cr
	goto w
av:
	cq = -2147483648
	goto aw
ax:
	cr = 0
	goto ay
z:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ar = base.I32_trunc_sat_f64_s(l)
az:
	bm = a8 & 1
	bn = be + 16
	if ba <= g {
		goto aA
	}
	as = 0
	aN = float64(0)
	dv = 195
	if bm != 0 {
		aA = bn
		aB = as
		aR = aN
		aZ = dv
		aC = as
		aD = ar
		aS = aN
		goto d
	}
	bz = bn
	bA = as
	bN = aN
	b3 = dv
	bB = as
	bC = ar
	bO = aN
C:
	if base.F64_ne(bN, float64(0)) != 0 {
		cR = bz
		aE = bA
		a0 = b3
		ab = bB
		bD = bC
		c7 = bO
		goto D
	}
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hf
	goto i
e:
	l = base.F64_convert_i32_u(aq)
	goto z
al:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be+31)>>3))+uint32(_consts[71]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[4]))))
	bi = ct * 12
	t = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5])))
	ey = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	if uint32(ey) <= uint32(t) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5]))) = t + ao
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[7]))
	eB = 254
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(t)>>4)))) = uint8(eB)
	if ao == ez {
		aq = t
		goto e
	}
	base.MemoryFill(m, c+t, int32(0), ao)
	aq = t
	goto e
aC:
	aq = bh
	goto e
aD:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ev
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	gC = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(gC) >> 20)
	ew = *(*int32)(unsafe.Add(a, _consts[74]))
	ex = Fn2536(m, ew, 33561962, r)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = r + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5]))) = s + an
	eq = *(*int32)(unsafe.Add(a, _consts[7]))
	er = -2
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(s)>>4)))) = uint8(er)
	if an == 0 {
		bh = s
		goto k
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, et+s, es, an)
	bh = s
	goto k
am:
	em = 0
	gy = *(*int64)(unsafe.Add(a, _consts[75]))
	gz = *(*int64)(unsafe.Add(a, _consts[76]))
	dd = gy + gz
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	gA = *(*int64)(unsafe.Add(a, _consts[78]))
	if gA < 51 {
		bS = bQ
		goto aF
	}
	gB = *(*int64)(unsafe.Add(a, _consts[79]))
	de = gB << 1
	df = 134217728
	if de < df {
		goto aG
	}
	bR = df
aH:
	if bQ < bR {
		goto aI
	}
	dg = bQ
aJ:
	bS = dg
aF:
	dh = 134217728
	di = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(di) < uint64(dh) {
		goto aK
	}
	aT = 0
aL:
	dj = 1048576
	if uint64(dj) < uint64(aT) {
		goto aM
	}
	dk = dj
aN:
	if uint64(aT) < uint64(bS) {
		goto aO
	}
	dl = bS
aP:
	if dd < dl {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, dd)
	a = m.M
aQ:
	if uint32(S) < 8193 {
		goto aR
	}
	en = Fn2586(m, S, 0)
	a = m.M
	bh = en
	goto k
aG:
	bR = de
	goto aH
aI:
	dg = bR
	goto aJ
aK:
	aT = int64(uint64(dh-di) >> 2)
	goto aL
aM:
	dk = aT
	goto aN
aO:
	dl = dk
	goto aP
aR:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[71]))))
	eo = Fn2584(m, bf)
	a = m.M
	if eo == 0 {
		goto aD
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[4]))))
	bg = bf * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	ep = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	if uint32(ep) <= uint32(s) {
		S = an
		goto A
	}
	goto aE
aB:
	eC = m.G0
	u = eC - 32
	m.G0 = u
	T = ao
E:
	eD = *(*int32)(unsafe.Add(a, _consts[12]))
	if eD != 0 {
		goto aS
	}
	Fn2566(m)
	a = m.M
	goto E
aT:
	aq = bl
	goto e
aU:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = eN
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	gH = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(gH) >> 20)
	eO = *(*int32)(unsafe.Add(a, _consts[74]))
	eP = Fn2536(m, eO, 33561962, u)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5]))) = v + ap
	eI = *(*int32)(unsafe.Add(a, _consts[7]))
	eJ = -2
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(v)>>4)))) = uint8(eJ)
	if ap == 0 {
		bl = v
		goto l
	}
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, eL+v, eK, ap)
	bl = v
	goto l
aS:
	eE = 0
	gD = *(*int64)(unsafe.Add(a, _consts[75]))
	gE = *(*int64)(unsafe.Add(a, _consts[76]))
	dm = gD + gE
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	gF = *(*int64)(unsafe.Add(a, _consts[78]))
	if gF < 51 {
		bV = bT
		goto aW
	}
	gG = *(*int64)(unsafe.Add(a, _consts[79]))
	dn = gG << 1
	do = 134217728
	if dn < do {
		goto aX
	}
	bU = do
aY:
	if bT < bU {
		goto aZ
	}
	dp = bT
a0:
	bV = dp
aW:
	dq = 134217728
	dr = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(dr) < uint64(dq) {
		goto a1
	}
	aU = 0
a2:
	ds = 1048576
	if uint64(ds) < uint64(aU) {
		goto a3
	}
	dt = ds
a4:
	if uint64(aU) < uint64(bV) {
		goto a5
	}
	du = bV
a6:
	if dm < du {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, dm)
	a = m.M
a7:
	if uint32(T) < 8193 {
		goto a8
	}
	eF = Fn2586(m, T, 0)
	a = m.M
	bl = eF
	goto l
aX:
	bU = dn
	goto aY
aZ:
	dp = bU
	goto a0
a1:
	aU = int64(uint64(dq-dr) >> 2)
	goto a2
a3:
	dt = aU
	goto a4
a5:
	du = dt
	goto a6
a8:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[71]))))
	eG = Fn2584(m, bj)
	a = m.M
	if eG == 0 {
		goto aU
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[4]))))
	bk = bj * 12
	v = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	if uint32(eH) <= uint32(v) {
		T = ap
		goto E
	}
	goto aV
B:
	if base.F64_lt(l, float64(0)) != 0 {
		goto a9
	}
	cu = 2147483647
ba:
	if base.F64_ne(l, l) != 0 {
		goto bb
	}
	cv = cu
bc:
	ar = cv
	goto az
a9:
	cu = -2147483648
	goto ba
bb:
	cv = 0
	goto bc
D:
	if bb != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	c8 = base.F64_convert_i32_s(g)
	c9 = base.F64_convert_i32_s(aE)
	if bP != 195 {
		goto be
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c9
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c8
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	hg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	hh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hi
	Fn1605(m, b+368, b+64, b+48, b+32)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
bf:
	gu = *(*float64)(unsafe.Add(a, uint32(b)+368))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = gu
	dW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dV
	hm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = hm
	Fn2648(m, b+384, b+16, b)
	a = m.M
	da = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if dX&-129 != 67 {
		goto F
	}
	i = base.I32_trunc_sat_f64_u(da)
	fy = *(*int32)(unsafe.Add(a, _consts[104]))
	if fy != i {
		goto bg
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = fz
bg:
	fA = *(*int32)(unsafe.Add(a, _consts[106]))
	if fA != i {
		goto bh
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = fB
bh:
	fC = *(*int32)(unsafe.Add(a, _consts[108]))
	if fC != i {
		goto bi
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = fD
bi:
	fE = *(*int32)(unsafe.Add(a, _consts[110]))
	if fE != i {
		goto bj
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = fF
bj:
	fG = *(*int32)(unsafe.Add(a, _consts[112]))
	if fG != i {
		goto bk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = fH
bk:
	fI = *(*int32)(unsafe.Add(a, _consts[114]))
	if fI != i {
		goto bl
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = fJ
bl:
	fK = *(*int32)(unsafe.Add(a, _consts[116]))
	if fK != i {
		goto bm
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = fL
bm:
	fM = *(*int32)(unsafe.Add(a, _consts[118]))
	if fM != i {
		goto F
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = fN
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*float64)(unsafe.Add(a, uint32(l0))) = da
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	bz = aA
	bA = aB
	bN = aR
	b3 = aZ
	bB = aC
	bC = aD
	bO = aS
	goto C
aA:
	cw = a8 & 144
	if cw != 0 {
		goto bn
	}
	cY = float64(0)
bo:
	cx = 4
	cZ = float64(0)
	cy = 0
	cz = ba
	j = bn
	bM = cZ
	o = 195
	w = cy
	h = cy
	x = ar
	af = cZ
bp:
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gL
	Fn1138(m, b+416, b+352, b+336, 2, cz)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto G
	}
	d = base.I32_trunc_sat_f64_s(K)
bq:
	if d != -1 {
		goto br
	}
	if bm != 0 {
		aA = j
		aB = w
		aR = bM
		aZ = o
		aC = h
		aD = x
		aS = af
		goto d
	}
	bz = j
	bA = w
	bN = bM
	b3 = o
	bB = h
	bC = x
	bO = af
	goto C
bn:
	cY = float64(1)
	goto bo
bs:
	aA = X
	aB = d
	aR = c6
	aZ = ah
	aC = Y
	aD = Z
	aS = ag
	goto d
a:
	return
G:
	if base.F64_lt(K, float64(0)) != 0 {
		goto bt
	}
	cA = 2147483647
bu:
	if base.F64_ne(K, K) != 0 {
		goto bv
	}
	cB = cA
bw:
	d = cB
	goto bq
bt:
	cA = -2147483648
	goto bu
bv:
	cB = 0
	goto bw
br:
	eR = 0
	bo = *(*int32)(unsafe.Add(a, _consts[120]))
	if bb == eR {
		goto bx
	}
	bp = bo - w
	cC = bp + h
	bq = cC + q
	if j < bq {
		goto by
	}
	by = j
	ax = x
H:
	cH = c + ax + 4
	if bp == 0 {
		goto bz
	}
	base.MemoryCopy(m, cH+h, p+cx+w, bp)
bz:
	if q == 0 {
		goto bA
	}
	base.MemoryCopy(m, cH+cC, P+cx, q)
bA:
	X = by
	ah = o
	Y = bq
	Z = ax
	ag = af
bB:
	if bm == 0 {
		cR = X
		aE = d
		a0 = ah
		ab = Y
		bD = Z
		c7 = ag
		goto D
	}
	if d != bo {
		az = d
		goto m
	}
	if d < g {
		goto bC
	}
	aA = X
	aB = d
	aR = float64(1)
	aZ = ah
	aC = Y
	aD = Z
	aS = ag
	goto d
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	c0 = base.F64_convert_i32_s(bo)
	c1 = base.F64_convert_i32_s(w)
	if bP != 195 {
		goto bD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c0
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dO
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	gW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	gX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gY
	Fn1605(m, b+368, b+272, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
bE:
	gn = *(*float64)(unsafe.Add(a, uint32(b)+368))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = gn
	dR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dQ
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g2
	Fn2648(m, b+384, b+224, b+208)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	dS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dS
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g4
	Fn2648(m, b+400, b+192, b+176)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	X = j
	ah = g5
	Y = h
	Z = x
	ag = gq
	goto bB
by:
	k = j
bF:
	if k < bq {
		k = k << 1
		goto bF
	}
	cD = k + 8
	if uint32(cD) < 8193 {
		goto bG
	}
	eS = m.G0
	y = eS - 32
	m.G0 = y
	U = cD
I:
	eT = *(*int32)(unsafe.Add(a, _consts[12]))
	if eT != 0 {
		goto bH
	}
	Fn2566(m)
	a = m.M
	goto I
f:
	cF = 2147483647
	if uint32(W) < uint32(cF) {
		goto bI
	}
	aw = cF
bJ:
	if h == 0 {
		by = k
		ax = aw
		goto H
	}
	cG = 4
	base.MemoryCopy(m, c+aw+cG, c+x+cG, h)
	by = k
	ax = aw
	goto H
bG:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+15)>>3))+uint32(_consts[71]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[4]))))
	bu = cE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6])))
	if uint32(e6) <= uint32(A) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5]))) = A + au
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[7]))
	e9 = 254
	*(*uint8)(unsafe.Add(a, uint32(e8+int32(uint32(A)>>4)))) = uint8(e9)
	if au == e7 {
		W = A
		goto f
	}
	base.MemoryFill(m, c+A, int32(0), au)
	W = A
	goto f
bL:
	W = bt
	goto f
bM:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = e3
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	gQ = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(gQ) >> 20)
	e4 = *(*int32)(unsafe.Add(a, _consts[74]))
	e5 = Fn2536(m, e4, 33561962, y)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = y + 32
	goto bL
bN:
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5]))) = z + at
	eY = *(*int32)(unsafe.Add(a, _consts[7]))
	eZ = -2
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(z)>>4)))) = uint8(eZ)
	if at == 0 {
		bt = z
		goto n
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, e1+z, e0, at)
	bt = z
	goto n
bH:
	eU = 0
	gM = *(*int64)(unsafe.Add(a, _consts[75]))
	gN = *(*int64)(unsafe.Add(a, _consts[76]))
	dw = gM + gN
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	gO = *(*int64)(unsafe.Add(a, _consts[78]))
	if gO < 51 {
		bY = bW
		goto bO
	}
	gP = *(*int64)(unsafe.Add(a, _consts[79]))
	dx = gP << 1
	dy = 134217728
	if dx < dy {
		goto bP
	}
	bX = dy
bQ:
	if bW < bX {
		goto bR
	}
	dz = bW
bS:
	bY = dz
bO:
	dA = 134217728
	dB = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(dB) < uint64(dA) {
		goto bT
	}
	aV = 0
bU:
	dC = 1048576
	if uint64(dC) < uint64(aV) {
		goto bV
	}
	dD = dC
bW:
	if uint64(aV) < uint64(bY) {
		goto bX
	}
	dE = bY
bY:
	if dw < dE {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, dw)
	a = m.M
bZ:
	if uint32(U) < 8193 {
		goto b0
	}
	eV = Fn2586(m, U, 0)
	a = m.M
	bt = eV
	goto n
bP:
	bX = dx
	goto bQ
bR:
	dz = bX
	goto bS
bT:
	aV = int64(uint64(dA-dB) >> 2)
	goto bU
bV:
	dD = aV
	goto bW
bX:
	dE = dD
	goto bY
b0:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[71]))))
	eW = Fn2584(m, br)
	a = m.M
	if eW == 0 {
		goto bM
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[4]))))
	bs = br * 12
	z = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	eX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	if uint32(eX) <= uint32(z) {
		U = at
		goto I
	}
	goto bN
bK:
	fa = m.G0
	B = fa - 32
	m.G0 = B
	V = au
J:
	fb = *(*int32)(unsafe.Add(a, _consts[12]))
	if fb != 0 {
		goto b1
	}
	Fn2566(m)
	a = m.M
	goto J
b2:
	W = bx
	goto f
b3:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = fl
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	gV = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(gV) >> 20)
	fm = *(*int32)(unsafe.Add(a, _consts[74]))
	fn = Fn2536(m, fm, 33561962, B)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5]))) = C + av
	fg = *(*int32)(unsafe.Add(a, _consts[7]))
	fh = -2
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(C)>>4)))) = uint8(fh)
	if av == 0 {
		bx = C
		goto o
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, fj+C, fi, av)
	bx = C
	goto o
b1:
	fc = 0
	gR = *(*int64)(unsafe.Add(a, _consts[75]))
	gS = *(*int64)(unsafe.Add(a, _consts[76]))
	dF = gR + gS
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	gT = *(*int64)(unsafe.Add(a, _consts[78]))
	if gT < 51 {
		b1 = bZ
		goto b5
	}
	gU = *(*int64)(unsafe.Add(a, _consts[79]))
	dG = gU << 1
	dH = 134217728
	if dG < dH {
		goto b6
	}
	b0 = dH
b7:
	if bZ < b0 {
		goto b8
	}
	dI = bZ
b9:
	b1 = dI
b5:
	dJ = 134217728
	dK = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(dK) < uint64(dJ) {
		goto ca
	}
	aW = 0
cb:
	dL = 1048576
	if uint64(dL) < uint64(aW) {
		goto cc
	}
	dM = dL
cd:
	if uint64(aW) < uint64(b1) {
		goto ce
	}
	dN = b1
cf:
	if dF < dN {
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, dF)
	a = m.M
cg:
	if uint32(V) < 8193 {
		goto ch
	}
	fd = Fn2586(m, V, 0)
	a = m.M
	bx = fd
	goto o
b6:
	b0 = dG
	goto b7
b8:
	dI = b0
	goto b9
ca:
	aW = int64(uint64(dJ-dK) >> 2)
	goto cb
cc:
	dM = aW
	goto cd
ce:
	dN = dM
	goto cf
ch:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[71]))))
	fe = Fn2584(m, bv)
	a = m.M
	if fe == 0 {
		goto b3
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[4]))))
	bw = bv * 12
	C = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
	if uint32(ff) <= uint32(C) {
		V = av
		goto J
	}
	goto b4
bI:
	aw = W
	goto bJ
bD:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c0
	dP = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dP
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g1
	Fn1094(m, b+368, b+320, b+304, b+288)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bE
m:
	c6 = float64(1)
	if az <= g {
		cz = az
		j = X
		bM = c6
		o = ah
		w = d
		h = Y
		x = Z
		af = ag
		goto bp
	}
	goto bs
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	c2 = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cY
	if cw != 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	c3 = base.F64_add(c2, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c3
	n = c3
cj:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto K
	}
	az = base.I32_trunc_sat_f64_s(n)
	goto m
ci:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hb
	cI = b + 384
	ay = b + 160
	fq = m.G0
	aa = fq - 16
	m.G0 = aa
	aO = *(*float64)(unsafe.Add(a, uint32(b+144)))
	L = base.F64_add(aO, float64(1))
	gr = *(*float64)(unsafe.Add(a, uint32(b+128)))
	if base.F64_eq(gr, float64(0)) != 0 {
		aQ = L
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	gs = *(*float64)(unsafe.Add(a, uint32(ay)))
	cK = base.I32_trunc_sat_f64_u(gs)
	cL = *(*int32)(unsafe.Add(a, uint32(cJ+cK)))
	if cL != -1 {
		cM = cL
		goto ck
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = hd
	fr = Fn1048(m, aa)
	a = m.M
	cM = fr
ck:
	if base.F64_ge(L, base.F64_convert_i32_s(cM)) != 0 {
		aQ = L
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if fs != 67 {
		aQ = L
		goto p
	}
	aP = base.F64_add(base.F64_add(aO, aO), base.F64_convert_i32_u(cK))
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto L
	}
	cN = base.I32_trunc_sat_f64_s(aP)
cl:
	cO = cJ + cN
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+6)))
	if uint32((fu+8192)&65535) < 64512 {
		goto cm
	}
	c4 = base.F64_add(aO, float64(2))
cn:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+4)))
	if fv&64512 != 55296 {
		goto co
	}
	c5 = c4
cp:
	aQ = c5
p:
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(cI))) = aQ
	m.G0 = aa + 16
	gt = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = gt
	goto cj
L:
	ft = Fn2551(m, aP)
	a = m.M
	cN = ft
	goto cl
cm:
	c4 = L
	goto cn
co:
	c5 = L
	goto cp
K:
	if base.F64_lt(n, float64(0)) != 0 {
		goto cq
	}
	cP = 2147483647
cr:
	if base.F64_ne(n, n) != 0 {
		goto cs
	}
	cQ = cP
ct:
	az = cQ
	goto m
cq:
	cP = -2147483648
	goto cr
cs:
	cQ = 0
	goto ct
bd:
	bE = g - aE
	aF = ab + bE
	if cR < aF {
		goto cu
	}
	aK = bD
M:
	cW = c + aK
	if bE == 0 {
		goto cv
	}
	cX = 4
	base.MemoryCopy(m, cW+ab+cX, p+aE+cX, bE)
cv:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(aK)
	*(*int32)(unsafe.Add(a, uint32(cW))) = aF
	goto i
be:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c9
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c8
	dU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	hj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	hk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	Fn1094(m, b+368, b+112, b+96, b+80)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bf
cu:
	cS = aF + 8
	if uint32(cS) < 8193 {
		goto cw
	}
	fO = m.G0
	D = fO - 32
	m.G0 = D
	ac = cS
N:
	fP = *(*int32)(unsafe.Add(a, _consts[12]))
	if fP != 0 {
		goto cx
	}
	Fn2566(m)
	a = m.M
	goto N
g:
	cU = 2147483647
	if uint32(ae) < uint32(cU) {
		goto cy
	}
	aJ = cU
cz:
	if ab == 0 {
		aK = aJ
		goto M
	}
	cV = 4
	base.MemoryCopy(m, c+aJ+cV, c+bD+cV, ab)
	aK = aJ
	goto M
cw:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF+15)>>3))+uint32(_consts[71]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[4]))))
	bI = cT * 12
	F = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[5])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
	if uint32(f2) <= uint32(F) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[5]))) = F + aH
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	f5 = 254
	*(*uint8)(unsafe.Add(a, uint32(f4+int32(uint32(F)>>4)))) = uint8(f5)
	if aH == f3 {
		ae = F
		goto g
	}
	base.MemoryFill(m, c+F, int32(0), aH)
	ae = F
	goto g
cB:
	ae = bH
	goto g
cC:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = fZ
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	hr = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hr) >> 20)
	f0 = *(*int32)(unsafe.Add(a, _consts[74]))
	f1 = Fn2536(m, f0, 33561962, D)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = D + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[5]))) = E + aG
	fU = *(*int32)(unsafe.Add(a, _consts[7]))
	fV = -2
	*(*uint8)(unsafe.Add(a, uint32(fU+int32(uint32(E)>>4)))) = uint8(fV)
	if aG == 0 {
		bH = E
		goto q
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, fX+E, fW, aG)
	bH = E
	goto q
cx:
	fQ = 0
	hn = *(*int64)(unsafe.Add(a, _consts[75]))
	ho = *(*int64)(unsafe.Add(a, _consts[76]))
	dY = hn + ho
	b4 = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	hp = *(*int64)(unsafe.Add(a, _consts[78]))
	if hp < 51 {
		b6 = b4
		goto cE
	}
	hq = *(*int64)(unsafe.Add(a, _consts[79]))
	dZ = hq << 1
	d0 = 134217728
	if dZ < d0 {
		goto cF
	}
	b5 = d0
cG:
	if b4 < b5 {
		goto cH
	}
	d1 = b4
cI:
	b6 = d1
cE:
	d2 = 134217728
	d3 = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(d3) < uint64(d2) {
		goto cJ
	}
	a3 = 0
cK:
	d4 = 1048576
	if uint64(d4) < uint64(a3) {
		goto cL
	}
	d5 = d4
cM:
	if uint64(a3) < uint64(b6) {
		goto cN
	}
	d6 = b6
cO:
	if dY < d6 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, dY)
	a = m.M
cP:
	if uint32(ac) < 8193 {
		goto cQ
	}
	fR = Fn2586(m, ac, 0)
	a = m.M
	bH = fR
	goto q
cF:
	b5 = dZ
	goto cG
cH:
	d1 = b5
	goto cI
cJ:
	a3 = int64(uint64(d2-d3) >> 2)
	goto cK
cL:
	d5 = a3
	goto cM
cN:
	d6 = d5
	goto cO
cQ:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[71]))))
	fS = Fn2584(m, bF)
	a = m.M
	if fS == 0 {
		goto cC
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[4]))))
	bG = bF * 12
	E = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[5])))
	fT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
	if uint32(fT) <= uint32(E) {
		ac = aG
		goto N
	}
	goto cD
cA:
	f6 = m.G0
	G = f6 - 32
	m.G0 = G
	ad = aH
O:
	f7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if f7 != 0 {
		goto cR
	}
	Fn2566(m)
	a = m.M
	goto O
cS:
	ae = bL
	goto g
cT:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	hw = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(hw) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[74]))
	gj = Fn2536(m, gi, 33561962, G)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = G + 32
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5]))) = H + aI
	gc = *(*int32)(unsafe.Add(a, _consts[7]))
	gd = -2
	*(*uint8)(unsafe.Add(a, uint32(gc+int32(uint32(H)>>4)))) = uint8(gd)
	if aI == 0 {
		bL = H
		goto r
	}
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, gf+H, ge, aI)
	bL = H
	goto r
cR:
	f8 = 0
	hs = *(*int64)(unsafe.Add(a, _consts[75]))
	ht = *(*int64)(unsafe.Add(a, _consts[76]))
	d7 = hs + ht
	b7 = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	hu = *(*int64)(unsafe.Add(a, _consts[78]))
	if hu < 51 {
		b9 = b7
		goto cV
	}
	hv = *(*int64)(unsafe.Add(a, _consts[79]))
	d8 = hv << 1
	d9 = 134217728
	if d8 < d9 {
		goto cW
	}
	b8 = d9
cX:
	if b7 < b8 {
		goto cY
	}
	ea = b7
cZ:
	b9 = ea
cV:
	eb = 134217728
	ec = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(ec) < uint64(eb) {
		goto c0
	}
	a4 = 0
c1:
	ed = 1048576
	if uint64(ed) < uint64(a4) {
		goto c2
	}
	ee = ed
c3:
	if uint64(a4) < uint64(b9) {
		goto c4
	}
	ef = b9
c5:
	if d7 < ef {
		goto c6
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, d7)
	a = m.M
c6:
	if uint32(ad) < 8193 {
		goto c7
	}
	f9 = Fn2586(m, ad, 0)
	a = m.M
	bL = f9
	goto r
cW:
	b8 = d8
	goto cX
cY:
	ea = b8
	goto cZ
c0:
	a4 = int64(uint64(eb-ec) >> 2)
	goto c1
c2:
	ee = a4
	goto c3
c4:
	ef = ee
	goto c5
c7:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[71]))))
	ga = Fn2584(m, bJ)
	a = m.M
	if ga == 0 {
		goto cT
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[4]))))
	bK = bJ * 12
	H = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[5])))
	gb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[6])))
	if uint32(gb) <= uint32(H) {
		ad = aI
		goto O
	}
	goto cU
cy:
	aJ = ae
	goto cz
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, C, P, aU, aV, aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4, R int64
	var a5, a6, a7, a8, S, T, a9, ba, bb, bc, bd, be, bf, U, V, bg int64
	var bh, bi, bj, bk, bl, D, bm, bn, bo, bp, bq, br, bs, bt, bu, W int64
	var X, bv, bw, bx, by, bz, bA, bB, bC, E, Y, g, Z, aa, ab, ac int64
	var bD, bE, ad, bF, ae, bG, bH, bI, bJ, F, bK, bL, bM, af, ag, bN int64
	var bO, bP, ah, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ai, aj int64
	var ak, b1, b2, b3, b4 int64
	var b5, b, G, b6, al, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, f, cj, am, ck, cl, an, ao, H, q, cm, cn, co, cp, h, cq int32
	var ap, r, aq, cr, I, cs, ct, cu, ar, cv, cw, cx, s, as, cy, t int32
	var u, n, at, au, o, J, av, aw, K, ax, ay, az, L, cz, aA, cA int32
	var cB, cC, cD, aB, v, cE, p, aC, aD, aE, cF, aF, cG, cH, aG, aH int32
	var cI, cJ, cK, N, cL, aI, aJ, cM, cN int32
	var aK, cO, cP, cQ, aL, aM, cR, w, aN, x, i, e, cS, cT, cU, j float64
	var O, aO, aP, y, aQ, aR, k, cV, z, l, cW, cX, A, aS, aT, B float64
	var cY, c float64
	d = 0
	b5 = m.G0
	b = b5 - 720
	m.G0 = b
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
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_wrap_i64(C)
	if G&-129 == 67 {
		goto h
	}
	if G < 6 {
		goto h
	}
	P = C & 4294967295
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto w
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	if G != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aK
	if P != 9 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	Fn1552(m, b+704, b+496)
	a = m.M
	cO = *(*float64)(unsafe.Add(a, uint32(b)+704))
	al = base.I32_trunc_sat_f64_u(cO)
	if al == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+al))))
	if b8 != 0 {
		goto c
	}
y:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	R = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	Fn1291(m, b+688, b+480, b+464)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ca != 6 {
		goto c
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cP) != 62944 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1140(m, l0, b+16, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
i:
	m.G0 = b + 720
	return
h:
	Fn2562(m, 42, 37440)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn1106(m, b+704, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto x
	}
a:
	return
c:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	T = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	Fn1291(m, b+608, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bb&4294967167 != 67 {
		goto z
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
A:
	U = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn1075(m, b+704, b+400, 103)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cQ, float64(0)) != 0 {
		goto B
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn1579(m, l0, b+48, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto i
z:
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn1106(m, b+704, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto A
B:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	Fn1075(m, b+704, b+384, 117)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	if 1 < uint64(D+-1) {
		goto C
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto j
	}
m:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cj != 9 {
		goto n
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = f + base.I32_trunc_sat_f64_u(cR)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(am)+20)))
	if ck != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
D:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[4]))))
	H = an * 12
	q = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	cm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	if uint32(cm) <= uint32(q) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = q + ao
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(q)>>4)))) = uint8(co)
	h = q
F:
	cq = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	r = ap + h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	aq = h + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ap+aq, int32(0), int32(32))
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn1579(m, b+704, b+288, b+272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+704))
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Y = E & 4294967295
	if Y != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
o:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn1248(m, b+528, b+256, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
I:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	if ae&4294967167 != 67 {
		goto J
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
K:
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn2647(m, b+704, h, b+208)
	a = m.M
	s = f + base.I32_trunc_sat_f64_u(aN)
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as != -1 {
		L = as
		goto p
	}
	x = float64(0)
	cy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f+(cy-t)+-4)))
	if u < 0 {
		e = x
		goto e
	}
	n = base.I32_wrap_i64(F)
	if 83 <= n {
		goto L
	}
	o = 1
k:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < J {
		goto M
	}
	if u < t {
		e = x
		goto e
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(o)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	K = base.I32_trunc_sat_f64_s(i)
N:
	if K < 0 {
		e = x
		goto e
	}
	ax = K
O:
	e = base.F64_convert_i32_u(ax)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	L = base.I32_trunc_sat_f64_s(e)
p:
	if L != 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cz != 9 {
		goto s
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = f + base.I32_trunc_sat_f64_u(cS)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+20)))
	if cA != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cB)
P:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	if base.I32_wrap_i64(ah) != 1 {
		goto Q
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = cT
R:
	O = float64(0)
	if base.F64_gt(j, O)|base.F64_lt(j, O) != 1 {
		k = O
		goto f
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = j
		goto S
	}
	aO = float64(0)
	aP = base.F64_trunc(j)
	if base.F64_eq(aP, aO) != 0 {
		k = aO
		goto f
	}
	y = aP
S:
	aQ = float64(0)
	if base.F64_le(y, aQ) != 0 {
		k = aQ
		goto f
	}
	aR = float64(9.007199254740991e+15)
	if base.F64_gt(y, aR) != 0 {
		k = aR
		goto f
	}
	k = y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	cV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cV, float64(0)) != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(k, float64(1))
U:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cK != 9 {
		goto b
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = f + base.I32_trunc_sat_f64_u(cY)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+20)))
	if cL != 0 {
		goto b
	}
	if ai&4294967295 != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto V
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
V:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = base.I32_trunc_sat_f64_s(c)
	goto d
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	Fn1075(m, b+704, b+352, 118)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	goto m
C:
	if D == 0 {
		goto j
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	ch = Fn2548(m, b+368)
	a = m.M
	if ch != 0 {
		goto m
	}
	goto j
n:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	X = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	Fn1253(m, b+688, b+336, b+320, b+304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto D
E:
	cp = Fn2564(m, ao, 72)
	a = m.M
	h = cp
	goto F
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	goto I
u:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	goto g
H:
	cv = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if cv != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
G:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = w
	if Y != 72 {
		goto o
	}
	I = f + base.I32_trunc_sat_f64_u(w)
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ct == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+cu)))
	if g == 0 {
		goto u
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
		goto g
	}
	if g&4398046511104 != 0 {
		ar = b + 688
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	goto i
J:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	Fn1106(m, b+704, b+224)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto K
L:
	if !(85 <= uint32(n)) {
		o = 2
		goto k
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto k
	}
	if n == 90 {
		goto X
	}
	at = 8
Y:
	if n == 89 {
		goto Z
	}
	au = at
aa:
	o = au
	goto k
X:
	at = 4
	goto Y
Z:
	au = 2
	goto aa
q:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ab
	}
	av = 2147483647
ac:
	if base.F64_ne(i, i) != 0 {
		goto ad
	}
	aw = av
ae:
	K = aw
	goto N
M:
	if J*o+t <= u {
		ax = J
		goto O
	}
	e = x
	goto e
ab:
	av = -2147483648
	goto ac
ad:
	aw = 0
	goto ae
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto af
	}
	ay = 2147483647
ag:
	if base.F64_ne(e, e) != 0 {
		goto ah
	}
	az = ay
ai:
	L = az
	goto p
af:
	ay = -2147483648
	goto ag
ah:
	az = 0
	goto ai
s:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	ag = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	Fn1248(m, b+688, b+192, b+176)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto P
Q:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn1113(m, b+704, b+160)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = cU
	goto R
T:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	aB = b + 688
	v = b + 144
	cE = m.G0
	p = cE - 16
	m.G0 = p
	z = *(*float64)(unsafe.Add(a, uint32(b+128)))
	l = base.F64_add(z, float64(1))
	cW = *(*float64)(unsafe.Add(a, uint32(b+112)))
	if base.F64_eq(cW, float64(0)) != 0 {
		B = l
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	cX = *(*float64)(unsafe.Add(a, uint32(v)))
	aD = base.I32_trunc_sat_f64_u(cX)
	aE = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	if aE != -1 {
		aF = aE
		goto aj
	}
	bY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bZ
	cF = Fn1048(m, p)
	a = m.M
	aF = cF
aj:
	if base.F64_ge(l, base.F64_convert_i32_s(aF)) != 0 {
		B = l
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cG != 67 {
		B = l
		goto l
	}
	A = base.F64_add(base.F64_add(z, z), base.F64_convert_i32_u(aD))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aG = base.I32_trunc_sat_f64_s(A)
ak:
	aH = aC + aG
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+6)))
	if uint32((cI+8192)&65535) < 64512 {
		goto al
	}
	aS = base.F64_add(z, float64(2))
am:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	if cJ&64512 != 55296 {
		goto an
	}
	aT = aS
ao:
	B = aT
l:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(aB))) = B
	m.G0 = p + 16
	goto U
v:
	cH = Fn2551(m, A)
	a = m.M
	aG = cH
	goto ak
al:
	aS = l
	goto am
an:
	aT = l
	goto ao
b:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	ak = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	Fn1253(m, b+688, b+96, b+80, b+64)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto d
t:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ap
	}
	aI = 2147483647
aq:
	if base.F64_ne(c, c) != 0 {
		goto ar
	}
	aJ = aI
as:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aJ
	goto d
ap:
	aI = -2147483648
	goto aq
ar:
	aJ = 0
	goto as
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, ds, a0, q, f, g, b, a1, l, n, a2, a3, dt, du, a4, a5 int32
	var a6, a7, a8, dv, dw, dx, a9, dy, ap, ba, h, aq, bb, bc, ad, dz int32
	var bd, be, ar, as, dA, bf, at, bg, bh, K, d, e, ae, r, bi, au int32
	var L, bj, bk, N, av, dB, bl, dC, bm, aw, ax, af, bn, bo, ay, az int32
	var ag, aA, ah, dD, bp, O, bq, br, dE, bs, bt, dF, bu, aB, dG, dH int32
	var P, bv, aC, bw, bx, Q, by, dI, dJ, aD, aE, aF, dK, bz, dL, s int32
	var R, dM, bA, bB, bC, bD, ai, dN, aG, aH, dO, bE, bF, dP, bG, bH int32
	var dQ, bI, bJ, dR, bK, aI, bL, aJ, i, j, bM, bN, y, z, bO, aj int32
	var dS, A, bP, t, S, dT, bQ, bR, dU, dV, bS, bT, dW, bU, bV, dX int32
	var dY, dZ, bW, aK, bX, bY, bZ, b0, ak, d0, B, b1, u, T, d1, b2 int32
	var b3, d2, d3, b4, b5, d4, b6, b7, d5, d6, d7, b8, aL, b9, ca, aM int32
	var aN, d8, cb, cc, d9, ea, cd, aO, aP, U, ce, eb, ec, cf, ed, cg int32
	var ee, ch, ci, V, o, p, c, C, D, cj, ef, eg, eh, ei, ej, k int32
	var ek, ck, el, em, en, cl, cm, eo, cn, co, ep, eq, er, es, et, eu int32
	var cp, al, ev, E, cq, v, W, ew, cr, cs, ex, ey, ct, cu, ez, cv int32
	var cw, eA, eB, eC, cx, aQ, cy, cz, cA, cB, cC, F, eD, cD, cE, aR int32
	var cF, cG, eE, aS, eF, eG, eH, w, G int32
	var am, X, an, eI, eJ, eK, cH, cI, cJ, cK, cL, H, cM, cN, eL, eM int64
	var eN, eO, cO, cP, I, cQ, cR, cS, eP, cT, cU, cV, eQ, cW, cX, cY int64
	var eR, cZ, Y, eS, eT, eU, eV, c0, c1, c2, c3, eW, aT, c4, eX, eY int64
	var eZ, e0, c5, e1, e2, e3, e4, c6, c7, c8, c9, e5, aU, da, e6, e7 int64
	var e8, e9, db, dc, dd, fa, fb, fc, fd, fe, ff, fg, fh, aV, fi, de int64
	var df, dg, fj, aW, fk, fl, dh, fm, fn, fo, fp, fq, fr, fs, ft, di int64
	var dj, dk, dl, fu, aX, dm, fv, fw, fx, fy, dn, fz, do int64
	var dp, dq, aY, aZ, fA, dr, x, J, fB, Z, fC, fD, aa, ab, fE, ac float64
	_, _, _, _, _, _, _ = dt, du, d8, ea, eb, eg, et
	ao = 0
	ds = m.G0
	a0 = ds - 768
	m.G0 = a0
	q = l0
	f = l1
	g = l2
	b = a0
	a1 = -1
	l = ao
	n = ao
	a2 = ao
K:
	if a1 == 1 {
		V = q
		o = f
		p = g
		c = b
		C = l
		D = n
		cj = a2
		goto n
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dp = *(*float64)(unsafe.Add(a, uint32(f)))
	an = *(*int64)(unsafe.Add(a, uint32(g)+8))
	dq = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	eI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eK
	a3 = Fn2668(m, b+416, b+400)
	a = m.M
	if a3 != 2 {
		a9 = a3
		goto o
	}
	dt = base.B2i32(base.I32_wrap_i64(an) == 2)
	if base.I32_wrap_i64(an) == 2 {
		goto L
	}
	aY = dq
M:
	du = base.B2i32(base.I32_wrap_i64(X) == 2)
	if base.I32_wrap_i64(X) == 2 {
		goto N
	}
	aZ = dp
O:
	if base.I32_wrap_i64(an) == 2 {
		goto P
	}
	cH = an
Q:
	a4 = base.I32_wrap_i64(cH)
	if base.I32_wrap_i64(X) == 2 {
		goto R
	}
	cI = X
S:
	a5 = base.I32_wrap_i64(cI)
	if a5&-129 != 67 {
		goto p
	}
	if a4 != 1 {
		goto p
	}
	if base.F64_ne(aY, float64(0)) != 0 {
		goto b
	}
	a6 = base.I32_trunc_sat_f64_u(aZ)
	if a6 != 0 {
		a8 = a6
		goto q
	}
r:
	cJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cJ
	cK = 4678170188024119296
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	cL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cL
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cM
	cN = 4674320797815275520
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn1414(m, b+648, b+224, b+208, b+192, b+176)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		cA = q
		cB = f
		cC = g
		F = b
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	eL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eO
	Fn1163(m, b+552, b+160, b+144)
	a = m.M
	w = q
	G = b
c:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(w))) = do
	m.G0 = G + 768
	return
s:
	eD = int32(m.ExcTag)
	fz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eD == 0 {
		goto T
	}
	m.ExcPending = 1
U:
	return
n:
	if cj != 0 {
		goto V
	}
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = dc
	dd = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	fa = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fb
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dd
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dc
	Fn1248(m, c+504, c+96, c+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		cA = V
		cB = o
		cC = p
		F = c
		goto s
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eh + -1
	fc = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fd
	ei = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if ei != 6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	fe = *(*int64)(unsafe.Add(a, uint32(c)+640))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(c)+632))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fh
	ej = 0
	k = Fn1231(m, c+32, c+16, ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ek+k)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	aV = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
	fi = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	ck = c + 456
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	de = aV + -1
	if 3 < uint64(de) {
		goto i
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	df = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(df) {
		goto Y
	}
	dg = df
Z:
	aW = dg
t:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(em+k)+16)) = aW
	if k == el {
		goto j
	}
	en = 0
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	if cl == en {
		goto j
	}
	cm = int32(uint32(k) >> 4)
	if uint32(k) < uint32(cl) {
		goto aa
	}
	eo = *(*int32)(unsafe.Add(a, _consts[13]))
	cn = int32(uint32(k) >> 5)
	co = eo + cn&134217472 + cn&224
	fk = *(*int64)(unsafe.Add(a, uint32(co)))
	fl = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if fk&(int64(1)<<(uint(base.I64_extend_i32_u(cm))%64))&(fl^-1) == 0 {
		goto ab
	}
aa:
	ep = *(*int32)(unsafe.Add(a, _consts[14]))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(k)>>9)))) = uint8(eq)
ab:
	er = *(*int32)(unsafe.Add(a, _consts[7]))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+cm))))
	switch es + -246 {
	case 0, 2:
		goto j
	default:
	}
	Fn2587(m, k, 248)
	a = m.M
j:
	Fn2545(m, k)
	a = m.M
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(ck))) = dh
	w = V
	G = c
	goto c
b:
	cO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cP = cO & 4294967295
	ap = base.I32_wrap_i64(cO)
	if ap != 7 {
		goto ac
	}
	ba = 31320
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	bb = aq + ba
	if aq < 4 {
		ar = 374761393
		as = ba
		goto ad
	}
	bc = 374761393
	ad = 31324
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(h+ad)))
	bd = base.I32_rotl(dz*-1028477379+bc, int32(17)) * 668265263
	be = ad + 4
	if be <= bb {
		bc = bd
		ad = be
		goto ae
	}
	ar = bd
	as = ad
ad:
	if as == bb {
		at = ar
		goto af
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h+as)+4))
	bf = -1
	at = base.I32_rotl(dA&int32(int64(bf<<(uint(aq<<3)%32))^int64(bf))*-1028477379+ar, int32(17)) * 668265263
af:
	bg = (int32(uint32(at)>>15) ^ at) * -2048144777
	bh = (int32(uint32(bg)>>13) ^ bg) * -1028477379
	K = int32(uint32(bh)>>16) ^ bh
	fA = *(*float64)(unsafe.Add(a, uint32(f)))
	d = l
	e = n
	I = cP
	dr = fA
ag:
	if I&255 != 7 {
		y = d
		z = e
		Y = I
		goto d
	}
	ae = base.I32_trunc_sat_f64_u(dr)
	if ae == 0 {
		i = d
		j = e
		goto a
	}
	r = h + ae
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	switch bi {
	case 0:
		goto ah
	case 1:
		i = d
		j = e
		goto a
	default:
	}
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	bB = bi * 24
	bC = bA + bB
	bD = h + bC
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+6)))
	if 11 < uint32(ai) {
		goto ai
	}
	if ai == 0 {
		i = d
		j = e
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aG = h + dN + 8
	aH = 0
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dO == K {
		goto ak
	}
	bE = aH + 1
	if ai != bE {
		aG = aG + 12
		aH = bE
		goto aj
	}
	i = d
	j = e
a:
	bM = h + ae
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bM)+5)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != ae {
		d = i
		e = j
		I = cZ
		dr = base.F64_convert_i32_s(bN)
		goto ag
	}
	y = i
	z = j
	Y = cZ
d:
	if base.I32_wrap_i64(Y) == 7 {
		aM = y
		aN = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = z
	eS = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eV
	bO = b + 536
	aj = b + 240
	dS = m.G0
	A = dS - 32
	m.G0 = A
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	fB = *(*float64)(unsafe.Add(a, uint32(b+256)))
	t = base.I32_trunc_sat_f64_u(fB)
	S = bP + t
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+32)))
	if dT != 0 {
		goto v
	}
	bQ = S + 8
	Z = *(*float64)(unsafe.Add(a, uint32(aj)))
	bR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto k
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto al
	}
	c2 = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(c2) {
		goto am
	}
	c3 = c2
an:
	aT = c3
w:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(bQ))) = c4
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = c4
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+32)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(S))) = aT
	if t == 0 {
		goto e
	}
	dV = 0
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	if bS == dV {
		goto e
	}
	bT = int32(uint32(t) >> 4)
	if uint32(t) < uint32(bS) {
		goto ao
	}
	dW = *(*int32)(unsafe.Add(a, _consts[13]))
	bU = int32(uint32(t) >> 5)
	bV = dW + bU&134217472 + bU&224
	eX = *(*int64)(unsafe.Add(a, uint32(bV)))
	eY = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	if eX&(int64(1)<<(uint(base.I64_extend_i32_u(bT))%64))&(eY^-1) == 0 {
		goto ap
	}
ao:
	dX = *(*int32)(unsafe.Add(a, _consts[14]))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(t)>>9)))) = uint8(dY)
ap:
	dZ = *(*int32)(unsafe.Add(a, _consts[7]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+bT))))
	if bW == 32 {
		goto e
	}
	if bW == 246 {
		goto e
	}
	Fn2587(m, t, 32)
	a = m.M
e:
	if bR == 0 {
		goto v
	}
	aK = bR
aq:
	bX = bP + aK
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = 0
	eZ = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(A))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = e0
	Fn1230(m, A+16, aK, A)
	a = m.M
	if bY != 0 {
		aK = bY
		goto aq
	}
v:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(bO))) = c5
	m.G0 = A + 32
	w = q
	G = b
	goto c
o:
	if a9 == 0 {
		goto b
	}
	goto r
L:
	aY = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dq))
	goto M
N:
	aZ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dp))
	goto O
P:
	cH = 1
	goto Q
q:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+a8)))
	a9 = base.B2i32(dx == dv)
	goto o
p:
	if a5 != 1 {
		goto b
	}
	if a4&-129 != 67 {
		goto b
	}
	if base.F64_ne(aZ, float64(0)) != 0 {
		goto b
	}
	a7 = base.I32_trunc_sat_f64_u(aY)
	if a7 == 0 {
		goto r
	}
	a8 = a7
	goto q
R:
	cI = 1
	goto S
u:
	d8 = 0
	cb = *(*int32)(unsafe.Add(a, _consts[32]))
	cc = cb + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = cc
	d9 = *(*int32)(unsafe.Add(a, _consts[33]))
	if cb < d9 {
		cg = cc
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = aM
	ea = 0
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if cd <= aO {
		ce = aO
		goto ar
	}
	aP = aO
as:
	if aP != 0 {
		goto at
	}
	U = 8
au:
	if U < cd {
		aP = U
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = U
	ce = U
ar:
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[34]))
	cf = Fn942(m, ec, ce*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = cf
	if cf != 0 {
		goto av
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if ap&-129 == 67 {
		goto y
	}
	if ap < 6 {
		goto y
	}
	fC = *(*float64)(unsafe.Add(a, uint32(f)))
	bZ = 0
	if base.B2i32(cP == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fC) == bZ) == bZ {
		aM = l
		aN = n
		goto u
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = n
	e1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e4
	b0 = b + 520
	ak = b + 368
	d0 = m.G0
	B = d0 - 32
	m.G0 = B
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	fD = *(*float64)(unsafe.Add(a, uint32(b+384)))
	u = base.I32_trunc_sat_f64_u(fD)
	T = b1 + u
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+32)))
	if d1 != 0 {
		goto z
	}
	b2 = T + 8
	aa = *(*float64)(unsafe.Add(a, uint32(ak)))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto l
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aw
	}
	c8 = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(c8) {
		goto ax
	}
	c9 = c8
ay:
	aU = c9
A:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b2))) = da
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = da
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+32)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(T))) = aU
	if u == 0 {
		goto f
	}
	d3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b4 == d3 {
		goto f
	}
	b5 = int32(uint32(u) >> 4)
	if uint32(u) < uint32(b4) {
		goto az
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[13]))
	b6 = int32(uint32(u) >> 5)
	b7 = d4 + b6&134217472 + b6&224
	e6 = *(*int64)(unsafe.Add(a, uint32(b7)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if e6&(int64(1)<<(uint(base.I64_extend_i32_u(b5))%64))&(e7^-1) == 0 {
		goto aA
	}
az:
	d5 = *(*int32)(unsafe.Add(a, _consts[14]))
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(u)>>9)))) = uint8(d6)
aA:
	d7 = *(*int32)(unsafe.Add(a, _consts[7]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+b5))))
	if b8 == 32 {
		goto f
	}
	if b8 == 246 {
		goto f
	}
	Fn2587(m, u, 32)
	a = m.M
f:
	if b3 == 0 {
		goto z
	}
	aL = b3
aB:
	b9 = b1 + aL
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = 0
	e8 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(B))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = e9
	Fn1230(m, B+16, aL, B)
	a = m.M
	if ca != 0 {
		aL = ca
		goto aB
	}
z:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(b0))) = db
	m.G0 = B + 32
	w = q
	G = b
	goto c
B:
	if bL != 0 {
		y = aJ
		z = s
		Y = I
		goto d
	}
	i = aJ
	j = s
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	if base.F64_lt(J, float64(0)) != 0 {
		goto aC
	}
	bK = 2147483647
aD:
	if base.F64_ne(J, J) != 0 {
		goto aE
	}
	aI = bK
aF:
	bL = aI
	aJ = aI
	goto B
ah:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bj&8 != 0 {
		goto aG
	}
	bk = au * 20
	if bk < 1 {
		i = d
		j = e
		goto a
	}
	N = L
aH:
	av = h + N
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if dB != K {
		goto aI
	}
	bl = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bl == 31320 {
		s = e
		R = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cR
	cS = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_s(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	eP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cQ
	dC = Fn2655(m, b+320, b+304)
	a = m.M
	if dC != 0 {
		s = e
		R = N
		goto g
	}
aI:
	bm = N + 20
	if bm < bk+L {
		N = bm
		goto aH
	}
	i = d
	j = e
	goto a
g:
	if R == 0 {
		i = d
		j = s
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-dM), float64(20)), float64(1))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto C
	}
	bL = base.I32_trunc_sat_f64_s(J)
	aJ = d
	goto B
aG:
	if bj&32 == 0 {
		P = e
		goto aJ
	}
	aw = h + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	af = ax & 31
	bn = int32(1) << (uint(ax) % 32)
	if bn < 16 {
		az = e
		ag = 0
		goto D
	}
	if 15 < uint32(af) {
		goto aK
	}
	x = base.F64_convert_i32_u(int32(5) << (uint(af) % 32))
aL:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	az = e
	ag = base.I32_trunc_sat_f64_s(x)
D:
	aA = int32(int64(aw) + int64(int32(20)<<(uint(ax)%32)))
	if ag == 0 {
		goto aM
	}
	base.MemoryFill(m, aA, int32(0), ag)
aM:
	if au < 1 {
		goto aN
	}
	ah = 0
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(aw+ah*20)))
	bp = dD
aP:
	O = bp & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if bn < 32769 {
		goto aQ
	}
	bq = 2
	br = aA + int32(uint32(O)>>(uint(bq)%32))*20 + O<<(uint(bq)%32)&12
	dE = *(*int32)(unsafe.Add(a, uint32(br)))
	if dE != 0 {
		goto F
	}
	bs = ah + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	aB = bs
aR:
	if aB != au {
		ah = aB
		goto aO
	}
aN:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	dH = dG & 223
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(dH)
	P = az
aJ:
	bv = h + L
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+19)))
	bw = int32(int64(bv) + int64(int32(20)<<(uint(aC)%32)))
	bx = K
aS:
	Q = bx & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aC)%32) < 32769 {
		goto aT
	}
	by = 2
	dI = *(*int32)(unsafe.Add(a, uint32(bw+int32(uint32(Q)>>(uint(by)%32))*20+Q<<(uint(by)%32)&12)))
	aD = dI
aU:
	if aD == 0 {
		i = d
		j = P
		goto a
	}
	aE = L + -20 + aD*20
	aF = h + aE
	dK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dK != K {
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bz == 31320 {
		s = P
		R = aE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = P
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	cV = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_s(bz)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cT
	dL = Fn2655(m, b+352, b+336)
	a = m.M
	if dL != 0 {
		s = P
		R = aE
		goto g
	}
aV:
	bx = Q + 1
	goto aS
E:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	if base.F64_lt(x, float64(0)) != 0 {
		goto aW
	}
	bo = 2147483647
aX:
	if base.F64_ne(x, x) != 0 {
		goto aY
	}
	ay = bo
aZ:
	az = ay
	ag = ay
	goto D
aK:
	x = base.F64_convert_i32_s(int32(10) << (uint(af) % 32))
	goto aL
aW:
	bo = -2147483648
	goto aX
aY:
	ay = 0
	goto aZ
a0:
	bu = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bu)
	aB = bu
	goto aR
F:
	bp = O + 1
	goto aP
aQ:
	bt = aA + O>>3*20 + O<<1&14
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if dF == 0 {
		goto a0
	}
	goto F
aT:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(bw+Q>>3*20+Q<<1&14))))
	aD = dJ
	goto aU
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(h+bH+bB)+8))
	bI = h + dQ + bG*12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 31320 {
		y = d
		z = e
		Y = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(bI+5))))
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cX
	cY = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_s(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cY
	eR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	dR = Fn2655(m, b+288, b+272)
	a = m.M
	if dR == 0 {
		i = d
		j = e
		goto a
	}
	y = d
	z = e
	Y = I
	goto d
ak:
	bG = aH + 1
	bH = bA
	goto G
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = d
	bF = Fn1627(m, bC, ai, K)
	a = m.M
	if bF == 0 {
		i = d
		j = e
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[8]))
	bG = bF
	bH = dP
	goto G
aC:
	bK = -2147483648
	goto aD
aE:
	aI = 0
	goto aF
k:
	aT = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto w
al:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto k
	}
a1:
	eW = Fn2664(m, Z)
	a = m.M
	aT = eW
	goto w
am:
	c3 = 9221120237041090560
	goto an
l:
	aU = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto A
aw:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto l
	}
a2:
	e5 = Fn2664(m, aa)
	a = m.M
	aU = e5
	goto A
ax:
	c9 = 9221120237041090560
	goto ay
x:
	ee = *(*int32)(unsafe.Add(a, _consts[34]))
	ch = ee + cg*164 + -164
	ci = b + 436
	if ci == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	V = q
	o = f
	p = g
	c = b
	C = aM
	D = aN
	cj = 0
	goto n
av:
	ed = *(*int32)(unsafe.Add(a, _consts[32]))
	cg = ed
	goto x
at:
	U = aP << 1
	goto au
a3:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	fq = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ft
	cp = c + 440
	al = c + 48
	ev = m.G0
	E = ev - 32
	m.G0 = E
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	fE = *(*float64)(unsafe.Add(a, uint32(c+64)))
	v = base.I32_trunc_sat_f64_u(fE)
	W = cq + v
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(W)+32)))
	if ew != 0 {
		goto H
	}
	cr = W + 8
	ac = *(*float64)(unsafe.Add(a, uint32(al)))
	cs = *(*int32)(unsafe.Add(a, uint32(W)+8))
	di = *(*int64)(unsafe.Add(a, uint32(al)+8))
	dj = di + -1
	if 3 < uint64(dj) {
		goto m
	}
	switch base.I32_wrap_i64(dj) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a4
	}
	dk = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(dk) {
		goto a5
	}
	dl = dk
a6:
	aX = dl
I:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(cr))) = dm
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = dm
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+32)) = uint8(ex)
	*(*int64)(unsafe.Add(a, uint32(W))) = aX
	if v == 0 {
		goto h
	}
	ey = 0
	ct = *(*int32)(unsafe.Add(a, _consts[12]))
	if ct == ey {
		goto h
	}
	cu = int32(uint32(v) >> 4)
	if uint32(v) < uint32(ct) {
		goto a7
	}
	ez = *(*int32)(unsafe.Add(a, _consts[13]))
	cv = int32(uint32(v) >> 5)
	cw = ez + cv&134217472 + cv&224
	fv = *(*int64)(unsafe.Add(a, uint32(cw)))
	fw = *(*int64)(unsafe.Add(a, uint32(cw)+16))
	if fv&(int64(1)<<(uint(base.I64_extend_i32_u(cu))%64))&(fw^-1) == 0 {
		goto a8
	}
a7:
	eA = *(*int32)(unsafe.Add(a, _consts[14]))
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(v)>>9)))) = uint8(eB)
a8:
	eC = *(*int32)(unsafe.Add(a, _consts[7]))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(eC+cu))))
	if cx == 32 {
		goto h
	}
	if cx == 246 {
		goto h
	}
	Fn2587(m, v, 32)
	a = m.M
h:
	if cs == 0 {
		goto H
	}
	aQ = cs
a9:
	cy = cq + aQ
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	*(*int32)(unsafe.Add(a, uint32(cy)+24)) = 0
	fx = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fy
	Fn1230(m, E+16, aQ, E)
	a = m.M
	if cz != 0 {
		aQ = cz
		goto a9
	}
H:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(cp))) = dn
	m.G0 = E + 32
	w = V
	G = c
	goto c
V:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = D
	fm = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = fn
	fo = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fo
	fp = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fp
	Fn1163(m, c+472, c+128, c+112)
	a = m.M
	w = V
	G = c
	goto c
i:
	aW = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto t
X:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto i
	}
ba:
	fj = Fn2664(m, ab)
	a = m.M
	aW = fj
	goto t
Y:
	dg = 9221120237041090560
	goto Z
m:
	aX = di<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto I
a4:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto m
	}
bb:
	fu = Fn2664(m, ac)
	a = m.M
	aX = fu
	goto I
a5:
	dl = 9221120237041090560
	goto a6
T:
	cD = int32(fz)
	m.G0 = F
	cE = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = F + 436
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cG == 0 {
		goto J
	}
	if cF == 0 {
		goto J
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eE == cF {
		goto bc
	}
	aS = 0
bd:
	if aS != 0 {
		eF = *(*int32)(unsafe.Add(a, uint32(F)+764))
		eG = *(*int32)(unsafe.Add(a, uint32(F)+760))
		q = cA
		f = cB
		g = cC
		b = F
		a1 = aS
		l = eG
		n = eF
		a2 = cE
		goto K
	}
	Fn21(m, aR, cE)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aS = cG
	goto bd
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, cI, cJ, cK, cL, aN, X, cM, cN, aO, aP, Y, aQ, Z, aR int64
	var aS, E, aT, aU, aV, cO, t, cP, cQ, aW, aa, cR, cS, aX, aY, ab int64
	var aZ, ac, a0, a1, F, a2, a3, a4, cT, cU, cV, a5, ad, cW, cX, a6 int64
	var a7, ae, a8, af, a9, ba, G, bb, bc, bd, cY, be, bf, bg, bh, ag int64
	var bi, bj, bk, cZ, c0, c1, H, bl, c2, c3, c4, c5, c6, bm, i, bn int64
	var bo, bp, bq, br, bs, c7, c8, c9, bt, bu, da, db, dc, dd, k, bv int64
	var de, bw, bx, df, dg, dh, di, by, bz, bA, dj, dk, dl, bB, bC, bD int64
	var dm, dn, do, bE, bF, bG, dp, dq, dr, u, ds, dt, du, dv int64
	var dw, b, e, dx, dy, bH, dz, bI, dA, dB, dC, l, v, dD, dE, dF int32
	var ah, dG, I, ai, n, dH, dI, dJ, dK, dL, J, dM, dN, dO, dP, dQ int32
	var aj, dR, dS, c, bJ, ak, bK, dT, K, dU, bL, al, bM, am, bN, dV int32
	var dW, bO, bP, bQ, bR, L, an, bS, dX, N, dY, dZ, d0, d1, d2, bT int32
	var bU, ao, ap, aq, d3, o, w, d4, d5, d6, ar, d7, O, as, p, d8 int32
	var d9, ea, eb, ec, at, ed, ee, ef, eg, bV, P, au, q, eh, ei, ej int32
	var ek, el, r, x, em, en, eo, av, ep, Q, aw, s, eq, er, es, et int32
	var eu, ax, ev, ew, ex, ey, y, bW, z, ez, bX, eA, bY, bZ, j, b0 int32
	var R, eB, eC, eD, b1, eE, eF, b2, eG, eH, b3, eI, eJ, b4, b5, ay int32
	var S, eK, eL, b6, eM, b7, eN, b8, b9, ca, az, T, eO, eP, eQ, h int32
	var A, cb, cc, cd, eR, eS, ce, aA, cf, eT, eU, cg, eV, aB, ch, ci int32
	var B, cj, ck, cl, cm, eW, cn, eX, eY, eZ, e0, co, e1, e2, C, aC int32
	var e3, d, cp, e4, cq, aD, e5, e6, e7, e8, e9, fa, cr, cs, ct, aE int32
	var U, fb, fc, fd, V, aF, cu, cv, cw, fe, ff, cx, fg, cy, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, cz, cA, fr, aG, aH, cB, fs, ft int32
	var fu, aI, aJ, cC, cD, aK, cE, fv, cF, cG, cH, fw int32
	var fx, fy, fz, aL, f, W, fA, fB, fC, fD, fE, aM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dE, dM, dP, d0, d5, ed, eg, en, ev, ey, eB, eR, fm, fs
	g = 0
	dw = m.G0
	b = dw - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(D)
	if e != 7 {
		goto y
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
c:
	m.G0 = b + 656
	return
y:
	if e < 6 {
		goto z
	}
	if e != 72 {
		goto j
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	fx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(fx))+12))
	if bH == dx {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bH)
	goto c
z:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto c
j:
	dz = 0
	bI = *(*int32)(unsafe.Add(a, _consts[122]))
	if bI == dz {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, _consts[2]))
	c = dA
	bJ = bI
B:
	ak = *(*int32)(unsafe.Add(a, _consts[123]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	if bK < 1 {
		K = ak
		goto k
	}
	if ak != 0 {
		K = ak
		goto k
	}
	Fn1553(m, b+640)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[123]))
	K = dT
k:
	if K != 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, _consts[122]))
	ao = dU
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c+ao)+4))
	if bK < ap {
		goto m
	}
	aq = ap << 5
	if uint32(aq) < 8192 {
		goto D
	}
	d3 = m.G0
	o = d3 - 32
	m.G0 = o
	w = aq | 8
n:
	d4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d4 != 0 {
		goto E
	}
	Fn2566(m)
	a = m.M
	goto n
A:
	dB = 0
	dC = m.G0
	l = dC - 32
	m.G0 = l
	v = 16384
o:
	dD = *(*int32)(unsafe.Add(a, _consts[12]))
	if dD != 0 {
		goto F
	}
	Fn2566(m)
	a = m.M
	goto o
G:
	*(*int32)(unsafe.Add(a, _consts[122])) = J
	dQ = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(J+aj))) = dQ
	dR = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(aj+dR)+4)) = 1023
	dS = *(*int32)(unsafe.Add(a, _consts[122]))
	c = aj
	bJ = dS
	goto B
H:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dN
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	cO = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cO) >> 20)
	dO = *(*int32)(unsafe.Add(a, _consts[74]))
	dP = Fn2536(m, dO, 33561962, l)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))) = n + I
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	dJ = -2
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(n)>>4)))) = uint8(dJ)
	if I == 0 {
		J = n
		goto f
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, dL+n, dK, I)
	J = n
	goto f
F:
	dE = 0
	cK = *(*int64)(unsafe.Add(a, _consts[75]))
	cL = *(*int64)(unsafe.Add(a, _consts[76]))
	aN = cK + cL
	X = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	cM = *(*int64)(unsafe.Add(a, _consts[78]))
	if cM < 51 {
		Z = X
		goto J
	}
	cN = *(*int64)(unsafe.Add(a, _consts[79]))
	aO = cN << 1
	aP = 134217728
	if aO < aP {
		goto K
	}
	Y = aP
L:
	if X < Y {
		goto M
	}
	aQ = X
N:
	Z = aQ
J:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(aS) < uint64(aR) {
		goto O
	}
	E = 0
P:
	aT = 1048576
	if uint64(aT) < uint64(E) {
		goto Q
	}
	aU = aT
R:
	if uint64(E) < uint64(Z) {
		goto S
	}
	aV = Z
T:
	if aN < aV {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, aN)
	a = m.M
U:
	if uint32(v) < 8193 {
		goto V
	}
	dF = Fn2586(m, v, dB)
	a = m.M
	J = dF
	goto f
K:
	Y = aO
	goto L
M:
	aQ = Y
	goto N
O:
	E = int64(uint64(aR-aS) >> 2)
	goto P
Q:
	aU = E
	goto R
S:
	aV = aU
	goto T
V:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[71]))))
	dG = Fn2584(m, ah)
	a = m.M
	if dG == 0 {
		goto H
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[4]))))
	ai = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	dH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if uint32(dH) <= uint32(n) {
		v = I
		goto o
	}
	goto I
C:
	bL = *(*int32)(unsafe.Add(a, _consts[122]))
	fy = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = base.I32_trunc_sat_f64_u(fy)
	bM = 2147483647
	if uint32(al) < uint32(bM) {
		goto W
	}
	am = bM
X:
	bN = (int32(uint32(am)>>16) ^ am) * 2146121005
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[124]))
	bO = (int32(uint32(bN)>>15) ^ e ^ bN) & (dW + -1)
	bP = *(*int32)(unsafe.Add(a, uint32(c+K+bO<<2)))
	if bP == dV {
		ao = bL
		goto l
	}
	bQ = bO
	bR = bP
	L = bL
Y:
	an = c + L + bR<<4
	t = *(*int64)(unsafe.Add(a, uint32(an+-8)))
	if 18444492273895866367 < uint64(t) {
		goto Z
	}
	N = L
	aL = base.F64_reinterpret_i64(t)
p:
	if base.I32_trunc_sat_f64_u(aL) != al {
		goto q
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	if e != dY {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dZ)
	goto c
W:
	am = al
	goto X
aa:
	ao = N
	goto l
Z:
	if t&4398046511104 != 0 {
		bS = b + 640
		*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		dX = *(*int32)(unsafe.Add(a, _consts[122]))
		fz = *(*float64)(unsafe.Add(a, uint32(b)+640))
		N = dX
		aL = fz
		goto p
	}
	N = L
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
q:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[123]))
	d2 = *(*int32)(unsafe.Add(a, _consts[124]))
	bT = (d2 + -1) & (bQ + 1)
	bU = *(*int32)(unsafe.Add(a, uint32(c+d1+bT<<2)))
	if bU != 0 {
		bQ = bT
		bR = bU
		L = N
		goto Y
	}
	goto aa
m:
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	b8 = 7
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[4]))))
	az = b9 * 12
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	eO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	if uint32(eO) <= uint32(T) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5]))) = T + ca
	eP = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(T)>>4)))) = uint8(b8)
	h = T
ac:
	A = c + h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 281474976972800
	cb = h + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto ad
	}
	cd = cc
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cd
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[122]))
	ce = c + eS
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = aA + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	W = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = W
	eT = *(*int32)(unsafe.Add(a, _consts[122]))
	be = D + -1
	if 3 < uint64(be) {
		goto g
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	bf = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bf) {
		goto ag
	}
	bg = bf
ah:
	ag = bg
r:
	B = c + eT + aA<<4 + 8
	*(*int64)(unsafe.Add(a, uint32(B))) = ag
	if -1 < h {
		cl = h
		goto ai
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	cj = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	ck = cj
am:
	cl = ck
ai:
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cl
	cm = int32(uint32(e)>>3) & 28
	eW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[125]))) = int32(int64(eW) | int64(int32(1)<<(uint(e)%32)))
	if e != 6 {
		goto an
	}
	cn = c + base.I32_trunc_sat_f64_u(f)
	eX = *(*int32)(unsafe.Add(a, uint32(cn)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[126]))))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(eY)
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	Fn1353(m, b+640, b+240, b+224, b+208, 2)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<(uint(co)%32))+uint32(_consts[127])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(e1)
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bl = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	Fn1353(m, b+640, b+192, b+176, b+160, co)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
	C = b + 640
	aC = b + 144
	e3 = m.G0
	d = e3 - 48
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if cp == 6 {
		goto ao
	}
	if cp != 33 {
		goto ap
	}
	e4 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	fA = *(*float64)(unsafe.Add(a, uint32(aC)))
	aD = cq + base.I32_trunc_sat_f64_u(fA)
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if e5 == e4 {
		goto aq
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if e6 != 0 {
		goto ar
	}
aq:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bm
d:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	Fn1169(m, C, d)
	a = m.M
s:
	m.G0 = d + 48
	fC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(fC, float64(0)) != 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	cs = 7
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[4]))))
	aE = cr * 12
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	fb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	if uint32(fb) <= uint32(U) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5]))) = U + ct
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(fc+int32(uint32(U)>>4)))) = uint8(cs)
	V = U
at:
	aF = c + V
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 281474976776192
	cu = V + 16
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto au
	}
	cw = cv
av:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cw
	bq = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(V)
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	Fn1353(m, b+640, b+128, b+112, b+96, 8)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bt = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	da = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	Fn1353(m, b+640, b+80, b+64, b+48, 10)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
b:
	fm = base.B2i32(e == 36)
	if e == 36 {
		goto aw
	}
	if e&2147483519 != 67 {
		goto ax
	}
aw:
	fn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(fn)
	bE = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	dp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	Fn1353(m, b+640, b+32, b+16, b, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if e == 36 {
		goto t
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	fq = fp | 1
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(fq)
ax:
	if e != 72 {
		goto t
	}
	cz = 2147483647
	if uint32(h) < uint32(cz) {
		goto ay
	}
	cA = cz
az:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))+12)) = cA
t:
	fr = 0
	aG = *(*int32)(unsafe.Add(a, _consts[123]))
	if aG == fr {
		goto aA
	}
	aH = *(*int32)(unsafe.Add(a, _consts[124]))
	if aA<<2+8 <= aH*3 {
		goto aB
	}
aA:
	Fn1553(m, b+640)
	a = m.M
aC:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto c
e:
	bW = 2147483647
	if uint32(y) < uint32(bW) {
		goto aD
	}
	z = bW
aE:
	ez = 0
	bX = *(*int32)(unsafe.Add(a, _consts[122]))
	eA = *(*int32)(unsafe.Add(a, uint32(c+bX)))
	bY = eA << 4
	if bY < ez {
		b7 = bX
		goto aF
	}
	bZ = int32(uint32(bY) >> 2)
	if uint32(bZ|1) < 3 {
		ay = 0
		goto aG
	}
	j = 0
	b0 = bZ
aH:
	R = c + z + j
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[122]))
	eD = *(*int32)(unsafe.Add(a, uint32(c+(j+eC))))
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	b1 = 4
	eE = *(*int32)(unsafe.Add(a, _consts[122]))
	eF = *(*int32)(unsafe.Add(a, uint32(c+(j+eE)+b1)))
	*(*int32)(unsafe.Add(a, uint32(R+b1))) = eF
	b2 = 8
	eG = *(*int32)(unsafe.Add(a, _consts[122]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+(j+eG)+b2)))
	*(*int32)(unsafe.Add(a, uint32(R+b2))) = eH
	b3 = 12
	eI = *(*int32)(unsafe.Add(a, _consts[122]))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+(j+eI)+b3)))
	*(*int32)(unsafe.Add(a, uint32(R+b3))) = eJ
	b4 = j + 16
	b5 = b0 + -4
	if b5 != 0 {
		j = b4
		b0 = b5
		goto aH
	}
	ay = b4
aG:
	S = 0
aI:
	eK = *(*int32)(unsafe.Add(a, _consts[122]))
	eL = *(*int32)(unsafe.Add(a, uint32(c+ay+(S+eK))))
	*(*int32)(unsafe.Add(a, uint32(c+(ay+z)+S))) = eL
	b6 = S + 4
	if b6 != 8 {
		S = b6
		goto aI
	}
	eM = *(*int32)(unsafe.Add(a, _consts[122]))
	b7 = eM
aF:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(c+b7))) = eN
	*(*int32)(unsafe.Add(a, _consts[122])) = z
	*(*int32)(unsafe.Add(a, uint32(c+z)+4)) = ap << 1
	goto m
D:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>3))+uint32(_consts[128]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[4]))))
	au = bV * 12
	q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	if uint32(eh) <= uint32(q) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5]))) = q + P
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	ek = 254
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(q)>>4)))) = uint8(ek)
	if P == ei {
		y = q
		goto e
	}
	base.MemoryFill(m, c+q, int32(0), P)
	y = q
	goto e
aK:
	y = at
	goto e
aL:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ee
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	cT = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cT) >> 20)
	ef = *(*int32)(unsafe.Add(a, _consts[74]))
	eg = Fn2536(m, ef, 33561962, o)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = o + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5]))) = p + O
	d9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ea = -2
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(p)>>4)))) = uint8(ea)
	if O == 0 {
		at = p
		goto h
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, ec+p, eb, O)
	at = p
	goto h
E:
	d5 = 0
	cP = *(*int64)(unsafe.Add(a, _consts[75]))
	cQ = *(*int64)(unsafe.Add(a, _consts[76]))
	aW = cP + cQ
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	cR = *(*int64)(unsafe.Add(a, _consts[78]))
	if cR < 51 {
		ac = aa
		goto aN
	}
	cS = *(*int64)(unsafe.Add(a, _consts[79]))
	aX = cS << 1
	aY = 134217728
	if aX < aY {
		goto aO
	}
	ab = aY
aP:
	if aa < ab {
		goto aQ
	}
	aZ = aa
aR:
	ac = aZ
aN:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(a1) < uint64(a0) {
		goto aS
	}
	F = 0
aT:
	a2 = 1048576
	if uint64(a2) < uint64(F) {
		goto aU
	}
	a3 = a2
aV:
	if uint64(F) < uint64(ac) {
		goto aW
	}
	a4 = ac
aX:
	if aW < a4 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, aW)
	a = m.M
aY:
	if uint32(w) < 8193 {
		goto aZ
	}
	d6 = Fn2586(m, w, 0)
	a = m.M
	at = d6
	goto h
aO:
	ab = aX
	goto aP
aQ:
	aZ = ab
	goto aR
aS:
	F = int64(uint64(a0-a1) >> 2)
	goto aT
aU:
	a3 = F
	goto aV
aW:
	a4 = a3
	goto aX
aZ:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[71]))))
	d7 = Fn2584(m, ar)
	a = m.M
	if d7 == 0 {
		goto aL
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[4]))))
	as = ar * 12
	p = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	if uint32(d8) <= uint32(p) {
		w = O
		goto n
	}
	goto aM
aJ:
	el = m.G0
	r = el - 32
	m.G0 = r
	x = P
u:
	em = *(*int32)(unsafe.Add(a, _consts[12]))
	if em != 0 {
		goto a0
	}
	Fn2566(m)
	a = m.M
	goto u
a1:
	y = ax
	goto e
a2:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ew
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	cY = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(cY) >> 20)
	ex = *(*int32)(unsafe.Add(a, _consts[74]))
	ey = Fn2536(m, ex, 33561962, r)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = r + 32
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[5]))) = s + Q
	er = *(*int32)(unsafe.Add(a, _consts[7]))
	es = -2
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(s)>>4)))) = uint8(es)
	if Q == 0 {
		ax = s
		goto i
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, eu+s, et, Q)
	ax = s
	goto i
a0:
	en = 0
	cU = *(*int64)(unsafe.Add(a, _consts[75]))
	cV = *(*int64)(unsafe.Add(a, _consts[76]))
	a5 = cU + cV
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	cW = *(*int64)(unsafe.Add(a, _consts[78]))
	if cW < 51 {
		af = ad
		goto a4
	}
	cX = *(*int64)(unsafe.Add(a, _consts[79]))
	a6 = cX << 1
	a7 = 134217728
	if a6 < a7 {
		goto a5
	}
	ae = a7
a6:
	if ad < ae {
		goto a7
	}
	a8 = ad
a8:
	af = a8
a4:
	a9 = 134217728
	ba = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	if uint64(ba) < uint64(a9) {
		goto a9
	}
	G = 0
ba:
	bb = 1048576
	if uint64(bb) < uint64(G) {
		goto bb
	}
	bc = bb
bc:
	if uint64(G) < uint64(af) {
		goto bd
	}
	bd = af
be:
	if a5 < bd {
		goto bf
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn2585(m, a5)
	a = m.M
bf:
	if uint32(x) < 8193 {
		goto bg
	}
	eo = Fn2586(m, x, 0)
	a = m.M
	ax = eo
	goto i
a5:
	ae = a6
	goto a6
a7:
	a8 = ae
	goto a8
a9:
	G = int64(uint64(a9-ba) >> 2)
	goto ba
bb:
	bc = G
	goto bc
bd:
	bd = bc
	goto be
bg:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[71]))))
	ep = Fn2584(m, av)
	a = m.M
	if ep == 0 {
		goto a2
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[4]))))
	aw = av * 12
	s = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[5])))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[6])))
	if uint32(eq) <= uint32(s) {
		x = Q
		goto u
	}
	goto a3
aD:
	z = y
	goto aE
ab:
	eQ = Fn2564(m, ca, b8)
	a = m.M
	h = eQ
	goto ac
ad:
	cd = cb
	goto ae
g:
	ag = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
bh:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bi:
	ag = base.I64_extend_i32_u(ci) | -2212217395085312
	goto r
ag:
	bg = 9221120237041090560
	goto ah
v:
	eU = 0
	cg = Fn2542(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = cg + eV
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(f, float64(0))
	if uint64(bh) < 4294967296 {
		goto bj
	}
	ch = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ch
	ci = cg
	goto bi
bj:
	ch = 1
	goto bk
aj:
	cj = -2147483648
	goto ak
al:
	ck = 0
	goto am
an:
	if 8 < uint32(e+-40) {
		goto bl
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	if 18444492273895866367 < uint64(k) {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	if base.I32_wrap_i64(bv) != 0 {
		goto bn
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(fD) == 0 {
		goto b
	}
bn:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	Fn1353(m, b+640, b+288, b+272, b+256, 10)
	a = m.M
	fg = m.ExcPending
	if fg == 0 {
		goto b
	}
a:
	return
ao:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	fB = *(*float64)(unsafe.Add(a, uint32(aC)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(fB))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[26]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(fa)>>4) & 1)
	goto s
ap:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto s
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i = *(*int64)(unsafe.Add(a, uint32(cq+e7)))
	if i == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn2543(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
as:
	fd = Fn2564(m, ct, cs)
	a = m.M
	V = fd
	goto at
au:
	cw = cu
	goto av
bl:
	if e != 9 {
		goto bo
	}
	cy = c + base.I32_trunc_sat_f64_u(f)
	fh = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(fh)
	by = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	dl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	Fn1353(m, b+640, b+336, b+320, b+304, 8)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+20)) = uint8(fj)
	goto b
bm:
	if k&4398046511104 != 0 {
		cx = b + 640
		*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
bo:
	if e != 72 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(fk)
	bB = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	dm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	do = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	Fn1353(m, b+640, b+384, b+368, b+352, 8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
ay:
	cA = h
	goto az
aB:
	u = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18444492273895866367 < uint64(u) {
		goto bp
	}
	aI = aG
	aJ = aH
	aM = base.F64_reinterpret_i64(u)
x:
	cC = base.I32_trunc_sat_f64_u(aM)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bq
	}
	aK = cD
br:
	cE = (int32(uint32(aK)>>16) ^ aK) * 2146121005
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	cF = int32(uint32(cE)>>15) ^ fv ^ cE
bs:
	cG = cF & (aJ + -1)
	cH = c + aI + cG<<2
	fw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fw != 0 {
		cF = cG + 1
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = cf
	goto aC
bp:
	if u&4398046511104 != 0 {
		cB = b + 640
		*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		fs = 0
		ft = *(*int32)(unsafe.Add(a, _consts[123]))
		fu = *(*int32)(unsafe.Add(a, _consts[124]))
		fE = *(*float64)(unsafe.Add(a, uint32(b)+640))
		aI = ft
		aJ = fu
		aM = fE
		goto x
	}
	aI = aG
	aJ = aH
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto x
bq:
	aK = cC
	goto br
}
func Fn1378(m *base.Module) int32 {
	b := m.M
	var aN, a, r, aO, s, t, u, p, d, aP, aQ, aR, c, q, v, w int32
	var x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, y int32
	var z, A, B, C, D, e, be, E, F, G, H, bf, bg, I, J, K int64
	var L, f, bh, bi, N, O, P, Q, g, bj, bk, R, S, T, U, h int64
	var bl, bm, V, W, X, Y, i, bn, bo, Z, aa, ab, ac, j, bp, bq int64
	var ad, ae, af, ag, k, br, bs, ah, ai, aj, ak, l, bt, bu, al, am int64
	var an, ao, n, bv, bw, ap, aq, ar, as, o, bx, by, at, au, av, aw int64
	var bz, bA, ax, ay, az, aA, bB, bC, aB, aC, aD, aE, bD, bE, aF, aG int64
	var bF, bG, bH, bI, aH, aI, bJ, bK, bL, bM, aJ, aK, bN, bO, bP, bQ int64
	var aL, aM, bR, bS, bT, bU int64
	_ = ba
	aN = m.G0
	a = aN - 1744
	m.G0 = a
	r = *(*int32)(unsafe.Add(b, _consts[129]))
	if r != 0 {
		y = r
		goto b
	}
	aO = *(*int32)(unsafe.Add(b, _consts[2]))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[130])))
	t = 7
	u = int32(*(*uint16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[4]))))
	p = s * 12
	d = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[5])))
	aP = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[6])))
	if uint32(aP) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[5]))) = d + u
	aQ = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*uint8)(unsafe.Add(b, uint32(aQ+int32(uint32(d)>>4)))) = uint8(t)
	c = d
d:
	q = aO + c
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 281474978283520
	v = c + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto e
	}
	x = w
f:
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(b, _consts[129])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(c)
	z = 4674750706861735936
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = z
	A = 4678891467651940352
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = A
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = D
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = D
	be = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	Fn1566(m, a+1664, a+1008, a+992, a+976, a+960, 3)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = 4676104205675528192
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = F
	G = 4678889268628684800
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bg
	Fn1353(m, a+1664, a+944, a+928, a+912, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	I = 4674752905884991488
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = J
	K = 4678884870582173696
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = L
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bi
	Fn1566(m, a+1664, a+896, a+880, a+864, a+848, 3)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	N = 4675298263652368384
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = O
	P = 4678885970093801472
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Q
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bk
	Fn1566(m, a+1664, a+832, a+816, a+800, a+784, 3)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = 4675300462675623936
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = S
	T = 4678888169117057024
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = U
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = h
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bm
	Fn1566(m, a+1664, a+768, a+752, a+736, a+720, 3)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = 4675302661698879488
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = W
	X = 4678890368140312576
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Y
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bo
	Fn1566(m, a+1664, a+704, a+688, a+672, a+656, 3)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = 4675304860722135040
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aa
	ab = 4678882671558918144
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bq
	Fn1566(m, a+1664, a+640, a+624, a+608, a+592, 3)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ad = 4675307059745390592
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ae
	af = 4678895865698451456
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ag
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	br = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bs
	Fn1566(m, a+1664, a+576, a+560, a+544, a+528, 3)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ah = 4675311457791901696
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ai
	aj = 4678892567163568128
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ak
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bu
	Fn1566(m, a+1664, a+512, a+496, a+480, a+464, 3)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	al = 4675296064629112832
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	an = 4678887069605429248
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ao
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bw
	Fn1566(m, a+1664, a+448, a+432, a+416, a+400, 3)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = 4675309258768646144
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aq
	ar = 4678896965210079232
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = as
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = by
	Fn1566(m, a+1664, a+384, a+368, a+352, a+336, 3)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	at = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = au
	av = 4678894766186823680
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bA
	Fn1353(m, a+1664, a+320, a+304, a+288, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ax = 4674204249582731264
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ay
	az = 4678883771070545920
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bC
	Fn1353(m, a+1664, a+272, a+256, a+240, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aB = 4676107504210411520
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aC
	aD = 4678893666675195904
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aE
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bE
	Fn1353(m, a+1664, a+224, a+208, a+192, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aF = 4678879373024034816
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aG
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bG
	bH = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bH
	bI = *(*int64)(unsafe.Add(b, _consts[132]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bI
	Fn1353(m, a+1664, a+176, a+160, a+144, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aH = 4678880472535662592
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bK
	bL = *(*int64)(unsafe.Add(b, _consts[133]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bL
	bM = *(*int64)(unsafe.Add(b, _consts[134]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bM
	Fn1353(m, a+1664, a+128, a+112, a+96, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aJ = 4678881572047290368
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aK
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bO
	bP = *(*int64)(unsafe.Add(b, _consts[135]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bP
	bQ = *(*int64)(unsafe.Add(b, _consts[136]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bQ
	Fn1353(m, a+1664, a+80, a+64, a+48, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4625196817309499392
	a9 = *(*int32)(unsafe.Add(b, _consts[137]))
	if a9 != 0 {
		goto g
	}
	ba = Fn1377(m)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aL
	aM = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aM
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bU
	*(*int64)(unsafe.Add(b, uint32(a))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aL
	Fn1353(m, a+1664, a+32, a+16, a, 10)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[129]))
	y = bd
b:
	m.G0 = a + 1744
	return y
c:
	aR = Fn2564(m, u, t)
	b = m.M
	c = aR
	goto d
e:
	x = v
	goto f
a:
	return 0
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, aU, b, W, d, e, f, g, h, i, w, X, G, Y, aV, aW int32
	var aX, aY, H, Z, aZ, a0, aa, I, D, ab, ac, a1, c, B, a2, a3 int32
	var ad, J, l, K, a4, a5, L, a6, a7, a8, ae, a9, ba, af, bb, bc int32
	var N, ag, p, q, n, r, s, t, u, O, ah, bd, be, bf, bg, ai int32
	var bh, bi, aj, ak, bj, bk, al, P, Q, C, am, bl, bm, an, bn, ao int32
	var bo, ap, aq, bp, bq, br, bs, bt, bu, bv, bw, ar, as, R, at, au int32
	var bx, S, by, bz, bA, bB, bC, bD, bE, bF int32
	var j, bG, bH, bI, T, av, aw, ax, ay, az, aA, x, aB, bJ, aC, aD float64
	var aE, E, aF, o, aG, aH, bK float64
	var k, bL, bM, aI, aJ, aK, bN, bO, bP, bQ, bR, bS, aL, bT, bU, bV int64
	var bW, aM, U, aN, bX, bY, bZ, b0, b1, y, z, aO, aP, aQ, aR, V int64
	var b2, b3, b4, b5, b6, A, aS, b7, b8, aT, b9, ca, cb, cc, F, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv int64
	_, _, _, _, _ = bi, bk, bl, bq, bs
	v = 0
	aU = m.G0
	b = aU - 576
	m.G0 = b
	W = -1
	j = float64(0)
	d = v
	e = v
	f = v
	g = v
	h = v
	i = v
	w = v
	X = v
t:
	if W != 1 {
		goto u
	}
	ag = 1
	aF = j
	p = d
	q = e
	n = f
	r = g
	s = h
	t = i
	u = w
v:
	O = ag
	o = aF
	ah = X
j:
	switch O {
	case 0:
		goto w
	default:
	}
	if ah != 0 {
		goto x
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	*(*int64)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	cf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	Fn2500(m, b+296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = br + -1
	cl = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	O = 0
	o = base.F64_add(o, float64(1))
	goto j
b:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	m.G0 = b + 576
	return
k:
	goto y
a:
	bw = int32(m.ExcTag)
	ct = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bw == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
c:
	N = l + J
	ag = 0
	aF = E
	p = b + 432
	q = b + 400
	n = b + 320
	r = N + 4
	s = N + 8
	t = N
	u = l
	goto v
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	if 1 < uint64(V+-1) {
		goto B
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto l
	}
	E = float64(1)
	goto c
f:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	goto d
e:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	E = float64(0)
	goto c
m:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	goto e
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G&-129 == 67 {
		goto n
	}
	if G < 6 {
		goto n
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = 0
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bG) == Y) == Y {
		goto C
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn2562(m, 42, 40960)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 6 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	Fn1512(m, b+472, b+240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn2562(m, 42, 41000)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
D:
	bH = *(*float64)(unsafe.Add(a, uint32(l3)))
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	if H&-129 == 67 {
		goto o
	}
	if H < 6 {
		goto o
	}
	Z = 0
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bI) == Z) == Z {
		goto E
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn2562(m, 42, 41048)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
E:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	aK = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	Fn1266(m, b+520, b+224, b+208, 1083501751)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	aa = b + 488
	I = b + 192
	D = b + 176
	ab = 1
	ac = 0
	aL = 0
	a1 = m.G0
	c = a1 - 96
	m.G0 = c
	B = Fn2633(m, ac, 6)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bU
	Fn2639(m, B, ac, c+48)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bW
	Fn2639(m, B, ab, c+32)
	a = m.M
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM
	Fn2639(m, B, 2, c+16)
	a = m.M
	U = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	T = *(*float64)(unsafe.Add(a, uint32(D)))
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	switch a2 + -53 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		x = float64(0)
	}
g:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_s(x)
I:
	if ad&1 != 0 {
		goto J
	}
	aB = base.F64_convert_i32_s(ab)
K:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aB
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	bX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = bX
	Fn2639(m, B, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(B)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 72
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+488))
	J = base.I32_trunc_sat_f64_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(J)
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	K = l + base.I32_trunc_sat_f64_u(bH)
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	bY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	Fn1072(m, b+360, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	L = l + J
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(a6) < 3 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(a7) <= 2 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y = *(*int64)(unsafe.Add(a, uint32(l+a8)+16))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	goto d
F:
	if base.I32_trunc_sat_f64_u(T) == 58944 {
		goto N
	}
	az = float64(0)
O:
	if U == 6 {
		goto P
	}
	aA = float64(0)
Q:
	x = aA
	goto g
H:
	if base.I32_trunc_sat_f64_u(T) == 59048 {
		goto R
	}
	ax = float64(0)
S:
	if U == 6 {
		goto T
	}
	ay = float64(0)
U:
	x = ay
	goto g
G:
	if base.I32_trunc_sat_f64_u(T) == 59032 {
		goto V
	}
	av = float64(0)
W:
	if U == 6 {
		goto X
	}
	aw = float64(0)
Y:
	x = aw
	goto g
V:
	av = float64(1)
	goto W
X:
	aw = av
	goto Y
R:
	ax = float64(1)
	goto S
T:
	ay = ax
	goto U
N:
	az = float64(1)
	goto O
P:
	aA = az
	goto Q
p:
	a3 = Fn2551(m, x)
	a = m.M
	ad = a3
	goto I
J:
	aB = float64(4)
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if a9 == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = *(*int64)(unsafe.Add(a, uint32(l+ba)))
	if z == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(z) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	goto e
M:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		ae = b + 344
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto d
Z:
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		af = b + 328
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	Fn2562(m, 42, 45512)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
B:
	aE = float64(1)
	if V == 0 {
		E = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	bb = Fn2548(m, b+144)
	a = m.M
	if bb == 0 {
		E = aE
		goto c
	}
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	Fn1072(m, b+408, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(be) < 3 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bf) <= 2 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int64)(unsafe.Add(a, uint32(u+bg)+16))
	if A != 0 {
		goto aa
	}
q:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	aT = *(*int64)(unsafe.Add(a, uint32(p)))
	if 1 < uint64(aT+-1) {
		goto ab
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto i
	}
	goto k
aa:
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(n))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
		goto h
	}
	if A&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
		ai = b + 312
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto h
i:
	bi = 0
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ak
	bj = *(*int32)(unsafe.Add(a, _consts[33]))
	if aj < bj {
		ao = ak
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	bk = 0
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	P = *(*int32)(unsafe.Add(a, _consts[33]))
	if al <= P {
		am = P
		goto ac
	}
	Q = P
ad:
	if Q != 0 {
		goto ae
	}
	C = 8
af:
	if C < al {
		Q = C
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = C
	am = C
ac:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[34]))
	an = Fn942(m, bm, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = an
	if an != 0 {
		goto ag
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aT == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	bh = Fn2548(m, b)
	a = m.M
	if bh != 0 {
		goto k
	}
	goto i
r:
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	ap = bo + ao*164 + -164
	aq = b + 260
	if aq == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	O = 1
	ah = 0
	goto j
ag:
	bn = *(*int32)(unsafe.Add(a, _consts[32]))
	ao = bn
	goto r
ae:
	C = Q << 1
	goto af
ah:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bt + -1
	cn = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	Fn1515(m, b+264, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	Fn2560(m, b+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
z:
	ar = int32(ct)
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	R = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = b + 260
	au = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if au == 0 {
		goto s
	}
	if at == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if bx == at {
		goto ai
	}
	S = 0
aj:
	if S != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(b)+572))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+568))
		bA = *(*int32)(unsafe.Add(a, uint32(b)+564))
		bB = *(*int32)(unsafe.Add(a, uint32(b)+560))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+556))
		bD = *(*int32)(unsafe.Add(a, uint32(b)+552))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+548))
		bK = *(*float64)(unsafe.Add(a, uint32(b)+536))
		W = S
		j = bK
		d = bE
		e = bD
		f = bC
		g = bB
		h = bA
		i = bz
		w = by
		X = as
		goto t
	}
	Fn21(m, R, as)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	S = au
	goto aj
}
