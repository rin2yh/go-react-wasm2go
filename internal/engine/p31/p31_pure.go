package p31

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p30"
	"math"
	"unsafe"
)

func Fn72(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, a3, R, S, T, a4, U, w, a5, a6, a7 int32
	var x, a8, a9, ba, bb, V, bc, bd, be, bf, W, bg, bh, bi, bj, bk int32
	var bl, X, Y, Z, bm, bn, bo, aa, bp, bq, br, bs, ab, bt, bu, bv int32
	var bw, ac, ad, ae, bx, by, bz, bA, af, bB, bC, bD, ag, ah, bE, bF int32
	var bG, bH, bI, bJ, bK, ai, bL, bM, bN, aj, ak, bO, bP, bQ, bR, bS int32
	var c, y, bT, bU, bV, bW, bX, bY, bZ, B, b0, b1, al, am, d, n int64
	var an, b2, b3, b4, b5, b6, D, b7, b8, r, e, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, ao, ap, cB, cC, aq, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, g, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, h, cX, cY, cZ, c0, ar, c1, c2, as, c3, c4, c5, at, c6 int64
	var c7, c8, c9, da, db, dc, i, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, z, A, E, dn, do, dp, dq, dr, F, ds, dt, du, dv, au, av int64
	var dw, dx, j, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var G, dL, dM, dN, dO, H, dP, dQ, dR, dS, aw, ax, dT, dU, k, l int64
	var dV, dW, ay, dX, dY, az int64
	var s, aA, t, aB, I, aC, aD, C, aE, J, o, dZ, u, aF, K, aG float64
	var v, aH, L, aI, aJ, aK, d0, p, aL, N, aM, aN, aO, O, aP, aQ float64
	var aR, d1, q, aS, P, aT, aU, aV, Q, aW, aX float64
	_ = a8
	aY = m.G0
	b = aY - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+1568)) < 131073 {
		goto g
	}
	Fn947(m, b+1568)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	c = 0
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
	s = *(*float64)(unsafe.Add(a, uint32(l9)))
	y = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = s
	if 1 < uint64(y+-1) {
		goto s
	}
	aA = float64(0)
	if base.F64_gt(s, aA)|base.F64_lt(s, aA) == 1 {
		goto h
	}
	C = s
	B = y
e:
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l9))) = C
	b0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b1
	Fn2675(m, b+3616, b+1136, 87720, 1259360)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	al = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = al
	*(*float64)(unsafe.Add(a, uint32(l6))) = aE
	if base.I32_wrap_i64(al) != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto u
	}
t:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = U + 615
	am = 0
	d = am
	n = am
i:
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = an
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b2
	if base.I32_wrap_i64(an) != 9 {
		goto v
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b4
	Fn1083(m, b+3616, b+1104)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
w:
	J = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	D = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = J
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	Fn2675(m, b+3616, b+1088, 87664, 1259504)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	r = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if r == 1 {
		goto x
	}
	x = base.I32_trunc_sat_f64_u(o)
	a8 = base.B2i32(r&4294967295 != 1)
	if r&4294967295 != 1 {
		goto y
	}
	if base.B2i32(x == 0)|base.B2i32(x&-5 == 11) != 0 {
		goto d
	}
y:
	if r&4294967295 != 1 {
		goto z
	}
	if x == 23 {
		k = d
		l = n
		goto b
	}
z:
	if r&4294967295 != 1 {
		goto A
	}
	if x == 22 {
		goto j
	}
A:
	if r&4294967295 != 1 {
		goto f
	}
	if x != 24 {
		goto f
	}
B:
	if d != 6 {
		bI = 0
		bJ = Fn2544(m, bI, 6)
		a = m.M
		bK = *(*int32)(unsafe.Add(a, _consts[2]))
		ai = bJ + bK
		*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(ai))) = w
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	dA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dJ
	Fn72(m, b+3616, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dK
	G = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	if 1 < uint64(G+-1) {
		goto C
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l9)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto k
	}
l:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = aV
	if uint64(H+-1) < 2 {
		Q = aV
		goto m
	}
	if H == 0 {
		goto c
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	bO = Fn2550(m, b+64)
	a = m.M
	if bO != 0 {
		goto n
	}
c:
	k = 6
	l = n
b:
	dV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn2675(m, b+3616, b, 87688, 1260008)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ay
	*(*float64)(unsafe.Add(a, uint32(l6))) = aX
	if base.I32_wrap_i64(ay) != 7 {
		d = k
		n = l
		goto i
	}
	if base.I32_trunc_sat_f64_u(aX) != 0 {
		d = k
		n = l
		goto i
	}
u:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS == 0 {
		goto D
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
E:
	m.G0 = b + 3632
	return
a:
	return
h:
	bV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bW
	Fn2675(m, b+1552, b+1168, 87888, 1259288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if bX == 1 {
		R = b + 1552
		goto F
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bZ
	Fn1126(m, b+3616, b+1152)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	R = b + 3616
F:
	t = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
H:
	if T&10256 != 0 {
		goto I
	}
	aD = float64(0)
J:
	C = aD
	B = 2
	goto e
s:
	if y == 0 {
		C = s
		B = 0
		goto e
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bU
	a1 = Fn2550(m, b+1184)
	a = m.M
	if a1 == 0 {
		C = s
		B = y
		goto e
	}
	goto h
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		S = 0
		goto K
	}
	aB = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), aB)), t)
	if base.F64_lt(I, float64(0)) != 0 {
		goto L
	}
	aC = I
M:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
K:
	T = S
	goto H
L:
	aC = base.F64_add(I, aB)
	goto M
I:
	aD = float64(1)
	goto J
v:
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b6
	Fn2675(m, b+3616, b+1120, 32888, 1259432)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto w
j:
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	Fn2675(m, b+3616, b+928, 87736, 1259576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ao
	cB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cC
	Fn2675(m, b+3616, b+912, 87816, 1259648)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aq
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cD
	if base.I32_wrap_i64(aq) != 7 {
		goto N
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(dZ) == 0 {
		goto O
	}
N:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cF
	Fn2675(m, b+1472, b+896, 90536, 1259720)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if cG == 1 {
		X = b + 1472
		goto P
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cI
	Fn1126(m, b+3616, b+880)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	X = b + 3616
P:
	u = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
R:
	if Z&2 == 0 {
		goto S
	}
	if d != 6 {
		bm = 0
		bn = Fn2544(m, bm, 6)
		a = m.M
		bo = *(*int32)(unsafe.Add(a, _consts[2]))
		aa = bn + bo
		*(*int32)(unsafe.Add(a, uint32(aa)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(aa))) = w
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cU
	Fn72(m, b+1456, b+864, l2, b+848, b+832, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
T:
	z = 6
	A = n
U:
	E = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = E
	dn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dn
	if 1 < uint64(E+-1) {
		goto V
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l9)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto o
	}
p:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	F = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = aO
	if uint64(F+-1) < 2 {
		O = aO
		goto q
	}
	if F == 0 {
		k = z
		l = A
		goto b
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dt
	bF = Fn2550(m, b+416)
	a = m.M
	if bF != 0 {
		goto r
	}
	k = z
	l = A
	goto b
d:
	if d != 6 {
		bd = 0
		be = Fn2544(m, bd, 6)
		a = m.M
		bf = *(*int32)(unsafe.Add(a, _consts[2]))
		W = be + bf
		*(*int32)(unsafe.Add(a, uint32(W)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(W))) = w
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	Fn72(m, b+3616, b+1072, l2, b+1056, b+1040, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cy
	Fn893(m, b+3616, l2, float64(8), b+944)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
f:
	if d != 6 {
		a9 = 0
		ba = Fn2544(m, a9, 6)
		a = m.M
		bb = *(*int32)(unsafe.Add(a, _consts[2]))
		V = ba + bb
		*(*int32)(unsafe.Add(a, uint32(V)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(V))) = w
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	Fn72(m, b+3616, b+352, l2, b+336, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
x:
	if base.F64_eq(o, float64(15)) != 0 {
		goto d
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(o, float64(11)) != 0 {
		goto d
	}
	if base.F64_eq(o, float64(23)) != 0 {
		k = d
		l = n
		goto b
	}
	if base.F64_eq(o, float64(22)) != 0 {
		goto j
	}
	if base.F64_eq(o, float64(24)) != 0 {
		goto B
	}
	goto f
r:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dv
	Fn2675(m, b+3616, b+400, 87704, 1259864)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dx
	Fn67(m, b+3616, l2, b+384, b+368)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	k = z
	l = A
	goto b
q:
	aP = float64(0)
	if base.F64_gt(O, aP)|base.F64_lt(O, aP) != 1 {
		k = z
		l = A
		goto b
	}
	goto r
W:
	Fn2564(m, 42, 67664)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if bu == 0 {
		goto W
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ar
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c2
	as = 4680957999756345344
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	Fn1267(m, b+1456, b+656, b+640, 1683317157)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if c3 == 1 {
		ac = b + 1456
		goto X
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c5
	Fn1126(m, b+1296, b+624)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ac = b + 1296
X:
	v = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_s(ae | 2)
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c8
	Fn1577(m, b+3616, b+608, 90536, b+592, 1259792, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = da
	if d != 6 {
		by = 0
		bz = Fn2544(m, by, 6)
		a = m.M
		bA = *(*int32)(unsafe.Add(a, _consts[2]))
		af = bz + bA
		*(*int32)(unsafe.Add(a, uint32(af)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(af))) = w
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dc
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dm
	Fn72(m, b+3616, b+576, l2, b+560, b+544, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto T
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		Y = 0
		goto aa
	}
	aF = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), aF)), u)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ab
	}
	aG = K
ac:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
aa:
	Z = Y
	goto R
ab:
	aG = base.F64_add(K, aF)
	goto ac
S:
	if n != 6 {
		bq = 0
		br = Fn2544(m, bq, 6)
		a = m.M
		bs = *(*int32)(unsafe.Add(a, _consts[2]))
		ab = br + bs
		*(*int32)(unsafe.Add(a, uint32(ab)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(ab))) = U + 616
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cW
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c0
	Fn71(m, b+1456, b+736, l2, b+720, b+704, b+688, b+672)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	z = d
	A = 6
	goto U
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ad = 0
		goto ad
	}
	aH = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), aH)), v)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ae
	}
	aI = L
af:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
ad:
	ae = ad
	goto Z
ae:
	aI = base.F64_add(L, aH)
	goto af
o:
	if D == 1 {
		p = J
		goto ag
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dr
	Fn1126(m, b+3616, b+432)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	p = d0
ag:
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	aN = base.F64_convert_i32_u(ah & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aN
	O = aN
	goto q
V:
	if E == 0 {
		goto p
	}
	do = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dp
	bC = Fn2550(m, b+448)
	a = m.M
	if bC == 0 {
		goto p
	}
	goto o
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ag = 0
		goto aj
	}
	aL = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aL)), p)
	if base.F64_lt(N, float64(0)) != 0 {
		goto ak
	}
	aM = N
al:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
aj:
	ah = ag
	goto ai
ak:
	aM = base.F64_add(N, aL)
	goto al
n:
	dR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	Fn2675(m, b+3616, b+48, 87704, 1259936)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	dT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	Fn68(m, b+3616, l2, b+32, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
m:
	aW = float64(0)
	if base.F64_gt(Q, aW)|base.F64_lt(Q, aW) != 1 {
		goto c
	}
	goto n
k:
	if D == 1 {
		q = J
		goto am
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	Fn1126(m, b+3616, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	q = d1
am:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	aU = base.F64_convert_i32_u(ak & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aU
	Q = aU
	goto m
C:
	if G == 0 {
		goto l
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	bM = Fn2550(m, b+96)
	a = m.M
	if bM == 0 {
		goto l
	}
	goto k
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aj = 0
		goto ap
	}
	aS = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aS)), q)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aq
	}
	aT = P
ar:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
ap:
	ak = aj
	goto ao
aq:
	aT = base.F64_add(P, aS)
	goto ar
D:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto E
}
func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bC, b, bD, bE, g, e, z, bF, ap, A, bG, s, aq, bH, bI, ar int32
	var bJ, as, at, bK, bL, B, bM, bN, bO, bP, L, au, k, av, N, bQ int32
	var bR, bS, aw, bT, bU, bV, bW, O, ax, l, ay, P, bX, bY, bZ, az int32
	var b0, b1, b2, b3, Q, aA, n, aB, R, b4, b5, b6, aC, b7, b8, b9 int32
	var ca, aD, t, cb, cc, d, aE, S, cd, ce, cf, aF, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aG, aH, T, C, co, cp, cq, D, U, aI, aJ, V int32
	var E, cr, cs, ct, w, x, aK, cu, aL, cv, W, aM, aN, cw, cx, aO int32
	var cy, cz, cA, cB, aP, cC, aQ, aR, X, F, cD, cE, cF, cG, G, cH int32
	var cI, H, aS, aT, aU, h, cJ, cK, aV, cL, cM, j, cN, y, Y, aW int32
	var Z, cO, cP, cQ, aa, ab, ac, cR, cS, aX, aY, cT, cU, cV, cW int32
	var c, cX, cY, cZ, c0, c1, c2, aZ, c3, c4, a0, a1, c5, c6, c7, c8 int64
	var o, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, a2, a3, dp, a4, dq, dr, ds, dt, du, p, dv, ad, a5, dw, dx int64
	var ae, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, a6, q, dS, af, a7, dT, dU, ag, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, a8, ef, eg, a9, r, ba, bb, eh, ei, ej, ek, el, em, ah, en int64
	var eo, ep, eq, er, es, et, eu, bc, ev, ew, bd, be, bf, bg, bh, I int64
	var bi, ai, J, bj, ex, ey, ez, eA, eB, eC, eD, eE, bk, bl, K, bm int64
	var bn, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bo, bp, eR int64
	var bq, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, br int64
	var aj, ak, al, f, bs, bt, bu, bv, bw, u, e5, bx, e6, am, by, v float64
	var e7, bz, e8, an, e9, fa, bA, bB, fb, fc, fd, i, fe, ff, fg, fh float64
	var fi, ao float64
	bC = m.G0
	b = bC - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bD-(b+1136)) < 131073 {
		goto o
	}
	Fn947(m, b+1136)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
o:
	c = 0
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
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	e = g + l1
	aj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = g + bF
	ak = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(z) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aj
	if A != 1 {
		goto F
	}
	if z&255 != 1 {
		goto b
	}
	if base.F64_eq(ak, aj) != 0 {
		goto f
	}
b:
	al = base.F64_convert_i32_u(l1)
	B = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	f = float64(0)
G:
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aZ
	bs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = bs
	if aZ != 72 {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bs))))
	bu = base.F64_convert_i32_u(bM)
I:
	if base.F64_lt(f, bu) != 0 {
		goto p
	}
g:
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 0 {
		goto J
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
K:
	m.G0 = b + 3216
	return
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = g + s
	bH = 7
	*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[3]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(s)
	bI = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	if ar == bI {
		goto q
	}
	if uint32(s) < uint32(ar) {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	as = int32(uint32(s) >> 5)
	at = bJ + as&134217472 + as&224
	c1 = *(*int64)(unsafe.Add(a, uint32(at)))
	c2 = *(*int64)(unsafe.Add(a, uint32(at)+16))
	if c1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(s)>>4)))%64))&(c2^-1) == 0 {
		goto q
	}
L:
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(s)>>9)))) = uint8(bL)
q:
	goto b
F:
	if A&127 != 67 {
		goto M
	}
	if z&127 == 67 {
		goto N
	}
M:
	if A != z&255 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ak) == base.I32_trunc_sat_f64_u(aj) {
		goto f
	}
	goto b
N:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c0
	bG = Fn2657(m, b+768, b+752)
	a = m.M
	if bG == 0 {
		goto b
	}
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = f
	bv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bv
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(L)
	if L != 72 {
		goto O
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto r
	}
	k = base.I32_trunc_sat_f64_u(f)
P:
	if 2147483646 < uint32(k) {
		goto s
	}
	if base.F64_ne(f, base.F64_convert_i32_u(k)) != 0 {
		goto s
	}
	av = base.I32_trunc_sat_f64_u(bv)
	N = g + av
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bQ) <= uint32(k) {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(bR) <= uint32(k) {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g+bS+k<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = o
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dp
	if base.I32_wrap_i64(a3) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(av)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	dq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	Fn1555(m, b+1040, b+592, k)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
R:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ds
j:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = du
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	u = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(O)
	if O != 72 {
		goto S
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto t
	}
	l = base.I32_trunc_sat_f64_u(u)
T:
	if 2147483646 < uint32(l) {
		goto u
	}
	if base.F64_ne(u, base.F64_convert_i32_u(l)) != 0 {
		goto u
	}
	ay = base.I32_trunc_sat_f64_u(bw)
	P = g + ay
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bX) <= uint32(l) {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bY) <= uint32(l) {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(g+bZ+l<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto U
	}
	am = base.F64_reinterpret_i64(p)
	ae = 1
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = am
k:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dR
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a6
	by = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = f
	v = base.F64_add(f, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(Q)
	if Q != 72 {
		goto V
	}
	if base.F64_gt(v, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto w
	}
	n = base.I32_trunc_sat_f64_u(v)
W:
	if 2147483646 < uint32(n) {
		goto x
	}
	if base.F64_ne(v, base.F64_convert_i32_u(n)) != 0 {
		goto x
	}
	aB = base.I32_trunc_sat_f64_u(by)
	R = g + aB
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(b4) <= uint32(n) {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(b5) <= uint32(n) {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q = *(*int64)(unsafe.Add(a, uint32(g+b6+n<<3)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto X
	}
	an = base.F64_reinterpret_i64(q)
	ag = 1
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = an
l:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ee
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	aD = base.I32_wrap_i64(a8)
	if aD == 6 {
		goto z
	}
	if aD != 33 {
		goto Y
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	t = b + 880
	cb = 0
	cc = m.G0
	d = cc - 48
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	e9 = *(*float64)(unsafe.Add(a, uint32(b+352)))
	S = aE + base.I32_trunc_sat_f64_u(e9)
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if cd == cb {
		goto Z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if ce != 0 {
		goto aa
	}
Z:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a9
e:
	bb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bb
	eh = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eh
	aF = base.I32_wrap_i64(bb)
	if aF == 33 {
		goto ab
	}
	if aF != 6 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665131079630323712
A:
	m.G0 = d + 48
	ek = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = el
	cg = Fn2656(m, b+336, 7648, 8)
	a = m.M
	if cg != 0 {
		goto z
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = al
	em = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = em
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ah
	if 1 < uint64(ah+-1) {
		goto ad
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto m
	}
B:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = es
	Fn817(m, b+864, ci, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ck != 7 {
		goto g
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(fb) != 0 {
		goto g
	}
	ao = f
C:
	f = base.F64_add(ao, float64(3))
	goto G
ae:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	bO = Fn2669(m, b+720, b+704)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != -1 {
		goto g
	}
	goto p
H:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c4
	Fn1737(m, b+3200, b+736)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = bt
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a1
	if a0 != a1 {
		goto ae
	}
	bu = bt
	goto I
h:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a2
	goto i
O:
	if L&127 != 67 {
		goto af
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dg
	Fn1071(m, b+3200, b+656, b+640)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = di
	goto j
r:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ag
	}
	au = 0
ah:
	k = au
	goto P
ag:
	au = -1
	goto ah
s:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	Fn1730(m, b+1056, b+624, b+608)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto j
Q:
	if o&4398046511104 != 0 {
		aw = b + 3200
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
af:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dm
	Fn1730(m, b+3200, b+688, b+672)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = do
	goto j
S:
	if O&127 != 67 {
		goto ai
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dH
	Fn1071(m, b+3200, b+544, b+528)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dJ
	goto k
t:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aj
	}
	ax = 0
ak:
	l = ax
	goto T
aj:
	ax = -1
	goto ak
u:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	Fn1730(m, b+3200, b+512, b+496)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dD
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ay)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	dw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dw
	Fn1555(m, b+3200, b+480, l)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	am = e6
	ae = dx
	goto v
U:
	if p&4398046511104 == 0 {
		goto al
	}
	az = b + 3200
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	bx = e5
	ad = dv
am:
	if base.I32_wrap_i64(ad) != 0 {
		am = bx
		ae = ad
		goto v
	}
	goto c
al:
	bx = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	ad = int64(uint64(p)>>43) & 255
	goto am
ai:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dN
	Fn1730(m, b+3200, b+576, b+560)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dP
	goto k
V:
	if Q&127 != 67 {
		goto an
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d4
	Fn1071(m, b+3200, b+432, b+416)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d6
	goto l
w:
	if base.F64_gt(v, float64(0)) != 0 {
		goto ao
	}
	aA = 0
ap:
	n = aA
	goto W
ao:
	aA = -1
	goto ap
x:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dY
	Fn1730(m, b+3200, b+400, b+384)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d0
	goto l
d:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aB)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	dT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dT
	Fn1555(m, b+3200, b+368, n)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	an = e8
	ag = dU
	goto y
X:
	if q&4398046511104 == 0 {
		goto aq
	}
	aC = b + 3200
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	bz = e7
	af = dS
ar:
	if base.I32_wrap_i64(af) != 0 {
		an = bz
		ag = af
		goto y
	}
	goto d
aq:
	bz = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	af = int64(uint64(q)>>43) & 255
	goto ar
an:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	Fn1730(m, b+3200, b+464, b+448)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ec
	goto l
z:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eu
	Fn164(m, b+992, cl, b+320)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if cn != 7 {
		goto as
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(fc) == 0 {
		ao = f
		goto C
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = al
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bc
	fd = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = fd
	if bc != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	aG = 72
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[9]))))
	T = B * 12
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	if uint32(co) <= uint32(C) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))) = C + aH
	cp = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(C)>>4)))) = uint8(aG)
	D = C
av:
	U = g + D
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	aI = 72
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[9]))))
	V = B * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	cr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	if uint32(cr) <= uint32(E) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10]))) = E + aJ
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(E)>>4)))) = uint8(aI)
	w = E
ax:
	x = g + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	aK = b + 224
	i = *(*float64)(unsafe.Add(a, uint32(aK)))
	bd = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto n
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ay
	}
	bf = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bf) {
		goto az
	}
	bg = bf
aA:
	I = bg
D:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = cx + w
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	if I == 0 {
		goto aB
	}
	bi = I
aC:
	*(*int64)(unsafe.Add(a, uint32(aO+cw)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	ai = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(D)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	eB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	eC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eC
	Fn1182(m, b+3200, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eE
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = al
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eM
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	Fn2675(m, b+976, b+128, 73784, 1188080)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eP
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aP = b + 944
	cC = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[9]))))
	X = aQ * 12
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	cD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	if uint32(cD) <= uint32(F) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = F + aR
	cE = *(*int32)(unsafe.Add(a, _consts[12]))
	cF = 7
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(F)>>4)))) = uint8(cF)
	G = F
aF:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(G)
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	H = cI + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(cC)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cH)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	aS = G + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto aG
	}
	aU = aT
aH:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aU
	fh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	h = g + base.I32_trunc_sat_f64_u(fh)
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(eQ)
	cJ = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ff
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	fi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fg
	cK = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cK)
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if aV != 0 {
		goto aI
	}
	cL = 0
	cM = m.G0
	j = cM - 32
	m.G0 = j
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[15])))
	Y = Fn2635(m, y, y)
	a = m.M
	aW = y << 3
	if aW == cL {
		goto aJ
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = *(*int32)(unsafe.Add(a, uint32(Z+Y)+4))
	base.MemoryCopy(m, Z+cO, Z+96960, aW)
aJ:
	if y < 1 {
		goto aK
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = 96960
	ab = cP
	ac = cQ
aL:
	bo = *(*int64)(unsafe.Add(a, uint32(ac+aa)))
	if bo&-8796093022208 != -1618481116086272 {
		aX = ac
		goto aM
	}
	cR = Fn2644(m, base.I32_wrap_i64(bo))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(cR)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bp
	eR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = eR
	Fn2641(m, Y, ab, j)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = cS
aM:
	aY = ab + 1
	if y != aY {
		aa = aa + 8
		ab = aY
		ac = aX
		goto aL
	}
aK:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(Y)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	Fn1501(m, b+3200, b+112, 1062656, b+96)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e2
	Fn169(m, b+3200, cU, b+80, b+64, b+48, b+32)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ao = base.F64_add(f, float64(-3))
	goto C
aa:
	cf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aE+cf)))
	if r == 0 {
		ba = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ba
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ba
		goto e
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto e
	}
	if r&4398046511104 != 0 {
		Fn2545(m, d+32, r)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
ac:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665148671816368128
	goto A
ab:
	ei = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ej
	Fn1237(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	fa = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fa))
	goto A
m:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eq
	goto B
ad:
	if ah == 0 {
		goto m
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	ch = Fn2550(m, b+16)
	a = m.M
	if ch != 0 {
		goto B
	}
	goto m
at:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	Fn2675(m, b+3200, b+304, 112368, 1472480)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	fe = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = fe
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bm
	bn = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	Fn1736(m, b+3200, b+288, b+272, b+256, b+240)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eK
	goto aD
au:
	cq = Fn2566(m, aH, aG)
	a = m.M
	D = cq
	goto av
aw:
	ct = Fn2566(m, aJ, aI)
	a = m.M
	w = ct
	goto ax
n:
	I = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto D
ay:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto n
	}
aO:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aP:
	I = base.I64_extend_i32_u(aN) | -2212217395085312
	goto D
az:
	bg = 9221120237041090560
	goto aA
E:
	cu = 0
	aL = Fn2544(m, cu, 4)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	W = aL + cv
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(i, float64(0))
	if uint64(bh) < 4294967296 {
		goto aQ
	}
	aM = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aM
	aN = aL
	goto aP
aQ:
	aM = 1
	goto aR
aB:
	bi = -2243003720663040
	goto aC
aE:
	cG = Fn2566(m, aR, 7)
	a = m.M
	G = cG
	goto aF
aG:
	aU = aS
	goto aH
aI:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aV)
	goto aN
J:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto K
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn947(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1730(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn273(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aP, a, aQ, aR, f, e, E, aS, r, aT, aU, aV, aW, aX, aY, aZ int32
	var V, F, W, s, x, X, a0, a1, Y, h, a2, a3, a4, Z, a5, a6 int32
	var a7, a8, aa, i, a9, ba, bb, ab, bc, bd, be, bf, ac, ad, bg, bh int32
	var ae, af, bi, ag, ah, j, bj, bk, bl, ai, bm, bn, bo, bp, bq, aj int32
	var ak, k, al, G, br, bs, bt, am, bu, bv, bw, bx, an, ao, by, bz int32
	var bA, ap, bB, aq, ar, bC, bD int32
	var c, bE, bF, bG, bH, bI, bJ, bK, as, at, au, bL, bM, bN, bO, bP int64
	var bQ, H, bR, av, bS, bT, bU, bV, bW, bX, bY, aw, bZ, b0, b1, b2 int64
	var l, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, ax, ay, cl, az, cm, cn, co, cp, cq, n, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aA, I, cE, aB, cF, cG int64
	var aC, y, aD, cH, cI, cJ, cK, cL, cM, aE, cN, cO, cP, cQ, o, cR int64
	var J, aF, cS, cT, z, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, A, dd, de, df, p, dg, K, aG int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, v, dv int64
	var dw, dx, dy, L, dz, dA, dB, dC, dD, B, dE, dF, N int64
	var O, aH, dG, C, P, dH, dI, dJ, dK, dL, dM, aI, dN, d, dO, dP float64
	var D, aJ, dQ, aK, dR, aL, g, dS, t, dT, aM, dU, Q, R, dV, u float64
	var dW, dX, aN, dY, w, S, q, aO, T, U float64
	aP = m.G0
	a = aP - 3056
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aQ-(a+976)) < 131073 {
		goto o
	}
	Fn947(m, a+976)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	e = f + l1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1056)))
	O = *(*float64)(unsafe.Add(b, uint32(e)+1048))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = base.I64_extend_i32_u(E) & 255
	if 1 < uint32((E+-1)&255) {
		goto F
	}
	aH = float64(0)
	if base.F64_gt(O, aH)|base.F64_lt(O, aH) == 1 {
		goto p
	}
