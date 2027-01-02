package p178

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p177"
	"math"
	"unsafe"
)

func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bw, b, bx, by, Q, e, c, g, bz, h, u, bA, R, S, T, bB int32
	var U, bC, bD, bE, i, bF, V, W, j, bG, k, v, bH, X, Y, Z int32
	var bI, aa, ab, ac, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, w int32
	var ad, ae, af, l, bU, n, x, bV, ag, ah, ai, bW, bX, aj, o, bY int32
	var p, y, bZ, ak, al, am, b0, an, ao, q, b1, r, z, b2, ap, aq int32
	var ar, b3, b4, as, at, A, au, b5, B, b6, C, av, b7, D, b8, b9 int32
	var ca, cb, aw, s, cc, t, E, cd, ax, ay, az, ce, cf, cg int32
	var d, aA, ch, ci, cj, ck, aB, aC, cl, cm, cn, co, cp, cq, cr, aD int64
	var cs, ct, aE, cu, cv, aF, cw, cx, cy, cz, aG, aH, aI, cA, cB, aJ int64
	var cC, cD, cE, aK, cF, cG, cH, aL, cI, F, cJ, cK, cL, aM, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var aN, c4, c5, c6, aO, aP, c7, c8, c9, da, aQ, db, dc, dd, de, aR int64
	var df, aS, aT, dg, dh, di, aU, aV, aW, dj, dk, dl, dm, G, dn, do int64
	var dp, dq, dr, H, ds, dt, du, aX, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, aY, dG, I, dH, dI, aZ, dJ, dK, dL, a0, a1, a2, dM int64
	var a3, a4, a5, a6, dN, dO, dP, dQ, dR, dS, a7 int64
	var a8, f, dT, dU, a9, ba, bb, bc, bd, dV, dW, dX, dY, dZ, d0, be float64
	var bf, d1, d2, J, K, bg, bh, bi, d3, bj, d4, d5, bk, d6, L, bl float64
	var bm, bn, N, bo, bp, bq, O, br, bs, bt, d7, d8, P, bu, bv, d9 float64
	var ea float64
	bw = m.G0
	b = bw - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bx-(b+1072)) < 131073 {
		goto i
	}
	Fn8678(m, b+1072)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	Q = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+72))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = a8
	if aA == 7 {
		goto z
	}
	g = Q
