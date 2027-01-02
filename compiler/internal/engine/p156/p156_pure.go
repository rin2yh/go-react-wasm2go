package p156

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p155"
	"unsafe"
)

func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aN, b, aO, aP, d, n, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, Q, p, R, v, a5, a6, a7, a8, a9, ba, w int32
	var bb, bc, bd, be, bf, bg, bh, C, S, D, x, bi, T, f, g, E int32
	var F, bj, bk, bl, U, bm, bn, bo, bp, bq, br, bs, bt, bu, G, bv int32
	var bw, bx, by, bz, o, bA, e, V, W, bB, H, bC, X, Y, Z, h int32
	var aa, I, bD, bE, bF, ab, bG, bH, bI, bJ, ac, ad, i, ae, J, bK int32
	var bL, bM, af, bN, bO, bP, bQ, ag, K, bR, bS, ah, bT, bU, bV int32
	var c, ai, bW, bX, bY, bZ, b0, aj, b1, b2, ak, al, b3, b4, am, y int64
	var b5, b6, b7, an, z, b8, b9, ca, cb, cc, cd, ce, ao, cf, cg, ch int64
	var ci, cj, ck, L, cl, cm, ap, aq, cn, ar, co, cp, cq, cr, cs, ct int64
	var j, as, at, cu, cv, cw, cx, cy, cz, au, cA, cB, av, aw, cC, cD int64
	var cE, cF, cG, cH, q, ax, cI, cJ, cK, cL, k, cM, N, ay, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, r, c2, l int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, az, O int64
	var dh, aA, di, dj, aB, A, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, aC, aD, aE, dL, dM, dN, aF, aG, dO, aH, P, aI, dP, dQ, dR float64
	var aJ, aK, dS, dT, dU, aL, dV, s, dW, dX, aM, dY, t, u, dZ, d0 float64
	var d1, B float64
	_, _ = a7, be
	aN = m.G0
	b = aN - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+1120)) < 131073 {
		goto s
	}
	Fn8678(m, b+1120)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
s:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = d + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(n)+176)))
	dK = *(*float64)(unsafe.Add(a, uint32(n)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	Fn9876(m, b+944, b+816, b+800, b+784, b+768)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aj+-1) {
		goto C
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	aE = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aE
	am = int64(*(*uint8)(unsafe.Add(a, uint32(n)+112)))
	dL = *(*float64)(unsafe.Add(a, uint32(n)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dL
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
	Fn9870(m, b+1088, b+704, b+688, b+672)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aE
	an = int64(*(*uint8)(unsafe.Add(a, uint32(n)+112)))
	dM = *(*float64)(unsafe.Add(a, uint32(n)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dM
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	Fn9870(m, b+1040, b+656, b+640, b+624)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 0
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	Fn10157(m, b+1072, b+608, 466568, 4215264)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if aW != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aX = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dN))))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aX)
E:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ao+-1) {
		goto F
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto i
	}
j:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4691788189289938944
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4691759189670756352
k:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cn
	Q = 0
	ar = aq & 4294967295
	if ar != 7 {
		w = Q
		goto l
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	p = base.I32_trunc_sat_f64_u(dP)
	R = d + p
	v = int32(*(*uint16)(unsafe.Add(a, uint32(R)+6)))
	if v == 0 {
		w = p
		goto l
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	a5 = Fn9094(m, b+512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		w = p
		goto l
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a8+a9+v*24)+22)))
	if ba == 0 {
		goto G
	}
	w = p
l:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	Fn8826(m, b+3184, b+496)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ct
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bc = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dQ))))
	C = bc
	S = Q
	D = w
	x = 65536
H:
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	if C == 0 {
		goto I
	}
	T = d + D
	f = 0
	g = S + d + 9
	E = d