q:
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	P = *(*float64)(unsafe.Add(b, uint32(e)+1064))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = P
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1072)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = base.I64_extend_i32_u(r)
	if r != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	aT = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aT)
H:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	dH = *(*float64)(unsafe.Add(b, uint32(e)+1080))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = dH
	as = 4661551069770285056
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = at
	au = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1088)))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = at
	bL = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bL
	Fn1216(m, a+3040, a+704, a+688)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	bM = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1088)))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bM
	dJ = *(*float64)(unsafe.Add(b, uint32(e)+1080))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = dJ
	if base.F64_eq(dI, float64(0)) != 0 {
		goto I
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bO
	Fn2675(m, a+3040, a+656, 4392, 1173248)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
J:
	H = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dK = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = H
	bR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bR
	av = H & 4294967295
	if av != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	dL = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aY = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dL))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aY)
L:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 0
	dM = *(*float64)(unsafe.Add(b, uint32(a)+880))
	V = base.I32_trunc_sat_f64_u(dM)
	F = f + V
	W = base.I32_trunc_sat_f64_u(P)
	s = f + W
	aI = base.F64_convert_i32_u(W)
	dN = *(*float64)(unsafe.Add(b, uint32(a)+896))
	bY = *(*int64)(unsafe.Add(b, uint32(a)+904))
	x = base.I32_wrap_i64(av)
	X = 67
	d = float64(0)
M:
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aw
	if bY != aw {
		goto N
	}
	if base.F64_lt(d, dN) != 0 {
		goto r
	}
b:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if aE == 1 {
		ae = a + 896
		goto O
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cO
	Fn1126(m, a+3040, a+336)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = a + 3040
O:
	dR = *(*float64)(unsafe.Add(b, uint32(ae)))
	aL = base.F64_sub(dR, d)
	if base.F64_ge(aL, float64(1)) != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
Q:
	aO = float64(0)
	L = 0
R:
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	dz = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	dD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = dD
	Fn1756(m, a+3040, a+32, a+16, a)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	B = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*uint8)(unsafe.Add(b, uint32(e)+1056)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(e)+1048)) = T
	if uint32(base.I32_wrap_i64(B)) < 3 {
		U = T
		N = B
		goto s
	}
	bA = 0
	ap = *(*int32)(unsafe.Add(b, _consts[6]))
	if ap == bA {
		goto t
	}
	if uint32(l1) < uint32(ap) {
		goto S
	}
	bB = *(*int32)(unsafe.Add(b, _consts[7]))
	aq = int32(uint32(l1) >> 5)
	ar = bB + aq&134217472 + aq&224
	dE = *(*int64)(unsafe.Add(b, uint32(ar)))
	dF = *(*int64)(unsafe.Add(b, uint32(ar)+16))
	if dE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dF^-1) == 0 {
		goto t
	}
S:
	bC = *(*int32)(unsafe.Add(b, _consts[8]))
	bD = 1
	*(*uint8)(unsafe.Add(b, uint32(bC+int32(uint32(l1)>>9)))) = uint8(bD)
t:
	U = T
	N = B
s:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(b, uint32(l0))) = U
	m.G0 = a + 3056
	return
a:
	return
p:
	bG = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1056)))
	dG = *(*float64)(unsafe.Add(b, uint32(e)+1048))
	U = dG
	N = bG
	goto s
F:
	if E&255 == 0 {
		goto q
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bF
	aS = Fn2550(m, a+736)
	b = m.M
	if aS == 0 {
		goto q
	}
	goto p
G:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bI
	Fn1737(m, a+960, a+720)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto H
I:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bQ
	Fn2675(m, a+3040, a+672, 92752, 1173320)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto J
K:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bT
	Fn1737(m, a+3040, a+640)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bV
	goto L
r:
	if r != 72 {
		goto T
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(d)
U:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(a2) <= uint32(h) {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(a3) <= uint32(h) {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+a4+h<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = l
i:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ay
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cl
	if base.I32_wrap_i64(ay) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = aI
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = az
	cm = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cm
	Fn1555(m, a+944, a+496, h)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
W:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = co
j:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cq
	if x != 72 {
		goto X
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(d)
Y:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(a9) <= uint32(i) {
		goto k
	}
	ba = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(ba) <= uint32(i) {
		goto k
	}
	bb = *(*int32)(unsafe.Add(b, uint32(F)+4))
	n = *(*int64)(unsafe.Add(b, uint32(f+bb+i<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = n
l:
	I = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = I
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cE
	if base.I32_wrap_i64(I) != 0 {
		aC = I
		goto aa
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(V)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aB
	cF = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cF
	Fn1555(m, a+864, a+384, i)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+872))
	aC = cG
aa:
	dP = *(*float64)(unsafe.Add(b, uint32(a)+864))
	y = aC
	D = dP
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = D
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if aD != 1 {
		goto ac
	}
	if y != 1 {
		goto b
	}
	if base.F64_ne(aJ, D) != 0 {
		goto b
	}
y:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cM
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aK = base.F64_add(dQ, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = aK
	d = aK
	goto M
N:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b2
	a0 = Fn2669(m, a+624, a+608)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != -1 {
		goto b
	}
	goto r
h:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ax
	goto i
T:
	if r&127 != X {
		goto ad
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cc
	Fn1071(m, a+3040, a+560, a+544)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ce
	goto j
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ae
	}
	Y = 0
af:
	h = Y
	goto U
ae:
	Y = -1
	goto af
v:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b6
	Fn1730(m, a+3040, a+528, a+512)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b8
	goto j
V:
	if l&4398046511104 != 0 {
		Z = a + 3040
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
ad:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ci
	Fn1730(m, a+3040, a+592, a+576)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ck
	goto j
k:
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aA
	goto l
m:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dO = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	y = cD
	D = dO
	goto ab
X:
	if x&-129 != X {
		goto ag
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cy
	Fn1071(m, a+3040, a+448, a+432)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ah
	}
	aa = 0
ai:
	i = aa
	goto Y
ah:
	aa = -1
	goto ai
x:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cu
	Fn1730(m, a+3040, a+416, a+400)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto m
Z:
	if n&4398046511104 != 0 {
		ab = a + 3040
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
ag:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cC
	Fn1730(m, a+3040, a+480, a+464)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto m
ac:
	ac = base.I32_wrap_i64(y)
	ad = base.I32_wrap_i64(aD)
	if ad&-129 != 67 {
		goto aj
	}
	if ac&-129 == 67 {
		goto ak
	}
aj:
	if ad != ac {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aJ) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto y
ak:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cK
	bg = Fn2657(m, a+368, a+352)
	b = m.M
	if bg == 0 {
		goto b
	}
	goto y
al:
	aO = base.F64_sub(float64(1), q)
	L = 1
	goto R
P:
	af = 67
	g = float64(1)
am:
	if aE == 1 {
		ag = a + 896
		goto an
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cQ
	Fn1126(m, a+3040, a+320)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ag = a + 3040
an:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	dS = *(*float64)(unsafe.Add(b, uint32(ag)))
	t = base.F64_sub(dS, g)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = t
	if r != 72 {
		goto ao
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(t)
ap:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(t, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(bj) <= uint32(j) {
		goto d
	}
	bk = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(bk) <= uint32(j) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(b, uint32(s)+4))
	o = *(*int64)(unsafe.Add(b, uint32(f+bl+j<<3)))
	if o == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto aq
	}
	z = 1
	Q = base.F64_reinterpret_i64(o)
B:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = Q
	A = z
ar:
	R = *(*float64)(unsafe.Add(b, uint32(a)+944))
	dd = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if dd == 1 {
		aj = a + 848
		goto as
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = df
	Fn1126(m, a+3040, a+192)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aj = a + 3040
as:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	dV = *(*float64)(unsafe.Add(b, uint32(aj)))
	u = base.F64_sub(dV, g)
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = u
	if x != 72 {
		goto at
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto C
	}
	k = base.I32_trunc_sat_f64_u(u)
au:
	if 2147483646 < uint32(k) {
		goto D
	}
	if base.F64_ne(u, base.F64_convert_i32_u(k)) != 0 {
		goto D
	}
	dW = *(*float64)(unsafe.Add(b, uint32(a)+880))
	al = base.I32_trunc_sat_f64_u(dW)
	G = f + al
	br = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(br) <= uint32(k) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bs) <= uint32(k) {
		goto e
	}
	bt = *(*int32)(unsafe.Add(b, uint32(G)+4))
	p = *(*int64)(unsafe.Add(b, uint32(f+bt+k<<3)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto av
	}
	w = base.F64_reinterpret_i64(p)
	v = 1
E:
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = A
	if A != 1 {
		goto aw
	}
	if v != 1 {
		q = g
		goto c
	}
	if base.F64_eq(R, w) != 0 {
		goto f
	}
	q = g
c:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	if base.F64_gt(q, float64(1)) != 0 {
		goto al
	}
	goto Q
n:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+952))
	A = dc
	goto ar
ao:
	if r&127 != af {
		goto ax
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c3
	Fn1071(m, a+3040, a+272, a+256)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c5
	goto n
z:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ay
	}
	ah = 0
az:
	j = ah
	goto ap
ay:
	ah = -1
	goto az
A:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cX
	Fn1730(m, a+3040, a+240, a+224)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cZ
	goto n
d:
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = aI
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aF
	cS = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cS
	Fn1555(m, a+3040, a+208, j)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dU = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	z = cT
	Q = dU
	goto B
aq:
	if o&4398046511104 == 0 {
		goto aA
	}
	ai = a + 3040
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dT = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	J = cR
	aM = dT
aB:
	if base.I32_wrap_i64(J) != 0 {
		z = J
		Q = aM
		goto B
	}
	goto d
aA:
	J = int64(uint64(o)>>43) & 255
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto aB
ax:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c9
	Fn1730(m, a+3040, a+304, a+288)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = db
	goto n
g:
	du = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dY = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	w = dY
	v = du
	goto E
at:
	if x&-129 != af {
		goto aC
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dp
	Fn1071(m, a+3040, a+144, a+128)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
C:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aD
	}
	ak = 0
aE:
	k = ak
	goto au
aD:
	ak = -1
	goto aE
D:
	di = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dl
	Fn1730(m, a+3040, a+112, a+96)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(al)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aG
	dh = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dh
	Fn1555(m, a+3040, a+80, k)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto g
av:
	if p&4398046511104 == 0 {
		goto aF
	}
	am = a + 3040
	*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dX = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	aN = dX
	K = dg
aG:
	if base.I32_wrap_i64(K) != 0 {
		w = aN
		v = K
		goto E
	}
	goto e
aF:
	aN = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	K = int64(uint64(p)>>43) & 255
	goto aG
aC:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dt
	Fn1730(m, a+3040, a+176, a+160)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto g
f:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = g
	S = base.F64_add(g, float64(1))
	if base.F64_le(S, aL) != 0 {
		g = S
		goto am
	}
	q = S
	goto c
aw:
	an = base.I32_wrap_i64(v)
	ao = base.I32_wrap_i64(A)
	if ao&-129 != 67 {
		goto aH
	}
	if an&-129 == 67 {
		goto aI
	}
aH:
	if ao != an {
		q = g
		goto c
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(w) {
		goto f
	}
	q = g
	goto c
aI:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dy
	by = Fn2657(m, a+64, a+48)
	b = m.M
	if by == 0 {
		q = g
		goto c
	}
	goto f
	goto f
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a9, b, ba, bb, n, c, bc, bd, B, j, be, bf, d, Z, C, bg int32
	var bh, bi, aa, bj, bk, bl, bm, bn, D, t, k, bo, bp, bq, br, bs int32
	var ab, bt, ac, ad, E, u, bu, bv, bw, bx, v, by, bz, w, ae, af int32
	var ag, e, ah, bA, ai, bB, bC, h, bD, o, F, aj, G, bE, bF, bG int32
	var H, I, J, bH, bI, ak, al, bJ, bK, bL, bM, bN, am, bO, bP, bQ int32
	var bR, an, bS, bT, ao, ap, bU, bV, bW, bX, aq, bY, ar, as, bZ, x int32
	var K, b0, b1, b2, b3, b4, b5, at, b6, b7, b8, L, b9, ca, cb, N int32
	var cc, cd, ce, cf, O, P, Q int32
	var f, au, cg, ch, ci, cj, ck, av, cl, cm, aw, i, ax, ay, cn, co int64
	var cp, cq, cr, cs, ct, y, az, aA, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, R, cI, cJ, S, aB, T, cK, cL, cM, cN int64
	var cO, cP, aC, cQ, cR, cS, cT, cU, cV, cW, cX, aD, aE, cY, aF, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, aG, de int64
	var df, dg, aH, dh, di, dj, aI, dk, dl, aJ, aK, dm, dn, do, aL, dp int64
	var dq, aM, aN, aO, dr, ds, dt, du, dv, dw, z, aP, aQ, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aR, dL, dM, dN, U int64
	var dO, dP, dQ, p, dR, dS, dT, dU, aS, A, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3 int64
	var d4, d5, d6, aT, d7, d8, d9, ea, eb, ec, V, l, g, ed, ee, W float64
	var aU, ef, eg, eh, aV, ei, ej, ek, aW, el, aX, em, aY, aZ, en, a0 float64
	var a1, a2, q, a3, X, a4, eo, ep, eq, er, a5, es, et, r, a6, eu float64
	var s, a7, Y, a8, ev, ew float64
	_, _ = bo, bp
	a9 = m.G0
	b = a9 - 5120
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+976)) < 131073 {
		goto j
	}
	Fn947(m, b+976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	c = n + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	d4 = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = au
	cg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cg
	Fn2675(m, b+928, b+736, 72552, 1101320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	Fn1740(m, b+960, b+720, b+704)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	B = base.I32_wrap_i64(av)
	if B != 33 {
		goto E
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cm
	j = b + 832
	be = 0
	bf = m.G0
	d = bf - 48
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	d5 = *(*float64)(unsafe.Add(a, uint32(b+688)))
	C = Z + base.I32_trunc_sat_f64_u(d5)
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if bg == be {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bh != 0 {
		goto G
	}
F:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
d:
	ay = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	cn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cn
	aa = base.I32_wrap_i64(ay)
	if aa == 33 {
		goto H
	}
	if aa != 6 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
k:
	m.G0 = d + 48
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cr
	bj = Fn2656(m, b+672, 7664, 6)
	a = m.M
	aT = base.F64_convert_i32_s(bj)
J:
	if base.F64_eq(aT, float64(0)) != 0 {
		goto l
	}
	if av&4294967295 != 7 {
		goto K
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(d7) == 0 {
		goto l
	}
K:
	cs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ct
	Fn2675(m, b+3072, b+656, 73360, 1101392)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = az
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l6))) = az
	if base.I32_wrap_i64(y) != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 0
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aA
	cu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if cu != aA {
		goto L
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_gt(d8, float64(0)) != 0 {
		goto n
	}
m:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+960))
	R = cH
	V = ec
o:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(l6))) = V
	D = l6
M:
	cI = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if S != 1 {
		goto N
	}
	if base.F64_ne(l, float64(1)) != 0 {
		goto O
	}
	g = float64(-1)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = g
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aB
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if T != aB {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	ed = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_add(ed, g)
Q:
	ee = *(*float64)(unsafe.Add(a, uint32(c)+392))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ee
	if aC != 1 {
		goto R
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cR
S:
	W = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = base.F64_add(W, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = W
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cV
	aU = *(*float64)(unsafe.Add(a, uint32(l6)))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	ab = b + 896
	bt = 6
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[9]))))
	E = ac * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	if uint32(bu) <= uint32(u) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10]))) = u + ad
	bv = *(*int32)(unsafe.Add(a, _consts[12]))
	bw = 7
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(u)>>4)))) = uint8(bw)
	v = u
U:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(v)
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	w = bz + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bt)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	ae = v + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto V
	}
	ag = af
W:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ag
	eg = *(*float64)(unsafe.Add(a, uint32(b)+896))
	e = n + base.I32_trunc_sat_f64_u(eg)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = W
	eh = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = eh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aU
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ef
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = -4616189618054758400
	bA = 6
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bA)
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if ai != 0 {
		goto X
	}
	bB = 0
	bC = m.G0
	h = bC - 32
	m.G0 = h
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	F = Fn2635(m, o, o)
	a = m.M
	aj = o << 3
	if aj == bB {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = *(*int32)(unsafe.Add(a, uint32(G+F)+4))
	base.MemoryCopy(m, G+bE, G+73392, aj)
Y:
	if o < 1 {
		goto Z
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	H = 73392
	I = bF
	J = bG
aa:
	aD = *(*int64)(unsafe.Add(a, uint32(J+H)))
	if aD&-8796093022208 != -1618481116086272 {
		ak = J
		goto ab
	}
	bH = Fn2644(m, base.I32_wrap_i64(aD))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(bH)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aE
	cY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = cY
	Fn2641(m, F, I, h)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = bI
ab:
	al = I + 1
	if o != al {
		H = H + 8
		I = al
		J = ak
		goto aa
	}
Z:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(F)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	Fn1501(m, b+3072, b+528, 1055096, b+512)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
ac:
	aV = base.F64_convert_i32_u(l1)
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l4))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if c4 != 1 {
		goto p
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if c5 != 1 {
		goto p
	}
	ei = *(*float64)(unsafe.Add(a, uint32(l6)))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(ei, ej) != 0 {
		goto q
	}
ad:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dK
	Fn1577(m, b+3072, b+464, 72656, b+448, 1055240, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	et = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	dL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dN
	Fn434(m, b+3072, b, b+432, b+416)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = r
	U = base.I64_extend_i32_u(L) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = U
	if 1 < uint32((L+-1)&255) {
		goto ae
	}
	a6 = float64(0)
	if base.F64_gt(r, a6)|base.F64_lt(r, a6) != 1 {
		goto e
	}
	p = U
	s = r
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = p
	if 1 < uint64(p+-1) {
		goto af
	}
	a7 = float64(0)
	if base.F64_gt(s, a7)|base.F64_lt(s, a7) != 1 {
		goto f
	}
c:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto ag
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dZ
	O = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto s
	}
	if P&2147483519 == 67 {
		goto s
	}
	ew = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ew) != 0) != 0 {
		Q = O
		goto ah
	}
s:
	Q = b
ah:
	d0 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
ai:
	m.G0 = b + 5120
	return
a:
	return
E:
	aT = base.F64_convert_i32_u(base.B2i32(2 < uint32(B&-5)) & base.B2i32(B&-129 != 67))
	goto J
G:
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(Z+bi)))
	if i == 0 {
		ax = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ax
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ax
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn2545(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto k
H:
	co = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cp
	Fn1237(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d6))
	goto k
l:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l6))) = cG
	D = b + 960
	goto M
n:
	if y != 1 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cz != 1 {
		goto t
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ea = *(*float64)(unsafe.Add(a, uint32(l6)))
	R = 1
	V = base.F64_add(d9, ea)
	goto o
L:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cy
	bl = Fn2669(m, b+640, b+624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != -1 {
		goto m
	}
	goto n
t:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cD
	Fn1547(m, b+3072, b+608, b+592)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	eb = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	R = cE
	V = eb
	goto o
g:
	g = float64(5000)
	goto b
u:
	if k != 1 {
		goto g
	}
	if t != 4 {
		goto g
	}
	g = float64(10000)
	goto b
aj:
	if base.F64_ne(l, float64(4)) != 0 {
		goto g
	}
	g = float64(10000)
	goto b
v:
	bp = base.B2i32(k != 1)
	if k != 1 {
		goto u
	}
	if t != 5 {
		goto u
	}
	g = float64(1.073741823e+09)
	goto b
ak:
	if base.F64_ne(l, float64(5)) != 0 {
		goto aj
	}
	g = float64(1.073741823e+09)
	goto b
w:
	if k != 1 {
		goto v
	}
	if t != 2 {
		goto v
	}
	g = float64(250)
	goto b
O:
	if base.F64_ne(l, float64(2)) != 0 {
		goto ak
	}
	g = float64(250)
	goto b
N:
	t = base.I32_trunc_sat_f64_u(l)
	k = base.I32_wrap_i64(S)
	bo = base.B2i32(k != 1)
	if k != 1 {
		goto w
	}
	if t != 1 {
		goto w
	}
	g = float64(-1)
	goto b
P:
	cK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cN
	Fn1547(m, b+3072, b+576, b+560)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	goto Q
R:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cT
	Fn1114(m, b+3056, b+544)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto S
T:
	bx = Fn2566(m, ad, 7)
	a = m.M
	v = bx
	goto U
V:
	ag = ae
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ai)
	goto ac
q:
	da = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	Fn1577(m, b+3072, b+320, 72656, b+304, 1055168, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	ek = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	de = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dg
	Fn434(m, b+3072, b, b+288, b+272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	aW = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(am) & 255
	if 33030144 <= uint32(b+3072) {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bO-(b+3072)) < 131073 {
		goto x
	}
	Fn947(m, b+3072)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
x:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aH
	if am&255 != 72 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(aW))))
	an = 0
	aX = base.F64_convert_i32_u(bQ)
am:
	if an != 0 {
		goto y
	}
	if base.F64_ne(aX, float64(0)) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
an:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(ap) & 255
	if 33030144 <= uint32(b+3072) {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bU-(b+3072)) < 131073 {
		goto z
	}
	Fn947(m, b+3072)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
z:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aK
	if ap&255 != 72 {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(aZ))))
	aq = 0
	a0 = base.F64_convert_i32_u(bW)
ap:
	if aq != 0 {
		goto A
	}
	if base.F64_ne(a0, float64(0)) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
aq:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if aO != 1 {
		goto ar
	}
	x = base.B2i32(aN == 1) & base.F64_eq(a1, a2)
h:
	q = base.F64_convert_i32_s(x)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = q
	a3 = float64(0)
	if base.F64_gt(q, a3)|base.F64_lt(q, a3) != 1 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	X = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto as
	}
	a4 = float64(0)
	if base.F64_gt(X, a4)|base.F64_lt(X, a4) == 1 {
		goto C
	}
D:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4607182418800017408
at:
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dz
	eq = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = eq
	if T == 1 {
		a5 = aU
		goto au
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	Fn1126(m, b+3072, b+64)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	a5 = er
au:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if dC == 1 {
		at = b + 960
		goto av
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	Fn1126(m, b+3056, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	at = b + 3056
av:
	es = *(*float64)(unsafe.Add(a, uint32(at)))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	Fn439(m, b+896, l1, b+32, base.F64_sub(a5, es))
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
p:
	c6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	bK = Fn2669(m, b+496, b+480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 1 {
		goto ad
	}
	goto q
al:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	Fn1737(m, b+3056, b+256)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	el = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	an = base.B2i32(dj != 1)
	aX = el
	goto am
y:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aI
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn1730(m, b+800, b+240, b+224)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bT != 7 {
		q = float64(0)
		goto B
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ao = base.I32_trunc_sat_f64_u(em)
	if ao == 0 {
		goto an
	}
	if ao != 0 {
		goto aw
	}
	aY = float64(1)
ax:
	q = aY
	goto B
aw:
	aY = float64(0)
	goto ax
ao:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	Fn1737(m, b+3056, b+208)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	en = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	aq = base.B2i32(do != 1)
	a0 = en
	goto ap
A:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aL
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dq
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	Fn1730(m, b+784, b+192, b+176)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto aq
ar:
	ar = base.I32_wrap_i64(aN)
	as = base.I32_wrap_i64(aO)
	if as&-129 != 67 {
		goto ay
	}
	if ar&-129 == 67 {
		dr = *(*int64)(unsafe.Add(a, uint32(b)+904))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(b)+896))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = du
		bZ = Fn2657(m, b+160, b+144)
		a = m.M
		x = bZ
		goto h
	}
ay:
	if as != ar {
		x = 0
		goto h
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(a1) == base.I32_trunc_sat_f64_u(a2))
	goto h
C:
	eo = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = eo
	ep = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ep
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	dx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	Fn1729(m, b+3072, b+112, b+96, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = -4616189618054758400
	goto at
as:
	if K&255 == 0 {
		goto D
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	b0 = Fn2550(m, b+128)
	a = m.M
	if b0 == 0 {
		goto D
	}
	goto C
e:
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	eu = *(*float64)(unsafe.Add(a, uint32(c)+264))
	p = dQ
	s = eu
	goto r
ae:
	if L&255 == 0 {
		goto e
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
	b9 = Fn2550(m, b+400)
	a = m.M
	if b9 != 0 {
		p = U
		s = r
		goto r
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aV
	cb = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4607182418800017408
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	Y = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(N) & 255
	if 1 < uint32((N+-1)&255) {
		goto az
	}
	a8 = float64(0)
	if base.F64_gt(Y, a8)|base.F64_lt(Y, a8) != 1 {
		goto i
	}
	goto c
af:
	if p == 0 {
		goto f
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	ca = Fn2550(m, b+384)
	a = m.M
	if ca != 0 {
		goto c
	}
	goto f
i:
	cd = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4607182418800017408
	ev = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ev
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	dV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dV
	Fn1740(m, b+3072, b+352, b+336)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
az:
	if N&255 == 0 {
		goto i
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dU
	cc = Fn2550(m, b+368)
	a = m.M
	if cc != 0 {
		goto c
	}
	goto i
ag:
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	goto ai
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var l, bj, b, au, r, s, t, u, v, w, x, y, z, E, F, G int32
	var T, bk, U, bl, bm, bn, bo, bp, av, aw, bq, V, br, bs, bt, bu int32
	var ax, W, X, N, ay, bv, bw, az, bx, aA, by, aB, aC, Y, Z, aa int32
	var ab, ac, bz, bA, bB, aD, aE, bC, bD, ad, aF, aG, aH, bE, bF, aI int32
	var e, f, g, h, c, i, j, H, I, O, aJ, ae, o, n, aK, af int32
	var A, B, p, bG, aL, bH, aM, ag, q, aN, ah, C, aO, bI, bJ, bK int32
	var bL, bM, bN, aP, aQ, bO, bP, aR, ai, aj, P, aS, bQ, bR, aT, bS int32
	var aU, bT, aV, aW, ak, bU, bV, bW, bX, bY, bZ, b0, b1, al, b2, b3 int32
	var b4, b5, J, K, am, aX, aY, aZ, b6, a0, b7, b8, a1, a2, an, a3 int32
	var a4, b9, ao, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co int32
	var D, cp, cq, a5, k, L, a6, ap, a7, a8, aq, a9, ba, bb, cr float64
	var d, cs, ct, bc, cu, cv, cw, cx, cy, bd, cz, cA, cB, Q, ar, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, as, at, cV, cW, be, cX, cY, R, cZ, c0, c1, c2, c3, c4 int64
	var S, c5, c6, c7, c8, c9, da, db, dc, dd, de, bf, bg, bh, df, dg int64
	var dh, di, dj, bi int64
	_, _, _, _, _, _, _, _, _, _ = bp, bu, bv, bC, bN, bP, bQ, bY, b0, cn
	l = 0
	bj = m.G0
	b = bj - 2800
	m.G0 = b
	au = -1
	r = l
	s = l
	t = l
	u = l
	v = l
	D = float64(0)
	w = l
	x = l
	y = l
	z = l
	E = l
	F = l
	G = l
	T = l
m:
	switch au + -1 {
	case 0:
		Y = T
		goto e
	case 1:
		goto n
	default:
	}
	if 33030144 <= uint32(b+688) {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bk-(b+688)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	U = 1
	bl = E & U
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(bl)
	bm = F & U
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(bm)
	bn = G & U
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(bn)
	Fn947(m, b+688)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	bp = 0
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = av + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aw
	bq = *(*int32)(unsafe.Add(a, _consts[20]))
	if av < bq {
		aA = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	V = 1
	br = E & V
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(br)
	bs = F & V
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(bs)
	bt = G & V
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(bt)
	bu = 0
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	if ax <= W {
		ay = W
		goto o
	}
	X = W
p:
	if X != 0 {
		goto q
	}
	N = 8
r:
	if N < ax {
		X = N
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = N
	ay = N
o:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[21]))
	az = Fn943(m, bw, ay*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = az
	if az != 0 {
		goto s
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	m.G0 = b + 2800
	return
t:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = co + -1
	goto h
b:
	goto t
a:
	b8 = int32(m.ExcTag)
	dj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b8 == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
i:
	ae = aI
	o = r
	n = s
	aK = aJ
j:
	switch ae {
	case 0:
		goto w
	default:
	}
	if aK != 0 {
		goto x
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	ak = 1
	bU = H & ak
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(bU)
	bV = I & ak
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(bV)
	bW = O & ak
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(bW)
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn1740(m, b+400, b+72, b+56)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bZ + -1
	J = o
	K = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	am = 1
	aX = H & am
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aX)
	aY = I & am
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(aY)
	aZ = O & am
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(aZ)
	dd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	Fn2675(m, b+368, b+40, 4208, 1190456)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bg
	bb = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bh = *(*int64)(unsafe.Add(a, uint32(g)))
	if bh != 1 {
		goto y
	}
	if (H|base.F64_ne(bb, k))&1 != 0 {
		goto c
	}
	goto b
n:
	aI = 1
	e = t
	f = u
	g = v
	k = D
	h = w
	c = x
	i = y
	j = z
	H = E
	I = F
	O = G
	aJ = T
	goto i
e:
	if Y != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	Z = 1
	aa = E & Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aa)
	ab = F & Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(ab)
	ac = G & Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(ac)
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	Fn2675(m, b+656, b+264, 87840, 1189952)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	cu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cu
	if base.I32_wrap_i64(bc) != 7 {
		goto A
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(ac)
	cv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn2675(m, b+624, b+248, 88856, 1190024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
C:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	cz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	if base.I32_wrap_i64(bd) != 7 {
		goto D
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		goto b
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(ac)
	cA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn2675(m, b+528, b+232, 4208, 1190096)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	aD = base.I32_wrap_i64(Q)
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aE = b + 664
	aI = 0
	e = base.I32_trunc_sat_f64_u(a5)
	f = aD
	g = aE
	k = a5
	h = b + 568
	c = b + 632
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
	j = aE
	H = base.B2i32(Q != 1)
	I = base.B2i32(aD&-129 == 67)
	O = base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18))
	aJ = Y
	goto i
g:
	by = *(*int32)(unsafe.Add(a, _consts[21]))
	aB = by + aA*164 + -164
	aC = b + 348
	if aC == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	Y = 0
	goto e
s:
	bx = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = bx
	goto g
q:
	N = X << 1
	goto r
E:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = bD + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	cC = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	ad = 1
	aF = E & ad
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aF)
	aG = F & ad
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(aG)
	aH = G & ad
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	Fn2675(m, b+624, b+328, 4488, 1190528)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(aH)
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cL
	Fn774(m, b+352, l1, b+312, b+296, b+280)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
B:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
	goto C
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	af = 1
	A = H & af
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	B = I & af
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	p = O & af
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	cM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn2675(m, b+512, b+216, 87664, 1190168)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)))
	if cQ == 1 {
		aM = b + 656
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	aL = b + 496
	cR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	Fn1126(m, aL, b+200)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aM = aL
F:
	L = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	q = o
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
H:
	if p == 0 {
		goto I
	}
	C = n
	aO = i
J:
	if base.F64_ne(l2, base.F64_convert_i32_s(aO&aN)) != 0 {
		J = q
		K = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	Fn2675(m, b+480, b+184, 88792, 1190240)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn2675(m, b+464, b+168, 88968, 1190312)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cW
	ba = *(*float64)(unsafe.Add(a, uint32(b)+624))
	be = *(*int64)(unsafe.Add(a, uint32(c)))
	if base.I32_wrap_i64(be) != 0 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		J = q
		K = C
		goto d
	}
K:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	Fn2564(m, 42, 67664)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		ag = 0
		goto M
	}
	a6 = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), a6)), L)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto N
	}
	a7 = ap
O:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
M:
	q = ag
	aN = ag
	goto H
N:
	a7 = base.F64_add(ap, a6)
	goto O
I:
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		ah = 0
		goto P
	}
	a8 = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), a8)), l2)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto Q
	}
	a9 = aq
R:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
P:
	C = ah
	aO = ah
	goto J
Q:
	a9 = base.F64_add(aq, a8)
	goto R
L:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn1577(m, b+448, b+152, 88968, b+136, 1190384, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	*(*int64)(unsafe.Add(a, uint32(h))) = be
	bN = 0
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ba
	bO = *(*int32)(unsafe.Add(a, _consts[20]))
	if aP < bO {
		aU = aQ
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(p)
	bP = 0
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	if aR <= ai {
		aS = ai
		goto S
	}
	aj = ai
T:
	if aj != 0 {
		goto U
	}
	P = 8
V:
	if P < aR {
		aj = P
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = P
	aS = P
S:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[21]))
	aT = Fn943(m, bR, aS*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = aT
	if aT != 0 {
		goto W
	}
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bT = *(*int32)(unsafe.Add(a, _consts[21]))
	aV = bT + aU*164 + -164
	aW = b + 348
	if aW == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	ae = 1
	o = q
	n = C
	aK = 0
	goto j
W:
	bS = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = bS
	goto k
U:
	P = aj << 1
	goto V
X:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	al = 1
	b2 = H & al
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(b2)
	b3 = I & al
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(b3)
	b4 = O & al
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(b4)
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	Fn774(m, b+384, l1, b+120, b+104, b+88)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	J = o
	K = n
	goto d
c:
	ae = 0
	o = J
	n = K
	goto j
y:
	a0 = base.I32_wrap_i64(bh)
	if base.B2i32(a0&-129 == 67)&I != 0 {
		goto Y
	}
	if a0 != f {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bb) != e {
		goto c
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+2751)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(b)+2759)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+2795)) = uint8(aZ)
	df = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	b7 = Fn2657(m, b+24, b+8)
	a = m.M
	if b7 != 0 {
		goto b
	}
	goto c
u:
	a1 = int32(dj)
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	an = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = b + 348
	a4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if a4 == 0 {
		goto l
	}
	if a3 == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b9 == a3 {
		goto Z
	}
	ao = 0
aa:
	if ao != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(b)+2796))
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2795)))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+2788))
		cd = *(*int32)(unsafe.Add(a, uint32(b)+2784))
		ce = *(*int32)(unsafe.Add(a, uint32(b)+2780))
		cr = *(*float64)(unsafe.Add(a, uint32(b)+2768))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+2764))
		cg = *(*int32)(unsafe.Add(a, uint32(b)+2760))
		ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2759)))
		ci = *(*int32)(unsafe.Add(a, uint32(b)+2752))
		cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2751)))
		ck = *(*int32)(unsafe.Add(a, uint32(b)+2744))
		cl = *(*int32)(unsafe.Add(a, uint32(b)+2740))
		au = ao
		r = ck
		s = cl
		t = ci
		u = cg
		v = cf
		D = cr
		w = ce
		x = cd
		y = cc
		z = ca
		E = cj
		F = ch
		G = cb
		T = a2
		goto m
	}
	Fn21(m, an, a2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ao = a4
	goto aa
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, ac, r, s, t, l, n, u, i int32
	var v, ad, ae, af, ag, ah, ai, w, d, aj, ak, al, x, am, an, ao int32
	var y, ap, z, A, aq, ar, as, at, au, av, B, C, D, aw, ax, ay int32
	var j, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var E, aO, aP, F, G, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, e, a2, o, H, a3, a4, a5, a6, a7, a8, h, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, I, bj, bk, bl, bm, bn, J, bo, bp, bq int64
	var br, K, L int64
	var f, N, p, O, bs, c, P, bt, Q, bu, k, g, R, q, S, T float64
	var U float64
	V = m.G0
	b = V - 2512
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+432)) < 131073 {
		goto h
	}
	Fn947(m, b+432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	Fn2675(m, b+400, b+336, 87672, 1245680)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 9 {
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	Fn1083(m, b+2496, b+304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aL == 1 {
		r = b + 400
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	Fn1126(m, b+2496, b+288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = b + 2496
o:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
q:
	if t&16 == 0 {
		goto r
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = base.I32_trunc_sat_f64_u(bs)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if E != 7 {
		goto s
	}
	if l == 0 {
		goto d
	}
s:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	u = n + l1
	i = n + l
	v = base.I32_wrap_i64(E)
	c = float64(0)
t:
	if v == 72 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn1737(m, b+2496, b+272)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = P
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = G
	if F != G {
		goto v
	}
	if base.F64_lt(c, P) != 0 {
		goto i
	}
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	Fn547(m, b+2496, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
r:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	Fn2675(m, b+2496, b+64, 87888, 1248416)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	if I == 1 {
		B = b + 400
		goto w
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn1126(m, b+2496, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	B = b + 2496
w:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	if D&10256 == 0 {
		goto j
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	Fn2675(m, b+2496, b+32, 87720, 1248488)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l2))) = T
	if base.I32_wrap_i64(J) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto j
	}
e:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn549(m, b+2496, l1, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn2675(m, b+2496, b, 87688, 1248560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l2))) = U
	if base.I32_wrap_i64(K) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto e
	}
j:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2512
	return
a:
	return
m:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	Fn2675(m, b+2496, b+320, 32888, 1245752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	goto n
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto z
	}
	N = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), N)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto A
	}
	O = p
B:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
z:
	t = s
	goto q
A:
	O = base.F64_add(p, N)
	goto B
f:
	*(*uint8)(unsafe.Add(a, uint32(u)+3952)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(u)+3944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto g
	}
	ao = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if y == ao {
		goto g
	}
	if uint32(l1) < uint32(y) {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	z = int32(uint32(l1) >> 5)
	A = ap + z&134217472 + z&224
	a9 = *(*int64)(unsafe.Add(a, uint32(A)))
	ba = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ba^-1) == 0 {
		goto g
	}
C:
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>9)))) = uint8(ar)
g:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	Fn73(m, b+2496, l1, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto t
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	h = a8
	k = bu
	goto f
u:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(c, base.F64_convert_i32_u(ai)) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	d = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(d) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aj) <= uint32(d) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ak) <= uint32(d) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+al+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto E
	}
	h = 1
	k = base.F64_reinterpret_i64(e)
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	if v&-129 != 67 {
		goto F
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn1071(m, b+2496, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	ae = Fn2669(m, b+256, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto d
	}
	goto i
F:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	Fn1730(m, b+2496, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto G
	}
	w = 0
H:
	d = w
	goto D
G:
	w = -1
	goto H
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	Fn1730(m, b+2496, b+160, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn1555(m, b+2496, b+128, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
E:
	if e&4398046511104 == 0 {
		goto I
	}
	x = b + 2496
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	o = a2
	Q = bt
J:
	if base.I32_wrap_i64(o) != 0 {
		h = o
		k = Q
		goto f
	}
	goto c
I:
	o = int64(uint64(e)>>43) & 255
	Q = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto J
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto K
	}
	R = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), R)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto L
	}
	S = q
M:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
K:
	D = C
	goto y
L:
	S = base.F64_add(q, R)
	goto M
}
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, z, j, aL, aM, t, k, aN, d, L, N, aO int32
	var A, u, l, aP, e, O, P, aQ, B, aR, aS, v, n, aT, f, Q int32
	var R, aU, C, aV, aW, S, aX, aY, aZ, a0, a1, T, U, V, a2, a3 int32
	var a4, W, X, a5, w, o, a6, g, Y, Z, a7, D, a8, a9, x, p int32
	var ba, h, aa, ab, bb, E, bc, bd, be, ac, ad, ae, bf, bg, bh, bi int32
	var bj, af, bk, bl, bm, bn, bo int32
	var c, bp, bq, ag, F, br, bs, ah, ai, bt, bu, bv, bw, bx, G, by int64
	var bz, aj, ak, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, al, am int64
	var an, ao, ap, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var aq, ar, as, at, au, ce, cf, cg, ch, ci, cj, ck, cl, cm, H, av int64
	var cn, co, aw, cp, cq, cr, cs, ct, ax, cu, cv, ay, cw, cx, cy, az int64
	var cz, cA, cB, cC, cD, i, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var aA int64
	var y, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, q, r, aB float64
	var I, aC, aD, J, aE, c0, c1, c2, c3, c4, c5, c6, c7, s, aF, K float64
	var aG float64
	_, _ = aL, aM
	aH = m.G0
	b = aH - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+896)) < 131073 {
		goto k
	}
	Fn947(m, b+896)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bq
	Fn2675(m, b+880, b+592, 87664, 1245608)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ag != 1 {
		goto m
	}
	if base.F64_eq(y, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(y, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(y, float64(15)) != 0 {
		goto b
	}
	if base.F64_ne(y, float64(3)) != 0 {
		goto d
	}
n:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	Fn548(m, b+800, l1, b+112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
c:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 2944
	return
a:
	return
o:
	Fn2564(m, 42, 67664)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	Fn548(m, b+800, l1, b+128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
e:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	Fn548(m, b+848, l1, b+144)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
l:
	if X&2 == 0 {
		goto e
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	Fn2675(m, b+784, b+400, 4488, 1248992)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = as
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	w = b + 384
	o = b + 368
	a6 = m.G0
	g = a6 - 32
	m.G0 = g
	au = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if au != 1 {
		goto q
	}
	ce = *(*int64)(unsafe.Add(a, uint32(o)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(w)))
	c1 = *(*float64)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(ce == 1) & base.F64_eq(c0, c1)
f:
	m.G0 = g + 32
	if D != 0 {
		goto r
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ck
	Fn2675(m, b+832, b+352, 4488, 1249064)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	Fn2675(m, b+816, b+336, 87664, 1249136)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	av = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	x = b + 320
	p = b + 304
	ba = m.G0
	h = ba - 32
	m.G0 = h
	aw = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if aw != H {
		goto s
	}
	cp = *(*int64)(unsafe.Add(a, uint32(p)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(x)))
	c5 = *(*float64)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(cp == 1) & base.F64_eq(c4, c5)
g:
	m.G0 = h + 32
	if E != 0 {
		goto e
	}
r:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bc == 0 {
		goto o
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	ay = 4680957999756345344
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	Fn1267(m, b+768, b+288, b+272, 1683317157)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if cw == 1 {
		ac = b + 768
		goto t
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	Fn1126(m, b+640, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = b + 640
t:
	s = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
v:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(ae & -3)
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	cz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	cB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cB
	Fn1577(m, b+784, b+240, 90536, b+224, 1249208, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = Fn2544(m, bg, 6)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	af = bi + bj
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(af))) = bh + 622
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	Fn550(m, b+848, b+208, l1, b+192, b+176, b+160)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		W = 0
		goto x
	}
	aD = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aD)), q)
	if base.F64_lt(J, float64(0)) != 0 {
		goto y
	}
	aE = J
z:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
x:
	X = W
	goto l
A:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	Fn548(m, b+800, l1, b+544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
b:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	Fn548(m, b+800, l1, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY != 9 {
		goto B
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn1083(m, b+864, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
C:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if b1 == 1 {
		T = b + 864
		goto D
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	Fn1126(m, b+800, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	T = b + 800
D:
	r = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
F:
	if V&2048 == 0 {
		goto c
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	Fn2675(m, b+816, b+32, 4488, 1248704)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	Fn544(m, b+800, l1, float64(9), b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
d:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	ah = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	t = b + 576
	k = b + 560
	aN = m.G0
	d = aN - 32
	m.G0 = d
	ai = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if ai != F {
		goto G
	}
	bt = *(*int64)(unsafe.Add(a, uint32(k)+8))
	cO = *(*float64)(unsafe.Add(a, uint32(t)))
	cP = *(*float64)(unsafe.Add(a, uint32(k)))
	A = base.B2i32(bt == 1) & base.F64_eq(cO, cP)
h:
	m.G0 = d + 32
	if A != 0 {
		goto A
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	aj = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	u = b + 528
	l = b + 512
	aP = m.G0
	e = aP - 32
	m.G0 = e
	ak = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if ak != G {
		goto H
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(u)))
	cT = *(*float64)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(bA == 1) & base.F64_eq(cS, cT)
i:
	m.G0 = e + 32
	if B == 0 {
		goto p
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	Fn2675(m, b+864, b+496, 87736, 1248776)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	Fn2675(m, b+784, b+480, 87816, 1248848)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	v = b + 464
	n = b + 448
	aT = m.G0
	f = aT - 32
	m.G0 = f
	ap = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if ap != 1 {
		goto I
	}
	bL = *(*int64)(unsafe.Add(a, uint32(n)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(v)))
	cX = *(*float64)(unsafe.Add(a, uint32(n)))
	C = base.B2i32(bL == 1) & base.F64_eq(cW, cX)
j:
	m.G0 = f + 32
	if C != 0 {
		goto e
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	Fn2675(m, b+848, b+432, 90536, 1248920)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bS == 1 {
		S = b + 848
		goto J
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	Fn1126(m, b+784, b+416)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = b + 784
J:
	q = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
	goto l
m:
	z = base.I32_trunc_sat_f64_u(y)
	j = base.I32_wrap_i64(ag)
	aL = base.B2i32(j != 1)
	if j != 1 {
		goto K
	}
	if z == 0 {
		goto b
	}
K:
	if j != 1 {
		goto L
	}
	if z == 11 {
		goto b
	}
L:
	aM = base.B2i32(j != 1)
	if j != 1 {
		goto M
	}
	if z == 15 {
		goto b
	}
M:
	if j != 1 {
		goto d
	}
	if z == 3 {
		goto n
	}
	goto d
G:
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = base.I32_wrap_i64(ai)
	if N&-129 != 67 {
		goto N
	}
	if L&-129 == 67 {
		bu = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(d))) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bx
		aO = Fn2657(m, d+16, d)
		a = m.M
		A = aO
		goto h
	}
N:
	if N != L {
		A = 0
		goto h
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(t)))
	cR = *(*float64)(unsafe.Add(a, uint32(k)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(cQ) == base.I32_trunc_sat_f64_u(cR))
	goto h
H:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = base.I32_wrap_i64(ak)
	if P&-129 != 67 {
		goto O
	}
	if O&-129 == 67 {
		bB = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bB
		bC = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bC
		bD = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bE
		aQ = Fn2657(m, e+16, e)
		a = m.M
		B = aQ
		goto i
	}
O:
	if P != O {
		B = 0
		goto i
	}
	cU = *(*float64)(unsafe.Add(a, uint32(u)))
	cV = *(*float64)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(cU) == base.I32_trunc_sat_f64_u(cV))
	goto i
I:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = base.I32_wrap_i64(ap)
	if R&-129 != 67 {
		goto P
	}
	if Q&-129 == 67 {
		bM = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bP
		aU = Fn2657(m, f+16, f)
		a = m.M
		C = aU
		goto j
	}
P:
	if R != Q {
		C = 0
		goto j
	}
	cY = *(*float64)(unsafe.Add(a, uint32(v)))
	cZ = *(*float64)(unsafe.Add(a, uint32(n)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(cY) == base.I32_trunc_sat_f64_u(cZ))
	goto j
B:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	Fn2675(m, b+864, b+80, 32888, 1248632)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		U = 0
		goto Q
	}
	aB = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), aB)), r)
	if base.F64_lt(I, float64(0)) != 0 {
		goto R
	}
	aC = I
S:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
Q:
	V = U
	goto F
R:
	aC = base.F64_add(I, aB)
	goto S
y:
	aE = base.F64_add(J, aD)
	goto z
q:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = base.I32_wrap_i64(au)
	if Z&-129 != 67 {
		goto T
	}
	if Y&-129 == 67 {
		cf = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(g))) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ci
		a7 = Fn2657(m, g+16, g)
		a = m.M
		D = a7
		goto f
	}
T:
	if Z != Y {
		D = 0
		goto f
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(w)))
	c3 = *(*float64)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(base.I32_trunc_sat_f64_u(c2) == base.I32_trunc_sat_f64_u(c3))
	goto f
s:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = base.I32_wrap_i64(aw)
	if ab&-129 != 67 {
		goto U
	}
	if aa&-129 == 67 {
		cq = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(h))) = cs
		ct = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ct
		bb = Fn2657(m, h+16, h)
		a = m.M
		E = bb
		goto g
	}
U:
	if ab != aa {
		E = 0
		goto g
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(x)))
	c7 = *(*float64)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(base.I32_trunc_sat_f64_u(c6) == base.I32_trunc_sat_f64_u(c7))
	goto g
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		ad = 0
		goto V
	}
	aF = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), aF)), s)
	if base.F64_lt(K, float64(0)) != 0 {
		goto W
	}
	aG = K
X:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
V:
	ae = ad
	goto v
W:
	aG = base.F64_add(K, aF)
	goto X
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cI, b, cJ, cK, cL, cM, cN, az, x, cO, cP, c, aA, T, cQ, cR int32
	var cS, aB, cT, cU, cV, aC, y, cW, cX, d, aD, U, cY, cZ, c0, aE int32
	var c1, c2, c3, V, z, c4, c5, e, aF, W, c6, c7, c8, aG, c9, da int32
	var db, aH, aI, aJ, aK, X, G, dc, dd, de, C, H, aL, df, aM, dg int32
	var Y, aN, aO, dh, di, aP, dj, aQ, aR, aS, aT, Z, I, dk, dl, dm int32
	var D, J, aU, dn, aV, do, aa, aW, aX, dp, dq, aY, dr, ab, aZ, ds int32
	var a0, a1, ac, K, dt, du, dv, dw, L, dx, dy, N, a2, a3, a4, a5 int32
	var j, dz, dA, a6, dB, dC, o, dD, E, ad, a7, ae, dE, dF, dG, af int32
	var ag, ah, dH, dI, a8, a9, dJ, F, ai, dK, i, ba, dL, bb, aj, dM int32
	var dN, dO, dP, dQ, dR, dS, bc, dT, bd, be, ak, O, dU, dV, dW, dX int32
	var P, dY, dZ, Q, bf, bg, bh, d0, d1, d2, bi, d3, al, bj, bk, d4 int32
	var d5, d6, d7, d8, d9, ea, am, A, eb, ec, f, bl, an, ed, ee, ef int32
	var bm, eg, eh, ei, bn, B, ej, ek, g, bo, ao, el, em, en, bp, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex int32
	var h, bq, ey, ez, eA, br, r, bs, bt, eB, eC, eD, eE, eF, bu, bv int64
	var eG, eH, eI, eJ, bw, s, bx, by, eK, eL, eM, eN, eO, bz, bA, bB int64
	var bC, bD, bE, bF, eP, eQ, bG, t, bH, bI, eR, eS, eT, eU, eV, bJ int64
	var eW, eX, eY, eZ, e0, e1, e2, bK, bL, bM, bN, bO, R, bP, p, bQ int64
	var e3, e4, e5, e6, e7, bR, bS, bT, bU, bV, S, bW, q, bX, e8, e9 int64
	var fa, bY, bZ, b0, b1, fb, b2, fc, fd, fe, ff, fg, b3, u, b4, b5 int64
	var b6, b7, fh, fi, fj, fk, fl, fm, fn, fo, b8, b9, ca, cb, cc, ap int64
	var cd, ce, fp, fq, cf, cg, ch, ci, aq, ar, fr, fs, ft, fu, cj, fv int64
	var fw, fx, fy, ck, fz, fA, cl, fB, fC, fD, cm, v, cn, co, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, cp, w, cq, cr, fP, fQ, fR int64
	var fS, fT, fU, fV, as, at, cs, ct, cu, fW, fX, fY, fZ, f0, f1, f2 int64
	var cv, f3, f4, cw, cx, au, av, f5, f6, f7, f8, f9, ga, cy int64
	var gb, gc, gd, ge, cz, aw, gf, gg, ax, cA, k, l, cB, n, gh, gi float64
	var cC, cD, cE, cF, gj, gk, ay, gl, gm, cG, cH, gn float64
	cI = m.G0
	b = cI - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cJ-(b+1408)) < 131073 {
		goto p
	}
	Fn947(m, b+1408)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
p:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	cL = Fn1402(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cL)
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ey
	Fn2675(m, b+1376, b+896, 68048, 1057616)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch az {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 33:
		goto M
	case 67:
		goto q
	default:
	}
	if az == 195 {
		goto q
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665148671816368128
b:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eF
	cT = Fn2656(m, b+864, 7664, 6)
	a = m.M
	if cT == 0 {
		goto r
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bu
	bv = 4679412636163506176
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	Fn1558(m, b+1344, b+848, -199021106)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eH
	Fn2675(m, b+1328, b+832, 68096, 1109096)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if aC != 33 {
		goto N
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eJ
	y = b + 1184
	cW = 0
	cX = m.G0
	d = cX - 48
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	gd = *(*float64)(unsafe.Add(a, uint32(b+816)))
	U = aD + base.I32_trunc_sat_f64_u(gd)
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if cY == cW {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cZ != 0 {
		goto P
	}
O:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bw
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bw
d:
	by = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by
	eK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eK
	aE = base.I32_wrap_i64(by)
	if aE == 33 {
		goto Q
	}
	if aE != 6 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665131079630323712
s:
	m.G0 = d + 48
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eO
	c1 = Fn2656(m, b+800, 7648, 8)
	a = m.M
	aw = base.F64_convert_i32_s(c1)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aw
	if base.F64_eq(aw, float64(0)) != 0 {
		goto r
	}
	bz = 4679412636163506176
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	Fn1558(m, b+1168, b+784, -199021106)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	Fn2675(m, b+1168, b+768, 68096, 1109168)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bD
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = base.I32_wrap_i64(bF)
	if V != 33 {
		goto T
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eQ
	z = b + 1136
	c4 = 0
	c5 = m.G0
	e = c5 - 48
	m.G0 = e
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	gf = *(*float64)(unsafe.Add(a, uint32(b+752)))
	W = aF + base.I32_trunc_sat_f64_u(gf)
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c6 == c4 {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if c7 != 0 {
		goto V
	}
U:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bG
e:
	bI = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bI
	eR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eR
	aG = base.I32_wrap_i64(bI)
	if aG == 33 {
		goto W
	}
	if aG != 6 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665131079630323712
t:
	m.G0 = e + 48
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eV
	c9 = Fn2656(m, b+736, 7664, 6)
	a = m.M
	ax = base.F64_convert_i32_s(c9)
Y:
	bJ = bF & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ax
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto k
	}
	if bJ != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto k
	}
Z:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eX
	Fn2675(m, b+1168, b+720, 344, 1109240)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if eY&4294967167 != 67 {
		goto k
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e0
	Fn2675(m, b+1264, b+704, 344, 1109312)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aJ = 72
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[9]))))
	X = aI * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	dc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	if uint32(dc) <= uint32(G) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = G + aK
	dd = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(G)>>4)))) = uint8(aJ)
	C = G
ab:
	H = aH + C
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e2
	aL = b + 688
	k = *(*float64)(unsafe.Add(a, uint32(aL)))
	bK = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	bL = bK + -1
	if 3 < uint64(bL) {
		goto l
	}
	switch base.I32_wrap_i64(bL) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ac
	}
	bM = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bM) {
		goto ad
	}
	bN = bM
ae:
	R = bN
u:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = di + C
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	if R == 0 {
		goto af
	}
	bP = R