A:
	if g == 0 {
		h = Q
		goto B
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = bz
B:
	f = base.F64_convert_i32_u(l1)
	if h == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(u)>>16) != h {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	R = e + bA
	S = u & 65535
	T = S << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	U = R + T + u&65528 + 8
	aB = ch
C:
	dT = *(*float64)(unsafe.Add(a, uint32(U)))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	Fn10157(m, b+992, b+736, 135176, 3354792)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	Fn9870(m, b+800, b+720, b+704, b+688)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aD+-1) {
		goto D
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ba = float64(0)
	i = base.F64_gt(a9, ba) | base.F64_lt(a9, ba) ^ 1
k:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aE+-1) {
		goto E
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = float64(0)
	V = base.F64_gt(bb, bc) | base.F64_lt(bb, bc) ^ 1
F:
	if V != 0 {
		goto b
	}
	if i^1 != 0 {
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	bd = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bd
	W = 0
	if aF == 7 {
		goto G
	}
	j = W
H:
	if j == 0 {
		k = W
		goto I
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = bG
I:
	if k == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(v)>>16) != k {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	X = e + bH
	Y = v & 65535
	Z = Y << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	aa = X + Z + v&65528 + 8
	aG = cw
J:
	aH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	dV = *(*float64)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(ab)
	ac = e + ab
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+144)))
	dW = *(*float64)(unsafe.Add(a, uint32(ac)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	cA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cA
	Fn10157(m, b+3120, b+624, 235096, 3354936)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	dY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dX
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aJ
	cC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cC
	Fn10157(m, b+928, b+608, 139696, 3355008)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	bL = Fn10129(m, b+592, 139872, 6)
	a = m.M
	if bL != 0 {
		goto K
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dZ
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	Fn10157(m, b+880, b+576, 139696, 3355080)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	bN = Fn10129(m, b+560, 80, 11)
	a = m.M
	if bN == 0 {
		goto c
	}
K:
	d0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d0
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	Fn10157(m, b+3120, b+544, 130592, 3355152)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	if 1 < uint64(F+-1) {
		goto L
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto m
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = f
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d2
M:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c1
	Fn9876(m, b+3120, b+464, b+448, b+432, b+416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	K = float64(0)
	ad = base.F64_gt(J, K) | base.F64_lt(J, K)
	if ad != 0 {
		goto O
	}
	bg = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bg
	if ad == 0 {
		goto d
	}
n:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = da
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aQ
	bj = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bj
	aj = 0
	if aQ == 7 {
		goto Q
	}
	o = aj
R:
	if o == 0 {
		p = aj
		goto S
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bY
S:
	if p == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(y)>>16) != p {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	ak = e + bZ
	al = y & 65535
	am = al << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	an = ak + am + y&65528 + 8
	aR = db
T:
	d4 = *(*float64)(unsafe.Add(a, uint32(an)))
	df = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = df
	aS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d4
	bk = *(*float64)(unsafe.Add(a, uint32(c)+72))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bk
	ao = 0
	if aT == 7 {
		goto U
	}
	q = ao
V:
	if q == 0 {
		r = ao
		goto W
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+q)+6)))
	r = b1
W:
	if r == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+r<<2&28)+uint32(_consts[5])))
	if int32(uint32(z)>>16) != r {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e+q)+12))
	ap = e + b2
	aq = z & 65535
	ar = aq << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dg
	d6 = *(*float64)(unsafe.Add(a, uint32(ap+ar+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d6
X:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn10157(m, b+960, b+320, 124552, 3355728)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aW+-1) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	L = float64(0)
	bl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	as = base.F64_gt(bl, L) | base.F64_lt(bl, L)
	if as != 0 {
		goto Z
	}
	bm = float64(1)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bm
	if as == 0 {
		goto e
	}
q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	dn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dn
	if 1 < uint64(G+-1) {
		goto ab
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto r
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	ds = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ds
	if 1 < uint64(H+-1) {
		goto ac
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto s
	}
g:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aX
	d7 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d7
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	dD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	Fn9924(m, b+3120, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d8
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	Fn10157(m, b+3120, b+128, 111736, 3355800)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	I = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = P
	if 1 < uint64(I+-1) {
		goto ad
	}
	bu = float64(0)
	if base.F64_gt(P, bu)|base.F64_lt(P, bu) == 1 {
		goto t
	}
h:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	m.G0 = b + 3136
	return
a:
	return
z:
	g = base.I32_trunc_sat_f64_u(a8)
	goto A
j:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cj
	Fn9162(m, b+3120, b+752, 292256, 3354720)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	U = b + 3120
	aB = ck
	goto C
D:
	if base.B2i32(aD == 0) != 0 {
		i = 1
		goto k
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ct
	bE = Fn10003(m, b+672)
	a = m.M
	i = base.B2i32(bE == 0)
	goto k
E:
	if aE == 0 {
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cv
	bF = Fn10003(m, b+656)
	a = m.M
	V = base.B2i32(bF == 0)
	goto F
G:
	j = base.I32_trunc_sat_f64_u(bd)
	goto H
l:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cy
	Fn9162(m, b+3120, b+640, 245448, 3354864)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	aa = b + 3120
	aG = cz
	goto J
m:
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	cM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cM
	Fn10157(m, b+864, b+512, 130592, 3355224)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	Fn10157(m, b+848, b+496, 128032, 3355296)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	Fn10157(m, b+832, b+480, 128040, 3355368)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	goto M
L:
	if F == 0 {
		goto c
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	bP = Fn10003(m, b+528)
	a = m.M
	if bP == 0 {
		goto c
	}
	goto m
d:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	bi = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bi
	af = 0
	if aN == 7 {
		goto ae
	}
	l = af
af:
	if l == 0 {
		n = af
		goto ag
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = bU
ag:
	if n == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[6])))
	if int32(uint32(x)>>16) != n {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	ag = e + bV
	ah = x & 65535
	ai = ah << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c4
	d3 = *(*float64)(unsafe.Add(a, uint32(ag+ai+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = d3
ah:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	Fn10157(m, b+1008, b+368, 124552, 3355512)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c8
	goto n
N:
	if w&255 != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4607182418800017408
	goto d
O:
	bg = K
	goto P
ai:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c3
	ae = Fn10003(m, b+400)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if ae != 0 {
		goto aj
	}
	bh = float64(1)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bh
	if ae != 0 {
		goto n
	}
	goto d
aj:
	bh = float64(0)
	goto ak
ae:
	l = base.I32_trunc_sat_f64_u(bi)
	goto af
u:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	Fn9162(m, b+3120, b+384, 245536, 3355440)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ah
Q:
	o = base.I32_trunc_sat_f64_u(bj)
	goto R
o:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dd
	Fn9162(m, b+3120, b+352, 279968, 3355584)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	an = b + 3120
	aR = de
	goto T
U:
	q = base.I32_trunc_sat_f64_u(bk)
	goto V
p:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = di
	Fn9162(m, b+784, b+336, 245536, 3355656)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto X
e:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	N = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(A) & 255
	au = 1
	if uint32(au) < uint32((A+-1)&255) {
		goto al
	}
	bo = float64(0)
	B = base.F64_gt(N, bo) | base.F64_lt(N, bo) ^ 1
v:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(B)
	goto q
Y:
	if aW == 0 {
		goto e
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	at = Fn10003(m, b+304)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	if at != 0 {
		goto am
	}
	bn = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bn
	if at != 0 {
		goto q
	}
	goto e
Z:
	bm = L
	goto aa
am:
	bn = float64(0)
	goto an
al:
	if A&255 == 0 {
		B = au
		goto v
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dm
	b5 = Fn10003(m, b+288)
	a = m.M
	B = base.B2i32(b5 == 0)
	goto v
r:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	O = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(C) & 255
	av = 1
	if uint32(av) < uint32((C+-1)&255) {
		goto ao
	}
	br = float64(0)
	D = base.F64_gt(O, br) | base.F64_lt(O, br) ^ 1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(D)
	goto f
ab:
	if G == 0 {
		goto f
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dp
	b6 = Fn10003(m, b+272)
	a = m.M
	if b6 == 0 {
		goto f
	}
	goto r
ao:
	if C&255 == 0 {
		D = av
		goto w
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dr
	b7 = Fn10003(m, b+256)
	a = m.M
	D = base.B2i32(b7 == 0)
	goto w
s:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(i ^ 1)
	goto g
ac:
	if H == 0 {
		goto g
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	b8 = Fn10003(m, b+240)
	a = m.M
	if b8 == 0 {
		goto g
	}
	goto s
t:
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	bv = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bv
	aw = 0
	if aZ == 7 {
		goto ap
	}
	s = aw
aq:
	if s == 0 {
		t = aw
		goto ar
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(e+s)+6)))
	t = cc
ar:
	if t == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+t<<2&28)+uint32(_consts[7])))
	if int32(uint32(E)>>16) != t {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	ax = e + cd
	ay = E & 65535
	az = ay << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dJ
	d9 = *(*float64)(unsafe.Add(a, uint32(ax+az+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = d9
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a0
	ea = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ea
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	dM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	Fn10157(m, b+3120, b+80, 111736, 3355944)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a4
	a5 = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	dR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	Fn9933(m, b+3120, b+64, b+48, b+32, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto h
ad:
	if I == 0 {
		goto h
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	cb = Fn10003(m, b+112)
	a = m.M
	if cb == 0 {
		goto h
	}
	goto t
ap:
	s = base.I32_trunc_sat_f64_u(bv)
	goto aq
x:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	Fn9162(m, b+3120, b+96, 270152, 3355872)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, aV, aW, e, c, aX, aY, aZ, a0, a1, l, a2, a3, a4, a5 int32
	var H, a6, a7, a8, a9, ba, bb, s, I, bc, bd, be, bf, bg, bh, bi int32
	var t, u, J, f, K, v, bj, bk, bl, L, bm, bn, bo, bp, N, O int32
	var g, P, w, bq, br, bs, Q, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, R, bF, bG, bH, bI, bJ, bK, bL int32
	var d, S, bM, bN, bO, bP, bQ, bR, T, U, bS, bT, V, W, o, bU int64
	var X, bV, bW, bX, bY, p, bZ, b0, b1, b2, b3, b4, b5, b6, Y, b7 int64
	var Z, aa, ab, b8, b9, ca, ac, cb, ad, ae, af, ag, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, ah, cl, ai, aj, ak, al, am, cm, cn, co, h int64
	var cp, x, an, cq, cr, y, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, i, cJ, z, ao, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, q, ap, aq, cZ, c0, c1 int64
	var c2, c3, ar, c4, c5, c6, c7, as, c8, c9, da, db, dc, at, dd, au int64
	var av, aw, de, A, ax, ay, az, aA, df, dg, dh, di, dj, dk, B, dl int64
	var aB, aC, dm, dn, do, dp, dq, dr, aD, ds, C, aE, aF, aG, dt, du int64
	var dv, dw, D, dx, aH int64
	var aI, j, dy, dz, dA, dB, E, dC, dD, dE, r, dF, dG, dH, aJ, aK float64
	var dI, dJ, dK, aL, k, dL, aM, dM, F, n, dN, dO, aN, dP, G, aO float64
	var aP, aQ, dQ, dR, dS, dT, dU, aR, dV, dW, aS, aT, dX float64
	aU = m.G0
	b = aU - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aV-(b+1328)) < 131073 {
		goto l
	}
	Fn8678(m, b+1328)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	aI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = aI
	j = base.F64_convert_i32_u(l1)
	if S != 1 {
		goto m
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM != 1 {
		goto m
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(aI, dy) != 0 {
		goto n
	}
o:
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	dC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dC
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bV
	Fn10157(m, b+1264, b+816, 127048, 3956640)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a3 != 72 {
		goto B
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dD))))
	p = 1
	r = base.F64_convert_i32_u(a4)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = r
	if l != 1 {
		goto D
	}
	if p != 1 {
		goto c
	}
	if base.F64_eq(E, r) != 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = j
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b7
	Fn10157(m, b+3392, b+704, 127048, 3956784)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aa
	dG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = j
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
	Fn9878(m, b+1152, b+688, b+672)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	Fn10157(m, b+1136, b+656, 128016, 3956856)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	s = b + 1136
E:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ae
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = j
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ag
	aK = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aK
	if ag != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	bc = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aK))))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bc)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = base.I64_extend_i32_u(I) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = aJ
	if I&255 != 1 {
		goto p
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if cg != 1 {
		goto p
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_lt(aJ, dI) != 0 {
		goto q
	}
b:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	m.G0 = b + 3408
	return
a:
	return
n:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR != 1 {
		goto H
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aZ)
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(dz, float64(1))
r:
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	dB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dB
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = o
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	Fn9881(m, b+3392, b+848, b+832)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto o
m:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	aX = Fn10149(m, b+912, b+896)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 < aX {
		goto o
	}
	goto n
H:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = T
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	Fn9558(m, b+1312, b+880, b+864)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	V = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = dA
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto r
	}
	Fn10056(m, l1)
	a = m.M
	goto r
B:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	Fn9872(m, b+3392, b+800)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	p = bY
	r = dE
	goto C
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = j
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	dH = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	Fn10157(m, b+1200, b+720, 128040, 3956712)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = b + 1200
	goto E
D:
	H = base.I32_wrap_i64(p)
	if l&127 != 67 {
		goto I
	}
	if H&-129 == 67 {
		goto J
	}
I:
	if l != H {
		goto c
	}
	if l != 4 {
		goto K
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b2
	a6 = Fn10146(m, b+784, b+768)
	a = m.M
	if a6 == 0 {
		goto d
	}
	goto c
K:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(r) {
		goto d
	}
	goto c
J:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	a7 = Fn10130(m, b+752, b+736)
	a = m.M
	if a7 == 0 {
		goto c
	}
	goto d
F:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cd
	Fn9872(m, b+3392, b+640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cf
	goto G
q:
	dJ = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dJ
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cl
	Fn10157(m, b+1232, b+592, 443848, 3956928)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	Fn10157(m, b+3392, b+576, 445432, 3957000)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = al
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	dK = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	Fn10157(m, b+3392, b+560, 448304, 3957072)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = co
	aL = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	k = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = k
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = base.I64_extend_i32_u(u) & 255
	if t != 72 {
		goto L
	}
	if u&255 != 1 {
		goto i
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto s
	}
	f = base.I32_trunc_sat_f64_u(k)
M:
	if 2147483646 < uint32(f) {
		goto t
	}
	if base.F64_ne(k, base.F64_convert_i32_u(f)) != 0 {
		goto t
	}
	K = base.I32_trunc_sat_f64_u(aL)
	v = e + K
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bj) <= uint32(f) {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bk) <= uint32(f) {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bl+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	F = base.F64_reinterpret_i64(h)
	y = 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = F
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if N != 72 {
		goto O
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cI != 1 {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(n)
P:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(n, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	P = base.I32_trunc_sat_f64_u(dN)
	w = e + P
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bq) <= uint32(g) {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(br) <= uint32(g) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+bs+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto Q
	}
	G = base.F64_reinterpret_i64(i)
	q = 1
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	ap = 4687712299685773312
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c3
	Fn9876(m, b+992, b+320, b+304, b+288, b+272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ar+-1) {
		goto R
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto b
	}
S:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	Fn10157(m, b+3392, b+240, 128016, 3957144)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	as = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = aQ
	if as != 1 {
		goto y
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if c8 != 1 {
		goto y
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_lt(aQ, dQ) == 0 {
		goto b
	}
T:
	dR = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dR
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	Fn10157(m, b+3392, b+192, 444056, 3957216)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = au
	dS = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dS
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	de = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = de
	Fn9067(m, b+3392, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = A
	if base.I32_wrap_i64(A) != 4 {
		goto U
	}
	ay = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn9085(m, b+3392, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aA
	df = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = df
	R = base.B2i32(aA == 1)
V:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if dg != 1 {
		goto z
	}
	if R == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aR = base.F64_add(dT, dU)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aR
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aR
A:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	aC = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aC
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	Fn9876(m, b+3392, b+112, b+96, b+80, b+64)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dW
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	Fn9067(m, b+3392, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	aS = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aS
	if base.I32_wrap_i64(C) != 4 {
		goto W
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aE
	aF = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn9085(m, b+1216, b+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
X:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	Fn9558(m, b+3392, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = D
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dx
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = dX
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
	goto h
p:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ck
	be = Fn10149(m, b+624, b+608)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != -1 {
		goto b
	}
	goto q
i:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	Fn9878(m, b+3392, b+512, b+496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
	goto j
L:
	if t&127 != 67 {
		goto i
	}
	if u&255 != 1 {
		goto i
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cz
	Fn9060(m, b+3392, b+544, b+528)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cB
	goto j
s:
	if base.F64_gt(k, float64(0)) != 0 {
		goto Y
	}
	J = 0
Z:
	f = J
	goto M
Y:
	J = -1
	goto Z
t:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	Fn9878(m, b+1072, b+480, b+464)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto j
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(K)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	Fn9424(m, b+3392, b+448, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	F = dM
	y = cr
	goto u
N:
	if h&4398046511104 == 0 {
		goto aa
	}
	L = b + 3392
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	aM = dL
	x = cp
ab:
	if base.I32_wrap_i64(x) != 0 {
		F = aM
		y = x
		goto u
	}
	goto e
aa:
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	x = int64(uint64(h)>>43) & 255
	goto ab
g:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	G = dP
	q = cY
	goto x
k:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cX
	Fn9878(m, b+3392, b+400, b+384)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
O:
	if N&-129 != 67 {
		goto k
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cP != 1 {
		goto k
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cT
	Fn9060(m, b+3392, b+432, b+416)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto g
v:
	if base.F64_gt(n, float64(0)) != 0 {
		goto ac
	}
	O = 0
ad:
	g = O
	goto P
ac:
	O = -1
	goto ad
w:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cO
	Fn9878(m, b+3392, b+368, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto g
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(P)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	Fn9424(m, b+3392, b+336, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
Q:
	if i&4398046511104 == 0 {
		goto ae
	}
	Q = b + 3392
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	aN = dO
	z = cJ
af:
	if base.I32_wrap_i64(z) != 0 {
		G = aN
		q = z
		goto x
	}
	goto f
ae:
	aN = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	z = int64(uint64(i)>>43) & 255
	goto af
R:
	if ar == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	by = Fn10003(m, b+256)
	a = m.M
	if by == 0 {
		goto b
	}
	goto S
y:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	bA = Fn10149(m, b+224, b+208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto b
	}
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 4607182418800017408
	R = 1
	goto V
z:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	Fn9558(m, b+3392, b+144, b+128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dl
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dV
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto A
	}
	Fn10056(m, l1)
	a = m.M
	goto A
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 4607182418800017408
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aG
	if C != aG {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	aT = base.F64_add(aS, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aT
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bK)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aT
	goto h
}
func Fn3182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, e, t, g, h, aA, u, aB, aC, aD, v, w, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, i, bg, bh, bi, bj, bk, bl, bm, bn, d int32
	var x, y, bo, z, A, bp, B, C, bq, D, E, br, F, G, bs, H int32
	var I, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var c, bE, bF, J, bG, bH, bI, K, L, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, N, bT, bU, bV, bW, bX, bY, bZ, b0, b1, O, b2, b3 int64
	var b4, b5, b6, P, b7, b8, b9, ca, cb, Q, cc, cd, ce, cf, cg, R int64
	var ch, ci, cj, ck, cl, S, cm, cn, co, cp, cq, T, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, U, cA, cB, cC, cD, cE, V, cF, cG, cH, cI int64
	var cJ, W, cK, cL, cM, cN, cO, X, cP, cQ, cR, cS, cT, Y, cU, cV int64
	var cW, cX, cY, Z, cZ, c0, c1, c2, c3, aa, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, ab, dd, de, df, dg, dh, ac, di, dj, dk, dl, dm, ad int64
	var dn, do, dp, dq, dr, ae, ds, dt, du, af, j, dv, ag, k, dw, ah int64
	var ai, l, dx, aj, ak, n, dy, al, am, o, dz, an, ao, p, dA, ap int64
	var aq, dB, dC, q, dD, dE, dF, r, dG, s, ar, as, at, au, dH, av int64
	var aw int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX float64
	ax = m.G0
	b = ax - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ay-(b+1584)) < 131073 {
		goto b
	}
	Fn8678(m, b+1584)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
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
	e = Fn10114(m, l1, 9)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bF
	t = 2
	Fn9120(m, b+1552, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	h = g + base.I32_trunc_sat_f64_u(dI)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aA)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if u != 0 {
		goto d
	}
	aB = Fn10115(m, 447648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aB)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bI
	Fn9394(m, b+1200, b+1040, 2263272, b+1024)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = K
	L = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = L
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bM
	Fn9304(m, b+1200, b+1008, b+992, b+976)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = Fn10113(m, w+3179, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == v {
		goto f
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	Fn9166(m, b+1568, b+960, 97648, b+944, 3906024, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bS
	aH = Fn10113(m, w+3184, 0)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aH)
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	Fn9166(m, b+1200, b+928, 97696, b+912, 3906816, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bX
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if aJ == 0 {
		goto g
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b1
	Fn9166(m, b+1200, b+896, 97744, b+880, 3906888, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = Fn10113(m, f+3190, aL)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(aM)
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	Fn9166(m, b+1200, b+864, 98056, b+848, 3907392, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b6
	aO = Fn10113(m, f+3186, 0)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aO)
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Fn9166(m, b+1200, b+832, 98672, b+816, 3907608, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cb
	aQ = Fn10113(m, f+3178, e)
	a = m.M
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aQ)
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	Fn9166(m, b+1200, b+800, 102208, b+784, 3908544, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cg
	aS = Fn10113(m, f+3187, 0)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(aS)
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	Fn9166(m, b+1200, b+768, 102312, b+752, 3908688, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cl
	aU = Fn10113(m, f+3188, e)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aU)
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	Fn9166(m, b+1200, b+736, 102032, b+720, 3910128, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cq
	aW = Fn10113(m, f+3181, 0)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(aW)
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	Fn9166(m, b+1200, b+704, 101912, b+688, 3910848, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cv
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if aY == 0 {
		goto h
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cz
	Fn9166(m, b+1200, b+672, 104040, b+656, 3910920, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn10113(m, f+3182, e)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(a0)
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	Fn9166(m, b+1200, b+640, 98512, b+624, 3911496, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cE
	a2 = Fn10113(m, f+3183, e)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(a2)
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	Fn9166(m, b+1200, b+608, 106168, b+592, 3913656, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cJ
	a4 = Fn10113(m, f+3194, 0)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(a4)
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	Fn9166(m, b+1200, b+576, 101864, b+560, 3913872, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cO
	a6 = Fn10113(m, f+3195, 0)
	a = m.M
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(a6)
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	Fn9166(m, b+1200, b+544, 102552, b+528, 3914016, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cT
	a8 = Fn10113(m, f+3193, 0)
	a = m.M
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(a8)
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	Fn9166(m, b+1200, b+512, 102376, b+496, 3914232, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cY
	ba = Fn10113(m, f+3185, 0)
	a = m.M
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(ba)
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	Fn9166(m, b+1200, b+480, 102264, b+464, 3914520, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c3
	bc = Fn10113(m, f+3180, 0)
	a = m.M
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(bc)
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	Fn9166(m, b+1200, b+448, 104008, b+432, 3914808, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c8
	be = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if be == 0 {
		goto i
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	Fn9166(m, b+1200, b+416, 107128, b+400, 3914880, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	bg = Fn10113(m, i+3189, e)
	a = m.M
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bg)
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	Fn9166(m, b+1200, b+384, 102240, b+368, 3916248, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dh
	bi = Fn10113(m, i+3191, e)
	a = m.M
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bi)
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	Fn9166(m, b+1200, b+352, 102080, b+336, 3916896, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dm
	bk = Fn10113(m, i+3196, 0)
	a = m.M
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bk)
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	Fn9166(m, b+1200, b+320, 104024, b+304, 3917040, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dr
	bm = Fn10113(m, i+3176, e)
	a = m.M
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bm)
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	Fn9166(m, b+1200, b+288, 447848, b+272, 3917760, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	d = g + e
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(x)
	y = g + x
	af = int64(*(*uint8)(unsafe.Add(a, uint32(y)+576)))
	dJ = *(*float64)(unsafe.Add(a, uint32(y)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = dJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dv
	Fn9881(m, b+1232, b+256, b+240)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(z)
	A = g + z
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(A)+2096)))
	dK = *(*float64)(unsafe.Add(a, uint32(A)+2088))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ag
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dw
	Fn9881(m, b+1200, b+224, b+208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = dL
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(B)
	C = g + B
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2016)))
	dM = *(*float64)(unsafe.Add(a, uint32(C)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ai
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dx
	Fn9881(m, b+1200, b+192, b+176)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dN
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(D)
	E = g + D
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(E)+2000)))
	dO = *(*float64)(unsafe.Add(a, uint32(E)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ak
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dy
	Fn9881(m, b+1200, b+160, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dP
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(F)
	G = g + F
	am = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2064)))
	dQ = *(*float64)(unsafe.Add(a, uint32(G)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = am
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	Fn9881(m, b+1200, b+128, b+112)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = dR
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(H)
	I = g + H
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2112)))
	dS = *(*float64)(unsafe.Add(a, uint32(I)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ao
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	Fn9881(m, b+1200, b+96, b+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = dT
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if aq == 0 {
		goto c
	}
	if aq != 7 {
		goto o
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dU) == 0 {
		goto c
	}
o:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	Fn10157(m, b+1200, b+64, 97936, 3917832)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = q
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dD
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dV
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	Fn10157(m, b+1200, b+48, 104176, 3917904)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = r
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dG
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = dW
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bw)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	Fn10056(m, e)
	a = m.M
	bx = Fn10115(m, 447896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bx)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	as = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = as
	at = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = s
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	Fn8869(m, b+1200, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = dX
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 3632
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(u)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, b, aA, aB, g, c, aC, aD, aE, aF, aG, aH, aI, aJ, aK, s int32
	var l, aL, t, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, u, h int32
	var aX, v, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, w, i int32
	var ba, x, bb, bc, bd, be, y, n, bf, z, bg, bh, bi, bj, bk, bl int32
	var bm, A, bn, bo, B, bp, bq, br, bs, C, f, bt, D, bu, bv int32
	var d, E, bw, bx, by, bz, bA, F, bB, bC, bD, G, bE, bF, H, j int64
	var bG, bH, bI, bJ, bK, bL, bM, I, bN, bO, bP, bQ, bR, bS, J, bT int64
	var bU, bV, K, L, bW, bX, bY, bZ, b0, N, b1, b2, o, b3, b4, b5 int64
	var O, k, b6, b7, b8, b9, ca, cb, cc, P, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, Q, cn, co, cp, R, S, cq, cr, cs, ct, cu, T int64
	var cv, cw, U, V, p, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, W, cO, cP, cQ, X, q, Y, Z, cR, cS int64
	var cT, aa, cU, cV, cW, ab, ac, cX, ad, ae, cY, cZ, c0, c1, c2, af int64
	var ag, c3, r, c4, c5, c6, c7, c8, c9, ah, da, db, dc, ai, dd, aj int64
	var ak, al, am, de, df, dg, dh, an, di, dj, dk int64
	var dl, e, ao, ap, dm, dn, do, dp, aq, dq, dr, ar, as, ds, dt, du float64
	var dv, at, dw, dx, dy, au, av, dz, dA, dB, aw, dC, dD, dE, dF, dG float64
	var ax, dH, dI, dJ, dK, ay, dL, dM, dN, dO, dP, dQ, dR float64
	az = m.G0
	b = az - 3600
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+1552)) < 131073 {
		goto d
	}
	Fn8678(m, b+1552)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	dl = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = E
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bw
	Fn10157(m, b+1520, b+912, 106456, 4561080)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bA
	Fn9881(m, b+1168, b+896, b+880)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(l1)
	F = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(F+-1) {
		goto l
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = e
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	dr = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bW
	Fn10157(m, b+1456, b+688, 106520, 4561152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	Fn9881(m, b+1088, b+672, b+656)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(N+-1) {
		goto m
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	dy = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cq
	Fn10157(m, b+1408, b+464, 105616, 4564608)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	Fn9881(m, b+1024, b+448, b+432)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(T+-1) {
		goto n
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto i
	}
j:
	q = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dE
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn3501(m, b+1104, bd, b+256, b+240)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	y = 2
	Fn9120(m, b+1200, y)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	n = g + base.I32_trunc_sat_f64_u(ax)
	bf = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cT)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dG
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681533044337672192
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if z != 0 {
		goto o
	}
	bg = Fn10115(m, 599576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bg)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	Fn9394(m, b+1104, b+224, 2354064, b+208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
p:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = ax
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto b
	}
c:
	Fn10056(m, l1)
	a = m.M
b:
	dH = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dH
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	Fn10157(m, b+1104, b+192, 139696, 4564824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	bj = Fn10129(m, b+176, 98904, 14)
	a = m.M
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cY
	dI = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dI
	if bj == 0 {
		goto q
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	Fn10157(m, b+1440, b+160, 129200, 4564896)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	A = g + bm
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1616)))
	dJ = *(*float64)(unsafe.Add(a, uint32(A)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c3
	Fn9120(m, b+1488, 2)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	Fn9876(m, b+1472, b+128, b+112, b+96, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	dK = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	da = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	Fn10157(m, b+1424, b+64, 111736, 4565040)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	db = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dc
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	ay = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = base.I64_extend_i32_u(B) & 255
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	dL = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	Fn10157(m, b+1104, b+48, 111736, 4565112)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aj
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn3499(m, b+1200, bq, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	C = 7
	Fn9120(m, l0, C)
	a = m.M
	dN = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = g + base.I32_trunc_sat_f64_u(dN)
	bt = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693387085355155456
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dO
	de = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(de)
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dP
	df = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ay
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(B)
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = dQ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(dg)
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = dR
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = dM
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if D != 0 {
		goto s
	}
	bu = Fn10115(m, 599608)
	a = m.M
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bu)
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9394(m, b+1104, b+16, 2354136, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
t:
	m.G0 = b + 3600
	return
a:
	return
e:
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	G = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bD
	dm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bE
	dn = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bF
	do = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = do
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = Fn10113(m, aF+7499, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aG)
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = H
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bM
	Fn5448(m, b+1504, b+848, aH, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = I
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bP
	Fn6915(m, b+1360, aJ, b+752, b+736)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = e
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bR
	s = 2
	Fn9120(m, b+1456, s)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	l = g + base.I32_trunc_sat_f64_u(aq)
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681533044337672192
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = dq
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(bS)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if t != 0 {
		goto u
	}
	aM = Fn10115(m, 598144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aM)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	Fn9394(m, b+1104, b+720, 2352264, b+704)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
v:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aq
	K = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(K)
	if 2 < uint32(base.I32_wrap_i64(K)) {
		goto c
	}
	goto b
l:
	if F == 0 {
		goto f
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bC
	aE = Fn10003(m, b+864)
	a = m.M
	if aE == 0 {
		goto f
	}
	goto e
u:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(t)
	goto v
g:
	o = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = e
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b3
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ds
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b4
	dt = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	du = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b5
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = Fn10113(m, aR+7495, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aS)
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	Fn4998(m, b+1344, b+624, aT, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if P == 0 {
		goto k
	}
	if P != 7 {
		goto w
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto k
	}
w:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	Fn10157(m, b+1264, b+528, 111656, 4564464)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	Fn10157(m, b+1248, b+512, 3152, 4564536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ck
	u = 3
	Fn9120(m, b+1392, u)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	h = g + base.I32_trunc_sat_f64_u(at)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693396568642945024
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dw
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cl)
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dx
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cm)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if v != 0 {
		goto x
	}
	aY = Fn10115(m, 599496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aY)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cp
	Fn9394(m, b+1104, b+496, 2353920, b+480)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
y:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = at
	R = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(R)
	if 2 < uint32(base.I32_wrap_i64(R)) {
		goto c
	}
	goto b
m:
	if N == 0 {
		goto h
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b2
	aQ = Fn10003(m, b+640)
	a = m.M
	if aQ == 0 {
		goto h
	}
	goto g
k:
	Fn10017(m, 42, 96968)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(v)
	goto y
i:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	dz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dz
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	dA = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dA
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	Fn4004(m, b+1232, a4, b+400, b+384, b+368)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cz
	dB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dB
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cB
	Fn10157(m, b+1296, b+352, 3152, 4564680)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	Fn6915(m, b+1216, a7, b+336, b+320)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cH
	Fn10157(m, b+1328, b+304, 111656, 4564752)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cL
	w = 3
	Fn9120(m, b+1264, w)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	i = g + base.I32_trunc_sat_f64_u(aw)
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dC
	ba = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693396568642945024
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cM)
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dD
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cN)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if x != 0 {
		goto z
	}
	bb = Fn10115(m, 599536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bb)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	Fn9394(m, b+1104, b+288, 2353992, b+272)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
A:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aw
	X = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(X)
	if 2 < uint32(base.I32_wrap_i64(X)) {
		goto c
	}
	goto b
n:
	if T == 0 {
		goto j
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	a3 = Fn10003(m, b+416)
	a = m.M
	if a3 == 0 {
		goto j
	}
	goto i
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(x)
	goto A
o:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(z)
	goto p
q:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	Fn10157(m, b+1440, b+144, 111688, 4564968)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto t
}
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var be, b, bf, bg, f, bh, bi, bj, bk, bl, bm, g, i, o, p, bn int32
	var bo, q, r, s, bp, bq, t, u, v, br, bs, bt, bu, bv, w, x int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, h, j, y, z, bF, bG, A int32
	var B, C, bH, bI, D, E, F, bJ, bK, bL, bM, bN, G, H, bO, bP int32
	var bQ, bR, bS, bT, d, e, I, J, bU, bV, bW, K, bX, bY, bZ, b0 int32
	var b1, L, N, b2, b3, O, P, Q, b4, b5, R, S, T, b6, b7, b8 int32
	var b9, ca, U, V, cb, cc, cd int32
	var c, ce, cf, cg, ch, ci, cj, W, ck, cl, X, Y, cm, cn, co, cp int64
	var cq, cr, Z, cs, ct, cu, aa, ab, ac, ad, cv, cw, ae, af, cx, cy int64
	var cz, ag, cA, cB, ah, ai, cC, cD, cE, cF, cG, k, aj, ak, cH, cI int64
	var cJ, al, am, an, cK, cL, cM, cN, cO, cP, cQ, cR, ao, cS, cT, ap int64
	var aq, cU, cV, cW, cX, cY, cZ, ar, c0, c1, c2, as, at, c3, c4, au int64
	var av, c5, c6, c7, aw, c8, c9, ax, ay, da, db, dc, dd, de, l, az int64
	var aA, df, dg, dh, aB, aC, aD, di, dj, dk, dl, dm, dn, do, dp, aE int64
	var dq, dr, aF, aG, aH, ds, dt, aI, du, dv, dw, aJ, aK, aL, dx, dy int64
	var dz, dA, dB, dC, aM, aN, aO, dD, aP, aQ, dE, dF, dG, dH, aR, aS int64
	var dI, dJ, dK, aT, dL, dM, aU, aV, dN, dO, dP, dQ, dR, n, aW, aX int64
	var dS, dT, dU, aY, aZ, a0, dV, dW, a1 int64
	var a2, a3, dX, dY, a4, a5, dZ, d0, d1, a6, a7, d2, d3, a8, a9, d4 float64
	var d5, d6, ba, bb, d7, d8, d9, ea, bc, bd, eb, ec, ed float64
	be = m.G0
	b = be - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bf-(b+1520)) < 131073 {
		goto d
	}
	Fn8678(m, b+1520)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	f = Fn10114(m, l1, 1)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cf
	Fn10157(m, b+1504, b+1088, 104504, 4292232)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	Fn9881(m, b+1280, b+1072, b+1056)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(W+-1) {
		goto o
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto e
	}
f:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cN
	Fn10157(m, b+1472, b+736, 104592, 4292736)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cR
	Fn9881(m, b+1200, b+720, b+704)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(ao+-1) {
		goto p
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto g
	}
h:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dl
	Fn10157(m, b+1456, b+400, 104688, 4293240)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	Fn9881(m, b+1152, b+384, b+368)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aE+-1) {
		goto q
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto i
	}
b:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	m.G0 = b + 3568
	return
a:
	return
r:
	Fn10017(m, 42, 96824)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 97192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	Y = 4684309586075713536
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Y
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	Fn9900(m, b+1472, b+1024, b+1008)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cp
	Fn10157(m, b+1456, b+992, 214592, 4292304)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cr
	Fn10157(m, b+1440, b+976, 368, 4292376)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = g + f
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(o)
	p = g + o
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	dX = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dX
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	Fn10157(m, b+1248, b+960, 471712, 4292448)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ab
	ac = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cw
	Fn9901(m, b+1248, b+944, b+928, b+912)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ae = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(q)
	r = *(*int32)(unsafe.Add(a, uint32(g+q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(r)
	s = g + r
	af = int64(*(*uint8)(unsafe.Add(a, uint32(s)+80)))
	dY = *(*float64)(unsafe.Add(a, uint32(s)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	Fn9900(m, b+1424, b+896, b+880)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(ag+-1) {
		goto s
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto k
	}
	goto b
o:
	if W == 0 {
		goto f
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	bj = Fn10003(m, b+1040)
	a = m.M
	if bj == 0 {
		goto f
	}
	goto e
k:
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ah
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(t)
	u = *(*int32)(unsafe.Add(a, uint32(g+t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(u)
	v = g + u
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(v)+80)))
	dZ = *(*float64)(unsafe.Add(a, uint32(v)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cE
	Fn9905(m, b+1248, b+848, b+832)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	Fn10157(m, b+1248, b+816, 261248, 4292520)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aj
	if k == 0 {
		goto l
	}
	if k != 7 {
		goto t
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto l
	}
t:
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	bu = Fn10113(m, bt+3945, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(bu)
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cJ
	Fn9892(m, b+1248, b+800, b+784)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(w)
	x = g + w
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	d1 = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = al
	if al == 0 {
		goto u
	}
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = am
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = an
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	Fn9166(m, b+1248, b+768, 431200, b+752, 4292664, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
s:
	if ag == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	bq = Fn10003(m, b+864)
	a = m.M
	if bq == 0 {
		goto b
	}
	goto k
u:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ap
	aq = 4684309586075713536
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aq
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	Fn9900(m, b+1456, b+672, b+656)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cX
	Fn10157(m, b+1440, b+640, 214592, 4292808)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cZ
	Fn10157(m, b+1392, b+624, 368, 4292880)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	j = h + f
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(y)
	z = h + y
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	d2 = *(*float64)(unsafe.Add(a, uint32(z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = d2
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c2
	Fn10157(m, b+1248, b+608, 471728, 4292952)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	Fn9887(m, b+1248, b+592, b+576)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	au = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(h+A)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(B)
	C = h + B
	av = int64(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	d3 = *(*float64)(unsafe.Add(a, uint32(C)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c7
	Fn9900(m, b+1376, b+560, b+544)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(aw+-1) {
		goto v
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto m
	}
	goto b
p:
	if ao == 0 {
		goto h
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cT
	bB = Fn10003(m, b+688)
	a = m.M
	if bB == 0 {
		goto h
	}
	goto g
m:
	ax = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ax
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(D)
	E = *(*int32)(unsafe.Add(a, uint32(h+D)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(E)
	F = h + E
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(F)+80)))
	d4 = *(*float64)(unsafe.Add(a, uint32(F)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	da = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dc
	Fn9905(m, b+1248, b+512, b+496)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = de
	Fn10157(m, b+1248, b+480, 261248, 4293024)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = az
	if l == 0 {
		goto n
	}
	if l != 7 {
		goto w
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(d5) == 0 {
		goto n
	}
w:
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	bM = Fn10113(m, bL+3946, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bM)
	aA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	df = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dh
	Fn9892(m, b+1248, b+464, b+448)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(G)
	H = h + G
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	d6 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	if aB == 0 {
		goto x
	}
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
	di = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	Fn9166(m, b+1248, b+432, 431200, b+416, 4293168, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
v:
	if aw == 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c9
	bI = Fn10003(m, b+528)
	a = m.M
	if bI == 0 {
		goto b
	}
	goto m
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 97192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aF
	aG = 4683934102854828032
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aH
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + f
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(I)
	J = *(*int32)(unsafe.Add(a, uint32(d+I)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(J)
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dt
	Fn9900(m, b+1344, b+336, b+320)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+bV)))
	K = d + bW
	d7 = *(*float64)(unsafe.Add(a, uint32(K)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d7
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(K)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aI
	bX = *(*int32)(unsafe.Add(a, uint32(d+J)))
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	Fn3881(m, b+1360, bX, b+304, b+288)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = d8
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto y
	}
	Fn10056(m, f)
	a = m.M
y:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	aL = 4684309586075713536
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aL
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn9900(m, b+1440, b+272, b+256)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dA
	Fn10157(m, b+1392, b+240, 214592, 4293312)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dC
	Fn10157(m, b+1248, b+224, 368, 4293384)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(L)
	N = d + L
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	d9 = *(*float64)(unsafe.Add(a, uint32(N)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	Fn10157(m, b+1248, b+208, 471712, 4293456)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dH
	Fn9901(m, b+1248, b+192, b+176, b+160)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aR
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, uint32(d+O)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(P)
	Q = d + P
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+80)))
	ea = *(*float64)(unsafe.Add(a, uint32(Q)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	Fn9900(m, b+1296, b+144, b+128)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aT+-1) {
		goto z
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto c
	}
	goto b
q:
	if aE == 0 {
		goto b
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dr
	bT = Fn10003(m, b+352)
	a = m.M
	if bT == 0 {
		goto b
	}
	goto i
c:
	aU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aU
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(R)
	S = *(*int32)(unsafe.Add(a, uint32(d+R)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(S)
	T = d + S
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(T)+80)))
	eb = *(*float64)(unsafe.Add(a, uint32(T)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	Fn9905(m, b+1248, b+96, b+80)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	Fn10157(m, b+1248, b+64, 261248, 4293528)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aW
	if n == 0 {
		goto j
	}
	if n != 7 {
		goto A
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(ec) == 0 {
		goto j
	}
A:
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	b9 = Fn10113(m, b8+3947, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(b9)
	aX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dU
	Fn9892(m, b+1248, b+48, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(U)
	V = d + U
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	ed = *(*float64)(unsafe.Add(a, uint32(V)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aY
	if aY == 0 {
		goto r
	}
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a0
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9166(m, b+1248, b+16, 431200, b, 4293672, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
z:
	if aT == 0 {
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	b5 = Fn10003(m, b+112)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bo, b, bp, bq, S, c, i, br, j, D, bs, T, U, V, bt, bu int32
	var W, k, bv, l, E, bw, X, Y, Z, bx, aa, by, n, bz, ab, o int32
	var bA, p, F, bB, ac, ad, ae, bC, af, g, ag, bD, bE, bF, bG, bH int32
	var bI, bJ, ah, G, bK, bL, bM, bN, ai, q, bO, r, H, bP, aj, ak int32
	var al, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, am, s, b0, t, I int32
	var b1, an, ao, ap, b2, aq, e, b3, ar, b4, b5, as, b6, at, u, b7 int32
	var v, J, b8, au, av, aw, b9, ca, cb, ax, f, ay, cc, cd, ce int32
	var d, K, az, cf, cg, ch, ci, h, L, cj, ck, cl, cm, cn, w, co int64
	var cp, aA, cq, cr, cs, ct, cu, cv, cw, aB, aC, cx, aD, cy, cz, cA int64
	var x, cB, cC, cD, cE, cF, cG, cH, cI, aE, cJ, cK, aF, cL, cM, aG int64
	var cN, cO, aH, aI, cP, cQ, cR, cS, cT, cU, cV, cW, aJ, cX, cY, aK int64
	var cZ, c0, c1, c2, c3, aL, aM, y, c4, c5, c6, c7, c8, c9, N, da int64
	var db, dc, dd, de, aN, aO, df, dg, aP, aQ, aR, aS, aT, z, aU, aV int64
	var aW, aX, aY, dh, di, dj, dk, O, dl, dm, dn, do, dp, dq, dr, aZ int64
	var a0, ds, dt, du, dv, dw, dx, dy, dz, dA, a1, dB, dC, dD, dE, dF int64
	var a2, dG, a3, a4, dH, dI, dJ, dK, dL, dM, dN, dO, dP, P, Q, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, A, dZ, d0, a5, d1, d2, d3, B int64
	var d4, d5, d6, d7, d8, d9, a6 int64
	var a7, a8, ea, R, a9, ba, eb, ec, ed, ee, ef, bb, bc, bd, be, eg float64
	var bf, bg, bh, bi, eh, ei, ej, bj, bk, ek, bl, bm, el, em, en, eo float64
	var ep, eq, er, es, et, eu, bn, ev, ew, C, ex, ey, ez float64
	bo = m.G0
	b = bo - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+1104)) < 131073 {
		goto g
	}
	Fn8678(m, b+1104)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(K) == 0 {
		goto v
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = a7
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = K
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if K == 7 {
		goto w
	}
	i = S
x:
	if i == 0 {
		j = S
		goto y
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = br
y:
	if j == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(D)>>16) != j {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	T = c + bs
	U = D & 65535
	V = U << 3
	*(*int64)(unsafe.Add(a, uint32(T+V+D&65528)+8)) = 0
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))) = uint8(bt)
z:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if L == h {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if L != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto b
	}
A:
	W = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto B
	}
	k = W
C:
	if k == 0 {
		l = W
		goto D
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bv
D:
	if l == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(E)>>16) != l {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	X = c + bw
	Y = E & 65535
	Z = Y << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	aa = X + Z + E&65528 + 8
	w = ck
E:
	R = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = w
	if 1 < uint64(w+-1) {
		goto F
	}
	a9 = float64(0)
	if base.F64_gt(R, a9)|base.F64_lt(R, a9) == 1 {
		goto j
	}
k:
	aR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if aR == 0 {
		goto G
	}
	if aR != 7 {
		goto l
	}
	ek = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(ek) != 0 {
		goto l
	}
G:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
H:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = O
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dl
	if 1 < uint64(O+-1) {
		goto I
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto e
	}
m:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dx
	aq = 4
	Fn9120(m, b+992, aq)
	a = m.M
	en = *(*float64)(unsafe.Add(a, uint32(b)+992))
	e = c + base.I32_trunc_sat_f64_u(en)
	b3 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = eo
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(dy)
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ep
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(dz)
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(dA)
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = eq
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if ar != 0 {
		goto J
	}
	b4 = Fn10115(m, 441048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(b4)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dD
	Fn9394(m, b+3184, b+176, 2260392, b+160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
K:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dF
b:
	as = c + l1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	er = *(*float64)(unsafe.Add(a, uint32(as)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dG
	Fn10157(m, b+3184, b+144, 440272, 3774336)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	at = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dH == 7 {
		goto L
	}
	u = at
M:
	if u == 0 {
		v = at
		goto N
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b7
N:
	if v == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[18])))
	if int32(uint32(J)>>16) != v {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	au = c + b8
	av = J & 65535
	aw = av << 3
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dI
	et = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = et
O:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eu = *(*float64)(unsafe.Add(a, uint32(l3)))
	bn = float64(0)
	P = 0
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if Q == P {
		A = P
		C = bn
		goto o
	}
	if Q != 7 {
		goto P
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(ev) == 0 {
		A = P
		C = bn
		goto o
	}
P:
	if base.I32_wrap_i64(Q) != 9 {
		goto Q
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	Fn8799(m, b+3184, b+96)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dT
R:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	ew = *(*float64)(unsafe.Add(a, uint32(b)+976))
	A = dY
	C = ew
o:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = C
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	ax = 4
	Fn9120(m, b+944, ax)
	a = m.M
	ey = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = c + base.I32_trunc_sat_f64_u(ey)
	ez = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ez
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(d0)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dZ)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eu
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = C
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ex
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if ay != 0 {
		goto S
	}
	cc = Fn10115(m, 441096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(cc)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	Fn9394(m, b+3184, b+80, 2260464, b+64)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
T:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = B
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = d9
	Fn9876(m, b+3184, b+48, b+32, b+16, b)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		a6 = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
		*(*int64)(unsafe.Add(a, uint32(l0))) = a6
		m.G0 = b + 3200
		return
	}
a:
	return
d:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	Fn10157(m, b+3184, b+464, 368, 3773904)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l6))) = aQ
	goto b
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i = base.I32_trunc_sat_f64_u(a7)
	goto x
h:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	Fn9166(m, b+3184, b+784, 440768, b+768, 3773472, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto z
B:
	k = base.I32_trunc_sat_f64_u(ea)
	goto C
i:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cm
	Fn9162(m, b+3184, b+752, 440872, 3773544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	aa = b + 3184
	w = cn
	goto E
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	ba = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ba
	n = c + l1
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	eb = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cq
	Fn10157(m, b+1040, b+720, 438616, 3773616)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cs
	ab = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ct == 7 {
		goto U
	}
	o = ab
V:
	if o == 0 {
		p = ab
		goto W
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bA
W:
	if p == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[20])))
	if int32(uint32(F)>>16) != p {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + bB
	ad = F & 65535
	ae = ad << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cu
	ed = *(*float64)(unsafe.Add(a, uint32(ac+ae+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ed
X:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aB
	ee = *(*float64)(unsafe.Add(a, uint32(l5)))
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	af = 2
	Fn9120(m, b+976, af)
	a = m.M
	ef = *(*float64)(unsafe.Add(a, uint32(b)+976))
	g = c + base.I32_trunc_sat_f64_u(ef)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cx)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ee
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a8
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if ag != 0 {
		goto Y
	}
	bD = Fn10115(m, 441016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bD)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	cy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cA
	Fn9394(m, b+3184, b+688, 2260320, b+672)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
Z:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cG
	Fn9876(m, b+1072, b+656, b+640, b+624, b+608)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cI
	Fn10157(m, b+1088, b+592, 368, 3773760)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aE+-1) {
		goto aa
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto q
	}
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aJ+-1) {
		goto ab
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l7)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto r
	}
	goto b
F:
	if w == 0 {
		goto k
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cp
	by = Fn10003(m, b+736)
	a = m.M
	if by == 0 {
		goto k
	}
	goto j
U:
	o = base.I32_trunc_sat_f64_u(ec)
	goto V
p:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cw
	Fn9162(m, b+3184, b+704, 440872, 3773688)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ag)
	goto Z
q:
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aF+-1) {
		goto ac
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l7)))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto f
	}
	goto d
aa:
	if aE == 0 {
		goto c
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	bH = Fn10003(m, b+576)
	a = m.M
	if bH == 0 {
		goto c
	}
	goto q
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if aG == 0 {
		goto c
	}
	if aG != 7 {
		goto ad
	}
	eg = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto c
	}
ad:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	Fn10157(m, b+1056, b+544, 222240, 3773832)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bf = *(*float64)(unsafe.Add(a, uint32(l5)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if aI != 1 {
		goto ae
	}
	if aH != 1 {
		goto c
	}
	if base.F64_eq(bg, bf) != 0 {
		goto d
	}
	goto c
ac:
	if aF == 0 {
		goto f
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	bI = Fn10003(m, b+560)
	a = m.M
	if bI != 0 {
		goto d
	}
	goto f
ae:
	ah = base.I32_wrap_i64(aH)
	G = base.I32_wrap_i64(aI)
	if G&-129 != 67 {
		goto af
	}
	if ah&-129 == 67 {
		goto ag
	}
af:
	if G != ah {
		goto c
	}
	if G != 4 {
		goto ah
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cS
	bK = Fn10146(m, b+528, b+512)
	a = m.M
	if bK == 0 {
		goto d
	}
	goto c
ah:
	if base.I32_trunc_sat_f64_u(bg) == base.I32_trunc_sat_f64_u(bf) {
		goto d
	}
	goto c
ag:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cW
	bL = Fn10130(m, b+496, b+480)
	a = m.M
	if bL == 0 {
		goto c
	}
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ba
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	eh = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	Fn10157(m, b+1024, b+432, 438616, 3773976)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ai = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto ai
	}
	q = ai
aj:
	if q == 0 {
		r = ai
		goto ak
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bO
ak:
	if r == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[22])))
	if int32(uint32(H)>>16) != r {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aj = c + bP
	ak = H & 65535
	al = ak << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c1
	ej = *(*float64)(unsafe.Add(a, uint32(aj+al+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ej
al:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aM
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	c6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	Fn9876(m, b+960, b+400, b+384, b+368, b+352)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	Fn10157(m, b+3184, b+336, 368, 3774120)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	da = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
	if 1 < uint64(N+-1) {
		goto am
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto t
	}
	goto b
ab:
	if aJ == 0 {
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	bM = Fn10003(m, b+448)
	a = m.M
	if bM == 0 {
		goto b
	}
	goto r
ai:
	q = base.I32_trunc_sat_f64_u(ei)
	goto aj
s:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	Fn9162(m, b+3184, b+416, 440872, 3774048)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto al
t:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = de
	Fn10157(m, b+3184, b+304, 368, 3774192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aO
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l6))) = aO
	goto b
am:
	if N == 0 {
		goto b
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dc
	bT = Fn10003(m, b+320)
	a = m.M
	if bT == 0 {
		goto b
	}
	goto t
l:
	aT = 4691318835263832064
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	aU = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	Fn9329(m, b+3184, b+288, b+272)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	aY = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aY
	dh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dh
	Fn9898(m, b+3184, b+256, b+240, b+224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dk
	goto H
e:
	am = 0
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if do == 7 {
		goto an
	}
	s = am
ao:
	if s == 0 {
		t = am
		goto ap
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b0
ap:
	if t == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[23])))
	if int32(uint32(I)>>16) != t {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	an = c + b1
	ao = I & 65535
	ap = ao << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dp
	em = *(*float64)(unsafe.Add(a, uint32(an+ap+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = em
aq:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aZ
	goto m
I:
	if O == 0 {
		goto e
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dn
	bZ = Fn10003(m, b+208)
	a = m.M
	if bZ != 0 {
		goto m
	}
	goto e
an:
	s = base.I32_trunc_sat_f64_u(el)
	goto ao
u:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dr
	Fn9162(m, b+3184, b+192, 440784, 3774264)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto aq
J:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ar)
	goto K
L:
	u = base.I32_trunc_sat_f64_u(es)
	goto M
n:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dK
	Fn9162(m, b+3184, b+128, 440760, 3774408)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto O
Q:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	Fn10157(m, b+3184, b+112, 46288, 3774480)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dX
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ay)
	goto T
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aT, a, aU, aV, i, aW, A, aX, aY, aZ, a0, B, a1, e, d, C int32
	var D, a2, a3, a4, a5, a6, a7, a8, a9, E, F, ba, bb, bc, G, bd int32
	var be, bf, bg, H, I, bh, bi, bj, J, bk, bl, bm, bn, bo, K, f int32
	var L, bp, bq, j, br, N, O, bs, bt, bu, bv, bw, P, k, bx, by int32
	var bz, bA, Q, R, bB, bC, S, T, bD, bE, U, V, bF, bG int32
	var c, W, bH, bI, bJ, bK, bL, l, X, h, Y, Z, bM, bN, bO, bP int64
	var aa, ab, bQ, bR, bS, bT, bU, bV, ac, ad, bW, bX, ae, bY, bZ, af int64
	var b0, ag, ah, ai, aj, ak, b1, b2, b3, b4, b5, al, b6, b7, b8, am int64
	var b9, ca, cb, an, cc, cd, ao, ap, ce, n, o, cf, cg, aq, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, ar, as, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, at, au, cA, p, q, cB, cC, av, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aw, cW int64
	var ax, ay, cX, cY, cZ, c0, c1, c2, c3, az, c4, c5, c6, c7, c8, c9 int64
	var da, aA, db, aB, aC, r, s, dc, dd, de, df, aD, dg, dh, di, dj int64
	var dk, dl, dm, aE, dn, do, dp, dq, dr, aF, ds, dt, du, aG, dv, dw int64
	var aH, aI, dx, t, u, dy, dz, dA, dB, aJ, aK, dC, v, w, dD, dE int64
	var dF, dG, aL, dH, x, y, dI, dJ, dK, dL int64
	var dM, dN, g, dO, dP, dQ, aM, aN, dR, dS, dT, dU, dV, dW, dX, dY float64
	var dZ, z, aO, d0, aP, aQ, d1, d2, aR, aS, d3, d4, d5 float64
	aT = m.G0
	a = aT - 3648
	m.G0 = a
	if 33030144 <= uint32(a+1584) {
		goto h
	}
	aU = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aU-(a+1584)) < 131073 {
		goto h
	}
	Fn8678(m, a+1584)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = W
	bH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	i = base.I32_wrap_i64(W)
	if uint32(i+-80) < 12 {
		h = c
		goto b
	}
	if i == 72 {
		h = 0
		goto b
	}
	if i == 195 {
		h = 0
		goto b
	}
	bI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bJ
	Fn9115(m, a+1552, a+1152)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bL
	Fn10116(m, a+1136)
	b = m.M
	dM = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	A = base.I32_trunc_sat_f64_u(dM)
	l = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	X = l & 4294967295
	if X != 0 {
		goto i
	}
	if A != 0 {
		goto i
	}
	h = l
b:
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = Y
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = Z
	bM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Y
	Fn9878(m, a+1520, a+1088, a+1072)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bP
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aa
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ab
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bR
	Fn9878(m, a+3632, a+1056, a+1040)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bT
	B = 0
	ae = h
n:
	if ae != 0 {
		goto o
	}
	if B == 0 {
		goto p
	}
o:
	Fn10117(m)
	b = m.M
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bZ
	Fn9116(m, a+3632, a+1024)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
p:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	D = e + C
	af = int64(*(*uint8)(unsafe.Add(b, uint32(D)+144)))
	dN = *(*float64)(unsafe.Add(b, uint32(D)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = af
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b0
	Fn10157(m, a+1440, a+1008, 128816, 4306776)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ag
	Fn10157(m, a+1408, a+992, 216848, 4306848)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = g
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 37
	dO = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = dO
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ai
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ak
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b3
	Fn9870(m, a+1488, a+976, a+960, a+944)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b5
	a5 = Fn10129(m, a+928, 6328, 7)
	b = m.M
	if a5 == 0 {
		goto q
	}
	dP = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = dP
	al = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = al
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b6
	Fn10157(m, a+1456, a+912, 471824, 4306920)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b8
	a7 = Fn10129(m, a+896, 471840, 12)
	b = m.M
	if a7 != 0 {
		goto j
	}
q:
	dQ = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = dQ
	am = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = am
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cb
	Fn9886(m, a+1232, a+880, a+864)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if 1 < uint64(an+-1) {
		goto r
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto k
	}
l:
	at = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = at
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(H)
	I = e + H
	au = int64(*(*uint8)(unsafe.Add(b, uint32(I)+144)))
	dT = *(*float64)(unsafe.Add(b, uint32(I)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = au
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cA
	Fn10157(m, a+3632, a+640, 128816, 4307280)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = p
	Fn10157(m, a+1376, a+624, 185856, 4307352)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, uint32(d)))
	J = e + bj
	dU = *(*float64)(unsafe.Add(b, uint32(J)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = dU
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cC
	av = int64(*(*uint8)(unsafe.Add(b, uint32(J)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = av
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cD
	Fn10157(m, a+1328, a+608, 128816, 4307424)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cF
	Fn10157(m, a+1312, a+592, 183536, 4307496)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cL
	Fn9870(m, a+1296, a+576, a+560, a+544)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cT
	Fn9876(m, a+3632, a+528, a+512, a+496, a+480)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cV
j:
	dV = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = dV
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aw
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cW
	Fn10157(m, a+3632, a+464, 225600, 4307568)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ax
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c0
	K = 3
	Fn9120(m, a+1392, K)
	b = m.M
	dW = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	f = e + base.I32_trunc_sat_f64_u(dW)
	dX = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = dX
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(c1)
	dY = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = dY
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(c2)
	dZ = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = dZ
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(c3)
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(K)
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[24])))
	if L != 0 {
		goto s
	}
	bp = Fn10115(m, 475960)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(bp)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = az
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c6
	Fn9394(m, a+3632, a+448, 2291928, a+432)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
t:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c8
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	z = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto u
	}
	aO = float64(0)
	if base.F64_gt(z, aO)|base.F64_lt(z, aO) != 1 {
		goto c
	}
d:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dj
	bw = Fn10129(m, a+304, 2752, 9)
	b = m.M
	if bw == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	dk = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dk
	d1 = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = d1
	P = 0
	k = Fn10106(m, P, 2)
	b = m.M
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dm
	Fn10109(m, k, P, a+288)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+k))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(k)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aE
	bx = *(*int32)(unsafe.Add(b, uint32(d)))
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aE
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dr
	Fn6208(m, l0, bx, a+272, a+256, a+240)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	m.G0 = a + 3648
	return
a:
	return
i:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bV
	Fn9207(m, a+3632, a+1120)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ac
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bX
	Fn9207(m, a+1504, a+1104)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	B = base.B2i32(X == 0) | base.B2i32(A != 0)
	ae = l
	goto n
k:
	ao = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ao
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(E)
	F = e + E
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(F)+144)))
	dR = *(*float64)(unsafe.Add(b, uint32(F)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ap
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ce
	Fn10157(m, a+3632, a+832, 128816, 4306992)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	Fn10157(m, a+1376, a+816, 185856, 4307064)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, uint32(d)))
	G = e + bc
	dS = *(*float64)(unsafe.Add(b, uint32(G)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = dS
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cg
	aq = int64(*(*uint8)(unsafe.Add(b, uint32(G)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aq
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ch
	Fn10157(m, a+1328, a+800, 128816, 4307136)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cj
	Fn10157(m, a+1312, a+784, 188632, 4307208)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cp
	Fn9870(m, a+1296, a+768, a+752, a+736)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ar
	as = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = as
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ar
	Fn9933(m, a+3632, a+720, a+704, a+688, a+672, a+656)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cz
	goto j
r:
	if an == 0 {
		goto l
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cd
	a9 = Fn10003(m, a+848)
	b = m.M
	if a9 == 0 {
		goto l
	}
	goto k
s:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(L)
	goto t
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 37
	U = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(U)
	V = e + U
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(V)+160)))
	d5 = *(*float64)(unsafe.Add(b, uint32(V)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = d5
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aL
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dH
	Fn10157(m, a+3632, a+48, 476064, 4308576)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a))) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dL
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 37
	N = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(N)
	O = e + N
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(O)+144)))
	d0 = *(*float64)(unsafe.Add(b, uint32(O)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aA
	db = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = db
	Fn10157(m, a+1424, a+400, 128816, 4307640)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aB
	Fn10157(m, a+3632, a+384, 104176, 4307712)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = df
	Fn9870(m, a+1184, a+368, a+352, a+336)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(aD+-1) {
		goto w
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto d
	}
	goto f
u:
	if j&255 == 0 {
		goto c
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = da
	br = Fn10003(m, a+416)
	b = m.M
	if br != 0 {
		goto d
	}
	goto c
w:
	if aD == 0 {
		goto f
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dh
	bv = Fn10003(m, a+320)
	b = m.M
	if bv == 0 {
		goto f
	}
	goto d
v:
	aF = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	d2 = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aF
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = du
	Fn9886(m, a+1168, a+224, a+208)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if 1 < uint64(aG+-1) {
		goto x
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto g
	}
m:
	aJ = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aJ
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aJ
	S = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(S)
	T = e + S
	aK = int64(*(*uint8)(unsafe.Add(b, uint32(T)+160)))
	d4 = *(*float64)(unsafe.Add(b, uint32(T)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aK
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dC
	Fn10157(m, a+3632, a+112, 431160, 4308504)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dG
	Fn9870(m, l0, a+96, a+80, a+64)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
g:
	aH = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aH
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aH
	Q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(Q)
	R = e + Q
	aI = int64(*(*uint8)(unsafe.Add(b, uint32(R)+160)))
	d3 = *(*float64)(unsafe.Add(b, uint32(R)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aI
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dx
	Fn10157(m, a+3632, a+176, 476040, 4308432)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dB
	Fn9870(m, l0, a+160, a+144, a+128)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
x:
	if aG == 0 {
		goto m
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dw
	bA = Fn10003(m, a+192)
	b = m.M
	if bA == 0 {
		goto m
	}
	goto g
	goto g
}
func Fn6691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, e, v, n, d, w, az, aA, x, aB int32
	var o, aC, aD, aE, y, aF, aG, aH, k, f, aI, z, A, p, aJ, aK int32
	var aL, B, aM, aN, aO, aP, aQ, C, q, aR, aS, aT, D, aU, aV, aW int32
	var E, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var c, a7, a8, F, G, a9, ba, bb, bc, g, bd, be, bf, bg, h, H int64
	var I, bh, bi, bj, bk, bl, J, K, L, bm, N, bn, bo, r, O, P int64
	var bp, bq, Q, R, s, S, l, i, t, T, br, bs, U, V, W, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, X, Y, bF, Z, bG int64
	var bH, bI, u, aa, ab, j, ac, ad, bJ, bK, bL, bM, ae, af, bN, bO int64
	var bP, bQ, ag, ah, bR, ai, bS, bT, bU, bV, bW, aj, bX, bY, bZ, b0 int64
	var ak, al, am, an, b1, b2, b3, b4, b5, b6, ao, ap, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, aq, ar, cl, as, cm, cn, co float64
	at = m.G0
	b = at - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+864)) < 131073 {
		goto m
	}
	Fn8678(m, b+864)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
m:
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	Fn10157(m, b+848, b+512, 143416, 6021888)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = F
	cj = *(*float64)(unsafe.Add(a, uint32(b)+848))
	G = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if G == 72 {
		goto u
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	Fn9115(m, b+832, b+496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	Fn10116(m, b+480)
	a = m.M
u:
	ay = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	v = base.I32_trunc_sat_f64_u(cj)
	n = e + v
	d = ay
b:
	if G != 72 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w <= d {
		goto c
	}
	if uint32(w) <= uint32(d) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(az) <= uint32(d) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aA+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bm
	if base.I32_wrap_i64(L) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(v)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	Fn9424(m, b+800, b+416, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	k = d + 1
f:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	as = *(*float64)(unsafe.Add(a, uint32(b)+816))
	f = base.I32_wrap_i64(O)
	if uint32(f+-80) < 12 {
		t = r
		goto n
	}
	P = 0
	if f == 72 {
		l = P
		goto o
	}
	if f == 195 {
		l = P
		goto o
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	Fn9115(m, b+656, b+400)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	Fn10116(m, b+384)
	a = m.M
	cm = *(*float64)(unsafe.Add(a, uint32(b)+800))
	z = base.I32_trunc_sat_f64_u(cm)
	s = *(*int64)(unsafe.Add(a, uint32(b)+808))
	S = s & 4294967295
	if S != 0 {
		goto p
	}
	if z != 0 {
		goto p
	}
	l = s
o:
	if f != 72 {
		t = l
		goto n
	}
	A = base.I32_trunc_sat_f64_u(as)
	p = e + A
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aK == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aL)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
h:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	bF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	if base.I32_wrap_i64(Y) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(A)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn9424(m, b+736, b+368, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
z:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	u = l
q:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	if f != 72 {
		goto A
	}
	C = base.I32_trunc_sat_f64_u(as)
	q = e + C
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aR) < 2 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aS) <= 1 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aT)+8))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	bR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
	if base.I32_wrap_i64(ah) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(C)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	Fn9424(m, b+720, b+192, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
C:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
r:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bW
	E = 0
	aj = u
D:
	if aj != 0 {
		goto E
	}
	if E == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	Fn9116(m, b+656, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
F:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	Fn10157(m, b+656, b+160, 183536, 6021960)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	Fn10157(m, b+656, b+144, 593888, 6022032)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn9900(m, b+704, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	Fn10157(m, b+656, b+96, 244576, 6022104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn10157(m, b+688, b+80, 128040, 6022176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if b7 != 1 {
		goto s
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if b8 != 1 {
		goto s
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	co = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_lt(cn, co) == 0 {
		d = k
		goto b
	}
t:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	Fn10157(m, b+672, b+32, 143416, 6022248)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9905(m, b+656, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		d = k
		goto b
	}
a:
	return
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	goto e
c:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bj != 0 {
		goto G
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		goto H
	}
G:
	Fn10117(m)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	Fn9116(m, b+656, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
H:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2912
	return
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	Fn9207(m, b+656, b+464)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bg
	ck = *(*float64)(unsafe.Add(a, uint32(b)+832))
	o = e + base.I32_trunc_sat_f64_u(ck)
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aC) < 3 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aD) <= 2 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aE)+16))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
l:
	I = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(I+-1) {
		goto J
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		k = d
		goto f
	}
	goto c
w:
	if g&4398046511104 != 0 {
		x = b + 656
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
k:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	goto l
I:
	if h&4398046511104 != 0 {
		y = b + 624
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
J:
	if I == 0 {
		k = d
		goto f
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	aF = Fn10003(m, b+448)
	a = m.M
	if aF == 0 {
		k = d
		goto f
	}
	goto c
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = X
	goto h
p:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	Fn9207(m, b+768, b+352)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn9207(m, b+656, b+336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bE
	E = base.B2i32(S == 0) | base.B2i32(z != 0)
	aj = s
	goto D
n:
	if f&-129 != 67 {
		goto K
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn9060(m, b+752, b+288, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	u = t
	goto q
y:
	if i&4398046511104 != 0 {
		B = b + 656
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
K:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	Fn9878(m, b+656, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	u = t
	goto q
i:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	goto j
A:
	if f&-129 != 67 {
		goto L
	}
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn9060(m, b+656, b+224, b+208)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	goto r
B:
	if j&4398046511104 != 0 {
		D = b + 656
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
L:
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	Fn9878(m, b+656, b+256, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	goto r
s:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	a3 = Fn10149(m, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != -1 {
		d = k
		goto b
	}
	goto t
	goto t
}
func Fn7149(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a0, a, a1, a2, c, d, a3, a4, a5, a6, e, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var f, b9 float64
	var g, ca, h, i, cb, cc, cd, ce, j, k, l, cf, cg, ch, n, o int64
	var p, ci, cj, ck, q, r, s, cl, cm, cn, t, u, v, co, cp, cq int64
	var w, x, y, cr, cs, ct, z, A, B, cu, cv, cw, C, D, E, cx int64
	var cy, cz, F, G, H, cA, cB, cC, I, J, K, cD, cE, cF, L, N int64
	var O, cG, cH, cI, P, Q, R, cJ, cK, cL, S, T, U, cM, cN, cO int64
	var V, W, X, cP, cQ, cR, Y, Z, aa, cS, cT, cU, ab, ac, ad, cV int64
	var cW, cX, ae, af, ag, cY, cZ, c0, ah, ai, aj, c1, c2, c3, ak, al int64
	var am, c4, c5, c6, an, ao, ap, c7, c8, c9, aq, ar, as, da, db, dc int64
	var at, au, av, dd, de, df, aw, ax, ay, dg, dh, di, az, aA, aB, dj int64
	var dk, dl, aC, aD, aE, dm, dn, do, aF, aG, aH, dp, dq, dr, aI, aJ int64
	var aK, ds, dt, du, aL, aM, aN, dv, dw, dx, aO, aP, aQ, dy, dz, dA int64
	var aR, aS, aT, dB, dC, dD, aU, aV, aW, dE, dF, dG, aX, aY, aZ, dH int64
	var dI, dJ, dK int64
	a0 = m.G0
	a = a0 - 4656
	m.G0 = a
	if 33030144 <= uint32(a+2608) {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a1-(a+2608)) < 131073 {
		goto b
	}
	Fn8678(m, a+2608)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[9]))
	d = Fn10114(m, l1, 1)
	b = m.M
	a3 = Fn10113(m, c+1487, d)
	b = m.M
	f = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ca
	Fn10157(m, a+2576, a+1536, 376, 2997168)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(b, _consts[0]))
	e = d + a6
	a7 = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(a7)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, d)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = h
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ce
	Fn9136(m, a+2544, a+1520, a+1504, a+1488, a5)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn10113(m, c+1488, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(a9)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = j
	k = 4683295561476997120
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = l
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ch
	Fn9216(m, a+2544, a+1472, a+1456, a+1440)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn10113(m, c+1489, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(bb)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = n
	o = 4683295561476997120
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = p
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ck
	Fn9431(m, a+2544, a+1424, a+1408, a+1392)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn10113(m, c+1490, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(bd)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = q
	r = 4683475331628138496
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = s
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cn
	Fn9430(m, a+2544, a+1376, a+1360, a+1344)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn10113(m, c+1491, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(bf)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = t
	u = 4688268240252567552
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = v
	co = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cq
	Fn9216(m, a+2544, a+1328, a+1312, a+1296)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn10113(m, c+1492, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(bh)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = w
	x = 4688268240252567552
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = y
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ct
	Fn9431(m, a+2544, a+1280, a+1264, a+1248)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn10113(m, c+1493, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(bj)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = z
	A = 4688268790008381440
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = B
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cw
	Fn9216(m, a+2544, a+1232, a+1216, a+1200)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn10113(m, c+1494, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(bl)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = C
	D = 4688268790008381440
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = E
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cz
	Fn9431(m, a+2544, a+1184, a+1168, a+1152)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn10113(m, c+1495, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(bn)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = F
	G = 4688269064886288384
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = H
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cC
	Fn9216(m, a+2544, a+1136, a+1120, a+1104)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn10113(m, c+1496, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(bp)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = I
	J = 4688269064886288384
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cF
	Fn9431(m, a+2544, a+1088, a+1072, a+1056)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn10113(m, c+1497, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(br)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = L
	N = 4688269477203148800
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = O
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cI
	Fn9216(m, a+2544, a+1040, a+1024, a+1008)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn10113(m, c+1498, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(bt)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = P
	Q = 4688269477203148800
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = R
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cL
	Fn9431(m, a+2544, a+992, a+976, a+960)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn10113(m, c+1499, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(bv)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = S
	T = 4688269889520009216
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = U
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cO
	Fn9216(m, a+2544, a+944, a+928, a+912)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn10113(m, c+1500, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(bx)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = V
	W = 4688269889520009216
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = X
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cR
	Fn9431(m, a+2544, a+896, a+880, a+864)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn10113(m, c+1501, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(bz)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	Z = 4688270301836869632
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aa
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cU
	Fn9216(m, a+2544, a+848, a+832, a+816)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn10113(m, c+1502, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(bB)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ab
	ac = 4688270301836869632
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ad
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cX
	Fn9431(m, a+2544, a+800, a+784, a+768)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn10113(m, c+1503, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(bD)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ae
	af = 4688270714153730048
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ag
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c0
	Fn9216(m, a+2544, a+752, a+736, a+720)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn10113(m, c+1504, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(bF)
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ah
	ai = 4688270714153730048
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aj
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c3
	Fn9431(m, a+2544, a+704, a+688, a+672)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn10113(m, c+1505, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(bH)
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ak
	al = 4688271401348497408
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = am
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c6
	Fn9216(m, a+2544, a+656, a+640, a+624)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn10113(m, c+1506, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(bJ)
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = an
	ao = 4688271401348497408
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ap
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c9
	Fn9431(m, a+2544, a+608, a+592, a+576)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn10113(m, c+1507, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(bL)
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aq
	ar = 4688271676226404352
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = as
	da = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dc
	Fn9216(m, a+2544, a+560, a+544, a+528)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn10113(m, c+1508, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(bN)
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = at
	au = 4688271676226404352
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = av
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = df
	Fn9431(m, a+2544, a+512, a+496, a+480)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn10113(m, c+1509, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(bP)
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aw
	ax = 4688272088543264768
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ay
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = di
	Fn9216(m, a+2544, a+464, a+448, a+432)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn10113(m, c+1510, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(bR)
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = az
	aA = 4688272088543264768
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aB
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dl
	Fn9431(m, a+2544, a+416, a+400, a+384)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn10113(m, c+1511, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bT)
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aC
	aD = 4688272363421171712
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aE
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = do
	Fn9216(m, a+2544, a+368, a+352, a+336)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn10113(m, c+1512, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(bV)
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aF
	aG = 4688272363421171712
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aH
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dr
	Fn9431(m, a+2544, a+320, a+304, a+288)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn10113(m, c+1513, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(bX)
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aI
	aJ = 4688272775738032128
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = du
	Fn9216(m, a+2544, a+272, a+256, a+240)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn10113(m, c+1514, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(bZ)
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aL
	aM = 4688272775738032128
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aN
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dx
	Fn9431(m, a+2544, a+224, a+208, a+192)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn10113(m, c+1515, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(b1)
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aO
	aP = 4688273325493846016
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aP
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aQ
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dA
	Fn9216(m, a+2544, a+176, a+160, a+144)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn10113(m, c+1516, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(b3)
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aR
	aS = 4688273325493846016
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aT
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dD
	Fn9431(m, a+2544, a+128, a+112, a+96)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn10113(m, c+1517, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(b5)
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aU
	aV = 4688273737810706432
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aW
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dG
	Fn9430(m, a+2544, a+80, a+64, a+48)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn10113(m, c+1518, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(b7)
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aX
	aY = 4686691403139383296
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aZ
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a))) = dJ
	Fn9430(m, a+2544, a+32, a+16, a)
	b = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		dK = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dK
		b9 = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = b9
		m.G0 = a + 4656
		return
	}
a:
	return
}
func Fn7349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bv, b, bw, bx, W, c, e, by, f, B, bz, X, Y, Z, bA, bB int32
	var aa, g, bC, h, C, bD, ab, ac, ad, bE, bF, ae, bG, bH, af, i int32
	var bI, j, D, bJ, ag, ah, ai, bK, bL, bM, aj, k, bN, l, E, bO int32
	var ak, al, am, bP, bQ, an, n, bR, o, F, bS, ao, ap, aq, bT, bU int32
	var G, p, bV, bW, bX, bY, bZ, b0, b1, b2, ar, q, b3, r, H, b4 int32
	var as, at, au, b5, b6, b7, b8, av, s, b9, t, I, ca, aw, ax, ay int32
	var cb, cc, cd, az, u, ce, v, J, cf, aA, aB, aC, cg, aD, w, ch int32
	var x, K, ci, aE, aF, aG, cj, ck, cl, cm, cn, co, cp, cq, aH, y int32
	var cr, z, L, cs, aI, aJ, aK, ct, cu, cv, cw int32
	var d, cx, cy, cz, cA, cB, cC, N, O, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, P, Q, cL, cM, aL, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aM int64
	var aN, cW, cX, cY, cZ, aO, aP, c0, c1, aQ, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, R, S, aR, aS, da, db, dc, dd, de, df, aT, aU, T, dg int64
	var aV, dh, di, aW, aX, dj, dk, aY, aZ, dl, dm, a0, a1, dn, do, a2 int64
	var a3, dp, dq, a4, a5, dr, ds, a6, a7, dt, du, dv, dw, dx, dy, a8 int64
	var a9, ba, dz, dA, bb, dB, dC, dD, dE, dF, dG, bc, bd, dH, dI, be int64
	var dJ, dK, dL, dM, dN, dO, bf, bg, dP, dQ, dR, dS, bh, bi, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, U, V, bj, bk, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, bl, bm, eq, er, es, et, A, bn, bo float64
	var eu, ev, bp, bq, br, bs, ew, ex, bt, bu, ey, ez, eA, eB, eC, eD float64
	_ = bV
	bv = m.G0
	b = bv - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bw-(b+1232)) < 131073 {
		goto i
	}
	Fn8678(m, b+1232)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cy
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto w
	}
	e = W
x:
	if e == 0 {
		f = W
		goto y
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = by
y:
	if f == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(B)>>16) != f {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + bz
	Y = B & 65535
	Z = Y << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cA
	ek = *(*float64)(unsafe.Add(a, uint32(X+Z+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ek
z:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = O
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	Fn9870(m, b+1216, b+880, b+864, b+848)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aa = 0
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto A
	}
	g = aa
B:
	if g == 0 {
		h = aa
		goto C
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bC
C:
	if h == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(C)>>16) != h {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + bD
	ac = C & 65535
	ad = ac << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cI
	em = *(*float64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = em
D:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Fn10157(m, b+1168, b+816, 267384, 3363936)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cM
	ae = c + l1
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+144)))
	en = *(*float64)(unsafe.Add(a, uint32(ae)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aL
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
	Fn10157(m, b+1104, b+800, 238448, 3364008)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cV
	Fn9876(m, b+1056, b+784, b+768, b+752, b+736)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aM
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	af = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == aN {
		goto E
	}
	i = af
F:
	if i == 0 {
		j = af
		goto G
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bI
G:
	if j == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(D)>>16) != j {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bJ
	ah = D & 65535
	ai = ah << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cX
	ep = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ep
H:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	Fn9881(m, b+1040, b+704, b+688)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aQ+-1) {
		goto I
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto e
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(be+-1) {
		goto J
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto f
	}
m:
	co = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if co == 0 {
		goto K
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	Fn9166(m, b+1200, b+128, 151856, b+112, 3364944, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	Fn9166(m, b+1056, b+96, 141216, b+80, 3365016, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ea
	aH = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb == 7 {
		goto L
	}
	y = aH
M:
	if y == 0 {
		z = aH
		goto N
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cr
N:
	if z == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[28])))
	if int32(uint32(L)>>16) != z {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aI = c + cs
	aJ = L & 65535
	aK = aJ << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ec
	eD = *(*float64)(unsafe.Add(a, uint32(aI+aK+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eD
o:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = V
	bj = 4681731506186485760
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cu = m.ExcPending
	if cu == 0 {
		m.G0 = b + 3280
		return
	}
a:
	return
w:
	e = base.I32_trunc_sat_f64_u(ej)
	goto x
j:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cC
	Fn9162(m, b+1056, b+896, 269176, 3363792)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto z
A:
	g = base.I32_trunc_sat_f64_u(el)
	goto B
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cK
	Fn9162(m, b+1056, b+832, 268152, 3363864)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto D
E:
	i = base.I32_trunc_sat_f64_u(eo)
	goto F
l:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cZ
	Fn9162(m, b+1056, b+720, 267976, 3364080)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto H
e:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c5
	aj = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c6 == 7 {
		goto O
	}
	k = aj
P:
	if k == 0 {
		l = aj
		goto Q
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bN
Q:
	if l == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[29])))
	if int32(uint32(E)>>16) != l {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ak = c + bO
	al = E & 65535
	am = al << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c7
	er = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = er
R:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = R
	aR = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = da
	Fn9870(m, b+1088, b+640, b+624, b+608)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	an = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto S
	}
	n = an
T:
	if n == 0 {
		o = an
		goto U
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bR
U:
	if o == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[30])))
	if int32(uint32(F)>>16) != o {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ao = c + bS
	ap = F & 65535
	aq = ap << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dd
	et = *(*float64)(unsafe.Add(a, uint32(ao+aq+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = et
V:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	Fn10157(m, b+1056, b+576, 97528, 3364296)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = T
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dg
	A = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if T != 1 {
		goto W
	}
	if base.F64_eq(A, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(A, float64(141)) != 0 {
		goto b
	}
	if base.F64_ne(A, float64(8)) != 0 {
		goto g
	}
b:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(a7+-1) {
		goto X
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto h
	}
	goto c
I:
	if aQ == 0 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c3
	bM = Fn10003(m, b+672)
	a = m.M
	if bM != 0 {
		goto c
	}
	goto e
O:
	k = base.I32_trunc_sat_f64_u(eq)
	goto P
p:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c9
	Fn9162(m, b+1056, b+656, 264544, 3364152)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto R
S:
	n = base.I32_trunc_sat_f64_u(es)
	goto T
q:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = df
	Fn9162(m, b+1056, b+592, 245536, 3364224)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto V
d:
	av = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dD == 7 {
		goto Y
	}
	s = av
Z:
	if s == 0 {
		t = av
		goto aa
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b9
aa:
	if t == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[31])))
	if int32(uint32(I)>>16) != t {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aw = c + ca
	ax = I & 65535
	ay = ax << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dE
	ex = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ex
ab:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dI
	Fn9881(m, b+1072, b+272, b+256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
h:
	ar = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == 7 {
		goto ac
	}
	q = ar
ad:
	if q == 0 {
		r = ar
		goto ae
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = b3
ae:
	if r == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[32])))
	if int32(uint32(H)>>16) != r {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	as = c + b4
	at = H & 65535
	au = at << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	ev = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ev
af:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	Fn10157(m, b+1136, b+336, 292424, 3364440)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(ba+-1) {
		goto ag
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto t
	}
	goto d
g:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = di
	aW = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	bW = Fn10154(m, b+560, b+544)
	a = m.M
	if bW != 0 {
		goto b
	}
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aX
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dk
	aY = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	bX = Fn10154(m, b+528, b+512)
	a = m.M
	if bX != 0 {
		goto b
	}
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dm
	a0 = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	bY = Fn10154(m, b+496, b+480)
	a = m.M
	if bY != 0 {
		goto b
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = do
	a2 = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	bZ = Fn10154(m, b+464, b+448)
	a = m.M
	if bZ != 0 {
		goto b
	}
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dq
	a4 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	b0 = Fn10154(m, b+432, b+416)
	a = m.M
	if b0 != 0 {
		goto b
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	a6 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	b1 = Fn10154(m, b+400, b+384)
	a = m.M
	if b1 != 0 {
		goto h
	}
	goto d
W:
	G = base.I32_trunc_sat_f64_u(A)
	p = base.I32_wrap_i64(T)
	bV = base.B2i32(p != 1)
	if p != 1 {
		goto ah
	}
	if G == 13 {
		goto b
	}
ah:
	if p != 1 {
		goto ai
	}
	if G == 141 {
		goto b
	}
ai:
	if p != 1 {
		goto g
	}
	if G == 8 {
		goto b
	}
	goto g
X:
	if a7 == 0 {
		goto c
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = du
	b2 = Fn10003(m, b+368)
	a = m.M
	if b2 == 0 {
		goto c
	}
	goto h
ac:
	q = base.I32_trunc_sat_f64_u(eu)
	goto ad
s:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	Fn9162(m, b+1056, b+352, 149184, 3364368)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto af
t:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(bb+-1) {
		goto aj
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto d
	}
	goto c
ag:
	if ba == 0 {
		goto d
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dA
	b7 = Fn10003(m, b+320)
	a = m.M
	if b7 == 0 {
		goto d
	}
	goto t
aj:
	if bb == 0 {
		goto c
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dC
	b8 = Fn10003(m, b+304)
	a = m.M
	if b8 == 0 {
		goto c
	}
	goto d
Y:
	s = base.I32_trunc_sat_f64_u(ew)
	goto Z
r:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	Fn9162(m, b+1056, b+288, 279880, 3364512)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ab
K:
	Fn10017(m, 42, 96824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dL == 7 {
		goto al
	}
	u = az
am:
	if u == 0 {
		v = az
		goto an
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ce
an:
	if v == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[33])))
	if int32(uint32(J)>>16) != v {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aA = c + cf
	aB = J & 65535
	aC = aB << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dM
	ez = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ez
ao:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	aD = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto ap
	}
	w = aD
aq:
	if w == 0 {
		x = aD
		goto ar
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ch
ar:
	if x == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[34])))
	if int32(uint32(K)>>16) != x {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aE = c + ci
	aF = K & 65535
	aG = aF << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dQ
	eB = *(*float64)(unsafe.Add(a, uint32(aE+aG+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eB
as:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn10157(m, b+1152, b+192, 245768, 3364728)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	Fn10157(m, b+1056, b+176, 45288, 3364800)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dW
	cm = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if cm == 0 {
		goto ak
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d0
	Fn9166(m, b+1120, b+160, 263088, b+144, 3364872, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto m
J:
	if be == 0 {
		goto f
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dK
	cd = Fn10003(m, b+240)
	a = m.M
	if cd != 0 {
		goto m
	}
	goto f
al:
	u = base.I32_trunc_sat_f64_u(ey)
	goto am
u:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	Fn9162(m, b+1056, b+224, 245536, 3364584)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ao
ap:
	w = base.I32_trunc_sat_f64_u(eA)
	goto aq
v:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dS
	Fn9162(m, b+1056, b+208, 245536, 3364656)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto as
L:
	y = base.I32_trunc_sat_f64_u(eC)
	goto M
n:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	Fn9162(m, b+1056, b+64, 245008, 3365088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn9284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, W, as, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, at, bZ int64
	var b0, au, X, av, b1, b2, aw, ax, b3, b4, b5, b6, b7, b8, b9, ay int64
	var az, Y, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, aA int64
	var cn, co, aB, cp, cq, cr, cs, ct, cu, Z, aC, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, aD, aE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, aF, cV, cW, aG, cX, aH, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, aI, v, c8, c9, da, aJ, w, db, dc int64
	var dd, aK, aL, de, df, dg, dh, di, dj, aM, x, dk, dl, dm, aN, y int64
	var dn, do, dp, aO, aP, dq, dr, ds, dt, aQ, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC int64
	var dD, b, aa, aR, dE, dF, dG, aS, dH, dI, dJ, dK, dL, ab, dM, aT int32
	var dN, dO, dP, dQ, dR, dS, dT, q, aU, dU, dV, g, z, ac, A, aV int32
	var dW, B, C, aW, aX, r, ad, aY, aZ, ae, a0, a1, a2, e, a3, dX int32
	var dY, D, af, dZ, a4, d0, d1, d2, d3, a5, E, d4, s, a6, a7, a8 int32
	var d5, a9, d6, d7, ba, bb, d8, d9, bc, bd, ea, be, eb, ec, ed, ee int32
	var bf, F, ef, t, bg, bh, bi, eg, bj, eh, ei, bk, bl, ej, ek, bm int32
	var bn, el, em, bo, bp, G, en, H, eo, bq, ag, u, ah, ep, eq, er int32
	var es, et, eu int32
	var br, ev, ew, ex, ai, bs, bt, ey, I, aj, bu, bv, ak, bw, al, am float64
	var J, ez, K, k, d, eA, L, an, bx, h, eB, eC, by, N, l, eD float64
	var eE, O, bz, bA, P, eF, i, eG, eH, eI, n, ao, bB, bC, Q, bD float64
	var bE, o, f, bF, R, p, eJ, eK, S, bG, bH, T, eL, j, eM, bI float64
	var eN, bJ, ap, eO, U, bK, bL, aq, bM, ar, bN, V float64
	c = 0
	dD = m.G0
	b = dD - 1168
	m.G0 = b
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
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = base.I32_wrap_i64(W)
	if aa&-129 == 67 {
		goto f
	}
	if aa < 6 {
		goto f
	}
	as = W & 4294967295
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = base.I32_trunc_sat_f64_u(br)
	if base.B2i32(as == 7)&base.B2i32(aR == 0) != 0 {
		goto f
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO&4294967167 != 67 {
		goto E
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bQ
F:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bW
	Fn8794(m, b+1072, b+880)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if dG != 6 {
		goto b
	}
	if aa != 9 {
		goto b
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(ev) != 87864 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = br
	if as != 9 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	Fn8778(m, b+1152, b+864)
	a = m.M
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aS = base.I32_trunc_sat_f64_u(ew)
	if aS == 0 {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dH+aS))))
	if dI != 0 {
		goto b
	}
G:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = at
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b0
	au = 4676441755745255424
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	Fn8791(m, b+1136, b+848, b+832)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if dK != 6 {
		goto b
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(ex) != 94680 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = dL + aR
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if dM&32 != 0 {
		goto b
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = X & 4294967295
	if av != 0 {
		goto H
	}
	aT = base.I32_trunc_sat_f64_u(ai)
	if aT == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ai
	if aT == 0 {
		goto m
	}
I:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	Fn9062(m, b+1152, b+64)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
J:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I64_reinterpret_f64(bL)&9223372036854775807 <= 9218868437227405311 {
		goto K
	}
	V = float64(0)
n:
	es = Fn10106(m, 0, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(es)
	if base.F64_ne(V, float64(0)) != 0 {
		goto L
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
o:
	m.G0 = b + 1168
	return
m:
	V = float64(4.294967295e+09)
	goto n
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	goto o
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ac = base.I32_trunc_sat_f64_u(ez)
	A = z + ac
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV != -1 {
		e = aV
		goto p
	}
	K = float64(0)
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = *(*int32)(unsafe.Add(a, uint32(z+(dW-B)+-4)))
	if C < 0 {
		d = K
		goto d
	}
	if 83 <= g {
		goto M
	}
	r = 1
h:
	ad = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if -1 < ad {
		goto N
	}
	if C < B {
		d = K
		goto d
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(C-B), base.F64_convert_i32_u(r)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ae = base.I32_trunc_sat_f64_s(k)
O:
	if ae < 0 {
		d = K
		goto d
	}
	a0 = ae
P:
	d = base.F64_convert_i32_u(a0)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_s(d)
p:
	if e == 0 {
		goto Q
	}
	a3 = 0
	if a3 < e {
		goto R
	}
	ah = a3
	U = base.F64_convert_i32_s(e)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	bK = base.F64_convert_i32_s(ah)
	if g != 195 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = U
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aM
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	Fn9531(m, b+1104, b+176, b+160, b+144)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
T:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn10120(m, b+1152, q, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
t:
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if 9218868437227405312 <= base.I64_reinterpret_f64(bv)&9223372036854775807 {
		goto U
	}
	ak = base.F64_trunc(bv)
	bw = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(ak, base.F64_mul(base.F64_trunc(base.F64_mul(ak, float64(2.3283064365386963e-10))), bw)), ak)
	if base.F64_lt(al, float64(0)) != 0 {
		goto V
	}
	am = al
W:
	if base.F64_ne(am, float64(0)) != 0 {
		J = am
		goto g
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
u:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cy
	Fn9062(m, b+1152, b+624)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto t
f:
	Fn10017(m, 42, 51176)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bS
	Fn9072(m, b+1152, b+896)
	a = m.M
	dE = m.ExcPending
	if dE == 0 {
		goto F
	}
a:
	return
b:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	ax = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ax
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	Fn8791(m, b+1040, b+816, b+800)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if b5&4294967167 != 67 {
		goto X
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b7
Y:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	Fn9226(m, b+1152, b+768, 117)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	if 1 < uint64(Y+-1) {
		goto Z
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) != 1 {
		goto i
	}
v:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	Fn9226(m, b+1152, b+720, 121)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(ey, float64(0)) != 0 {
		goto aa
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cm
ab:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	Fn8845(m, b+992, b+672, b+656, b+640)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	q = Fn10106(m, 0, 4)
	a = m.M
	I = base.F64_convert_i32_u(q)
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aC = Z & 4294967295
	if aC != 0 {
		goto ac
	}
	bu = float64(4.294967295e+09)
	aU = base.I32_trunc_sat_f64_u(aj)
	if aU == 0 {
		J = bu
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aj
	if aU == 0 {
		J = bu
		goto g
	}
	goto u
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ai
	if av != 1 {
		goto I
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b2
	goto J
X:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
	Fn9072(m, b+1152, b+784)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto Y
i:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	Fn9226(m, b+1152, b+736, 118)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cg
	goto v
Z:
	if Y == 0 {
		goto i
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cc
	dQ = Fn10003(m, b+752)
	a = m.M
	if dQ != 0 {
		goto v
	}
	goto i
aa:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	aB = 4680701813547073536
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	Fn9234(m, b+1040, b+704, b+688)
	a = m.M
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aj
	if aC != 1 {
		goto u
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cw
	goto t
V:
	am = base.F64_add(al, bw)
	goto W
M:
	if !(85 <= uint32(g)) {
		r = 2
		goto h
	}
	if !(87 <= uint32(g)) {
		r = 4
		goto h
	}
	if g == 90 {
		goto ad
	}
	aW = 8
ae:
	if g == 89 {
		goto af
	}
	aX = aW
ag:
	r = aX
	goto h
ad:
	aW = 4
	goto ae
af:
	aX = 2
	goto ag
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ah
	}
	aY = 2147483647
ai:
	if base.F64_ne(k, k) != 0 {
		goto aj
	}
	aZ = aY
ak:
	ae = aZ
	goto O
N:
	if ad*r+B <= C {
		a0 = ad
		goto P
	}
	d = K
	goto d
ah:
	aY = -2147483648
	goto ai
aj:
	aZ = 0
	goto ak
r:
	if base.F64_lt(d, float64(0)) != 0 {
		goto al
	}
	a1 = 2147483647
am:
	if base.F64_ne(d, d) != 0 {
		goto an
	}
	a2 = a1
ao:
	e = a2
	goto p
al:
	a1 = -2147483648
	goto am
an:
	a2 = 0
	goto ao
R:
	L = base.F64_convert_i32_u(e)
	D = 0
ap:
	an = base.F64_convert_i32_s(D)
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	af = D
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	h = base.F64_convert_i32_s(af)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = h
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if dZ != 9 {
		goto w
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a4 = z + base.I32_trunc_sat_f64_u(eB)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+20)))
	if d0 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = af
ar:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cM
	Fn9580(m, b+976, b+560, b+544)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if d3 != 7 {
		goto x
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(eC) != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = h
	if base.F64_ne(bx, float64(0)) != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	by = base.F64_add(h, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = by
	i = by
at:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto y
	}
	u = base.I32_trunc_sat_f64_s(i)
j:
	if u < e {
		af = u
		goto aq
	}
	ah = D
	U = L
	goto s
Q:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	Fn9580(m, b+912, b+112, b+96)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dY != 7 {
		goto au
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(eA) == 0 {
		goto av
	}
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
av:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	Fn10120(m, b+1152, q, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
w:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	aE = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cI
	Fn9292(m, b+1136, b+608, b+592, b+576)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ar
x:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ea != 9 {
		goto z
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+992))
	be = z + base.I32_trunc_sat_f64_u(eG)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(be)+20)))
	if eb != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	ec = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(ec)
aw:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cX
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	if base.I32_wrap_i64(aH) != 1 {
		goto ax
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	n = eH
ay:
	ao = float64(0)
	if base.F64_gt(n, ao)|base.F64_lt(n, ao) != 1 {
		o = ao
		goto e
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		Q = n
		goto az
	}
	bB = float64(0)
	bC = base.F64_trunc(n)
	if base.F64_eq(bC, bB) != 0 {
		o = bB
		goto e
	}
	Q = bC
az:
	bD = float64(0)
	if base.F64_le(Q, bD) != 0 {
		o = bD
		goto e
	}
	bE = float64(9.007199254740991e+15)
	if base.F64_gt(Q, bE) != 0 {
		o = bE
		goto e
	}
	o = Q
e:
	if base.F64_gt(o, L) != 0 {
		goto aA
	}
	f = o
aB:
	if base.F64_ne(f, an) != 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = h
	if base.F64_ne(bx, float64(0)) != 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bF = base.F64_add(h, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bF
	j = bF
aE:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	u = base.I32_trunc_sat_f64_s(j)
	goto j
as:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	a5 = b + 1136
	E = b + 272
	d4 = m.G0
	s = d4 - 16
	m.G0 = s
	N = *(*float64)(unsafe.Add(a, uint32(b+256)))
	l = base.F64_add(N, float64(1))
	eD = *(*float64)(unsafe.Add(a, uint32(b+240)))
	if base.F64_eq(eD, float64(0)) != 0 {
		P = l
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = *(*float64)(unsafe.Add(a, uint32(E)))
	a7 = base.I32_trunc_sat_f64_u(eE)
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	if a8 != -1 {
		a9 = a8
		goto aF
	}
	cT = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cU
	d5 = Fn9182(m, s)
	a = m.M
	a9 = d5
aF:
	if base.F64_ge(l, base.F64_convert_i32_s(a9)) != 0 {
		P = l
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if d6 != 67 {
		P = l
		goto k
	}
	O = base.F64_add(base.F64_add(N, N), base.F64_convert_i32_u(a7))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ba = base.I32_trunc_sat_f64_s(O)
aG:
	bb = a6 + ba
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+6)))
	if uint32((d8+8192)&65535) < 64512 {
		goto aH
	}
	bz = base.F64_add(N, float64(2))
aI:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+4)))
	if d9&64512 != 55296 {
		goto aJ
	}
	bA = bz
aK:
	P = bA
k:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(a5))) = P
	m.G0 = s + 16
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	i = eF
	goto at
B:
	d7 = Fn10005(m, O)
	a = m.M
	ba = d7
	goto aG
aH:
	bz = l
	goto aI
aJ:
	bA = l
	goto aK
y:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aL
	}
	bc = 2147483647
aM:
	if base.F64_ne(i, i) != 0 {
		goto aN
	}
	bd = bc
aO:
	u = bd
	goto j
aL:
	bc = -2147483648
	goto aM
aN:
	bd = 0
	goto aO
z:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aF
	cV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	aG = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	Fn9290(m, b+1136, b+528, b+512)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aw
ax:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cZ
	Fn9062(m, b+1152, b+496)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	n = eI
	goto ay
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if g != 195 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = h
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aI
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = v
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	Fn9531(m, b+1104, b+432, b+416, b+400)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
aQ:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	Fn10120(m, b+1152, q, b+384)
	a = m.M
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(J, base.F64_trunc(eM)) != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aA:
	f = L
	goto aB
aD:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	bf = b + 1136
	F = b + 320
	ef = m.G0
	t = ef - 16
	m.G0 = t
	R = *(*float64)(unsafe.Add(a, uint32(b+304)))
	p = base.F64_add(R, float64(1))
	eJ = *(*float64)(unsafe.Add(a, uint32(b+288)))
	if base.F64_eq(eJ, float64(0)) != 0 {
		T = p
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*float64)(unsafe.Add(a, uint32(F)))
	bh = base.I32_trunc_sat_f64_u(eK)
	bi = *(*int32)(unsafe.Add(a, uint32(bg+bh)))
	if bi != -1 {
		bj = bi
		goto aS
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(t))) = c7
	eg = Fn9182(m, t)
	a = m.M
	bj = eg
aS:
	if base.F64_ge(p, base.F64_convert_i32_s(bj)) != 0 {
		T = p
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eh != 67 {
		T = p
		goto l
	}
	S = base.F64_add(base.F64_add(R, R), base.F64_convert_i32_u(bh))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto C
	}
	bk = base.I32_trunc_sat_f64_s(S)
aT:
	bl = bg + bk
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+6)))
	if uint32((ej+8192)&65535) < 64512 {
		goto aU
	}
	bG = base.F64_add(R, float64(2))
aV:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+4)))
	if ek&64512 != 55296 {
		goto aW
	}
	bH = bG
aX:
	T = bH
l:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bf))) = T
	m.G0 = t + 16
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	j = eL
	goto aE
C:
	ei = Fn10005(m, S)
	a = m.M
	bk = ei
	goto aT
aU:
	bG = p
	goto aV
aW:
	bH = p
	goto aX
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aY
	}
	bm = 2147483647
aZ:
	if base.F64_ne(j, j) != 0 {
		goto a0
	}
	bn = bm
a1:
	u = bn
	goto j
aY:
	bm = -2147483648
	goto aZ
a0:
	bn = 0
	goto a1
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = h
	aJ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	Fn9566(m, b+1104, b+480, b+464, b+448)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aQ
aR:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto D
	}
	G = base.I32_trunc_sat_f64_s(f)
a2:
	de = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = df
	Fn9188(m, b+1152, b+368)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bI = float64(0)
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bJ = base.F64_add(eN, float64(-1))
	if base.F64_lt(bJ, bI) != 0 {
		goto a3
	}
	ap = bJ
a4:
	if base.F64_ge(ap, float64(1)) == 0 {
		goto a5
	}
	H = 1
a6:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dh
	Fn9564(m, b+960, b+352, H)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	Fn10120(m, b+1152, q, b+336)
	a = m.M
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(J, base.F64_trunc(eO)) != 0 {
		goto a7
	}
	bq = H + 1
	if bq < H {
		goto a8
	}
	ag = bq
a9:
	if base.F64_ge(ap, base.F64_convert_i32_s(ag)) != 0 {
		H = ag
		goto a6
	}
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = I
	if e <= G {
		ah = G
		U = L
		goto s
	}
	D = G
	goto ap
D:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ba
	}
	bo = 2147483647
bb:
	if base.F64_ne(f, f) != 0 {
		goto bc
	}
	bp = bo
bd:
	G = bp
	goto a2
ba:
	bo = -2147483648
	goto bb
bc:
	bp = 0
	goto bd
a7:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
a3:
	ap = bI
	goto a4
a8:
	ag = 2147483647
	goto a9
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = U
	aN = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	do = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	Fn9566(m, b+1104, b+224, b+208, b+192)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto T
K:
	aq = base.F64_trunc(bL)
	bM = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), bM)), aq)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto be
	}
	bN = ar
bf:
	V = bN
	goto n
be:
	bN = base.F64_add(ar, bM)
	goto bf
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = V
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aQ
	et = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw
	Fn9581(m, b+1152, b+48, b+32, b+16, b)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = et
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	goto o
}
func Fn9385(m *base.Module) int32 {
	b := m.M
	var bv, a, j, bw, bx, by, c, i, k, l, n, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, o int32
	var p, q, r, s, t, d, b8, u, v, w, x, e, b9, ca, y, z int64
	var A, B, f, cb, cc, C, D, E, F, g, cd, ce, G, H, h, cf int64
	var cg, ch, ci, I, J, K, L, cj, ck, N, O, P, Q, cl, cm, R int64
	var S, T, U, cn, co, V, W, X, Y, cp, cq, Z, aa, ab, ac, cr int64
	var cs, ad, ae, af, ag, ct, cu, ah, ai, aj, ak, cv, cw, al, am, an int64
	var ao, cx, cy, ap, aq, ar, as, cz, cA, at, au, av, aw, cB, cC, ax int64
	var ay, az, aA, cD, cE, aB, aC, aD, aE, cF, cG, aF, aG, aH, aI, cH int64
	var cI, aJ, aK, aL, aM, cJ, cK, aN, aO, aP, aQ, cL, cM, aR, aS, aT int64
	var aU, cN, cO, aV, aW, aX, aY, cP, cQ, aZ, a0, a1, a2, cR, cS, a3 int64
	var a4, a5, a6, cT, cU, a7, a8, a9, ba, cV, cW, bb, bc, bd, be, cX int64
	var cY, bf, bg, bh, bi, cZ, c0, bj, bk, bl, bm, c1, c2, bn, bo, c3 int64
	var c4, c5, c6, bp, bq, br, bs, c7, c8, bt, bu, c9, da, db, dc int64
	_ = b4
	bv = m.G0
	a = bv - 2640
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[35]))
	if j != 0 {
		o = j
		goto b
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(b, _consts[0]))
	by = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	c = Fn10049(m, by, 7)
	b = m.M
	i = bx + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = bw
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474979332096
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto c
	}
	n = l
d:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[35])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(c)
	p = 4679419233233272832
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = p
	q = 4681286753733050368
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = t
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d
	Fn9341(m, a+2560, a+1552, a+1536, a+1520, a+1504, 3)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	u = 4679420332744900608
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = v
	w = 4681287303488864256
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = x
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ca
	Fn9341(m, a+2560, a+1488, a+1472, a+1456, a+1440, 3)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	y = 4679421432256528384
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = z
	A = 4681287853244678144
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = B
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = f
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cc
	Fn9341(m, a+2560, a+1424, a+1408, a+1392, a+1376, 3)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	C = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = D
	E = 4681295000070258688
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = F
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = g
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ce
	Fn9341(m, a+2560, a+1360, a+1344, a+1328, a+1312, 3)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	G = 4681285654221422592
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = H
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = h
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cg
	ch = *(*int64)(unsafe.Add(b, _consts[37]))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ch
	ci = *(*int64)(unsafe.Add(b, _consts[38]))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ci
	Fn9341(m, a+2560, a+1296, a+1280, a+1264, a+1248, 3)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	I = 4679346665465839616
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = J
	K = 4681286203977236480
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = L
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ck
	Fn9338(m, a+2560, a+1232, a+1216, a+1200, 10)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = 4679242761617014784
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = O
	P = 4681288403000492032
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Q
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cm
	Fn9338(m, a+2560, a+1184, a+1168, a+1152, 10)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	R = 4679361508872814592
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = S
	T = 4681288952756305920
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = U
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = co
	Fn9338(m, a+2560, a+1136, a+1120, a+1104, 10)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	V = 4679359859605372928
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = W
	X = 4681289502512119808
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = Y
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cq
	Fn9338(m, a+2560, a+1088, a+1072, a+1056, 10)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Z = 4679363158140256256
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aa
	ab = 4681290052267933696
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ac
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cs
	Fn9338(m, a+2560, a+1040, a+1024, a+1008, 10)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ad = 4679363707896070144
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ae
	af = 4681290602023747584
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ag
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cu
	Fn9338(m, a+2560, a+992, a+976, a+960, 10)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ah = 4679364807407697920
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ai
	aj = 4681291151779561472
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ak
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cw
	Fn9338(m, a+2560, a+944, a+928, a+912, 10)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	al = 4679358760093745152
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = am
	an = 4681291701535375360
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ao
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cy
	Fn9338(m, a+2560, a+896, a+880, a+864, 10)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ap = 4679354911803047936
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aq
	ar = 4681292251291189248
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = as
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cA
	Fn9338(m, a+2560, a+848, a+832, a+816, 10)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	at = 4679352712779792384
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = au
	av = 4681292801047003136
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aw
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cC
	Fn9338(m, a+2560, a+800, a+784, a+768, 10)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ax = 4676980516442865664
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ay
	az = 4681293350802817024
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aA
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cE
	Fn9338(m, a+2560, a+752, a+736, a+720, 10)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aB = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aC
	aD = 4681293900558630912
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cG
	Fn9338(m, a+2560, a+704, a+688, a+672, 10)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aF = 4679353812291420160
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aG
	aH = 4681294450314444800
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aI
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cI
	Fn9338(m, a+2560, a+656, a+640, a+624, 10)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aJ = 4679360959117000704
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aK
	aL = 4681295549826072576
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aL
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aM
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cK
	Fn9338(m, a+2560, a+608, a+592, a+576, 10)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aN = 4679366456675139584
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aO
	aP = 4681296099581886464
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aP
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aQ
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cM
	Fn9338(m, a+2560, a+560, a+544, a+528, 10)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aR = 4679357660582117376
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aS
	aT = 4681296649337700352
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aT
	aU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aU
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cO
	Fn9338(m, a+2560, a+512, a+496, a+480, 10)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aV = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aW
	aX = 4681297199093514240
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aX
	aY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aY
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cQ
	Fn9338(m, a+2560, a+464, a+448, a+432, 10)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aZ = 4679350513756536832
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = a0
	a1 = 4681297748849328128
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = a1
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a2
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cS
	Fn9338(m, a+2560, a+416, a+400, a+384, 10)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a3 = 4679362608384442368
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = a4
	a5 = 4681298298605142016
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = a5
	a6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a6
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cU
	Fn9338(m, a+2560, a+368, a+352, a+336, 10)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a7 = 4679367556186767360
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = a8
	a9 = 4681298848360955904
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = a9
	ba = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ba
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cW
	Fn9338(m, a+2560, a+320, a+304, a+288, 10)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bb = 4679422531768156160
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bc
	bd = 4681299398116769792
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bd
	be = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = be
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cY
	Fn9338(m, a+2560, a+272, a+256, a+240, 10)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bf = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bg
	bh = 4681299947872583680
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bh
	bi = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bi
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c0
	Fn9338(m, a+2560, a+224, a+208, a+192, 10)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bj = 4679241662105387008
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bk
	bl = 4681300497628397568
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bl
	bm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bm
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c2
	Fn9338(m, a+2560, a+176, a+160, a+144, 10)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bn = 4681285104465608704
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bo
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c4
	c5 = *(*int64)(unsafe.Add(b, _consts[39]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c5
	c6 = *(*int64)(unsafe.Add(b, _consts[40]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c6
	Fn9338(m, a+2560, a+128, a+112, a+96, 10)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bp = 4679356011314675712
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bq
	br = 4681301047384211456
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bs
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c8
	Fn9338(m, a+2560, a+80, a+64, a+48, 10)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = 4635329916471083008
	b3 = *(*int32)(unsafe.Add(b, _consts[41]))
	if b3 != 0 {
		goto e
	}
	b4 = Fn9384(m)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
e:
	bt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bt
	bu = 4680777679849390080
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bu
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dc
	*(*int64)(unsafe.Add(b, uint32(a))) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bt
	Fn9338(m, a+2560, a+32, a+16, a, 10)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(b, _consts[35]))
	o = b7
b:
	m.G0 = a + 2640
	return o
c:
	n = k
	goto d
a:
	return 0
}
func Fn9763(m *base.Module) {
	a := m.M
	var aV, aW, b, aX, aY, aZ, a0, a1, a2, a3, x, d, f, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, y, z, g, bg, bh, bi, A int32
	var bj, bk, B, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, C int32
	var e, bx, by, bz, bA, D, E, n, bB, bC, F, G, o, bD, bE, bF int32
	var bG, H, I, p, bH, bI, bJ, bK, J, K, q, bL, bM, bN, bO, L int32
	var h, bP, bQ, N, O, r, bR, bS, P, Q, s, bT, bU, R, S, t int32
	var bV, bW, bX, bY, T, U, v, bZ, b0, b1, V, W, i, b2, b3, b4 int32
	var b5, b6, b7 int32
	var u, X, w, b8, b9, ca, j, cb, cc, Y, Z, aa, ab, cd, ce, cf int64
	var cg, l, ch, ci, cj, ck, cl, cm, cn, ac, c, ad, ae, af, ag, ah int64
	var co, cp, ai, cq, cr, aj, cs, ct, ak, al, cu, cv, cw, cx, am, cy int64
	var cz, cA, an, cB, cC, cD, k, cE, cF, cG, cH, cI, cJ, cK, ao, ap int64
	var aq, cL, cM, cN, cO, cP, cQ, cR, ar, as, cS, cT, cU, cV, cW, cX int64
	var cY, at, au, cZ, c0, c1, c2, c3, c4, av, aw, c5, c6, c7, c8, c9 int64
	var da, db, dc, ax, dd, de, df, dg, dh, di, dj, ay, az, dk, dl, dm int64
	var dn, do, dp, dq, aA, aB, dr, ds, dt, du, dv, dw, dx, aC, aD, dy int64
	var dz, dA, dB, dC, dD, aE, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var aF, dO, dP, dQ, dR, dS, aG int64
	var aH, dT, aI, aJ, aK, aL, aM, dU, aN, aO, aP, aQ, aR, aS, dV, dW float64
	var dX, aT, dY, dZ, d0, d1, d2, d3, d4, aU, d5, d6, d7, d8, d9 float64
	_, _, _, _, _, _ = aV, aX, a7, a8, b4, b5
	aV = 0
	u = 0
	aW = m.G0
	b = aW - 1280
	m.G0 = b
	aX = 8
	X = 195
	*(*int64)(unsafe.Add(a, _consts[42])) = X
	*(*int64)(unsafe.Add(a, _consts[43])) = 4697908895643860992
	*(*int64)(unsafe.Add(a, _consts[44])) = X
	*(*int64)(unsafe.Add(a, _consts[45])) = 4697914633720168448
	*(*int64)(unsafe.Add(a, _consts[46])) = u
	*(*int64)(unsafe.Add(a, _consts[47])) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	aY = Fn10115(m, 1203720)
	a = m.M
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = w
	aH = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aH
	aZ = Fn10115(m, 1203840)
	a = m.M
	a0 = Fn10115(m, 1203960)
	a = m.M
	a1 = Fn10115(m, 1204072)
	a = m.M
	a2 = Fn10115(m, 1204200)
	a = m.M
	a3 = Fn10115(m, 1204312)
	a = m.M
	x = 6
	Fn9120(m, b+1184, x)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	f = d + base.I32_trunc_sat_f64_u(dT)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aH
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(a0)
	a4 = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a4)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = base.F64_convert_i32_u(a1)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(a2)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(a3)
	*(*int32)(unsafe.Add(a, uint32(f)+18)) = 1212696648
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	a5 = Fn10115(m, 1204352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ca
	Fn9394(m, b+1248, b+720, 6347328, b+704)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 8
	j = 195
	*(*int64)(unsafe.Add(a, _consts[48])) = j
	a8 = 0
	*(*int64)(unsafe.Add(a, _consts[49])) = 4697923739050835968
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, _consts[50])) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, _consts[51])) = cc
	Y = 4697924117007958016
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	Z = 4697924907281940480
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	Fn9234(m, b+1264, b+688, b+672)
	a = m.M
	aa = 4697495960308154368
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = j
	ab = 4697488504244928512
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	Fn9732(m, b+1248, b+656, b+640, b+624)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, _consts[52])) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, _consts[53])) = cg
	ba = Fn10115(m, 1204880)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	aI = base.F64_convert_i32_u(ba)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aI
	bb = Fn10115(m, 1204928)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	aJ = base.F64_convert_i32_u(bb)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aJ
	bc = Fn10115(m, 1204976)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	aK = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aK
	bd = Fn10115(m, 1205024)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	aL = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aL
	be = Fn10115(m, 1205072)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	aM = base.F64_convert_i32_u(be)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aM
	bf = Fn10115(m, 1205128)
	a = m.M
	y = b + 1056
	z = 6
	Fn9120(m, y, z)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ci
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	g = d + base.I32_trunc_sat_f64_u(dU)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aJ
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aI
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aK
	bg = 18504
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bg)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = aL
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = aM
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = base.F64_convert_i32_u(bf)
	*(*int32)(unsafe.Add(a, uint32(g)+18)) = 1212696648
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	bh = Fn10115(m, 1205192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cl
	Fn9394(m, y, b+608, 6347328, b+592)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, _consts[54])) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, _consts[55])) = cn
	ac = 4697927346823364608
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ac
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	ad = 4697928205816823808
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	A = b + 1056
	Fn9234(m, A, b+576, b+560)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	ag = 4697929270968713216
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	Fn9234(m, b+1248, b+544, b+528)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	ah = 4697930164321910784
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	Fn9234(m, b+1232, b+512, b+496)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	ai = 4697931092034846720
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	Fn9234(m, b+1216, b+480, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	aj = 4697932054107521024
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ct
	Fn9234(m, b+1200, b+448, b+432)
	a = m.M
	ak = 4697488263726759936
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	al = 4697488504244928512
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	Fn9732(m, A, b+416, b+400, b+384)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, _consts[56])) = cw
	bk = 0
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, _consts[57])) = cx
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	bl = Fn10113(m, B+136, bk)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bl)
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	Fn9734(m, b+1056, b+368)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, _consts[59])) = cz
	bn = 0
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, _consts[60])) = cA
	bo = Fn10113(m, B+137, bn)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bo)
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	Fn9734(m, b+1056, b+352)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, _consts[61])) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, _consts[62])) = cD
	bq = Fn10115(m, 1206624)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	aN = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aN
	br = Fn10115(m, 1206664)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	aO = base.F64_convert_i32_u(br)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aO
	bs = Fn10115(m, 1206704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	aP = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aP
	bt = Fn10115(m, 1206744)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	aQ = base.F64_convert_i32_u(bt)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aQ
	bu = Fn10115(m, 1206784)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k
	aR = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aR
	bv = Fn10115(m, 1206824)
	a = m.M
	bw = Fn10115(m, 1206880)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	aS = base.F64_convert_i32_u(bw)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = aS
	C = 7
	Fn9120(m, b+1168, C)
	a = m.M
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	e = d + base.I32_trunc_sat_f64_u(dV)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aO
	bx = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aN
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aQ
	by = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(by)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = aR
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = base.F64_convert_i32_u(bv)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = 1212696648
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	bz = Fn10115(m, 1206976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bz)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	Fn9394(m, b+1056, b+336, 6347328, b+320)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, _consts[63])) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, _consts[64])) = cI
	D = b + 1056
	E = 4
	Fn9120(m, D, E)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cK
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	n = d + base.I32_trunc_sat_f64_u(dW)
	ao = 4697898106686013440
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ao
	ap = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1010580541
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(E)
	bB = Fn10115(m, 1207048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bB)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	Fn9394(m, D, b+304, 6347328, b+288)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cP
	F = b + 1056
	G = 3
	Fn9120(m, F, G)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cR
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	o = d + base.I32_trunc_sat_f64_u(dX)
	ar = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ar
	bD = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4697898106686013440
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = ar
	bE = 50115
	*(*uint16)(unsafe.Add(a, uint32(o)+17)) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(G)
	bF = Fn10115(m, 1207096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bF)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	Fn9394(m, F, b+272, 6347328, b+256)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cW
	H = b + 1056
	I = 3
	Fn9120(m, H, I)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	p = d + base.I32_trunc_sat_f64_u(aT)
	at = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = at
	bH = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4697898037966536704
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = at
	bI = 50115
	*(*uint16)(unsafe.Add(a, uint32(p)+17)) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(I)
	bJ = Fn10115(m, 1207136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bJ)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	Fn9394(m, H, b+240, 6347328, b+224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	J = b + 1056
	K = 3
	Fn9120(m, J, K)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c4
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	q = d + base.I32_trunc_sat_f64_u(dY)
	av = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = av
	bL = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = 4697898175405490176
	bM = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+17)) = uint16(bM)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(K)
	bN = Fn10115(m, 1207176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bN)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	Fn9394(m, J, b+208, 6347328, b+192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c9
	L = 4
	Fn9120(m, b+1152, L)
	a = m.M
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	h = d + base.I32_trunc_sat_f64_u(dZ)
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = d0
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(da)
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = d1
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = aT
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(c2)
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = d2
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(dc)
	bP = Fn10115(m, 1207240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bP)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	Fn9394(m, b+1056, b+176, 6347328, b+160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[65])) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[66])) = dh
	N = b + 1056
	O = 4
	Fn9120(m, N, O)
	a = m.M
	di = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dj
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	r = d + base.I32_trunc_sat_f64_u(d3)
	ay = 4697898175405490176
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 4697898106686013440
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -1010580541
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(O)
	bR = Fn10115(m, 1207288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bR)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	Fn9394(m, N, b+144, 6347328, b+128)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = do
	P = b + 1056
	Q = 4
	Fn9120(m, P, Q)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dq
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	s = d + base.I32_trunc_sat_f64_u(d4)
	aA = 4697898175405490176
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 4697898037966536704
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1010580541
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(Q)
	bT = Fn10115(m, 1207336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bT)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	Fn9394(m, P, b+112, 6347328, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dv
	R = b + 1056
	S = 3
	Fn9120(m, R, S)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dx
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	t = d + base.I32_trunc_sat_f64_u(aU)
	aC = 4697898175405490176
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aC
	bV = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(bV)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4697655389494181888
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aC
	bW = 50115
	*(*uint16)(unsafe.Add(a, uint32(t)+17)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(S)
	bX = Fn10115(m, 1207384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bX)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	Fn9394(m, R, b+80, 6347328, b+64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	T = b + 1056
	U = 2
	Fn9120(m, T, U)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	v = d + base.I32_trunc_sat_f64_u(d5)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 4697898175405490176
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4697655389494181888
	bZ = 50115
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(U)
	b0 = Fn10115(m, 1207424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(b0)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	Fn9394(m, T, b+48, 6347328, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dI
	V = b + 1056
	W = 4
	Fn9120(m, V, W)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dK
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = d + base.I32_trunc_sat_f64_u(d6)
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = d7
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dL)
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = d8
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = aU
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(dB)
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = d9
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(W)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(dN)
	b2 = Fn10115(m, 1207456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(b2)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	Fn9394(m, V, b+16, 6347328, b)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		b4 = 0
		dR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
		*(*int64)(unsafe.Add(a, _consts[67])) = dR
		b5 = 8
		dS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
		*(*int64)(unsafe.Add(a, _consts[68])) = dS
		b6 = Fn10115(m, 1207504)
		a = m.M
		aG = 72
		*(*int64)(unsafe.Add(a, _consts[69])) = aG
		*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(b6)
		b7 = Fn10115(m, 1207560)
		a = m.M
		*(*int64)(unsafe.Add(a, _consts[71])) = aG
		*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(b7)
		m.G0 = b + 1280
		return
	}
a:
	return
}