J:
	if x != 65536 {
		goto K
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	F = d + base.I32_trunc_sat_f64_u(dR)
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bj) <= uint32(f) {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bk) <= uint32(f) {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(E+bl)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = j
n:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cv
M:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if x == bo {
		goto f
	}
	if ar != 7 {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	if bp == bi {
		goto f
	}
N:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cz
	Fn9434(m, b+864, b+480, b+464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(au+-1) {
		goto O
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto f
	}
b:
	ah = f + 1
	if C != ah {
		f = ah
		g = g + 12
		E = E + 8
		goto J
	}
I:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bT == 0 {
		goto P
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 3200
	return
a:
	return
t:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto Q
	}
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b4
	Fn10004(m, l0, b+736, b+720)
	a = m.M
	goto e
C:
	if aj == 0 {
		goto u
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	aR = Fn10003(m, b+752)
	a = m.M
	if aR == 0 {
		goto u
	}
	goto t
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
D:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	Fn9872(m, b+1056, b+592)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto E
i:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	Fn10157(m, b+1008, b+560, 466568, 4215336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if a1 != 72 {
		goto R
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a2 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dO))))
	P = base.F64_convert_i32_u(a2)
S:
	aI = float64(0)
	if base.F64_gt(P, aI)|base.F64_lt(P, aI) == 1 {
		goto j
	}
	goto k
F:
	if ao == 0 {
		goto i
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	aZ = Fn10003(m, b+576)
	a = m.M
	if aZ != 0 {
		goto j
	}
	goto i
T:
	if L == 0 {
		goto k
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	a4 = Fn10003(m, b+528)
	a = m.M
	if a4 == 0 {
		goto k
	}
	goto j
R:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ck
	Fn9872(m, b+3184, b+544)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	L = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = aH
	if 1 < uint64(L+-1) {
		goto T
	}
	P = aH
	goto S
G:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = *(*int32)(unsafe.Add(a, uint32(bf+bg+v*24)+8))
	C = bd
	S = bh + 8
	D = p
	x = v
	goto H
d:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	Fn9558(m, b+3184, b+80, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dD
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto U
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto e
m:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = at
	goto n
K:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bm&4 == 0 {
		goto b
	}
	as = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if as == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bn)
	goto M
L:
	if j&4398046511104 != 0 {
		U = b + 3184
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	bs = Fn10129(m, b+432, 466424, 5)
	a = m.M
	if bs != 0 {
		goto v
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	bt = Fn10129(m, b+416, 466440, 5)
	a = m.M
	if bt != 0 {
		goto v
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	bu = Fn10129(m, b+400, 466456, 5)
	a = m.M
	if bu == 0 {
		goto b
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if G == 72 {
		goto V
	}
	if G != 7 {
		goto W
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if D != base.I32_trunc_sat_f64_u(dS) {
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if x != bv {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if bw != base.I32_trunc_sat_f64_u(dT) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+984))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bx != by {
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bz&1 != 0 {
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	o = b + 3184
	bA = m.G0
	e = bA - 48
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = *(*float64)(unsafe.Add(a, uint32(b+336)))
	W = V + base.I32_trunc_sat_f64_u(dU)
	bB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	H = V + bB
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(W)+6)))
	if bC != 0 {
		goto X
	}
	X = H + f*20
	aL = *(*float64)(unsafe.Add(a, uint32(X)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if q != 58 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = q
	ax = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	Fn10127(m, e+32, e)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = cJ
w:
	m.G0 = e + 48
g:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	r = c1
	t = dY
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if ac != 72 {
		goto Z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if c2 != 1 {
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto y
	}
	i = base.I32_trunc_sat_f64_u(u)
aa:
	if 2147483646 < uint32(i) {
		goto z
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto z
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ae = base.I32_trunc_sat_f64_u(dZ)
	J = d + ae
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bK) <= uint32(i) {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bL) <= uint32(i) {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bM+i<<3)))
	if l == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(l) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = l
q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dh
	if base.I32_wrap_i64(O) != 0 {
		aB = O
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ae)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	di = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	Fn9424(m, b+960, b+160, i)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	aB = dj
ac:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	A = aB
	B = d1
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = r
	if r != 1 {
		goto ae
	}
	if A != 1 {
		goto d
	}
	if base.F64_ne(t, B) != 0 {
		goto d
	}
	goto b
O:
	if au == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cB
	br = Fn10003(m, b+448)
	a = m.M
	if br == 0 {
		goto b
	}
	goto f
c:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn9878(m, b+3184, b+320, b+304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto g
W:
	if G&-129 != 67 {
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cS != 1 {
		goto c
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	Fn9060(m, b+3184, b+288, b+272)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
V:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cL != 1 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto A
	}
	h = base.I32_trunc_sat_f64_u(s)
af:
	if 2147483646 < uint32(h) {
		goto B
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto B
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aa = base.I32_trunc_sat_f64_u(dW)
	I = d + aa
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bD) <= uint32(h) {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(bE) <= uint32(h) {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bF+h<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	r = 1
	t = base.F64_reinterpret_i64(k)
	goto x
X:
	Y = f << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(H+f+Y&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cK
	dV = *(*float64)(unsafe.Add(a, uint32(H+Y+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = dV
	goto w
Y:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(o))) = aL
	goto w
A:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ah
	}
	Z = 0
ai:
	h = Z
	goto af
ah:
	Z = -1
	goto ai
B:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cR
	Fn9878(m, b+3184, b+384, b+368)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aa)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cN
	Fn9424(m, b+3184, b+352, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto g
ag:
	if k&4398046511104 == 0 {
		goto aj
	}
	ab = b + 3184
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	N = cM
	aM = dX
ak:
	if base.I32_wrap_i64(N) != 0 {
		r = N
		t = aM
		goto x
	}
	goto h
aj:
	N = int64(uint64(k)>>43) & 255
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ak
p:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = az
	goto q
r:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	A = dg
	B = d0
	goto ad
o:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	Fn9878(m, b+3184, b+224, b+208)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto r
Z:
	if ac&-129 != 67 {
		goto o
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if c7 != 1 {
		goto o
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = db
	Fn9060(m, b+3184, b+256, b+240)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto r
y:
	if base.F64_gt(u, float64(0)) != 0 {
		goto al
	}
	ad = 0
am:
	i = ad
	goto aa
al:
	ad = -1
	goto am
z:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	Fn9878(m, b+3184, b+192, b+176)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto r
ab:
	if l&4398046511104 != 0 {
		af = b + 3184
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto q
ae:
	ag = base.I32_wrap_i64(A)
	K = base.I32_wrap_i64(r)
	if K&-129 != 67 {
		goto an
	}
	if ag&-129 == 67 {
		goto ao
	}
an:
	if K != ag {
		goto d
	}
	if K != 4 {
		goto ap
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dn
	bR = Fn10146(m, b+144, b+128)
	a = m.M
	if bR != 0 {
		goto d
	}
	goto b
ap:
	if base.I32_trunc_sat_f64_u(t) != base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
ao:
	do = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	bS = Fn10130(m, b+112, b+96)
	a = m.M
	if bS != 0 {
		goto b
	}
	goto d
P:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto e
U:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto e
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, bl, f, j, c, bm, bn, bo, x, bp, bq, br, bs int32
	var bt, bu, bv, y, z, bw, bx, by, bz, A, B, bA, bB, bC, bD, bE int32
	var C, D, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, E, F, bP, bQ int32
	var bR, bS, bT, G, H, bU, bV, bW, bX, bY, I, J, bZ, b0, b1, b2 int32
	var K, b3, b4, b5, L, b6, b7, b8, b9, ca, cb, cc, N, cd, s, t int32
	var O, u, e, P, ce, cf, cg, ch, ci, cj, Q, ck, cl, cm, k, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, R, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var d, cQ, cR, S, cS, cT, T, cU, cV, cW, cX, cY, cZ, l, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, U, c8, c9, V, W, da, db, X, Y, dc int64
	var dd, Z, aa, de, df, ab, ac, dg, dh, ad, ae, di, dj, af, dk, dl int64
	var ag, ah, ai, aj, dm, dn, do, dp, dq, dr, ak, al, n, ds, dt, du int64
	var dv, dw, dx, dy, dz, am, dA, dB, an, ao, dC, dD, ap, aq, dE, dF int64
	var ar, as, dG, dH, at, au, dI, dJ, av, aw, dK, dL, ax, ay, dM, dN int64
	var az, aA, dO, dP, aB, aC, dQ, dR, aD, aE, dS, dT, aF, aG, dU, dV int64
	var aH, aI, dW, dX, aJ, dY, dZ, d0, d1, d2, d3, o, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, aK, aL, ee, aM, ef, eg, aN, aO, g, eh int64
	var ei, ej, ek, h, aP, aQ, el, em, en, eo, ep, aR, aS, eq, aT, er int64
	var v, w, aU, es, aV, aW, p, et, eu, ev, ew, ex, ey, ez, eA, aX int64
	var eB, eC, aY, aZ, eD, eE, a0, a1, a2, eF, eG, a3, eH, eI, a4, eJ int64
	var eK, eL, eM, eN, eO, a5, a6, q, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, a7, a8, a9, ba, bb, bc, bd, i, be int64
	var e4, e5, e6, e7, e8, e9, fa, fb, r, fc, fd, fe, ff, fg, fh, fi int64
	var fj, bf int64
	var fk, fl, fm, bg, bh, fn float64
	bi = m.G0
	b = bi - 4432
	m.G0 = b
	if 33030144 <= uint32(b+2320) {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+2320)) < 131073 {
		goto j
	}
	Fn8678(m, b+2320)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cR
	Fn10157(m, b+2304, b+1600, 139696, 4773264)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if f|128 != 195 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	c = j + base.I32_trunc_sat_f64_u(fk)
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bm + -2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	case 9:
		goto u
	case 10:
		goto v
	}
b:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eY
	Fn10157(m, b+2272, b+96, 139696, 4774488)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if eZ&4294967167 != 67 {
		goto w
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e1
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4693594068419084288
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4681425292198150144
	R = b + 4416
	Fn10143(m, R, 3, b+1616)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bb
	bc = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bd
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn9118(m, R, b+64, b+48, b+32, b+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b))) = e5
	Fn10015(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	Fn10017(m, 42, 96824)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	m.G0 = b + 4432
	return
y:
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	Fn10157(m, b+2256, b+320, 97168, 4773480)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = r
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ff
	Fn9870(m, b+2240, b+304, b+288, b+272)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if cN == 0 {
		goto x
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fj
	Fn9166(m, b+2224, b+256, 97168, b+240, 4773552, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto c
z:
	Fn10017(m, 42, 96824)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eO
	Fn10157(m, b+4416, b+800, 3152, 4774056)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a6
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = q
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a5
	Fn9870(m, b+4416, b+784, b+768, b+752)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eS
	cE = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if cE == 0 {
		goto z
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eW
	Fn9166(m, b+4416, b+736, 3152, b+720, 4774128, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
A:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a3
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eI
	a4 = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	cB = Fn10130(m, b+832, b+816)
	a = m.M
	if cB == 0 {
		goto b
	}
	goto l
B:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cy == 0 {
		goto C
	}
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a2
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a1
	Fn9166(m, b+2272, b+1152, 619704, b+1136, 4774416, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
D:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aZ
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eE
	a0 = 4693387085355155456
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	cx = Fn10130(m, b+352, b+336)
	a = m.M
	if cx != 0 {
		goto y
	}
	goto b
E:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aX
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eC
	aY = 4683243884430491648
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	cw = Fn10130(m, b+992, b+976)
	a = m.M
	if cw == 0 {
		goto b
	}
	goto c
F:
	Fn10017(m, 42, 96824)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aI
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dX
	aJ = 4683239486383980544
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	b7 = Fn10130(m, b+704, b+688)
	a = m.M
	if b7 == 0 {
		goto b
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d3
	Fn10157(m, b+2256, b+672, 97168, 4773624)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = o
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d7
	Fn9870(m, b+2240, b+656, b+640, b+624)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if ca == 0 {
		goto G
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eb
	Fn9166(m, b+2224, b+608, 97168, b+592, 4773696, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ed
	Fn10157(m, b+2288, b+576, 142104, 4773768)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aL
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ee
	N = 0
	aM = aL & 4294967295
	if aM == 72 {
		s = N
		goto J
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eg
	Fn9115(m, b+4416, b+560)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	Fn10116(m, b+544)
	a = m.M
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	s = base.I32_trunc_sat_f64_u(fl)
J:
	t = j + s
	fm = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	O = base.I32_trunc_sat_f64_u(fm)
	u = j + O
	e = N
m:
	if aM != 72 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P <= e {
		goto d
	}
	if uint32(P) <= uint32(e) {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ce) <= uint32(e) {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+cf+e<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = g
f:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aS
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eq
	if base.I32_wrap_i64(aS) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(O)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	er = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = er
	Fn9424(m, b+2208, b+480, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
M:
	k = e + 1
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	Fn10157(m, b+4416, b+464, 97168, 4773840)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aU
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = es
	if base.I32_wrap_i64(aU) != 7 {
		goto N
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.I32_trunc_sat_f64_u(fn) == 0 {
		e = k
		goto m
	}
N:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	Fn10157(m, b+2192, b+448, 97168, 4773912)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = p
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ew
	Fn9870(m, b+2176, b+432, b+416, b+400)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	if cq == 0 {
		goto O
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eA
	Fn9166(m, b+4416, b+384, 97168, b+368, 4773984, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = k
	goto m
v:
	if f != 195 {
		goto P
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = b4
Q:
	if L != 112 {
		goto b
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aG
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dV
	aH = 4693593930980130816
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aG
	b6 = Fn10130(m, b+1584, b+1568)
	a = m.M
	if b6 == 0 {
		goto b
	}
	goto c
p:
	if f != 195 {
		goto R
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = b1
S:
	if K != 103 {
		goto b
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aE
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dT
	aF = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aE
	b3 = Fn10130(m, b+1552, b+1536)
	a = m.M
	if b3 == 0 {
		goto b
	}
	goto c
s:
	if f != 195 {
		goto T
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	I = bX
U:
	J = I & 65535
	if J == 108 {
		goto V
	}
	if J != 116 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aA
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dP
	aB = 4693414504426373120
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aA
	bZ = Fn10130(m, b+1488, b+1472)
	a = m.M
	if bZ == 0 {
		goto b
	}
	goto c
t:
	if f != 195 {
		goto W
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = bS
X:
	H = G & 65535
	switch H + -111 {
	case 0:
		goto Y
	case 1, 2, 3:
		goto b
	case 4:
		goto Z
	default:
	}
	if H != 100 {
		goto b
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ay
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dN
	az = 4693550294112403456
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ay
	bW = Fn10130(m, b+1456, b+1440)
	a = m.M
	if bW == 0 {
		goto b
	}
	goto c
u:
	if f != 195 {
		goto aa
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = bN
ab:
	F = E & 65535
	if F == 117 {
		goto ac
	}
	if F != 109 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ao
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dD
	ap = 4693591525798445056
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ao
	bP = Fn10130(m, b+1296, b+1280)
	a = m.M
	if bP == 0 {
		goto b
	}
	goto c
o:
	if f != 195 {
		goto ad
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = bD
ae:
	D = C & 65535
	if D == 102 {
		goto af
	}
	if D != 116 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ae
	di = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dj
	af = 4683241685407236096
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	bF = Fn10130(m, b+1232, b+1216)
	a = m.M
	if bF == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dl
	Fn10157(m, b+4416, b+1200, 619704, 4774200)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ai
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ag
	bH = Fn10154(m, b+1184, b+1168)
	a = m.M
	if bH != 0 {
		goto B
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dr
	Fn10157(m, b+4416, b+1120, 619704, 4774272)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = al
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = n
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ak
	Fn9870(m, b+4416, b+1104, b+1088, b+1072)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dv
	bK = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if bK == 0 {
		goto H
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	Fn9166(m, b+4416, b+1056, 619704, b+1040, 4774344, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
q:
	if f != 195 {
		goto ag
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = by
ah:
	B = A & 65535
	switch B + -115 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2, 3:
		goto b
	case 4:
		goto E
	default:
	}
	if B != 108 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aa
	de = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = df
	ab = 4683786218540892160
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	bB = Fn10130(m, b+960, b+944)
	a = m.M
	if bB == 0 {
		goto b
	}
	goto c
r:
	if f != 195 {
		goto ak
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = bu
al:
	z = y & 65535
	switch z + -98 {
	case 0:
		goto D
	case 1, 2, 3:
		goto b
	case 4:
		goto am
	default:
	}
	switch z + -114 {
	case 0:
		goto A
	case 1:
		goto I
	default:
		goto b
	}
n:
	if f != 195 {
		goto an
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = bn
ao:
	if x != 105 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = S
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	T = 4683238936628166656
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	bp = Fn10130(m, b+224, b+208)
	a = m.M
	if bp == 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cZ
	Fn10157(m, b+2256, b+192, 97168, 4773336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = l
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	Fn9870(m, b+2240, b+176, b+160, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if bs == 0 {
		goto F
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn9166(m, b+2224, b+128, 97168, b+112, 4773408, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
an:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = bo
	goto ao
ak:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = bv
	goto al
am:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = U
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c9
	V = 4687011086145159168
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	bw = Fn10130(m, b+896, b+880)
	a = m.M
	if bw != 0 {
		goto c
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = W
	da = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = db
	X = 4687010536389345280
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	bx = Fn10130(m, b+864, b+848)
	a = m.M
	if bx == 0 {
		goto b
	}
	goto c
ag:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = bz
	goto ah
ai:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ac
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dh
	ad = 4688349878990929920
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	bC = Fn10130(m, b+1024, b+1008)
	a = m.M
	if bC == 0 {
		goto b
	}
	goto c
aj:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Y
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dd
	Z = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	bA = Fn10130(m, b+928, b+912)
	a = m.M
	if bA != 0 {
		goto l
	}
	goto b
ad:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	C = bE
	goto ae
af:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = am
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dB
	an = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	bM = Fn10130(m, b+1264, b+1248)
	a = m.M
	if bM == 0 {
		goto b
	}
	goto c
aa:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = bO
	goto ab
ac:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aq
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dF
	ar = 4693593793541177344
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	bQ = Fn10130(m, b+1360, b+1344)
	a = m.M
	if bQ != 0 {
		goto c
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = as
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dH
	at = 4693533182962696192
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = as
	bR = Fn10130(m, b+1328, b+1312)
	a = m.M
	if bR == 0 {
		goto b
	}
	goto c
W:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = bT
	goto X
Y:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aw
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dL
	ax = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aw
	bV = Fn10130(m, b+1424, b+1408)
	a = m.M
	if bV == 0 {
		goto b
	}
	goto c
Z:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = au
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dJ
	av = 4693408869429280768
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = au
	bU = Fn10130(m, b+1392, b+1376)
	a = m.M
	if bU == 0 {
		goto b
	}
	goto c
T:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = bY
	goto U
V:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aC
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dR
	aD = 4693418558875500544
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aC
	b0 = Fn10130(m, b+1520, b+1504)
	a = m.M
	if b0 == 0 {
		goto b
	}
	goto c
R:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	K = b2
	goto S
P:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	L = b5
	goto Q
O:
	Fn10017(m, 42, 96824)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aR
	goto f
d:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if en != 0 {
		goto ap
	}
	if s == 0 {
		goto c
	}
ap:
	Fn10117(m)
	a = m.M
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ep
	Fn9116(m, b+4416, b+496)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
K:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ei
	Fn9207(m, b+4416, b+528)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ek
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ch) < 3 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ci) <= 2 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+cj)+16))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h
i:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(aQ+-1) {
		goto ar
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		k = e
		goto g
	}
	goto d
L:
	if g&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
h:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aP
	goto i
aq:
	if h&4398046511104 != 0 {
		Q = b + 1744
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
ar:
	if aQ == 0 {
		k = e
		goto g
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = em
	ck = Fn10003(m, b+512)
	a = m.M
	if ck == 0 {
		k = e
		goto g
	}
	goto d
C:
	Fn10017(m, 42, 96824)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	Fn9072(m, b+4416, b+80)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var bl, a, bm, bn, bo, bp, bq, br, z, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, A, bS, bT, bU, bV, bW, bX, i, j, B, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, k, C, n, d, D, cb int32
	var cc, E, cd, o, ce, cf, cg, F, G, ch, ci, h, e, cj, ck, cl int32
	var H, p, cm, cn, co, I, cp, cq, cr, cs, J, ct, cu, cv, cw, cx int32
	var cy, K, q, cz, cA, cB, cC, cD, cE int32
	var c, cF, cG, cH, cI, cJ, cK, L, cL, cM, N, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, O, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, P, da, db, dc, dd, Q, R, S, T, de, df, U, V int64
	var dg, dh, W, X, di, dj, dk, dl, Y, dm, dn, do, dp, Z, aa, ab int64
	var ac, dq, dr, ad, ds, dt, du, dv, l, ae, dw, dx, af, dy, dz, dA int64
	var dB, ag, dC, ah, ai, aj, ak, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, al, dT, dU, dV, dW, dX, dY, dZ, am int64
	var an, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, r, s, ao int64
	var ap, ec, ed, aq, ar, as, at, ee, ef, eg, eh, au, ei, ej, ek, el int64
	var t, av, aw, ax, em, en, ay, az, f, eo, ep, g, aA, aB, eq, er int64
	var aC, aD, es, aE, et, eu, ev, u, v, aF, aG, ew, ex, ey, ez, w int64
	var eA, aH, eB, eC, eD, eE, eF, eG, eH, eI, aI, aJ, eJ, eK, eL, eM int64
	var eN, eO, aK, aL, eP, eQ, eR, eS, eT, eU, eV, eW, eX, x, y, aM int64
	var aN, eY, eZ, aO, aP, aQ, aR, e0, e1, e2, e3, aS, aT, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aU, aV, aW, aX, fi int64
	var fj, fk, fl, aY int64
	var aZ, a0, fm, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, fn float64
	var bd, be, fo, fp, bf, bg, bh, bi, fq, bj, bk float64
	bl = m.G0
	a = bl - 3920
	m.G0 = a
	if 33030144 <= uint32(a+1872) {
		goto p
	}
	bm = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bm-(a+1872)) < 131073 {
		goto p
	}
	Fn8678(m, a+1872)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	cF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cG
	Fn10157(m, a+1856, a+1456, 105264, 4059312)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cK
	Fn9881(m, a+1632, a+1440, a+1424)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if 1 < uint64(L+-1) {
		goto w
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto q
	}
c:
	dc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dd
	Fn10157(m, a+1584, a+1200, 214592, 4059744)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = Q
	Fn10157(m, a+1584, a+1184, 368, 4059816)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = S
	bD = Fn10129(m, a+1168, 111704, 4)
	b = m.M
	if bD == 0 {
		goto d
	}
	de = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = df
	Fn10157(m, a+1584, a+1152, 268120, 4059888)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = U
r:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = dh
	Fn10157(m, a+1584, a+1136, 430584, 4060032)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = W
	Fn10157(m, a+1792, a+1120, 103912, 4060104)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dl
	Fn9881(m, a+1568, a+1104, a+1088)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if 1 < uint64(Y+-1) {
		goto x
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto s
	}
g:
	du = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dv
	Fn10157(m, a+1584, a+976, 317016, 4059960)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = l
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = l
	if 1 < uint64(l+-1) {
		goto y
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto r
	}
e:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if 1 < uint64(af+-1) {
		goto z
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto t
	}
d:
	ea = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eb
	Fn10157(m, a+1584, a+688, 268120, 4060608)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	Fn10157(m, a+1584, a+672, 433120, 4060680)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ao
	ec = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ed
	Fn10157(m, a+1584, a+656, 214592, 4060752)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aq
	Fn10157(m, a+1584, a+640, 368, 4060824)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = at
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = as
	Fn9870(m, a+1696, a+624, a+608, a+592)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if 1 < uint64(au+-1) {
		goto A
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto u
	}
b:
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(b, uint32(l0))) = aY
	m.G0 = a + 3920
	return
a:
	return
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(l1)
	br = *(*int32)(unsafe.Add(b, _consts[1]))
	z = br + l1
	N = int64(*(*uint8)(unsafe.Add(b, uint32(z)+16)))
	fm = *(*float64)(unsafe.Add(b, uint32(z)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = fm
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = N
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cN
	Fn10157(m, a+1808, a+1392, 220568, 4059384)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cR
	Fn10157(m, a+1776, a+1376, 214592, 4059456)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cT
	Fn10157(m, a+1760, a+1360, 368, 4059528)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cZ
	Fn9870(m, a+1616, a+1344, a+1328, a+1312)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(O+-1) {
		goto B
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto v
	}
	goto c
w:
	if L == 0 {
		goto c
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cM
	bq = Fn10003(m, a+1408)
	b = m.M
	if bq == 0 {
		goto c
	}
	goto q
v:
	c2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c3
	Fn10157(m, a+1840, a+1280, 428544, 4059600)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c5
	Fn10157(m, a+1824, a+1264, 105288, 4059672)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c9
	Fn9881(m, a+1600, a+1248, a+1232)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(P+-1) {
		goto C
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto c
	}
	goto b
B:
	if O == 0 {
		goto c
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c1
	bw = Fn10003(m, a+1296)
	b = m.M
	if bw == 0 {
		goto c
	}
	goto v
C:
	if P == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = db
	bA = Fn10003(m, a+1216)
	b = m.M
	if bA == 0 {
		goto b
	}
	goto c
s:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dp
	Fn10157(m, a+1584, a+1056, 430584, 4060176)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = Z
	Fn10157(m, a+1584, a+1040, 97816, 4060248)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ab
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dr
	Fn9881(m, a+1552, a+1024, a+1008)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if 1 < uint64(ad+-1) {
		goto D
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto g
	}
	goto e
x:
	if Y == 0 {
		goto g
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dn
	bI = Fn10003(m, a+1072)
	b = m.M
	if bI == 0 {
		goto g
	}
	goto s
D:
	if ad == 0 {
		goto e
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dt
	bM = Fn10003(m, a+992)
	b = m.M
	if bM == 0 {
		goto e
	}
	goto g
y:
	if l == 0 {
		goto e
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dx
	bO = Fn10003(m, a+960)
	b = m.M
	if bO != 0 {
		goto r
	}
	goto e
t:
	dA = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dB
	Fn10157(m, a+1584, a+928, 455176, 4060320)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ag
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dC
	if base.I32_wrap_i64(ag) != 72 {
		goto E
	}
	bR = 0
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	fn = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	bS = *(*int32)(unsafe.Add(b, uint32(A+base.I32_trunc_sat_f64_u(fn))+12))
	if bS == bR {
		goto F
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ah
	Fn10157(m, a+1584, a+832, 111680, 4060392)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aj
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dE
	Fn10157(m, a+1712, a+816, 430584, 4060464)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dK
	Fn9870(m, a+1584, a+800, a+784, a+768)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dM
G:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dZ
	goto d
z:
	if af == 0 {
		goto d
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dz
	bP = Fn10003(m, a+944)
	b = m.M
	if bP == 0 {
		goto d
	}
	goto t
E:
	am = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = am
	Fn10157(m, a+1664, a+912, 111680, 6229248)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d1
	Fn10157(m, a+1648, a+896, 430584, 6229320)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d7
	Fn9870(m, a+1584, a+880, a+864, a+848)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = d9
	goto d
F:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dO
	Fn10157(m, a+1584, a+752, 430584, 4060536)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dQ
	bX = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	i = Fn10049(m, bX, 72)
	b = m.M
	j = A + i
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = i + 16
	B = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = B
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dS
	Fn10109(m, i, B, a+736)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(i)
	al = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = al
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dV
	Fn9301(m, a+1584, a+720, a+704)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dX
	goto G
u:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = el
	Fn10157(m, a+1584, a+560, 431136, 4060896)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = t
	av = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = av
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = av
	ax = t & 4294967295
	if ax == 72 {
		goto H
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = en
	Fn9115(m, a+1584, a+544)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ay
	Fn10116(m, a+528)
	b = m.M
H:
	ca = 0
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	fo = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	C = base.I32_trunc_sat_f64_u(fo)
	n = k + C
	d = ca
h:
	if ax != 72 {
		goto I
	}
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	if D <= d {
		goto j
	}
	if uint32(D) <= uint32(d) {
		goto k
	}
	cb = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(cb) <= uint32(d) {
		goto k
	}
	cc = *(*int32)(unsafe.Add(b, uint32(n)+4))
	f = *(*int64)(unsafe.Add(b, uint32(k+cc+d<<3)))
	if f == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(f) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f
l:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aD
	es = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = es
	if base.I32_wrap_i64(aD) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(C)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aE
	et = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = et
	Fn9424(m, a+1584, a+480, d)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ev
K:
	h = a + 1776
	e = d + 1
m:
	u = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = u
	v = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	Fn10157(m, a+1584, a+464, 268120, 4060968)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aF
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ex
	Fn10157(m, a+1728, a+448, 430584, 4061040)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ez
	Fn10157(m, a+1584, a+432, 268120, 4061112)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = w
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eA
	bh = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if aH != 1 {
		goto L
	}
	if w != 1 {
		goto f
	}
	if base.F64_eq(bh, bi) != 0 {
		d = e
		goto h
	}
f:
	co = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if co == 0 {
		goto M
	}
	aI = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aI
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aJ
	eJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	eK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eJ
	I = 1
	Fn9166(m, a+1584, a+352, 455200, a+336, 4061184, I)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eO
	Fn10157(m, a+1584, a+320, 211112, 4061256)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aK
	eP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eQ
	Fn9881(m, a+1584, a+304, a+288)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	J = I
N:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if eR != 0 {
		goto O
	}
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	if base.I32_trunc_sat_f64_u(fq) == 0 {
		goto P
	}
O:
	Fn10117(m)
	b = m.M
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eT
	Fn9116(m, a+1584, a+272)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
P:
	if J != 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eX
	Fn10157(m, a+1584, a+256, 268120, 4061328)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = x
	Fn10157(m, a+1584, a+240, 433120, 4061400)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aM
	eY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eZ
	Fn10157(m, a+1584, a+224, 214592, 4061472)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aO
	Fn10157(m, a+1584, a+208, 368, 4061544)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aR
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aQ
	Fn9870(m, a+1472, a+192, a+176, a+160)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	bk = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if aT != 1 {
		goto Q
	}
	if aS != 1 {
		goto b
	}
	if base.F64_eq(bj, bk) != 0 {
		goto i
	}
	goto b
A:
	if au == 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ej
	b7 = Fn10003(m, a+576)
	b = m.M
	if b7 == 0 {
		goto b
	}
	goto u
j:
	J = 0
	goto N
k:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aC
	goto l
I:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ep
	Fn9207(m, a+1680, a+512)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	o = k + base.I32_trunc_sat_f64_u(fp)
	ce = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(ce) < 3 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(cf) <= 2 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(b, uint32(o)+4))
	g = *(*int64)(unsafe.Add(b, uint32(k+cg)+16))
	if g == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(g) {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = g
o:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if 1 < uint64(aB+-1) {
		goto S
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto j
	}
	h = a + 1680
	e = d
	goto m
J:
	if f&4398046511104 != 0 {
		E = a + 1584
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto l
n:
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aA
	goto o
R:
	if g&4398046511104 != 0 {
		F = a + 1504
		*(*int64)(unsafe.Add(b, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto o
S:
	G = a + 1680
	if aB == 0 {
		h = G
		e = d
		goto m
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = er
	ch = Fn10003(m, a+496)
	b = m.M
	if ch != 0 {
		goto j
	}
	h = G
	e = d
	goto m
L:
	H = base.I32_wrap_i64(w)
	p = base.I32_wrap_i64(aH)
	if p&-129 != 67 {
		goto T
	}
	if H&-129 == 67 {
		goto U
	}
T:
	if p != H {
		goto f
	}
	if p != 4 {
		goto V
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eE
	cm = Fn10146(m, a+416, a+400)
	b = m.M
	if cm == 0 {
		d = e
		goto h
	}
	goto f
U:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eI
	cn = Fn10130(m, a+384, a+368)
	b = m.M
	if cn != 0 {
		d = e
		goto h
	}
	goto f
V:
	if base.I32_trunc_sat_f64_u(bh) == base.I32_trunc_sat_f64_u(bi) {
		d = e
		goto h
	}
	goto f
M:
	Fn10017(m, 42, 96824)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fc = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fd
	Fn10157(m, a+1584, a+80, 430656, 4061616)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fh
	Fn10157(m, a+1584, a+64, 214592, 4061688)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aU
	Fn10157(m, a+1584, a+48, 368, 4061760)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aX
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aW
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a))) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fl
	Fn9873(m, a+1584, a+32, a+16, a)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
Q:
	K = base.I32_wrap_i64(aS)
	q = base.I32_wrap_i64(aT)
	if q&-129 != 67 {
		goto W
	}
	if K&-129 == 67 {
		goto X
	}
W:
	if q != K {
		goto b
	}
	if q != 4 {
		goto Y
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e7
	cz = Fn10146(m, a+144, a+128)
	b = m.M
	if cz == 0 {
		goto i
	}
	goto b
X:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fb
	cA = Fn10130(m, a+112, a+96)
	b = m.M
	if cA == 0 {
		goto b
	}
	goto i
Y:
	if base.I32_trunc_sat_f64_u(bj) == base.I32_trunc_sat_f64_u(bk) {
		goto i
	}
	goto b
	goto b
}
func Fn3895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bl, a, bm, bn, h, d, bo, bp, S, T, i, bq, U, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, A, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, e, bP, bQ, bR, bS, bT, bU, bV, bW, B int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd int32
	var c, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, j, C, V, co, cp int64
	var cq, k, cr, cs, ct, cu, cv, cw, cx, cy, D, cz, cA, cB, cC, cD int64
	var W, X, cE, cF, Y, Z, aa, ab, ac, ad, cG, cH, ae, af, E, cI int64
	var cJ, ag, cK, cL, ah, ai, aj, ak, cM, cN, cO, cP, cQ, cR, al, am int64
	var an, ao, cS, cT, cU, cV, cW, cX, ap, aq, cY, cZ, c0, c1, c2, l int64
	var n, c3, c4, c5, o, c6, ar, as, c7, c8, c9, da, F, at, db, dc int64
	var au, dd, de, av, aw, ax, ay, df, dg, dh, di, dj, dk, az, aA, aB int64
	var aC, dl, dm, dn, do, dp, dq, dr, ds, aD, aE, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, p, dD, dE, dF, dG, aF, f, dH, dI, dJ, q int64
	var dK, aG, dL, dM, aH, dN, dO, aI, aJ, aK, aL, dP, dQ, dR, dS, dT int64
	var dU, aM, aN, aO, aP, dV, dW, dX, dY, dZ, d0, d1, d2, aQ, aR, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, r, ed, ee, ef, eg, aS, g int64
	var eh, ei, ej, s, ek, aT, el, em, aU, en, eo, aV, aW, G, H, ep int64
	var eq, er, es, et, eu, ev, ew, aX, aY, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, aZ, a0, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, t int64
	var eR, eS, eT, eU, I, eV, u, J, eW, eX, eY, eZ, a1, a2, e0, e1 int64
	var a3, a4, e2, e3, a5, e4, e5, v, e6, e7, e8, a6, a7, e9, fa, fb int64
	var fc, fd, fe, ff, fg int64
	var fh, w, fi, K, L, fj, N, a8, fk, fl, fm, a9, fn, ba, bb, fo float64
	var O, P, fp, fq, fr, bc, bd, be, x, fs, ft, bf, bg, bh, y, fu float64
	var fv, bi, bj, fw, z, Q, fx, R, bk float64
	bl = m.G0
	a = bl - 4240
	m.G0 = a
	if 33030144 <= uint32(a+2176) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bm-(a+2176)) < 131073 {
		goto d
	}
	Fn8678(m, a+2176)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	d = h + l1
	ce = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1600)))
	fh = *(*float64)(unsafe.Add(b, uint32(d)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = 37
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = w
	cf = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1616)))
	fi = *(*float64)(unsafe.Add(b, uint32(d)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = cf
	Fn9120(m, a+2096, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cl
	Fn9876(m, a+2080, a+1648, a+1632, a+1616, a+1600)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cn
	Fn10157(m, a+2064, a+1584, 430584, 5510904)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if j == 0 {
		goto B
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if j != 7 {
		C = j
		L = K
		goto e
	}
	if base.I32_trunc_sat_f64_u(K) != 0 {
		C = j
		L = K
		goto e
	}
B:
	S = 0
	T = Fn10106(m, S, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h+T))) = S
	C = 72
	L = base.F64_convert_i32_u(T)
e:
	Fn9120(m, a+2048, 2)
	b = m.M
	fj = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	i = h + base.I32_trunc_sat_f64_u(fj)
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(C)
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = L
	bq = 1
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bq)
	U = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[13])))
	if U != 0 {
		goto C
	}
	br = Fn10115(m, 740264)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(br)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = V
	co = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cq
	Fn9394(m, a+4224, a+1568, 2489136, a+1552)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
D:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = k
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = k
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cw
	Fn9876(m, a+2160, a+1536, a+1520, a+1504, a+1488)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cy
	Fn10157(m, a+4224, a+1472, 392, 5510976)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = D
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = N
	if 1 < uint64(D+-1) {
		goto E
	}
	a8 = float64(0)
	if base.F64_gt(N, a8)|base.F64_lt(N, a8) != 1 {
		goto c
	}
f:
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = a1
	a2 = 4694486940580315136
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = a2
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a1
	Fn8736(m, a+4224, a+144, a+128)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a3 = 4683233988825841664
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a4
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e3
	Fn8736(m, a+4224, a+112, a+96)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if a5 == 0 {
		goto b
	}
	if a5 != 7 {
		goto F
	}
	fx = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(fx) == 0 {
		goto b
	}
F:
	e4 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e5
	Fn10157(m, a+4224, a+80, 740328, 5511984)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = v
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = e6
	R = *(*float64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = v
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = R
	if 1 < uint64(v+-1) {
		goto G
	}
	bk = float64(0)
	if base.F64_gt(R, bk)|base.F64_lt(R, bk) != 1 {
		goto b
	}
g:
	cc = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cc == 0 {
		goto H
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fe
	Fn10004(m, l0, a+16, a)
	b = m.M
I:
	m.G0 = a + 4240
	return
a:
	return
C:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(U)
	goto D
J:
	Fn10017(m, 42, 96824)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = w
	cB = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cB
	fk = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = fk
	cC = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cD
	Fn10157(m, a+2112, a+1440, 726400, 5511120)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if W == 0 {
		goto K
	}
	if W != 7 {
		goto h
	}
	fl = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	if base.I32_trunc_sat_f64_u(fl) != 0 {
		goto h
	}
K:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = X
L:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if ac == 0 {
		goto M
	}
	if ac != 7 {
		goto i
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.I32_trunc_sat_f64_u(fm) != 0 {
		goto i
	}
M:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ad
N:
	a9 = float64(0)
	E = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if base.B2i32(E == 0) == 0 {
		goto O
	}
	l = 0
	O = a9
j:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = l
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = n
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = l
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c5
	Fn9870(m, a+4224, a+1136, a+1120, a+1104)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if o == 0 {
		goto P
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	A = base.I32_trunc_sat_f64_u(P)
	if o != 7 {
		e = A
		f = o
		x = P
		goto k
	}
	if A != 0 {
		e = A
		f = o
		x = P
		goto k
	}
P:
	c6 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c6
	fp = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = fp
	ar = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if ar == 0 {
		goto Q
	}
	if ar != 7 {
		goto l
	}
	fq = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(fq) != 0 {
		goto l
	}
Q:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = as
R:
	F = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	if F == 0 {
		goto S
	}
	if F != 7 {
		goto m
	}
	fr = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.I32_trunc_sat_f64_u(fr) != 0 {
		goto m
	}
S:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = at
T:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = p
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = p
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dG
	Fn9870(m, a+4224, a+832, a+816, a+800)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if aF == 0 {
		goto U
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	e = base.I32_trunc_sat_f64_u(be)
	f = aF
	x = be
k:
	if f != 7 {
		B = e
		g = f
		y = x
		goto n
	}
	if e != 0 {
		B = e
		g = f
		y = x
		goto n
	}
U:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = w
	dH = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dH
	fs = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = fs
	dI = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dJ
	Fn10157(m, a+4224, a+784, 723152, 5511624)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = q
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dK
	if q == 0 {
		goto V
	}
	if q != 7 {
		goto o
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	if base.I32_trunc_sat_f64_u(ft) != 0 {
		goto o
	}
V:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aG
W:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = r
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = r
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eg
	Fn9870(m, a+4224, a+528, a+512, a+496)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if aS == 0 {
		goto p
	}
	bh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	B = base.I32_trunc_sat_f64_u(bh)
	g = aS
	y = bh
n:
	if g != 7 {
		goto X
	}
	if B == 0 {
		goto p
	}
X:
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = y
	u = g
	z = y
Y:
	if u != 7 {
		J = u
		Q = z
		goto q
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		J = u
		Q = z
		goto q
	}
Z:
	J = 195
	Q = float64(740304)
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = J
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = Q
	b5 = *(*int32)(unsafe.Add(b, uint32(a)+2168))
	if b5 == 0 {
		goto J
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eZ
	Fn9166(m, a+2144, a+176, 392, a+160, 5511912, 1)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
E:
	if D == 0 {
		goto c
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cA
	bv = Fn10003(m, a+1456)
	b = m.M
	if bv != 0 {
		goto f
	}
	goto c
h:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	Fn10157(m, a+4224, a+1424, 721928, 5511192)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Y
	Fn10157(m, a+4224, a+1408, 722080, 5511264)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	goto L
i:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cH
	Fn10157(m, a+4224, a+1392, 268376, 5511336)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ae
	goto N
O:
	if E != 7 {
		goto aa
	}
	fn = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(fn) == 0 {
		l = 0
		O = a9
		goto j
	}
aa:
	if base.I32_wrap_i64(E) != 6 {
		goto ab
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cJ
	Fn8778(m, a+1824, a+1296)
	b = m.M
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if 1 < uint64(ag+-1) {
		goto ac
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto r
	}
s:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ap
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c1
	Fn9870(m, a+4224, a+1184, a+1168, a+1152)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
t:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	fo = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	l = c2
	O = fo
	goto j
ab:
	al = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = al
	Fn10157(m, a+2000, a+1376, 96720, 6292752)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ao
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = an
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cX
	Fn9876(m, a+4224, a+1360, a+1344, a+1328, a+1312)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto t
r:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ah
	Fn10157(m, a+2032, a+1264, 96720, 5511408)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ak
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aj
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cR
	Fn9876(m, a+4224, a+1248, a+1232, a+1216, a+1200)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto t
ac:
	if ag == 0 {
		goto s
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cL
	bA = Fn10003(m, a+1280)
	b = m.M
	if bA == 0 {
		goto s
	}
	goto r
p:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = w
	eh = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = eh
	fu = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = fu
	ei = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ej
	Fn10157(m, a+4224, a+480, 740288, 5511768)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = s
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ek
	if s == 0 {
		goto ad
	}
	if s != 7 {
		goto u
	}
	fv = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if base.I32_trunc_sat_f64_u(fv) != 0 {
		goto u
	}
ad:
	aT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aT
ae:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = t
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = t
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eU
	Fn9870(m, a+4224, a+224, a+208, a+192)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = I
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eV
	if I == 0 {
		goto Z
	}
	fw = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	u = I
	z = fw
	goto Y
l:
	c7 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c8
	Fn10157(m, a+2016, a+1088, 268376, 5511480)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = da
	goto R
m:
	if base.I32_wrap_i64(F) != 6 {
		goto af
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dc
	Fn8778(m, a+1792, a+992)
	b = m.M
	au = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if 1 < uint64(au+-1) {
		goto ag
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto v
	}
w:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aD
	dt = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dw
	Fn9870(m, a+4224, a+880, a+864, a+848)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dy
ah:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dA
ai:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dC
	goto T
af:
	az = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = az
	Fn10157(m, a+1920, a+1072, 96720, 6292824)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aB
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dq
	Fn9876(m, a+4224, a+1056, a+1040, a+1024, a+1008)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ds
	goto ai
v:
	av = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = av
	Fn10157(m, a+1952, a+960, 96720, 5511552)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ax
	df = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dk
	Fn9876(m, a+1984, a+944, a+928, a+912, a+896)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ah
ag:
	if au == 0 {
		goto w
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = de
	bI = Fn10003(m, a+976)
	b = m.M
	if bI == 0 {
		goto w
	}
	goto v
o:
	if base.I32_wrap_i64(q) != 6 {
		goto aj
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dM
	Fn8778(m, a+1760, a+688)
	b = m.M
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if 1 < uint64(aH+-1) {
		goto ak
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto x
	}
y:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aQ
	d3 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d6
	Fn9870(m, a+4224, a+576, a+560, a+544)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d8
al:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ea
am:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ec
	goto W
aj:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn10157(m, a+1904, a+768, 96720, 6292896)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d0
	Fn9876(m, a+4224, a+752, a+736, a+720, a+704)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d2
	goto am
x:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aI
	Fn10157(m, a+1936, a+656, 96720, 5511696)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aK
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dU
	Fn9876(m, a+1968, a+640, a+624, a+608, a+592)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto al
ak:
	if aH == 0 {
		goto y
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dO
	bQ = Fn10003(m, a+672)
	b = m.M
	if bQ == 0 {
		goto y
	}
	goto x
u:
	if base.I32_wrap_i64(s) != 6 {
		goto an
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = em
	Fn8778(m, a+1728, a+384)
	b = m.M
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if 1 < uint64(aU+-1) {
		goto ao
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto z
	}
A:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	eH = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eK
	Fn9870(m, a+4224, a+272, a+256, a+240)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eM
ap:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eO
aq:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eQ
	goto ae
an:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aX
	Fn10157(m, a+1888, a+464, 96720, 6292968)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eE
	Fn9876(m, a+4224, a+448, a+432, a+416, a+400)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eG
	goto aq
z:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aV
	Fn10157(m, a+4224, a+352, 96720, 5511840)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = G
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eq
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = G
	er = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eu
	Fn9876(m, a+4224, a+336, a+320, a+304, a+288)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ew
	goto ap
ao:
	if aU == 0 {
		goto A
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eo
	bY = Fn10003(m, a+368)
	b = m.M
	if bY == 0 {
		goto A
	}
	goto z
b:
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = a6
	a7 = 4676459347931299840
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = a7
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a6
	Fn8736(m, a+4224, a+48, a+32)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto g
G:
	if v == 0 {
		goto b
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e8
	ca = Fn10003(m, a+64)
	b = m.M
	if ca != 0 {
		goto g
	}
	goto b
H:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fg
	goto I
}
func Fn5750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bi, a, bj, bk, bl, bm, bn, bo, bp, bq, f, C, s, d, D, br int32
	var bs, E, bt, t, bu, bv, bw, F, bx, by, bz, bA, bB, bC, g, n int32
	var bD, G, u, l, bE, bF, bG, H, I, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, J, bR, K, bS, bT, bU, bV, bW, L, bX, N, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, O, e, P, Q, cq, cr int32
	var cs, ct, cu int32
	var c, R, S, T, cv, cw, cx, cy, U, V, cz, cA, cB, cC, h, cD int64
	var cE, cF, cG, i, W, X, cH, cI, cJ, cK, cL, cM, cN, Y, cO, cP int64
	var cQ, cR, cS, cT, cU, Z, aa, cV, ab, cW, cX, v, ac, ad, cY, cZ int64
	var ae, af, w, ag, p, j, x, ah, c0, c1, ai, c2, c3, c4, c5, c6 int64
	var c7, aj, ak, c8, c9, da, db, al, am, dc, dd, de, df, an, ao, dg int64
	var dh, di, dj, ap, aq, dk, ar, dl, dm, dn, k, as, at, do, au, dp int64
	var dq, dr, y, ds, dt, av, du, dv, dw, dx, dy, dz, z, A, aw, ax int64
	var dA, dB, o, ay, az, aA, aB, dC, dD, dE, dF, dG, q, dH, dI, dJ int64
	var dK, dL, dM, dN, aC, dO, dP, aD, aE, aF, dQ, dR, dS, dT, dU, aG int64
	var aH, dV, dW, dX, dY, dZ, d0, r, d1, d2, d3, d4, d5, aI, d6, d7 int64
	var d8, d9, aJ, ea, eb, aK, aL, aM, aN, ec, ed, aO, aP, ee, ef, eg int64
	var eh, ei, ej, ek, el, aQ, aR, em, en, eo, ep, B, eq, er, aS, aT int64
	var es, et, eu, ev, aU, ew, ex, aV, aW, aX, aY, ey, ez, eA, eB, aZ int64
	var a0, eC, eD, eE, eF, eG, eH, eI, eJ, a1, a2, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, a3, a4, eS, eT, a5, eU, eV, eW, eX, eY, a6, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, a7, a8, fa, fb, fc, fd, fe, ff, fg, a9, ba, fh, fi, bb float64
	var bc, bd, be, bf, bg, bh, fj, fk, fl, fm float64
	bi = m.G0
	a = bi - 4016
	m.G0 = a
	if 33030144 <= uint32(a+1952) {
		goto n
	}
	bj = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bj-(a+1952)) < 131073 {
		goto n
	}
	Fn8678(m, a+1952)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = R
	S = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = S
	T = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	Fn9121(m, a+1936, a+1360, a+1344, a+1328)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cw
	Fn10157(m, l0, a+1312, 127048, 4643232)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cy
	Fn10157(m, a+1920, a+1296, 622128, 4643304)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = U
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	V = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1928)))
	if V == 72 {
		goto F
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cA
	Fn9115(m, a+1904, a+1280)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cC
	Fn10116(m, a+1264)
	b = m.M
F:
	bp = 0
	bq = *(*int32)(unsafe.Add(b, _consts[18]))
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	C = base.I32_trunc_sat_f64_u(e8)
	s = f + C
	d = bp
b:
	if V != 72 {
		goto G
	}
	D = *(*int32)(unsafe.Add(b, uint32(s)))
	if D <= d {
		goto c
	}
	if uint32(D) <= uint32(d) {
		goto d
	}
	br = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(br) <= uint32(d) {
		goto d
	}
	bs = *(*int32)(unsafe.Add(b, uint32(s)+4))
	h = *(*int64)(unsafe.Add(b, uint32(f+bs+d<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = h
e:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aa
	cV = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cV
	if base.I32_wrap_i64(aa) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(C)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ab
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cW
	Fn9424(m, a+1872, a+1152, d)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
I:
	g = d + 1
f:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cX
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = v
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ac
	n = base.I32_wrap_i64(ac)
	if uint32(n+-80) < 12 {
		x = v
		goto o
	}
	fc = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	ad = 0
	if n == 72 {
		p = ad
		goto p
	}
	if n == 195 {
		p = ad
		goto p
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cZ
	Fn9115(m, a+4000, a+1136)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ae
	Fn10116(m, a+1120)
	b = m.M
	fd = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	G = base.I32_trunc_sat_f64_u(fd)
	w = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	ag = w & 4294967295
	if ag != 0 {
		goto q
	}
	if G != 0 {
		goto q
	}
	p = w
p:
	if n != 72 {
		x = p
		goto o
	}
	u = base.I32_trunc_sat_f64_u(fc)
	l = f + u
	bE = *(*int32)(unsafe.Add(b, uint32(l)))
	if bE == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if bF == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(b, uint32(l)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+bG)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = j
h:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aq
	dk = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dk
	if base.I32_wrap_i64(aq) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(u)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ar
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dl
	Fn9424(m, a+1840, a+1104, 0)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
K:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dn
	bO = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(bO) < 2 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(bP) <= 1 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(l)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+bQ)+8))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = k
j:
	at = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = at
	do = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = do
	if base.I32_wrap_i64(at) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(u)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = au
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dp
	Fn9424(m, a+1808, a+1088, 1)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
M:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dr
	y = p
r:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dt
	K = 0
	av = y
N:
	du = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dv
	if av != 0 {
		goto O
	}
	if K == 0 {
		goto P
	}
O:
	Fn10117(m)
	b = m.M
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dx
	Fn9116(m, a+4000, a+912)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
P:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dz
	Fn10157(m, a+4000, a+896, 622144, 4643376)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = z
	Fn10157(m, a+4000, a+880, 139696, 4643448)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aw
	bV = Fn10129(m, a+864, 622160, 11)
	b = m.M
	if bV == 0 {
		d = g
		goto b
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dB
	Fn10157(m, a+4000, a+848, 622176, 4643520)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
	ay = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ay
	if o == 0 {
		goto s
	}
	fe = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	L = base.I32_trunc_sat_f64_u(fe)
	if o != 7 {
		goto Q
	}
	if L == 0 {
		goto s
	}
Q:
	bX = Fn10113(m, bq+7752, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bX)
	N = base.I32_wrap_i64(o)
	if N == 81 {
		goto R
	}
	if N != 72 {
		goto S
	}
	bY = *(*int32)(unsafe.Add(b, uint32(f+L)+12))
	if bY == 0 {
		goto T
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = az
	Fn10157(m, a+4000, a+688, 266656, 4643736)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ff = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = ff
	aB = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dG
	Fn9870(m, a+4000, a+672, a+656, a+640)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
U:
	fg = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	dL = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dL
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = fg
t:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if 1 < uint64(aI+-1) {
		goto V
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		d = g
		goto b
	}
u:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d9
	Fn8778(m, a+1456, a+496)
	b = m.M
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(aJ+-1) {
		goto W
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto v
	}
w:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = el
	Fn10157(m, a+4000, a+368, 111736, 4643952)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aR
	em = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aQ
	Fn8757(m, a+4000, a+352, a+336)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ep
X:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if B == 0 {
		goto x
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	if B != 7 {
		goto Y
	}
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto x
	}
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = bf
Z:
	es = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ev
	Fn8778(m, a+1424, a+304)
	b = m.M
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if 1 < uint64(aU+-1) {
		goto aa
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto y
	}
z:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eJ
	Fn10157(m, a+4000, a+160, 622192, 4644168)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = a2
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a1
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eN
	Fn8759(m, a+4000, a+144, a+128, a+112)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
ab:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eR
	Fn10157(m, a+4000, a+96, 622192, 4644240)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = a3
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eT
	Fn10157(m, a+4000, a+80, 111736, 4644312)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = a5
	eU = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eW
	fj = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	Fn10157(m, a+1744, a+64, 128032, 4644384)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	O = 5
	Fn9120(m, a+1728, O)
	b = m.M
	fl = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	e = f + base.I32_trunc_sat_f64_u(fl)
	P = 195
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(P)
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4686656218767294464
	fm = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = fm
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*uint8)(unsafe.Add(b, uint32(e)+19)) = uint8(a5)
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(eY)
	*(*uint8)(unsafe.Add(b, uint32(e)+18)) = uint8(P)
	*(*uint8)(unsafe.Add(b, uint32(e)+20)) = uint8(eX)
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(b, uint32(e)+48)) = fj
	*(*float64)(unsafe.Add(b, uint32(e)+56)) = fk
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(O)
	Q = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[19])))
	if Q != 0 {
		goto ac
	}
	cq = Fn10115(m, 622208)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(cq)
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a6
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e1
	Fn9394(m, a+4000, a+48, 2378328, a+32)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
ad:
	cs = *(*int32)(unsafe.Add(b, uint32(a)+1848))
	if cs == 0 {
		goto A
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a))) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e5
	Fn9166(m, a+4000, a+16, 622144, a, 4644456, 1)
	b = m.M
	ct = m.ExcPending
	if ct == 0 {
		e6 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
		*(*int64)(unsafe.Add(b, uint32(a)+1704)) = e6
		e7 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
		*(*int64)(unsafe.Add(b, uint32(a)+1696)) = e7
		d = g
		goto b
	}
a:
	return
A:
	Fn10017(m, 42, 96824)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = Z
	goto e
c:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if cJ != 0 {
		goto ae
	}
	fa = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	if base.I32_trunc_sat_f64_u(fa) == 0 {
		goto af
	}
ae:
	Fn10117(m)
	b = m.M
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cL
	Fn9116(m, a+4000, a+1216)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
af:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cN
	Fn8760(m, a+1376, a+1200)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = 0
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = Y
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if cO != Y {
		goto ag
	}
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.F64_gt(fb, float64(0)) != 0 {
		goto B
	}
ah:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
ai:
	m.G0 = a + 4016
	return
G:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cE
	Fn9207(m, a+4000, a+1248)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cG
	e9 = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	t = f + base.I32_trunc_sat_f64_u(e9)
	bu = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(bu) < 3 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(bv) <= 2 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(b, uint32(t)+4))
	i = *(*int64)(unsafe.Add(b, uint32(f+bw)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = i
l:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(X+-1) {
		goto ak
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		g = d
		goto f
	}
	goto c
H:
	if h&4398046511104 != 0 {
		E = a + 4000
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
k:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = W
	goto l
aj:
	if i&4398046511104 != 0 {
		F = a + 1616
		*(*int64)(unsafe.Add(b, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
ak:
	if X == 0 {
		g = d
		goto f
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cI
	bx = Fn10003(m, a+1232)
	b = m.M
	if bx == 0 {
		g = d
		goto f
	}
	goto c
B:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cU
	goto ai
ag:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cS
	bA = Fn10149(m, a+1184, a+1168)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 1 {
		goto ah
	}
	goto B
g:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ap
	goto h
C:
	if I != 67 {
		goto al
	}
	al = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = am
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = am
	Fn9060(m, a+4000, a+944, a+928)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = df
	y = x
	goto r
am:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aj
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ak
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ak
	Fn9060(m, a+4000, a+1008, a+992)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = db
	goto C
q:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c3
	Fn9207(m, a+4000, a+1072)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c5
	Fn9207(m, a+4000, a+1056)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c7
	K = base.B2i32(ag == 0) | base.B2i32(G != 0)
	av = w
	goto N
o:
	I = n & -129
	if I == 67 {
		goto am
	}
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ah
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c1
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ah
	Fn9878(m, a+1856, a+1040, a+1024)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto C
J:
	if j&4398046511104 != 0 {
		H = a + 4000
		*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
al:
	an = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ao
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ao
	Fn9878(m, a+4000, a+976, a+960)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dj
	y = x
	goto r
i:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = as
	goto j
L:
	if k&4398046511104 != 0 {
		J = a + 4000
		*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
D:
	fi = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = d5
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = fi
	goto t
m:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = r
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = r
	Fn9629(m, a+4000, a+736, a+720, a+704)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto D
s:
	Fn10017(m, 42, 97192)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aG
	Fn10157(m, a+1696, a+576, 266656, 6266760)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d0
	Fn9870(m, a+1760, a+560, a+544, a+528)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto t
R:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dN
	Fn8778(m, a+1488, a+832)
	b = m.M
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(aC+-1) {
		goto an
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto E
	}
	goto m
T:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = q
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = q
	Fn9195(m, a+4000, a+624, a+608, a+592)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto U
E:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aD
	Fn10157(m, a+4000, a+800, 266656, 4643808)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	fh = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = fh
	aF = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aF
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dU
	Fn9870(m, a+4000, a+784, a+768, a+752)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto D
an:
	if aC == 0 {
		goto m
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dP
	b2 = Fn10003(m, a+816)
	b = m.M
	if b2 == 0 {
		goto m
	}
	goto E
V:
	if aI == 0 {
		goto u
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d7
	b9 = Fn10003(m, a+512)
	b = m.M
	if b9 != 0 {
		d = g
		goto b
	}
	goto u
v:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aL
	aM = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aN
	Fn9303(m, a+1776, a+464, a+448, -1892672149)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ed
	Fn10157(m, a+4000, a+432, 111736, 4643880)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aP
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aO
	Fn9870(m, a+4000, a+416, a+400, a+384)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ej
	goto X
W:
	if aJ == 0 {
		goto w
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eb
	ca = Fn10003(m, a+480)
	b = m.M
	if ca == 0 {
		goto w
	}
	goto v
x:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = er
	Fn10157(m, a+4000, a+320, 111736, 4644024)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aS
	goto Z
y:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aW
	aX = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aY
	Fn9303(m, a+4000, a+272, a+256, 1512546099)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eB
	Fn10157(m, a+4000, a+240, 622192, 4644096)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = a0
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aZ
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eH
	Fn9876(m, a+4000, a+224, a+208, a+192, a+176)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ab
aa:
	if aU == 0 {
		goto z
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ex
	ch = Fn10003(m, a+288)
	b = m.M
	if ch == 0 {
		goto z
	}
	goto y
ac:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(Q)
	goto ad
	goto A
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bt, b, bu, bv, bw, k, c, f, bx, by, bz, W, bA, bB, X, bC int32
	var Y, l, bD, n, F, bE, Z, aa, ab, bF, bG, ac, bH, ad, o, bI int32
	var p, G, bJ, ae, af, ag, bK, bL, bM, ah, q, bN, r, H, bO, ai int32
	var aj, ak, bP, bQ, bR, bS, bT, bU, al, s, bV, t, I, bW, am, an int32
	var ao, bX, bY, bZ, ap, u, b0, v, J, b1, aq, ar, as, b2, b3, b4 int32
	var b5, b6, at, b7, K, L, au, N, O, av, e, aw, b8, b9, ax, ca int32
	var cb, cc, cd, ay, ce, cf, az, w, cg, x, P, ch, aA, aB, aC, ci int32
	var cj, ck, cl, cm, y, cn, z, Q, co, aD, aE, aF, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, R, S, aG, cy, cz, cA, cB, cC, A, T, cD int32
	var aH, aI, aJ, cE, cF, cG, cH, cI, aK, B, cJ, C, U, cK, aL, aM int32
	var aN, cL, cM, cN int32
	var d, cO, cP, aO, cQ, cR, aP, cS, cT, aQ, cU, cV, aR, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, aS, aT, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, aU, aV, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, aW, aX, ei, ej, ek, el, em, en, eo, ep, aY int64
	var eq, er, aZ, es, et, a0, a1, eu, a2, ev, ew, ex, ey, ez, g, eA int64
	var eB, eC, eD, h, a3, a4, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, a5, a6, eP, eQ, eR, eS, eT, eU, a7, a8, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, a9, ba, e3, bb, e4, bc, bd, e5, e6, e7, e8, e9, be int64
	var bf, fa, fb, fc, fd, fe, ff, bg, fg, fh, bh, i, bi, bj, bk, bl int64
	var fi, V, fj, fk, fl, fm, fn, fo, bm, bn, fp, fq, D, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, bo, bp, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, E, fP, fQ, fR, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, bq int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, br, bs float64
	var gt, gu, gv, j, gw, gx, gy, gz, gA float64
	bt = m.G0
	b = bt - 3808
	m.G0 = b
	if 33030144 <= uint32(b+1760) {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bu-(b+1760)) < 131073 {
		goto k
	}
	Fn8678(m, b+1760)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cP
	Fn10157(m, b+1744, b+1432, 139696, 5916840)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if k|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	f = c + base.I32_trunc_sat_f64_u(ge)
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bx + -17 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 4:
		goto A
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i
	cs = *(*int32)(unsafe.Add(a, _consts[18]))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto d
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto B
	}
	bk = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bk) {
		goto C
	}
	bl = bk
D:
	V = bl
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = V
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fo
	Fn9927(m, b+1552, 2, cs+7352, b+296, l1, b+280, b+264, 1, b+1464)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	Fn9115(m, b+1712, b+248)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fq
	Fn10116(m, b+232)
	a = m.M
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	cv = Fn9956(m, b+216, b+200, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto E
	}
	cx = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ft == 7 {
		goto F
	}
	S = cx
G:
	aG = R + S
H:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fv
	Fn9957(m, b+1680, b+184)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fx
	cz = Fn9958(m, b+168)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto I
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fz
	Fn9477(m, b+1552, b+152)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fB
I:
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fD
	if S != 0 {
		goto J
	}
	A = 0
K:
	if A == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(R+5918136+A<<2&28)))
	if int32(uint32(T)>>16) != A {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = R + cD
	aI = T & 65535
	aJ = aI << 3
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fE
	gx = *(*float64)(unsafe.Add(a, uint32(aH+aJ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gx
L:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fO
	Fn9933(m, b+1552, b+120, b+104, b+88, b+72, b+56)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fQ
	cG = Fn9956(m, b+40, b+24, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto H
	}
E:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if fR != 0 {
		goto M
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(gy) == 0 {
		goto c
	}
M:
	Fn10117(m)
	a = m.M
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fT
	Fn9116(m, b+1552, b+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
c:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	m.G0 = b + 3808
	return
a:
	return
N:
	aK = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fU == 7 {
		goto O
	}
	B = aK
P:
	if B == 0 {
		C = aK
		goto Q
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cJ
Q:
	if C == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[20])))
	if int32(uint32(U)>>16) != C {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aL = c + cK
	aM = U & 65535
	aN = aM << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fV
	gA = *(*float64)(unsafe.Add(a, uint32(aL+aN+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gA
o:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f3
	Fn10157(m, b+1664, b+392, 3152, 5916984)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f9
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gd
	Fn9933(m, b+1552, b+376, b+360, b+344, b+328, b+312)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto c
R:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bg
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fh
	bh = 4693597023356583936
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	cr = Fn10130(m, b+440, b+424)
	a = m.M
	if cr != 0 {
		goto N
	}
	goto b
S:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aY
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = er
	aZ = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	b5 = Fn10130(m, b+792, b+776)
	a = m.M
	if b5 == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = et
	Fn10157(m, b+1728, b+760, 622176, 5917776)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a1
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eu
	at = 0
	a2 = a1 & 4294967295
	if a2 == 72 {
		K = at
		goto T
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ew
	Fn9115(m, b+1696, b+744)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ey
	Fn10116(m, b+728)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	K = base.I32_trunc_sat_f64_u(gq)
T:
	L = c + K
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	au = base.I32_trunc_sat_f64_u(gr)
	N = c + au
	gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto U
	}
	O = 0
V:
	av = c + O
	e = at
W:
	if a2 != 72 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if aw <= e {
		goto e
	}
	if uint32(aw) <= uint32(e) {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(b8) <= uint32(e) {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+b9+e<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g
g:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ba
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e3
	if base.I32_wrap_i64(ba) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(au)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e4
	Fn9424(m, b+1648, b+536, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
Z:
	y = e + 1
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bc
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e6
	if O != 0 {
		goto aa
	}
	z = 0
ab:
	if z == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+5917848+z<<2&28)))
	if int32(uint32(Q)>>16) != z {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aD = c + co
	aE = Q & 65535
	aF = aE << 3
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e7
	gv = *(*float64)(unsafe.Add(a, uint32(aD+aF+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gv
ac:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fa
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ff
	Fn9876(m, b+1552, b+504, b+488, b+472, b+456)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = y
	goto W
q:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dF
	Fn10157(m, b+1664, b+1368, 97168, 5917416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dL
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dK
	dO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dP
	Fn9933(m, b+1552, b+1352, b+1336, b+1320, b+1304, b+1288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	al = 0
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto ad
	}
	s = al
ae:
	if s == 0 {
		t = al
		goto af
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bV
af:
	if t == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[21])))
	if int32(uint32(I)>>16) != t {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	am = c + bW
	an = I & 65535
	ao = an << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dR
	gm = *(*float64)(unsafe.Add(a, uint32(am+ao+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gm
ag:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dZ
	Fn10157(m, b+1552, b+1256, 127032, 5917560)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aV
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aV
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d7
	Fn9933(m, b+1552, b+1240, b+1224, b+1208, b+1192, b+1176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ap = 0
	gn = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto ah
	}
	u = ap
ai:
	if u == 0 {
		v = ap
		goto aj
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b0
aj:
	if v == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[22])))
	if int32(uint32(J)>>16) != v {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aq = c + b1
	ar = J & 65535
	as = ar << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d9
	gp = *(*float64)(unsafe.Add(a, uint32(aq+as+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gp
ak:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eh
	Fn10157(m, b+1552, b+1144, 127056, 5917704)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aX
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aX
	eo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ep
	Fn9933(m, b+1552, b+1128, b+1112, b+1096, b+1080, b+1064)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto c
t:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dz
	Fn9162(m, b+1552, b+1384, 872024, 5917344)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto q
u:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c5
	Fn10157(m, b+1664, b+1000, 127160, 5917128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = db
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = da
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = df
	Fn9933(m, b+1552, b+984, b+968, b+952, b+936, b+920)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ah = 0
	gj = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto al
	}
	q = ah
am:
	if q == 0 {
		r = ah
		goto an
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bN
an:
	if r == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[23])))
	if int32(uint32(H)>>16) != r {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + bO
	aj = H & 65535
	ak = aj << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dh
	gk = *(*float64)(unsafe.Add(a, uint32(ai+ak+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gk
ao:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dp
	Fn10157(m, b+1552, b+888, 131176, 5917272)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aT
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aT
	dw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dx
	Fn9933(m, b+1552, b+872, b+856, b+840, b+824, b+808)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
w:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cZ
	Fn9162(m, b+1552, b+1016, 872024, 5917056)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto u
A:
	if k != 195 {
		goto ap
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = bF
aq:
	if ac != 67 {
		goto b
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aQ
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cV
	aR = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	bH = Fn10130(m, b+1416, b+1400)
	a = m.M
	if bH == 0 {
		goto b
	}
	ad = 0
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto ar
	}
	o = ad
as:
	if o == 0 {
		p = ad
		goto at
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bI
at:
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[24])))
	if int32(uint32(G)>>16) != p {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ae = c + bJ
	af = G & 65535
	ag = af << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cX
	gi = *(*float64)(unsafe.Add(a, uint32(ae+ag+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gi
	goto q
y:
	if k != 195 {
		goto au
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	X = bA
av:
	if X != 76 {
		goto b
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aO
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cR
	aP = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aO
	bC = Fn10130(m, b+1048, b+1032)
	a = m.M
	if bC == 0 {
		goto b
	}
	Y = 0
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto aw
	}
	l = Y
ax:
	if l == 0 {
		n = Y
		goto ay
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bD
ay:
	if n == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[25])))
	if int32(uint32(F)>>16) != n {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Z = c + bE
	aa = F & 65535
	ab = aa << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cT
	gg = *(*float64)(unsafe.Add(a, uint32(Z+ab+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gg
	goto u
z:
	if k != 195 {
		goto az
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	W = by
aA:
	switch W&65535 + -79 {
	case 0:
		goto R
	default:
		goto b
	case 4:
		goto S
	}
az:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	W = bz
	goto aA
au:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	X = bB
	goto av
aw:
	l = base.I32_trunc_sat_f64_u(gf)
	goto ax
ap:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ac = bG
	goto aq
ar:
	o = base.I32_trunc_sat_f64_u(gh)
	goto as
al:
	q = base.I32_trunc_sat_f64_u(gj)
	goto am
v:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dj
	Fn9162(m, b+1552, b+904, 872024, 5917200)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ao
ad:
	s = base.I32_trunc_sat_f64_u(gl)
	goto ae
r:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dT
	Fn9162(m, b+1552, b+1272, 872024, 5917488)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ag
ah:
	u = base.I32_trunc_sat_f64_u(gn)
	goto ai
s:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eb
	Fn9162(m, b+1552, b+1160, 872024, 5917632)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ak
U:
	O = base.I32_trunc_sat_f64_u(gs)
	goto V
f:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a9
	goto g
e:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if eG != 0 {
		goto aB
	}
	if K == 0 {
		goto aC
	}
aB:
	Fn10117(m)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eI
	Fn9116(m, b+1552, b+680)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
aC:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eK
	az = 0
	gt = *(*float64)(unsafe.Add(a, uint32(l2)))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eL == 7 {
		goto aD
	}
	w = az
aE:
	if w == 0 {
		x = az
		goto aF
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cg
aF:
	if x == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[26])))
	if int32(uint32(P)>>16) != x {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + ch
	aB = P & 65535
	aC = aB << 3
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eM
	gu = *(*float64)(unsafe.Add(a, uint32(aA+aC+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gu
aG:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a5
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eQ
	Fn10157(m, b+1680, b+648, 111736, 5917992)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eU
	Fn10157(m, b+1552, b+632, 3152, 5918064)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a8
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e2
	Fn9933(m, b+1552, b+616, b+600, b+584, b+568, b+552)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
X:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eB
	Fn9207(m, b+1552, b+712)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eD
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cb) < 3 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(cc) <= 2 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+cd)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(a4+-1) {
		goto aI
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		y = e
		goto h
	}
	goto e
Y:
	if g&4398046511104 != 0 {
		ax = b + 1552
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
i:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a3
	goto j
aH:
	if h&4398046511104 != 0 {
		ay = b + 1520
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
aI:
	if a4 == 0 {
		y = e
		goto h
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eF
	ce = Fn10003(m, b+696)
	a = m.M
	if ce == 0 {
		y = e
		goto h
	}
	goto e
aD:
	w = base.I32_trunc_sat_f64_u(gt)
	goto aE
x:
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eO
	Fn9162(m, b+1552, b+664, 872024, 5917920)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aG
aa:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(av)+6)))
	z = cn
	goto ab
p:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e9
	Fn9162(m, b+1552, b+520, 872064, 5917848)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ac
d:
	V = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
aJ:
	fi = Fn9997(m, j)
	a = m.M
	V = fi
	goto l
C:
	bl = 9221120237041090560
	goto D
F:
	S = base.I32_trunc_sat_f64_u(gw)
	goto G
J:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+6)))
	A = cC
	goto K
m:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fG
	Fn9162(m, b+1552, b+136, 871976, 5918136)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto L
O:
	B = base.I32_trunc_sat_f64_u(gz)
	goto P
n:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fX
	Fn9162(m, b+1552, b+408, 872024, 5916912)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bA, b, bB, bC, bD, bE, bF, bG, bH, f, R, S, C, T, g, U int32
	var bI, bJ, V, bK, D, bL, bM, bN, W, bO, bP, bQ, bR, r, s, bS int32
	var X, bT, bU, Y, E, bV, bW, bX, Z, bY, bZ, b0, F, b1, b2, b3 int32
	var aa, G, d, ab, b4, b5, ac, b6, H, b7, b8, b9, ad, ca, cb, cc int32
	var e, cd, ce, t, j, cf, cg, ch, ae, ci, cj, ck, af, cl, cm, cn int32
	var co, cp, cq, cr, cs, ag, ct, cu, cv, ah, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, ai, aj, h, cM, cN, ak int32
	var cO, cP, u, w, cQ, i, al, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c, c0, c1, c2, c3, am, an, c4, c5, c6, c7, I, l, c8, c9, da int64
	var db, n, ao, ap, dc, dd, de, df, dg, dh, di, aq, ar, as, dj, at int64
	var dk, dl, J, au, av, dm, dn, aw, ax, K, ay, do, dp, dq, dr, ds int64
	var x, o, az, aA, aB, dt, du, aC, aD, dv, dw, dx, aE, L, dy, aF int64
	var dz, dA, aG, N, O, dB, dC, dD, dE, aH, aI, aJ, dF, dG, dH, dI int64
	var dJ, y, z, p, dK, dL, dM, dN, q, aK, aL, dO, dP, dQ, dR, dS int64
	var aM, aN, dT, aO, dU, aP, aQ, aR, aS, aT, dV, dW, aU, aV, dX, dY int64
	var aW, dZ, d0, d1, d2, d3, d4, d5, d6, aX, k, d7, d8, d9, ea, eb int64
	var ec, aY, ed, ee, aZ, a0, ef, eg, a1, eh, ei, ej, ek, a2, a3, el int64
	var em, a4, a5, en, eo, a6, a7, ep, eq, a8, a9, er, es, ba, bb, et int64
	var eu, bc, bd, ev, ew, ex, ey, A, ez, eA, eB, eC, be, bf, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, bg, bh, bi, eN, bj, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, bk, eX, eY, eZ, e0, e1, e2, e3, e4, bl int64
	var bm, bn, bo, e5, P, bp, bq, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, br, bs, fg, fh, fi, fj, fk, fl, Q, bt, fm, B, fn, bu float64
	var bv, fo, fp, bw, bx, fq, fr, fs, v, ft, by, bz float64
	bA = m.G0
	b = bA - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bB-(b+1856)) < 131073 {
		goto s
	}
	Fn8678(m, b+1856)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c1
	Fn10157(m, b+1840, b+1144, 127048, 4821936)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c3
	Fn10157(m, b+1824, b+1128, 622128, 4822008)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1832)))
	if an == 72 {
		goto C
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c5
	Fn9115(m, b+1808, b+1112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c7
	Fn10116(m, b+1096)
	a = m.M
C:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	R = f + l2
	S = base.I32_trunc_sat_f64_u(fe)
	C = f + S
	T = b + 1216
	I = 0
	g = bG
t:
	if an != 72 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U <= g {
		goto d
	}
	if uint32(U) <= uint32(g) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bI) <= uint32(g) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+bJ+g<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = l
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = as
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dj
	if base.I32_wrap_i64(as) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(S)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = at
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dk
	Fn9424(m, b+1776, b+1032, g)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
F:
	r = g + 1
g:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dl
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = J
	au = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = au
	s = base.I32_wrap_i64(au)
	if uint32(s+-80) < 12 {
		az = J
		goto u
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	av = 0
	if s == 72 {
		x = av
		goto h
	}
	if s == 195 {
		x = av
		goto h
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dn
	Fn9115(m, b+3904, b+1016)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aw
	Fn10116(m, b+1000)
	a = m.M
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	X = base.I32_trunc_sat_f64_u(fi)
	K = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	ay = K & 4294967295
	if ay != 0 {
		goto G
	}
	if X == 0 {
		x = K
		goto h
	}
G:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dp
	Fn8912(m, b+3904, b+968)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dr
	Fn9207(m, b+3904, b+952)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	Q = fj
	F = base.B2i32(ay == 0) | base.B2i32(X != 0)
	N = ds
	O = K
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = Q
	if O != 0 {
		goto H
	}
	if F == 0 {
		goto I
	}
H:
	Fn10117(m)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dC
	Fn9116(m, b+3904, b+872)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
I:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dE
	Fn10157(m, b+3904, b+856, 622176, 4822080)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aI
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bt
	aJ = aI & 4294967295
	if aJ == 72 {
		goto J
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dG
	Fn9115(m, b+1728, b+840)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dI
	Fn10116(m, b+824)
	a = m.M
J:
	aa = base.I32_trunc_sat_f64_u(bt)
	G = f + aa
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	d = 0
	y = I
	z = dJ
	B = fm
b:
	if aJ != 72 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if ab <= d {
		goto i
	}
	if uint32(ab) <= uint32(d) {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(b4) <= uint32(d) {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f+b5+d<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = p
k:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aN
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dT
	if base.I32_wrap_i64(aN) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(aa)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dU
	Fn9424(m, b+1696, b+760, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
M:
	e = d + 1
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aP
	Fn10157(m, b+3904, b+744, 3152, 4822152)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	Fn10157(m, b+1680, b+728, 139696, 4822224)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if t|128 != 195 {
		d = e
		goto b
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	j = f + base.I32_trunc_sat_f64_u(fp)
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	switch cf + -10 {
	case 0:
		goto N
	default:
		d = e
		goto b
	case 2:
		goto O
	case 4:
		goto P
	case 8:
		goto Q
	}
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = B
	Fn10017(m, 42, 243456)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ar
	goto f
d:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if de != 0 {
		goto S
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(fg) == 0 {
		goto T
	}
S:
	Fn10117(m)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dg
	Fn9116(m, b+3904, b+1048)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 0 {
		goto U
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
V:
	m.G0 = b + 3920
	return
D:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c9
	Fn9207(m, b+3904, b+1080)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = db
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	D = f + base.I32_trunc_sat_f64_u(ff)
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bL) < 3 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bM) <= 2 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+bN)+16))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = n
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(ap+-1) {
		goto X
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		r = g
		goto g
	}
	goto d
E:
	if l&4398046511104 != 0 {
		V = b + 3904
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
m:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	goto n
W:
	if n&4398046511104 != 0 {
		W = b + 1440
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto n
X:
	if ap == 0 {
		r = g
		goto g
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dd
	bO = Fn10003(m, b+1064)
	a = m.M
	if bO == 0 {
		r = g
		goto g
	}
	goto d
U:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto V
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = L
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dy
	if base.I32_wrap_i64(L) != 0 {
		aG = L
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(Y)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aF
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dz
	Fn9424(m, b+1744, b+984, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	aG = dA
Y:
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	Q = fl
	F = 0
	N = aG
	O = x
	goto v
o:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aE
	goto c
u:
	if s&-129 != 67 {
		goto Z
	}
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aB
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aB
	Fn9060(m, b+3904, b+904, b+888)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
aa:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	Q = fk
	F = 0
	N = dx
	O = az
	goto v
h:
	if s != 72 {
		az = x
		goto u
	}
	Y = base.I32_trunc_sat_f64_u(fh)
	E = f + Y
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bV) < 2 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bW) <= 1 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+bX)+8))
	if o == 0 {
		goto o
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3904)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Z = b + 3904
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
Z:
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aD
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	Fn9878(m, b+3904, b+936, b+920)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aa
j:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aM
	goto k
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = B
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if dQ != 0 {
		goto ab
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(fo) == 0 {
		I = y
		g = r
		goto t
	}
ab:
	Fn10117(m)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dS
	Fn9116(m, b+3904, b+776)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	I = y
	g = r
	goto t
K:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dL
	Fn9207(m, b+3904, b+808)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dN
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	H = f + base.I32_trunc_sat_f64_u(fn)
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(b7) < 3 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(b8) <= 2 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	q = *(*int64)(unsafe.Add(a, uint32(f+b9)+16))
	if q == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(q) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = q
q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(aL+-1) {
		goto ad
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		e = d
		goto l
	}
	goto i
L:
	if p&4398046511104 != 0 {
		ac = b + 3904
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
p:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aK
	goto q
ac:
	if q&4398046511104 != 0 {
		ad = b + 1360
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto q
ad:
	if aL == 0 {
		e = d
		goto l
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dP
	ca = Fn10003(m, b+792)
	a = m.M
	if ca == 0 {
		e = d
		goto l
	}
	goto i
w:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ei
	Fn10157(m, b+1664, b+648, 3152, 4822512)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ek
	Fn10157(m, b+3904, b+632, 139696, 4822584)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	cz = Fn10129(m, b+616, 98904, 14)
	a = m.M
	if cz == 0 {
		goto ae
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = em
	Fn10157(m, b+3904, b+600, 3152, 4822656)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	Fn10157(m, b+1568, b+584, 129200, 4822728)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
af:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a8
	er = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = es
	Fn10157(m, b+3904, b+536, 316048, 4822944)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ba
	et = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eu
	Fn10157(m, b+3904, b+520, 183536, 4823016)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	Fn10157(m, b+3904, b+504, 97528, 4816104)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ey
	Fn5851(m, b+1552, b+488, b+472)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if A == 0 {
		d = e
		goto b
	}
	if A != 7 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		d = e
		goto b
	}
ag:
	ez = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eC
	Fn10157(m, b+3904, b+456, 639584, 4823088)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bf
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eD
	fq = *(*float64)(unsafe.Add(a, uint32(R)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = fq
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eF
	Fn10157(m, b+3904, b+440, 128032, 4823160)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	cK = Fn10129(m, b+424, 640632, 6)
	a = m.M
	if cK == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = 4693750336509181952
ai:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eK
aj:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bh
	*(*int64)(unsafe.Add(a, uint32(T))) = bg
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4693750061631275008
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4693750405228658688
	Fn10143(m, b+3904, 3, b+1200)
	a = m.M
	fs = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	ai = 5
	Fn9120(m, b+1520, ai)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aj = base.I32_trunc_sat_f64_u(v)
	h = f + aj
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(eN)
	cM = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(cM)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(eI)
	cN = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(cN)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693748137485926400
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693741402977206272
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fr
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fs
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ai)
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if ak != 0 {
		goto ak
	}
	cO = Fn10115(m, 640696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(cO)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eQ
	Fn9394(m, b+3904, b+392, 2394600, b+376)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
al:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eS
	u = b + 1168
	w = b + 360
	cQ = m.G0
	i = cQ - 48
	m.G0 = i
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if al == 6 {
		goto am
	}
	if al != 33 {
		goto an
	}
	eT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eU
	Fn8721(m, i+32, i+16)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = eW
	Fn8779(m, u, i)
	a = m.M
x:
	m.G0 = i + 48
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(bk+-1) {
		goto ao
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto y
	}
z:
	goto R
P:
	if t != 195 {
		goto ap
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ah = cu
aq:
	if ah != 67 {
		d = e
		goto b
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eg
	a1 = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	cw = Fn10130(m, b+712, b+696)
	a = m.M
	if cw == 0 {
		d = e
		goto b
	}
	goto w
N:
	if t != 195 {
		goto ar
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ag = cr
as:
	if ag != 77 {
		d = e
		goto b
	}
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aY
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ee
	aZ = 4693396568642945024
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	ct = Fn10130(m, b+680, b+664)
	a = m.M
	if ct == 0 {
		d = e
		goto b
	}
	goto w
A:
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d2
	Fn10157(m, b+1648, b+120, 3152, 4822296)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	Fn10157(m, b+1632, b+104, 597000, 4822368)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	Fn10157(m, b+1616, b+88, 596928, 4822440)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if y == 6 {
		aX = z
		bw = B
		goto at
	}
	cp = Fn10113(m, bH+8353, l2)
	a = m.M
	aX = 6
	bw = base.F64_convert_i32_u(cp)
at:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	Fn5866(m, b+3904, b+72, l2, b+56, b+40, b+24, b+8)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = e
	y = 6
	z = aX
	B = bw
	goto b
Q:
	if t != 195 {
		goto au
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	af = cj
av:
	if af != 70 {
		d = e
		goto b
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aV
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dY
	aW = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	cl = Fn10130(m, b+184, b+168)
	a = m.M
	if cl == 0 {
		d = e
		goto b
	}
	goto A
O:
	if t != 195 {
		goto aw
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ae = cg
ax:
	if ae != 79 {
		d = e
		goto b
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	aU = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	ci = Fn10130(m, b+152, b+136)
	a = m.M
	if ci == 0 {
		d = e
		goto b
	}
	goto A
aw:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ae = ch
	goto ax
au:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	af = ck
	goto av
ar:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ag = cs
	goto as
ap:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ah = cv
	goto aq
ae:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eo
	Fn10157(m, b+3904, b+568, 3152, 4822800)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	Fn10157(m, b+3904, b+552, 111688, 4822872)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eq
	goto af
ay:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eM
	Fn9072(m, b+1248, b+408)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aj
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = A
	if A&4294967167 != 67 {
		goto ay
	}
	goto ai
ak:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ak)
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	ft = *(*float64)(unsafe.Add(a, uint32(w)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(ft))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(cT)>>4) & 1)
	goto x
an:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto x
y:
	Fn9120(m, b+1504, 4)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e0
	Fn10157(m, b+1488, b+328, 376, 4823232)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e4
	Fn9306(m, b+3904, b+312, b+296)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	bm = bl + -1
	if 3 < uint64(bm) {
		goto r
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto az
	}
	bn = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(bn) {
		goto aA
	}
	bo = bn
aB:
	P = bo
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	Fn9895(m, b+1472, b+280, b+264, b+248, 1, b+1160)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fd
	Fn9870(m, b+3904, b+232, b+216, b+200)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d = e
	goto b
ao:
	if bk == 0 {
		goto z
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eY
	cU = Fn10003(m, b+344)
	a = m.M
	if cU == 0 {
		goto z
	}
	goto y
r:
	P = bl<<43 | base.I64_extend_i32_u(aj) | -2251799813685248
	goto B
az:
	if base.F64_ge(v, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto r
	}
aC:
	e5 = Fn9997(m, v)
	a = m.M
	P = e5
	goto B
aA:
	bo = 9221120237041090560
	goto aB
}
func Fn6693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var a9, a, ba, bb, e, f, d, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, t, u, v int32
	var by, bz, bA, bB, w, g, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, x, y, z, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, A, B, C, b9, ca, cb int32
	var cc, D, cd, ce, cf, cg, ch, ci, E, cj, ck, cl, cm, cn, co, F int32
	var G, H, cp, cq, cr, cs, ct, cu, cv, cw, cx, I, cy, cz int32
	var c, J, K, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, L, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var N, O, P, c2, c3, Q, R, S, T, c4, c5, U, V, W, X, c6 int64
	var c7, Y, c8, c9, Z, aa, da, db, ab, ac, ad, ae, dc, dd, de, df int64
	var af, ag, ah, ai, dg, dh, di, dj, dk, dl, h, dm, dn, do, dp, dq int64
	var dr, aj, ak, al, am, ds, dt, du, dv, dw, dx, an, ao, dy, dz, dA int64
	var dB, ap, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, aq, dS, dT, dU, dV, ar, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, i, d7, d8, d9, ea, as, eb, ec, at, au, av, aw, ed int64
	var ee, ax, ay, ef, eg, eh, ei, ej, ek, el, em, en, az, aA, aB, aC int64
	var eo, ep, eq, er, aD, aE, l, n, es, et, eu, ev, ew, ex, j, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, aF, aG, o, eJ, eK, aH int64
	var aI, eL, eM, aJ, aK, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aL, aM int64
	var aN, aO, aP, eW, aQ, aR, p, q, eX, eY, eZ, e0, e1, e2, k, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, aS, aT, r, fe, ff, aU int64
	var aV int64
	var fg, fh, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, s float64
	a9 = m.G0
	a = a9 - 4208
	m.G0 = a
	if 33030144 <= uint32(a+2144) {
		goto g
	}
	ba = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ba-(a+2144)) < 131073 {
		goto g
	}
	Fn8678(m, a+2144)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = Fn10114(m, l1, 2)
	b = m.M
	d = e + f
	fg = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = fg
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto q
	}
	Fn10056(m, f)
	b = m.M
q:
	fh = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = fh
	K = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto r
	}
	Fn10056(m, f)
	b = m.M
r:
	cA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cB
	Fn10157(m, a+2128, a+1440, 268120, 6015984)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cD
	Fn10157(m, a+2112, a+1424, 625464, 6016056)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(b, uint32(a)+2120))
	switch be + -11 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cL
	Fn10157(m, a+4192, a+1376, 293344, 6016128)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cN
h:
	aW = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	L = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	if L != 1 {
		goto u
	}
	if base.F64_eq(aW, float64(0)) != 0 {
		goto i
	}
b:
	O = 4695842775856316416
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = P
	bo = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = P
	Fn6688(m, a+4192, bo, a+1280)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
v:
	s = float64(0)
j:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = s
	m.G0 = a + 4208
	return
a:
	return
s:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cH
	Fn8796(m, a+4192, a+1408)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cJ
	goto h
t:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cF
	Fn8760(m, a+2096, a+1392)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto h
k:
	c2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c3
	Fn10157(m, a+4192, a+1264, 268120, 6016416)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = Q
	Fn10157(m, a+4192, a+1248, 319032, 6016488)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = S
	c4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c5
	Fn10157(m, a+4192, a+1232, 268120, 6016560)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = U
	Fn10157(m, a+4192, a+1216, 319032, 6016632)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = X
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = W
	Fn6690(m, a+4192, a, a+1200, a+1184)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if 1 < uint64(Y+-1) {
		goto w
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto l
	}
m:
	t = 0
	u = Fn10106(m, t, 2)
	b = m.M
	v = e + u
	*(*int32)(unsafe.Add(b, uint32(v))) = t
	da = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = da
	db = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = db
	Fn10157(m, a+4192, a+1136, 268120, 6016704)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ab
	Fn10157(m, a+4192, a+1120, 143416, 6016776)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = 72
	a0 = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ad
	Fn9920(m, a+1808, a+1104)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = df
	Fn9212(m, a+4192, a+1088, a+1072)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = a0
	w = 0
	g = *(*int32)(unsafe.Add(b, _consts[18]))
	bC = Fn10113(m, g+7928, w)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(bC)
	bD = *(*int32)(unsafe.Add(b, uint32(v)+12))
	if bD == w {
		goto x
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = af
	Fn10157(m, a+2032, a+1056, 97256, 6016920)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ah
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dj
	Fn9870(m, a+4192, a+1040, a+1024, a+1008)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dl
y:
	aj = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ak
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = al
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = am
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dt
	Fn8869(m, a+4192, a+944, a+928, a+912)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dx
	Fn10157(m, a+4192, a+896, 268120, 6016992)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = an
	Fn10157(m, a+2016, a+880, 319032, 6017064)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dB
	Fn6690(m, a+4192, a, a+864, a+848)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if 1 < uint64(ap+-1) {
		goto z
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) != 1 {
		goto d
	}
e:
	at = 4695843875367944192
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = au
	b1 = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = au
	Fn6688(m, a+4192, b1, a+544)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	s = float64(1)
	goto j
i:
	cO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cP
	Fn10157(m, a+2080, a+1360, 268120, 6016200)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cR
	Fn10157(m, a+2064, a+1344, 625464, 6016272)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(b, uint32(a)+2072))
	switch bk + -11 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cZ
	Fn10157(m, a+4192, a+1296, 293344, 6016344)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c1
n:
	aX = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	N = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if N != 1 {
		goto C
	}
	if base.F64_ne(aX, float64(0)) != 0 {
		goto b
	}
	goto k
u:
	if base.I32_wrap_i64(L) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto b
	}
	goto i
A:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cV
	Fn8796(m, a+4192, a+1328)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cX
	goto n
B:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cT
	Fn8760(m, a+2048, a+1312)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto n
C:
	if base.I32_wrap_i64(N) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto k
	}
	goto b
l:
	Z = 4695843119453700096
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aa
	bw = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aa
	Fn6688(m, a+4192, bw, a+1152)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	s = float64(1)
	goto j
w:
	if Y == 0 {
		goto m
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c9
	bv = Fn10003(m, a+1168)
	b = m.M
	if bv == 0 {
		goto m
	}
	goto l
x:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = h
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = h
	Fn8733(m, a+4192, a+992, a+976, a+960)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dr
	goto y
c:
	av = 4695844287684804608
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aw
	b3 = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aw
	Fn6688(m, a+4192, b3, a+528)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ee
	Fn10157(m, a+4192, a+512, 268120, 6018648)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ay
	b6 = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ay
	Fn6685(m, a+2112, b6, a+496)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if ef&4294967167 != 67 {
		goto D
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eh
E:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = el
	A = 0
	B = Fn10106(m, A, 2)
	b = m.M
	C = e + B
	*(*int32)(unsafe.Add(b, uint32(C))) = A
	em = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = en
	Fn10157(m, a+4192, a+464, 268120, 6018720)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = az
	Fn10157(m, a+4192, a+448, 143416, 6018792)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 72
	a7 = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aB
	Fn9920(m, a+1664, a+432)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = er
	Fn9212(m, a+4192, a+416, a+400)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = a7
	D = 0
	cd = Fn10113(m, g+7931, D)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(cd)
	ce = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if ce == D {
		goto F
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aD
	Fn10157(m, a+4192, a+384, 97256, 6019008)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	es = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ev
	Fn9870(m, a+4192, a+368, a+352, a+336)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ex
G:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if eE&4294967167 != 67 {
		goto H
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eG
I:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aG
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = 4691518808941133824
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = 0
	E = a + 4192
	Fn10143(m, E, 5, a+1568)
	b = m.M
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aI
	cj = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aH
	Fn6688(m, E, cj, a+256)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eM
	Fn10157(m, a+4192, a+240, 268120, 6019080)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aK
	cm = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aK
	Fn6685(m, a+2112, cm, a+224)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if eN&4294967167 != 67 {
		goto J
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eP
K:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eT
	F = 0
	G = Fn10106(m, F, 2)
	b = m.M
	H = e + G
	*(*int32)(unsafe.Add(b, uint32(H))) = F
	eU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eV
	Fn10157(m, a+4192, a+192, 268120, 6019152)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aL
	Fn10157(m, a+4192, a+176, 319032, 6019224)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a8 = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = a8
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aO
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aN
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eW
	Fn9212(m, a+4192, a+160, a+144)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = a8
	cs = Fn10113(m, g+7932, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(cs)
	ct = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if ct == 0 {
		goto L
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aQ
	Fn10157(m, a+4192, a+128, 97256, 6019728)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e0
	Fn9870(m, a+4192, a+112, a+96, a+80)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e2
M:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if e9&4294967167 != 67 {
		goto N
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = fb
o:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aT
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = 4691518808941133824
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = 0
	I = a + 4192
	Fn10143(m, I, 5, a+1456)
	b = m.M
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aV
	cy = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aU
	Fn6688(m, I, cy, a)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto v
d:
	dE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dF
	Fn10157(m, a+2000, a+816, 268120, 6017136)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dH
	Fn10157(m, a+1984, a+800, 319032, 6017208)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(b, uint32(a)+1992))
	switch bO + -11 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dP
	Fn10157(m, a+4192, a+752, 293344, 6017280)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dR
p:
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if aq != 1 {
		goto Q
	}
	if base.F64_ne(a3, float64(0)) != 0 {
		goto f
	}
	goto c
z:
	if ap == 0 {
		goto d
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dD
	bL = Fn10003(m, a+832)
	b = m.M
	if bL != 0 {
		goto e
	}
	goto d
O:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dL
	Fn8796(m, a+4192, a+784)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dN
	goto p
P:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dJ
	Fn8760(m, a+1968, a+768)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto p
f:
	x = 0
	y = Fn10106(m, x, 2)
	b = m.M
	z = e + y
	*(*int32)(unsafe.Add(b, uint32(z))) = x
	dS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dT
	Fn10157(m, a+1952, a+736, 268120, 6017352)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dV
	Fn10157(m, a+1936, a+720, 319032, 6017424)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a4 = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = a4
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ar
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dY
	Fn9212(m, a+4192, a+704, a+688)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = a4
	bV = Fn10113(m, g+7929, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(bV)
	bW = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if bW == 0 {
		goto R
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d0
	Fn10157(m, a+1872, a+672, 269488, 6018576)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d6
	Fn9870(m, a+1888, a+656, a+640, a+624)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
S:
	as = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if 1 < uint64(as+-1) {
		goto T
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto c
	}
	goto e
Q:
	if base.I32_wrap_i64(aq) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto c
	}
	goto f
R:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = i
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	Fn9187(m, a+1888, a+608, a+592, a+576)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto S
T:
	if as == 0 {
		goto c
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ec
	b0 = Fn10003(m, a+560)
	b = m.M
	if b0 == 0 {
		goto c
	}
	goto e
D:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ej
	Fn9072(m, a+4192, a+480)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto E
F:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = j
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	Fn8733(m, a+4192, a+320, a+304, a+288)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = eD
	goto G
H:
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eI
	Fn9072(m, a+4192, a+272)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto I
J:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eR
	Fn9072(m, a+4192, a+208)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto K
L:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = k
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	Fn8733(m, a+4192, a+64, a+48, a+32)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e8
	goto M
N:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fd
	Fn9072(m, a+4192, a+16)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn9658(m *base.Module, l0 int32) {
	a := m.M
	var bi, b, bj, bk, Q, d, R, bl, bm, bn, w, bo, bp, bq, br, bs int32
	var S, h, T, D, bt, bu, bv, U, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, x, bF, bG, bH, bI, bJ, V, i, W, E, bK, bL, bM, X, bN int32
	var bO, bP, bQ, bR, bS, F, bT, bU, bV, bW, bX, bY, G, bZ, Y, y int32
	var b0, b1, b2, Z, z, aa, ab, H, b3, b4, p, ac, ad, b5, b6, b7 int32
	var ae, af, ag, ah, ai, b8, aj, ak, b9, ca, q, cb, cc, cd, I, ce int32
	var al, A, cf, cg, ch, am, B, an, ao, J, ci, cj, r, ap, aq, ck int32
	var cl, cm, ar, as, at, au, av, cn, aw, ax, co, cp, cq, cr, ay, g int32
	var az, cs, ct int32
	var c, aA, aB, aC, o, aD, cu, cv, C, aE, aF, cw, cx, cy, K, cz int64
	var cA, cB, cC, cD, j, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, aG, aH, cU, aI, cV, cW, cX, aJ, aK, cY, cZ int64
	var aL, aM, c0, c1, c2, c3, c4, aN, c5, c6, aO, c7, c8, c9, da, db int64
	var dc, aP, aQ, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, k int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var aR, aS, dF, aT, dG, dH, dI, aU, aV, aW, aX, aY, dJ, dK, aZ, a0 int64
	var dL, dM, dN, dO, dP, dQ, a1, a2, dR, dS, dT, dU, dV, dW, dX, L int64
	var dY, dZ, a3, d0, d1, a4, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, a5, eg, a6, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, a7, eX, eY, eZ, e0, e1, e2, e3, a8, a9, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, ba, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bb, fO, fP, fQ int64
	var e, fR, fS, N, fT, fU, fV, f, fW, fX, fY, fZ, bc, bd, f0, f1 float64
	var f2, f3, f4, s, f5, f6, l, t, f7, f8, be, O, bf, f9, ga, gb float64
	var u, gc, gd, n, v, ge, gf, bg, P, bh, gg, gh, gi, gj float64
	_, _ = bo, bF
	bi = m.G0
	b = bi - 3968
	m.G0 = b
	if 33030144 <= uint32(b+1904) {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+1904)) < 131073 {
		goto k
	}
	Fn8678(m, b+1904)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	Q = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Fn10106(m, Q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+R))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 72
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(R)
	aB = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	Fn9870(m, b+1872, b+1328, b+1312, b+1296)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	cu = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cv
	Fn9870(m, b+1840, b+1280, b+1264, b+1248)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = C
	aE = 4697488263726759936
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = C
	aF = 4697622301066133504
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	Fn9644(m, b+1824, b+1232, b+1216)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	bo = base.B2i32(w != 72)
	e = float64(0)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = e
	if w != 72 {
		goto F
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bp = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fR))))
	K = 1
	N = base.F64_convert_i32_u(bp)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = N
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if cz != 1 {
		goto l
	}
	if K != 1 {
		goto l
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_lt(fT, N) != 0 {
		goto m
	}
H:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	ay = 3
	Fn9120(m, b+3952, ay)
	a = m.M
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fL
	gh = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = d + base.I32_trunc_sat_f64_u(gh)
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = gi
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = gg
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(fM)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fJ)
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = gj
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(fN)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if az != 0 {
		goto I
	}
	cs = Fn10115(m, 1140696)
	a = m.M
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(cs)
	fO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bb
	Fn9394(m, b+3952, b+1152, 6329688, b+1136)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
J:
	m.G0 = b + 3968
	return
a:
	return
F:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cx
	Fn9872(m, b+3952, b+1200)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	fS = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	K = cy
	N = fS
	goto G
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = e
	if w != 72 {
		goto K
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(e)
L:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	T = base.I32_trunc_sat_f64_u(fU)
	D = d + T
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bt) <= uint32(h) {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bu) <= uint32(h) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bv+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = j
e:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aH
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cU
	if base.I32_wrap_i64(aH) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(T)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aI
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cV
	Fn9424(m, b+1792, b+1024, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
N:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
f:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aJ
	aK = 4697649857576304640
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aK
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aJ
	Fn9879(m, b+1776, b+1008, b+992)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aM
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c3
	Fn9874(m, b+1760, b+976, b+960, b+944)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if c4 != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(fV, float64(1))
P:
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = da
	Fn9877(m, b+3952, b+896, b+880)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aP
	aQ = 4697495994667892736
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aQ
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dd
	Fn9644(m, b+1744, b+864, b+848)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	f = float64(0)
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = f
	bF = base.B2i32(x != 72)
	if x != 72 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bG = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fW))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bG)
S:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if dj != 1 {
		goto p
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if dk != 1 {
		goto p
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	fY = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(fX, fY) != 0 {
		goto q
	}
T:
	e = base.F64_add(e, float64(1))
	goto E
l:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cD
	br = Fn10149(m, b+1184, b+1168)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto H
	}
	goto m
d:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aG
	goto e
K:
	if w&-129 != 67 {
		goto U
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cL
	Fn9060(m, b+3952, b+1088, b+1072)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
	goto f
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto V
	}
	S = 0
W:
	h = S
	goto L
V:
	S = -1
	goto W
o:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	Fn9878(m, l0, b+1056, b+1040)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto f
M:
	if j&4398046511104 != 0 {
		U = b + 3952
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
U:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cR
	Fn9878(m, b+3952, b+1120, b+1104)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto f
O:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aN
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c6
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	Fn9558(m, b+1808, b+928, b+912)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto P
X:
	Fn10017(m, 42, 1103048)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 1103048)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dg
	Fn9872(m, b+3952, b+832)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto S
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = f
	if x != 72 {
		goto Z
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(f)
aa:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	W = base.I32_trunc_sat_f64_u(fZ)
	E = d + W
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bK) <= uint32(i) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bL) <= uint32(i) {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bM+i<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = k
h:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aS
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dF
	if base.I32_wrap_i64(aS) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(W)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	Fn9424(m, b+1696, b+688, i)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
ac:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dI
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aV
	aW = 4697488538604666880
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aX
	Fn9879(m, b+1680, b+672, b+656)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(aY+-1) {
		goto ad
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 0
ae:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dX
	L = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = L
	if L == 1 {
		goto af
	}
	if base.I32_wrap_i64(L) == 1 {
		goto v
	}
ag:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a3
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d1
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d3
	Fn9874(m, b+1648, b+560, b+544, b+528)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
ah:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if d4 != 1 {
		goto w
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if d5 != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_add(f2, f3)
ai:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	Fn9643(m, b+3952, b+480, b+464)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ef
	Fn9768(m, b+3952, b+448)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a5
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eg
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1880)))
	if base.I32_wrap_i64(a5) != 1 {
		goto aj
	}
	G = base.I32_wrap_i64(a6)
	if G == 72 {
		goto ak
	}
	if G == 81 {
		goto al
	}
	if G != 0 {
		goto am
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = do
	bI = Fn10149(m, b+816, b+800)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != -1 {
		goto T
	}
	goto q
g:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aR
	goto h
Z:
	if x&-129 != 67 {
		goto an
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dw
	Fn9060(m, b+3952, b+752, b+736)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dy
	goto i
r:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ao
	}
	V = 0
ap:
	i = V
	goto aa
ao:
	V = -1
	goto ap
s:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ds
	Fn9878(m, b+1712, b+720, b+704)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto i
ab:
	if k&4398046511104 != 0 {
		X = b + 3952
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
an:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dC
	Fn9878(m, b+3952, b+784, b+768)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dE
	goto i
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if F < 6 {
		goto j
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(f0) == 0) != 0 {
		goto j
	}
	if F|128 == 195 {
		goto j
	}
	aZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a0
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	Fn9293(m, b+3952, b+624, b+608)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dO
aq:
	a1 = 4697649891936043008
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a2
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	Fn9233(m, b+3952, b+592, b+576)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dU
	goto ae
ad:
	if aY == 0 {
		goto u
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dK
	bS = Fn10003(m, b+640)
	a = m.M
	if bS == 0 {
		goto u
	}
	goto t
j:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dQ
	goto aq
v:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dZ
	goto ah
af:
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_ne(f1, float64(-1)) != 0 {
		goto ag
	}
	goto v
w:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d9
	Fn9558(m, b+1664, b+512, b+496)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ai
c:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eW
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a7
	eX = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eY
	if a7 != 1 {
		goto ar
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_eq(f9, float64(-1)) != 0 {
		goto b
	}
ar:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if e3 != 1 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_add(ga, float64(1))
at:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	Fn9877(m, b+1632, b+208, b+192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1720)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if cd != 1 {
		goto au
	}
	I = base.I32_wrap_i64(ba)
	if I == 72 {
		goto av
	}
	if I == 81 {
		goto aw
	}
	if I != 0 {
		goto ax
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if a6 == 0 {
		goto Y
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	Fn9292(m, b+3952, b+432, b+416, b+400)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eV
	q = b + 1648
	goto c
am:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eL
	Fn9292(m, b+3952, b+288, b+272, b+256)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eN
	q = b + 1696
	goto c
al:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if ev != 1 {
		goto ay
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	l = f5
az:
	t = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto x
	}
	z = base.I32_trunc_sat_f64_u(t)
aA:
	if base.F64_ne(t, base.F64_convert_i32_u(z)) != 0 {
		goto y
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	aa = d + base.I32_trunc_sat_f64_u(f7)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		ai = ab
		goto aB
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eB
	H = b + 368
	b3 = 0
	b4 = m.G0
	p = b4 - 16
	m.G0 = p
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	f8 = *(*float64)(unsafe.Add(a, uint32(H)))
	ad = ac + base.I32_trunc_sat_f64_u(f8)
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5-b6+ac)))
	if b7&2147483647 == 2147483646 {
		ah = b3
		goto aC
	}
	eC = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(p))) = eD
	ae = Fn9061(m, p)
	a = m.M
	af = 0
	if af < ae {
		goto aD
	}
	ag = af
aE:
	ah = ag
aC:
	m.G0 = p + 16
	ai = ah
aB:
	if uint32(ai) <= uint32(z) {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aG:
	*(*uint8)(unsafe.Add(a, uint32(d+b8+z)+4)) = uint8(ak)
y:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eF
	q = b + 1696
	goto c
ak:
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto z
	}
	y = base.I32_trunc_sat_f64_u(s)
aH:
	if 2147483646 < uint32(y) {
		goto A
	}
	if base.F64_ne(s, base.F64_convert_i32_u(y)) != 0 {
		goto A
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ei
	Fn10112(m, base.I32_trunc_sat_f64_u(f4), y, b+304)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ek
aI:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eu
	q = b + 1696
	goto c
z:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aJ
	}
	Y = 0
aK:
	y = Y
	goto aH
aJ:
	Y = -1
	goto aK
A:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eq
	Fn9292(m, b+3952, b+352, b+336, b+320)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = es
	goto aI
ay:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if b1 != 1 {
		goto aL
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = ex
aM:
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	l = f6
	goto az
aL:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ez
	Fn9062(m, b+3952, b+384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto aM
x:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aN
	}
	Z = 0
aO:
	z = Z
	goto aA
aN:
	Z = -1
	goto aO
aD:
	ag = ae
	goto aE
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aj = 0
		goto aP
	}
	be = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), be)), l)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aQ
	}
	bf = O
aR:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
aP:
	ak = aj
	goto aG
aQ:
	bf = base.F64_add(O, be)
	goto aR
b:
	f = base.F64_add(f, float64(1))
	goto Q
as:
	a8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a9
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn9558(m, b+3952, b+240, b+224)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e7
	goto at
au:
	if ba == 0 {
		goto X
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	Fn9292(m, b+3952, b+176, b+160, b+144)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
ax:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fy
	Fn9292(m, b+3952, b+32, b+16, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
aw:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if fk != 1 {
		goto aS
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	n = gc
aT:
	v = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto B
	}
	B = base.I32_trunc_sat_f64_u(v)
aU:
	if base.F64_ne(v, base.F64_convert_i32_u(B)) != 0 {
		goto b
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	an = d + base.I32_trunc_sat_f64_u(ge)
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != -1 {
		av = ao
		goto aV
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	J = b + 112
	ci = 0
	cj = m.G0
	r = cj - 16
	m.G0 = r
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	gf = *(*float64)(unsafe.Add(a, uint32(J)))
	aq = ap + base.I32_trunc_sat_f64_u(gf)
	ck = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(ck-cl+ap)))
	if cm&2147483647 == 2147483646 {
		au = ci
		goto aW
	}
	fr = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(r))) = fs
	ar = Fn9061(m, r)
	a = m.M
	as = 0
	if as < ar {
		goto aX
	}
	at = as
aY:
	au = at
aW:
	m.G0 = r + 16
	av = au
aV:
	if uint32(av) <= uint32(B) {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aZ
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
a0:
	*(*uint8)(unsafe.Add(a, uint32(d+cn+B)+4)) = uint8(ax)
	goto b
av:
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	u = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto C
	}
	A = base.I32_trunc_sat_f64_u(u)
a1:
	if 2147483646 < uint32(A) {
		goto D
	}
	if base.F64_ne(u, base.F64_convert_i32_u(A)) != 0 {
		goto D
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fd
	Fn10112(m, base.I32_trunc_sat_f64_u(gb), A, b+48)
	a = m.M
	goto b
C:
	if base.F64_gt(u, float64(0)) != 0 {
		goto a2
	}
	al = 0
a3:
	A = al
	goto a1
a2:
	al = -1
	goto a3
D:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	Fn9292(m, b+3952, b+96, b+80, b+64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if cg != 1 {
		goto a4
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = fm
a5:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	n = gd
	goto aT
a4:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	Fn9062(m, b+3952, b+128)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto a5
B:
	if base.F64_gt(v, float64(0)) != 0 {
		goto a6
	}
	am = 0
a7:
	B = am
	goto aU
a6:
	am = -1
	goto a7
aX:
	at = ar
	goto aY
aZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aw = 0
		goto a8
	}
	bg = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bg)), n)
	if base.F64_lt(P, float64(0)) != 0 {
		goto a9
	}
	bh = P
ba:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
a8:
	ax = aw
	goto a0
a9:
	bh = base.F64_add(P, bg)
	goto ba
I:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(az)
	goto J
}
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, b, bd, be, bf, bg, bh, e, f, bi, bj, bk, bl, bm, bn, K int32
	var g, L, y, bo, bp, bq, N, br, bs, bt, bu, O, P, z, bv, bw int32
	var bx, Q, by, bz, bA, A, bB, bC, bD, R, h, S, B, bE, bF, bG int32
	var T, bH, bI, bJ, bK, U, V, C, bL, bM, bN, W, bO, bP, bQ, X int32
	var bR, Y, i, Z, D, bS, bT, bU, aa, bV, bW, bX, bY, ab, ac, E int32
	var bZ, b0, b1, ad, b2, b3, b4, F, b5, b6, b7, b8, q, b9, ae, ca int32
	var cb, r, cc, af, cd, ag, ce, cf, cg int32
	var c, ah, ch, ci, ai, cj, ck, cl, cm, cn, G, co, cp, cq, cr, cs int64
	var j, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, aj, ak, cJ, al, cK, cL, cM, k, am, an, cN, cO, cP, cQ, ao int64
	var ap, cR, cS, cT, cU, aq, ar, cV, as, cW, cX, cY, at, au, cZ, c0 int64
	var c1, c2, c3, c4, av, aw, c5, c6, ax, ay, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, l, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, az, aA, dB, aB, dC, dD, dE int64
	var dF, dG, n, aC, aD, dH, dI, dJ, dK, aE, aF, dL, dM, dN, dO, aG int64
	var aH, dP, aI, dQ, dR, dS, dT, dU, dV, dW, o, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aJ, aK, ef int64
	var aL, eg, eh, ei, ej, ek, p, aM, aN, el, em, en, eo, aO, aP, ep int64
	var eq, er, es, aQ, aR, et, aS, eu, ev, ew, aT, aU, ex, ey, ez, eA int64
	var eB, eC, aV, aW, eD, eE, aX, aY, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, aZ, a0, a1, eO, eP, H, eQ, s, eR, eS, eT, eU, eV, a2, a3 int64
	var eW, eX, eY, eZ, t, e0, e1, e2, e3, e4, a4, e5, e6, e7, e8, e9 int64
	var a5, fa, a6, fb, fc, fd, fe, ff, u, v, a7, a8, fg int64
	var fh, a9, ba, d, fi, fj, I, fk, fl, fm, fn, fo, fp, fq, fr, fs float64
	var ft, fu, fv, fw, fx, bb, fy, w, fz, x, fA, fB, fC, fD, J float64
	_, _ = bi, bj
	bc = m.G0
	b = bc - 3728
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+1664)) < 131073 {
		goto v
	}
	Fn8678(m, b+1664)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ah != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(fh))))
	ba = base.F64_convert_i32_u(bg)
Q:
	if base.F64_eq(ba, float64(0)) != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 4697893193243426816
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = base.I32_wrap_i64(ah)
	bi = base.B2i32(f != 72)
	bj = base.B2i32(f&-129 != 67)
	d = float64(0)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	if f != 72 {
		goto S
	}
	fi = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fi))))
	G = 1
	I = base.F64_convert_i32_u(bk)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = I
	co = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if co != 1 {
		goto y
	}
	if G != 1 {
		goto y
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_lt(fk, I) != 0 {
		goto z
	}
U:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a0
	a1 = 4697522726544343040
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a1
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a0
	Fn9879(m, b+1488, b+1088, b+1072)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = H
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eQ
	if H == 1 {
		goto V
	}
	if base.I32_wrap_i64(H) == 1 {
		goto A
	}
W:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a3
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eZ
	Fn9874(m, b+1616, b+1024, b+1008, b+992)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	t = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if t&-129 != 67 {
		goto X
	}
	r = -32
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	if cc != base.I32_trunc_sat_f64_u(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))) = 0
Z:
	af = r + 4
	if af != 0 {
		r = af
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = x
B:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e4
	Fn9558(m, b+3712, b+976, b+960)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e5
	ag = base.B2i32(a4 == 1)
aa:
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e9
	Fn9877(m, b+3712, b+944, b+928)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a5
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fa
	if ag == 0 {
		goto C
	}
	a6 = 1
	if a5 != a6 {
		goto C
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	u = a6
	J = base.F64_add(fB, fC)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	a7 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fg
	Fn9870(m, l0, b+880, b+864, b+848)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
ab:
	m.G0 = b + 3728
	return
a:
	return
w:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto ab
ac:
	if base.I32_wrap_i64(ai) != 1 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto x
	}
	goto w
P:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ci
	Fn9872(m, b+1648, b+1152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if ai != 1 {
		goto ac
	}
	ba = a9
	goto Q
S:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cm
	Fn9872(m, b+3712, b+1136)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	G = cn
	I = fj
	goto T
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = d
	if f != 72 {
		goto ad
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto E
	}
	g = base.I32_trunc_sat_f64_u(d)
ae:
	if 2147483646 < uint32(g) {
		goto F
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto F
	}
	fl = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = base.I32_trunc_sat_f64_u(fl)
	y = e + L
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bo) <= uint32(g) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bp) <= uint32(g) {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bq+g<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = j
c:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ak
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cJ
	if base.I32_wrap_i64(ak) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(L)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	Fn9424(m, b+1584, b+736, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
ag:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cM
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if O != 72 {
		goto ah
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	P = base.I32_trunc_sat_f64_u(fm)
	z = e + P
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if bv == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bw == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bx)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = k
f:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cV
	if base.I32_wrap_i64(ar) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(P)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cW
	Fn9424(m, b+1568, b+656, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
aj:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cY
G:
	A = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if A < 6 {
		goto g
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fn) == 0) != 0 {
		goto g
	}
	if A|128 == 195 {
		goto g
	}
	at = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	Fn9293(m, b+3712, b+640, b+624)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c2
ak:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = av
	aw = 4697520458801610752
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	Fn9233(m, b+1552, b+608, b+592)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if ay&4294967167 != 67 {
		goto al
	}
	if ax&4294967167 != 67 {
		goto h
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	Fn10122(m, b+1536, b+544, b+528)
	a = m.M
H:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = d
	if f != 72 {
		goto am
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto I
	}
	h = base.I32_trunc_sat_f64_u(d)
an:
	if 2147483646 < uint32(h) {
		goto J
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto J
	}
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = base.I32_trunc_sat_f64_u(fq)
	B = e + S
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bE) <= uint32(h) {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bF) <= uint32(h) {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bG+h<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = l
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dB
	if base.I32_wrap_i64(aA) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(S)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dC
	Fn9424(m, b+3712, b+416, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dE
ap:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dG
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if U != 72 {
		goto aq
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	V = base.I32_trunc_sat_f64_u(fr)
	C = e + V
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bL) < 2 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bM) <= 1 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bN)+8))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = n
m:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aH
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dP
	if base.I32_wrap_i64(aH) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(V)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	Fn9424(m, b+3712, b+336, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dS
as:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dU
K:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	X = 0
	bR = Fn10129(m, b+320, X, X)
	a = m.M
	if bR != 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d
	if f != 72 {
		goto au
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto L
	}
	i = base.I32_trunc_sat_f64_u(d)
av:
	if 2147483646 < uint32(i) {
		goto M
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto M
	}
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = base.I32_trunc_sat_f64_u(fs)
	D = e + Z
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bS) <= uint32(i) {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bT) <= uint32(i) {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+bU+i<<3)))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = o
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aK
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ef
	if base.I32_wrap_i64(aK) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(Z)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	Fn9424(m, b+3712, b+208, i)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
ax:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ek
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if ab != 72 {
		goto ay
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ac = base.I32_trunc_sat_f64_u(ft)
	E = e + ac
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bZ) < 2 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(b0) <= 1 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+b1)+8))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = p
r:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aR
	et = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = et
	if base.I32_wrap_i64(aR) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ac)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eu
	Fn9424(m, b+1520, b+128, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
aA:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ew
N:
	F = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if F < 6 {
		goto s
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fu) == 0) != 0 {
		goto s
	}
	if F|128 == 195 {
		goto s
	}
	aT = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aU
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn9293(m, b+3712, b+112, b+96)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eA
aB:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aV
	aW = 4697520458801610752
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	Fn9233(m, b+1504, b+80, b+64)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if aY&4294967167 != 67 {
		goto aC
	}
	if aX&4294967167 != 67 {
		goto t
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	Fn10122(m, b+3712, b+16, b)
	a = m.M
aD:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	fx = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	aZ = eN
	bb = fx
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bb
at:
	d = base.F64_add(d, float64(1))
	goto R
y:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	bm = Fn10149(m, b+1120, b+1104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		goto U
	}
	goto z
b:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aj
	goto c
ad:
	if f&-129 != 67 {
		goto aF
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cA
	Fn9060(m, b+3712, b+800, b+784)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cC
	goto d
E:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aG
	}
	K = 0
aH:
	g = K
	goto ae
aG:
	K = -1
	goto aH
F:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	Fn9878(m, b+1600, b+768, b+752)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
af:
	if j&4398046511104 != 0 {
		N = b + 3712
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
aF:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	Fn9878(m, b+3712, b+832, b+816)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cI
	goto d
e:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aq
	goto f
ah:
	if O&-129 != 67 {
		goto aI
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	Fn9060(m, b+3712, b+688, b+672)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cQ
	goto G
ai:
	if k&4398046511104 != 0 {
		Q = b + 3712
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
aI:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	Fn9878(m, b+3712, b+720, b+704)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cU
	goto G
g:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c4
	goto ak
h:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = de
	Fn9559(m, b+3712, b+576, b+560)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dg
	goto H
al:
	if ay != 1 {
		goto h
	}
	if ax != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_add(fo, fp)
	goto H
i:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = az
	goto j
am:
	if f&-129 != 67 {
		goto aJ
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ds
	Fn9060(m, b+3712, b+480, b+464)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = du
	goto k
I:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aK
	}
	R = 0
aL:
	h = R
	goto an
aK:
	R = -1
	goto aL
J:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dm
	Fn9878(m, b+3712, b+448, b+432)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = do
	goto k
ao:
	if l&4398046511104 != 0 {
		T = b + 3712
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
aJ:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dy
	Fn9878(m, b+3712, b+512, b+496)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dA
	goto k
l:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aG
	goto m
aq:
	if U&-129 != 67 {
		goto aM
	}
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aD
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	Fn9060(m, b+3712, b+368, b+352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dK
	goto K
ar:
	if n&4398046511104 != 0 {
		W = b + 3712
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
aM:
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aF
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	Fn9878(m, b+3712, b+400, b+384)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dO
	goto K
n:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aJ
	goto o
au:
	if f&-129 != 67 {
		goto aN
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d6
	Fn9060(m, b+3712, b+272, b+256)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d8
	goto p
L:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aO
	}
	Y = 0
aP:
	i = Y
	goto av
aO:
	Y = -1
	goto aP
M:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
	Fn9878(m, b+3712, b+240, b+224)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d2
	goto p
aw:
	if o&4398046511104 != 0 {
		aa = b + 3712
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
aN:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ec
	Fn9878(m, b+3712, b+304, b+288)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ee
	goto p
q:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aQ
	goto r
ay:
	if ab&-129 != 67 {
		goto aQ
	}
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aN
	el = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn9060(m, b+3712, b+160, b+144)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eo
	goto N
az:
	if p&4398046511104 != 0 {
		ad = b + 3712
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto r
aQ:
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aP
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn9878(m, b+3712, b+192, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = es
	goto N
s:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eC
	goto aB
t:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eM
	Fn9559(m, b+3712, b+48, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aD
aC:
	if aY != 1 {
		goto t
	}
	if aX != 1 {
		goto t
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aZ = 1
	bb = base.F64_add(fv, fw)
	goto aE
u:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	fD = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	u = ff
	J = fD
	goto D
A:
	w = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	s = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if s&-129 != 67 {
		goto aR
	}
	q = -32
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	if b9 != base.I32_trunc_sat_f64_u(w) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = 0
aT:
	ae = q + 4
	if ae != 0 {
		q = ae
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = w
O:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eV
	Fn9558(m, b+3712, b+1056, b+1040)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto u
V:
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_ne(fy, float64(-1)) != 0 {
		goto W
	}
	goto A
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = s
	if s != 1 {
		goto O
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eR != 1 {
		goto O
	}
	fz = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = 1
	J = base.F64_add(w, fz)
	goto D
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = t
	if t != 1 {
		goto B
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if e0 != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_add(x, fA)
	ag = 1
	goto aa
C:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fe
	Fn9558(m, b+3712, b+912, b+896)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto u
	goto u
}