ag:
	*(*int64)(unsafe.Add(a, uint32(aP+dh)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(C)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e5
	Fn1048(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ab = aH
ah:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cB
	aZ = b + 1248
	ds = 4
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[9]))))
	ac = a0 * 12
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10])))
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[11])))
	if uint32(dt) <= uint32(K) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10]))) = K + a1
	du = *(*int32)(unsafe.Add(a, _consts[12]))
	dv = 7
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(K)>>4)))) = uint8(dv)
	L = K
aj:
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_convert_i32_u(L)
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	N = dy + L
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(ds)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(dx)
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 65536
	a2 = L + 16
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto ak
	}
	a4 = a3
al:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a4
	n = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a5 = base.I32_trunc_sat_f64_u(n)
	j = ab + a5
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(bY)
	dz = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dz)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(bJ)
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bZ
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bZ
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = cB
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = cA
	dA = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(dA)
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	if a6 != 0 {
		goto am
	}
	dB = 0
	dC = m.G0
	o = dC - 32
	m.G0 = o
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[25])))
	ad = Fn2635(m, E, E)
	a = m.M
	a7 = E << 3
	if a7 == dB {
		goto an
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+dE, ae+87360, a7)
an:
	if E < 1 {
		goto ao
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	af = 87360
	ag = dF
	ah = dG
ap:
	b0 = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if b0&-8796093022208 != -1618481116086272 {
		a8 = ah
		goto aq
	}
	dH = Fn2644(m, base.I32_wrap_i64(b0))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(dH)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b1
	fb = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = fb
	Fn2641(m, ad, ag, o)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = dI
aq:
	a9 = ag + 1
	if E != a9 {
		af = af + 8
		ag = a9
		ah = a8
		goto ap
	}
ao:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ad)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fe
	Fn1501(m, b+1168, b+528, 1057688, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
ar:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fg
	F = b + 1008
	ai = b + 496
	dK = m.G0
	i = dK - 48
	m.G0 = i
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if ba == 6 {
		goto as
	}
	if ba != 33 {
		goto at
	}
	dL = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	gh = *(*float64)(unsafe.Add(a, uint32(ai)))
	aj = bb + base.I32_trunc_sat_f64_u(gh)
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dM == dL {
		goto au
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dN != 0 {
		goto av
	}
au:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = b3
f:
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(i))) = b6
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b5
	Fn1170(m, F, i)
	a = m.M
v:
	m.G0 = i + 48
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(b7+-1) {
		goto aw
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto w
	}
x:
	Fn2564(m, 42, 68208)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4642648265865560064
	goto b
M:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eA
	x = b + 1360
	cO = 0
	cP = m.G0
	c = cP - 48
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	gb = *(*float64)(unsafe.Add(a, uint32(b+880)))
	T = aA + base.I32_trunc_sat_f64_u(gb)
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if cQ == cO {
		goto ax
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cR != 0 {
		goto ay
	}
ax:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = br
g:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	eB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eB
	aB = base.I32_wrap_i64(bt)
	if aB == 33 {
		goto az
	}
	if aB != 6 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
y:
	m.G0 = c + 48
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679414835186761728
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665131079630323712
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4657900691166068736
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679413735675133952
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658340495817179136
	goto b
ay:
	cS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aA+cS)))
	if r == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bs
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bs
		goto g
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto g
	}
	if r&4398046511104 != 0 {
		Fn2545(m, c+32, r)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto g
aA:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto y
az:
	eC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eD
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	gc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gc))
	goto y
c:
	m.G0 = b + 3456
	return
h:
	f3 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	f4 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	Fn2675(m, b+1392, b+160, 68312, 1109888)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	Fn2675(m, b+1168, b+144, 68112, 1109960)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = au
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f8
	Fn1729(m, b+1168, b+128, b+112, b+96)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ew == 0 {
		goto aB
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ga
	goto c
r:
	fz = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fA
	Fn2675(m, b+1168, b+272, 68264, 1109528)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cl
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fB
	am = base.I32_wrap_i64(cl)
	if am != 33 {
		goto aC
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fD
	A = b + 944
	eb = 0
	ec = m.G0
	f = ec - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	gj = *(*float64)(unsafe.Add(a, uint32(b+256)))
	an = bl + base.I32_trunc_sat_f64_u(gj)
	ed = *(*int32)(unsafe.Add(a, uint32(an)))
	if ed == eb {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ee != 0 {
		goto aE
	}
aD:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cm
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cm
i:
	co = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = co
	fE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fE
	bm = base.I32_wrap_i64(co)
	if bm == 33 {
		goto aF
	}
	if bm != 6 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665131079630323712
z:
	m.G0 = f + 48
	fH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fI
	eg = Fn2656(m, b+240, 7664, 6)
	a = m.M
	ay = base.F64_convert_i32_s(eg)
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ay
	if base.F64_eq(ay, float64(0)) != 0 {
		goto h
	}
	fJ = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fJ
	fK = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fK
	Fn2675(m, b+1312, b+224, 68264, 1109600)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fM
	Fn2675(m, b+1280, b+208, 68280, 1109672)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bn != 33 {
		goto aI
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fO
	B = b + 928
	ej = 0
	ek = m.G0
	g = ek - 48
	m.G0 = g
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	gl = *(*float64)(unsafe.Add(a, uint32(b+192)))
	ao = bo + base.I32_trunc_sat_f64_u(gl)
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if el == ej {
		goto aJ
	}
	em = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if em != 0 {
		goto aK
	}
aJ:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cp
j:
	cr = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cr
	fP = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fP
	bp = base.I32_wrap_i64(cr)
	if bp == 33 {
		goto aL
	}
	if bp != 6 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665131079630323712
A:
	m.G0 = g + 48
	fS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fT
	eo = Fn2656(m, b+176, 7648, 8)
	a = m.M
	cH = base.F64_convert_i32_s(eo)
aN:
	if base.F64_eq(cH, float64(0)) != 0 {
		goto h
	}
	fU = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fV
	Fn2675(m, b+1168, b+80, 68264, 1109744)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn2675(m, b+1168, b+64, 68280, 1109816)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = gn
	cs = 4679429128837922816
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f0
	Fn1736(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if es == 0 {
		goto aO
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f2
	goto c
N:
	if aC == 6 {
		goto aP
	}
	cz = float64(0)
aQ:
	aw = cz
	goto S
P:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aD+c0)))
	if s == 0 {
		bx = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bx
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bx
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn2545(m, d+32, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665148671816368128
	goto s
Q:
	eL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eM
	Fn1237(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	ge = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ge))
	goto s
aP:
	cz = float64(1)
	goto aQ
T:
	ax = base.F64_convert_i32_u(base.B2i32(2 < uint32(V&-5)) & base.B2i32(V&-129 != 67))
	goto Y
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aF+c8)))
	if t == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bH
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bH
		goto e
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = t
		goto e
	}
	if t&4398046511104 != 0 {
		Fn2545(m, e+32, t)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
X:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665148671816368128
	goto t
W:
	eS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eT
	Fn1237(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	gg = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gg))
	goto t
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aS = 72
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[9]))))
	Z = aR * 12
	I = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	if uint32(dk) <= uint32(I) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10]))) = I + aT
	dl = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(I)>>4)))) = uint8(aS)
	D = I
aS:
	J = aQ + D
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e7
	aU = b + 608
	l = *(*float64)(unsafe.Add(a, uint32(aU)))
	bR = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto m
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aT
	}
	bT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bT) {
		goto aU
	}
	bU = bT
aV:
	S = bU
B:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = dq + D
	*(*int32)(unsafe.Add(a, uint32(aY))) = 1
	if S == 0 {
		goto aW
	}
	bW = S
aX:
	*(*int64)(unsafe.Add(a, uint32(aY+dp)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(D)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e8
	Fn1048(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ab = aQ
	goto ah
aa:
	de = Fn2566(m, aK, aJ)
	a = m.M
	C = de
	goto ab
l:
	R = bK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto u
ac:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto l
	}
aY:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
aZ:
	R = base.I64_extend_i32_u(aO) | -2212217395085312
	goto u
ad:
	bN = 9221120237041090560
	goto ae
C:
	df = 0
	aM = Fn2544(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = aM + dg
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(k, float64(0))
	if uint64(bO) < 4294967296 {
		goto a0
	}
	aN = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	aO = aM
	goto aZ
a0:
	aN = 1
	goto a1
af:
	bP = -2243003720663040
	goto ag
aR:
	dm = Fn2566(m, aT, aS)
	a = m.M
	D = dm
	goto aS
m:
	S = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto B
aT:
	if base.F64_ge(l, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto m
	}
a2:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
a3:
	S = base.I64_extend_i32_u(aX) | -2212217395085312
	goto B
aU:
	bU = 9221120237041090560
	goto aV
D:
	dn = 0
	aV = Fn2544(m, dn, 4)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = aV + do
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(l, float64(0))
	if uint64(bV) < 4294967296 {
		goto a4
	}
	aW = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aW
	aX = aV
	goto a3
a4:
	aW = 1
	goto a5
aW:
	bW = -2243003720663040
	goto aX
ai:
	dw = Fn2566(m, a1, 7)
	a = m.M
	L = dw
	goto aj
ak:
	a4 = a2
	goto al
am:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a6)
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	dP = *(*int32)(unsafe.Add(a, _consts[2]))
	gi = *(*float64)(unsafe.Add(a, uint32(ai)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+base.I32_trunc_sat_f64_u(gi))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(int32(uint32(dR)>>4) & 1)
	goto v
at:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto v
av:
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bb+dO)))
	if u == 0 {
		b4 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = b4
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = b4
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		Fn2545(m, i+32, u)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
w:
	bc = b + 1232
	dT = 4
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[9]))))
	ak = bd * 12
	O = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	dU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	if uint32(dU) <= uint32(O) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10]))) = O + be
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	dW = 7
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(O)>>4)))) = uint8(dW)
	P = O
a7:
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_convert_i32_u(P)
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = dZ + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(dT)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bf = P + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto a8
	}
	bh = bg
a9:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bh
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fk
	Fn2675(m, b+1216, b+464, 328, 1109384)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	Fn1276(m, b+1168, b+448, b+432)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674286576
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto n
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ba
	}
	ca = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ca) {
		goto bb
	}
	cb = ca
bc:
	ap = cb
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ap
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	Fn1765(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cf = 4679412636163506176
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	Fn1558(m, b+1168, b+368, -199021106)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	Fn2675(m, b+1168, b+352, 68240, 1109456)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fu
	Fn1729(m, b+960, b+336, b+320, b+304)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(cj+-1) {
		goto bd
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) != 1 {
		goto o
	}
	goto h
aw:
	if b7 == 0 {
		goto x
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fi
	dS = Fn2550(m, b+480)
	a = m.M
	if dS == 0 {
		goto x
	}
	goto w
a6:
	dX = Fn2566(m, be, 7)
	a = m.M
	P = dX
	goto a7
a8:
	bh = bf
	goto a9
n:
	ap = b8<<43 | base.I64_extend_i32_u(a5) | -2251799813685248
	goto E
ba:
	if base.F64_ge(n, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto n
	}
be:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bf:
	ap = base.I64_extend_i32_u(bk) | -2212217395085312
	goto E
bb:
	cb = 9221120237041090560
	goto bc
F:
	d2 = 0
	bi = Fn2544(m, d2, 4)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	al = bi + d3
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(n, float64(0))
	if uint64(cc) < 4294967296 {
		goto bg
	}
	bj = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bj
	bk = bi
	goto bf
bg:
	bj = 1
	goto bh
o:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d9 == 0 {
		goto bi
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fy
	goto c
bd:
	if cj == 0 {
		goto o
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fw
	d8 = Fn2550(m, b+288)
	a = m.M
	if d8 != 0 {
		goto h
	}
	goto o
bi:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto c
aC:
	ay = base.F64_convert_i32_u(base.B2i32(2 < uint32(am&-5)) & base.B2i32(am&-129 != 67))
	goto aH
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(an)+4))
	v = *(*int64)(unsafe.Add(a, uint32(bl+ef)))
	if v == 0 {
		cn = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cn
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cn
		goto i
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
		goto i
	}
	if v&4398046511104 != 0 {
		Fn2545(m, f+32, v)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665148671816368128
	goto z
aF:
	fF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fG
	Fn1237(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	gk = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gk))
	goto z
aI:
	if bn == 6 {
		goto bj
	}
	cG = float64(0)
bk:
	cH = cG
	goto aN
aK:
	en = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bo+en)))
	if w == 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = cq
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = cq
		goto j
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = w
		goto j
	}
	if w&4398046511104 != 0 {
		Fn2545(m, g+32, w)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto j
aM:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665148671816368128
	goto A
aL:
	fQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fR
	Fn1237(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	gm = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gm))
	goto A
bj:
	cG = float64(1)
	goto bk
aO:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto c
aB:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto c
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a0, b, a1, a2, a3, a4, a5, e, o, J, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var l, w, bI, d, K, bJ, L, x, bK, bL, bM, bN, bO, bP, bQ, N int32
	var bR, O, P, y, p, bS, bT, bU, bV, q, bW, bX, r, Q, R, S int32
	var bY, bZ, b0, T, b1, z, U, V, b2, b3, A, B, C, b4, b5, b6 int32
	var b7, b8, W, X, Y, D, s, b9, ca, cb, n, t, Z, cc, aa, cd int32
	var E, ab, ac, ce, cf, ad, cg, ch, ci int32
	var c, cj, ck, ae, cl, cm, F, cn, co, G, cp, af, H, ag, ah, cq int64
	var cr, cs, ct, ai, aj, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, ak, al, am, u, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, an, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ao, ap int64
	var aq, ar, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, as, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, at, ea, au, j, av, aw, ax, ay, eb int64
	var ec, ed, ee, ef, eg, az, aA, eh, ei, aB, aC, aD, aE, aF, I, aG int64
	var aH, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, aI, aJ, aK int64
	var aL, aM, aN, aO, v, aP, i, aQ, aR, aS, ev, f, ew, ex, ey, ez int64
	var aT, aU, k, eA, eB, eC, eD, aV, aW, aX, eE, eF, eG, eH, eI, eJ float64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aY, aZ, g, eU, h float64
	_ = br
	a0 = m.G0
	b = a0 - 5616
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+1504)) < 131073 {
		goto f
	}
	Fn947(m, b+1504)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ck
	Fn739(m, b+3568, b+1080)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if 1 < uint64(ae+-1) {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto g
	}
h:
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	W = 72
	X = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[9]))))
	D = X * 12
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	if uint32(b9) <= uint32(s) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))) = s + Y
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(s)>>4)))) = uint8(W)
	n = s
w:
	t = b8 + n
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	aI = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Z = b + 152
	h = *(*float64)(unsafe.Add(a, uint32(Z)))
	aK = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto d
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	aM = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aM) {
		goto y
	}
	aN = aM
z:
	v = aN
i:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = cf + n
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	if v == 0 {
		goto A
	}
	aP = v
B:
	*(*int64)(unsafe.Add(a, uint32(ad+ce)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	aQ = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(n)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ev
	Fn841(m, b+1488, b+136, b+120, b+104, b+88)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ex
	Fn1109(m, b+1216, b+72, b+56, b+40, b+24)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	Fn2562(m, b+8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k
	F = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = F
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	e = a5 + l1
	eA = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = F
	eB = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eB
	eC = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = G
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	eD = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = base.I32_trunc_sat_f64_u(eD)
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ag = H & 4294967295
	if ag == af {
		goto C
	}
	J = base.B2i32(o != 0)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u((base.B2i32(ag != 0) | J) & 1)
E:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(ah+-1) {
		goto F
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto j
	}
b:
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cX
	if H == 0 {
		goto k
	}
	if H != 7 {
		goto G
	}
	if o == 0 {
		goto k
	}
G:
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cZ
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = k
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	eO = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ak
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = am
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = u
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	di = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = di
	Fn776(m, b+3568, l1, b+856, b+840, b+824, b+808, b+792, b+776, b+760, b+744, b+728, b+712, b+696, b+680)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dj
	an = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(l5))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = an
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = 0
	if 33030144 <= uint32(b+3568) {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bp-(b+3568)) < 131073 {
		goto l
	}
	Fn947(m, b+3568)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dm
	br = Fn2550(m, b+664)
	a = m.M
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dn
	eP = *(*float64)(unsafe.Add(a, uint32(e)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eP
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if bs == 0 {
		goto I
	}
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dr
	Fn1577(m, b+3568, b+648, 67704, b+632, 1315664, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dv
	Fn2675(m, b+1488, b+616, 69896, 1315736)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l6))) = dx
	Fn757(m, b+1472, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dz
	Fn742(m, b+3568, b+600)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	Fn751(m, b+1456, b+584)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if by == 0 {
		goto J
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aq
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ar
	Fn1577(m, b+3568, b+568, 72640, b+552, 1315808, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dJ
	Fn752(m, b+3568, l1, b+536, b+520, b+504)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dL
	Fn2675(m, b+3568, b+488, 69896, 1315880)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = as
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dM
	if base.I32_wrap_i64(as) == 0 {
		goto K
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dQ
	Fn1577(m, b+1376, b+472, 87920, b+456, 1315952, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dU
	Fn740(m, b+3568, b+440, b+424)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dW
	Fn763(m, b+3568, l1, b+408)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = k
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dY
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+752)))
	eQ = *(*float64)(unsafe.Add(a, uint32(e)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d1
	Fn2675(m, b+1344, b+392, 69896, 1316024)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d7
	Fn1732(m, b+3568, b+376, b+360, b+344)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d9
	Fn294(m, b+3568, l1, b+328)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	eR = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ea
	l = b + 1104
	w = b + 312
	bI = m.G0
	d = bI - 48
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if K == 6 {
		goto L
	}
	if K != 33 {
		goto M
	}
	bJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	eS = *(*float64)(unsafe.Add(a, uint32(w)))
	x = L + base.I32_trunc_sat_f64_u(eS)
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if bK == bJ {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bL != 0 {
		goto O
	}
N:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
c:
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	Fn1170(m, l, d)
	a = m.M
m:
	m.G0 = d + 48
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(ay+-1) {
		goto P
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto n
	}
o:
	Fn2564(m, 42, 68208)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if ae == 0 {
		goto h
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	a4 = Fn2550(m, b+1064)
	a = m.M
	if a4 == 0 {
		goto h
	}
	goto g
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	if o != 0 {
		goto Q
	}
	aV = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aV
	if o == 0 {
		goto E
	}
	J = 1
	goto D
Q:
	aV = float64(1)
	goto R
j:
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ct
	Fn2675(m, b+1360, b+1032, 105512, 1314872)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if a8 == 2 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 0
p:
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cv
	Fn2675(m, b+1328, b+1016, 98976, 1314944)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if ba != 0 {
		goto T
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(eF) == 0 {
		goto U
	}
T:
	cw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cx
	Fn2675(m, b+3568, b+1000, 98976, 1315016)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cy
	eG = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = eG
U:
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cA
	Fn2675(m, b+3568, b+984, 91384, 1315088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if bd != 0 {
		goto V
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto W
	}
V:
	cB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cC
	Fn2675(m, b+3568, b+968, 91384, 1315160)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cD
	eI = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eI
W:
	cE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	Fn2675(m, b+3568, b+952, 91528, 1315232)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if bg != 0 {
		goto X
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(eJ) == 0 {
		goto Y
	}
X:
	cG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cH
	Fn2675(m, b+3568, b+936, 91528, 1315304)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cI
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eK
Y:
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	Fn2675(m, b+3568, b+920, 99368, 1315376)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if bj != 0 {
		goto Z
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(eL) == 0 {
		goto aa
	}
Z:
	cL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cM
	Fn2675(m, b+3568, b+904, 99368, 1315448)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cN
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eM
aa:
	cO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cP
	Fn2675(m, b+3568, b+888, 100040, 1315520)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if bm != 0 {
		goto ab
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto b
	}
ab:
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cR
	Fn2675(m, b+1312, b+872, 100040, 1315592)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cT
	goto b
F:
	if ah == 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cr
	a6 = Fn2550(m, b+1048)
	a = m.M
	if a6 == 0 {
		goto b
	}
	goto j
S:
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(eE) != 1 {
		goto p
	}
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ai
	goto p
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	goto H
K:
	Fn2564(m, 42, 67664)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2564(m, 42, 67664)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2564(m, 42, 67664)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	eT = *(*float64)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+base.I32_trunc_sat_f64_u(eT))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bP)>>4) & 1)
	goto m
M:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto m
O:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(L+bM)))
	if j == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = av
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		Fn2545(m, d+32, j)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
n:
	N = b + 3568
	bR = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[9]))))
	y = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	if uint32(bS) <= uint32(p) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = p + P
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(p)>>4)))) = uint8(bU)
	q = p
ad:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(q)
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	r = bX + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Q = q + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto ae
	}
	S = R
af:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eg
	Fn2675(m, b+3568, b+280, 328, 1316096)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aA
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	Fn1276(m, b+3568, b+264, b+248)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto e
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ag
	}
	aD = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aD) {
		goto ah
	}
	aE = aD
ai:
	I = aE
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	Fn1765(m, b+3568, b+232, b+216, b+200, 1, b+1096)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = em
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 0 {
		goto aj
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eq
	A = b + 184
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto r
	}
	if B&2147483519 == 67 {
		goto r
	}
	eU = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eU) != 0) != 0 {
		C = A
		goto ak
	}
r:
	C = b + 168
ak:
	er = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = es
al:
	m.G0 = b + 5616
	return
P:
	if ay == 0 {
		goto o
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ec
	bQ = Fn2550(m, b+296)
	a = m.M
	if bQ == 0 {
		goto o
	}
	goto n
ac:
	bV = Fn2566(m, P, 7)
	a = m.M
	q = bV
	goto ad
ae:
	S = Q
	goto af
e:
	I = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto q
ag:
	if base.F64_ge(g, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
am:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	V = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
an:
	I = base.I64_extend_i32_u(V) | -2212217395085312
	goto q
ah:
	aE = 9221120237041090560
	goto ai
s:
	b0 = 0
	T = Fn2544(m, b0, 4)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	z = T + b1
	aF = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(g, float64(0))
	if uint64(aF) < 4294967296 {
		goto ao
	}
	U = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	V = T
	goto an
ao:
	U = 1
	goto ap
aj:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto al
v:
	cb = Fn2566(m, Y, W)
	a = m.M
	n = cb
	goto w
d:
	v = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
x:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
aq:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	ac = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ar:
	v = base.I64_extend_i32_u(ac) | -2212217395085312
	goto i
y:
	aN = 9221120237041090560
	goto z
t:
	cc = 0
	aa = Fn2544(m, cc, 4)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	E = aa + cd
	aO = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(aO) < 4294967296 {
		goto as
	}
	ab = 2
at:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ab
	ac = aa
	goto ar
as:
	ab = 1
	goto at
A:
	aP = -2243003720663040
	goto B
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bi, b, bj, bk, L, N, i, bl, bm, c, O, t, bn, bo, bp, P int32
	var bq, Q, br, bs, bt, bu, bv, bw, bx, by, bz, u, bA, bB, bC, v int32
	var bD, bE, bF, bG, R, S, bH, q, bI, bJ, bK, bL, r, w, j, bM int32
	var bN, d, T, x, bO, bP, bQ, U, bR, V, bS, bT, y, bU, bV, bW int32
	var bX, bY, z, bZ, b0, b1, A, b2, b3, W, X, k, b4, b5, e, Y int32
	var B, b6, b7, b8, Z, b9, aa, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj int32
	var n, o, ck, cl, ab, f, ac, ad, cm, cn, co, cp, cq, ae, cr, C int64
	var cs, ct, cu, D, cv, cw, cx, af, cy, cz, cA, cB, cC, cD, l, ag int64
	var cE, cF, cG, cH, ah, cI, cJ, ai, cK, cL, aj, cM, cN, ak, al, cO int64
	var cP, cQ, cR, cS, cT, am, an, cU, cV, cW, cX, cY, cZ, ao, ap, c0 int64
	var c1, c2, c3, c4, c5, c6, E, c7, c8, c9, da, db, dc, F, dd, aq int64
	var de, df, dg, dh, G, di, dj, dk, dl, ar, dm, dn, do, dp, dq, dr int64
	var as, ds, dt, du, dv, at, H, au, dw, dx, av, g, aw, ax, dy, dz int64
	var dA, dB, dC, dD, ay, I, dE, dF, dG, az, dH, dI, dJ, dK, dL, dM int64
	var aA, dN, dO, dP, dQ, aB, aC, aD, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, aE, d1, d2, d3, d4, d5, d6, d7, d8, p, d9, ea, aF, h int64
	var aG, aH, eb, ec, ed, ee, ef, aI, eg, J, eh, ei, ej, K, ek, el int64
	var em, aJ, en, eo, ep, eq, er, es, et, eu, ev, ew, aK int64
	var ex, ey, ez, aL, aM, aN, aO, aP, aQ, aR, aS, s, eA, eB, eC, eD float64
	var aT, aU, aV, aW, aX, aY, eE, eF, eG, eH, aZ, a0, a1, a2, a3, a4 float64
	var a5, a6, a7, a8, a9, eI, eJ, eK, ba, bb, bc, bd, be, bf, bg, bh float64
	_ = bw
	bi = m.G0
	b = bi - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+960)) < 131073 {
		goto s
	}
	Fn947(m, b+960)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
s:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if o != n {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
t:
	C = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	cs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cs
	if 1 < uint64(C+-1) {
		goto S
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto u
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	cv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cv
	if 1 < uint64(D+-1) {
		goto T
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto v
	}
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(af+-1) {
		goto U
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto w
	}
g:
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bw = base.B2i32(l == 0)
	if l == 0 {
		goto V
	}
	if l != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto h
	}
V:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag == 0 {
		goto x
	}
	if ag != 7 {
		goto h
	}
	eA = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(eA) == 0 {
		goto x
	}
h:
	cE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cF
	bx = Fn2656(m, b+656, 89264, 6)
	a = m.M
	if bx != 0 {
		goto W
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cH
	by = Fn2656(m, b+640, 89424, 5)
	a = m.M
	if by == 0 {
		goto i
	}
W:
	switch base.I32_wrap_i64(l) {
	case 0:
		goto X
	default:
	case 7:
		goto Y
	}
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ah == 0 {
		goto y
	}
	if ah != 7 {
		goto Z
	}
	eB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto y
	}
Z:
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	Fn789(m, b+928, b+608)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if u < 6 {
		goto j
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eC) == 0) != 0 {
		goto j
	}
	if u|128 == 195 {
		goto j
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cL
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	Fn1255(m, b+912, b+592, b+576)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
aa:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	cO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cP
	Fn1296(m, b+944, b+560, b+544)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
ab:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cR
	if l == 0 {
		goto z
	}
	if l != 7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto z
	}
ac:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cT
	Fn789(m, b+928, b+528)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if v < 6 {
		goto k
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eD) == 0) != 0 {
		goto k
	}
	if v|128 == 195 {
		goto k
	}
	am = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	Fn1255(m, b+880, b+512, b+496)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cX
ad:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c1
	Fn1296(m, b+880, b+480, b+464)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c3
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c6
	E = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	if 1 < uint64(E+-1) {
		goto ae
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l9)))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto l
	}
A:
	G = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	di = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = di
	if 1 < uint64(G+-1) {
		goto af
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto B
	}
C:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ar == 0 {
		goto ag
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dp
	Fn1577(m, b+880, b+368, 4392, b+352, 1201544, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dr
	as = ar
ah:
	if base.I32_wrap_i64(as) == 0 {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dv
	Fn1577(m, b+880, b+336, 92904, b+320, 1201616, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
x:
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if at == 0 {
		goto aj
	}
	if at != 7 {
		r = l5
		goto D
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(eE) != 0 {
		r = l5
		goto D
	}
aj:
	r = l6
D:
	H = *(*int64)(unsafe.Add(a, uint32(r)+8))
	au = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = au
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = au
	w = base.I32_wrap_i64(H)
	if w != 33 {
		goto ak
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	j = b + 800
	bM = 0
	bN = m.G0
	d = bN - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	eF = *(*float64)(unsafe.Add(a, uint32(b+304)))
	x = T + base.I32_trunc_sat_f64_u(eF)
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if bO == bM {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bP != 0 {
		goto am
	}
al:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = av
b:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	dy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dy
	U = base.I32_wrap_i64(ax)
	if U == 33 {
		goto an
	}
	if U != 6 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
E:
	m.G0 = d + 48
	dB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	bR = Fn2656(m, b+288, 7648, 8)
	a = m.M
	V = base.B2i32(bR == 0)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(V)
	dD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dD
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ay
	eH = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_eq(eH, float64(0)) != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if w != 5 {
		goto ar
	}
	aZ = float64(0)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aZ
aq:
	I = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	dE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dE
	if 1 < uint64(I+-1) {
		goto at
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto F
	}
m:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dM
	aA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(aA+-1) {
		goto au
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l9)))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto G
	}
H:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aD+-1) {
		goto av
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a7 = float64(0)
	z = base.F64_gt(a6, a7) | base.F64_lt(a6, a7)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(z)
aw:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if bZ == 0 {
		goto ax
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	Fn1577(m, b+880, b+192, 94016, b+176, 1201760, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d0
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aE+-1) {
		goto ay
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a9 = float64(0)
	A = base.F64_gt(a8, a9) | base.F64_lt(a8, a9)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(A)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if b2 == 0 {
		goto az
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d6
	Fn1577(m, b+880, b+144, 92952, b+128, 1201832, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d8
	p = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if p != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
K:
	J = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	eh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eh
	if 1 < uint64(J+-1) {
		goto aB
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto L
	}
n:
	K = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	ek = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ek
	if 1 < uint64(K+-1) {
		goto aC
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+928))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto M
	}
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aJ+-1) {
		goto aD
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto p
	}
q:
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eu
	Fn791(m, b+880, b, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
aE:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 3008
	return
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	ex = *(*float64)(unsafe.Add(a, uint32(l7)))
	L = base.B2i32(o != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ex) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(L)
	if L != 1 {
		goto t
	}
	N = base.I32_wrap_i64(o)
	if N != 33 {
		goto aF
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cl
	i = b + 896
	bl = 0
	bm = m.G0
	c = bm - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	ey = *(*float64)(unsafe.Add(a, uint32(b+768)))
	t = O + base.I32_trunc_sat_f64_u(ey)
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if bn == bl {
		goto aG
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bo != 0 {
		goto aH
	}
aG:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
c:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	cm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cm
	P = base.I32_wrap_i64(ad)
	if P == 33 {
		goto aI
	}
	if P != 6 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
N:
	m.G0 = c + 48
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	bq = Fn2656(m, b+752, 7648, 8)
	a = m.M
	Q = base.B2i32(bq == 0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(Q)
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	goto t
aF:
	Q = base.B2i32(N != 6)
	goto aK
aH:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(O+bp)))
	if f == 0 {
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2545(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
aJ:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto N
aI:
	cn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = co
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	ez = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ez))
	goto N
u:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if base.I32_wrap_i64(o) != 5 {
		goto aL
	}
	aN = float64(0)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aN
	goto e
S:
	if C == 0 {
		goto e
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cu
	br = Fn2550(m, b+736)
	a = m.M
	if br == 0 {
		goto e
	}
	goto u
aL:
	aN = float64(1)
	goto aM
v:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	if base.I32_wrap_i64(o) != 2 {
		goto aN
	}
	aQ = float64(0)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aQ
	goto f
T:
	if D == 0 {
		goto f
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	bs = Fn2550(m, b+720)
	a = m.M
	if bs == 0 {
		goto f
	}
	goto v
aN:
	aQ = float64(1)
	goto aO
O:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ew
	Fn791(m, b+880, b, b+624)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto aE
ai:
	Fn2564(m, 42, 67664)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2564(m, 42, 67664)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2564(m, 42, 67664)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bu == 0 {
		goto aP
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	Fn1577(m, b+880, b+688, 68552, b+672, 1200536, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
U:
	if af == 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cz
	bt = Fn2550(m, b+704)
	a = m.M
	if bt == 0 {
		goto g
	}
	goto w
X:
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto O
	}
	goto i
Y:
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto i
	}
	goto O
y:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	goto ab
j:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cN
	goto aa
k:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cZ
	goto ad
l:
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	Fn2675(m, b+880, b+432, 4392, 1201472)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	dd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dd
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq != 1 {
		goto aQ
	}
	q = base.B2i32(F == 1) & base.F64_eq(aV, aW)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(q)
	goto A
ae:
	if E == 0 {
		goto l
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c8
	bF = Fn2550(m, b+448)
	a = m.M
	if bF != 0 {
		goto A
	}
	goto l
aQ:
	R = base.I32_wrap_i64(F)
	S = base.I32_wrap_i64(aq)
	if S&-129 != 67 {
		goto aR
	}
	if R&-129 == 67 {
		de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = de
		df = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+912))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(b)+920))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = dh
		bH = Fn2657(m, b+416, b+400)
		a = m.M
		q = bH
		goto r
	}
aR:
	if S != R {
		q = 0
		goto r
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(aV) == base.I32_trunc_sat_f64_u(aW))
	goto r
B:
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	as = dl
	goto ah
af:
	if G == 0 {
		goto C
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dk
	bI = Fn2550(m, b+384)
	a = m.M
	if bI == 0 {
		goto C
	}
	goto B
ak:
	V = base.B2i32(w != 6)
	goto ap
am:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = *(*int64)(unsafe.Add(a, uint32(T+bQ)))
	if g == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2545(m, d+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto E
an:
	dz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dA
	Fn1237(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	eG = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eG))
	goto E
ar:
	aZ = float64(1)
	goto as
F:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(az+-1) {
		goto aS
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a3 = float64(0)
	y = base.F64_gt(a2, a3) | base.F64_lt(a2, a3)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(y)
	goto m
at:
	if I == 0 {
		goto m
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dG
	bS = Fn2550(m, b+272)
	a = m.M
	if bS == 0 {
		goto m
	}
	goto F
aS:
	if base.B2i32(az == 0) != 0 {
		y = 0
		goto P
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dI
	bT = Fn2550(m, b+256)
	a = m.M
	y = bT
	goto P
G:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	Fn2675(m, b+880, b+224, 94016, 1201688)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	goto aw
au:
	if aA == 0 {
		goto H
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	bU = Fn2550(m, b+240)
	a = m.M
	if bU == 0 {
		goto H
	}
	goto G
av:
	if base.B2i32(aD == 0) != 0 {
		z = 0
		goto I
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dS
	bY = Fn2550(m, b+208)
	a = m.M
	z = bY
	goto I
aT:
	Fn2564(m, 42, 67664)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn2564(m, 42, 67664)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2564(m, 42, 67664)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if base.B2i32(aE == 0) != 0 {
		A = 0
		goto J
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	b1 = Fn2550(m, b+160)
	a = m.M
	A = b1
	goto J
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	eI = *(*float64)(unsafe.Add(a, uint32(l8)))
	W = base.B2i32(p != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eI) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(W)
	if W != 1 {
		goto K
	}
	X = base.I32_wrap_i64(p)
	if X != 33 {
		goto aU
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	k = b + 784
	b4 = 0
	b5 = m.G0
	e = b5 - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	eJ = *(*float64)(unsafe.Add(a, uint32(b+112)))
	B = Y + base.I32_trunc_sat_f64_u(eJ)
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b6 == b4 {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b7 != 0 {
		goto aW
	}
aV:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aF
d:
	aH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	eb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eb
	Z = base.I32_wrap_i64(aH)
	if Z == 33 {
		goto aX
	}
	if Z != 6 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
Q:
	m.G0 = e + 48
	ee = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	b9 = Fn2656(m, b+96, 7648, 8)
	a = m.M
	aa = base.B2i32(b9 == 0)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aa)
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	eg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eg
	goto K
aU:
	aa = base.B2i32(X != 6)
	goto aZ
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = *(*int64)(unsafe.Add(a, uint32(Y+b8)))
	if h == 0 {
		aG = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aG
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aG
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2545(m, e+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
aY:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto Q
aX:
	ec = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ed
	Fn1237(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	eK = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eK))
	goto Q
L:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if base.I32_wrap_i64(p) != 5 {
		goto a0
	}
	bc = float64(0)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bc
	goto n
aB:
	if J == 0 {
		goto n
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ej
	ca = Fn2550(m, b+80)
	a = m.M
	if ca == 0 {
		goto n
	}
	goto L
a0:
	bc = float64(1)
	goto a1
M:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	if base.I32_wrap_i64(p) != 2 {
		goto a2
	}
	bf = float64(0)
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bf
	goto o
aC:
	if K == 0 {
		goto o
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	cb = Fn2550(m, b+64)
	a = m.M
	if cb == 0 {
		goto o
	}
	goto M
a2:
	bf = float64(1)
	goto a3
p:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cd == 0 {
		goto aT
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	Fn1577(m, b+880, b+32, 320, b+16, 1201904, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto q
aD:
	if aJ == 0 {
		goto q
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eo
	cc = Fn2550(m, b+48)
	a = m.M
	if cc == 0 {
		goto q
	}
	goto p
	goto p
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, b, bQ, bR, w, c, x, ad, bS, J, bT, bU, bV, bW, ae, af int32
	var bX, ag, bY, bZ, ah, b0, b1, b2, b3, K, b4, b5, ai, aj, ak, L int32
	var y, b6, b7, b8, r, z, al, b9, am, ca, N, an, ao, cb, cc, ap int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aq, co, cp, cq, cr int32
	var ar, cs, ct, as, cu, at, au, cv, cw, O, cx, cy, cz, cA, cB, cC int32
	var av, cD, aw, ax, cE, cF, ay, az, aA, P, A, cG, cH, cI, s, B int32
	var aB, cJ, aC, cK, Q, aD, aE, cL, cM, aF, cN, cO, cP, aG, aH, aI int32
	var R, C, cQ, cR, cS, t, D, aJ, cT, aK, cU, S, aL, aM, cV, cW int32
	var aN, cX, cY, cZ int32
	var i, aO, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, o, T, da, db int64
	var dc, U, dd, de, aP, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, V, aQ, dt, du, W, dv, dw, dx, aR, dy, E, dz, dA int64
	var dB, dC, aS, aT, aU, aV, aW, F, aX, j, aY, dD, dE, dF, dG, dH int64
	var dI, dJ, X, aZ, dK, dL, dM, u, dN, dO, dP, dQ, dR, a0, dS, dT int64
	var Y, a1, dU, dV, dW, v, dX, dY, dZ, d0, d1, a2, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, a3, a4, ed, ee, a5, ef, eg, a6, a7 int64
	var a8, a9, ba, bb, bc, G, bd, k, be, bf, bg, eh, bh, bi, d, ei int64
	var ej, bj, bk, bl, bm, bn, bo, bp, H, bq, l, br, bs, bt, ek, bu int64
	var bv, e, el, em int64
	var p, Z, bw, bx, aa, by, q, bz, bA, en, bB, eo, ab, bC, bD, bE float64
	var bF, bG, ep, I, bH, f, eq, er, bI, bJ, bK, es, et, eu, bL, bM float64
	var bN, ev, ew, ex, ey, ac, bO, ez, n, g, h float64
	_ = cf
	bP = m.G0
	b = bP - 5424
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bQ-(b+1312)) < 131073 {
		goto m
	}
	Fn947(m, b+1312)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	c = w + l1
	Z = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = Z
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO != 1 {
		goto L
	}
	bx = float64(0)
	if x != 1 {
		n = bx
		goto b
	}
	if base.F64_ne(bw, Z) != 0 {
		n = bx
		goto b
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = p
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	aa = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto M
	}
	by = float64(0)
	if base.F64_gt(aa, by)|base.F64_lt(aa, by) != 1 {
		goto e
	}
N:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c9
	Fn2675(m, b+1296, b+832, 87664, 1375424)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	ae = base.B2i32(o != 1)
	q = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	af = ae | base.F64_ne(q, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(af)
	if af != 1 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ae | base.F64_ne(q, float64(27)))
O:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	da = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = da
	if 1 < uint64(T+-1) {
		goto P
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto o
	}
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = W
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dv
	if 1 < uint64(W+-1) {
		goto Q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto p
	}
q:
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	I = ep
	E = dy
R:
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = E
	if 1 < uint64(E+-1) {
		goto S
	}
	bH = float64(0)
	if base.F64_gt(I, bH)|base.F64_lt(I, bH) == 1 {
		goto r
	}
g:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dH
	Fn242(m, b+3376, l1, b+560)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = base.B2i32(o != 1)
	if o != 1 {
		goto s
	}
	if base.F64_ne(q, float64(13)) != 0 {
		goto s
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dJ
	Fn2675(m, b+3376, b+544, 87816, 1376216)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l2))) = aZ
	if base.I32_wrap_i64(X) != 7 {
		goto t
	}
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eq) != 0 {
		goto t
	}
	bI = float64(0)
	u = 7
T:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bI
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u
	if 1 < uint64(u+-1) {
		goto U
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto u
	}
v:
	aG = 72
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[9]))))
	R = aH * 12
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if uint32(cQ) <= uint32(C) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))) = C + aI
	cR = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(C)>>4)))) = uint8(aG)
	t = C
W:
	D = w + t
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bj = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	aJ = b + 480
	h = *(*float64)(unsafe.Add(a, uint32(aJ)))
	bl = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto h
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	bn = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bn) {
		goto Y
	}
	bo = bn
Z:
	H = bo
w:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = cW + t
	*(*int32)(unsafe.Add(a, uint32(aN))) = 1
	if H == 0 {
		goto aa
	}
	bq = H
ab:
	*(*int64)(unsafe.Add(a, uint32(aN+cV)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = l
	br = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = br
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(t)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ek
	Fn841(m, b+3376, b+464, b+448, b+432, b+416)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bv
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	Fn1109(m, b+1088, b+400, b+384, b+368, b+352)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = em
	Fn2562(m, b+336)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	ay = 72
	az = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[9]))))
	P = az * 12
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	if uint32(cG) <= uint32(A) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))) = A + aA
	cH = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(A)>>4)))) = uint8(ay)
	s = A
ad:
	B = w + s
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	a6 = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	aB = b + 256
	g = *(*float64)(unsafe.Add(a, uint32(aB)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto j
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ae
	}
	ba = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ba) {
		goto af
	}
	bb = ba
ag:
	G = bb
x:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = cM + s
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	if G == 0 {
		goto ah
	}
	bd = G
ai:
	*(*int64)(unsafe.Add(a, uint32(aF+cL)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
	be = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(s)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eh
	Fn841(m, b+3376, b+240, b+224, b+208, b+192)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bi
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	Fn1109(m, b+944, b+176, b+160, b+144, b+128)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	Fn2562(m, b+112)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 5424
	return
L:
	ad = base.I32_wrap_i64(aO)
	if ad&-129 != 67 {
		goto aj
	}
	if x&127 == 67 {
		goto ak
	}
aj:
	if ad == x {
		goto al
	}
	n = float64(0)
	goto b
ak:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c3
	bS = Fn2657(m, b+880, b+864)
	a = m.M
	if bS != 0 {
		goto n
	}
	n = float64(0)
	goto b
al:
	if base.I32_trunc_sat_f64_u(bw) == base.I32_trunc_sat_f64_u(Z) {
		goto n
	}
	n = float64(0)
	goto b
e:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	Fn242(m, b+3376, l1, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2048)) = uint8(bV)
	*(*int64)(unsafe.Add(a, uint32(c)+2040)) = 4607182418800017408
	n = float64(0)
	goto b
M:
	if J&255 == 0 {
		goto e
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c5
	bT = Fn2550(m, b+848)
	a = m.M
	if bT != 0 {
		goto N
	}
	goto e
o:
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	ag = base.B2i32(o == 1) & base.F64_eq(q, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ag)
	if ag != 1 {
		goto am
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = de
	Fn2675(m, b+3376, b+800, 68552, 1375496)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = en
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	df = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = df
	bZ = Fn2656(m, b+784, 94120, 4)
	a = m.M
	if bZ != 0 {
		ab = float64(1)
		V = U
		goto y
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dh
	ah = Fn2656(m, b+768, 82856, 6)
	a = m.M
	if ah == 0 {
		goto an
	}
	if ah != 0 {
		goto ao
	}
	bB = float64(0)
ap:
	ab = bB
	V = U
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ab
am:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aQ+-1) {
		goto aq
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bD = float64(0)
	K = base.F64_gt(bC, bD) | base.F64_lt(bC, bD) ^ 1
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(K)
	goto f
P:
	if T == 0 {
		goto f
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dc
	bX = Fn2550(m, b+816)
	a = m.M
	if bX == 0 {
		goto f
	}
	goto o
an:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dj
	Fn2675(m, b+1264, b+752, 68552, 1376072)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dn
	Fn2675(m, b+1232, b+736, 87856, 1376144)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dr
	Fn503(m, b+3376, b+720, b+704)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	ab = eo
	V = ds
	goto y
ao:
	bB = float64(1)
	goto ap
aq:
	if base.B2i32(aQ == 0) != 0 {
		K = 1
		goto z
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = du
	b3 = Fn2550(m, b+688)
	a = m.M
	K = base.B2i32(b3 == 0)
	goto z
p:
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aR
	bG = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bG
	I = bG
	E = aR
	goto R
Q:
	if W == 0 {
		goto q
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dx
	b4 = Fn2550(m, b+672)
	a = m.M
	if b4 == 0 {
		goto q
	}
	goto p
r:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aj = 72
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[9]))))
	L = ai * 12
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	if uint32(b6) <= uint32(y) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))) = y + ak
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(y)>>4)))) = uint8(aj)
	r = y
as:
	z = w + r
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dC
	al = b + 640
	f = *(*float64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto k
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto at
	}
	aU = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aU) {
		goto au
	}
	aV = aU
av:
	F = aV
A:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = cc + r
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	if F == 0 {
		goto aw
	}
	aX = F
ax:
	*(*int64)(unsafe.Add(a, uint32(ap+cb)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(r)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dD
	Fn745(m, b+3376, l1, b+624, b+608, b+592, b+576)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto g
S:
	if E == 0 {
		goto g
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dA
	b5 = Fn2550(m, b+656)
	a = m.M
	if b5 == 0 {
		goto g
	}
	goto r
ar:
	b8 = Fn2566(m, ak, aj)
	a = m.M
	r = b8
	goto as
k:
	F = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto A
at:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
ay:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
az:
	F = base.I64_extend_i32_u(ao) | -2212217395085312
	goto A
au:
	aV = 9221120237041090560
	goto av
B:
	b9 = 0
	am = Fn2544(m, b9, 4)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	N = am + ca
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(f, float64(0))
	if uint64(aW) < 4294967296 {
		goto aA
	}
	an = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	ao = am
	goto az
aA:
	an = 1
	goto aB
aw:
	aX = -2243003720663040
	goto ax
c:
	n = float64(1)
	goto b
d:
	cC = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if av == cC {
		goto C
	}
	if uint32(l1) < uint32(av) {
		goto aC
	}
	cD = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = int32(uint32(l1) >> 5)
	ax = cD + aw&134217472 + aw&224
	ef = *(*int64)(unsafe.Add(a, uint32(ax)))
	eg = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eg^-1) == 0 {
		goto C
	}
aC:
	cE = *(*int32)(unsafe.Add(a, _consts[8]))
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(l1)>>9)))) = uint8(cF)
C:
	goto c
s:
	if o != 1 {
		goto D
	}
	if base.F64_ne(q, float64(31)) != 0 {
		goto D
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dT
	Fn2675(m, b+3376, b+320, 87816, 1376720)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l2))) = a1
	if base.I32_wrap_i64(Y) != 7 {
		goto E
	}
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(et) != 0 {
		goto E
	}
	bL = float64(0)
	v = 7
aD:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bL
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = v
	if 1 < uint64(v+-1) {
		goto aE
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto F
	}
	goto i
t:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dL
	Fn2675(m, b+3376, b+528, 93936, 1376288)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	er = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	bI = er
	u = dM
	goto T
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = p
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dR
	Fn738(m, b+3376, l1, b+496)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = es
	if 2 < uint32(base.I32_wrap_i64(a0)) {
		goto d
	}
	goto c
U:
	if u == 0 {
		goto v
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	ci = Fn2550(m, b+512)
	a = m.M
	if ci == 0 {
		goto v
	}
	goto u
D:
	if o != 1 {
		goto G
	}
	if base.F64_ne(q, float64(27)) != 0 {
		goto G
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	ew = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d3
	Fn2675(m, b+3376, b+96, 68552, 1376864)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ex
	if 33030144 <= uint32(b+3376) {
		goto H
	}
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cp-(b+3376)) < 131073 {
		goto H
	}
	Fn947(m, b+3376)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
H:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	cr = Fn2656(m, b+80, 88144, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = p
	if cr == 0 {
		goto aF
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	cs = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2080)) = uint8(cs)
	ey = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*int64)(unsafe.Add(a, uint32(c)+2072)) = 0
	ct = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	if as == ct {
		goto I
	}
	if uint32(l1) < uint32(as) {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	at = int32(uint32(l1) >> 5)
	au = cu + at&134217472 + at&224
	d7 = *(*int64)(unsafe.Add(a, uint32(au)))
	d8 = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if d7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(d8^-1) == 0 {
		goto I
	}
aG:
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(l1)>>9)))) = uint8(cw)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = ey
	if 2 < uint32(ar) {
		goto d
	}
	goto c
E:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dV
	Fn2675(m, b+3376, b+304, 93936, 1376792)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	bL = eu
	v = dW
	goto aD
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = p
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d1
	Fn738(m, b+3376, l1, b+272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = ev
	if 2 < uint32(base.I32_wrap_i64(a2)) {
		goto d
	}
	goto c
aE:
	if v == 0 {
		goto i
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dZ
	cm = Fn2550(m, b+288)
	a = m.M
	if cm == 0 {
		goto i
	}
	goto F
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto aH
	}
	bO = float64(0)
	if base.F64_gt(ac, bO)|base.F64_lt(ac, bO) != 1 {
		goto l
	}
aI:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	Fn2675(m, b+3376, b+48, 87736, 1376936)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn2675(m, b+1248, b+32, 96888, 1377008)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	Fn701(m, b+3376, b+16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = ez
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto c
	}
	goto d
aF:
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = ew
	if 2 < uint32(aq&255) {
		goto d
	}
	goto c
l:
	cy = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(c)+2056)) = 0
	goto d
aH:
	if O&255 == 0 {
		goto l
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	cx = Fn2550(m, b+64)
	a = m.M
	if cx != 0 {
		goto aI
	}
	goto l
ac:
	cI = Fn2566(m, aA, ay)
	a = m.M
	s = cI
	goto ad
j:
	G = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto x
ae:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
aJ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aK:
	G = base.I64_extend_i32_u(aE) | -2212217395085312
	goto x
af:
	bb = 9221120237041090560
	goto ag
J:
	cJ = 0
	aC = Fn2544(m, cJ, 4)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = aC + cK
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(g, float64(0))
	if uint64(bc) < 4294967296 {
		goto aL
	}
	aD = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aD
	aE = aC
	goto aK
aL:
	aD = 1
	goto aM
ah:
	bd = -2243003720663040
	goto ai
V:
	cS = Fn2566(m, aI, aG)
	a = m.M
	t = cS
	goto W
h:
	H = bl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto w
X:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
aN:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	aM = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aO:
	H = base.I64_extend_i32_u(aM) | -2212217395085312
	goto w
Y:
	bo = 9221120237041090560
	goto Z
K:
	cT = 0
	aK = Fn2544(m, cT, 4)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	S = aK + cU
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(h, float64(0))
	if uint64(bp) < 4294967296 {
		goto aP
	}
	aL = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aL
	aM = aK
	goto aO
aP:
	aL = 1
	goto aQ
aa:
	bq = -2243003720663040
	goto ab
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c1, b, c2, c3, g, c4, as, at, Q, v, c5, c6, c7, c8, c, c9 int32
	var w, au, av, da, aw, db, ax, ay, dc, d, dd, az, de, aA, aB, df int32
	var dg, dh, aC, di, aD, aE, dj, dk, dl, aF, dm, aG, aH, dn, do, dp int32
	var dq, dr, aI, aJ, ds, aK, aL, dt, du, dv, dw, dx, dy, aM, dz, aN int32
	var aO, dA, dB, dC, aP, dD, aQ, dE, aR, aS, dF, dG, dH, x, dI, aT int32
	var aU, dJ, dK, dL, dM, dN, dO, dP, dQ, aV, aW, dR, aX, dS, aY, aZ int32
	var dT, dU, dV, dW, a0, dX, a1, a2, dY, dZ, a3, a4, r, R, d0, f int32
	var a5, d1, a6, S, d2, d3, d4, d5, d6, d7, d8, a7, d9, a8, a9, T int32
	var y, ea, eb, ec, ed, z, ee, ef, A, ba, bb, bc, eg, eh, ei, bd int32
	var ej, U, be, bf, ek, bg, el, V, bh, bi, em, W, en, bj, eo, bk int32
	var bl, ep, eq, bm, bn, bo, X, B, er, es, et, eu, p, ev, bp, C int32
	var bq, ew, ex, br, ey, bs, bt, ez, bu, bv, Y, D, eA, eB, eC, eD int32
	var E, eE, eF, F, bw, bx, by, n, eG, eH, bz, eI, eJ, k, eK, s int32
	var Z, bA, aa, eL, eM, eN, ab, ac, ad, eO, eP, bB, bC, eQ, bD, eR int32
	var bE, bF, ae, G, eS, eT, eU, eV, H, eW, eX, I, bG, bH, bI, q int32
	var eY, eZ, bJ, e0, e1, l, e2, t, af, bK, ag, e3, e4, e5, ah, ai int32
	var aj, e6, e7, bL, bM, e8, e9, fa, fb, bN, bO, bP, ak, J, fc, fd int32
	var fe, u, K, bQ, ff, bR, fg, al, bS, bT, fh, fi, bU, fj, fk, fl int32
	var fm, fn int32
	var e, bV, bW, fo, fp, L, fq, fr, N, fs, ft, fu, fv, bX, fw, fx int64
	var fy, fz, bY, bZ, fA, fB, fC, fD, b0, fE, fF, fG, b1, fH, fI, fJ int64
	var fK, fL, fM, b2, fN, fO, fP, fQ, am, fR, fS, fT, fU, fV, b3, b4 int64
	var fW, fX, b5, fY, fZ, an, f0, f1, f2, f3, f4, f5, f6, b6, f7, b7 int64
	var b8, b9, ca, f8, f9, ao, ga, gb, gc, gd, cb, ge, cc, o, cd, ce int64
	var cf, cg, gf, gg, gh, gi, gj, gk, ch, ci, gl, gm, cj, ck, cl, cm int64
	var cn, ap, co, cp, cq, cr, aq, cs, ct, gn, gp, gq, gr, O, gs, gt int64
	var gu, gv, gw, gx, cu, cv, gy, cw, gz, gA, gB, gC, gD, gE, gF, cx int64
	var cy, gG, cz, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var cA, cB, cC, cD, cE, P, cF, cG, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, cH int64
	var g5, h, i, cI, cJ, cK, cL, g6, cM, cN, g7, cO, g8, cP, cQ, cR float64
	var g9, ha, cS, cT, cU, cV, hb, ar, cW, hc, hd, he, cX, cY, cZ, hf float64
	var c0, hg, hh, hi, j float64
	c1 = m.G0
	b = c1 - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c2-(b+1040)) < 131073 {
		goto r
	}
	Fn947(m, b+1040)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
r:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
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
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	c4 = 12
	as = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[9]))))
	Q = as * c4
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	if uint32(c5) <= uint32(v) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))) = v + at
	c6 = *(*int32)(unsafe.Add(a, _consts[12]))
	c7 = 37
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(v)>>4)))) = uint8(c7)
	c = v
K:
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c9+c))) = l1
	w = c + 32
	au = 0
L:
	av = 0
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = da + w
	*(*uint8)(unsafe.Add(a, uint32(aw+-16))) = uint8(av)
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(aw+-24))) = bV
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = db + w
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(ax+-8))) = bV
	ay = au + 2
	if 6 != ay {
		w = w + 32
		au = ay
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dc+c)+4)) = 6
	d = g + c
	g5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g5
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(bW)
	if uint32(base.I32_wrap_i64(bW)) < 3 {
		goto e
	}
	dd = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	if az == dd {
		goto e
	}
	if uint32(c) < uint32(az) {
		goto M
	}
	de = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = int32(uint32(c) >> 5)
	aB = de + aA&134217472 + aA&224
	fo = *(*int64)(unsafe.Add(a, uint32(aB)))
	fp = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if fo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fp^-1) == 0 {
		goto e
	}
M:
	df = *(*int32)(unsafe.Add(a, _consts[8]))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(c)>>9)))) = uint8(dg)
e:
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto f
	}
	dh = 0
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if aC == dh {
		goto f
	}
	if uint32(c) < uint32(aC) {
		goto N
	}
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = int32(uint32(c) >> 5)
	aE = di + aD&134217472 + aD&224
	fq = *(*int64)(unsafe.Add(a, uint32(aE)))
	fr = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if fq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fr^-1) == 0 {
		goto f
	}
N:
	dj = *(*int32)(unsafe.Add(a, _consts[8]))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(c)>>9)))) = uint8(dk)
f:
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = i
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto g
	}
	dl = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	if aF == dl {
		goto g
	}
	if uint32(c) < uint32(aF) {
		goto O
	}
	dm = *(*int32)(unsafe.Add(a, _consts[7]))
	aG = int32(uint32(c) >> 5)
	aH = dm + aG&134217472 + aG&224
	fs = *(*int64)(unsafe.Add(a, uint32(aH)))
	ft = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if fs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ft^-1) == 0 {
		goto g
	}
O:
	dn = *(*int32)(unsafe.Add(a, _consts[8]))
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(c)>>9)))) = uint8(do)
g:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fv
	dp = Fn2656(m, b+728, 89264, 6)
	a = m.M
	if dp == 0 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bX+-1) {
		goto P
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l4)))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto s
	}
b:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	m.G0 = b + 3088
	return
a:
	return
J:
	c8 = Fn2566(m, at, 37)
	a = m.M
	c = c8
	goto K
h:
	Fn2564(m, 42, 68208)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2564(m, 42, 68480)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fz
	Fn2675(m, b+1024, b+696, 87736, 1175336)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cK = *(*float64)(unsafe.Add(a, uint32(l6)))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bZ != 1 {
		goto Q
	}
	if bY != 1 {
		goto b
	}
	if base.F64_eq(cL, cK) != 0 {
		goto i
	}
	goto b
P:
	if bX == 0 {
		goto b
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fx
	dq = Fn2550(m, b+712)
	a = m.M
	if dq == 0 {
		goto b
	}
	goto s
i:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	aL = g + aK
	g6 = *(*float64)(unsafe.Add(a, uint32(aL)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = g6
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b0
	fE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l6)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fE
	Fn1730(m, b+992, b+648, b+632)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(b1+-1) {
		goto R
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+992))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto j
	}
u:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fK
	Fn2675(m, b+976, b+600, 73800, 1175408)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fM
	Fn910(m, b+864, dw, b+584)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(b2)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = g7
	if uint32(base.I32_wrap_i64(b2)) < 3 {
		goto k
	}
	dy = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	if aM == dy {
		goto k
	}
	if uint32(c) < uint32(aM) {
		goto S
	}
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = int32(uint32(c) >> 5)
	aO = dz + aN&134217472 + aN&224
	fN = *(*int64)(unsafe.Add(a, uint32(aO)))
	fO = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	if fN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fO^-1) == 0 {
		goto k
	}
S:
	dA = *(*int32)(unsafe.Add(a, _consts[8]))
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(c)>>9)))) = uint8(dB)
k:
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fQ
	Fn2675(m, b+864, b+568, 85160, 1175480)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = am
	fR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fR
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cO
	aP = base.I32_wrap_i64(am)
	if uint32(aP) < 3 {
		x = aP
		cP = cO
		goto T
	}
	dD = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aQ == dD {
		goto v
	}
	if uint32(c) < uint32(aQ) {
		goto U
	}
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = int32(uint32(c) >> 5)
	aS = dE + aR&134217472 + aR&224
	fS = *(*int64)(unsafe.Add(a, uint32(aS)))
	fT = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if fS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(fT^-1) == 0 {
		goto v
	}
U:
	dF = *(*int32)(unsafe.Add(a, _consts[8]))
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(c)>>9)))) = uint8(dG)
v:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	g8 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	x = dH
	cP = g8
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto V
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto w
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(a3)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	a4 = g + a3
	hc = *(*float64)(unsafe.Add(a, uint32(a4)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = hc
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ge
	r = b + 832
	R = b + 376
	d0 = m.G0
	f = d0 - 48
	m.G0 = f
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if a5 == 6 {
		goto W
	}
	if a5 != 33 {
		goto X
	}
	d1 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	hd = *(*float64)(unsafe.Add(a, uint32(R)))
	S = a6 + base.I32_trunc_sat_f64_u(hd)
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d2 == d1 {
		goto Y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if d3 != 0 {
		goto Z
	}
Y:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cc
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cc
d:
	ce = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(f))) = cf
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ce
	Fn1170(m, r, f)
	a = m.M
x:
	m.G0 = f + 48
	cg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(cg+-1) {
		goto aa
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto y
	}
	goto h
Q:
	aI = base.I32_wrap_i64(bY)
	aJ = base.I32_wrap_i64(bZ)
	if aJ&-129 != 67 {
		goto ab
	}
	if aI&-129 == 67 {
		goto ac
	}
ab:
	if aJ != aI {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cL) == base.I32_trunc_sat_f64_u(cK) {
		goto i
	}
	goto b
ac:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fD
	ds = Fn2657(m, b+680, b+664)
	a = m.M
	if ds == 0 {
		goto b
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	goto u
R:
	if b1 == 0 {
		goto j
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fI
	du = Fn2550(m, b+616)
	a = m.M
	if du != 0 {
		goto u
	}
	goto j
w:
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	g9 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = g9
	aU = g + aT
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+704)))
	ha = *(*float64)(unsafe.Add(a, uint32(aU)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b3
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b4
	fX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fX
	Fn1730(m, b+960, b+536, b+520)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(b5+-1) {
		goto ad
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto l
	}
z:
	an = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = an
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l3))) = f0
	if 1 < uint64(an+-1) {
		goto ae
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto A
	}
B:
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	hb = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f7
	Fn2675(m, b+928, b+440, 95808, 1175624)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b8
	b9 = 4681102585535397888
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b9
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f9
	Fn1729(m, b+864, b+424, b+408, b+392)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
af:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l3))) = ar
	aV = base.I32_wrap_i64(ao)
	if aV == 7 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 4607182418800017408
ah:
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ar
	if uint32(aV) < 3 {
		goto m
	}
	dR = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX == dR {
		goto m
	}
	if uint32(c) < uint32(aX) {
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = int32(uint32(c) >> 5)
	aZ = dS + aY&134217472 + aY&224
	ga = *(*int64)(unsafe.Add(a, uint32(aZ)))
	gb = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if ga&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gb^-1) == 0 {
		goto m
	}
ai:
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(c)>>9)))) = uint8(dU)
m:
	dV = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(dV)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	dW = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a0 == dW {
		goto C
	}
	if uint32(c) < uint32(a0) {
		goto aj
	}
	dX = *(*int32)(unsafe.Add(a, _consts[7]))
	a1 = int32(uint32(c) >> 5)
	a2 = dX + a1&134217472 + a1&224
	gc = *(*int64)(unsafe.Add(a, uint32(a2)))
	gd = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if gc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gd^-1) == 0 {
		goto C
	}
aj:
	dY = *(*int32)(unsafe.Add(a, _consts[8]))
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(c)>>9)))) = uint8(dZ)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	goto c
V:
	if x&255 == 0 {
		goto c
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fV
	dI = Fn2550(m, b+552)
	a = m.M
	if dI == 0 {
		goto c
	}
	goto w
l:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	goto z
ad:
	if b5 == 0 {
		goto l
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fZ
	dK = Fn2550(m, b+504)
	a = m.M
	if dK != 0 {
		goto z
	}
	goto l
A:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f4
	Fn2675(m, b+944, b+472, 92640, 1175552)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f6
	Fn910(m, b+864, dN, b+456)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto af
ae:
	if an == 0 {
		goto B
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f2
	dL = Fn2550(m, b+488)
	a = m.M
	if dL == 0 {
		goto B
	}
	goto A
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	aW = base.I32_trunc_sat_f64_u(ar)
	if aW != 0 {
		goto ak
	}
	cW = float64(0)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cW
	if aW == 0 {
		goto c
	}
	goto ah
ak:
	cW = float64(1)
	goto al
W:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	he = *(*float64)(unsafe.Add(a, uint32(R)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+base.I32_trunc_sat_f64_u(he))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(d7)>>4) & 1)
	goto x
X:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto x
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = *(*int64)(unsafe.Add(a, uint32(a6+d4)))
	if o == 0 {
		cd = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cd
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cd
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2545(m, f+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
y:
	a7 = b + 864
	d9 = 4
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[9]))))
	T = a8 * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	if uint32(ea) <= uint32(y) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))) = y + a9
	eb = *(*int32)(unsafe.Add(a, _consts[12]))
	ec = 7
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(y)>>4)))) = uint8(ec)
	z = y
an:
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_convert_i32_u(z)
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[2]))
	A = ef + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(d9)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ee)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	ba = z + 16
	bb = 2147483647
	if uint32(ba) < uint32(bb) {
		goto ao
	}
	bc = bb
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bc
	gh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gk
	Fn2675(m, b+864, b+344, 328, 1175696)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ci
	gl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	Fn1276(m, b+864, b+328, b+312)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = -2190227162529792
	cj = -536561674280888
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = L + -1
	if 3 < uint64(ck) {
		goto n
	}
	switch base.I32_wrap_i64(ck) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aq
	}
	cl = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cl) {
		goto ar
	}
	cm = cl
as:
	ap = cm
D:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	co = N + -1
	if 3 < uint64(co) {
		goto o
	}
	switch base.I32_wrap_i64(co) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto at
	}
	cp = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cp) {
		goto au
	}
	cq = cp
av:
	aq = cq
E:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ct
	gn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	Fn1765(m, b+864, b+296, b+280, b+264, 5, b+792)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	W = *(*int32)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = cZ
	if uint32(W) < 3 {
		goto p
	}
	en = 0
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	if bj == en {
		goto p
	}
	if uint32(c) < uint32(bj) {
		goto aw
	}
	eo = *(*int32)(unsafe.Add(a, _consts[7]))
	bk = int32(uint32(c) >> 5)
	bl = eo + bk&134217472 + bk&224
	gq = *(*int64)(unsafe.Add(a, uint32(bl)))
	gr = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	if gq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gr^-1) == 0 {
		goto p
	}
aw:
	ep = *(*int32)(unsafe.Add(a, _consts[8]))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(c)>>9)))) = uint8(eq)
p:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = O
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gs
	if O == 0 {
		goto t
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bm = base.I32_trunc_sat_f64_u(hf)
	if O != 7 {
		goto ax
	}
	if bm == 0 {
		goto t
	}
ax:
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[9]))))
	X = bn * 12
	B = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	er = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	if uint32(er) <= uint32(B) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10]))) = B + bo
	es = *(*int32)(unsafe.Add(a, _consts[12]))
	et = 72
	*(*uint8)(unsafe.Add(a, uint32(es+int32(uint32(B)>>4)))) = uint8(et)
	p = B
az:
	ev = 0
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	C = bp + p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	bq = p + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, bp+bq, int32(0), int32(32))
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	br = Fn2544(m, ew, 6)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = br + ey
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bs))) = ex + 683
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 6
	c0 = base.F64_convert_i32_u(br)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = c0
	gt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gu
	bt = b + 864
	ez = 3
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[9]))))
	Y = bu * 12
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	if uint32(eA) <= uint32(D) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10]))) = D + bv
	eB = *(*int32)(unsafe.Add(a, _consts[12]))
	eC = 7
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(D)>>4)))) = uint8(eC)
	E = D
aB:
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bt))) = base.F64_convert_i32_u(E)
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	F = eF + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(ez)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(eE)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	bw = E + 16
	bx = 2147483647
	if uint32(bw) < uint32(bx) {
		goto aC
	}
	by = bx
aD:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = by
	gv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gw
	hg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	n = g + base.I32_trunc_sat_f64_u(hg)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	eG = 1543
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(eG)
	hh = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = hh
	gx = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(gx)
	eH = 3
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eH)
	bz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	if bz != 0 {
		goto aE
	}
	eI = 0
	eJ = m.G0
	k = eJ - 32
	m.G0 = k
	eK = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[43])))
	Z = Fn2635(m, s, s)
	a = m.M
	bA = s << 3
	if bA == eI {
		goto aF
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	eL = *(*int32)(unsafe.Add(a, uint32(aa+Z)+4))
	base.MemoryCopy(m, aa+eL, aa+96216, bA)
aF:
	if s < 1 {
		goto aG
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = 96216
	ac = eM
	ad = eN
aH:
	cu = *(*int64)(unsafe.Add(a, uint32(ad+ab)))
	if cu&-8796093022208 != -1618481116086272 {
		bB = ad
		goto aI
	}
	eO = Fn2644(m, base.I32_wrap_i64(cu))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(eO)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cv
	gy = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = gy
	Fn2641(m, Z, ac, k)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = eP
aI:
	bC = ac + 1
	if s != bC {
		ab = ab + 8
		ac = bC
		ad = bB
		goto aH
	}
aG:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(Z)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	gz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	Fn1501(m, b+864, b+248, 1062296, b+232)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
aJ:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gD
	Fn2641(m, p, 0, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+p))) = 1
	bD = b + 864
	eR = 2
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[9]))))
	ae = bE * 12
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	eS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	if uint32(eS) <= uint32(G) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10]))) = G + bF
	eT = *(*int32)(unsafe.Add(a, _consts[12]))
	eU = 7
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(G)>>4)))) = uint8(eU)
	H = G
aL:
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bD))) = base.F64_convert_i32_u(H)
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[2]))
	I = eX + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(eR)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(eW)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bG = H + 16
	bH = 2147483647
	if uint32(bG) < uint32(bH) {
		goto aM
	}
	bI = bH
aN:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bI
	gE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gF
	hi = *(*float64)(unsafe.Add(a, uint32(b)+944))
	q = g + base.I32_trunc_sat_f64_u(hi)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(W)
	eY = 72
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(eY)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = cZ
	eZ = 2
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eZ)
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	if bJ != 0 {
		goto aO
	}
	e0 = 0
	e1 = m.G0
	l = e1 - 32
	m.G0 = l
	e2 = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[45])))
	af = Fn2635(m, t, t)
	a = m.M
	bK = t << 3
	if bK == e0 {
		goto aP
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag+af)+4))
	base.MemoryCopy(m, ag+e3, ag+96256, bK)
aP:
	if t < 1 {
		goto aQ
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = 96256
	ai = e4
	aj = e5
aR:
	cx = *(*int64)(unsafe.Add(a, uint32(aj+ah)))
	if cx&-8796093022208 != -1618481116086272 {
		bL = aj
		goto aS
	}
	e6 = Fn2644(m, base.I32_wrap_i64(cx))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(e6)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cy
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cy
	gG = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = gG
	Fn2641(m, af, ai, l)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, _consts[2]))
	bL = e7
aS:
	bM = ai + 1
	if t != bM {
		ah = ah + 8
		ai = bM
		aj = bL
		goto aR
	}
aQ:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(af)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	gH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gJ
	Fn1501(m, b+864, b+200, 1062368, b+184)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
aT:
	if base.I32_wrap_i64(O) != 72 {
		goto aU
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g+bm)+12))
	if e9 == 0 {
		goto aV
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	Fn2675(m, b+896, b+104, 68616, 1177496)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	Fn1729(m, b+912, b+88, b+72, b+56)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto b
aa:
	if cg == 0 {
		goto h
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gg
	d8 = Fn2550(m, b+360)
	a = m.M
	if d8 == 0 {
		goto h
	}
	goto y
am:
	ed = Fn2566(m, a9, 7)
	a = m.M
	z = ed
	goto an
ao:
	bc = ba
	goto ap
n:
	ap = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto D
aq:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
aW:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bf = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aX:
	ap = base.I64_extend_i32_u(bf) | -2212217395085312
	goto D
ar:
	cm = 9221120237041090560
	goto as
F:
	ei = 0
	bd = Fn2544(m, ei, 4)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[2]))
	U = bd + ej
	cn = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(h, float64(0))
	if uint64(cn) < 4294967296 {
		goto aY
	}
	be = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = be
	bf = bd
	goto aX
aY:
	be = 1
	goto aZ
o:
	aq = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto E
at:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto o
	}
a0:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bi = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a1:
	aq = base.I64_extend_i32_u(bi) | -2212217395085312
	goto E
au:
	cq = 9221120237041090560
	goto av
G:
	ek = 0
	bg = Fn2544(m, ek, 4)
	a = m.M
	el = *(*int32)(unsafe.Add(a, _consts[2]))
	V = bg + el
	cr = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(i, float64(0))
	if uint64(cr) < 4294967296 {
		goto a2
	}
	bh = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bh
	bi = bg
	goto a1
a2:
	bh = 1
	goto a3
ay:
	eu = Fn2566(m, bo, 72)
	a = m.M
	p = eu
	goto az
aA:
	eD = Fn2566(m, bv, 7)
	a = m.M
	E = eD
	goto aB
aC:
	by = bw
	goto aD
aE:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bz)
	goto aJ
aK:
	eV = Fn2566(m, bF, 7)
	a = m.M
	H = eV
	goto aL
aM:
	bI = bG
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bJ)
	goto aT
aU:
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gY
	Fn2675(m, b+880, b+168, 68616, 1471904)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g1
	Fn1729(m, b+864, b+152, b+136, b+120)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
aV:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	bO = 72
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[9]))))
	ak = bN * 12
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	fc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[11])))
	if uint32(fc) <= uint32(J) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10]))) = J + bP
	fd = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(fd+int32(uint32(J)>>4)))) = uint8(bO)
	u = J
a5:
	K = g + u
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	gS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gT
	bQ = b + 40
	j = *(*float64)(unsafe.Add(a, uint32(bQ)))
	cA = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	cB = cA + -1
	if 3 < uint64(cB) {
		goto q
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto a6
	}
	cC = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cC) {
		goto a7
	}
	cD = cC
a8:
	P = cD
H:
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[2]))
	bU = fi + u
	*(*int32)(unsafe.Add(a, uint32(bU))) = 1
	if P == 0 {
		goto a9
	}
	cF = P
ba:
	*(*int64)(unsafe.Add(a, uint32(bU+fh)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(u)
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	gW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gU
	Fn1264(m, b+912, b+24, b+8)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto b
a4:
	fe = Fn2566(m, bP, bO)
	a = m.M
	u = fe
	goto a5
q:
	P = cA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto H
a6:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto q
	}
bb:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bT = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bc:
	P = base.I64_extend_i32_u(bT) | -2212217395085312
	goto H
a7:
	cD = 9221120237041090560
	goto a8
I:
	ff = 0
	bR = Fn2544(m, ff, 4)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[2]))
	al = bR + fg
	cE = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(j, float64(0))
	if uint64(cE) < 4294967296 {
		goto bd
	}
	bS = 2
be:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bS
	bT = bR
	goto bc
bd:
	bS = 1
	goto be
a9:
	cF = -2243003720663040
	goto ba
}
func Fn1047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, ea, bU, bV, bW, bX, eb, ec, ed, ar, bc, ak, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, bd, be, bf, bg, b9, ca, bh, bi, aC int64
	var bj, cb, bk, cc, as, bl, al, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, bm, bn, bo, bp, co, cp, bq, br, aD, bs, cq, bt, cr, am int64
	var ee, ef, eg, aa, eh, ei, bu, ej, ek, bv, el, em, en, eo, ep, eq int64
	var er, es, cs, et, ct, eu int64
	var ev, b, bw, cu, aE, ew, ab, ex, cv, cw, N, cx, cy, cz, cA, R int32
	var z, d, n, bx, ae, aF, by, cB, O, cC, cD, V, ey, cE, cF, ez int32
	var cG, aG, at, cH, cI, aH, bz, au, cJ, cK, cL, T, aI, cM, cN, bA int32
	var aJ, U, an, eA, cO, cP, X, eB, cQ, cR, av, aK, bB, ao, eC, eD int32
	var eE, eF, eG, eH, cS, eI, eJ, cT, cU, bC, eK, cV, cW, eL, ac, aL int32
	var bD, cX, cY, cZ, ap, c0, eM, c1, aM, bE, c2, c3, c4, aN, c5, c6 int32
	var c7, c8, bF, aO, aP, c9, da, bG, db, dc, aQ, aw, ax, eN, dd, de int32
	var aR, o, i, A, p, bH, eO, df, aS, bI, dg, dh, di, aT, dj, dk int32
	var dl, dm, bJ, aU, aV, dn, do, bK, dp, dq, aW, eP, eQ, dr, eR, eS int32
	var ds, eT, eU, dt, eV, eW int32
	var eX, aq, W, aX, J, B, K, G, L, H, q, I, F, r, C, s float64
	var t, u, du, bL, dv, S, Y, dw, dx, dy, dz, Z, af, ag, eY, bM float64
	var bN, dA, dB, bO, dC, dD, aY, aZ, a0, ah, ad, a1, dE, dF, a2, dG float64
	var dH, a3, bP, dI, dJ, eZ, a4, dK, dL, dM, bQ, a5, dN, dO, dP, dQ float64
	var bR, Q, a6, dR, dS, a7, dT, dU, ay, D, E, v, w, x, y, j float64
	var g, h, c, k, l, f, e, dV, dW, az, aA, ai, bS, a8, dX, dY float64
	var aB, dZ, a9, ba, bb, e0, e1, d0, d1, d2, e2, e3, d3, d4, d5, d6 float64
	var bT, d7, aj, d8, e4, d9 float64
	_, _ = ey, ez
	P = 0
	ev = m.G0
	b = ev - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = base.I32_trunc_sat_f64_u(eX)
	cu = 2147483647
	if uint32(bw) < uint32(cu) {
		goto Q
	}
	aE = cu
R:
	ew = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ex = *(*int32)(unsafe.Add(a, uint32(ab+bw)))
	aq = base.F64_add(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(ex))
	if base.F64_gt(aq, float64(-2.147483649e+09)) == ew {
		goto m
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto m
	}
	N = base.I32_trunc_sat_f64_s(aq)
S:
	if N <= aE {
		goto n
	}
	cx = ab + 4
	cy = -1
	cz = ab + 5
	W = float64(0)
	aX = float64(1)
	cA = 0
	R = aE
	J = W
	B = W
	K = W
	G = W
	L = aX
	H = W
	z = cy
	d = cA
	q = W
	I = W
	F = W
	r = W
	C = W
	n = cA
	s = aX
	t = aX
	u = aX
T:
	bx = ab + R
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	if 9 < uint32((ae+-48)&255) {
		goto U
	}
	du = float64(32)
	if N <= R {
		O = R
		S = float64(0)
		Y = du
		goto o
	}
	aF = R
	bL = float64(0)
V:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aF))))
	if uint32((by+-58)&255) < 246 {
		goto W
	}
	dv = base.F64_add(base.F64_mul(bL, float64(10)), base.F64_convert_i32_u(by+-48))
	cB = aF + 1
	if N != cB {
		aF = cB
		bL = dv
		goto V
	}
	O = N
	S = dv
	Y = du
o:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Y
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto p
	}
	V = base.I32_trunc_sat_f64_s(Y)
X:
	if V != 58 {
		goto Y
	}
	if uint32(d) < 3 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
b:
	m.G0 = b + 368
	return
m:
	if base.F64_lt(aq, float64(0)) != 0 {
		goto aa
	}
	cv = 2147483647
ab:
	if base.F64_ne(aq, aq) != 0 {
		goto ac
	}
	cw = cv
ad:
	N = cw
	goto S
Q:
	aE = bw
	goto R
aa:
	cv = -2147483648
	goto ab
ac:
	cw = 0
	goto ad
ae:
	bH = base.F64_lt(e, float64(1)) | base.F64_gt(e, float64(31))
	if base.F64_gt(k, float64(0)) == 0 {
		goto af
	}
	if bH != 0 {
		goto ag
	}
	dV = f
ah:
	if bH != 0 {
		goto ai
	}
	dW = e
aj:
	az = dW
	aA = k
	ai = dV
q:
	if base.F64_lt(ai, float64(50)) == 0 {
		goto ak
	}
	bS = base.F64_add(ai, float64(2000))
r:
	if base.F64_gt(az, float64(31)) != 0 {
		goto g
	}
	if base.F64_lt(aA, float64(1)) != 0 {
		goto g
	}
	if base.F64_gt(aA, float64(12)) != 0 {
		goto g
	}
	if base.F64_lt(az, float64(1)) == 0 {
		goto al
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
am:
	if p != 0 {
		goto ae
	}
	goto n
a:
	if o < N {
		R = o
		J = D
		B = E
		K = v
		G = w
		L = x
		H = y
		z = i
		d = A
		q = j
		I = g
		F = h
		r = c
		C = k
		n = p
		s = l
		t = f
		u = e
		goto T
	}
	goto am
U:
	T = ae | 32
	if 25 < uint32((T+-97)&255) {
		goto an
	}
	if N <= R {
		aJ = 0
		U = R
		goto s
	}
	aI = R
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aI))))
	cN = base.B2i32(uint32((cM|32+-123)&255) < 230)
	if uint32((cM|32+-123)&255) < 230 {
		aJ = cN
		U = aI
		goto s
	}
	bA = aI + 1
	if bA < N {
		aI = bA
		goto ao
	}
	aJ = cN
	U = bA
s:
	an = U - R
	if an < 2 {
		ah = float64(0)
		goto ap
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	ah = base.F64_convert_i32_u(eA | 32)
ap:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto t
	}
	X = base.I32_trunc_sat_f64_s(ah)
aq:
	if an < 3 {
		ad = float64(0)
		goto ar
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+6)))
	ad = base.F64_convert_i32_u(eB | 32)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ad
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto u
	}
	av = base.I32_trunc_sat_f64_s(ad)
as:
	aK = 2
	a1 = float64(0)
	bB = -36
at:
	ao = ab + bB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[46]))))
	if av == eC {
		goto au
	}
	dE = a1
av:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[47]))))
	if X == eD {
		goto aw
	}
	dF = a1
ax:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[48]))))
	if eE == T {
		goto ay
	}
	a2 = a1
az:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[49]))))
	if av == eF {
		goto aA
	}
	dG = a2
aB:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[50]))))
	if X == eG {
		goto aC
	}
	dH = a2
aD:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[51]))))
	if eH == T {
		goto aE
	}
	a3 = a2
aF:
	cS = bB + 6
	if cS != 0 {
		aK = aK + 2
		a1 = a3
		bB = cS
		goto at
	}
	if base.F64_gt(a3, float64(0)) == 0 {
		goto aG
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ab+U)+4)))
	o = U + aJ&base.B2i32(eI == 45)
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = a3
	p = n
	l = s
	f = t
	e = u
	goto a
W:
	O = aF
	S = bL
	Y = base.F64_convert_i32_u(by)
	goto o
p:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aH
	}
	cC = 2147483647
aI:
	if base.F64_ne(Y, Y) != 0 {
		goto aJ
	}
	cD = cC
aK:
	V = cD
	goto X
aH:
	cC = -2147483648
	goto aI
aJ:
	cD = 0
	goto aK
Y:
	Z = float64(1)
	if base.F64_eq(B, float64(0)) != 0 {
		goto aL
	}
	o = O
	D = Z
	E = float64(0)
	v = S
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
Z:
	if d != 0 {
		goto aM
	}
	dw = S
aN:
	if d != 0 {
		goto aO
	}
	dx = F
aP:
	ey = base.B2i32(d == 2)
	if d == 2 {
		goto aQ
	}
	dy = dx
aR:
	cE = O + 1
	if cE < O {
		goto aS
	}
	cF = cE
aT:
	if d == 2 {
		goto aU
	}
	dz = I
aV:
	o = cF
	D = float64(1)
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d + 1
	j = q
	g = dz
	h = dy
	c = dw
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
aM:
	dw = r
	goto aN
aO:
	dx = S
	goto aP
aQ:
	dy = F
	goto aR
aS:
	cF = 2147483647
	goto aT
aU:
	dz = S
	goto aV
aL:
	if base.B2i32(uint32(d+-1) < 2)&base.F64_lt(S, float64(60)) == 0 {
		goto aW
	}
	ez = base.B2i32(d == 1)
	if d == 1 {
		goto aX
	}
	af = S
aY:
	if d == 1 {
		goto aZ
	}
	ag = F
a0:
	if d != 2 {
		goto v
	}
	if V != 46 {
		goto v
	}
	cG = O + 1
	if cG < O {
		goto a1
	}
	aG = cG
a2:
	if N <= aG {
		goto w
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+312))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+304))
	at = aG
	bM = float64(100)
	bN = q
	bU = ea
	dA = eY
a3:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ab+at)+4)))
	if uint32((cH+-58)&255) < 246 {
		bz = at
		dC = bN
		bW = bU
		dD = dA
		goto a4
	}
	dB = base.F64_add(base.F64_mul(base.F64_convert_i32_u(cH+-48), bM), bN)
	bO = base.F64_div(bM, float64(10))
	bV = 1
	cI = at + 1
	if cI < at {
		goto a5
	}
	aH = cI
a6:
	if aH < N {
		at = aH
		bM = base.F64_floor(bO)
		bN = dB
		bU = bV
		dA = bO
		goto a3
	}
	bz = aH
	dC = dB
	bW = bV
	dD = bO
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dD
	if bz == aG {
		goto w
	}
	o = bz
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = 4
	j = dC
	g = af
	h = ag
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
aW:
	switch n {
	case 0:
		aY = s
		aZ = t
		a0 = S
		goto h
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
aX:
	af = I
	goto aY
aZ:
	ag = S
	goto a0
v:
	au = 4
	if V < 33 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if 121 < V {
		goto a9
	}
	switch V + -43 {
	case 0, 2:
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	case 1:
		goto i
	default:
	}
	if V != 90 {
		goto i
	}
	o = O
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = au
	j = q
	g = af
	h = ag
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
a1:
	aG = 2147483647
	goto a2
a5:
	aH = 2147483647
	goto a6
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
a9:
	if V == 122 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if V == 160 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	goto i
h:
	cJ = n + 1
	if V == 45 {
		goto ba
	}
	o = O
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = cJ
	l = aY
	f = aZ
	e = a0
	goto a
a7:
	aY = s
	aZ = S
	a0 = u
	goto h
a8:
	aY = S
	aZ = t
	a0 = u
	goto h
ba:
	cK = O + 1
	if cK < O {
		goto bb
	}
	cL = cK
bc:
	o = cL
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = cJ
	l = aY
	f = aZ
	e = a0
	goto a
bb:
	cL = 2147483647
	goto bc
an:
	ac = R + 1
	switch ae + -43 {
	case 0, 2:
		goto bd
	default:
	}
	if base.F64_eq(J, float64(0)) != 0 {
		goto x
	}
	if ae != 41 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
t:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto be
	}
	cO = 2147483647
bf:
	if base.F64_ne(ah, ah) != 0 {
		goto bg
	}
	cP = cO
bh:
	X = cP
	goto aq
be:
	cO = -2147483648
	goto bf
bg:
	cP = 0
	goto bh
u:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bi
	}
	cQ = 2147483647
bj:
	if base.F64_ne(ad, ad) != 0 {
		goto bk
	}
	cR = cQ
bl:
	av = cR
	goto as
bi:
	cQ = -2147483648
	goto bj
bk:
	cR = 0
	goto bl
au:
	dE = base.F64_convert_i32_u(aK + -1)
	goto av
aw:
	dF = dE
	goto ax
ay:
	a2 = dF
	goto az
aA:
	dG = base.F64_convert_i32_u(aK)
	goto aB
aC:
	dH = dG
	goto aD
aE:
	a3 = dH
	goto aF
aG:
	eJ = base.B2i32(T == 112)
	if d < 1 {
		goto d
	}
	if base.B2i32(T == 97)|eJ == 0 {
		goto d
	}
	if an != 2 {
		goto d
	}
	if X != 109 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	if T == 112 {
		goto bm
	}
	bP = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bP
	o = U
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = base.I32_trunc_sat_f64_s(bP)
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
d:
	switch T + -99 {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	case 10:
		dJ = float64(7)
		goto bq
	}
	if T == 112 {
		goto br
	}
	dI = float64(0)
bs:
	dJ = dI
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = dJ
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	eb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
bt:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	a4 = eZ
bu:
	cT = 116
	cU = base.B2i32(av == cT)
	bC = base.B2i32(an == 3)
	eK = base.B2i32(X == 100)
	cV = cU & (bC & ((base.B2i32(X == 115) | eK) & base.F64_ne(a4, float64(0))))
	cW = 1
	if cV|(base.B2i32(T == 103)&bC&base.B2i32(X == 109)&cU|(base.B2i32(T == 122)&base.B2i32(an == cW)|base.B2i32(T == 117)&base.B2i32(X == cT)&(base.B2i32(an == 2)|bC&base.B2i32(av == 99)))) != cW {
		goto y
	}
	if base.I32_trunc_sat_f64_s(J)&1 == 0 {
		goto y
	}
	if cV != 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4607182418800017408
	dK = float64(0)
	dL = float64(1)
	o = U
	D = J
	E = B
	v = dK
	w = dK
	x = dL
	y = dL
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bm:
	bP = float64(1)
	goto bn
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4618441417868443648
	goto bt
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4617315517961601024
	a4 = float64(5)
	goto bu
br:
	dI = float64(8)
	goto bs
y:
	if base.F64_eq(J, float64(0)) != 0 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dM = float64(-1)
	if X == 100 {
		goto bx
	}
	bQ = a4
by:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bQ
	o = U
	D = J
	E = B
	v = float64(0)
	w = bQ
	x = dM
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bx:
	bQ = base.F64_add(a4, dM)
	goto by
bw:
	if aJ == 0 {
		o = U
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ab+U)+4)))
	if 9 < uint32((eL+-48)&255) {
		o = U
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
z:
	o = aw + 2
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bz:
	o = cZ
	D = J
	E = float64(1)
	v = float64(0)
	w = a5
	x = bR
	y = dQ
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bd:
	if d != 0 {
		goto A
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto B
	}
	if base.F64_ne(G, float64(0)) != 0 {
		goto B
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto A
	}
B:
	if base.F64_ne(J, float64(0)) != 0 {
		goto bA
	}
	o = ac
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = 0
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
A:
	if N <= ac {
		cY = ac
		dO = float64(0)
		goto bB
	}
	aL = R
	a5 = float64(0)
bC:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aL))))
	if uint32((bD+-58)&255) < 246 {
		goto bD
	}
	dN = base.F64_add(base.F64_mul(a5, float64(10)), base.F64_convert_i32_u(bD+-48))
	cX = aL + 1
	if N+cy != cX {
		aL = cX
		a5 = dN
		goto bC
	}
	cY = N
	dO = dN
bB:
	if ae == 45 {
		goto bE
	}
	dP = float64(1)
bF:
	ap = cY
	Q = dO
	a6 = dP
bG:
	c0 = ap - ac
	if 1 < uint32(c0+-3) {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dR = base.F64_div(Q, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dR
	dS = base.F64_floor(dR)
	if base.F64_gt(Q, float64(0)) == 0 {
		goto j
	}
	if base.F64_le(Q, float64(2.147483647e+09)) == 0 {
		goto j
	}
	if base.F64_ne(Q, base.F64_trunc(Q)) != 0 {
		goto j
	}
	eM = base.I32_rem_s(base.I32_trunc_sat_f64_s(Q), int32(100))
	o = ap
	D = J
	E = B
	v = base.F64_convert_i32_s(eM)
	w = dS
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
bD:
	dQ = float64(1)
	if ae == 45 {
		goto bI
	}
	bR = dQ
bJ:
	cZ = aL + 1
	if bD == 58 {
		goto bz
	}
	ap = cZ
	Q = a5
	a6 = bR
	goto bG
bE:
	dP = float64(-1)
	goto bF
bI:
	bR = float64(-1)
	goto bJ
bH:
	if ap == ac {
		goto C
	}
	if 5 <= c0 {
		goto C
	}
	o = ap
	D = J
	E = B
	v = float64(0)
	w = Q
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
j:
	a7 = float64(100)
	ar = base.I64_reinterpret_f64(a7)
	bc = ar << 1
	if bc == 0 {
		goto D
	}
	if base.F64_ne(a7, a7) != 0 {
		goto D
	}
	ak = base.I64_reinterpret_f64(Q)
	c1 = 2047
	aM = base.I32_wrap_i64(int64(uint64(ak)>>52)) & c1
	if aM != c1 {
		goto bK
	}
D:
	dT = base.F64_mul(Q, a7)
	ay = base.F64_div(dT, dT)
e:
	o = ap
	D = J
	E = B
	v = ay
	w = dS
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bK:
	bY = ak << 1
	if uint64(bc) < uint64(bY) {
		goto bL
	}
	if bY == bc {
		goto bM
	}
	dU = Q
bN:
	ay = dU
	goto e
bL:
	bE = base.I32_wrap_i64(int64(uint64(ar)>>52)) & 2047
	if aM != 0 {
		goto bO
	}
	c2 = 0
	bZ = ak << 12
	if bZ < 0 {
		aN = c2
		goto bP
	}
	b0 = bZ
	c3 = c2
bQ:
	c4 = c3 + -1
	b1 = b0 << 1
	if -1 < b1 {
		b0 = b1
		c3 = c4
		goto bQ
	}
	aN = c4
bP:
	b2 = ak << (uint(base.I64_extend_i32_u(1-aN)) % 64)
	if bE != 0 {
		b4 = b2
		c5 = aN
		goto E
	}
	b5 = b2
	c6 = aN
bR:
	b6 = ar << 12
	if 0 <= b6 {
		goto bS
	}
	bF = 0
bT:
	bd = ar << (uint(base.I64_extend_i32_u(1-bF)) % 64)
	be = b5
	aO = c6
	aP = bF
bU:
	if aO <= aP {
		bh = be
		bG = aO
		goto F
	}
	bf = be
	c9 = aO
bV:
	bg = bf - bd
	if bg <= -1 {
		b9 = bf
		goto G
	}
	if bg != 0 {
		b9 = bg
		goto G
	}
	ay = base.F64_mul(Q, float64(0))
	goto e
bM:
	dU = base.F64_mul(Q, float64(0))
	goto bN
E:
	bd = ar&4503599627370495 | 4503599627370496
	be = b4
	aO = c5
	aP = bE
	goto bU
bO:
	b3 = ak&4503599627370495 | 4503599627370496
	if bE == 0 {
		b5 = b3
		c6 = aM
		goto bR
	}
	b4 = b3
	c5 = aM
	goto E
bS:
	b7 = b6
	c7 = 0
bW:
	c8 = c7 + -1
	b8 = b7 << 1
	if -1 < b8 {
		b7 = b8
		c7 = c8
		goto bW
	}
	bF = c8
	goto bT
F:
	bi = bh - bd
	if bi <= -1 {
		aC = bh
		goto H
	}
	if bi != 0 {
		aC = bi
		goto H
	}
	ay = base.F64_mul(Q, float64(0))
	goto e
bX:
	bh = ca
	bG = aP
	goto F
G:
	ca = b9 << 1
	da = c9 + -1
	if aP < da {
		bf = ca
		c9 = da
		goto bV
	}
	goto bX
H:
	if 4503599627370495 < uint64(aC) {
		bk = aC
		aQ = bG
		goto bY
	}
	bj = aC
	db = bG
bZ:
	dc = db + -1
	cb = bj << 1
	if uint64(bj) < 2251799813685248 {
		bj = cb
		db = dc
		goto bZ
	}
	bk = cb
	aQ = dc
bY:
	if aQ <= 0 {
		goto b0
	}
	cc = bk + -4503599627370496 | base.I64_extend_i32_u(aQ)<<52
b1:
	ay = base.F64_reinterpret_i64(cc | ak&int64(-9223372036854775807-1))
	goto e
b0:
	cc = int64(uint64(bk) >> (uint(base.I64_extend_i32_u(1-aQ)) % 64))
	goto b1
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
x:
	if ae != 40 {
		o = ac
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if !(ac < N) {
		o = ac
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	aw = R
	ax = 1
b2:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aw))))
	switch eN + -40 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
		aR = ax
	}
I:
	if N <= aw+2 {
		goto z
	}
	if aR <= 0 {
		goto z
	}
	aw = aw + 1
	ax = aR
	goto b2
b4:
	aR = ax + -1
	goto I
b3:
	dd = ax + 1
	if dd < ax {
		goto b5
	}
	de = dd
b6:
	aR = de
	goto I
b5:
	de = 2147483647
	goto b6
af:
	if bH == 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	az = l
	aA = f
	ai = e
	goto q
ag:
	dV = e
	goto ah
ai:
	dW = f
	goto aj
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	az = f
	aA = e
	ai = l
	goto q
ak:
	if base.F64_lt(ai, float64(100)) == 0 {
		bS = ai
		goto r
	}
	bS = base.F64_add(ai, float64(1900))
	goto r
al:
	if i < 0 {
		a9 = c
		goto J
	}
	if base.F64_gt(c, float64(12)) == 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
J:
	if base.F64_gt(base.F64_add(base.F64_add(h, g), j), float64(0))&base.F64_eq(a9, float64(24)) != 0 {
		goto k
	}
	if base.F64_gt(g, float64(59)) != 0 {
		goto k
	}
	if base.F64_gt(h, float64(59)) != 0 {
		goto k
	}
	if base.F64_gt(a9, float64(24)) == 0 {
		goto b9
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
b8:
	if base.F64_gt(c, float64(0)) == 0 {
		goto l
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto l
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto l
	}
	eO = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(12))
	dZ = base.F64_convert_i32_s(eO)
ca:
	a9 = base.F64_add(dZ, base.F64_convert_i32_s(i*12))
	goto J
l:
	a8 = float64(12)
	as = base.I64_reinterpret_f64(a8)
	bl = as << 1
	if bl == 0 {
		goto K
	}
	if base.F64_ne(a8, a8) != 0 {
		goto K
	}
	al = base.I64_reinterpret_f64(c)
	df = 2047
	aS = base.I32_wrap_i64(int64(uint64(al)>>52)) & df
	if aS != df {
		goto cb
	}
K:
	dX = base.F64_mul(c, a8)
	aB = base.F64_div(dX, dX)
f:
	dZ = aB
	goto ca
cb:
	cd = al << 1
	if uint64(bl) < uint64(cd) {
		goto cc
	}
	if cd == bl {
		goto cd
	}
	dY = c
ce:
	aB = dY
	goto f
cc:
	bI = base.I32_wrap_i64(int64(uint64(as)>>52)) & 2047
	if aS != 0 {
		goto cf
	}
	dg = 0
	ce = al << 12
	if ce < 0 {
		aT = dg
		goto cg
	}
	cf = ce
	dh = dg
ch:
	di = dh + -1
	cg = cf << 1
	if -1 < cg {
		cf = cg
		dh = di
		goto ch
	}
	aT = di
cg:
	ch = al << (uint(base.I64_extend_i32_u(1-aT)) % 64)
	if bI != 0 {
		cj = ch
		dj = aT
		goto L
	}
	ck = ch
	dk = aT
ci:
	cl = as << 12
	if 0 <= cl {
		goto cj
	}
	bJ = 0
ck:
	bm = as << (uint(base.I64_extend_i32_u(1-bJ)) % 64)
	bn = ck
	aU = dk
	aV = bJ
cl:
	if aU <= aV {
		bq = bn
		bK = aU
		goto M
	}
	bo = bn
	dn = aU
cm:
	bp = bo - bm
	if bp <= -1 {
		co = bo
		goto N
	}
	if bp != 0 {
		co = bp
		goto N
	}
	aB = base.F64_mul(c, float64(0))
	goto f
cd:
	dY = base.F64_mul(c, float64(0))
	goto ce
L:
	bm = as&4503599627370495 | 4503599627370496
	bn = cj
	aU = dj
	aV = bI
	goto cl
cf:
	ci = al&4503599627370495 | 4503599627370496
	if bI == 0 {
		ck = ci
		dk = aS
		goto ci
	}
	cj = ci
	dj = aS
	goto L
cj:
	cm = cl
	dl = 0
cn:
	dm = dl + -1
	cn = cm << 1
	if -1 < cn {
		cm = cn
		dl = dm
		goto cn
	}
	bJ = dm
	goto ck
M:
	br = bq - bm
	if br <= -1 {
		aD = bq
		goto O
	}
	if br != 0 {
		aD = br
		goto O
	}
	aB = base.F64_mul(c, float64(0))
	goto f
co:
	bq = cp
	bK = aV
	goto M
N:
	cp = co << 1
	do = dn + -1
	if aV < do {
		bo = cp
		dn = do
		goto cm
	}
	goto co
O:
	if 4503599627370495 < uint64(aD) {
		bt = aD
		aW = bK
		goto cp
	}
	bs = aD
	dp = bK
cq:
	dq = dp + -1
	cq = bs << 1
	if uint64(bs) < 2251799813685248 {
		bs = cq
		dp = dq
		goto cq
	}
	bt = cq
	aW = dq
cp:
	if aW <= 0 {
		goto cr
	}
	cr = bt + -4503599627370496 | base.I64_extend_i32_u(aW)<<52
cs:
	aB = base.F64_reinterpret_i64(cr | al&int64(-9223372036854775807-1))
	goto f
cr:
	cr = int64(uint64(bt) >> (uint(base.I64_extend_i32_u(1-aW)) % 64))
	goto cs
b9:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_add(aA, float64(-1))
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	ee = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	Fn1042(m, b+352, b+192, b+176, b+160)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	eh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	ba = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ej = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ek = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	Fn1675(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+352))
	dr = 1
	if base.I32_wrap_i64(bu) != dr {
		ds = dr
		goto ct
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	if bu != 1 {
		goto cu
	}
	d0 = ba
	d1 = ba
cv:
	d2 = base.F64_sub(d1, d0)
	ds = base.F64_ne(d2, d2)
ct:
	if base.I32_wrap_i64(bv) != 1 {
		dt = 1
		goto cw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	if bv != 1 {
		goto cx
	}
	d3 = bb
	d4 = bb
cy:
	d5 = base.F64_sub(d4, d3)
	dt = base.F64_ne(d5, d5)
cw:
	d6 = math.Float64frombits(uint64(0x7ff8000000000000))
	if dt|ds != 0 {
		aj = d6
		goto P
	}
	bT = base.F64_add(base.F64_mul(ba, float64(8.64e+07)), bb)
	d7 = base.F64_sub(bT, bT)
	if base.F64_ne(d7, d7) != 0 {
		aj = d6
		goto P
	}
	aj = bT
P:
	if base.F64_ne(y, float64(0)) != 0 {
		goto cz
	}
	d8 = base.F64_sub(aj, aj)
	if base.F64_eq(d8, d8) != 0 {
		goto cA
	}
	d9 = math.Float64frombits(uint64(0x7ff8000000000000))
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d9
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	et = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	Fn1165(m, l0, b+16)
	a = m.M
	eV = m.ExcPending
	if eV == 0 {
		goto b
	}
c:
	return
cu:
	el = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	Fn1126(m, b+352, b+80)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto c
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eo
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1126(m, b+336, b+64)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto c
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d0 = e1
	d1 = e0
	goto cv
cx:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eq
	Fn1126(m, b+352, b+48)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto c
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn1126(m, b+336, b+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto c
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d3 = e3
	d4 = e2
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(aj, base.F64_mul(base.F64_mul(x, base.F64_add(base.F64_mul(w, float64(60)), v)), float64(-60000)))
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	eu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	Fn1165(m, l0, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto c
	}
	goto b
cA:
	e4 = Fn2559(m, aj, 0)
	a = m.M
	d9 = base.F64_sub(aj, e4)
	goto cB
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bz, bA, dq, dr, ds, dt, du, ap, dv, dw, dx, bB, aq, dy, dz, bC int64
	var bD, ar, bE, as, bF, bG, H, bH, bI, bJ, dA, dB, dC, bK, at, dD int64
	var dE, bL, bM, au, bN, av, bO, bP, I, bQ, bR, bS, dF, bT, J, dG int64
	var dH, dI, dJ, k, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aw, bU, dX, dY, dZ, d0, bV, d1, d2, d3, bW, bX, bY, ax, d4 int64
	var d5, d6, d7, K, d8, d9, ea, eb, bZ, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, b0, el, em, en, L, eo, ep, eq, er, b1, es, N, et, eu int64
	var ev, ew, b2, ex, ey, ez, b3, b4, eA, eB, eC, eD, l, b5, eE, eF int64
	var b6, eG, eH, eI, O, eJ, eK, eL, eM, b7, eN, P, eO, eP, eQ, eR int64
	var b8, eS int64
	var eT, b, b9, eU, eV, eW, n, ay, o, ca, cb, cc, eX, p, y, eY int32
	var eZ, e0, az, e1, cd, aA, Q, e2, e3, ce, e4, e5, e6, e7, cf, cg int32
	var aB, R, e8, e9, fa, ch, fb, q, z, fc, fd, fe, aC, ff, ci, aD int32
	var S, fg, fh, cj, fi, fj, fk, fl, r, ck, cl, aE, aF, T, U, V int32
	var fm, cm, fn, cn, fo, fp, aG, aH, co, aI, aJ, cp, fq, cq, s, cr int32
	var fr, cs, fs, ct, ft, cu, cv, aK, W, fu, fv, fw, fx, c, fy, cw int32
	var X, cx, cy, fz, Y, Z, aL, aM, aN, cz, cA, fA, cB, fB, aO, aa int32
	var ab, aP, aQ, aR, cC, cD, fC, fD, aS, fE, cE, fF, aT, cF, cG, cH int32
	var fG, fH, ac, ad, aU, aV, aW, cI, cJ, fI, cK, fJ, aX, ae, aY, h int32
	var i, cL, fK, af, ag, A, cM, cN, B, aZ, cO, cP, a0, cQ, cR, cS int32
	var e, cT, cU, a1, a2, a3, fL, cV, a4, cW, fM, fN, fO, fP, fQ, cX int32
	var cY, cZ, a5, a6, C, ah, a7, fR, fS, c0, t, ai, a8, a9, ba, c1 int32
	var c2, fT, fU, bb, fV, bc, bd, c3, be, fW, bf, bg, c4, c5, c6, c7 int32
	var c8, D, E, F, G, bh, fX, fY, fZ, f0, c9, da, db, f1, dc, dd int32
	var bi, f2, de, u, aj, bj, bk, bl, df, dg, f3, f4, bm, f5, dh, bn int32
	var di, bo, ak, bp, f6, f, dj, v, al, bq, br, bs, dk, dl, f7, f8 int32
	var bt, f9 int32
	var ga, gb, gc, bu, bv, bw, dm, bx, dn, by, do, am, g, w, gd, ge float64
	var an, x, d, gf, gg, gh, j, gi, gj, dp, gk, gl, gm, gn, ao, gp float64
	var gq, gr, gs float64
	_, _, _, _, _, _ = eZ, e4, e7, fd, fi, fl
	bz = 0
	eT = m.G0
	b = eT - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = base.I32_wrap_i64(bA)
	switch b9 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6:
		goto p
	case 7:
		goto O
	default:
	}
	if b9 == 67 {
		J = bA
		goto g
	}
p:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq&4294967167 != 67 {
		goto P
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ds
Q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dv
	if base.I32_wrap_i64(ap) != 195 {
		J = ap
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(gb)
	o = *(*int32)(unsafe.Add(a, uint32(n+ay)))
	ca = o << 1
	cb = ca + 6
	if uint32(cb) < 8193 {
		goto R
	}
	cc = 67
	eX = m.G0
	p = eX - 32
	m.G0 = p
	y = cb
q:
	eY = *(*int32)(unsafe.Add(a, _consts[6]))
	if eY != 0 {
		goto S
	}
	Fn2568(m)
	a = m.M
	goto q
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gc) != cr) == cr {
		goto c
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	Fn1292(m, b+960, b+688, b+672)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if k == 1 {
		goto h
	}
	if base.I32_wrap_i64(k) != 6 {
		goto T
	}
	cs = base.I32_trunc_sat_f64_u(bu)
	if cs != 62928 {
		ct = cs
		goto r
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn1341(m, l0, b+96, b+80, b+64)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
i:
	m.G0 = b + 976
	return
O:
	ga = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ga) != 0 {
		goto p
	}
	Fn2564(m, 42, 38248)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2564(m, 42, 38248)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn1107(m, b+960, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(n+r))) = o
	if o == 0 {
		goto s
	}
	ck = o & 3
	if uint32(o) < 4 {
		aH = 0
		goto U
	}
	cl = 0
	aE = r
	aF = ay
V:
	T = n + aE
	U = 4
	V = n + aF
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	*(*uint16)(unsafe.Add(a, uint32(T+U))) = uint16(fm)
	cm = 6
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	*(*uint16)(unsafe.Add(a, uint32(T+cm))) = uint16(fn)
	cn = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(V+cm))))
	*(*uint16)(unsafe.Add(a, uint32(T+cn))) = uint16(fo)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	*(*uint16)(unsafe.Add(a, uint32(T+10))) = uint16(fp)
	aG = cl + U
	if o&-4 != aG {
		cl = aG
		aE = aE + cn
		aF = aF + U
		goto V
	}
	if ck == 0 {
		goto s
	}
	aH = aG
U:
	co = 4
	aI = aH + ay + n + co
	aJ = r + aH<<1 + n + co
	cp = ck
W:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fq)
	cq = cp + -1
	if cq != 0 {
		aI = aI + 1
		aJ = aJ + 2
		cp = cq
		goto W
	}
s:
	bT = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bT
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(r)
	J = bT
	goto g
R:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ca+13)>>3))+uint32(_consts[54]))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[9]))))
	aB = cf * 12
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	if uint32(e8) <= uint32(R) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10]))) = R + cg
	e9 = *(*int32)(unsafe.Add(a, _consts[12]))
	fa = 67
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(R)>>4)))) = uint8(fa)
	r = R
	goto j
Y:
	r = ce
	goto j
Z:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	dA = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dA) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[57]))
	e7 = Fn2538(m, e6, 33561962, p)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10]))) = Q + cd
	e3 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(Q)>>4)))) = uint8(cc)
	ce = Q
	goto t
S:
	eZ = 0
	dw = *(*int64)(unsafe.Add(a, _consts[58]))
	dx = *(*int64)(unsafe.Add(a, _consts[59]))
	bB = dw + dx
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	dy = *(*int64)(unsafe.Add(a, _consts[61]))
	if dy < 51 {
		as = aq
		goto ab
	}
	dz = *(*int64)(unsafe.Add(a, _consts[62]))
	bC = dz << 1
	bD = 134217728
	if bC < bD {
		goto ac
	}
	ar = bD
ad:
	if aq < ar {
		goto ae
	}
	bE = aq
af:
	as = bE
ab:
	bF = 134217728
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if uint64(bG) < uint64(bF) {
		goto ag
	}
	H = 0
ah:
	bH = 1048576
	if uint64(bH) < uint64(H) {
		goto ai
	}
	bI = bH
aj:
	if uint64(H) < uint64(as) {
		goto ak
	}
	bJ = as
al:
	if bB < bJ {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn2587(m, bB)
	a = m.M
am:
	if uint32(y) < 8193 {
		goto an
	}
	e0 = Fn2588(m, y, cc)
	a = m.M
	ce = e0
	goto t
ac:
	ar = bC
	goto ad
ae:
	bE = ar
	goto af
ag:
	H = int64(uint64(bF-bG) >> 2)
	goto ah
ai:
	bI = H
	goto aj
ak:
	bJ = bI
	goto al
an:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[54]))))
	e1 = Fn2586(m, az)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[9]))))
	aA = az * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[11])))
	if uint32(e2) <= uint32(Q) {
		y = cd
		goto q
	}
	goto aa
X:
	ch = 67
	fb = m.G0
	q = fb - 32
	m.G0 = q
	z = cg
u:
	fc = *(*int32)(unsafe.Add(a, _consts[6]))
	if fc != 0 {
		goto ao
	}
	Fn2568(m)
	a = m.M
	goto u
ap:
	r = cj
	goto j
aq:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fj
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	dF = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dF) >> 20)
	fk = *(*int32)(unsafe.Add(a, _consts[57]))
	fl = Fn2538(m, fk, 33561962, q)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10]))) = S + ci
	fh = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(S)>>4)))) = uint8(ch)
	cj = S
	goto v
ao:
	fd = 0
	dB = *(*int64)(unsafe.Add(a, _consts[58]))
	dC = *(*int64)(unsafe.Add(a, _consts[59]))
	bK = dB + dC
	at = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	dD = *(*int64)(unsafe.Add(a, _consts[61]))
	if dD < 51 {
		av = at
		goto as
	}
	dE = *(*int64)(unsafe.Add(a, _consts[62]))
	bL = dE << 1
	bM = 134217728
	if bL < bM {
		goto at
	}
	au = bM
au:
	if at < au {
		goto av
	}
	bN = at
aw:
	av = bN
as:
	bO = 134217728
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if uint64(bP) < uint64(bO) {
		goto ax
	}
	I = 0
ay:
	bQ = 1048576
	if uint64(bQ) < uint64(I) {
		goto az
	}
	bR = bQ
aA:
	if uint64(I) < uint64(av) {
		goto aB
	}
	bS = av
aC:
	if bK < bS {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn2587(m, bK)
	a = m.M
aD:
	if uint32(z) < 8193 {
		goto aE
	}
	fe = Fn2588(m, z, ch)
	a = m.M
	cj = fe
	goto v
at:
	au = bL
	goto au
av:
	bN = au
	goto aw
ax:
	I = int64(uint64(bO-bP) >> 2)
	goto ay
az:
	bR = I
	goto aA
aB:
	bS = bR
	goto aC
aE:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[54]))))
	ff = Fn2586(m, aC)
	a = m.M
	if ff == 0 {
		goto aq
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[9]))))
	aD = aC * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[11])))
	if uint32(fg) <= uint32(S) {
		z = ci
		goto u
	}
	goto ar
aF:
	Fn2564(m, 42, 38312)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[9]))))
	aK = cu * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10])))
	fu = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	if uint32(fu) <= uint32(W) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10]))) = W + cv
	fv = *(*int32)(unsafe.Add(a, _consts[12]))
	fw = 72
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(W)>>4)))) = uint8(fw)
	c = W
aH:
	fy = 0
	cw = *(*int32)(unsafe.Add(a, _consts[2]))
	X = cw + c
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	cx = c + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, cw+cx, int32(0), int32(32))
	bv = base.F64_convert_i32_u(c)
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bU = aw & 4294967295
	if bU != 0 {
		goto aI
	}
	cy = base.I32_trunc_sat_f64_u(bw)
	if cy == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if cy == 0 {
		goto aK
	}
aL:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Fn1114(m, b+960, b+656)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
aM:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(dm)&9223372036854775807 {
		am = float64(0)
		goto aN
	}
	bx = base.F64_trunc(dm)
	dn = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(bx, base.F64_mul(base.F64_trunc(base.F64_mul(bx, float64(2.3283064365386963e-10))), dn)), bx)
	if base.F64_lt(by, float64(0)) != 0 {
		goto aO
	}
	do = by
aP:
	am = do
aN:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = am
	if s != 0 {
		w = am
		goto w
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = Z + c
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aM) <= uint32(Y) {
		aO = Z
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(aN) <= uint32(Y) {
		aO = Z
		goto x
	}
	if uint32(aM) < uint32(aN) {
		goto aQ
	}
	cz = aN
aR:
	cA = (cz - Y) << 3
	if cA == 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cB = 0
	base.MemoryFill(m, Z+fA+cB, cB, cA)
aS:
	fB = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = fB
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	goto i
h:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn1736(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto i
r:
	if k != 7 {
		goto h
	}
	if ct == 0 {
		goto c
	}
	goto h
T:
	if k == 0 {
		goto c
	}
	ct = base.I32_trunc_sat_f64_u(bu)
	goto r
aG:
	fx = Fn2566(m, cv, 72)
	a = m.M
	c = fx
	goto aH
y:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d7
	if base.F64_ne(w, float64(0)) != 0 {
		goto aT
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = ad + c
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) <= uint32(ac) {
		aX = ad
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(aW) <= uint32(ac) {
		aX = ad
		goto z
	}
	if uint32(aV) < uint32(aW) {
		goto aU
	}
	cI = aW
aV:
	cJ = (cI - ac) << 3
	if cJ == 0 {
		goto aW
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cK = 0
	base.MemoryFill(m, ad+fI+cK, cK, cJ)
aW:
	fJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = fJ
z:
	*(*int32)(unsafe.Add(a, uint32(aX+c))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aX:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	Fn1107(m, b+960, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto y
l:
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	fG = *(*int32)(unsafe.Add(a, uint32(cH+c)+4))
	*(*int64)(unsafe.Add(a, uint32(cH+fG))) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto i
m:
	ax = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
aY:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aZ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a0:
	ax = base.I64_extend_i32_u(cG) | -2212217395085312
	goto l
a1:
	bW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bW) {
		goto a2
	}
	bX = bW
a3:
	ax = bX
	goto l
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1&4294967167 != 67 {
		goto aX
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	goto y
k:
	aa = 1
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = ab + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(aa) {
		aS = ab
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(aa) {
		aS = ab
		goto B
	}
	if uint32(aQ) < uint32(aR) {
		goto a4
	}
	cC = aR
a5:
	cD = (cC - aa) << 3
	if cD == 0 {
		goto a6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, ab+fC+8, int32(0), cD)
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = fD
B:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = aa
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = J + -1
	if 3 < uint64(bV) {
		goto m
	}
	switch base.I32_wrap_i64(bV) {
	default:
		goto a1
	case 1, 2:
		goto m
	case 3:
		goto aY
	}
C:
	w = float64(4.294967295e+09)
	goto w
aJ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s == 0 {
		goto k
	}
	goto C
aK:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s != 0 {
		goto C
	}
	goto k
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if bU != 1 {
		goto aL
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dY
	goto aM
aO:
	do = base.F64_add(by, dn)
	goto aP
aQ:
	cz = aM
	goto aR
a4:
	cC = aQ
	goto a5
a2:
	bX = 9221120237041090560
	goto a3
A:
	fE = 0
	cE = Fn2544(m, fE, 4)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = cE + fF
	bY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(g, float64(0))
	if uint64(bY) < 4294967296 {
		goto a7
	}
	cF = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cF
	cG = cE
	goto a0
a7:
	cF = 1
	goto a8
aT:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = ae + base.I32_trunc_sat_f64_u(gd)
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = ae + base.I32_trunc_sat_f64_u(ge)
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL != -1 {
		e = cL
		goto D
	}
	an = float64(0)
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(fK-af)+-4)))
	if ag < 0 {
		d = an
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= A {
		goto a9
	}
	B = 1
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aZ {
		goto ba
	}
	if ag < af {
		d = an
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(B)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	a0 = base.I32_trunc_sat_f64_s(x)
bb:
	if a0 < 0 {
		d = an
		goto e
	}
	cQ = a0
bc:
	d = base.F64_convert_i32_u(cQ)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto F
	}
	e = base.I32_trunc_sat_f64_s(d)
D:
	switch e {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e <= h {
		goto bf
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	Fn2649(m, b+960, c, b+112)
	a = m.M
	gm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gm)
b:
	dj = 0
	if dj < f {
		goto bg
	}
	v = dj
bh:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = al + c
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(br) <= uint32(v) {
		bt = al
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(bs) <= uint32(v) {
		bt = al
		goto G
	}
	if uint32(br) < uint32(bs) {
		goto bi
	}
	dk = bs
bj:
	dl = (dk - v) << 3
	if dl == 0 {
		goto bk
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	base.MemoryFill(m, al+f7+v<<3, int32(0), dl)
bk:
	f8 = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = f8
G:
	*(*int32)(unsafe.Add(a, uint32(bt+c))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aU:
	cI = aV
	goto aV
a9:
	if !(85 <= uint32(A)) {
		B = 2
		goto n
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto n
	}
	if A == 90 {
		goto bl
	}
	cM = 8
bm:
	if A == 89 {
		goto bn
	}
	cN = cM
bo:
	B = cN
	goto n
bl:
	cM = 4
	goto bm
bn:
	cN = 2
	goto bo
E:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bp
	}
	cO = 2147483647
bq:
	if base.F64_ne(x, x) != 0 {
		goto br
	}
	cP = cO
bs:
	a0 = cP
	goto bb
ba:
	if aZ*B+af <= ag {
		cQ = aZ
		goto bc
	}
	d = an
	goto e
bp:
	cO = -2147483648
	goto bq
br:
	cP = 0
	goto bs
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bt
	}
	cR = 2147483647
bu:
	if base.F64_ne(d, d) != 0 {
		goto bv
	}
	cS = cR
bw:
	e = cS
	goto D
bt:
	cR = -2147483648
	goto bu
bv:
	cS = 0
	goto bw
be:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 67 {
		goto bx
	}
	if cW != 195 {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if fM < 1 {
		goto bz
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(fN)
bA:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	cZ = base.I32_trunc_sat_f64_s(j)
bB:
	if 1 <= h {
		goto bC
	}
	be = 0
	dp = float64(0)
bD:
	if base.F64_gt(w, base.F64_convert_i32_s(be)) == 0 {
		f = be
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(h)
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	Fn1095(m, b+960, b+400, b+384, b+368)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	Fn2649(m, b+960, c, b+352)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gl)
	goto b
bd:
	cT = 0
	if h < 1 {
		f = cT
		goto b
	}
	if base.F64_gt(w, float64(0)) == 0 {
		f = cT
		goto b
	}
	cU = 0
	a1 = cU
	a2 = cU
bE:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a1)
	a3 = a1 + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a3)
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn1095(m, b+960, b+624, b+608, b+592)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	Fn2649(m, b+960, c, b+576)
	a = m.M
	if h <= a3 {
		goto bF
	}
	cV = a2 + 1
	if cV < a2 {
		goto bG
	}
	a4 = cV
bH:
	if base.F64_gt(w, base.F64_convert_i32_s(a4)) != 0 {
		a1 = a3
		a2 = a4
		goto bE
	}
bF:
	gg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gg)
	goto b
bG:
	a4 = 2147483647
	goto bH
I:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = gh
	goto bA
bx:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ek
	Fn1045(m, b+960, b+560, b+544)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto I
by:
	Fn2564(m, 42, 38312)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	Fn1186(m, b+960, b+528, b+512)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto I
H:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bI
	}
	cX = 2147483647
bJ:
	if base.F64_ne(j, j) != 0 {
		goto bK
	}
	cY = cX
bL:
	cZ = cY
	goto bB
bI:
	cX = -2147483648
	goto bJ
bK:
	cY = 0
	goto bL
bC:
	a5 = 0
	a6 = aY + 4
	C = a5
	ah = a5
	a7 = a5
bM:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cZ != fR {
		bc = C
		bd = a7
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(C)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	fS = Fn2668(m, b+496, b+480)
	a = m.M
	if 1 < uint32(fS) {
		goto bN
	}
	c0 = 0
	if c0 < C {
		goto bO
	}
	t = c0
bP:
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = ai + c
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(a9) <= uint32(t) {
		bb = ai
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(ba) <= uint32(t) {
		bb = ai
		goto K
	}
	if uint32(a9) < uint32(ba) {
		goto bQ
	}
	c1 = ba
bR:
	c2 = (c1 - t) << 3
	if c2 == 0 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	base.MemoryFill(m, ai+fT+t<<3, int32(0), c2)
bS:
	fU = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = fU
K:
	*(*int32)(unsafe.Add(a, uint32(bb+c))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
bT:
	be = bc
	dp = base.F64_convert_i32_s(bd)
	goto bD
J:
	c3 = ah + 1
	if c3 < h {
		a6 = a6 + 2
		C = bc
		ah = c3
		a7 = bd
		goto bM
	}
	goto bT
bN:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ah)
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	er = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn1095(m, b+960, b+464, b+448, b+432)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn2649(m, b+960, c, b+416)
	a = m.M
	gj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bc = base.I32_trunc_sat_f64_s(gj)
	bd = ah + 1
	goto J
bO:
	t = C
	goto bP
bQ:
	c1 = a9
	goto bR
bf:
	bf = 0
	bg = h - e
	if bg < bf {
		ak = bf
		bp = bf
		goto o
	}
	c4 = 1
	if c4 < e {
		goto bU
	}
	c5 = c4
bV:
	c6 = 4
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = c7
	E = c7
bW:
	F = E
bX:
	if 1 <= e {
		goto bY
	}
	bi = E
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(D)
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	eG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	f2 = Fn2668(m, b+272, b+256)
	a = m.M
	if 1 < uint32(f2) {
		goto b0
	}
	de = 0
	if de < D {
		goto b1
	}
	u = de
b2:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = aj + c
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bk) <= uint32(u) {
		bm = aj
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(bl) <= uint32(u) {
		bm = aj
		goto L
	}
	if uint32(bk) < uint32(bl) {
		goto b3
	}
	df = bl
b4:
	dg = (df - u) << 3
	if dg == 0 {
		goto b5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	base.MemoryFill(m, aj+f3+u<<3, int32(0), dg)
b5:
	f4 = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = f4
L:
	*(*int32)(unsafe.Add(a, uint32(bm+c))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
o:
	if base.F64_gt(w, base.F64_convert_i32_s(ak)) == 0 {
		f = ak
		goto b
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	eR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	Fn1095(m, b+960, b+176, b+160, b+144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	Fn2649(m, b+960, c, b+128)
	a = m.M
	gs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gs)
	goto b
bU:
	c5 = e
	goto bV
b6:
	ak = D
	bp = E
	goto o
f:
	di = F + 1
	if di < F {
		goto b7
	}
	bo = di
b8:
	if bo <= bg {
		F = bo
		goto bX
	}
	goto b6
bY:
	if base.B2i32(c8|128 == 195) == 0 {
		goto aF
	}
	G = 0
	bh = aY + c6 + F<<1
b9:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if c8 != 195 {
		goto ca
	}
	b3 = 1
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= G {
		l = b3
		ao = math.Float64frombits(uint64(0x7ff8000000000000))
		goto M
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c6+G))))
	l = b3
	ao = base.F64_convert_i32_u(fZ)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ao
	c9 = fX & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(c9)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	da = Fn2670(m, b+304, b+288)
	a = m.M
	if da != 2 {
		dc = da
		goto cb
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if c9 != 0 {
		goto f
	}
	db = base.I32_trunc_sat_f64_u(ao)
	if db == 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae+db)))
	dc = base.B2i32(f1 == 0)
cb:
	if dc == 0 {
		goto f
	}
cc:
	dd = G + 1
	if c5 != dd {
		G = dd
		bh = bh + 2
		goto b9
	}
	bi = F
	goto bZ
ca:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	Fn1045(m, b+960, b+336, b+320)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = eD
	ao = gn
	goto M
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bv
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bi)
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	eM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn1095(m, b+960, b+240, b+224, b+208)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn2649(m, b+960, c, b+192)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dh = base.I32_trunc_sat_f64_s(gq)
	bn = bi + e
	if bn <= bg {
		D = dh
		E = bn
		goto bW
	}
	ak = dh
	bp = bn
	goto o
b1:
	u = D
	goto b2
b3:
	df = bk
	goto b4
b7:
	bo = 2147483647
	goto b8
bg:
	v = f
	goto bh
bi:
	dk = br
	goto bj
}
func Fn1763(m *base.Module) {
	a := m.M
	var ar, b, as, at, w, au, x, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, c, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, D, E, C, y, a0, a1, a2, a3, z int32
	var a4, F, a5, G, a6, a7, a8, a9, ba, bb int32
	var i, H, I, bc, bd, j, J, K, be, bf, k, L, N, bg, bh, l int64
	var O, P, bi, bj, n, Q, R, bk, bl, o, S, T, bm, bn, p, U int64
	var V, bo, bp, A, d, e, W, X, Y, bq, br, q, Z, aa, bs, bt int64
	var r, ab, ac, ad, f, bu, bv, ae, af, g, bw, bx, ag, ah, B, h int64
	var by, bz, ai, bA, bB, bC, s, aj, ak, bD, bE, t, al, am, bF, bG int64
	var u, an, ao, bH, bI, v, ap, aq, bJ, bK int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aC, aE, aH, aJ, aL, aN, aR, aT, aV, aX
	ar = m.G0
	b = ar - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+1648)) < 131073 {
		goto b
	}
	Fn947(m, b+1648)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = w
	*(*int32)(unsafe.Add(a, _consts[64])) = w
	*(*int32)(unsafe.Add(a, _consts[65])) = w
	*(*int32)(unsafe.Add(a, _consts[66])) = w
	*(*int32)(unsafe.Add(a, _consts[67])) = w
	*(*int32)(unsafe.Add(a, _consts[68])) = w
	*(*int32)(unsafe.Add(a, _consts[69])) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i
	H = 4658287719259045888
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	Fn1414(m, b+1632, b+800, b+784, b+768)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[70])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[71])) = bd
	*(*int32)(unsafe.Add(a, _consts[72])) = x
	*(*int32)(unsafe.Add(a, _consts[73])) = x
	*(*int32)(unsafe.Add(a, _consts[74])) = x
	*(*int32)(unsafe.Add(a, _consts[75])) = x
	*(*int32)(unsafe.Add(a, _consts[76])) = x
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	J = 4661357555723796480
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	Fn1414(m, b+1632, b+752, b+736, b+720)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	be = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[77])) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[78])) = bf
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	L = 4679045399279828992
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	Fn1414(m, b+1632, b+704, b+688, b+672)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[79])) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[80])) = bh
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l
	O = 4662729746235260928
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	Fn1414(m, b+1632, b+656, b+640, b+624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[81])) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[82])) = bj
	*(*int32)(unsafe.Add(a, _consts[83])) = aA
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = n
	Q = 4663336676653793280
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	Fn1414(m, b+1632, b+608, b+592, b+576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[84])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[85])) = bl
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o
	S = 4679194932861206528
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	Fn1414(m, b+1632, b+560, b+544, b+528)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[86])) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[87])) = bn
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	U = 4679201529930973184
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	Fn1414(m, b+1632, b+512, b+496, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = 0
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[88])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[89])) = bp
	A = 2
	*(*int64)(unsafe.Add(a, _consts[90])) = A
	d = 0
	*(*int64)(unsafe.Add(a, _consts[91])) = d
	e = 1
	*(*int64)(unsafe.Add(a, _consts[92])) = e
	*(*int64)(unsafe.Add(a, _consts[93])) = d
	*(*int64)(unsafe.Add(a, _consts[94])) = A
	*(*int64)(unsafe.Add(a, _consts[95])) = d
	*(*int64)(unsafe.Add(a, _consts[96])) = e
	*(*int64)(unsafe.Add(a, _consts[97])) = d
	*(*int64)(unsafe.Add(a, _consts[98])) = d
	*(*int64)(unsafe.Add(a, _consts[99])) = e
	*(*int64)(unsafe.Add(a, _consts[100])) = d
	*(*int64)(unsafe.Add(a, _consts[101])) = e
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	*(*int32)(unsafe.Add(a, _consts[109])) = c
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	*(*int32)(unsafe.Add(a, _consts[111])) = c
	*(*int64)(unsafe.Add(a, _consts[112])) = e
	*(*int64)(unsafe.Add(a, _consts[113])) = d
	*(*int64)(unsafe.Add(a, _consts[114])) = e
	*(*int64)(unsafe.Add(a, _consts[115])) = d
	*(*int64)(unsafe.Add(a, _consts[116])) = e
	*(*int64)(unsafe.Add(a, _consts[117])) = d
	*(*int64)(unsafe.Add(a, _consts[118])) = e
	*(*int64)(unsafe.Add(a, _consts[119])) = d
	*(*int64)(unsafe.Add(a, _consts[120])) = e
	*(*int64)(unsafe.Add(a, _consts[121])) = d
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	*(*int32)(unsafe.Add(a, _consts[123])) = c
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	*(*int32)(unsafe.Add(a, _consts[125])) = c
	*(*int32)(unsafe.Add(a, _consts[126])) = c
	*(*int32)(unsafe.Add(a, _consts[127])) = 1
	*(*int64)(unsafe.Add(a, _consts[128])) = e
	*(*int64)(unsafe.Add(a, _consts[129])) = d
	*(*int32)(unsafe.Add(a, _consts[130])) = c
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	*(*int64)(unsafe.Add(a, _consts[132])) = e
	*(*int64)(unsafe.Add(a, _consts[133])) = d
	*(*int64)(unsafe.Add(a, _consts[134])) = e
	*(*int64)(unsafe.Add(a, _consts[135])) = d
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	*(*int32)(unsafe.Add(a, _consts[137])) = c
	*(*int64)(unsafe.Add(a, _consts[138])) = e
	*(*int64)(unsafe.Add(a, _consts[139])) = d
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*int64)(unsafe.Add(a, _consts[142])) = e
	*(*int64)(unsafe.Add(a, _consts[143])) = d
	*(*int64)(unsafe.Add(a, _consts[144])) = e
	*(*int64)(unsafe.Add(a, _consts[145])) = d
	*(*int64)(unsafe.Add(a, _consts[146])) = e
	*(*int64)(unsafe.Add(a, _consts[147])) = d
	*(*int32)(unsafe.Add(a, _consts[148])) = c
	*(*int64)(unsafe.Add(a, _consts[149])) = A
	*(*int64)(unsafe.Add(a, _consts[150])) = d
	*(*int64)(unsafe.Add(a, _consts[151])) = e
	*(*int64)(unsafe.Add(a, _consts[152])) = d
	*(*int64)(unsafe.Add(a, _consts[153])) = A
	*(*int64)(unsafe.Add(a, _consts[154])) = d
	*(*int64)(unsafe.Add(a, _consts[155])) = e
	*(*int64)(unsafe.Add(a, _consts[156])) = d
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	*(*int32)(unsafe.Add(a, _consts[158])) = c
	*(*int32)(unsafe.Add(a, _consts[159])) = c
	*(*int32)(unsafe.Add(a, _consts[160])) = c
	*(*int64)(unsafe.Add(a, _consts[161])) = e
	*(*int64)(unsafe.Add(a, _consts[162])) = d
	*(*int32)(unsafe.Add(a, _consts[163])) = c
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	*(*int32)(unsafe.Add(a, _consts[165])) = c
	*(*int64)(unsafe.Add(a, _consts[166])) = e
	*(*int64)(unsafe.Add(a, _consts[167])) = d
	*(*int32)(unsafe.Add(a, _consts[168])) = c
	*(*int64)(unsafe.Add(a, _consts[169])) = e
	*(*int64)(unsafe.Add(a, _consts[170])) = d
	*(*int64)(unsafe.Add(a, _consts[171])) = e
	*(*int64)(unsafe.Add(a, _consts[172])) = d
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	*(*int32)(unsafe.Add(a, _consts[174])) = c
	*(*int32)(unsafe.Add(a, _consts[175])) = c
	*(*int32)(unsafe.Add(a, _consts[176])) = c
	*(*int64)(unsafe.Add(a, _consts[177])) = 72
	*(*int64)(unsafe.Add(a, _consts[178])) = 4697255029822717952
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	X = 4678156993884585984
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	Fn1111(m, b+1632, b+464, b+448, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[179])) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[180])) = br
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q
	Z = 4674569287443152896
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	Fn1414(m, b+1632, b+416, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = -1
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[182])) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[183])) = bt
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	ab = 4674909036536135680
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	Fn1414(m, b+1632, b+368, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	ad = 1
	*(*int64)(unsafe.Add(a, _consts[184])) = ad
	f = 0
	*(*int64)(unsafe.Add(a, _consts[185])) = f
	*(*int64)(unsafe.Add(a, _consts[186])) = ad
	*(*int64)(unsafe.Add(a, _consts[187])) = f
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[53])) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[52])) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	ae = 4675346642163990528
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	Fn1414(m, b+1632, b+320, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	g = 0
	*(*int64)(unsafe.Add(a, _consts[188])) = g
	*(*int64)(unsafe.Add(a, _consts[189])) = g
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[190])) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[191])) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g
	ag = 4676202062210400256
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn1414(m, b+1632, b+272, b+256, b+240)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	B = 195
	*(*int64)(unsafe.Add(a, _consts[192])) = B
	h = 0
	*(*int64)(unsafe.Add(a, _consts[193])) = h
	*(*int64)(unsafe.Add(a, _consts[194])) = B
	*(*int64)(unsafe.Add(a, _consts[195])) = h
	*(*int64)(unsafe.Add(a, _consts[196])) = 1
	*(*int64)(unsafe.Add(a, _consts[197])) = h
	by = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[198])) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[199])) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int32)(unsafe.Add(a, _consts[200])) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	ai = 4676406571373166592
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn1414(m, b+1632, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[201])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[202])) = bC
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	aj = 4676412068931305472
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1414(m, b+1632, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[203])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[204])) = bE
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	al = 4676426362582466560
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1414(m, b+1632, b+128, b+112, b+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[205])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[206])) = bG
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	an = 4676431860140605440
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1414(m, b+1632, b+80, b+64, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[207])) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[208])) = bI
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	ap = 4676437357698744320
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn1414(m, b+1632, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[209])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[210])) = bK
	D = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[9]))))
	C = D * 12
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	if uint32(a0) <= uint32(y) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = y + E
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = 37
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(y)>>4)))) = uint8(a2)
	z = y
d:
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a4+z))) = aZ
	F = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	G = a5 + z + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(F)
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a6+z)+4)) = 1
	Fn1004(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn1005(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn1006(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn393(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn1132(m, b+1632)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		m.G0 = b + 3696
		return
	}
a:
	return
c:
	a3 = Fn2566(m, E, 37)
	a = m.M
	z = a3
	goto d
}
