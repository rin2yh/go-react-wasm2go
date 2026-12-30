package p43

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p42"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, L, n, a8, a9, z, o, ba, c, ae, af int32
	var bb, N, A, p, bc, d, ag, ah, bd, O, B, q, be, e, ai, aj int32
	var bf, P, C, r, bg, f, ak, al, bh, Q, D, s, bi, g, am, an int32
	var bj, R, E, t, bk, h, ao, ap, bl, S, F, u, bm, i, aq, ar int32
	var bn, T, G, v, bo, j, as, at, bp, U, bq, au, br, bs, av, bt int32
	var bu, bv, bw, H, w, bx, k, aw, ax, by, V, bz, bA, bB, bC, bD int32
	var bE, bF, I, x, bG, l, ay, az, bH, J, bI, aA, bJ, bK int32
	var y, bL, bM, bN, bO, aB, W, bP, bQ, aC, aD, bR, bS, bT, bU, bV int64
	var X, bW, bX, aE, aF, bY, bZ, b0, b1, b2, Y, b3, b4, aG, aH, b5 int64
	var b6, b7, b8, b9, Z, ca, cb, aI, aJ, cc, cd, ce, cf, cg, aa, ch int64
	var ci, aK, aL, cj, ck, cl, cm, cn, ab, co, cp, aM, aN, cq, cr, cs int64
	var ct, cu, ac, cv, cw, aO, aP, cx, cy, cz, cA, cB, ad, cC, cD, aQ int64
	var aR, cE, cF, cG, cH, cI, aS, cJ, aT, cK, cL, cM, aU, aV, cN, cO int64
	var aW, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, aX, aY, c6, c7, aZ, c8, c9, da, db, dc, a0, dd, de, df int64
	var a1 int64
	var K, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK float64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, a2, dW float64
	_, _ = a8, a9
	a3 = m.G0
	b = a3 - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+768)) < 131073 {
		goto o
	}
	Fn936(m, b+768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
o:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	Fn613(m, b+752, l1, b+512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	Fn2647(m, b+752, b+496, 87808, 1138328)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if aB != 1 {
		goto r
	}
	if base.F64_eq(K, float64(3)) != 0 {
		goto p
	}
	if base.F64_eq(K, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(K, float64(27)) != 0 {
		goto c
	}
	if base.F64_ne(K, float64(5)) != 0 {
		goto d
	}
c:
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	Fn107(m, b+560, l1, b+16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
b:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	m.G0 = b + 2816
	return
a:
	return
q:
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	Fn31(m, b+560, l1, b+128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn30(m, b+560, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	I = b + 112
	x = b + 96
	bG = m.G0
	l = bG - 32
	m.G0 = l
	aZ = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if aZ != 1 {
		goto s
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dS = *(*float64)(unsafe.Add(a, uint32(I)))
	dT = *(*float64)(unsafe.Add(a, uint32(x)))
	J = base.B2i32(c8 == 1) & base.F64_eq(dS, dT)
e:
	m.G0 = l + 32
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	if J != 0 {
		goto t
	}
	a2 = float64(1)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a2
	if J != 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bI + l1
	dW = *(*float64)(unsafe.Add(a, uint32(aA)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dW
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	dd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	Fn103(m, b+560, l1, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
v:
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	Fn2647(m, b+736, b+224, 68472, 1138904)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	Fn29(m, b+560, l1, b+208)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
w:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	Fn33(m, b+560, l1, b+272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
x:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	Fn31(m, b+560, l1, b+320)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
y:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	Fn2647(m, b+736, b+416, 87960, 1138832)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	cN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	H = b + 400
	w = b + 384
	bx = m.G0
	k = bx - 32
	m.G0 = k
	aW = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aW != 1 {
		goto z
	}
	cP = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dO = *(*float64)(unsafe.Add(a, uint32(H)))
	dP = *(*float64)(unsafe.Add(a, uint32(w)))
	V = base.B2i32(cP == 1) & base.F64_eq(dO, dP)
f:
	m.G0 = k + 32
	if V != 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	Fn31(m, b+560, l1, b+368)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
A:
	Fn23(m, b+560, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
p:
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	av = bs + l1
	dN = *(*float64)(unsafe.Add(a, uint32(av)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dN
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(av)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	cK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	Fn29(m, b+560, l1, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn23(m, b+560, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
d:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	bP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bQ
	aC = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	z = b + 480
	o = b + 464
	ba = m.G0
	c = ba - 32
	m.G0 = c
	aD = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aD != W {
		goto B
	}
	bR = *(*int64)(unsafe.Add(a, uint32(o)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(z)))
	dh = *(*float64)(unsafe.Add(a, uint32(o)))
	N = base.B2i32(bR == 1) & base.F64_eq(dg, dh)
g:
	m.G0 = c + 32
	if N != 0 {
		goto A
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	aE = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	A = b + 448
	p = b + 432
	bc = m.G0
	d = bc - 32
	m.G0 = d
	aF = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if aF != X {
		goto C
	}
	bY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	dk = *(*float64)(unsafe.Add(a, uint32(A)))
	dl = *(*float64)(unsafe.Add(a, uint32(p)))
	O = base.B2i32(bY == 1) & base.F64_eq(dk, dl)
h:
	m.G0 = d + 32
	if O != 0 {
		goto y
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	aG = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	B = b + 352
	q = b + 336
	be = m.G0
	e = be - 32
	m.G0 = e
	aH = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if aH != Y {
		goto D
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	do = *(*float64)(unsafe.Add(a, uint32(B)))
	dp = *(*float64)(unsafe.Add(a, uint32(q)))
	P = base.B2i32(b5 == 1) & base.F64_eq(do, dp)
i:
	m.G0 = e + 32
	if P != 0 {
		goto x
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	aI = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	C = b + 304
	r = b + 288
	bg = m.G0
	f = bg - 32
	m.G0 = f
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if aJ != Z {
		goto E
	}
	cc = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(C)))
	dt = *(*float64)(unsafe.Add(a, uint32(r)))
	Q = base.B2i32(cc == 1) & base.F64_eq(ds, dt)
j:
	m.G0 = f + 32
	if Q != 0 {
		goto w
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ch = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	aK = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	D = b + 256
	s = b + 240
	bi = m.G0
	g = bi - 32
	m.G0 = g
	aL = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if aL != aa {
		goto F
	}
	cj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dw = *(*float64)(unsafe.Add(a, uint32(D)))
	dx = *(*float64)(unsafe.Add(a, uint32(s)))
	R = base.B2i32(cj == 1) & base.F64_eq(dw, dx)
k:
	m.G0 = g + 32
	if R != 0 {
		goto v
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	aM = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	E = b + 192
	t = b + 176
	bk = m.G0
	h = bk - 32
	m.G0 = h
	aN = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if aN != ab {
		goto G
	}
	cq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dA = *(*float64)(unsafe.Add(a, uint32(E)))
	dB = *(*float64)(unsafe.Add(a, uint32(t)))
	S = base.B2i32(cq == 1) & base.F64_eq(dA, dB)
l:
	m.G0 = h + 32
	if S != 0 {
		goto q
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	aO = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	F = b + 160
	u = b + 144
	bm = m.G0
	i = bm - 32
	m.G0 = i
	aP = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if aP != ac {
		goto H
	}
	cx = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dE = *(*float64)(unsafe.Add(a, uint32(F)))
	dF = *(*float64)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(cx == 1) & base.F64_eq(dE, dF)
m:
	m.G0 = i + 32
	if T != 0 {
		goto q
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	aQ = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	G = b + 64
	v = b + 48
	bo = m.G0
	j = bo - 32
	m.G0 = j
	aR = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if aR != ad {
		goto I
	}
	cE = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dI = *(*float64)(unsafe.Add(a, uint32(G)))
	dJ = *(*float64)(unsafe.Add(a, uint32(v)))
	U = base.B2i32(cE == 1) & base.F64_eq(dI, dJ)
n:
	m.G0 = j + 32
	if U == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	au = bq + l1
	dM = *(*float64)(unsafe.Add(a, uint32(au)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dM
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(au)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	Fn29(m, b+560, l1, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
r:
	L = base.I32_trunc_sat_f64_u(K)
	n = base.I32_wrap_i64(aB)
	a8 = base.B2i32(n != 1)
	if n != 1 {
		goto J
	}
	if L == 3 {
		goto p
	}
J:
	if n != 1 {
		goto K
	}
	if L == 26 {
		goto c
	}
K:
	a9 = base.B2i32(n != 1)
	if n != 1 {
		goto L
	}
	if L == 27 {
		goto c
	}
L:
	if n != 1 {
		goto d
	}
	if L == 5 {
		goto c
	}
	goto d
B:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+8))
	af = base.I32_wrap_i64(aD)
	if af&-129 != 67 {
		goto M
	}
	if ae&-129 == 67 {
		bS = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(c))) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bV
		bb = Fn2629(m, c+16, c)
		a = m.M
		N = bb
		goto g
	}
M:
	if af != ae {
		N = 0
		goto g
	}
	di = *(*float64)(unsafe.Add(a, uint32(z)))
	dj = *(*float64)(unsafe.Add(a, uint32(o)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(di) == base.I32_trunc_sat_f64_u(dj))
	goto g
C:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = base.I32_wrap_i64(aF)
	if ah&-129 != 67 {
		goto N
	}
	if ag&-129 == 67 {
		bZ = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bZ
		b0 = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(d))) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = b2
		bd = Fn2629(m, d+16, d)
		a = m.M
		O = bd
		goto h
	}
N:
	if ah != ag {
		O = 0
		goto h
	}
	dm = *(*float64)(unsafe.Add(a, uint32(A)))
	dn = *(*float64)(unsafe.Add(a, uint32(p)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(dm) == base.I32_trunc_sat_f64_u(dn))
	goto h
D:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = base.I32_wrap_i64(aH)
	if aj&-129 != 67 {
		goto O
	}
	if ai&-129 == 67 {
		b6 = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(e))) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = b9
		bf = Fn2629(m, e+16, e)
		a = m.M
		P = bf
		goto i
	}
O:
	if aj != ai {
		P = 0
		goto i
	}
	dq = *(*float64)(unsafe.Add(a, uint32(B)))
	dr = *(*float64)(unsafe.Add(a, uint32(q)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(dq) == base.I32_trunc_sat_f64_u(dr))
	goto i
E:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = base.I32_wrap_i64(aJ)
	if al&-129 != 67 {
		goto P
	}
	if ak&-129 == 67 {
		cd = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cg
		bh = Fn2629(m, f+16, f)
		a = m.M
		Q = bh
		goto j
	}
P:
	if al != ak {
		Q = 0
		goto j
	}
	du = *(*float64)(unsafe.Add(a, uint32(C)))
	dv = *(*float64)(unsafe.Add(a, uint32(r)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(du) == base.I32_trunc_sat_f64_u(dv))
	goto j
F:
	am = *(*int32)(unsafe.Add(a, uint32(s)+8))
	an = base.I32_wrap_i64(aL)
	if an&-129 != 67 {
		goto Q
	}
	if am&-129 == 67 {
		ck = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = ck
		cl = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = cn
		bj = Fn2629(m, g+16, g)
		a = m.M
		R = bj
		goto k
	}
Q:
	if an != am {
		R = 0
		goto k
	}
	dy = *(*float64)(unsafe.Add(a, uint32(D)))
	dz = *(*float64)(unsafe.Add(a, uint32(s)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(dy) == base.I32_trunc_sat_f64_u(dz))
	goto k
G:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ap = base.I32_wrap_i64(aN)
	if ap&-129 != 67 {
		goto R
	}
	if ao&-129 == 67 {
		cr = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = cs
		ct = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cu
		bl = Fn2629(m, h+16, h)
		a = m.M
		S = bl
		goto l
	}
R:
	if ap != ao {
		S = 0
		goto l
	}
	dC = *(*float64)(unsafe.Add(a, uint32(E)))
	dD = *(*float64)(unsafe.Add(a, uint32(t)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(dC) == base.I32_trunc_sat_f64_u(dD))
	goto l
H:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ar = base.I32_wrap_i64(aP)
	if ar&-129 != 67 {
		goto S
	}
	if aq&-129 == 67 {
		cy = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = cy
		cz = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cB
		bn = Fn2629(m, i+16, i)
		a = m.M
		T = bn
		goto m
	}
S:
	if ar != aq {
		T = 0
		goto m
	}
	dG = *(*float64)(unsafe.Add(a, uint32(F)))
	dH = *(*float64)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(dG) == base.I32_trunc_sat_f64_u(dH))
	goto m
I:
	as = *(*int32)(unsafe.Add(a, uint32(v)+8))
	at = base.I32_wrap_i64(aR)
	if at&-129 != 67 {
		goto T
	}
	if as&-129 == 67 {
		cF = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cI
		bp = Fn2629(m, j+16, j)
		a = m.M
		U = bp
		goto n
	}
T:
	if at != as {
		U = 0
		goto n
	}
	dK = *(*float64)(unsafe.Add(a, uint32(G)))
	dL = *(*float64)(unsafe.Add(a, uint32(v)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(dK) == base.I32_trunc_sat_f64_u(dL))
	goto n
z:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ax = base.I32_wrap_i64(aW)
	if ax&-129 != 67 {
		goto U
	}
	if aw&-129 == 67 {
		cQ = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = cS
		cT = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cT
		by = Fn2629(m, k+16, k)
		a = m.M
		V = by
		goto f
	}
U:
	if ax != aw {
		V = 0
		goto f
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(H)))
	dR = *(*float64)(unsafe.Add(a, uint32(w)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(dQ) == base.I32_trunc_sat_f64_u(dR))
	goto f
s:
	ay = *(*int32)(unsafe.Add(a, uint32(x)+8))
	az = base.I32_wrap_i64(aZ)
	if az&-129 != 67 {
		goto V
	}
	if ay&-129 == 67 {
		c9 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = c9
		da = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = da
		db = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(l))) = db
		dc = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = dc
		bH = Fn2629(m, l+16, l)
		a = m.M
		J = bH
		goto e
	}
V:
	if az != ay {
		J = 0
		goto e
	}
	dU = *(*float64)(unsafe.Add(a, uint32(I)))
	dV = *(*float64)(unsafe.Add(a, uint32(x)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(dU) == base.I32_trunc_sat_f64_u(dV))
	goto e
t:
	a2 = float64(0)
	goto u
}
func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var U, b, V, W, X, Y, v, w, x, Z, aa, ab, n, i, ac, ad int32
	var ae, y, af, ag, ah, ai, z, aj, ak, al, am, an, A, ao, ap, B int32
	var C, aq, ar, D, E, as, at, au, av, aw, F, ax, ay, G, az int32
	var j, aA, aB, aC, aD, aE, aF, aG, H, aH, o, aI, aJ, aK, aL, p int64
	var aM, aN, k, c, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, I, J, bc int64
	var bd, e, be, bf, bg, bh, bi, bj, bk, bl, l, bm, bn, K int64
	var h, L, q, N, O, r, s, bo, f, bp, g, P, t, Q, R, u float64
	var S, T float64
	_ = af
	U = m.G0
	b = U - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+656)) < 131073 {
		goto c
	}
	Fn936(m, b+656)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	Fn2647(m, b+640, b+464, 88032, 1257416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aC == 1 {
		v = b + 640
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	Fn1034(m, b+608, b+448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = b + 608
j:
	h = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
l:
	if x&10256 == 0 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Fn2647(m, b+608, b+432, 87864, 1257488)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+608))
	H = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l6))) = O
	if base.I32_wrap_i64(H) != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto d
	}
m:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	n = ab + 619
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	i = aa
	o = aH
e:
	if base.I32_wrap_i64(o) != 9 {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	Fn1132(m, b+576, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	r = *(*float64)(unsafe.Add(a, uint32(b)+576))
	p = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = r
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	Fn2647(m, b+576, b+384, 87808, 1257632)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+576))
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if k != 1 {
		goto p
	}
	if base.F64_eq(s, float64(22)) != 0 {
		goto f
	}
	if base.F64_eq(s, float64(24)) != 0 {
		goto g
	}
h:
	if i&1 == 0 {
		au = 0
		av = Fn2516(m, au, 6)
		a = m.M
		aw = *(*int32)(unsafe.Add(a, _consts[1]))
		F = av + aw
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(F))) = n
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn71(m, b+576, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn2647(m, b+576, b, 87832, 1259432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l6))) = T
	G = 1
	if base.I32_wrap_i64(l) != 7 {
		i = G
		o = l
		goto e
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		i = G
		o = l
		goto e
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto q
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
r:
	m.G0 = b + 2704
	return
a:
	return
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		w = 0
		goto s
	}
	L = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), L)), h)
	if base.F64_lt(q, float64(0)) != 0 {
		goto t
	}
	N = q
u:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
s:
	x = w
	goto l
t:
	N = base.F64_add(q, L)
	goto u
n:
	aK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	Fn2647(m, b+576, b+416, 32888, 1257560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
i:
	if E&2048 == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	Fn2647(m, b+576, b+192, 87848, 1259360)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	Fn68(m, b+576, l2, b+176, b+160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		D = 0
		goto w
	}
	R = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), R)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto x
	}
	S = u
y:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
w:
	E = D
	goto i
f:
	if i&1 == 0 {
		al = 0
		am = Fn2516(m, al, 6)
		a = m.M
		an = *(*int32)(unsafe.Add(a, _consts[1]))
		A = am + an
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(A))) = n
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	Fn71(m, b+576, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p == 1 {
		g = r
		goto z
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	Fn1034(m, b+576, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = bp
z:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
B:
	if C&2048 == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	Fn2647(m, b+592, b+48, 87848, 1258712)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	Fn67(m, b+576, l2, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
g:
	if i&1 == 0 {
		ag = 0
		ah = Fn2516(m, ag, 6)
		a = m.M
		ai = *(*int32)(unsafe.Add(a, _consts[1]))
		z = ah + ai
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(z))) = n
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn71(m, b+576, b+288, l2, b+272, b+256, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if p == 1 {
		f = r
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	Fn1034(m, b+576, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = bo
C:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
	goto i
p:
	y = base.I32_trunc_sat_f64_u(s)
	af = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto D
	}
	if y == 22 {
		goto f
	}
D:
	if base.I32_wrap_i64(k) != 1 {
		goto h
	}
	if y != 24 {
		goto h
	}
	goto g
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		B = 0
		goto E
	}
	P = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), P)), g)
	if base.F64_lt(t, float64(0)) != 0 {
		goto F
	}
	Q = t
G:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
E:
	C = B
	goto B
F:
	Q = base.F64_add(t, P)
	goto G
x:
	S = base.F64_add(u, R)
	goto y
q:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto r
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, al, am, an, n, o, p, ao, ap, aq, q int32
	var r, s, ar, as, at, au, t, u, v, av, aw, ax, ay, az, aA, aB int32
	var w, x, y, aC, aD, aE, aF, c, z, aG, A, aH, B, C, aI, aJ int32
	var aK int32
	var d, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, D, E, aW, aX int64
	var aY, aZ, a0, F, a1, a2, a3, G, H, a4, a5, a6, a7, a8, I, a9 int64
	var ba, bb, bc, bd, be, bf, J, bg, bh, K, bi, bj, L, N, bk, bl int64
	var O, bm, bn, bo, P, bp, bq, br, Q, R, bs, bt, S, bu int64
	var e, T, i, U, f, V, j, W, g, X, k, Y, Z, aa, ab, ac float64
	var h, ad, l, ae, af, bv, bw float64
	ag = m.G0
	b = ag - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+576)) < 131073 {
		goto f
	}
	Fn936(m, b+576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	Fn2647(m, b+560, b+368, 68472, 1376576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	ak = Fn2628(m, b+352, 88224, 10)
	a = m.M
	if ak == 0 {
		goto h
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn2647(m, b+544, b+336, 97280, 1376648)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	Fn2647(m, b+528, b+320, 98288, 1376720)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aT == 1 {
		n = b + 528
		goto i
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn1034(m, b+2624, b+304)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = b + 2624
i:
	e = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
k:
	if p&4 == 0 {
		goto l
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto m
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	E = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn1172(m, b+512, b+64, b+48, -1554927784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aY == 1 {
		q = b + 512
		goto n
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn1034(m, b+464, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = b + 464
n:
	f = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(s & -16777217)
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn1564(m, b+2624, b+16, 32888, b, 1376792, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2640
	return
a:
	return
c:
	R = 37
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	af = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = af
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aF + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2432)) = uint8(z)
	bv = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(c)+2424)) = bv
	if uint32(z) < 3 {
		goto d
	}
	aG = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == aG {
		goto d
	}
	if uint32(l1) < uint32(A) {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(l1) >> 5)
	C = aH + B&134217472 + B&224
	bs = *(*int64)(unsafe.Add(a, uint32(C)))
	bt = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bt^-1) == 0 {
		goto d
	}
q:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(l1)>>9)))) = uint8(aJ)
d:
	bw = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bw
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	Fn2534(m, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2536(m, 42, 67584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 67584)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto r
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	H = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	Fn1172(m, b+512, b+288, b+272, -1554927784)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if a6 == 1 {
		t = b + 512
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn1034(m, b+464, b+256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = b + 464
s:
	g = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(v | 16777216)
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	Fn1564(m, b+2624, b+240, 32888, b+224, 1376864, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn85(m, b+2624, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(J+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto e
	}
	goto b
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		o = 0
		goto w
	}
	T = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto x
	}
	U = i
y:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
w:
	p = o
	goto k
x:
	U = base.F64_add(i, T)
	goto y
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		r = 0
		goto z
	}
	V = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), V)), f)
	if base.F64_lt(j, float64(0)) != 0 {
		goto A
	}
	W = j
B:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
z:
	s = r
	goto p
A:
	W = base.F64_add(j, V)
	goto B
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto C
	}
	X = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), X)), g)
	if base.F64_lt(k, float64(0)) != 0 {
		goto D
	}
	Y = k
E:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
C:
	v = u
	goto u
D:
	Y = base.F64_add(k, X)
	goto E
e:
	Fn83(m, b+2624, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(K+-1) {
		goto F
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto g
	}
	goto c
v:
	if J == 0 {
		goto e
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	ax = Fn2522(m, b+192)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto e
g:
	L = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1172(m, b+2624, b+160, b+144, -1554927784)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	if O == 1 {
		w = b + 512
		goto G
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	Fn1034(m, b+464, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = b + 464
G:
	h = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
I:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(y | 8192)
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn1564(m, b+2624, b+112, 32888, b+96, 1377224, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
F:
	if K == 0 {
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	az = Fn2522(m, b+176)
	a = m.M
	if az == 0 {
		goto c
	}
	goto g
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		x = 0
		goto J
	}
	ad = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(l, float64(0)) != 0 {
		goto K
	}
	ae = l
L:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
J:
	y = x
	goto I
K:
	ae = base.F64_add(l, ad)
	goto L
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, an, l, ao, ap, aq, ar, as, at, C, au, av, aw int32
	var ax, ay, az, D, aA, E, aB, F, G, n, i, aC, aD, aE, aF, j int32
	var aG, aH, k, H, I, J, d, aI, aJ, K, aK, aL, c, aM, h, o int32
	var L, p, aN, aO, aP, q, r, s, aQ, aR, N, O, aS, aT, aU, aV int32
	var aW, aX, aY int32
	var e, aZ, a0, t, P, u, v, Q, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, R, S, bB int64
	var T, bC, bD, bE, bF, bG, U, V, bH, w, bI, bJ, bK, bL, x, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, W, X, bU, bV, bW, bX, Y int64
	var Z, aa, y, z, ab, ac, bY, bZ, b0, b1, b2, g, b3, b4, ad, ae float64
	var b5, b6, af, ag, b7, A, ah, B, ai, aj float64
	ak = m.G0
	b = ak - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+432)) < 131073 {
		goto d
	}
	Fn936(m, b+432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	Fn143(m, b+416, b+320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = float64(0)
	y = aa
	u = t
	z = aa
	v = t
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(Q+-1) {
		goto p
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto e
	}
f:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
q:
	m.G0 = b + 2496
	return
a:
	return
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn2647(m, b+2480, b+288, 72696, 1228256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if a5 != 1 {
		goto g
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.F64_ne(bY, float64(3)) != 0 {
		goto g
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn2647(m, b+384, b+272, 92896, 1228328)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ar != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	as = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(bZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(as)
	C = 1
s:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if bd != 1 {
		goto h
	}
	if C == 0 {
		goto h
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = 1
	g = base.F64_add(b0, b1)
t:
	if u != 1 {
		goto i
	}
	if P != 1 {
		goto i
	}
	if base.F64_le(y, Z) != 0 {
		goto j
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = g
	af = g
	U = f
	V = f
	ag = g
u:
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	A = b7
	w = bH
v:
	if 1 < uint64(w+-1) {
		goto w
	}
	ah = float64(0)
	if base.F64_gt(A, ah)|base.F64_lt(A, ah) == 1 {
		goto k
	}
l:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
x:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn143(m, b+2480, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	y = ag
	u = V
	z = af
	v = U
	goto o
p:
	if Q == 0 {
		goto f
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	ao = Fn2522(m, b+304)
	a = m.M
	if ao == 0 {
		goto f
	}
	goto e
g:
	af = z
	U = v
	V = u
	ag = y
	goto u
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	Fn1723(m, b+368, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	C = base.B2i32(bc == 1)
	goto s
h:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	Fn1534(m, b+2480, b+240, b+224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	f = bi
	g = b2
	goto t
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f
	if f != 1 {
		goto m
	}
	if P != 1 {
		goto m
	}
	if base.F64_ge(g, Z) == 0 {
		goto b
	}
y:
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bt == 1 {
		D = l3
		goto z
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	Fn1034(m, b+2480, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = b + 2480
z:
	b3 = *(*float64)(unsafe.Add(a, uint32(D)))
	if v == 1 {
		ad = z
		goto A
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	Fn1034(m, b+352, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	ad = b4
A:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	ae = base.F64_sub(b3, ad)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ae
	E = b + 2480
	aB = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	n = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if uint32(aC) <= uint32(i) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = i + G
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(i)>>4)))) = uint8(aE)
	j = i
C:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(j)
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aH + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	H = j + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto D
	}
	J = I
E:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	by = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = l + base.I32_trunc_sat_f64_u(b5)
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = b6
	bA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bA)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ae
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aJ)
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if K != 0 {
		goto F
	}
	aK = 0
	aL = m.G0
	c = aL - 32
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	o = Fn2607(m, h, h)
	a = m.M
	L = h << 3
	if L == aK {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+aN, p+98784, L)
G:
	if h < 1 {
		goto H
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	q = 98784
	r = aO
	s = aP
I:
	R = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if R&-8796093022208 != -1618481116086272 {
		N = s
		goto J
	}
	aQ = Fn2616(m, base.I32_wrap_i64(R))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aQ)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	bB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	Fn2613(m, o, r, c)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aR
J:
	O = r + 1
	if h != O {
		q = q + 8
		r = O
		s = N
		goto I
	}
H:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	bC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	Fn1489(m, b+2480, b+112, 1063304, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
K:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto q
i:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	av = Fn2641(m, b+208, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 < av {
		goto b
	}
	goto j
m:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	ax = Fn2641(m, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 1 < uint32(ax) {
		goto b
	}
	goto y
B:
	aF = Fn2538(m, G, 7)
	a = m.M
	j = aF
	goto C
D:
	J = H
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto K
k:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	Fn2647(m, b+2480, b+64, 97032, 1228400)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = B
	if 1 < uint64(x+-1) {
		goto L
	}
	ai = float64(0)
	if base.F64_gt(B, ai)|base.F64_lt(B, ai) == 1 {
		goto c
	}
n:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	Fn2647(m, b+2480, b+16, 91776, 1228544)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aj
	A = aj
	w = W
	goto v
w:
	if w == 0 {
		goto l
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	aT = Fn2522(m, b+80)
	a = m.M
	if aT == 0 {
		goto l
	}
	goto k
c:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	Fn2647(m, b+400, b+32, 97032, 1228472)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	goto x
L:
	if x == 0 {
		goto n
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	aV = Fn2522(m, b+48)
	a = m.M
	if aV == 0 {
		goto n
	}
	goto c
	goto c
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bf, b, bg, bh, x, P, Q, y, p, bi, bj, bk, bl, c, bm, q int32
	var R, S, bn, T, bo, U, z, bp, bq, V, br, k, bs, W, bt, X int32
	var Y, bu, bv, bw, Z, bx, aa, ab, by, bz, bA, ac, bB, ad, ae, bC int32
	var bD, bE, bF, bG, bH, af, n, ag, bI, bJ, ah, bK, ai, bL, aj, bM int32
	var A, ak, al, bN, am, bO, B, an, ao, bP, ap, bQ, C, aq, ar, bR int32
	var as, bS, D, at, au, bT, av, bU, E, aw, ax, bV, ay, az, aA, F int32
	var r, bW, bX, bY, o, s, aB, bZ, aC, b0, G, aD, aE, b1, b2, aF int32
	var b3, b4, b5 int32
	var t, aG, u, b6, b7, H, b8, b9, aH, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, aI, aJ, ck, I, v, aK, aL, aM, aN, J, aO, aP, aQ int64
	var aR, K, aS, aT, aU, aV, L, aW, aX, aY, N, aZ, a0, a1, O, cl int64
	var cm, cn, co, cp, cq, a2, a3, a4, a5, a6, a7, a8, a9, w, ba, l int64
	var bb, bc, bd, cr, d, cs, ct, cu, cv int64
	var e, be, cw, cx, g, cy, h, i, cz, f, j float64
	bf = m.G0
	b = bf - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bg-(b+528)) < 131073 {
		goto i
	}
	Fn936(m, b+528)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[7]))))
	y = P * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(bi) <= uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = p + Q
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	bk = 37
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(p)>>4)))) = uint8(bk)
	c = p
y:
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bm+c))) = l1
	q = c + 32
	R = 0
z:
	S = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bn + q
	*(*uint8)(unsafe.Add(a, uint32(T+-16))) = uint8(S)
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(T+-24))) = aG
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bo + q
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(U+-8))) = aG
	z = R + 2
	if 2 != z {
		q = q + 32
		R = z
		goto z
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bq + c + z<<4
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(bp)
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(br+c)+4)) = 3
	k = x + c
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto b
	}
	bs = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if W == bs {
		goto b
	}
	if uint32(c) < uint32(W) {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	X = int32(uint32(c) >> 5)
	Y = bt + X&134217472 + X&224
	b6 = *(*int64)(unsafe.Add(a, uint32(Y)))
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b7^-1) == 0 {
		goto b
	}
A:
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(c)>>9)))) = uint8(bv)
b:
	be = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = be
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto c
	}
	bw = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z == bw {
		goto c
	}
	if uint32(c) < uint32(Z) {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = int32(uint32(c) >> 5)
	ab = bx + aa&134217472 + aa&224
	b8 = *(*int64)(unsafe.Add(a, uint32(ab)))
	b9 = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if b8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b9^-1) == 0 {
		goto c
	}
B:
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(c)>>9)))) = uint8(bz)
c:
	cw = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = cw
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto d
	}
	bA = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if ac == bA {
		goto d
	}
	if uint32(c) < uint32(ac) {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = int32(uint32(c) >> 5)
	ae = bB + ad&134217472 + ad&224
	ca = *(*int64)(unsafe.Add(a, uint32(ae)))
	cb = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cb^-1) == 0 {
		goto d
	}
C:
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(c)>>9)))) = uint8(bD)
d:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	Fn2647(m, b+512, b+248, 87808, 1176416)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if ce != 1 {
		goto j
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(cx, float64(5)) != 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	Fn170(m, b+512, bF, b+232)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	Fn2647(m, b+496, b+216, 88840, 1176776)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(af)
	n = x + af
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3200)))
	g = *(*float64)(unsafe.Add(a, uint32(b)+496))
	cy = *(*float64)(unsafe.Add(a, uint32(n)+3192))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cy
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	h = *(*float64)(unsafe.Add(a, uint32(n)+472))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+480)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	if H&4294967295 != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(be) != 0 {
		goto k
	}
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3216)))
	cz = *(*float64)(unsafe.Add(a, uint32(n)+3208))
	f = cz
	I = ck
D:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aK = u + -1
	if 3 < uint64(aK) {
		goto e
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto E
	}
	aL = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aL) {
		goto F
	}
	aM = aL
G:
	J = aM
l:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aO = aI + -1
	if 3 < uint64(aO) {
		goto f
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto H
	}
	aP = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aP) {
		goto I
	}
	aQ = aP
J:
	K = aQ
m:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	aS = aJ + -1
	if 3 < uint64(aS) {
		goto g
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto K
	}
	aT = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aT) {
		goto L
	}
	aU = aT
M:
	L = aU
n:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	switch ag + -1 {
	case 0:
		goto N
	default:
	case 3:
		goto O
	}
P:
	N = base.I64_extend_i32_u(ag)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
o:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	switch base.I32_wrap_i64(I) + -1 {
	case 0:
		goto Q
	default:
	case 3:
		goto R
	}
S:
	O = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	cl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	Fn1751(m, b+264, b+200, b+184, b+168, 5, b+280)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
		*(*int64)(unsafe.Add(a, uint32(l0))) = a2
		m.G0 = b + 2576
		return
	}
a:
	return
x:
	bl = Fn2538(m, Q, 37)
	a = m.M
	c = bl
	goto y
j:
	ay = 72
	az = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[7]))))
	F = az * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	if uint32(bW) <= uint32(r) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8]))) = r + aA
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(r)>>4)))) = uint8(ay)
	o = r
U:
	s = x + o
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	a3 = 4647081496748752896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	aB = b + 152
	j = *(*float64)(unsafe.Add(a, uint32(aB)))
	a5 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto h
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	a7 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(a7) {
		goto W
	}
	a8 = a7
X:
	w = a8
q:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = b2 + o
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	if w == 0 {
		goto Y
	}
	ba = w
Z:
	*(*int64)(unsafe.Add(a, uint32(aF+b1)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	bb = 4647081496748752896
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(o)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	cr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	Fn830(m, b+496, b+136, b+120, b+104, b+88)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	cs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	Fn1017(m, b+400, b+72, b+56, b+40, b+24)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	Fn2534(m, b+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = Fn2516(m, bI, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + bK
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ai))) = bJ + 457
	f = base.F64_convert_i32_u(ah)
	I = 6
	goto D
e:
	J = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
aa:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ab:
	J = base.I64_extend_i32_u(al) | -2212217395085312
	goto l
F:
	aM = 9221120237041090560
	goto G
r:
	bL = 0
	aj = Fn2516(m, bL, 4)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aj + bM
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(e, float64(0))
	if uint64(aN) < 4294967296 {
		goto ac
	}
	ak = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ak
	al = aj
	goto ab
ac:
	ak = 1
	goto ad
f:
	K = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
H:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ae:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
af:
	K = base.I64_extend_i32_u(ao) | -2212217395085312
	goto m
I:
	aQ = 9221120237041090560
	goto J
s:
	bN = 0
	am = Fn2516(m, bN, 4)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	B = am + bO
	aR = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(g, float64(0))
	if uint64(aR) < 4294967296 {
		goto ag
	}
	an = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = an
	ao = am
	goto af
ag:
	an = 1
	goto ah
g:
	L = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
K:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	ar = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aj:
	L = base.I64_extend_i32_u(ar) | -2212217395085312
	goto n
L:
	aU = 9221120237041090560
	goto M
t:
	bP = 0
	ap = Fn2516(m, bP, 4)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ap + bQ
	aV = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(i, float64(0))
	if uint64(aV) < 4294967296 {
		goto ak
	}
	aq = 2
al:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aq
	ar = ap
	goto aj
ak:
	aq = 1
	goto al
O:
	if base.F64_ge(h, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto P
	}
am:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
an:
	N = base.I64_extend_i32_u(au) | -2212217395085312
	goto o
N:
	aW = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aW) {
		goto ao
	}
	aX = aW
ap:
	N = aX
	goto o
ao:
	aX = 9221120237041090560
	goto ap
u:
	bR = 0
	as = Fn2516(m, bR, 4)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	D = as + bS
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(h, float64(0))
	if uint64(aY) < 4294967296 {
		goto aq
	}
	at = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = at
	au = as
	goto an
aq:
	at = 1
	goto ar
R:
	if base.F64_ge(f, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto S
	}
as:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
at:
	O = base.I64_extend_i32_u(ax) | -2212217395085312
	goto p
Q:
	aZ = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aZ) {
		goto au
	}
	a0 = aZ
av:
	O = a0
	goto p
au:
	a0 = 9221120237041090560
	goto av
v:
	bT = 0
	av = Fn2516(m, bT, 4)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	E = av + bU
	a1 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(f, float64(0))
	if uint64(a1) < 4294967296 {
		goto aw
	}
	aw = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aw
	ax = av
	goto at
aw:
	aw = 1
	goto ax
T:
	bY = Fn2538(m, aA, ay)
	a = m.M
	o = bY
	goto U
h:
	w = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
V:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
ay:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
az:
	w = base.I64_extend_i32_u(aE) | -2212217395085312
	goto q
W:
	a8 = 9221120237041090560
	goto X
w:
	bZ = 0
	aC = Fn2516(m, bZ, 4)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aC + b0
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(j, float64(0))
	if uint64(a9) < 4294967296 {
		goto aA
	}
	aD = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aD
	aE = aC
	goto az
aA:
	aD = 1
	goto aB
Y:
	ba = -2243003720663040
	goto Z
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, ag, u, d, i, ah, j, p, ai, v, w, x, aj int32
	var ak, y, k, al, l, q, am, z, A, B, an, ao, ap, aq, ar, as int32
	var at, au, C, h, av, aw, c, D, r, ax, ay, az, E, aA, aB, F int32
	var G, s, H, e, aC, n, t, aD, I, J, K, L, aE, N, aF, O int32
	var P, aG, aH, aI, aJ, aK int32
	var f, aL, aM, aN, aO, aP, aQ, aR, aS, aT, o, aU, aV, aW, aX, aY int64
	var Q, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, R, g, S int64
	var T, bb, bc, bd, be, bf, U, V, bg, bh, W, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, X int64
	var br, bs, bt, Y, Z, aa, ab, bu, bv, ac, bw float64
	ad = m.G0
	b = ad - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+336)) < 131073 {
		goto g
	}
	Fn936(m, b+336)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4607182418800017408
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aL == 7 {
		goto q
	}
	i = u
r:
	if i == 0 {
		j = u
		goto s
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ah
s:
	if j == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(p)>>16) != j {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	v = d + ai
	w = p & 65535
	x = w << 3
	*(*int64)(unsafe.Add(a, uint32(v+x+p&65528)+8)) = 4607182418800017408
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))) = uint8(aj)
t:
	y = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 7 {
		goto u
	}
	k = y
v:
	if k == 0 {
		l = y
		goto w
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = al
w:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(q)>>16) != l {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	z = d + am
	A = q & 65535
	B = A << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aR
	bt = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bt
x:
	o = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	if 1 < uint64(o+-1) {
		goto y
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto j
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto z
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
A:
	m.G0 = b + 2416
	return
a:
	return
B:
	Fn2536(m, 42, 67584)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = 37
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	F = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(F)
	G = d + F
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1104)))
	ac = *(*float64)(unsafe.Add(a, uint32(G)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(s) & 255
	H = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bi == 7 {
		goto C
	}
	e = H
D:
	if e == 0 {
		n = H
		goto E
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	n = aC
E:
	if n == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(t)>>16) != n {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	I = d + aD
	J = t & 65535
	K = 3
	L = J << (uint(K) % 32)
	*(*float64)(unsafe.Add(a, uint32(I+L+t&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(s)
	if uint32(s&255) < uint32(K) {
		goto c
	}
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if N == aE {
		goto l
	}
	if uint32(e) < uint32(N) {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	O = int32(uint32(e) >> 5)
	P = aF + O&134217472 + O&224
	bj = *(*int64)(unsafe.Add(a, uint32(P)))
	bk = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bk^-1) == 0 {
		goto l
	}
F:
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(e)>>9)))) = uint8(aH)
l:
	goto c
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn2647(m, b+288, b+96, 82440, 1105136)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch C {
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
		goto m
	default:
	}
	if C == 195 {
		goto m
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4665148671816368128
b:
	be = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	aA = Fn2628(m, b+64, 82504, 7)
	a = m.M
	if aA != 0 {
		goto e
	}
	if base.I32_wrap_i64(o) == 0 {
		goto B
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn1564(m, b+2400, b+48, 82440, b+32, 1105208, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
p:
	Fn2536(m, 42, 67584)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i = base.I32_trunc_sat_f64_u(br)
	goto r
h:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn1564(m, b+2400, b+240, 82224, b+224, 1104848, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
u:
	k = base.I32_trunc_sat_f64_u(bs)
	goto v
i:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn1558(m, b+2400, b+208, 82360, 1104920)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
j:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn2647(m, b+304, b+176, 82480, 1104992)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(Q+-1) {
		goto N
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto n
	}
	goto f
y:
	if o == 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	ao = Fn2522(m, b+192)
	a = m.M
	if ao == 0 {
		goto c
	}
	goto j
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	Fn2647(m, b+288, b+144, 82480, 1105064)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn1726(m, b+2400, b+128, b+112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
N:
	if Q == 0 {
		goto f
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	aq = Fn2522(m, b+160)
	a = m.M
	if aq == 0 {
		goto f
	}
	goto n
m:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4642648265865560064
	goto b
M:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	h = b + 272
	av = 0
	aw = m.G0
	c = aw - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(b+80)))
	r = D + base.I32_trunc_sat_f64_u(bu)
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if ax == av {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ay != 0 {
		goto P
	}
O:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
d:
	T = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	E = base.I32_wrap_i64(T)
	if E == 33 {
		goto Q
	}
	if E != 6 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
o:
	m.G0 = c + 48
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4679409337628622848
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4665131079630323712
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4657900691166068736
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4679408238116995072
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4658340495817179136
	goto b
P:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(D+az)))
	if g == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2517(m, c+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto o
Q:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bd
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bv = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bv))
	goto o
C:
	e = base.I32_trunc_sat_f64_u(bw)
	goto D
k:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	Fn1564(m, b+2400, b+16, 82416, b, 1105280, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
z:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto A
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, al, b, x, e, y, am, an, ao, ap, aq, z, j, ar, as, c int32
	var A, o, at, au, av, B, aw, ax, ay, n, C, k, az, aA, d, D int32
	var p, aB, aC, aD, E, aE, aF, aG, F, G, aH, aI, H, q, r, l int32
	var I, aJ, aK, J, aL, K, aM, L, N, f, O, aN, aO, aP, P, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, Q, R, s, S, T, a0, t int32
	var a1, a2, a3 int32
	var g, U, a4, a5, a6, V, h, W, X, a7, a8, a9, ba, bb, Y, Z int64
	var bc, bd, be, bf, aa, i, ab, ac, bg, bh, bi, bj, bk, bl, bm, ad int64
	var ae, af, bn, bo, ag, ah, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, ai, aj, u, v, bA, bB, bC, bD, bE, bF, bG, ak int64
	var bH, bI, bJ, bK, bL float64
	_, _, _, _, _, _ = aG, aI, aJ, aR, aT, aV
	w = 0
	al = m.G0
	b = al - 2560
	m.G0 = b
	x = -1
	e = w
	y = w
p:
	if x == 1 {
		f = e
		O = y
		goto f
	}
	if 33030144 <= uint32(b+496) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+496)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	Fn936(m, b+496)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	ao = Fn1393(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	Fn2647(m, b+464, b+264, 73664, 1055528)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+472))
	switch z {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 33:
		goto w
	case 67:
		goto h
	default:
	}
	if z == 195 {
		goto h
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665148671816368128
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	aw = Fn2628(m, b+232, 2584, 9)
	a = m.M
	if aw != 0 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = 4679798564744855552
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn1543(m, b+432, b+216, 1159059753)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	Fn2647(m, b+416, b+200, 73704, 1101896)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = b + 424
	C = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if C == 6 {
		goto j
	}
	if C != 33 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = n
	be = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	k = b + 368
	az = 0
	aA = m.G0
	d = aA - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, uint32(b+184)))
	p = D + base.I32_trunc_sat_f64_u(bJ)
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB == az {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aC != 0 {
		goto y
	}
x:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
c:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	bg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	E = base.I32_wrap_i64(ac)
	if E == 33 {
		goto z
	}
	if E != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
k:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	aE = Fn2628(m, b+168, 7648, 8)
	a = m.M
	if aE != 0 {
		goto j
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 0 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
e:
	m.G0 = b + 2560
	return
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 0 {
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto e
l:
	goto C
a:
	aZ = int32(m.ExcTag)
	bE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
f:
	if O != 0 {
		goto G
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = 4679798564744855552
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1543(m, b+480, b+72, 1159059753)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn2647(m, b+336, b+56, 73704, 1101968)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l2)
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aP + l2
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	bL = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	Fn1715(m, b+320, b+40, b+24, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aS + -1
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	j = b + 448
	ar = 0
	as = m.G0
	c = as - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(b+248)))
	o = A + base.I32_trunc_sat_f64_u(bH)
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at == ar {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if au != 0 {
		goto I
	}
H:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
d:
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
	B = base.I32_wrap_i64(X)
	if B == 33 {
		goto J
	}
	if B != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
m:
	m.G0 = c + 48
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679409337628622848
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665131079630323712
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679408238116995072
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto b
I:
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+av)))
	if h == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2517(m, c+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
K:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto m
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bI = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bI))
	goto m
j:
	aG = 0
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = G
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	if F < aH {
		K = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = n
	aI = 0
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if H <= q {
		I = q
		goto L
	}
	r = q
M:
	if r != 0 {
		goto N
	}
	l = 8
O:
	if l < H {
		r = l
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	I = l
L:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	J = Fn932(m, aK, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = J
	if J != 0 {
		goto P
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(D+aD)))
	if i == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ab
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2517(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto k
z:
	bh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	bK = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bK))
	goto k
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto e
n:
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	L = aM + K*164 + -164
	N = b + 284
	if N == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	f = n
	O = 0
	goto f
P:
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	K = aL
	goto n
N:
	l = r << 1
	goto O
Q:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bw = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	aV = 8
	bx = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn2647(m, b+480, b+152, 68232, 1102040)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn2647(m, b+304, b+136, 68032, 1102112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn1715(m, b+288, b+120, b+104, b+88)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto l
E:
	Q = int32(bE)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 284
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if T == 0 {
		goto o
	}
	if S == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a0 == S {
		goto R
	}
	t = 0
S:
	if t != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+2556))
		x = t
		e = a1
		y = R
		goto p
	}
	Fn21(m, s, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	t = T
	goto S
D:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto e
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, s, t, W, X, Y, u, v, Z, aa, w, j, k, g, x int32
	var ab, ac, y, ad, z, ae, A, B, C, af, ag, ah, d, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, e int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, l, aW, aX, n, aY, aZ, a0, a1, a2, D int32
	var E, o, F, G, a3, p, a4 int32
	var c, H, I, i, a5, a6, a7, a8, J, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, f, bk, bl, bm, bn, q, bo, bp, bq, br, bs, bt int64
	var bu, K, L, bv, bw, bx, by, N, O, bz, bA, P, Q, bB, bC, bD int64
	var bE, R, S, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var r, bQ, h, T, U, bR, bS, bT, bU float64
	_, _, _, _, _, _, _ = Y, aa, ab, ah, aQ, aS, aU
	V = m.G0
	b = V - 2608
	m.G0 = b
	s = -1
	t = 0
p:
	if s == 1 {
		C = t
		goto f
	}
	if 33030144 <= uint32(b+560) {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+560)) < 131073 {
		goto g
	}
	Fn936(m, b+560)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	if u < Z {
		z = v
		goto h
	}
	aa = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	if w <= j {
		x = j
		goto q
	}
	k = j
r:
	if k != 0 {
		goto s
	}
	g = 8
t:
	if g < w {
		k = g
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	x = g
q:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	y = Fn932(m, ac, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = y
	if y != 0 {
		goto u
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = b + 2608
	return
b:
	goto v
a:
	a2 = int32(m.ExcTag)
	bP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a2 == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
f:
	if C != 0 {
		goto y
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	i = H
	r = float64(0)
i:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	Fn235(m, b+512, l1, b+120, b+104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i&4294967167 != 67 {
		goto z
	}
	if J&4294967167 != 67 {
		goto c
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn2622(m, b+496, b+56, b+40)
	a = m.M
j:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	f = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	h = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ah = base.B2i32(f&-129 != 67)
	if f&-129 != 67 {
		goto k
	}
	d = base.I32_trunc_sat_f64_u(h)
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	if ai != d {
		goto A
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aj
A:
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	if ak != d {
		goto B
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = al
B:
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	if am != d {
		goto C
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = an
C:
	ao = *(*int32)(unsafe.Add(a, _consts[31]))
	if ao != d {
		goto D
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ap
D:
	aq = *(*int32)(unsafe.Add(a, _consts[33]))
	if aq != d {
		goto E
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ar
E:
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if as != d {
		goto F
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = at
F:
	au = *(*int32)(unsafe.Add(a, _consts[37]))
	if au != d {
		goto G
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = av
G:
	aw = *(*int32)(unsafe.Add(a, _consts[39]))
	if aw != d {
		goto k
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = ax
k:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	Fn2647(m, b+480, b+24, 4488, 1147760)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bo
	if 1 < uint64(q+-1) {
		goto H
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+480))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		i = f
		r = h
		goto i
	}
l:
	if f&-129 != 67 {
		goto m
	}
	e = base.I32_trunc_sat_f64_u(h)
	aA = *(*int32)(unsafe.Add(a, _consts[25]))
	if aA != e {
		goto I
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aB
I:
	aC = *(*int32)(unsafe.Add(a, _consts[27]))
	if aC != e {
		goto J
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = aD
J:
	aE = *(*int32)(unsafe.Add(a, _consts[29]))
	if aE != e {
		goto K
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aF
K:
	aG = *(*int32)(unsafe.Add(a, _consts[31]))
	if aG != e {
		goto L
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = aH
L:
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	if aI != e {
		goto M
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = aJ
M:
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	if aK != e {
		goto N
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aL
N:
	aM = *(*int32)(unsafe.Add(a, _consts[37]))
	if aM != e {
		goto O
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aN
O:
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	if aO != e {
		goto m
	}
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = aP
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aR + -1
	goto b
h:
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	A = ae + z*164 + -164
	B = b + 332
	if B == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto f
u:
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	z = ad
	goto h
s:
	g = k << 1
	goto t
P:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aT + -1
	br = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	aU = 8
	bs = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	Fn2647(m, b+512, b+312, 344, 1147832)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if l < 6 {
		goto d
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bR) == 0) != 0 {
		goto d
	}
	if l|128 == 195 {
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	L = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	Fn1160(m, b+496, b+296, b+280)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
Q:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	O = 4681010776314478592
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	Fn1201(m, b+480, b+264, b+248)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if n < 6 {
		goto e
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bS) == 0) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn1160(m, b+448, b+232, b+216)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
R:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = 4680988786081923072
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	bF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	Fn1201(m, b+432, b+200, b+184)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn2647(m, b+416, b+168, 90888, 1147904)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bJ != 1 {
		goto n
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if bK != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bT = *(*float64)(unsafe.Add(a, uint32(b)+432))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(bT, bU)
	goto b
c:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1037(m, b+400, b+88, b+72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	goto j
z:
	if i != 1 {
		goto c
	}
	if J != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(r, bQ)
	goto j
H:
	if q == 0 {
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	az = Fn2522(m, b+8)
	a = m.M
	if az != 0 {
		i = f
		r = h
		goto i
	}
	goto l
d:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	goto Q
e:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	goto R
n:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	Fn1534(m, l0, b+152, b+136)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
w:
	D = int32(bP)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 332
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G == 0 {
		goto o
	}
	if F == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a3 == F {
		goto S
	}
	p = 0
T:
	if p != 0 {
		goto U
	}
	Fn21(m, o, E)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	s = p
	t = E
	goto p
o:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	p = G
	goto T
}
func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, ag, c, ah, ai, p, aj, ak, q, r, s, al, am int32
	var t, an, ao, u, v, w, ap, aq, ar, as, at, au, av, aw, x, ax int32
	var y, z, ay, az, aA, aB, aC, A, aD, B, C, aE, aF int32
	var d, D, aG, aH, aI, aJ, aK, aL, i, E, aM, aN, F, aO, aP, aQ int64
	var G, aR, aS, aT, aU, aV, j, H, I, J, aW, aX, K, aY, aZ, a0 int64
	var L, a1, a2, a3, N, O, a4, a5, a6, a7, P, Q, a8, a9, ba, bb int64
	var bc, bd, k, R, l, be, g, bf, bg, bh, bi, S int64
	var h, T, U, e, V, n, W, bj, X, f, Y, o, Z, aa, ab, ac float64
	ad = m.G0
	b = ad - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+512)) < 131073 {
		goto f
	}
	Fn936(m, b+512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ag + l1
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = base.F64_convert_i32_u(l1)
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
g:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn2647(m, b+480, b+304, 87848, 1371032)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	Fn44(m, b+496, l1, b+288, b+272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	if i != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto l
	}
k:
	p = base.I32_wrap_i64(i)
	if p == 0 {
		goto m
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	F = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	Fn1172(m, b+464, b+256, b+240, -1554927784)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aO == 1 {
		q = b + 464
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	Fn1034(m, b+384, b+224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = b + 384
n:
	e = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(s & 32767)
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	Fn1564(m, b+416, b+208, 32888, b+192, 1371104, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = U
	if 2 < uint32(p) {
		goto c
	}
h:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2560
	return
a:
	return
c:
	aC = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == aC {
		goto i
	}
	if uint32(l1) < uint32(A) {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(l1) >> 5)
	C = aD + B&134217472 + B&224
	bh = *(*int64)(unsafe.Add(a, uint32(C)))
	bi = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bi^-1) == 0 {
		goto i
	}
q:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(l1)>>9)))) = uint8(aF)
i:
	goto h
r:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 0
	goto c
d:
	be = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(g)
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = ac
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto e
	}
	aw = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == aw {
		goto e
	}
	if uint32(l1) < uint32(x) {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	y = int32(uint32(l1) >> 5)
	z = ax + y&134217472 + y&224
	bf = *(*int64)(unsafe.Add(a, uint32(z)))
	bg = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bg^-1) == 0 {
		goto e
	}
s:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(l1)>>9)))) = uint8(az)
e:
	if g&4294967295 != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto g
	}
	goto r
t:
	Fn2536(m, 42, 67584)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 67584)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn2647(m, b+416, b+176, 4488, 1371176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	I = j & 4294967295
	if I != 7 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	bj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	t = base.I32_trunc_sat_f64_u(bj)
	if t != 0 {
		goto v
	}
	X = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = X
	if t != 0 {
		goto j
	}
x:
	if 1 < uint64(D+-1) {
		goto y
	}
	aa = float64(0)
	if base.F64_gt(T, aa)|base.F64_lt(T, aa) != 1 {
		goto b
	}
	goto d
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto z
	}
	V = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), V)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto A
	}
	W = n
B:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
z:
	s = r
	goto p
A:
	W = base.F64_add(n, V)
	goto B
j:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	K = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn1172(m, b+448, b+160, b+144, -1554927784)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aY == 1 {
		u = b + 448
		goto C
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	Fn1034(m, b+416, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = b + 416
C:
	f = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
E:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(w | 32768)
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	Fn1564(m, b+464, b+112, 32888, b+96, 1371248, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn1564(m, b+416, b+80, 88032, b+64, 1371320, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn1564(m, b+416, b+48, 87816, b+32, 1371392, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto x
u:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4607182418800017408
	if I == 0 {
		goto t
	}
	goto j
v:
	X = float64(1)
	goto w
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto F
	}
	Y = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Y)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto G
	}
	Z = o
H:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
F:
	w = v
	goto E
G:
	Z = base.F64_add(o, Y)
	goto H
b:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn2647(m, b+416, b, 87832, 1371464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	*(*int64)(unsafe.Add(a, uint32(l2))) = R
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = k
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = k & 4294967295
	if l != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto d
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = ab
	if uint32(base.I32_wrap_i64(l)) <= 2 {
		goto h
	}
	goto c
y:
	if D == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	as = Fn2522(m, b+16)
	a = m.M
	if as != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, b, a5, a6, a7, R, a8, S, T, A, q, a9, ba, bb, bc, r int32
	var bd, be, s, U, V, W, i, e, bf, bg, X, bh, bi, f, bj, n int32
	var B, Y, C, bk, bl, bm, D, E, F, bn, bo, Z, aa, bp, j, G int32
	var bq, ab, br, ac, ad, bs, bt, ae, bu, af, ag, H, t, bv, bw, bx int32
	var by, u, bz, bA, v, ah, ai, aj, k, bB, bC, ak, bD, bE, g, bF int32
	var o, I, al, J, bG, bH, bI, K, L, N, bJ, bK, am, an, bL, bM int32
	var bN, bO, bP, ao, ap, aq, bQ, bR, bS, ar, bT, as, at, bU, bV, au int32
	var av, aw, O, w, bW, bX, bY, p, x, ax, bZ, ay, b0, P, az, aA int32
	var b1, b2, aB, b3, b4, b5, b6, b7, b8 int32
	var y, b9, ca, aC, cb, cc, cd, aD, aE, ce, aF, cf, cg, ch, ci, cj int64
	var aG, aH, ck, cl, cm, cn, co, aI, aJ, cp, aK, cq, cr, cs, ct, cu int64
	var cv, cw, aL, aM, cx, cy, cz, cA, cB, aN, cC, cD, cE, cF, cG, cH int64
	var cI, aO, cJ, cK, aP, aQ, aR, aS, aT, aU, aV, z, aW, h, aX, aY int64
	var aZ, cL, c, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, a0, a1, cU, cV, cW, cX, l, a2, Q, a3, cY, d float64
	a4 = m.G0
	b = a4 - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+672)) < 131073 {
		goto d
	}
	Fn936(m, b+672)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	Fn2647(m, b+656, b+368, 69552, 1129112)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cQ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	cb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cb
	cR = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	R = b + 640
	a8 = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[7]))))
	A = S * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(a9) <= uint32(q) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = q + T
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(q)>>4)))) = uint8(bb)
	r = q
k:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(r)
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	s = be + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a8)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	U = r + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto l
	}
	W = V
m:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	cS = *(*float64)(unsafe.Add(a, uint32(b)+640))
	e = i + base.I32_trunc_sat_f64_u(cS)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cc)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cR
	cT = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cT
	cd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cd)
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	bg = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bg)
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	if X != 0 {
		goto n
	}
	bh = 0
	bi = m.G0
	f = bi - 32
	m.G0 = f
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	B = Fn2607(m, n, n)
	a = m.M
	Y = n << 3
	if Y == bh {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+bk, C+88528, Y)
o:
	if n < 1 {
		goto p
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	D = 88528
	E = bl
	F = bm
q:
	aD = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if aD&-8796093022208 != -1618481116086272 {
		Z = F
		goto r
	}
	bn = Fn2616(m, base.I32_wrap_i64(aD))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bn)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
	ce = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = ce
	Fn2613(m, B, E, f)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bo
r:
	aa = E + 1
	if n != aa {
		D = D + 8
		E = aa
		F = Z
		goto q
	}
p:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(B)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	cf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	Fn1489(m, b+576, b+352, 1058480, b+336)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
s:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cj
	j = i + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(j)+2152))
	a1 = base.F64_convert_i32_u(l1)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2160)))
	if G != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a0) != 0 {
		goto e
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aG != 7 {
		goto t
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto u
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	cV = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+2152)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+2160)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto b
	}
	bq = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if ab == bq {
		goto b
	}
	if uint32(l1) < uint32(ab) {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = int32(uint32(l1) >> 5)
	ad = br + ac&134217472 + ac&224
	ck = *(*int64)(unsafe.Add(a, uint32(ad)))
	cl = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if ck&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cl^-1) == 0 {
		goto b
	}
v:
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(l1)>>9)))) = uint8(bt)
b:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	ae = b + 624
	bu = 2
	af = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[7]))))
	H = af * 12
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	if uint32(bv) <= uint32(t) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))) = t + ag
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	bx = 7
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(t)>>4)))) = uint8(bx)
	u = t
x:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(u)
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bA + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bz)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ah = u + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto y
	}
	aj = ai
z:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aj
	cW = *(*float64)(unsafe.Add(a, uint32(b)+624))
	k = i + base.I32_trunc_sat_f64_u(cW)
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bB)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	cX = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = cX
	co = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(co)
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bC)
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if ak != 0 {
		goto A
	}
	bD = 0
	bE = m.G0
	g = bE - 32
	m.G0 = g
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[47])))
	I = Fn2607(m, o, o)
	a = m.M
	al = o << 3
	if al == bD {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*int32)(unsafe.Add(a, uint32(J+I)+4))
	base.MemoryCopy(m, J+bG, J+88568, al)
B:
	if o < 1 {
		goto C
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	K = 88568
	L = bH
	N = bI
D:
	aI = *(*int64)(unsafe.Add(a, uint32(N+K)))
	if aI&-8796093022208 != -1618481116086272 {
		am = N
		goto E
	}
	bJ = Fn2616(m, base.I32_wrap_i64(aI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bJ)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aJ
	cp = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cp
	Fn2613(m, I, L, g)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	am = bK
E:
	an = L + 1
	if o != an {
		K = K + 8
		L = an
		N = am
		goto D
	}
C:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(I)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	Fn1489(m, b+576, b+288, 1058552, b+272)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
F:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if bM == 0 {
		goto G
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn1564(m, b+576, b+256, 87944, b+240, 1129184, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aG == 0 {
		goto H
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	aM = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn1172(m, b+608, b+224, b+208, -1554927784)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if cz == 1 {
		ao = b + 608
		goto I
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	Fn1034(m, b+576, b+192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ao = b + 576
I:
	l = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
K:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aq | 524288)
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	Fn1564(m, b+656, b+176, 32888, b+160, 1129256, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
f:
	m.G0 = b + 2720
	return
a:
	return
j:
	bc = Fn2538(m, T, 7)
	a = m.M
	r = bc
	goto k
l:
	W = U
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(X)
	goto s
L:
	Fn2536(m, 42, 67584)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2536(m, 42, 67584)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2536(m, 42, 67584)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	au = 72
	av = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[7]))))
	O = av * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	if uint32(bW) <= uint32(w) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8]))) = w + aw
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(w)>>4)))) = uint8(au)
	p = w
N:
	x = i + p
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aP = 4644126009493291008
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	ax = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(ax)))
	aR = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto c
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto O
	}
	aT = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aT) {
		goto P
	}
	aU = aT
Q:
	z = aU
g:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = b2 + p
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	if z == 0 {
		goto R
	}
	aW = z
S:
	*(*int64)(unsafe.Add(a, uint32(aB+b1)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	aX = 4644126009493291008
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(p)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	cL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	Fn830(m, b+656, b+128, b+112, b+96, b+80)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	cM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	Fn1017(m, b+480, b+64, b+48, b+32, b+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	Fn2534(m, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a0
	if G == 0 {
		goto L
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cI
	Fn1564(m, b+576, b+320, 4208, b+304, 1129328, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(j)+2160)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(j)+2152)) = cY
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto f
	}
	bS = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	if ar == bS {
		goto h
	}
	if uint32(l1) < uint32(ar) {
		goto T
	}
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	as = int32(uint32(l1) >> 5)
	at = bT + as&134217472 + as&224
	cJ = *(*int64)(unsafe.Add(a, uint32(at)))
	cK = *(*int64)(unsafe.Add(a, uint32(at)+16))
	if cJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cK^-1) == 0 {
		goto h
	}
T:
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(l1)>>9)))) = uint8(bV)
h:
	goto f
w:
	by = Fn2538(m, ag, 7)
	a = m.M
	u = by
	goto x
y:
	aj = ah
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ak)
	goto F
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ap = 0
		goto U
	}
	a2 = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a2)), l)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto V
	}
	a3 = Q
W:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
U:
	aq = ap
	goto K
V:
	a3 = base.F64_add(Q, a2)
	goto W
M:
	bY = Fn2538(m, aw, au)
	a = m.M
	p = bY
	goto N
c:
	z = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
O:
	if base.F64_ge(d, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
X:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	aA = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Y:
	z = base.I64_extend_i32_u(aA) | -2212217395085312
	goto g
P:
	aU = 9221120237041090560
	goto Q
i:
	bZ = 0
	ay = Fn2516(m, bZ, 4)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = ay + b0
	aV = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(d, float64(0))
	if uint64(aV) < 4294967296 {
		goto Z
	}
	az = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = az
	aA = ay
	goto Y
Z:
	az = 1
	goto aa
R:
	aW = -2243003720663040
	goto S
}
func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, j, o, p, k, e, Q, R, S, T, d, U, q int32
	var V, r, W, f, l, X, s, Y, t, u, Z, aa, ab, ac, ad, ae int32
	var v, w, af, ag, x, y, ah, ai, aj, z, A, ak, B, al, C, am int32
	var D, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var n int32
	var c, E, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, g, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY, aZ, a0, F, G, a1 int64
	var a2, i, a3, a4, a5, a6, a7, a8, a9, ba, bb, H, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, I, J, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, K, L, bE, bF float64
	N = m.G0
	b = N - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+688)) < 131073 {
		goto d
	}
	Fn936(m, b+688)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[7]))))
	k = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if uint32(Q) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = e + p
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = 37
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(e)>>4)))) = uint8(S)
	d = e
h:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(U+d))) = l1
	q = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	r = V + d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(q)
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W+d)+4)) = 1
	f = j + d
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bD
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	l = base.I32_wrap_i64(E)
	if uint32(l) < 3 {
		goto c
	}
	X = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s == X {
		goto c
	}
	if uint32(d) < uint32(s) {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	t = int32(uint32(d) >> 5)
	u = Y + t&134217472 + t&224
	aC = *(*int64)(unsafe.Add(a, uint32(u)))
	aD = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aD^-1) == 0 {
		goto c
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(d)>>9)))) = uint8(aa)
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	Fn2647(m, b+672, b+496, 68560, 1078424)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	ac = Fn2628(m, b+480, 68576, 9)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	ad = Fn2628(m, b+448, 68592, 8)
	a = m.M
	if ad != 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	Fn2647(m, b+656, b+400, 68560, 1078640)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if aM&4294967167 != 67 {
		goto l
	}
	if l != 32 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(v)
	w = j + v
	g = int64(*(*uint8)(unsafe.Add(a, uint32(w)+80)))
	K = *(*float64)(unsafe.Add(a, uint32(w)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn1454(m, b+640, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	Fn2647(m, b+512, b+96, 68560, 1079216)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	ar = Fn2628(m, b+80, 68576, 9)
	a = m.M
	if ar != 0 {
		goto n
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	as = Fn2628(m, b+48, 68592, 8)
	a = m.M
	if as != 0 {
		goto o
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn2534(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	T = Fn2538(m, p, 37)
	a = m.M
	d = T
	goto h
e:
	bB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	m.G0 = b + 2736
	return
o:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	Fn2647(m, b+624, b+32, 68608, 1079360)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	Fn2534(m, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn2647(m, b+624, b+64, 4392, 1079288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = b + 624
	goto e
f:
	Fn2536(m, 42, 68400)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2536(m, 42, 67584)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	Fn2647(m, b+656, b+432, 68608, 1078568)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	Fn2534(m, b+416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	Fn2647(m, b+656, b+464, 4392, 1078496)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = b + 656
	goto e
l:
	if l == 0 {
		goto p
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	G = 4679452218582106112
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	Fn1564(m, b+640, b+384, 68560, b+368, 1078712, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	if i == 0 {
		goto f
	}
	if i != 7 {
		goto q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto f
	}
q:
	aj = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn2516(m, aj, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + ak
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B))) = z + 26
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(A)
	al = 0
	C = Fn2516(m, al, 6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + am
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = z + 27
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(C)
	if base.I32_wrap_i64(i) != 32 {
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	Fn1454(m, b+576, b+272, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
m:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn2647(m, b+608, b+224, 31320, 1466864)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	y = j + x
	L = *(*float64)(unsafe.Add(a, uint32(y)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = L
	h = int64(*(*uint8)(unsafe.Add(a, uint32(y)+80)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	Fn1722(m, b+640, b+208, b+192, b+176, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
r:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	Fn2647(m, b+560, b+352, 31320, 1466936)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bF
	H = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	Fn1722(m, b+576, b+336, b+320, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, j, J, k, l, i, e, K, L, N, O, f, P int32
	var Q, g, n, o, p, R, S, T, c, U, V, d, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	var h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, q, r, au int64
	var av, aw, ax, ay, az, s, t, aA, aB, aC, aD, u, v, aE, aF, aG int64
	var aH, aI, aJ, w, x, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, y, z, aY, aZ, a0, a1, a2, a3, A, B, a4, a5, a6 int64
	var a7, C, D, a8, a9, ba, bb, bc, bd, E, F, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx float64
	G = m.G0
	b = G - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+752)) < 131073 {
		goto f
	}
	Fn936(m, b+752)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	j = b + 736
	J = 2
	k = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[7]))))
	i = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if uint32(K) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = e + l
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	f = e
i:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(f)
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Q + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	n = f + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto j
	}
	p = o
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	Fn1732(m, b+720, b+512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	Fn1732(m, b+704, b+496)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn1159(m, b+688, b+480, b+464, b+448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 6 {
		goto b
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bu) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	r = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	Fn1160(m, b+656, b+432, b+416)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
l:
	s = 4680663880395915264
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	Fn1201(m, b+656, b+400, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto c
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bv) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	v = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn1160(m, b+656, b+368, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
m:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	x = 4680664979907543040
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn1201(m, b+672, b+336, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if Y != 1 {
		goto n
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn1159(m, b+656, b+256, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
o:
	if c < 6 {
		goto d
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bw) == 0) != 0 {
		goto d
	}
	if c|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	Fn1160(m, b+656, b+208, b+192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a1
p:
	A = 4680666079419170816
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn1201(m, b+656, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	if d < 6 {
		goto e
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bx) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	D = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn1160(m, b+656, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
q:
	E = 4680666629174984704
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn1201(m, b+656, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bh
	af = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if af != 1 {
		goto r
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn1159(m, b+656, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	m.G0 = b + 2800
	return
a:
	return
h:
	O = Fn2538(m, l, 7)
	a = m.M
	f = O
	goto i
j:
	p = n
	goto k
b:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	goto l
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	goto m
n:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn1159(m, b+656, b+304, b+288, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	goto p
e:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bd
	goto q
r:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn1159(m, b+656, b+80, b+64, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, f, d, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al int32
	var c, am, an, ao, ap, aq, ar, as, at, au, av, g, aw, ax, ay, az int64
	var aA, aB, aC, h, i, aD, aE, aF, aG, j, k, aH, aI, aJ, aK, l int64
	var aL, n, o, aM, aN, p, q, aO, aP, aQ, aR, r, aS, aT, aU, aV int64
	var aW, aX, aY, s, t, u, aZ, a0, v, w, a1, a2, x int64
	var e, y, z, a3, a4, a5, A, B, a6, C, a7, a8, a9 float64
	D = m.G0
	b = D - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+512)) < 131073 {
		goto g
	}
	Fn936(m, b+512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	f = G + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2048)))
	e = *(*float64)(unsafe.Add(a, uint32(f)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto j
	}
	y = float64(0)
	if base.F64_gt(e, y)|base.F64_lt(e, y) != 1 {
		goto c
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2576
	return
a:
	return
k:
	Fn2536(m, 42, 67584)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2536(m, 42, 67584)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 67584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	Fn2647(m, b+496, b+336, 109624, 1390112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	J = Fn2628(m, b+320, 107664, 7)
	a = m.M
	if J != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	K = Fn2628(m, b+304, 109640, 9)
	a = m.M
	if K == 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn2647(m, b+448, b+288, 109456, 1390184)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	g = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = z
	if base.I32_wrap_i64(g) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto o
	}
d:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	Fn2647(m, b+448, b+272, 87848, 1390256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if O != 7 {
		goto p
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto q
	}
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = az
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	Fn2647(m, b+464, b+256, 87832, 1390328)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	h = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_wrap_i64(h) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	switch Q {
	case 0:
		goto r
	default:
	case 7:
		goto s
	}
t:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn1564(m, b+448, b+128, 87832, b+112, 1390688, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	if d&255 == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	H = Fn2522(m, b+352)
	a = m.M
	if H != 0 {
		goto b
	}
	goto c
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn2647(m, b+2560, b+96, 109456, 1390760)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l3))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	if base.I32_wrap_i64(r) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto u
	}
e:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	Fn2647(m, b+2560, b+80, 87848, 1390832)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if ac != 7 {
		goto v
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto w
	}
v:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
w:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn2647(m, b+464, b+64, 87832, 1390904)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aY
	s = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_wrap_i64(s) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto e
	}
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+488))
	switch ae {
	case 0:
		goto x
	default:
	case 7:
		goto y
	}
z:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1564(m, b+2560, b+16, 87832, b, 1391048, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
r:
	Fn2536(m, 42, 67584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto t
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(i+-1) {
		goto A
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto f
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto m
	}
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn1564(m, b+448, b+160, 109456, b+144, 1390472, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn2647(m, b+448, b+208, 109456, 1390544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	if base.I32_wrap_i64(l) == 0 {
		goto l
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	Fn1564(m, b+448, b+192, 87832, b+176, 1390616, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn2647(m, b+448, b+224, 109456, 1390400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if T != 7 {
		goto i
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto i
	}
	goto h
A:
	if i == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	R = Fn2522(m, b+240)
	a = m.M
	if R != 0 {
		goto h
	}
	goto f
x:
	Fn2536(m, 42, 67584)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto k
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn1564(m, b+2560, b+48, 109456, b+32, 1390976, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, al, b, x, e, y, am, an, ao, ap, aq, z, j, ar, as, c int32
	var A, o, at, au, av, B, aw, ax, ay, n, C, k, az, aA, d, D int32
	var p, aB, aC, aD, E, aE, aF, aG, F, G, aH, aI, H, q, r, l int32
	var I, aJ, aK, J, aL, K, aM, L, N, f, O, aN, aO, aP, P, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, Q, R, s, S, T, a0, t int32
	var a1, a2, a3 int32
	var g, U, a4, a5, a6, V, h, W, X, a7, a8, a9, ba, bb, Y, Z int64
	var bc, bd, be, bf, aa, i, ab, ac, bg, bh, bi, bj, bk, bl, bm, ad int64
	var ae, af, bn, bo, ag, ah, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, ai, aj, u, v, bA, bB, bC, bD, bE, bF, bG, ak int64
	var bH, bI, bJ, bK, bL float64
	_, _, _, _, _, _ = aG, aI, aJ, aR, aT, aV
	w = 0
	al = m.G0
	b = al - 2560
	m.G0 = b
	x = -1
	e = w
	y = w
p:
	if x == 1 {
		f = e
		O = y
		goto f
	}
	if 33030144 <= uint32(b+496) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+496)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	Fn936(m, b+496)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	ao = Fn1393(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	Fn2647(m, b+464, b+264, 73664, 1069064)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+472))
	switch z {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 33:
		goto w
	case 67:
		goto h
	default:
	}
	if z == 195 {
		goto h
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665148671816368128
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	aw = Fn2628(m, b+232, 2584, 9)
	a = m.M
	if aw != 0 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = 4679798564744855552
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn1543(m, b+432, b+216, 1159059753)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	Fn2647(m, b+416, b+200, 73704, 1316744)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = b + 424
	C = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if C == 6 {
		goto j
	}
	if C != 33 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = n
	be = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	k = b + 368
	az = 0
	aA = m.G0
	d = aA - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, uint32(b+184)))
	p = D + base.I32_trunc_sat_f64_u(bJ)
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB == az {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aC != 0 {
		goto y
	}
x:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
c:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	bg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	E = base.I32_wrap_i64(ac)
	if E == 33 {
		goto z
	}
	if E != 6 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
k:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	aE = Fn2628(m, b+168, 7648, 8)
	a = m.M
	if aE != 0 {
		goto j
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 0 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
e:
	m.G0 = b + 2560
	return
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 0 {
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto e
l:
	goto C
a:
	aZ = int32(m.ExcTag)
	bE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
f:
	if O != 0 {
		goto G
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = 4679798564744855552
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1543(m, b+480, b+72, 1159059753)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn2647(m, b+336, b+56, 73704, 1316816)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l2)
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aP + l2
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	bL = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	Fn1715(m, b+320, b+40, b+24, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aS + -1
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4642648265865560064
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	j = b + 448
	ar = 0
	as = m.G0
	c = as - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(b+248)))
	o = A + base.I32_trunc_sat_f64_u(bH)
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at == ar {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if au != 0 {
		goto I
	}
H:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
d:
	X = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
	B = base.I32_wrap_i64(X)
	if B == 33 {
		goto J
	}
	if B != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
m:
	m.G0 = c + 48
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679409337628622848
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4665131079630323712
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4657900691166068736
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4679408238116995072
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658340495817179136
	goto b
I:
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+av)))
	if h == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2517(m, c+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
K:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto m
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bI = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bI))
	goto m
j:
	aG = 0
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = G
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	if F < aH {
		K = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = n
	aI = 0
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if H <= q {
		I = q
		goto L
	}
	r = q
M:
	if r != 0 {
		goto N
	}
	l = 8
O:
	if l < H {
		r = l
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	I = l
L:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	J = Fn932(m, aK, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = J
	if J != 0 {
		goto P
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(D+aD)))
	if i == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ab
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2517(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto k
z:
	bh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	bK = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bK))
	goto k
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto e
n:
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	L = aM + K*164 + -164
	N = b + 284
	if N == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	f = n
	O = 0
	goto f
P:
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	K = aL
	goto n
N:
	l = r << 1
	goto O
Q:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bw = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	aV = 8
	bx = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn2647(m, b+480, b+152, 68232, 1316888)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn2647(m, b+304, b+136, 68032, 1316960)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn1715(m, b+288, b+120, b+104, b+88)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto l
E:
	Q = int32(bE)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 284
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if T == 0 {
		goto o
	}
	if S == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a0 == S {
		goto R
	}
	t = 0
S:
	if t != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+2556))
		x = t
		e = a1
		y = R
		goto p
	}
	Fn21(m, s, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	t = T
	goto S
D:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto e
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, p, e, c, ac, f, i, ad, q, r, s int32
	var t, ae, u, af, v, w, ag, ah, ai, j, aj, ak, k, al, am, an int32
	var l, ao, ap, aq, ar, g, n, as, x, y, z, A, at, B, au, C int32
	var D, av, aw, ax, ay int32
	var d, h, E, F, az, aA, G, aB, aC, aD, aE, aF, aG, aH, aI, H int64
	var I, aJ, aK, aL, aM, aN, aO, J, K, aP, aQ, L, aR, N, aS, aT int64
	var O, aU, aV, P, aW, aX, Q, aY, aZ, a0, a1, a2, a3, R, a4, a5 int64
	var S, a6, a7, T, a8, a9, U, V, ba, bb, bc, bd, be, bf, bg, bh int64
	var W int64
	var o, bi, bj, bk, bl, bm, bn, bo float64
	X = m.G0
	b = X - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+544)) < 131073 {
		goto g
	}
	Fn936(m, b+544)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	F = 4680376907861065728
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	Fn1543(m, b+528, b+304, -1925467671)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn2647(m, b+512, b+288, 97192, 1234592)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = o
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == 7 {
		goto l
	}
	c = p
m:
	if c == 0 {
		f = p
		goto n
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e+c)+6)))
	f = ac
n:
	if f == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[49])))
	if int32(uint32(i)>>16) != f {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ad = *(*int32)(unsafe.Add(a, uint32(e+c)+12))
	q = e + ad
	r = i & 65535
	s = 3
	t = r << (uint(s) % 32)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(q+t+i&65528)+8)) = bi
	*(*uint8)(unsafe.Add(a, uint32(q+r+t&524224))) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < uint32(s) {
		goto b
	}
	ae = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u == ae {
		goto b
	}
	if uint32(c) < uint32(u) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(c) >> 5)
	w = af + v&134217472 + v&224
	aB = *(*int64)(unsafe.Add(a, uint32(w)))
	aC = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aC^-1) == 0 {
		goto b
	}
o:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(c)>>9)))) = uint8(ah)
b:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bj) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn1160(m, b+2608, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
p:
	J = 4681552835546972160
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn1201(m, b+2608, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	k = base.I32_wrap_i64(L)
	if k < 6 {
		goto e
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bk) == 0) != 0 {
		goto e
	}
	if k|128 == 195 {
		goto e
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	O = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn1160(m, b+496, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
q:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	Q = 4681554484814413824
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn1201(m, b+480, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aY != 1 {
		goto i
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aZ != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bl = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bm = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bl, bm)
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
r:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	U = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn1201(m, b+432, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = o
	if c != 0 {
		goto s
	}
	g = 0
t:
	if g == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[50])))
	if int32(uint32(n)>>16) != g {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	as = *(*int32)(unsafe.Add(a, uint32(e+c)+12))
	x = e + as
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	bo = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < uint32(z) {
		goto c
	}
	at = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B == at {
		goto c
	}
	if uint32(c) < uint32(B) {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	C = int32(uint32(c) >> 5)
	D = au + C&134217472 + C&224
	ba = *(*int64)(unsafe.Add(a, uint32(D)))
	bb = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if ba&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bb^-1) == 0 {
		goto c
	}
u:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>9)))) = uint8(aw)
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay == 0 {
		goto v
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
w:
	m.G0 = b + 2624
	return
a:
	return
k:
	Fn2536(m, 42, 67584)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = base.I32_trunc_sat_f64_u(o)
	goto m
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn1564(m, b+2608, b+272, 99160, b+256, 1234664, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	goto p
e:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	goto q
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn1534(m, b+464, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if l < 6 {
		goto f
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0) != 0 {
		goto f
	}
	if l|128 == 195 {
		goto f
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	S = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn1160(m, b+448, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
s:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+c)+6)))
	g = ar
	goto t
j:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn1564(m, b+2608, b+16, 99176, b, 1234736, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
v:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto w
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, aE, b, K, o, L, aF, aG, aH, e, N, i, aI, aJ, c, O int32
	var u, aK, aL, aM, P, aN, aO, aP, Q, v, aQ, aR, aS, R, S, aT int32
	var aU, T, w, x, l, U, aV, aW, V, aX, W, aY, X, Y, j, Z int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, y, aa int32
	var bc, ab, bd, ac, ad, z, p, be, bf, bg, bh, q, bi, bj, r, ae int32
	var af, ag, f, bk, bl, bm, ah, bn, bo, g, bp, n, A, ai, B, bq int32
	var br, bs, C, D, E, bt, bu, aj, ak, bv, bw, bx, by, al, am, F int32
	var an, ao, bz, G, bA, bB int32
	var k, bC, bD, ap, h, aq, ar, bE, bF, bG, bH, bI, bJ, bK, s, bL int64
	var bM, bN, bO, bP, bQ, as, at, t, bR, bS, au, av, aw, ax, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, H, ay, az int64
	var b8, aA, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, aB, aC, I, aD, cj, ck, cl float64
	_, _, _, _, _ = aS, aU, aV, a0, a3
	J = 0
	aE = m.G0
	b = aE - 2672
	m.G0 = b
	K = -1
	o = J
	L = J
k:
	if K == 1 {
		j = o
		Z = L
		goto e
	}
	if 33030144 <= uint32(b+592) {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+592)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	Fn936(m, b+592)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	Fn682(m, l0, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = l2 + 8
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N != 33 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	i = b + 512
	aI = 0
	aJ = m.G0
	c = aJ - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = *(*float64)(unsafe.Add(a, uint32(b+296)))
	u = O + base.I32_trunc_sat_f64_u(ch)
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if aK == aI {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aL != 0 {
		goto n
	}
m:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
b:
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	bE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	P = base.I32_wrap_i64(ar)
	if P == 33 {
		goto o
	}
	if P != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
g:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	aN = Fn2628(m, b+280, 7648, 8)
	a = m.M
	aC = base.F64_convert_i32_s(aN)
q:
	if base.F64_eq(aC, float64(0)) != 0 {
		d = e
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	Fn1726(m, b+496, b+264, b+248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aP + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2800)))
	I = *(*float64)(unsafe.Add(a, uint32(Q)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto r
	}
	aD = float64(0)
	if base.F64_gt(I, aD)|base.F64_lt(I, aD) == 1 {
		goto h
	}
	d = e
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	Fn2536(m, 42, 67584)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = b + 2672
	return
a:
	by = int32(m.ExcTag)
	cg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if by == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
e:
	if Z != 0 {
		goto w
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	Fn1726(m, b+416, b+168, b+152)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = a1 + -1
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	Fn680(m, b+384, l1, b+136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = j
	goto c
l:
	if N == 6 {
		goto x
	}
	aB = float64(0)
y:
	aC = aB
	goto q
n:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(O+aM)))
	if h == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2517(m, c+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto g
o:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bG
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	ci = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ci))
	goto g
x:
	aB = float64(1)
	goto y
h:
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	Fn680(m, b+448, l1, b+216)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	S = R + 1
	*(*int32)(unsafe.Add(a, _consts[18])) = S
	aT = *(*int32)(unsafe.Add(a, _consts[19]))
	if R < aT {
		W = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	aU = 0
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	if T <= w {
		U = w
		goto z
	}
	x = w
A:
	if x != 0 {
		goto B
	}
	l = 8
C:
	if l < T {
		x = l
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l
	U = l
z:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[20]))
	V = Fn932(m, aW, U*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = V
	if V != 0 {
		goto D
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if v&255 == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	aQ = Fn2522(m, b+232)
	a = m.M
	if aQ == 0 {
		d = e
		goto c
	}
	goto h
i:
	aY = *(*int32)(unsafe.Add(a, _consts[20]))
	X = aY + W*164 + -164
	Y = b + 316
	if Y == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	j = e
	Z = 0
	goto e
D:
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	W = aX
	goto i
B:
	l = x << 1
	goto C
E:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = a4 + -1
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	bT = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn680(m, b+384, l1, b+200)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	bV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	Fn2534(m, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	Fn1564(m, b+560, b+120, 88808, b+104, 1262744, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if bX != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	Fn2536(m, 42, 67584)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	Fn1564(m, b+368, b+88, 87960, b+72, 1262816, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = y + l1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3072)))
	cj = *(*float64)(unsafe.Add(a, uint32(aa)+3064))
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	b7 = *(*int64)(unsafe.Add(a, uint32(d)))
	ab = b + 528
	bd = 5
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[7]))))
	z = ac * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(be) <= uint32(p) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = p + ad
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	bg = 7
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(p)>>4)))) = uint8(bg)
	q = p
H:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(q)
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bj + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bd)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ae = q + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto I
	}
	ag = af
J:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag
	cl = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = y + base.I32_trunc_sat_f64_u(cl)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bc)
	bk = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bk)
	bl = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bl)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(b7)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = H
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cj
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ck
	bm = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bm)
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	if ah != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	bn = 0
	bo = m.G0
	g = bo - 32
	m.G0 = g
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[53])))
	A = Fn2607(m, n, n)
	a = m.M
	ai = n << 3
	if ai == bn {
		goto L
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+bq, B+99952, ai)
L:
	if n < 1 {
		goto M
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	C = 99952
	D = br
	E = bs
N:
	ay = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if ay&-8796093022208 != -1618481116086272 {
		aj = E
		goto O
	}
	bt = Fn2616(m, base.I32_wrap_i64(ay))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bt)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
	b8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = b8
	Fn2613(m, A, D, g)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bu
O:
	ak = D + 1
	if n != ak {
		C = C + 8
		D = ak
		E = aj
		goto N
	}
M:
	m.G0 = g + 32
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn1489(m, b+336, b+56, 1063808, b+40)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
P:
	if b6 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	Fn2536(m, 42, 67584)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
G:
	bh = Fn2538(m, ad, 7)
	a = m.M
	q = bh
	goto H
I:
	ag = ae
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ah)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	Fn1564(m, b+320, b+24, 88840, b+8, 1262888, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto t
u:
	al = int32(cg)
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	an = b + 316
	ao = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ao == 0 {
		goto j
	}
	if an == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if bz == an {
		goto R
	}
	G = 0
S:
	if G != 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(b)+2668))
		K = G
		o = bA
		L = am
		goto k
	}
	Fn21(m, F, am)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	G = ao
	goto S
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, e, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, j, k, l, n, o, ac, p, q, ad, ae int32
	var af, ag, ah int32
	var c, ai, aj, ak, al, am, an, ao, ap, aq, ar, f, as, at, au, av int64
	var aw, ax, ay, az, aA, r, aB, aC, s, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, t, u, aO, aP, v, aQ, aR, aS, w, aT, aU, aV int64
	var aW, aX, aY, aZ, x, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var y int64
	var bb, bc, bd, be, bf, z, A, bg, d, B, g, C, D, h, E, F float64
	var i, G float64
	H = m.G0
	b = H - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+624)) < 131073 {
		goto c
	}
	Fn936(m, b+624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	Fn326(m, b+608, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if L != 0 {
		goto d
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l5))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	Fn2647(m, b+592, b+368, 87960, 1273112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	Fn2647(m, b+560, b+352, 88936, 1273184)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	e = P + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2848)))
	if f != 7 {
		goto h
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto b
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Q != 7 {
		goto i
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto b
	}
i:
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	be = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	Fn2647(m, b+528, b+336, 87960, 1273256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	Fn2647(m, b+512, b+320, 88928, 1273328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if T != 7 {
		goto e
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
j:
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(r+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
b:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	bg = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bg
	if t == 0 {
		goto l
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	v = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn1172(m, b+496, b+160, b+144, -1554927784)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if aQ == 1 {
		j = b + 496
		goto m
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	Fn1034(m, b+384, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = b + 384
m:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
o:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
q:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(o | l)
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn1564(m, b+432, b+112, 32888, b+96, 1273472, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	if base.F64_lt(base.F64_abs(l3), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l3))
s:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(q | 1)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn686(m, b+480, l1, b+80, b+64, b+48, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ae == 0 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn1564(m, b+464, b+16, 87960, b, 1273544, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
u:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2672
	return
a:
	return
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aj
	goto g
t:
	Fn2536(m, 42, 67584)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2536(m, 42, 67584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn681(m, b+448, l1, b+304, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
f:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l3
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	W = *(*int32)(unsafe.Add(a, uint32(b)+616))
	Fn686(m, b+528, l1, b+256, b+240, b+224, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto v
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn1564(m, b+432, b+192, 87960, b+176, 1273400, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
k:
	if r == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	V = Fn2522(m, b+272)
	a = m.M
	if V == 0 {
		goto b
	}
	goto f
v:
	Fn2536(m, 42, 67584)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto w
	}
	B = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto x
	}
	C = g
y:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
w:
	l = k
	goto o
x:
	C = base.F64_add(g, B)
	goto y
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		n = 0
		goto z
	}
	D = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), D)), l2)
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	E = h
B:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
z:
	o = n
	goto q
A:
	E = base.F64_add(h, D)
	goto B
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(l3)&9223372036854775807 {
		p = 0
		goto C
	}
	F = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(l3, base.F64_mul(base.F64_trunc(base.F64_mul(l3, float64(2.3283064365386963e-10))), F)), l3)
	if base.F64_lt(i, float64(0)) != 0 {
		goto D
	}
	G = i
E:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
C:
	q = p
	goto s
D:
	G = base.F64_add(i, F)
	goto E
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, b, aR, aS, k, g, aT, aU, F, G, H, aV, aW, aX, aY, I int32
	var J, w, n, aZ, a0, a1, a2, h, a3, K, o, L, N, a4, O, a5 int32
	var x, P, Q, a6, a7, R, a8, a9, ba, S, T, U, y, p, bb, bc int32
	var bd, be, i, bf, V, q, W, X, bg, Y, bh, z, Z, aa, bi, bj int32
	var ab, bk, bl, bm, bn, bo, ac, ad, ae, A, r, bp, bq, br, l, s int32
	var af, bs, ag, bt, B, ah, ai, bu, bv, aj, bw, bx, by, bz, bA, bB int32
	var bC int32
	var c, ak, al, bD, bE, am, bF, bG, bH, an, bI, bJ, bK, ao, bL, C int64
	var ap, aq, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ar, as, at, au int64
	var av, t, aw, bW, bX, bY, bZ, b0, b1, ax, b2, b3, b4, b5, ay, az int64
	var aA, aB, aC, u, aD, b6, b7, b8, b9, aE, aF, ca, cb, cc, cd, ce int64
	var cf, cg, ch, aG, aH, aI, aJ, aK, v, aL, aM, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, aN int64
	var ct, j, aO, D, aP, cu, cv, cw, d, E, e, f float64
	aQ = m.G0
	b = aQ - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+608)) < 131073 {
		goto f
	}
	Fn936(m, b+608)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	g = k + l1
	ct = *(*float64)(unsafe.Add(a, uint32(g)+2728))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ct
	if ak == c {
		goto o
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	bD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	am = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	Fn1172(m, b+544, b+400, b+384, -1554927784)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bF == 1 {
		F = b + 544
		goto p
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	Fn1034(m, b+432, b+368)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	F = b + 432
p:
	j = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
r:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(H | 4)
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	Fn1564(m, b+576, b+352, 32888, b+336, 1279088, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2736)))
	cu = *(*float64)(unsafe.Add(a, uint32(g)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	Fn2647(m, b+432, b+320, 87984, 1279160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	if base.I32_wrap_i64(C) != 7 {
		goto g
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(cv) != 0 {
		goto g
	}
	Fn683(m, b+560)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	cw = *(*float64)(unsafe.Add(a, uint32(g)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cw
	if aq == 0 {
		goto s
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn1564(m, b+432, b+64, 87984, b+48, 1279232, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	I = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[7]))))
	w = I * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(aZ) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = n + J
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = 72
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(n)>>4)))) = uint8(a1)
	h = n
u:
	a3 = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	o = K + h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	L = h + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, K+L, int32(0), int32(32))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	N = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(N)))
	ar = *(*int64)(unsafe.Add(a, uint32(N)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto c
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	at = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(at) {
		goto w
	}
	au = at
x:
	t = au
h:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	R = a7 + h
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	if t == 0 {
		goto y
	}
	aw = t
z:
	*(*int64)(unsafe.Add(a, uint32(R+a6)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(k+h))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(h)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if a8 == 0 {
		goto A
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	Fn1564(m, b+512, b+16, 89016, b, 1279304, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 2656
	return
a:
	return
B:
	Fn2536(m, 42, 67584)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2536(m, 42, 67584)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2536(m, 42, 67584)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2536(m, 42, 67584)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		G = 0
		goto C
	}
	aO = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aO)), j)
	if base.F64_lt(D, float64(0)) != 0 {
		goto D
	}
	aP = D
E:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
C:
	H = G
	goto r
D:
	aP = base.F64_add(D, aO)
	goto E
g:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b1
	Fn2647(m, b+432, b+304, 89016, 1279376)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	E = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = E
	S = base.I32_wrap_i64(ax)
	if S == 72 {
		goto F
	}
	if S != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto i
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b3
	T = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[7]))))
	y = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(bb) <= uint32(p) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = p + U
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(p)>>4)))) = uint8(bd)
	i = p
H:
	bf = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	q = V + i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	W = i + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, V+W, int32(0), int32(32))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	X = b + 176
	e = *(*float64)(unsafe.Add(a, uint32(X)))
	ay = *(*int64)(unsafe.Add(a, uint32(X)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto d
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	aA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aA) {
		goto J
	}
	aB = aA
K:
	u = aB
j:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = bj + i
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if u == 0 {
		goto L
	}
	aD = u
M:
	*(*int64)(unsafe.Add(a, uint32(ab+bi)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(k+i))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(i)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if bk == 0 {
		goto B
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	Fn1564(m, b+432, b+160, 89016, b+144, 1279448, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
t:
	a2 = Fn2538(m, J, 72)
	a = m.M
	h = a2
	goto u
c:
	t = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
O:
	t = base.I64_extend_i32_u(Q) | -2212217395085312
	goto h
w:
	au = 9221120237041090560
	goto x
k:
	a4 = 0
	O = Fn2516(m, a4, 4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = O + a5
	av = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(av) < 4294967296 {
		goto P
	}
	P = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	Q = O
	goto O
P:
	P = 1
	goto Q
y:
	aw = -2243003720663040
	goto z
i:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	Fn2647(m, b+480, b+128, 68536, 1476944)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	Fn1715(m, b+592, b+112, b+96, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
F:
	bm = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(E))+12))
	if bm == 0 {
		goto R
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	Fn2647(m, b+528, b+288, 68536, 1279520)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cf
	Fn1715(m, b+432, b+272, b+256, b+240)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
G:
	be = Fn2538(m, U, 72)
	a = m.M
	i = be
	goto H
d:
	u = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
I:
	if base.F64_ge(e, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
S:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
T:
	u = base.I64_extend_i32_u(aa) | -2212217395085312
	goto j
J:
	aB = 9221120237041090560
	goto K
l:
	bg = 0
	Y = Fn2516(m, bg, 4)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Y + bh
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aC) < 4294967296 {
		goto U
	}
	Z = 2
V:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	aa = Y
	goto T
U:
	Z = 1
	goto V
L:
	aD = -2243003720663040
	goto M
R:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ad = 72
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[7]))))
	A = ac * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(bp) <= uint32(r) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = r + ae
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(r)>>4)))) = uint8(ad)
	l = r
X:
	s = k + l
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	af = b + 224
	f = *(*float64)(unsafe.Add(a, uint32(af)))
	aG = *(*int64)(unsafe.Add(a, uint32(af)+8))
	aH = aG + -1
	if 3 < uint64(aH) {
		goto e
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Y
	}
	aI = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aI) {
		goto Z
	}
	aJ = aI
aa:
	v = aJ
m:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bv + l
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	if v == 0 {
		goto ab
	}
	aL = v
ac:
	*(*int64)(unsafe.Add(a, uint32(aj+bu)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	ci = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	Fn1169(m, b+432, b+208, b+192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
W:
	br = Fn2538(m, ae, ad)
	a = m.M
	l = br
	goto X
e:
	v = aG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
Y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	ai = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ae:
	v = base.I64_extend_i32_u(ai) | -2212217395085312
	goto m
Z:
	aJ = 9221120237041090560
	goto aa
n:
	bs = 0
	ag = Fn2516(m, bs, 4)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ag + bt
	aK = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(aK) < 4294967296 {
		goto af
	}
	ah = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ah
	ai = ag
	goto ae
af:
	ah = 1
	goto ag
ab:
	aL = -2243003720663040
	goto ac
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, A, ai, aj, ak, al, am, an, r, s int32
	var t, ao, ap, aq, ar, B, C, D, u, j, as, at, au, e, k, E int32
	var av, F, aw, v, G, H, ax, ay, I, az, aA, aB, aC, aD, aE, J int32
	var aF, aG, aH, l, aI, w, x, y int32
	var c, aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, aS, aT, f, aU, aV int64
	var aW, aX, aY, n, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, L int64
	var N, ba, bb, O, bc, bd, be, P, Q, R, S, T, o, U, V, bf int64
	var bg, bh, bi, bj, bk, bl, W, X, bm, bn, bo, bp, bq, br, bs, g int64
	var bt, bu, p, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var Y, Z, bF, h, aa, bG, z, bH, bI, d, bJ, i, ab, q, bK float64
	ac = m.G0
	b = ac - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+528)) < 131073 {
		goto g
	}
	Fn936(m, b+528)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Fn2647(m, b+512, b+384, 68320, 1107080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(K+-1) {
		goto r
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto h
	}
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn2647(m, b+2576, b+224, 68472, 1107296)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	ap = Fn2628(m, b+208, 84768, 8)
	a = m.M
	if ap == 0 {
		goto s
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	Fn789(m, b+2576, b+192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = O
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bc
	if O != 1 {
		goto i
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(bI, float64(13)) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4680498953651748864
	l = b + 464
j:
	bv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto t
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	w = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x < 6 {
		goto k
	}
	if x&2147483519 == 67 {
		goto k
	}
	bK = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bK) != 0) != 0 {
		y = w
		goto u
	}
k:
	y = b
u:
	bB = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
c:
	m.G0 = b + 2592
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ah + l1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1232)))
	bF = *(*float64)(unsafe.Add(a, uint32(A)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	Fn2647(m, b+448, b+352, 68320, 1107152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn1716(m, b+2576, b+336, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = h
	if 1 < uint64(f+-1) {
		goto v
	}
	aa = float64(0)
	if base.F64_gt(h, aa)|base.F64_lt(h, aa) != 1 {
		goto d
	}
	n = f
	z = h
l:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	am = Fn2628(m, b+272, 83552, 12)
	a = m.M
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto w
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	r = b + 256
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto m
	}
	if s&2147483519 == 67 {
		goto m
	}
	bH = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bH) != 0) != 0 {
		t = r
		goto x
	}
m:
	t = b + 240
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto c
r:
	if K == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	ag = Fn2522(m, b+368)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto h
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	Fn2647(m, b+432, b+288, 68320, 1107224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = aY
	z = bG
	goto l
v:
	if f == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	ak = Fn2522(m, b+304)
	a = m.M
	if ak != 0 {
		n = f
		z = h
		goto l
	}
	goto d
w:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto c
s:
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	Fn2647(m, b+464, b+144, 68472, 1107512)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	aB = Fn2628(m, b+128, 84816, 7)
	a = m.M
	if aB != 0 {
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn2647(m, b+2576, b+112, 68472, 1107584)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	aD = Fn2628(m, b+96, 84832, 5)
	a = m.M
	if aD != 0 {
		goto n
	}
	p = 195
	q = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
	l = b + 448
	goto j
i:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	C = 72
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[7]))))
	u = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(as) <= uint32(j) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = j + D
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(j)>>4)))) = uint8(C)
	e = j
z:
	k = ar + e
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	E = b + 176
	d = *(*float64)(unsafe.Add(a, uint32(E)))
	P = *(*int64)(unsafe.Add(a, uint32(E)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto f
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto A
	}
	R = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	o = S
o:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ay + e
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if o == 0 {
		goto D
	}
	U = o
E:
	*(*int64)(unsafe.Add(a, uint32(I+ax)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(e)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	Fn1656(m, b+464, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = b + 464
	goto j
y:
	au = Fn2538(m, D, C)
	a = m.M
	e = au
	goto z
f:
	o = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto o
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
F:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
G:
	o = base.I64_extend_i32_u(H) | -2212217395085312
	goto o
B:
	S = 9221120237041090560
	goto C
p:
	av = 0
	F = Fn2516(m, av, 4)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	v = F + aw
	T = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(d, float64(0))
	if uint64(T) < 4294967296 {
		goto H
	}
	G = 2
I:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	H = F
	goto G
H:
	G = 1
	goto I
D:
	U = -2243003720663040
	goto E
n:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aE + l1
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(J)+1248)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	bJ = *(*float64)(unsafe.Add(a, uint32(J)+1240))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn2647(m, b+416, b+80, 84784, 1107656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	Fn1716(m, b+2576, b+64, b+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = i
	if 1 < uint64(g+-1) {
		goto J
	}
	ab = float64(0)
	if base.F64_gt(i, ab)|base.F64_lt(i, ab) == 1 {
		p = g
		q = i
		goto e
	}
q:
	p = 195
	q = float64(83552)
	goto e
J:
	if g == 0 {
		goto q
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	aH = Fn2522(m, b+32)
	a = m.M
	if aH != 0 {
		p = g
		q = i
		goto e
	}
	goto q
t:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto c
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, o, ad, ae, af, h, i, j, ag, ah, k, l int32
	var n int32
	var f, p, e, ai, aj, ak, al, am, an, ao, ap, q, aq, g, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, r, aD, aE, aF, aG, s int64
	var aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, c, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, u int64
	var v, ba, bb, w, x, bc, bd, be, bf, d, bg, bh, y, z, A, bi int64
	var bj, bk, bl int64
	var bm, B, bn, bo, bp, C, D, bq, br, E, bs, bt, F, G, bu, H float64
	var bv float64
	I = m.G0
	b = I - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+672)) < 131073 {
		goto h
	}
	Fn936(m, b+672)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if L != 7 {
		goto o
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto i
	}
o:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l6)))
	e = 0
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	Fn2647(m, b+608, b+480, 87808, 1235600)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if ak != 1 {
		goto p
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bn, float64(5)) != 0 {
		goto k
	}
p:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	Fn2647(m, b+656, b+464, 87808, 1235672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if an != 1 {
		goto q
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(bo, float64(27)) != 0 {
		goto k
	}
q:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	Fn2647(m, b+608, b+448, 87808, 1235744)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	if q != 1 {
		goto c
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(bp, float64(6)) != 0 {
		goto c
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn2475(m, b+592, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(r+-1) {
		goto r
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		goto s
	}
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	h = b + 64
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto l
	}
	if i&2147483519 == 67 {
		goto l
	}
	bu = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0) != 0 {
		j = h
		goto t
	}
l:
	j = b + 48
t:
	be = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
e:
	m.G0 = b + 2720
	return
a:
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 0 {
		goto u
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto m
	}
	if l&2147483519 == 67 {
		goto m
	}
	bv = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != 0) != 0 {
		n = k
		goto v
	}
m:
	n = b
v:
	bk = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto e
b:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn2647(m, b+608, b+32, 87832, 1236176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+608))
	y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l5))) = H
	if base.I32_wrap_i64(y) != 7 {
		e = d
		goto j
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		e = d
		goto j
	}
	goto i
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	Fn2647(m, b+608, b+320, 87808, 1235816)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aH
	if s != 1 {
		goto n
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(bq, float64(22)) != 0 {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn2647(m, b+640, b+304, 87960, 1235888)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if V != 7 {
		d = e
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(br) != 0 {
		d = e
		goto b
	}
n:
	if 1 < uint64(p+-1) {
		goto w
	}
	E = float64(0)
	if base.F64_gt(B, E)|base.F64_lt(B, E) != 1 {
		goto f
	}
g:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn2647(m, b+608, b+240, 87864, 1236104)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	if e != 6 {
		aa = 0
		ab = Fn2516(m, aa, 6)
		a = m.M
		ac = *(*int32)(unsafe.Add(a, _consts[1]))
		o = ab + ac
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(o))) = N + 136
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Fn832(m, b+560, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(u+-1) {
		goto x
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+560))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
	d = 6
	goto b
r:
	if r == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	S = Fn2522(m, b+336)
	a = m.M
	if S != 0 {
		goto d
	}
	goto c
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn2647(m, b+608, b+272, 87808, 1235960)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	if t != 1 {
		goto y
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(bs, float64(5)) != 0 {
		d = e
		goto b
	}
y:
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	Fn2647(m, b+608, b+256, 87808, 1236032)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aR != 1 {
		goto g
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bt, float64(27)) != 0 {
		d = e
		goto b
	}
	goto g
w:
	if p == 0 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	W = Fn2522(m, b+288)
	a = m.M
	if W != 0 {
		goto g
	}
	goto f
x:
	v = 6
	if u == 0 {
		d = v
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	ae = Fn2522(m, b+80)
	a = m.M
	if ae == 0 {
		d = v
		goto b
	}
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, c, bX, d, E, aJ, bY, aK, F, bZ, G, H, aL, v, aM, aN int32
	var w, ab, b0, ac, ad, b1, aO, i, aP, I, o, J, ae, af, ag, ah int32
	var aQ, x, ai, b2, aR, j, f, aS, aT, aU, aV, aW, b3, p, y, b4 int32
	var b5, b6, aj, b7, aX, ak, K, b8, b9, aY, ca, cb, cc, cd, aZ, a0 int32
	var al, L, ce, cf, cg, a1, ch, q, z, ci, cj, ck, am, cl, a2, an int32
	var N, cm, cn, a3, co, cp, cq, cr, r, a4, s, a5, ao, a6, ap, O int32
	var P, Q, cs, a7, ct, a8, cu, cv, aq, ar, a9, as, at, ba, cw, bb int32
	var bc, bd, e, g, h, cx, cy, be, bf, b, bg, au, bh, bi, k, cz int32
	var cA, cB, cC, R, cD, cE, cF, cG, bj, bk, av, bl, bm, aw, bn, bo int32
	var ax, cH, cI, bp, bq, A, S, t, T, u, U, V, ay, cJ, cK, cL int32
	var br, az, cM, bs, cN, cO, bt, aA, cP, bu, cQ, cR, bv, aB, cS, bw int32
	var cT, cU, W, B, C, bx, aC, by, bz, bA, bB, bC int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, D, c5, c6, bD, aD, c7 int64
	var c8, bE, bF, aE, bG, aF, bH, bI, X, bJ, bK, bL, c9, da, db, bM int64
	var aG, dc, dd, bN, bO, aH, bP, aI, bQ, bR, Y, bS, bT, bU, de int64
	var df, Z, dg, aa, l, bV, n float64
	_, _, _, _, _, _ = b5, ca, cd, cj, co, cr
	bW = m.G0
	c = bW - 48
	m.G0 = c
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV&4294967167 != 67 {
		goto x
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
y:
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(df)
	aJ = *(*int32)(unsafe.Add(a, uint32(d+E)))
	if aJ != -1 {
		i = aJ
		goto z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c3
	Z = float64(0)
	bY = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*float64)(unsafe.Add(a, uint32(c)))
	F = aK + base.I32_trunc_sat_f64_u(dg)
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aK+(bZ-G)+-4)))
	if H < bY {
		l = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < aL {
		ad = aL
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = base.I32_wrap_i64(c4)
	if 83 <= v {
		goto A
	}
	w = 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < ab {
		goto B
	}
	if H < G {
		l = Z
		goto b
	}
	aa = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_s(aa)
C:
	if ac < 0 {
		l = Z
		goto b
	}
	ad = ac
i:
	l = base.F64_convert_i32_u(ad)
b:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aO = base.I32_trunc_sat_f64_s(l)
D:
	i = aO
z:
	aP = 2147483647
	if uint32(E) < uint32(aP) {
		goto E
	}
	I = aP
F:
	o = d + I
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if D != 67 {
		goto G
	}
	if 1 <= i {
		goto H
	}
	f = 0
l:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(bV, float64(0)) != 0 {
		goto I
	}
	aS = 9
J:
	if D != 67 {
		goto K
	}
	aT = aS
L:
	aU = f + aT*(i-f)
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto M
	}
	aW = 195
	b3 = m.G0
	p = b3 - 32
	m.G0 = p
	y = aV
m:
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b4 != 0 {
		goto N
	}
	Fn2540(m)
	a = m.M
	goto m
x:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	Fn1015(m, c+32, c+16)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		goto y
	}
n:
	return
A:
	if !(85 <= uint32(v)) {
		w = 2
		goto d
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto d
	}
	if v == 90 {
		goto O
	}
	aM = 8
P:
	if v == 89 {
		goto Q
	}
	aN = aM
R:
	w = aN
	goto d
O:
	aM = 4
	goto P
Q:
	aN = 2
	goto R
j:
	b0 = Fn2525(m, aa)
	a = m.M
	ac = b0
	goto C
B:
	if ab*w+G <= H {
		ad = ab
		goto i
	}
	l = Z
	goto b
k:
	b1 = Fn2525(m, l)
	a = m.M
	aO = b1
	goto D
E:
	I = E
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bC)
	m.G0 = c + 48
	return
a:
	if D == 67 {
		f = j
		goto l
	}
	if j == i {
		bC = E
		goto o
	}
	f = j
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	if i < 1 {
		j = aQ
		goto a
	}
	x = 0
S:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o+4+x))))
	if ai < 0 {
		j = x
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+32+int32(uint32(ai)>>3)&536870908)))
	if int32(uint32(b2)>>(uint(ai)%32))&1 == 0 {
		j = x
		goto a
	}
	aR = x + 1
	if i != aR {
		x = aR
		goto S
	}
	j = i
	goto a
H:
	J = 0
	ae = o + 4
T:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32((af+-128)&65535) < 65440 {
		j = J
		goto a
	}
	switch int32(uint32(af+-32)>>5) + -1 {
	case 0:
		ag = l3
		goto p
	case 1:
		goto U
	default:
	}
	ag = l2
p:
	if int32(uint32(ag)>>(uint(af)%32))&1 == 0 {
		j = J
		goto a
	}
	ah = J + 1
	if ah < i {
		J = ah
		ae = ae + 2
		goto T
	}
	j = ah
	goto a
U:
	ag = l4
	goto p
e:
	a4 = 2147483647
	if uint32(r) < uint32(a4) {
		goto V
	}
	s = a4
W:
	if D != 67 {
		goto X
	}
	if f < 1 {
		goto c
	}
	a5 = f & 3
	if uint32(f) < 4 {
		ar = 0
		goto Y
	}
	ao = s
	a6 = 0
	ap = I
Z:
	O = d + ao
	P = 4
	Q = d + ap
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(cs)
	a7 = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a7))))
	*(*uint8)(unsafe.Add(a, uint32(O+5))) = uint8(ct)
	a8 = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a8))))
	*(*uint8)(unsafe.Add(a, uint32(O+a7))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+10))))
	*(*uint8)(unsafe.Add(a, uint32(O+7))) = uint8(cv)
	aq = a6 + P
	if f&2147483644 != aq {
		ao = ao + P
		a6 = aq
		ap = ap + a8
		goto Z
	}
	if a5 == 0 {
		goto c
	}
	ar = aq
Y:
	a9 = 4
	as = ar + s + d + a9
	at = I + ar<<1 + d + a9
	ba = a5
aa:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cw)
	bb = ba + -1
	if bb != 0 {
		as = as + 1
		at = at + 2
		ba = bb
		goto aa
	}
c:
	bd = s + f
	if i <= f {
		by = bd
		goto ab
	}
	e = d + 33632
	g = f
	h = bd
ac:
	if D != 67 {
		goto ad
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1)+4)))
	n = base.F64_convert_i32_u(cx)
ae:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b = base.I32_trunc_sat_f64_s(n)
af:
	bg = b + -32
	if 95 < uint32(bg) {
		goto r
	}
	switch int32(uint32(bg)>>5) + -1 {
	case 0:
		au = l3
		goto s
	case 1:
		goto ag
	default:
	}
	au = l2
s:
	if int32(uint32(au)>>(uint(b)%32))&1 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(d+h)+4)) = uint8(b)
	bh = h + 1
	if bh < h {
		goto ah
	}
	bi = bh
ai:
	B = g
	C = bi
f:
	bx = B + 1
	if bx < B {
		goto aj
	}
	aC = bx
ak:
	if aC < i {
		g = aC
		h = C
		goto ac
	}
	by = C
ab:
	bz = by - s
	bA = 0
	if bA < bz {
		goto al
	}
	bB = bA
am:
	*(*int32)(unsafe.Add(a, uint32(d+r))) = bB
	bC = r
	goto o
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[54]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[7]))))
	al = aZ * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	ce = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
	if uint32(ce) <= uint32(L) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8]))) = L + a0
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	cg = 195
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(L)>>4)))) = uint8(cg)
	r = L
	goto e
I:
	aS = 6
	goto J
K:
	aT = 3
	goto L
ao:
	r = aY
	goto e
ap:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	c9 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c9) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[57]))
	cd = Fn2510(m, cc, 33561962, p)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8]))) = K + aX
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(K)>>4)))) = uint8(aW)
	aY = K
	goto t
N:
	b5 = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[58]))
	c6 = *(*int64)(unsafe.Add(a, _consts[59]))
	bD = c5 + c6
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	c7 = *(*int64)(unsafe.Add(a, _consts[61]))
	if c7 < 51 {
		aF = aD
		goto ar
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[62]))
	bE = c8 << 1
	bF = 134217728
	if bE < bF {
		goto as
	}
	aE = bF
at:
	if aD < aE {
		goto au
	}
	bG = aD
av:
	aF = bG
ar:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if uint64(bI) < uint64(bH) {
		goto aw
	}
	X = 0
ax:
	bJ = 1048576
	if uint64(bJ) < uint64(X) {
		goto ay
	}
	bK = bJ
az:
	if uint64(X) < uint64(aF) {
		goto aA
	}
	bL = aF
aB:
	if bD < bL {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn2559(m, bD)
	a = m.M
aC:
	if uint32(y) < 8193 {
		goto aD
	}
	b6 = Fn2560(m, y, aW)
	a = m.M
	aY = b6
	goto t
as:
	aE = bE
	goto at
au:
	bG = aE
	goto av
aw:
	X = int64(uint64(bH-bI) >> 2)
	goto ax
ay:
	bK = X
	goto az
aA:
	bL = bK
	goto aB
aD:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[54]))))
	b7 = Fn2558(m, aj)
	a = m.M
	if b7 == 0 {
		goto ap
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[7]))))
	ak = aj * 12
	K = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	if uint32(b8) <= uint32(K) {
		y = aX
		goto m
	}
	goto aq
an:
	a1 = 195
	ch = m.G0
	q = ch - 32
	m.G0 = q
	z = a0
u:
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	if ci != 0 {
		goto aE
	}
	Fn2540(m)
	a = m.M
	goto u
aF:
	r = a3
	goto e
aG:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	de = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(de) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[57]))
	cr = Fn2510(m, cq, 33561962, q)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8]))) = N + a2
	cn = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(N)>>4)))) = uint8(a1)
	a3 = N
	goto v
aE:
	cj = 0
	da = *(*int64)(unsafe.Add(a, _consts[58]))
	db = *(*int64)(unsafe.Add(a, _consts[59]))
	bM = da + db
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	dc = *(*int64)(unsafe.Add(a, _consts[61]))
	if dc < 51 {
		aI = aG
		goto aI
	}
	dd = *(*int64)(unsafe.Add(a, _consts[62]))
	bN = dd << 1
	bO = 134217728
	if bN < bO {
		goto aJ
	}
	aH = bO
aK:
	if aG < aH {
		goto aL
	}
	bP = aG
aM:
	aI = bP
aI:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if uint64(bR) < uint64(bQ) {
		goto aN
	}
	Y = 0
aO:
	bS = 1048576
	if uint64(bS) < uint64(Y) {
		goto aP
	}
	bT = bS
aQ:
	if uint64(Y) < uint64(aI) {
		goto aR
	}
	bU = aI
aS:
	if bM < bU {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn2559(m, bM)
	a = m.M
aT:
	if uint32(z) < 8193 {
		goto aU
	}
	ck = Fn2560(m, z, a1)
	a = m.M
	a3 = ck
	goto v
aJ:
	aH = bN
	goto aK
aL:
	bP = aH
	goto aM
aN:
	Y = int64(uint64(bQ-bR) >> 2)
	goto aO
aP:
	bT = Y
	goto aQ
aR:
	bU = bT
	goto aS
aU:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[54]))))
	cl = Fn2558(m, am)
	a = m.M
	if cl == 0 {
		goto aG
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[7]))))
	an = am * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	if uint32(cm) <= uint32(N) {
		z = a2
		goto u
	}
	goto aH
V:
	s = r
	goto W
X:
	if f == 0 {
		goto c
	}
	bc = 4
	base.MemoryCopy(m, d+s+bc, o+bc, f)
	goto c
ad:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o+g)+4)))
	n = base.F64_convert_i32_u(cy)
	goto ae
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aV
	}
	be = 2147483647
aW:
	if base.F64_ne(n, n) != 0 {
		goto aX
	}
	bf = be
aY:
	b = bf
	goto af
aV:
	be = -2147483648
	goto aW
aX:
	bf = 0
	goto aY
r:
	if base.F64_eq(bV, float64(0)) != 0 {
		goto aZ
	}
	k = d + h
	cz = 37
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(cz)
	if 255 < b {
		goto a0
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e+b>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cB)
	B = g
	C = h + 3
	goto f
ag:
	au = l4
	goto s
ah:
	bi = 2147483647
	goto ai
aZ:
	if b&-2048 != 55296 {
		goto a1
	}
	if 56319 < uint32(b) {
		goto w
	}
	bj = g + 1
	if bj == i {
		goto w
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1+6))))
	if uint32((bk+8192)&65535) <= 64511 {
		goto a2
	}
	aw = b<<10 + bk + -56613888
	bn = bj
a3:
	bo = 18
	ax = 1
	A = int32(uint32(aw)>>(uint(bo)%32)) | 240
	S = ax
	t = aw
	T = bn
	u = bo
	U = ax
	V = ax
g:
	ay = d + h
	cJ = 37
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+A>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+5)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e+A&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+6)) = uint8(cL)
	br = h + 3
	if U != 0 {
		goto a4
	}
	W = br
h:
	B = T
	C = W
	goto f
a0:
	cC = 117
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cC)
	R = 15
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>12)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>8)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>4)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(cG)
	B = g
	C = h + 6
	goto f
a5:
	bp = 12
	bq = 1
	A = int32(uint32(b)>>(uint(bp)%32)) | 224
	S = bq
	t = b
	T = g
	u = bp
	U = bq
	V = 0
	goto g
a2:
	Fn2536(m, 47, 33656)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2536(m, 47, 33656)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if !(128 <= b) {
		av = 0
		A = b
		S = av
		t = b
		T = g
		u = av
		U = 0
		V = av
		goto g
	}
	if !(2047 < uint32(b)) {
		bl = 6
		bm = 0
		A = int32(uint32(b)>>(uint(bl)%32)) | 192
		S = bm
		t = b
		T = g
		u = bl
		U = 1
		V = bm
		goto g
	}
	if uint32(b) <= 65535 {
		goto a5
	}
	aw = b
	bn = g
	goto a3
a4:
	az = d + br
	cM = 37
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(cM)
	bs = int32(uint32(t) >> (uint(u+-6) % 32))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(az)+5)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bs&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(az)+6)) = uint8(cO)
	bt = h + 6
	if S == 0 {
		W = bt
		goto h
	}
	aA = d + bt
	cP = 37
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(cP)
	bu = int32(uint32(t) >> (uint(u+-12) % 32))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+bu&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(cR)
	bv = h + 9
	if V == 0 {
		W = bv
		goto h
	}
	aB = d + bv
	cS = 37
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(cS)
	bw = int32(uint32(t) >> (uint(u+-18) % 32))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+5)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+6)) = uint8(cU)
	W = h + 12
	goto h
aj:
	aC = 2147483647
	goto ak
al:
	bB = bz
	goto am
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, aq, O, bT, bU, ar, as, P, at, Q, au, av, v int64
	var aw, ax, ay, bV, bW, bX, az, R, bY, bZ, aA, aB, S, aC, T, aD int64
	var aE, w, aF, aG, aH, b0, aI, b1, b2, b3, aJ, l, b4, aK, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, aL, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, aM, cq, cr, cs, ct, cu, cv, cw int64
	var cx, b, aN, cy, cz, cA, cB, U, e, f, aO, aP, cC, aQ, aR, V int32
	var x, cD, cE, cF, cG, g, aS, aT, W, X, y, z, A, cH, aU, cI int32
	var aV, cJ, cK, Y, Z, aW, aa, ab, aX, cL, aY, cM, c, ac, aZ, a0 int32
	var cN, a1, B, cO, C, D, a2, n, a3, a4, o, ad, cP, ae, af, cQ int32
	var a5, E, a6, a7, a8, a9, cR, h, p, cS, cT, cU, ag, cV, ba, ah int32
	var F, cW, cX, bb, cY, cZ, c0, c1, bc, bd, ai, G, c2, c3, c4, be int32
	var c5, i, q, c6, c7, c8, aj, c9, bf, ak, H, da, db, bg, dc, dd int32
	var de, df, r, I, bh, J, dg, dh, di, bi, bj, al, s, bk, bl, t int32
	var bm, bn, am, j, K, bo, dj, bp, bq, dk, br, an, bs, bt, bu, dl int32
	var bv, bw, bx, by, bz, dm, dn, do, dp, dq int32
	var dr, ds, dt, L, du, N, d, ao, dv, k, u, dw, dx float64
	_, _, _, _, _, _ = cT, cY, c1, c7, dc, df
	ap = 0
	cx = m.G0
	b = cx - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aN {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto s
	default:
	}
	if aN == 67 {
		goto g
	}
f:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA&4294967167 != 67 {
		goto t
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
u:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bG
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cB != 195 {
		goto g
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(ds)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+U)))
	aO = f << 1
	aP = aO + 6
	if uint32(aP) < 8193 {
		goto v
	}
	cC = Fn2538(m, aP, 67)
	a = m.M
	g = cC
h:
	*(*int32)(unsafe.Add(a, uint32(e+g))) = f
	if f == 0 {
		goto i
	}
	aS = f & 3
	if uint32(f) < 4 {
		Z = 0
		goto w
	}
	aT = 0
	W = g
	X = U
x:
	y = e + W
	z = 4
	A = e + X
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(cH)
	aU = 6
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	*(*uint16)(unsafe.Add(a, uint32(y+aU))) = uint16(cI)
	aV = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+aU))))
	*(*uint16)(unsafe.Add(a, uint32(y+aV))) = uint16(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(cK)
	Y = aT + z
	if f&-4 != Y {
		aT = Y
		W = W + aV
		X = X + z
		goto x
	}
	if aS == 0 {
		goto i
	}
	Z = Y
w:
	aW = 4
	aa = Z + U + e + aW
	ab = g + Z<<1 + e + aW
	aX = aS
y:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cL)
	aY = aX + -1
	if aY != 0 {
		aa = aa + 1
		ab = ab + 2
		aX = aY
		goto y
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
g:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH&4294967167 != 67 {
		goto z
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
A:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = c + base.I32_trunc_sat_f64_u(dt)
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ != -1 {
		E = aZ
		goto B
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	a0 = b + 224
	L = float64(0)
	cN = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*float64)(unsafe.Add(a, uint32(a0)))
	B = a1 + base.I32_trunc_sat_f64_u(du)
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(a1+(cO-C)+-4)))
	if D < cN {
		d = L
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < a2 {
		af = a2
		goto j
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	n = base.I32_wrap_i64(bQ)
	if 83 <= n {
		goto C
	}
	o = 1
c:
	ad = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < ad {
		goto D
	}
	if D < C {
		d = L
		goto b
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(o)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(N)
E:
	if ae < 0 {
		d = L
		goto b
	}
	af = ae
j:
	d = base.F64_convert_i32_u(af)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	a5 = base.I32_trunc_sat_f64_s(d)
F:
	E = a5
B:
	a6 = 6
	a7 = E * a6
	a8 = a7 + a6
	if uint32(a8) < 8193 {
		goto G
	}
	a9 = 195
	cR = m.G0
	h = cR - 32
	m.G0 = h
	p = a8
m:
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	if cS != 0 {
		goto H
	}
	Fn2540(m)
	a = m.M
	goto m
s:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dr) != 0 {
		goto f
	}
	Fn2536(m, 42, 39840)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2536(m, 42, 39840)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn1015(m, b+336, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto u
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO+13)>>3))+uint32(_consts[54]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[7]))))
	V = aQ * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	if !(uint32(cD) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))) = x + aR
		cE = *(*int32)(unsafe.Add(a, _consts[10]))
		cF = 67
		*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(x)>>4)))) = uint8(cF)
		g = x
		goto h
	}
	cG = Fn2538(m, aR, 67)
	a = m.M
	g = cG
	goto h
z:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	Fn1015(m, b+336, b+240)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto A
C:
	if !(85 <= uint32(n)) {
		o = 2
		goto c
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto c
	}
	if n == 90 {
		goto I
	}
	a3 = 8
J:
	if n == 89 {
		goto K
	}
	a4 = a3
L:
	o = a4
	goto c
I:
	a3 = 4
	goto J
K:
	a4 = 2
	goto L
k:
	cP = Fn2525(m, N)
	a = m.M
	ae = cP
	goto E
D:
	if ad*o+C <= D {
		af = ad
		goto j
	}
	d = L
	goto b
l:
	cQ = Fn2525(m, d)
	a = m.M
	a5 = cQ
	goto F
d:
	I = c + r
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if E < 1 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh|128 != 195 {
		goto N
	}
	ao = float64(0)
	J = 0
O:
	if bh != 195 {
		goto P
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dg <= J {
		u = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+J)+4)))
	k = base.F64_convert_i32_u(dh)
Q:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		u = k
		goto e
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		u = k
		goto e
	}
	al = base.I32_trunc_sat_f64_s(k)
R:
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	if al == 34 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(I+s)+4)) = uint8(al)
	bk = -1
	if bk < s {
		goto T
	}
	bl = bk
U:
	by = bl + 1
V:
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	bz = J + 1
	if bz != E {
		ao = base.F64_add(ao, float64(1))
		J = bz
		goto O
	}
M:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(r)
	aJ = 4675729272210456576
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn1200(m, b+304, b+176, b+160)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4675731471233712128
	if aK&4294967167 == 67 {
		goto W
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn1015(m, b+336, b+144)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
W:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	Fn1200(m, b+336, b+128, b+112)
	a = m.M
	dx = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dx
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	if aL&4294967167 == 67 {
		goto X
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	Fn1015(m, b+336, b+96)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
X:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if cj&4294967167 == 67 {
		goto Y
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	Fn1015(m, b+320, b+80)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
Y:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn1200(m, b+288, b+64, b+48)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	cq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4675732570745339904
	if aM&4294967167 == 67 {
		goto Z
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn1015(m, b+320, b+32)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
Z:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn1200(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 352
	return
G:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7+13)>>3))+uint32(_consts[54]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[7]))))
	ai = bc * 12
	G = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	if uint32(c2) <= uint32(G) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8]))) = G + bd
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	c4 = 195
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(G)>>4)))) = uint8(c4)
	r = G
	goto d
ab:
	r = bb
	goto d
ac:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	bV = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bV) >> 20)
	c0 = *(*int32)(unsafe.Add(a, _consts[57]))
	c1 = Fn2510(m, c0, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8]))) = F + ba
	cX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(F)>>4)))) = uint8(a9)
	bb = F
	goto n
H:
	cT = 0
	bR = *(*int64)(unsafe.Add(a, _consts[58]))
	bS = *(*int64)(unsafe.Add(a, _consts[59]))
	aq = bR + bS
	O = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	bT = *(*int64)(unsafe.Add(a, _consts[61]))
	if bT < 51 {
		Q = O
		goto ae
	}
	bU = *(*int64)(unsafe.Add(a, _consts[62]))
	ar = bU << 1
	as = 134217728
	if ar < as {
		goto af
	}
	P = as
ag:
	if O < P {
		goto ah
	}
	at = O
ai:
	Q = at
ae:
	au = 134217728
	av = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if uint64(av) < uint64(au) {
		goto aj
	}
	v = 0
ak:
	aw = 1048576
	if uint64(aw) < uint64(v) {
		goto al
	}
	ax = aw
am:
	if uint64(v) < uint64(Q) {
		goto an
	}
	ay = Q
ao:
	if aq < ay {
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn2559(m, aq)
	a = m.M
ap:
	if uint32(p) < 8193 {
		goto aq
	}
	cU = Fn2560(m, p, a9)
	a = m.M
	bb = cU
	goto n
af:
	P = ar
	goto ag
ah:
	at = P
	goto ai
aj:
	v = int64(uint64(au-av) >> 2)
	goto ak
al:
	ax = v
	goto am
an:
	ay = ax
	goto ao
aq:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[54]))))
	cV = Fn2558(m, ag)
	a = m.M
	if cV == 0 {
		goto ac
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[7]))))
	ah = ag * 12
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	if uint32(cW) <= uint32(F) {
		p = ba
		goto m
	}
	goto ad
aa:
	be = 195
	c5 = m.G0
	i = c5 - 32
	m.G0 = i
	q = bd
o:
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	if c6 != 0 {
		goto ar
	}
	Fn2540(m)
	a = m.M
	goto o
as:
	r = bg
	goto d
at:
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dd
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	b0 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b0) >> 20)
	de = *(*int32)(unsafe.Add(a, _consts[57]))
	df = Fn2510(m, de, 33561962, i)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8]))) = H + bf
	db = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(H)>>4)))) = uint8(be)
	bg = H
	goto p
ar:
	c7 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[58]))
	bX = *(*int64)(unsafe.Add(a, _consts[59]))
	az = bW + bX
	R = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	bY = *(*int64)(unsafe.Add(a, _consts[61]))
	if bY < 51 {
		T = R
		goto av
	}
	bZ = *(*int64)(unsafe.Add(a, _consts[62]))
	aA = bZ << 1
	aB = 134217728
	if aA < aB {
		goto aw
	}
	S = aB
ax:
	if R < S {
		goto ay
	}
	aC = R
az:
	T = aC
av:
	aD = 134217728
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if uint64(aE) < uint64(aD) {
		goto aA
	}
	w = 0
aB:
	aF = 1048576
	if uint64(aF) < uint64(w) {
		goto aC
	}
	aG = aF
aD:
	if uint64(w) < uint64(T) {
		goto aE
	}
	aH = T
aF:
	if az < aH {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn2559(m, az)
	a = m.M
aG:
	if uint32(q) < 8193 {
		goto aH
	}
	c8 = Fn2560(m, q, be)
	a = m.M
	bg = c8
	goto p
aw:
	S = aA
	goto ax
ay:
	aC = S
	goto az
aA:
	w = int64(uint64(aD-aE) >> 2)
	goto aB
aC:
	aG = w
	goto aD
aE:
	aH = aG
	goto aF
aH:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[54]))))
	c9 = Fn2558(m, aj)
	a = m.M
	if c9 == 0 {
		goto at
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[7]))))
	ak = aj * 12
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	da = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	if uint32(da) <= uint32(H) {
		q = bf
		goto o
	}
	goto au
N:
	Fn2536(m, 42, 39904)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aI
	}
	bi = 2147483647
aJ:
	if base.F64_ne(u, u) != 0 {
		goto aK
	}
	bj = bi
aL:
	al = bj
	goto R
P:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	Fn1096(m, b+336, b+208, b+192)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = dv
	goto Q
aI:
	bi = -2147483648
	goto aJ
aK:
	bj = 0
	goto aL
S:
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if t < 1 {
		goto q
	}
	bm = s + r
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto aM
	}
	am = bn
aN:
	if t == 1 {
		bt = am
		bu = 39976
		goto aO
	}
	j = am
	K = 0
aP:
	bo = c + K
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j)+4)) = uint8(dj)
	bp = j + 1
	if bp < j {
		goto aQ
	}
	bq = bp
aR:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(c+bq)+4)) = uint8(dk)
	br = j + 2
	if br < j {
		goto aS
	}
	an = br
aT:
	bs = K + 2
	if t&2147483646 != bs {
		j = an
		K = bs
		goto aP
	}
	if t&1 == 0 {
		goto q
	}
	bt = an
	bu = K + 39978
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bu)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+bt)+4)) = uint8(dl)
q:
	bv = t + s
	bw = 0
	if bw < bv {
		goto aU
	}
	bx = bw
aV:
	by = bx
	goto V
T:
	bl = s
	goto U
aM:
	am = bm
	goto aN
aQ:
	bq = 2147483647
	goto aR
aS:
	an = 2147483647
	goto aT
aU:
	bx = bv
	goto aV
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, R, S, T, U, V, W, i, X, Y, Z, aa, ab, ac, p, q int64
	var r, f, ad, ae, s, t, af, ag, u, ah, ai, aj, ak, v, w, al int64
	var am, x, an, ao, ap, aq, y, ar, as, at, au, c, z, A, av, aw int64
	var B, C, ax, ay, j, az, aA, aB, aC, aD, D, E, aE, aF, k, aG int64
	var aH, aI, aJ, aK, d, F int64
	var aL, b, g, G, aM, aN, l, H, aO, aP, aQ, I, aR, aS, aT, aU int32
	var aV, aW, aX, J, K, aY, aZ, a0, L, a1, a2, a3, a4, N, a5 int32
	var a6, a7, O, h, P, a8, a9, n, Q, ba, bb, o float64
	e = 0
	aL = m.G0
	b = aL - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto i
	}
	if g < 6 {
		goto i
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a6) == G) == G {
		goto m
	}
i:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 544
	return
m:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	V = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	Fn1154(m, b+512, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i == 0 {
		goto j
	}
	if i != 7 {
		goto n
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto j
	}
n:
	if base.I32_wrap_i64(i) != 6 {
		goto o
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn1715(m, b+528, b+384, b+368, b+352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+528))
	p = *(*int64)(unsafe.Add(a, uint32(b)+536))
	l = base.I32_wrap_i64(p)
	if l&-129 == 67 {
		goto k
	}
	if l < 6 {
		goto k
	}
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		goto p
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	goto b
a:
	return
c:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	K = Fn2642(m, b+144, b+128)
	a = m.M
	if K != 2 {
		L = K
		goto q
	}
	if 1 < uint64(f+-1) {
		goto g
	}
	if f == 2 {
		goto r
	}
	Q = h
s:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto g
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+240))
	L = base.B2i32(a0 == aY)
q:
	if L == 0 {
		goto g
	}
	B = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn1172(m, b+528, b+112, b+96, -1308455042)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto t
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto d
	}
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn1726(m, b+528, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
u:
	d = *(*int64)(unsafe.Add(a, uint32(b)+536))
	o = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto e
	}
v:
	N = base.I32_wrap_i64(d)
	if N < 6 {
		goto w
	}
	if N&-129 != 67 {
		goto e
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto b
l:
	c = *(*int64)(unsafe.Add(a, uint32(b)+536))
	n = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	if c == 0 {
		goto c
	}
	if c != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
x:
	J = base.I32_wrap_i64(c)
	if J < 6 {
		goto y
	}
	if J&-129 != 67 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto b
p:
	Fn2536(m, 42, 192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2536(m, 42, 152)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 2 < uint32(g+-34) {
		goto z
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	H = Fn2642(m, b+304, b+288)
	a = m.M
	if H != 2 {
		I = H
		goto A
	}
	if 1 < uint64(f+-1) {
		goto h
	}
	if f == 2 {
		goto B
	}
	P = h
C:
	if base.F64_ne(P, float64(0)) != 0 {
		goto h
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+240))
	I = base.B2i32(aQ == aO)
A:
	if I == 0 {
		goto h
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn1172(m, b+496, b+272, b+256, 1769632442)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if u == 0 {
		goto f
	}
	if u != 7 {
		goto D
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto f
	}
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn1726(m, b+528, b+240, b+224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
z:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn1597(m, l0, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	goto c
h:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn1172(m, b+496, b+208, b+192, -1308455042)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto E
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto f
	}
E:
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn1726(m, b+528, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
B:
	P = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	goto C
e:
	Fn2536(m, 42, 192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	goto e
g:
	D = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn1172(m, b+528, b+48, b+32, 1769632442)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto F
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto d
	}
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn1726(m, b+528, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
r:
	Q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	goto s
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, Q, i, p, e, q, R, S, r, s, T, U, j, t, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var k, am, an, u, v, ao, ap, w, x, aq, ar, y, z, as, at, A int64
	var B, au, av, C, D, aw, ax, ay, az, aA, aB, E, F, aC, aD int64
	var aE, b, l, f, aF, aG, aH, G, aI, aJ, aK, H, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, I, J, K, aT, L, N, O, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3 int32
	var a4, a5, n, P, o, a6, a7, g, h, a8, a9, ba float64
	c = 0
	aE = m.G0
	b = aE - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = l + base.I32_trunc_sat_f64_u(a4)
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aF) < 2 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aG) < 2 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+aH)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ != 0 {
		goto k
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	r = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn1304(m, b+624, b+400, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = j & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1300(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn2536(m, 42, 45672)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2536(m, 42, 45512)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2536(m, 42, 7248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+aK)))
	if e != 0 {
		goto o
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	goto d
i:
	if d&4398046511104 == 0 {
		goto p
	}
	G = b + 624
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = Q
	n = a5
q:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI == 0 {
		goto l
	}
	goto j
p:
	i = int64(uint64(d)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto q
o:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		H = b + 624
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
e:
	if t != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn2474(m, b+624, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn1174(m, b+512, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aP != 0 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
s:
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn1172(m, b+624, b+256, b+240, 378559351)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aR != 2 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto b
	}
	w = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn1123(m, b+624, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(g)
t:
	y = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn1123(m, b+592, b+192, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	O = base.I32_trunc_sat_f64_s(h)
u:
	if O|K == 0 {
		goto v
	}
	A = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn1172(m, b+624, b+160, b+144, 1217607948)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aV != 2 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	C = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn1172(m, b+496, b+128, b+112, 344506837)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn1115(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn2536(m, 42, 45584)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto m
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	I = 2147483647
x:
	if base.F64_ne(g, g) != 0 {
		goto y
	}
	J = I
z:
	K = J
	goto t
w:
	I = -2147483648
	goto x
y:
	J = 0
	goto z
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	L = 2147483647
B:
	if base.F64_ne(h, h) != 0 {
		goto C
	}
	N = L
D:
	O = N
	goto u
A:
	L = -2147483648
	goto B
C:
	N = 0
	goto D
v:
	E = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1172(m, b+624, b+64, b+48, -1892672149)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if a0 != 0 {
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto b
	}
	if base.I32_wrap_i64(k) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, aa, h, q, x, e, y, ab, ac, z, A, ad, ae, r, B int64
	var l, af, ag, ah, ai, aj, C, ak, al, s, am, an, ao, ap, aq, n int64
	var i, ar, as, D, at, au, av, aw, E, ax, ay, az, aA, aB, aC, F int64
	var aD, aE, t, G, H, aF int64
	var aG, b, f, g, aH, aI, aJ, I, aK, aL, aM, J, aN, K, u, aO int32
	var aP, L, N, aQ, aR, aS, O, o, c, aT, aU, aV, P, aW, aX, aY int32
	var Q, R, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, p, v, S, T, ba, bb, U, V, w, W, X, bc, j, Y float64
	var bd, be, Z, bf float64
	k = 0
	aG = m.G0
	b = aG - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = f + base.I32_trunc_sat_f64_u(a8)
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aH) < 2 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aI) < 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aJ)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto s
	}
	v = base.F64_reinterpret_i64(d)
	q = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aL != 0 {
		goto u
	}
t:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	z = 4675453294791884800
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn1304(m, b+336, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	B = r & 4294967295
	if B != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto g
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if l == 0 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	K = base.I32_trunc_sat_f64_u(T)
	if l != 7 {
		goto v
	}
	if K == 0 {
		goto h
	}
v:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	u = base.I32_wrap_i64(l)
	if u == 7 {
		L = K
		goto i
	}
	if u != 33 {
		goto w
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn1164(m, b+304, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = ah
	U = ba
x:
	if base.I32_wrap_i64(s) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
k:
	m.G0 = b + 352
	return
y:
	Fn2536(m, 42, 45896)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2536(m, 42, 5720)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 45832)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2536(m, 42, 45760)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 5720)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2536(m, 42, 7248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if d&4398046511104 == 0 {
		goto A
	}
	I = b + 336
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = a9
	h = aa
B:
	if h == 0 {
		goto b
	}
	if h != 7 {
		v = p
		q = h
		goto f
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
	v = p
	q = h
	goto f
A:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto B
u:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aM)))
	if e == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		J = b + 336
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
g:
	if B != 6 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn1715(m, b+336, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	O = base.I32_wrap_i64(n)
	if O < 6 {
		goto m
	}
	if O&-129 == 67 {
		goto m
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = base.I32_trunc_sat_f64_u(w)
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto d
	}
	if c < 6 {
		goto d
	}
	if base.B2i32(c == 7)&base.B2i32(o == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if c == 7 {
		P = o
		goto n
	}
	if c != 33 {
		goto C
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn1278(m, b+336, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(D+-1) {
		goto D
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+336))
	X = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(W, X) | base.F64_lt(W, X) ^ 1)
e:
	Y = float64(0)
	if base.F64_gt(j, Y)|base.F64_lt(j, Y) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto k
j:
	Fn1445(m, l0, u)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto k
i:
	N = f + L
	al = int64(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	s = al
	U = base.F64_convert_i32_s(aQ)
	goto x
w:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn1162(m, b+336, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	if base.I32_wrap_i64(C) != 7 {
		goto j
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+320))
	L = base.I32_trunc_sat_f64_u(bb)
	goto i
o:
	if i != 7 {
		goto E
	}
	if o == 0 {
		goto l
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	if c == 7 {
		Q = o
		goto q
	}
	if c != 33 {
		goto F
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn1164(m, b+304, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = aA
	Z = bd
G:
	if base.I32_wrap_i64(t) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
H:
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn1115(m, b+320, b+48, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(bf, float64(0)) != 0 {
		goto y
	}
	goto p
d:
	if i == 0 {
		goto l
	}
	goto o
n:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+P)+4)))
	j = base.F64_convert_i32_u(aW & 1)
	goto e
C:
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn1162(m, b+320, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	if base.I32_wrap_i64(E) != 7 {
		goto p
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = base.I32_trunc_sat_f64_u(bc)
	goto n
D:
	if base.B2i32(D == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	aU = Fn2522(m, b+112)
	a = m.M
	j = base.F64_convert_i32_u(base.B2i32(aU == 0))
	goto e
r:
	Fn1445(m, b+224, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
q:
	R = f + Q
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = aE
	Z = base.F64_convert_i32_s(aZ)
	goto G
F:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn1162(m, b+336, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	if base.I32_wrap_i64(F) != 7 {
		goto r
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Q = base.I32_trunc_sat_f64_u(be)
	goto q
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, C, ag, h, ah, ai, D, aj, ak, al, am, E, an, F, ao, ap int64
	var aq, ar, as, e, G, at, au, av, aw, H, ax, ay, az, aA, aB, q int64
	var d, aC, aD, aE, aF, I, J, aG, aH, f, K, L, N, aI, aJ, aK int64
	var aL, O, aM, aN, aO int64
	var aP, b, j, g, i, aQ, P, l, aR, aS, Q, R, r, S, aT, aU int32
	var s, t, aV, T, U, aW, V, W, aX, u, k, aY, aZ, a0, X, v int32
	var Y, n, a1, Z, w, a2, a3, o, x, a4, a5, a6, aa, a7, ab, a8 int32
	var a9, ba int32
	var bb, bc, p, ac, ad, bd, y, be, bf, z, A, ae, B, af float64
	c = 0
	aP = m.G0
	b = aP - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = j + base.I32_trunc_sat_f64_u(bb)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ != 72 {
		goto b
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	l = *(*int32)(unsafe.Add(a, uint32(j+P)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn1540(m, b+448, b+288)
	a = m.M
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[68]))
	Q = base.B2i32(-1 < l) & base.B2i32(aS == aR)
	p = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if h != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	t = 1
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	Fn1162(m, b+432, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	if base.I32_wrap_i64(E) != 7 {
		V = t
		W = 1
		goto n
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = t
	U = base.I32_trunc_sat_f64_u(bd)
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j+U)+4)))
	V = T
	W = (aW ^ -1) & 1
n:
	if Q&(V|W) == 0 {
		goto b
	}
	if h == 0 {
		goto g
	}
p:
	if h != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto g
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn1539(m, b+448, b+80, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
g:
	if i < 1 {
		goto r
	}
	u = j
	k = 0
s:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aY) <= uint32(k) {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aZ) <= uint32(k) {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+a0)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	v = l + k
	y = base.F64_convert_i32_s(v)
	be = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if -1 < v {
		n = v
		goto u
	}
	if base.F64_gt(y, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	n = Y
u:
	if 2147483646 < uint32(n) {
		goto h
	}
	if base.F64_ne(y, base.F64_convert_i32_u(n)) != 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn2613(m, base.I32_trunc_sat_f64_u(be), n, b)
	a = m.M
x:
	Z = k + 1
	if i != Z {
		u = u + 8
		k = Z
		goto s
	}
r:
	af = base.F64_convert_i32_s(l + i)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 464
	return
i:
	Fn2536(m, 42, 5200)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2536(m, 42, 5248)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto i
	}
	if q != 7 {
		goto A
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto i
	}
A:
	w = base.I32_wrap_i64(q)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto B
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Fn1398(m, b+416, b+224, b+208, b+192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
C:
	I = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn1155(m, b+448, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(base.F64_add(z, base.F64_convert_i32_s(i)), float64(9.007199254740991e+15)) != 0 {
		goto z
	}
	if i < 1 {
		B = z
		goto D
	}
	o = 0
	x = j
	A = z
E:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a4) <= uint32(o) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a5) <= uint32(o) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(x+a6)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ae = base.F64_add(A, float64(1))
	Fn1170(m, b+448, b+160, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ab = o + 1
	if i != ab {
		o = ab
		x = x + 8
		A = ae
		goto E
	}
	B = ae
D:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1539(m, b+448, b+112, b+96)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = B
	goto y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	R = base.I32_trunc_sat_f64_u(p)
	r = base.B2i32(h == 7) & base.B2i32(R == 0)
	S = base.I32_wrap_i64(h)
	if S == 7 {
		T = r
		U = R
		goto o
	}
	if S != 33 {
		t = r
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn1278(m, b+448, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto G
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = float64(0)
	s = base.F64_gt(ac, ad) | base.F64_lt(ac, ad) ^ 1
k:
	if Q&(r|(s^1)) == 0 {
		goto b
	}
	goto p
a:
	return
G:
	if base.B2i32(D == 0) != 0 {
		s = 1
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	aU = Fn2522(m, b+256)
	a = m.M
	s = base.B2i32(aU == 0)
	goto k
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	goto d
t:
	if e&4398046511104 != 0 {
		X = b + 448
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
v:
	Y = -1
	goto w
h:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn1159(m, b+352, b+48, b+32, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto x
B:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	goto C
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	goto f
F:
	if f&4398046511104 != 0 {
		aa = b + 448
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
}
func Fn1217(m *base.Module) int32 {
	a := m.M
	var bb, bc, b, c, f, Z, bd, aa, n, D, o, be, bf, E, v, ab int32
	var F, p, i, G, ac, ad, bg, bh, bi, bj, bk, bl, q, g, ae, H int32
	var h, j, I, af, bm, bn, ag, ah, J, bo, bp, ai, bq, br, K, aj int32
	var d, bs, bt, bu, ak, bv, bw, al, am, w, r, x, an, bx, by, ao int32
	var ap, e, aq, ar, L, N, y, bz, s, bA, O, P, bB, as, at, au int32
	var av, aw, z, ax, Q, A, t, bC, bD, ay, bE, bF, bG, az, aA, aB int32
	var aC, bH, bI, aD, u, k, aE, bJ, bK, bL, aF, aG, aH, aI, bM, bN int32
	var aJ, R, bO, l, bP, bQ, bR, aK, S, aL, bS, bT, bU, T int32
	var aM, aN, aO, aP, aQ, aR, bV, aS, aT, aU, aV, aW, aX, B, aY, bW int64
	var aZ, a0, C, a1, bX, a2, a3, a4, a5, a6, a7 int64
	var bY, bZ, a8, U, b0, b1, a9, V, W, X, b2, b3, b4, b5, ba, Y float64
	_, _, _, _, _, _, _, _, _ = bb, bd, bp, bA, bB, bF, bH, bJ, bM
	bb = 0
	aM = 0
	bc = m.G0
	b = bc - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	Z = *(*int32)(unsafe.Add(a, _consts[70]))
	if Z <= f {
		p = f
		i = -1
		goto e
	}
	bd = 0
	bY = *(*float64)(unsafe.Add(a, _consts[71]))
	bZ = *(*float64)(unsafe.Add(a, _consts[72]))
	aa = base.I32_trunc_sat_f64_u(bZ) + c + 4
	n = -1
	D = f << 1
	o = f
t:
	if base.F64_eq(bY, float64(0)) != 0 {
		goto u
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aa+D))))
	E = be
v:
	if E != 125 {
		goto w
	}
	p = o
	i = n
e:
	if i == -1 {
		goto x
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = 4665597272560500736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	G = Fn1629(m, f, i, b+192)
	a = m.M
	if G == -1 {
		goto y
	}
	ac = i + 1
	if G == 0 {
		q = ac
		goto f
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = 4676965123280076800
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	ad = Fn1629(m, ac, p, b+176)
	a = m.M
	if ad == -1 {
		goto z
	}
	if G == 2 {
		goto A
	}
	a8 = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a8
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	bV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bg = Fn1632(m, ad, b+160)
	a = m.M
	T = bg
g:
	m.G0 = b + 352
	return T
C:
	p = v
	i = F
	goto e
u:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+o))))
	E = bf
	goto v
w:
	v = o + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = v
	if n == -1 {
		goto D
	}
	ab = n
E:
	if E == 61 {
		goto F
	}
	F = n
G:
	if v < Z {
		n = F
		D = D + 2
		o = v
		goto t
	}
	goto C
D:
	ab = o
	goto E
F:
	F = ab
	goto G
y:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = 4665658845211656192
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn1207(m, b, b+128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = 4665825970979078144
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn1207(m, b, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if g < 1 {
		goto b
	}
	ae = c + 8424
	H = p - q
	h = 0
I:
	if H < 1 {
		goto J
	}
	j = 0
	I = q<<1 + c + 4
K:
	af = h + j
	if af < 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if bm <= af {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+j)+uint32(_consts[74]))))
	J = bn
L:
	switch J + -59 {
	case 0, 2:
		goto c
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[70]))
	if bo <= q+j {
		K = -1
		goto i
	}
	bp = 0
	b0 = *(*float64)(unsafe.Add(a, _consts[72]))
	ai = base.I32_trunc_sat_f64_u(b0)
	b1 = *(*float64)(unsafe.Add(a, _consts[71]))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto M
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(I+ai))))
	K = bq
i:
	if J != K {
		goto c
	}
	aj = j + 1
	if aj < H {
		j = aj
		I = I + 2
		goto K
	}
J:
	a9 = math.Float64frombits(uint64(0x7ff8000000000000))
	d = h + H
	if d < 0 {
		V = a9
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if bs <= d {
		V = a9
		goto j
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d)+4)))
	V = base.F64_convert_i32_u(bt)
j:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	aY = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	bW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	bu = Fn2642(m, b+64, b+48)
	a = m.M
	switch bu {
	case 0, 2:
		goto c
	default:
	}
	if d < -1 {
		goto k
	}
	ak = d + 1
	aZ = base.I64_extend_i32_u(ak)
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	if a0 <= aZ {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ak)+4)))
	w = bv
l:
	if g <= d+2 {
		y = 0
		goto m
	}
	r = d
	x = 0
O:
	an = r + 2
	if an < 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if bx <= an {
		goto n
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+8430+r))))
	e = by
P:
	if e == 59 {
		y = x
		goto m
	}
	if w != 103 {
		goto Q
	}
	aq = e + -48
	if uint32(aq) < 10 {
		L = aq
		goto o
	}
	if 5 < uint32(e+-97) {
		goto R
	}
	L = e + -87
o:
	N = L + x<<4
S:
	if r+3 < g {
		r = r + 1
		x = N
		goto O
	}
	y = N
m:
	if w != 103 {
		goto T
	}
	bz = m.G0
	s = bz - 16
	m.G0 = s
	b2 = *(*float64)(unsafe.Add(a, _consts[75]))
	if base.F64_ne(b2, float64(0)) != 0 {
		goto U
	}
	Fn1059(m, s)
	a = m.M
U:
	bA = 0
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	if P < 1 {
		R = O
		goto p
	}
	bB = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, _consts[75]))
	at = base.I32_trunc_sat_f64_u(b3)
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto V
	}
	av = au
W:
	aw = as + av
	z = O
	ax = P
	Q = aw + P<<2
	A = aw
	t = -1
X:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if int32(uint32(y)>>(uint(bC)%32))&1 == 0 {
		goto Y
	}
	if t == -1 {
		goto Z
	}
	u = z
	k = t
d:
	aE = ax + -1
	if aE != 0 {
		z = u
		ax = aE
		Q = Q + 1
		A = A + 4
		t = k
		goto X
	}
	if k == -1 {
		R = u
		goto p
	}
	Fn1053(m, s, 1)
	a = m.M
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*int32)(unsafe.Add(a, _consts[76]))
	b5 = *(*float64)(unsafe.Add(a, _consts[78]))
	aF = bL<<3 + base.I32_trunc_sat_f64_u(b5)
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto aa
	}
	aH = aG
ab:
	aI = bK + aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[76]))
	aJ = bN + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = aJ
	R = aJ
p:
	m.G0 = s + 16
	T = R - O
	goto g
x:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = 4665742408095367168
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	bi = Fn1629(m, f, p, b+112)
	a = m.M
	if bi == -1 {
		q = f
		goto f
	}
	bj = 0
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if bk&128 == bj {
		goto H
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn1207(m, b, b+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn1207(m, b, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a8 = float64(1)
	goto B
a:
	return 0
b:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = 4665711621769789440
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn1207(m, b, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	goto b
c:
	if g <= h {
		S = h
		goto q
	}
	l = h
ad:
	ba = math.Float64frombits(uint64(0x7ff8000000000000))
	if l < 0 {
		Y = ba
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if bP <= l {
		Y = ba
		goto r
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8428+l))))
	Y = base.F64_convert_i32_u(bQ)
r:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	a1 = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	bX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	bR = Fn2642(m, b+32, b+16)
	a = m.M
	switch bR {
	case 0, 2:
		goto ae
	default:
		S = l
	}
q:
	aL = S + 1
	if aL < g {
		h = aL
		goto I
	}
	goto ac
h:
	U = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(U, float64(0)) != 0 {
		goto af
	}
	ag = 2147483647
ag:
	if base.F64_ne(U, U) != 0 {
		goto ah
	}
	ah = ag
ai:
	J = ah
	goto L
af:
	ag = -2147483648
	goto ag
ah:
	ah = 0
	goto ai
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+q+(j+ai)+4))))
	K = br
	goto i
k:
	W = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	al = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	am = al
am:
	w = am
	goto l
N:
	if a0 <= aZ {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+uint32(_consts[80]))))
	w = bw
	goto l
aj:
	al = -2147483648
	goto ak
al:
	am = 0
	goto am
n:
	X = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(X, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(X, X) != 0 {
		goto ap
	}
	ap = ao
aq:
	e = ap
	goto P
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
Q:
	N = x*10 + e + -48
	goto S
R:
	if uint32(e+-65) < 6 {
		goto ar
	}
	ar = -1
as:
	L = ar
	goto o
ar:
	ar = e + -55
	goto as
T:
	if i != -1 {
		goto b
	}
	bO = Fn1627(m, y)
	a = m.M
	T = bO
	goto g
V:
	av = at
	goto W
Y:
	ay = -1
	if t == ay {
		u = z
		k = ay
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn1053(m, s, 1)
	a = m.M
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[76]))
	b4 = *(*float64)(unsafe.Add(a, _consts[78]))
	az = bG<<3 + base.I32_trunc_sat_f64_u(b4)
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto at
	}
	aB = aA
au:
	aC = as + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[76]))
	aD = bI + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = aD
	u = aD
	k = -1
	goto d
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	u = z
	k = bD
	goto d
at:
	aB = az
	goto au
aa:
	aH = aF
	goto ab
s:
	S = g
	goto q
ae:
	aK = l + 1
	if g != aK {
		l = aK
		goto ad
	}
	goto s
	goto s
}
func Fn1310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aa, ab, ac, bv, bw, ad, bx, ae, by, bz, bA, af, h, ag, ah int64
	var ai, aj, i, ak, al, am, bB, bC, an, j, ao, ap, aq, f, bD, bE int64
	var bF, bG, ar, as, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, l, bX, at, w, bY, au int64
	var bZ, b, b0, r, av, aw, ax, N, x, b1, b2, b3, O, n, P, ay int32
	var az, Q, y, b4, b5, b6, b7, d, b8, z, aA, aB, b9, aC, ca, aD int32
	var aE, cb, A, cc, cd, aF, ce, aG, aH, cf, cg, ch, aI, aJ, R, B int32
	var ci, cj, ck, cl, o, cm, aK, C, aL, cn, aM, aN, co, aO, aP, aQ int32
	var cp, aR, aS, aT, S, D, cq, cr, cs, ct, k, cu, aU, E, aV, aW int32
	var p, cv, cw, cx, aX, cy, cz, cA, aY, s, T, cB, c, aZ, cC, a0 int32
	var U, cD, cE, cF, cG, cH, cI, a1, a2, V, F, cJ, cK, cL, cM, g int32
	var cN, a3, G, a4, a5, cO, t, a6, a7, W, H, cP, cQ, cR, cS, e int32
	var cT, a8, cU, a9, cV, ba, cW, cX, bb, cY, bc, bd, cZ, c0, c1, c2 int32
	var be, c3, bf, bg, bh, X, I, c4, c5, c6, c7, u, c8, bi, J, bj int32
	var bk, bl, bm, Y, K, c9, da, db, L, Z, bn, bo, bp, dc, dd, de int32
	var q, df, dg, dh, bq, di, dj, dk, br, dl, dm, dn int32
	var do, bs, dp, dq, dr, bt, bu float64
	v = 0
	bZ = m.G0
	b = bZ - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b0 != 6 {
		goto g
	}
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(do) != 57624 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	aw = 32
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[7]))))
	N = av * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	if uint32(b1) <= uint32(x) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))) = x + ax
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(x)>>4)))) = uint8(aw)
	O = x
l:
	n = r + O
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aa
	ab = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(n))) = ab
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aa
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+34)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 32
	bs = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bs
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[7]))))
	Q = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[9])))
	if uint32(b4) <= uint32(y) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))) = y + az
	b5 = *(*int32)(unsafe.Add(a, _consts[10]))
	b6 = 37
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(y)>>4)))) = uint8(b6)
	d = y
n:
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b8+d))) = P
	z = d + 32
	aA = 0
o:
	aB = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = b9 + z
	*(*uint8)(unsafe.Add(a, uint32(aC+-16))) = uint8(aB)
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(aC+-24))) = ac
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = ca + z
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(aD+-8))) = ac
	aE = aA + 2
	if 2 != aE {
		z = z + 32
		aA = aE
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cb+d)+4)) = 2
	A = r + d
	cc = 32
	*(*uint8)(unsafe.Add(a, uint32(A)+32)) = uint8(cc)
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = bs
	cd = 0
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aF == cd {
		goto h
	}
	if uint32(d) < uint32(aF) {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = int32(uint32(d) >> 5)
	aH = ce + aG&134217472 + aG&224
	bv = *(*int64)(unsafe.Add(a, uint32(aH)))
	bw = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if bv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bw^-1) == 0 {
		goto h
	}
p:
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(d)>>9)))) = uint8(cg)
h:
	ch = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(ch)
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[7]))))
	R = aI * 12
	B = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	ci = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	if uint32(ci) <= uint32(B) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))) = B + aJ
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	ck = 72
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(B)>>4)))) = uint8(ck)
	o = B
r:
	cm = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aK + o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aL = o + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aK+aL, int32(0), int32(32))
	cn = 0
	aM = *(*int32)(unsafe.Add(a, _consts[82]))
	aN = Fn2516(m, cn, 6)
	a = m.M
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = aN + co
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aO))) = aM + 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aN)
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	aP = 0
	Fn2613(m, o, aP, b+64)
	a = m.M
	aQ = Fn2516(m, aP, 6)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = aQ + cp
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aR))) = aM + 3
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aQ)
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	by = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	Fn2613(m, o, 1, b+48)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[7]))))
	S = aS * 12
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	cq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	if uint32(cq) <= uint32(D) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8]))) = D + aT
	cr = *(*int32)(unsafe.Add(a, _consts[10]))
	cs = 72
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(D)>>4)))) = uint8(cs)
	k = D
t:
	cu = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aU + k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aV = k + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	aW = 0
	Fn2613(m, k, aW, b+32)
	a = m.M
	p = r + o
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if cv == aW {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cw != 0 {
		goto v
	}
u:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	Fn2613(m, k, 1, b+16)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cy) < 2 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 < uint32(cz) {
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn2613(m, k, 2, b)
	a = m.M
	bu = base.F64_convert_i32_u(k)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = bu
	m.G0 = b + 432
	return
b:
	Fn2536(m, 42, 31480)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2536(m, 42, 31528)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2536(m, 42, 31328)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	s = b + 416
	T = b + 272
	cB = m.G0
	c = cB - 48
	m.G0 = c
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aZ == 6 {
		goto A
	}
	if aZ != 33 {
		goto B
	}
	cC = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(T)))
	U = a0 + base.I32_trunc_sat_f64_u(dp)
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if cD == cC {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cE != 0 {
		goto D
	}
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
f:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	Fn1254(m, s, c)
	a = m.M
i:
	m.G0 = c + 48
	dr = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(dr, float64(0)) != 0 {
		goto z
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[7]))))
	V = a1 * 12
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	if uint32(cJ) <= uint32(F) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))) = F + a2
	cK = *(*int32)(unsafe.Add(a, _consts[10]))
	cL = 72
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(F)>>4)))) = uint8(cL)
	g = F
F:
	cN = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = a3 + g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a4 = g + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	a5 = 1
	Fn2613(m, g, a5, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	Fn2613(m, g, 2, b+240)
	a = m.M
	cO = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[7]))))
	W = a6 * 12
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	if uint32(cP) <= uint32(H) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8]))) = H + a7
	cQ = *(*int32)(unsafe.Add(a, _consts[10]))
	cR = 37
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(H)>>4)))) = uint8(cR)
	e = H
H:
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cT+e))) = cO
	a8 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = cU + e + a8
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+16)) = uint8(a8)
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cV+e)+4)) = a5
	ba = t + e
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(ba)+16)) = uint8(cW)
	bt = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(ba)+8)) = bt
	cX = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	if bb == cX {
		goto j
	}
	if uint32(e) < uint32(bb) {
		goto I
	}
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	bc = int32(uint32(e) >> 5)
	bd = cY + bc&134217472 + bc&224
	bD = *(*int64)(unsafe.Add(a, uint32(bd)))
	bE = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if bD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bE^-1) == 0 {
		goto j
	}
I:
	cZ = *(*int32)(unsafe.Add(a, _consts[5]))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(e)>>9)))) = uint8(c0)
j:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[82]))
	be = Fn2516(m, c1, 6)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = be + c3
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bf))) = c2 + 4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(be)
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[7]))))
	X = bg * 12
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	if uint32(c4) <= uint32(I) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8]))) = I + bh
	c5 = *(*int32)(unsafe.Add(a, _consts[10]))
	c6 = 72
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(I)>>4)))) = uint8(c6)
	u = I
K:
	c8 = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bi + u
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 4
	bj = u + 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	base.MemoryFill(m, bi+bj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(u)
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn2613(m, u, 0, b+224)
	a = m.M
	bk = 7
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[7]))))
	Y = bl * 12
	K = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	if uint32(c9) <= uint32(K) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8]))) = K + bm
	da = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(K)>>4)))) = uint8(bk)
	L = K
M:
	Z = t + L
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 281474976972800
	bn = L + 16
	bo = 2147483647
	if uint32(bn) < uint32(bo) {
		goto N
	}
	bp = bo
O:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	ar = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(L)
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	Fn1172(m, b+384, b+208, b+192, 132808088)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	Fn1181(m, b+288, b+176, b+160)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	Fn2481(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	Fn2613(m, g, 0, b+80)
	a = m.M
	q = t + g
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(df) < 2 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(dg) < 2 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(t+dh)+8))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	goto b
k:
	b3 = Fn2538(m, ax, aw)
	a = m.M
	O = b3
	goto l
m:
	b7 = Fn2538(m, az, 37)
	a = m.M
	d = b7
	goto n
q:
	cl = Fn2538(m, aJ, 72)
	a = m.M
	o = cl
	goto r
s:
	ct = Fn2538(m, aT, 72)
	a = m.M
	k = ct
	goto t
v:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(r+cx)))
	if h == 0 {
		ag = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		aX = b + 368
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
x:
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(r+cA)+8))
	if i == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		aY = b + 368
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*float64)(unsafe.Add(a, uint32(T)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+base.I32_trunc_sat_f64_u(dq))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[81]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(cI)>>4) & 1)
	goto i
B:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto i
D:
	cF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j = *(*int64)(unsafe.Add(a, uint32(a0+cF)))
	if j == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn2517(m, c+32, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
E:
	cM = Fn2538(m, a2, 72)
	a = m.M
	g = cM
	goto F
G:
	cS = Fn2538(m, a7, 37)
	a = m.M
	e = cS
	goto H
J:
	c7 = Fn2538(m, bh, 72)
	a = m.M
	u = c7
	goto K
L:
	db = Fn2538(m, bm, bk)
	a = m.M
	L = db
	goto M
N:
	bp = bn
	goto O
a:
	return
P:
	if l&4398046511104 == 0 {
		goto Q
	}
	bq = b + 288
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	at = bX
R:
	if at != 6 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(di) < 3 {
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(dj) < 3 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = *(*int64)(unsafe.Add(a, uint32(t+dk)+16))
	if uint64(w) < 18444492273895866368 {
		goto e
	}
	if w&4398046511104 == 0 {
		goto S
	}
	br = b + 288
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	au = bY
T:
	if au != 6 {
		goto e
	}
	bu = bt
	goto y
Q:
	at = int64(uint64(l)>>43) & 255
	goto R
S:
	au = int64(uint64(w)>>43) & 255
	goto T
}
func Fn1312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, ao, b, q, i, k, ap, aq, F, ar, l, as, at, G, n, au int32
	var av, c, H, v, aw, ax, ay, I, az, o, w, aA, d, J, aB, K int32
	var x, aC, aD, aE, aF, aG, aH, aI, L, N, O, y, r, aJ, aK, aL int32
	var s, z, P, Q, R, aM, aN, aO, aP, A, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY int32
	var j, aZ, a0, S, e, T, a1, a2, f, a3, p, B, a4, a5, U, g int64
	var V, W, a6, a7, a8, a9, ba, X, h, Y, Z, aa, ab, ac, bb, bc int64
	var C, ad, ae, af, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ag, ah, ai, bA, bB int64
	var D, aj, bC, t, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS int64
	var bT, bU, u, E, bV, bW, bX, bY, bZ, ak, al, am float64
	an = 0
	j = 0
	ao = m.G0
	b = ao - 608
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = q + base.I32_trunc_sat_f64_u(bT)
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == an {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ap != 0 {
		goto n
	}
m:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	l = k
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	if uint32(l) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(as) < 2 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+at)+8))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto o
	}
	E = base.F64_reinterpret_i64(f)
	B = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	n = b + 592
	au = 0
	av = m.G0
	c = av - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*float64)(unsafe.Add(a, uint32(b+432)))
	v = H + base.I32_trunc_sat_f64_u(bV)
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw == au {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ax != 0 {
		goto q
	}
p:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
d:
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a6
	I = base.I32_wrap_i64(W)
	if I == 33 {
		goto r
	}
	if I != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 4607182418800017408
i:
	m.G0 = c + 48
	bW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bW, float64(0)) != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto u
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	o = b + 592
	w = b + 416
	aA = m.G0
	d = aA - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if J == 6 {
		goto v
	}
	if J != 33 {
		goto w
	}
	aB = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, uint32(w)))
	x = K + base.I32_trunc_sat_f64_u(bX)
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == aB {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aD != 0 {
		goto y
	}
x:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
e:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	Fn1254(m, o, d)
	a = m.M
j:
	m.G0 = d + 48
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(bZ, float64(0)) != 0 {
		goto z
	}
	ab = 4664867196839657472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn1304(m, b+592, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = *(*int64)(unsafe.Add(a, uint32(b)+600))
	ad = C & 4294967295
	if ad != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto k
	}
	L = 7
	N = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[7]))))
	y = N * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(aJ) <= uint32(r) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = r + O
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(r)>>4)))) = uint8(L)
	s = r
B:
	z = q + s
	*(*int64)(unsafe.Add(a, uint32(z))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	P = s + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto C
	}
	R = Q
D:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	ae = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(s)
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	Fn1172(m, b+512, b+288, b+272, 132808088)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn1181(m, b+592, b+256, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn2481(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	m.G0 = b + 608
	return
n:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+aq)))
	if e == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
		l = k
		goto c
	}
	if e&4398046511104 != 0 {
		F = b + 592
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ar = *(*int32)(unsafe.Add(a, uint32(i)))
		l = ar
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto c
E:
	Fn2536(m, 42, 7424)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2536(m, 42, 7496)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2536(m, 42, 7424)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2536(m, 42, 7336)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2536(m, 42, 7296)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2536(m, 42, 7248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f&4398046511104 == 0 {
		goto G
	}
	G = b + 592
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	u = bU
	p = a3
H:
	if p == 0 {
		goto b
	}
	if p != 7 {
		E = u
		B = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto b
	}
	E = u
	B = p
	goto h
G:
	u = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto H
q:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(H+ay)))
	if g == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2517(m, c+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	Fn1313(m, n, c)
	a = m.M
	goto i
u:
	ah = 4665016730421035008
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	bA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn1304(m, b+592, b+160, b+144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aj = D & 4294967295
	if aj != 0 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto l
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	Fn2481(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*float64)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(bY))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[81]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(aH)>>4) & 1)
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto j
y:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(K+aE)))
	if h == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn2517(m, d+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
a:
	return
k:
	if ad != 6 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ak
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	Fn2474(m, b+528, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	A = base.I32_wrap_i64(ag)
	if A&-129 == 67 {
		goto g
	}
	if A < 6 {
		goto g
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(al) == 0) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	goto f
A:
	aL = Fn2538(m, O, L)
	a = m.M
	s = aL
	goto B
C:
	R = P
	goto D
l:
	if aj != 6 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = am
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	bK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	Fn2474(m, b+528, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto f
}
func Fn1358(m *base.Module) int32 {
	b := m.M
	var Z, a, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap int32
	var d, e, f, g, h, i, j, aq, ar, k, l, n, o, as, at, p int64
	var q, r, s, au, av, t, u, v, w, aw, ax, x, y, c, ay, az int64
	var z, A, B, C, aA, aB, D, E, F, G, aC, aD, H, I, J, K int64
	var aE, aF, L, N, O, P, aG, aH, Q, R, S, T, aI, aJ, U, V int64
	var W, X, aK, aL, Y, aM, aN, aO, aP, aQ int64
	Z = m.G0
	a = Z - 1024
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d
	aa = *(*int32)(unsafe.Add(b, _consts[83]))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = 1
	e = 4678150396814819328
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	Fn1162(m, a+1008, a+576)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g
	h = 4675963468187172864
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h
	i = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ar
	Fn1549(m, a+944, a+560, a+544, a+528, 0)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 4676303217280155648
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = l
	n = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	as = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = at
	Fn1549(m, a+944, a+512, a+496, a+480, 0)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = 4676306515815038976
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	r = -4503599627370496
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	au = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = av
	Fn1549(m, a+944, a+464, a+448, a+432, 0)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 4676309814349922304
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = u
	v = 9218868437227405311
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = v
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ax
	Fn1549(m, a+944, a+416, a+400, a+384, 0)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 4676312013373177856
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = az
	Fn1549(m, a+944, a+368, a+352, a+336, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 4676314212396433408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = A
	B = 4845873199050653695
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = B
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aB
	Fn1549(m, a+944, a+320, a+304, a+288, 0)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4676317510931316736
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = E
	F = -4377498837804122113
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aD
	Fn1549(m, a+944, a+272, a+256, a+240, 0)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 4676320809466200064
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = I
	J = 4372995238176751616
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aF
	Fn1549(m, a+944, a+224, a+208, a+192, 0)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = 4675986557931356160
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = N
	O = 4678292233814802432
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aH
	Fn1549(m, a+944, a+176, a+160, a+144, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = 4676323008489455616
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = R
	S = 4678290034791546880
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aJ
	Fn1549(m, a+944, a+128, a+112, a+96, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = 4676325207512711168
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = V
	W = 4678291134303174656
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	Fn1549(m, a+944, a+80, a+64, a+48, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4644477853214179328
	an = Fn1359(m)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(an)
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Y
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	Fn1549(m, a+944, a+32, a+16, a, 0)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = a + 1024
	return 57608
a:
	return 0
}
func Fn1452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, a8, a9, ba, T, U, V, bb, bc, bd, W, X, Y, Z, be, aa int64
	var ab, ac, bf, ad, p, bg, ae, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var af, bq, ag, br, bs, bt, ah, ai int64
	var bu, b, c, z, bv, aj, A, ak, q, al, bw, am, an, B, C, bx int32
	var ao, D, e, ap, aq, ar, g, h, as, r, at, by, au, i, E, bz int32
	var av, bA, aw, ax, bB, ay, s, bC, F, G, t, az, aA, bD, u, H int32
	var v, bE, aB, j, aC, aD, bF, aE, aF, bG, aG, I, bH, bI, aH, J int32
	var aI, aJ, k, aK, bJ, bK, K, L, N, bL, aL, bM, l, bN, aM, aN int32
	var aO, aP, aQ, aR, aS, w, bO, O, P, bP, aT, aU, bQ, aV, aW, bR int32
	var aX, aY, bS, d, aZ, bT, bU, bV, a0, bW, x, Q, bX, bY, R, bZ int32
	var b0, S, b1, b2, a1, a2, a3, a4, a5, b3, a6 int32
	var b4, a7, b5, n, f, y, b6 float64
	o = 0
	bu = m.G0
	b = bu - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn1162(m, b+336, b+240)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	aj = 2752
	A = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	ak = A + aj
	if A < 4 {
		B = aj
		C = 374761393
		goto j
	}
	q = 2756
	al = 374761393
k:
	bw = *(*int32)(unsafe.Add(a, uint32(c+q)))
	am = base.I32_rotl(bw*-1028477379+al, int32(17)) * 668265263
	an = q + 4
	if an <= ak {
		q = an
		al = am
		goto k
	}
	B = q + 0
	C = am
j:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if B == ak {
		D = C
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+B)+4))
	ao = -1
	D = base.I32_rotl(bx&int32(int64(ao<<(uint(A<<3)%32))^int64(ao))*-1028477379+C, int32(17)) * 668265263
l:
	e = 0
	ap = base.I32_trunc_sat_f64_u(a7)
	if ap == e {
		d = e
		goto a
	}
	aq = (int32(uint32(D)>>15) ^ D) * -2048144777
	ar = (int32(uint32(aq)>>13) ^ aq) * -1028477379
	g = int32(uint32(ar)>>16) ^ ar
	h = c + ap
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	switch as {
	case 0:
		goto m
	case 1:
		d = e
		goto a
	default:
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[84]))
	aQ = as * 24
	aR = aP + aQ
	aS = c + aR
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if 11 < uint32(w) {
		goto n
	}
	if w == 0 {
		d = aO
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	O = c + bO + 8
	P = 0
o:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if bP == g {
		goto p
	}
	aT = P + 1
	if w != aT {
		O = O + 12
		P = aT
		goto o
	}
	d = 0
a:
	if z == 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if z < 1 {
		goto q
	}
	aZ = z
	y = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = y
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn1441(m, b+320, b+112, b+96)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = y
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1119(m, b+304, b+80, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn1345(m, b+384, b+48, b+32, b+16, 4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		y = base.F64_add(y, float64(1))
		goto r
	}
q:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	ag = af & 4294967295
	if ag == 7 {
		ah = ag
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn1162(m, b+384, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	ah = bt
s:
	if base.I32_wrap_i64(ah) != 7 {
		goto b
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = c + base.I32_trunc_sat_f64_u(b6)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if Q != 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bX
u:
	if R < 1 {
		goto b
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[84]))
	S = bZ
v:
	if Q != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = 20
	a2 = c + b1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+a1*S)))
	a4 = int32(uint32(a3)>>3) & 252
	a5 = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85]))) = int32(int64(a5<<(uint(a3)%32)) | int64(b3))
	a6 = S + a5
	if R != a6 {
		S = a6
		goto v
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 400
	return
c:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if at&8 != 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	au = by * 20
	if au < 1 {
		d = e
		goto a
	}
	i = r
z:
	E = c + i
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if bz != g {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if av == 2752 {
		l = i
		goto d
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(av)
	U = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bA = Fn2629(m, b+176, b+160)
	a = m.M
	if bA != 0 {
		l = i
		goto d
	}
A:
	aw = i + 20
	if aw < au+r {
		i = aw
		goto z
	}
	d = e
	goto a
d:
	if l == 0 {
		d = e
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(l-bN), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	d = base.I32_trunc_sat_f64_s(f)
	goto a
y:
	if at&32 == 0 {
		goto B
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	ax = b + 384
	bB = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	s = ay + base.I32_trunc_sat_f64_u(b5)
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = ay + bC
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	t = G & 31
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = int32(1) << (uint(G) % 32)
	if aA < 16 {
		u = bB
		goto f
	}
	if 15 < uint32(t) {
		goto C
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(t) % 32))
D:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_s(n)
f:
	H = int32(int64(F) + int64(int32(20)<<(uint(G)%32)))
	if u == 0 {
		goto E
	}
	base.MemoryFill(m, H, int32(0), u)
E:
	if az < 1 {
		goto F
	}
	v = 0
G:
	bE = *(*int32)(unsafe.Add(a, uint32(F+v*20)))
	aB = bE
H:
	j = aB & int32(int64(int32(2)<<(uint(t)%32))+int64(int32(-1)))
	if aA < 32769 {
		goto I
	}
	aC = 2
	aD = H + int32(uint32(j)>>(uint(aC)%32))*20 + j<<(uint(aC)%32)&12
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF != 0 {
		goto h
	}
	aE = v + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	I = aE
J:
	if I != az {
		v = I
		goto G
	}
F:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = W
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = W
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bI = bH & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(bI)
B:
	aH = c + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+19)))
	aI = int32(int64(aH) + int64(int32(20)<<(uint(J)%32)))
	aJ = g
K:
	k = aJ & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if int32(1)<<(uint(J)%32) < 32769 {
		goto L
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(k)>>(uint(aK)%32))*20+k<<(uint(aK)%32)&12)))
	K = bJ
M:
	if K == 0 {
		d = e
		goto a
	}
	L = r + -20 + K*20
	N = c + L
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if bL != g {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aL == 2752 {
		l = L
		goto d
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(N)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aL)
	Y = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bM = Fn2629(m, b+208, b+192)
	a = m.M
	if bM != 0 {
		l = L
		goto d
	}
N:
	aJ = k + 1
	goto K
g:
	bD = Fn2525(m, n)
	a = m.M
	u = bD
	goto f
C:
	n = base.F64_convert_i32_s(int32(10) << (uint(t) % 32))
	goto D
O:
	aG = v + 1
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(aG)
	I = aG
	goto J
h:
	aB = j + 1
	goto H
I:
	aF = H + j>>3*20 + j<<1&14
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bG == 0 {
		goto O
	}
	goto h
L:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aI+k>>3*20+k<<1&14))))
	K = bK
	goto M
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto P
	}
	aM = 2147483647
Q:
	if base.F64_ne(f, f) != 0 {
		goto R
	}
	aN = aM
S:
	d = aN
	goto a
P:
	aM = -2147483648
	goto Q
R:
	aN = 0
	goto S
i:
	bR = *(*int32)(unsafe.Add(a, uint32(c+aW+aQ)+8))
	aX = c + bR + aV*12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 2752 {
		goto b
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(aX+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aY)
	ab = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bS = Fn2629(m, b+144, b+128)
	a = m.M
	if bS != 0 {
		goto b
	}
	d = 0
	goto a
p:
	aV = P + 1
	aW = aP
	goto i
n:
	aU = Fn1618(m, aR, w, g)
	a = m.M
	if aU == 0 {
		d = aO
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[84]))
	aV = aU
	aW = bQ
	goto i
t:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	R = bY
	goto u
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+b0+Q*24)+8))
	a1 = 12
	a2 = c + b2 + 8
	goto x
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a3, b, e, c, f, s, a4, B, k, T, U, V, W, t, X, a5 int32
	var a6, Y, Z, l, C, a7, aa, a8, ab, ac, a9, ad, u, ba, D, E int32
	var v, ae, af, bb, w, F, x, bc, ag, n, ah, ai, bd, aj, ak, be int32
	var al, G, bf, bg, am, H, an, ao, o, ap, bh, bi, I, J, K, bj int32
	var aq, bk, i, bl, ar, as, at, bm, bn, bo, y, L, bp, bq, au, av int32
	var aw, ax, ay, az, z, br, N, O, bs, aA, aB, bt, A, aC, bu, aD int32
	var aE, bv, aF, d, bw, P, aG, bx, p, aH, by, aI, bz, aJ, aK, aL int32
	var bA, aM, aN, bB, aO, aP, bC, bD, bE, aQ, bF, bG, Q, bH, bI, bJ int32
	var R, bK, bL, aR, bM, bN, bO, bP, bQ int32
	var aS, g, aT, bR, bS, bT, bU, aU, aV, bV, bW, aW, bX, bY, bZ, b0 int64
	var S, b1, b2, b3, b4, q, aX, b5, aY, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch int64
	var aZ, h, ci, r, j, a0, a1, cj, a2 float64
	a3 = m.G0
	b = a3 - 288
	m.G0 = b
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(aS) != 7 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aZ)
	if e == 0 {
		goto d
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + e
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if s != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = a4 * 20
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = B + k
	if base.I32_wrap_i64(g) != 5 {
		goto m
	}
	if B < 1 {
		goto e
	}
	U = base.I32_trunc_sat_f64_u(h)
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto n
	}
	W = V
o:
	t = k
p:
	X = c + t
	a5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a5 != W {
		goto q
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+18))))
	if a6&255 == 5 {
		i = t
		goto c
	}
q:
	Y = t + 20
	if Y < T {
		t = Y
		goto p
	}
e:
	d = 0
a:
	if d == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, _consts[84]))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if P != 0 {
		goto r
	}
	aG = f + 12
s:
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = d + -1
	if P != 0 {
		goto t
	}
	aH = 20
u:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+bx+p*aH+16))))
	if by&9 != 8 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn1537(m, b+272, b)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if bz != 0 {
		goto v
	}
	aJ = c + aI + p*20
	*(*uint8)(unsafe.Add(a, uint32(aJ)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = a0
w:
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	bA = 0
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	if aM == bA {
		goto b
	}
	aN = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aM) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = int32(uint32(e) >> 5)
	aP = bB + aO&134217472 + aO&224
	b1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(aN))%64))&(b2^-1) == 0 {
		goto y
	}
x:
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
y:
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aN))))
	if aQ == 7 {
		goto b
	}
	if aQ == 246 {
		goto b
	}
	bF = 7
	bG = *(*int32)(unsafe.Add(a, _consts[86]))
	Q = int32(uint32(e) >> 13)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+Q))))
	switch bH + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
f:
	m.G0 = b + 288
	return
d:
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 58 {
		aY = q
		a2 = a1
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn2626(m, b+272, b+112)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aY = b5
	a2 = cj
B:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aY
	*(*float64)(unsafe.Add(a, uint32(l4))) = a2
	if l5 == 0 {
		goto C
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	Fn1175(m, l0, b+96, b+80, b+64, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto D
	}
	goto f
l:
	if base.I32_wrap_i64(g) != 5 {
		goto E
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if at != 0 {
		goto F
	}
	d = 0
	goto a
c:
	if i != 0 {
		goto G
	}
	d = 0
	goto a
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Z&8 != 0 {
		goto H
	}
	if B < 1 {
		goto e
	}
	l = k
I:
	C = c + l
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 != l3 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if aa == base.I32_trunc_sat_f64_u(h) {
		i = l
		goto c
	}
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(C+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	bR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	a8 = Fn2629(m, b+144, b+128)
	a = m.M
	if a8 != 0 {
		i = l
		goto c
	}
J:
	ab = l + 20
	if ab < T {
		l = ab
		goto I
	}
	goto e
n:
	W = U
	goto o
H:
	if Z&32 == 0 {
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	ac = b + 272
	a9 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(b+192)))
	u = ad + base.I32_trunc_sat_f64_u(ci)
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	D = ad + ba
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+19)))
	v = E & 31
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = int32(1) << (uint(E) % 32)
	if af < 16 {
		w = a9
		goto g
	}
	if 15 < uint32(v) {
		goto L
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(v) % 32))
M:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_s(r)
g:
	F = int32(int64(D) + int64(int32(20)<<(uint(E)%32)))
	if w == 0 {
		goto N
	}
	base.MemoryFill(m, F, int32(0), w)
N:
	if ae < 1 {
		goto O
	}
	x = 0
P:
	bc = *(*int32)(unsafe.Add(a, uint32(D+x*20)))
	ag = bc
Q:
	n = ag & int32(int64(int32(2)<<(uint(v)%32))+int64(int32(-1)))
	if af < 32769 {
		goto R
	}
	ah = 2
	ai = F + int32(uint32(n)>>(uint(ah)%32))*20 + n<<(uint(ah)%32)&12
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bd != 0 {
		goto i
	}
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	G = aj
S:
	if G != ae {
		x = G
		goto P
	}
O:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = aU
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aU
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	bg = bf & 223
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(bg)
K:
	am = c + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	an = int32(int64(am) + int64(int32(20)<<(uint(H)%32)))
	ao = l3
T:
	o = ao & int32(int64(int32(2)<<(uint(H)%32))+int64(int32(-1)))
	if int32(1)<<(uint(H)%32) < 32769 {
		goto U
	}
	ap = 2
	bh = *(*int32)(unsafe.Add(a, uint32(an+int32(uint32(o)>>(uint(ap)%32))*20+o<<(uint(ap)%32)&12)))
	I = bh
V:
	if I == 0 {
		goto e
	}
	J = k + -20 + I*20
	K = c + J
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj != l3 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aq == base.I32_trunc_sat_f64_u(h) {
		i = J
		goto c
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	bV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bk = Fn2629(m, b+176, b+160)
	a = m.M
	if bk != 0 {
		i = J
		goto c
	}
W:
	ao = o + 1
	goto T
h:
	bb = Fn2525(m, r)
	a = m.M
	w = bb
	goto g
L:
	r = base.F64_convert_i32_s(int32(10) << (uint(v) % 32))
	goto M
X:
	al = x + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	G = al
	goto S
i:
	ag = n + 1
	goto Q
R:
	ak = F + n>>3*20 + n<<1&14
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if be == 0 {
		goto X
	}
	goto i
U:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(an+o>>3*20+o<<1&14))))
	I = bi
	goto V
G:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-bl), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(j)
		goto a
	}
Y:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Z
	}
	ar = 2147483647
aa:
	if base.F64_ne(j, j) != 0 {
		goto ab
	}
	as = ar
ac:
	d = as
	goto a
Z:
	ar = -2147483648
	goto aa
ab:
	as = 0
	goto ac
ad:
	d = L + 1
	goto a
E:
	if s != 1 {
		goto ae
	}
	d = 0
	goto a
F:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[84]))
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn+s*24)+8))
	y = bo + c + 17
	L = bm
af:
	bp = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	if bp != base.I32_trunc_sat_f64_u(h) {
		goto ag
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq&255 == 5 {
		goto ad
	}
ag:
	au = L + 1
	if at != au {
		y = y + 12
		L = au
		goto af
	}
	d = 0
	goto a
ae:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	ax = s * 24
	ay = aw + ax
	az = c + ay
	z = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if 11 < uint32(z) {
		goto ah
	}
	if z == 0 {
		d = av
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(az)+8))
	N = 0
	O = c + br + 8
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if bs == l3 {
		goto aj
	}
	aA = N + 1
	if z != aA {
		N = aA
		O = O + 12
		goto ai
	}
	d = 0
	goto a
j:
	bu = *(*int32)(unsafe.Add(a, uint32(c+aC+ax)+8))
	aD = c + bu + A*12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != base.I32_trunc_sat_f64_u(h) {
		goto ak
	}
	d = A
	goto a
aj:
	A = N + 1
	aC = aw
	goto j
ah:
	aB = Fn1618(m, ay, z, l3)
	a = m.M
	if aB == 0 {
		d = av
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[84]))
	A = aB
	aC = bt
	goto j
ak:
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bv = Fn2629(m, b+224, b+208)
	a = m.M
	if bv != 0 {
		goto al
	}
	aF = 0
am:
	d = aF
	goto a
al:
	aF = A
	goto am
r:
	aG = c + bw + P*24 + 8
	goto s
t:
	aH = 12
	goto u
v:
	aK = c + aI
	aL = p << 3
	*(*float64)(unsafe.Add(a, uint32(aK+aL+p&-8+8))) = a0
	*(*uint8)(unsafe.Add(a, uint32(aK+p+aL&-64))) = uint8(S)
	goto w
k:
	bO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(e)>>4)))) = uint8(bF)
	goto b
A:
	if e&8191 != 0 {
		goto b
	}
	goto k
z:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[87]))
	R = bJ + Q*12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bK&8 == bI {
		aR = Q
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aR = bL
an:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bN = base.I32_rem_u_s(e-aR<<13, bM)
	if bN == 0 {
		goto k
	}
	goto b
C:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn1307(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		goto f
	}
D:
	return
}
func Fn1627(m *base.Module, l0 int32) int32 {
	a := m.M
	var bQ, fl, b, d, aA, bR, W, bS, aB, fm, aC, A, fn, bT, bU, aD int32
	var aE, fo, aF, bV, aG, bW, aH, bX, aI, bY, X, aJ, aK, bZ, aL, b0 int32
	var aM, b1, aN, aO, b2, b3, e, b4, fp, c, b5, b6, b7, b8, fq, aP int32
	var aQ, b9, aR, ca, cb, cc, aS, aT, cd, ce, cf, cg, fr, fs, ch, aU int32
	var ft, ci, f, fu, cj, Y, aV, o, fv, fw, fx, fy, fz, fA, fB, B int32
	var ck, aW, fC, fD, cl, cm, fE, fF, fG, cn, co, cp, cq, cr, cs, fH int32
	var fI, aX, ct, cu, C, fJ, D, fK, aY, aZ, fL, cv, cw, cx, cy, cz int32
	var Z, cA, a0, aa, E, fM, fN, cB, fO, fP, fQ, cC, cD, cE, cF, fR int32
	var fS, cG, F, p, cH, fT, fU, fV, cI, cJ, cK, cL, fW, fX, cM, a1 int32
	var ab, fY, a2, fZ, a3, ac, a4, cN, cO, cP, f0, f1, cQ, a5, f2, cR int32
	var g, f3, cS, ad, a6, q, f4, f5, f6, f7, f8, f9, ga, G, cT, a7 int32
	var gb, gc, cU, cV, gd, ge, gf, cW, cX, cY, cZ, c0, gg, gh, c1, c2 int32
	var a8, a9, c3, c4, gi, gj, c5, ba, gk, c6, h, gl, c7, ae, bb, r int32
	var gm, gn, gp, gq, gr, gs, gt, H, c8, bc, gu, gv, c9, da, gw, gx int32
	var gy, db, dc, dd, de, gz, gA, df, I, bd, af, be, dg, dh, di, gB int32
	var gC, dj, bf, gD, dk, i, gE, dl, ag, bg, s, gF, gG, gH, gI, gJ int32
	var gK, gL, J, dm, bh, gM, gN, dn, do, gO, gP, gQ, dp, dq, dr, ds int32
	var dt, gR, gS, du, dv, bi, bj, dw, dx, gT, gU, dy, bk, gV, dz, j int32
	var gW, dA, ah, bl, t, gX, gY, gZ, g0, g1, g2, g3, K, dB, bm, g4 int32
	var g5, dC, dD, g6, g7, g8, dE, dF, dG, dH, g9, ha, dI, k, dJ, dK int32
	var bn, bo, dL, dM, dN, dO, dP, dQ, dR, bp, ai, aj, hb, bq, hc, hd int32
	var dS, br, he, dT, l, hf, dU, ak, bs, u, hg, hh, hi, hj, hk, hl int32
	var hm, L, dV, bt, hn, ho, dW, dX, hp, hq, hr, dY, dZ, d0, d1, hs int32
	var ht, d2, al, d3, d4, v, d5, d6, bu, bv, d7, d8, d9, ea, eb, ec int32
	var ed, bw, am, an, hu, bx, hv, hw, ee, by, hx, ef, n, hy, eg, ao int32
	var bz, w, hz, hA, hB, hC, hD, hE, hF, N, eh, bA, hG, hH, ei, ej int32
	var hI, hJ, hK, ek, el, em, en, hL, hM, eo, ap, ep, eq, aq, ar, er int32
	var es, et, bB, hN, bC, bD, eu, x, bE, ev, hO, ew, O, ex, ey, ez int32
	var eA, eB, eC, eD, hP, eE, eF, bF, eG, eH, eI, eJ, eK, bG, hQ, as int32
	var at, eL, au, y, eM, bH, bI, eN, eO, eP, hR, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, av, eY, bJ, eZ int32
	var P, e0, hS, hT, hU, hV, hW, hX, bK, Q, e1, e2, bL, R, e3, e4 float64
	var e5, bM, S, e6, e7, bN, T, e8, e9, aw, bO, U, fa, fb, ax, z float64
	var bP, V, fc, fd, ay, az, hY, hZ float64
	var fe, ff, fg, fh, fi, fj, fk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fr, fE, fF, fH, fK, fL, fP, fR, fT, fW, f0, gd, ge, gg, gi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gx, gz, gB, gO, gP, gR, gT, g6, g7, g9, hc, hp, hq, hs, hv
	_, _, _, _, _ = hI, hJ, hL, hN, hQ
	bQ = 0
	fl = m.G0
	b = fl - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[88])) = bQ
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 < 1 {
		aF = bQ
		goto k
	}
	aA = d + 19404
	if l0 == 1 {
		bU = 0
		goto E
	}
	bR = 0
	W = bR
	bS = bR
l:
	aB = W + 1
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aA+W))))
	if fm < 0 {
		W = aB
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aB
	aC = aB
F:
	A = aC + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aA+aC))))
	if fn < 0 {
		aC = A
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = A
	bT = bS + 2
	if bT != l0&2147483646 {
		W = A
		bS = bT
		goto l
	}
	if l0&1 == 0 {
		aF = A
		goto k
	}
	bU = A
E:
	aD = bU
G:
	aE = aD + 1
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aA+aD))))
	if fo < 0 {
		aD = aE
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aE
	aF = aE
k:
	bV = 0
	aG = bV
	bW = bV
	aH = aF + d + 19404
H:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	aI = int32(int64(bX&127<<(uint(aG)%32)) | int64(bW))
	if bX < 0 {
		aG = aG + 7
		bW = aI
		aH = aH + 1
		goto H
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = aI
	X = d + 19516
	aJ = aI
	aK = bY
	bZ = bY
I:
	aL = aJ + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(X+aJ))))
	aM = int32(int64(b0&127<<(uint(aK)%32)) | int64(bZ))
	if b0 < 0 {
		aJ = aL
		aK = aK + 7
		bZ = aM
		goto I
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = aL
	aN = aL
	aO = b1
	b2 = b1
J:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X+aN))))
	e = int32(int64(b3&127<<(uint(aO)%32)) | int64(b2))
	b4 = aN + 1
	if b3 < 0 {
		aN = b4
		aO = aO + 7
		b2 = e
		goto J
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = b4
	c = *(*int32)(unsafe.Add(a, _consts[76]))
	if e < 1 {
		C = c
		goto K
	}
	b5 = 0
	b6 = b5
	b7 = b5
L:
	b8 = 0
	fq = *(*int32)(unsafe.Add(a, _consts[88]))
	aP = fq
	aQ = b8
	b9 = b8
M:
	aR = aP + 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(X+aP))))
	cb = int32(int64(ca&127<<(uint(aQ)%32)) | int64(b9))
	if ca < 0 {
		aP = aR
		aQ = aQ + 7
		b9 = cb
		goto M
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = aR
	aS = aR
	aT = cc
	cd = cc
N:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(X+aS))))
	cf = int32(int64(ce&127<<(uint(aT)%32)) | int64(cd))
	cg = aS + 1
	if ce < 0 {
		aS = cg
		aT = aT + 7
		cd = cf
		goto N
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[76]))
	ch = (fs + 1) << 3
	aU = *(*int32)(unsafe.Add(a, _consts[89]))
	if ch <= aU {
		goto O
	}
	if aU != 0 {
		goto P
	}
	P = float64(4096)
Q:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ci = base.I32_trunc_sat_f64_s(P)
R:
	f = ci
S:
	if f < ch {
		f = f << 1
		goto S
	}
	if uint32(f) < 8193 {
		goto T
	}
	fu = Fn2538(m, f, 0)
	a = m.M
	B = fu
a:
	ck = 2147483647
	if uint32(B) < uint32(ck) {
		goto U
	}
	aW = ck
V:
	e0 = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto n
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[76]))
	cl = fD << 3
	if cl == fC {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cm+aW, cm+base.I32_trunc_sat_f64_u(e0), cl)
n:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, _consts[89])) = f
O:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[76]))
	hS = *(*float64)(unsafe.Add(a, _consts[78]))
	cn = fG<<3 + base.I32_trunc_sat_f64_u(hS)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto W
	}
	cp = co
X:
	cq = d + cp
	cr = cb + b7
	cs = cf + cr
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[76]))
	aX = 1
	ct = fI + aX
	*(*int32)(unsafe.Add(a, _consts[76])) = ct
	cu = b6 + aX
	if cu != e {
		b6 = cu
		b7 = cs + aX
		goto L
	}
	C = ct
K:
	if aM == 0 {
		eZ = e
		goto Y
	}
	fJ = m.G0
	D = fJ - 16
	m.G0 = D
	hT = *(*float64)(unsafe.Add(a, _consts[75]))
	if base.F64_ne(hT, float64(0)) != 0 {
		goto Z
	}
	Fn1059(m, D)
	a = m.M
Z:
	fK = 0
	aY = *(*int32)(unsafe.Add(a, _consts[76]))
	aZ = *(*int32)(unsafe.Add(a, _consts[77]))
	if aZ < 1 {
		a1 = aY
		goto o
	}
	fL = 0
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	hU = *(*float64)(unsafe.Add(a, _consts[75]))
	cw = base.I32_trunc_sat_f64_u(hU)
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto aa
	}
	cy = cx
ab:
	cz = cv + cy
	Z = aY
	cA = aZ
	a0 = cz + aZ<<2
	aa = cz
	E = -1
ac:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if int32(uint32(aM)>>(uint(fM)%32))&1 == 0 {
		goto ad
	}
	if E == -1 {
		goto ae
	}
	F = Z
	p = E
b:
	cH = cA + -1
	if cH != 0 {
		Z = F
		cA = cH
		a0 = a0 + 1
		aa = aa + 4
		E = p
		goto ac
	}
	if p == -1 {
		a1 = F
		goto o
	}
	Fn1053(m, D, 1)
	a = m.M
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	fV = *(*int32)(unsafe.Add(a, _consts[76]))
	hW = *(*float64)(unsafe.Add(a, _consts[78]))
	cI = fV<<3 + base.I32_trunc_sat_f64_u(hW)
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto af
	}
	cK = cJ
ag:
	cL = fU + cK
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cL))) = p
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[76]))
	cM = fX + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = cM
	a1 = cM
o:
	m.G0 = D + 16
	ab = a1 - aY
	fY = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[76]))
	if e < 1 {
		c4 = fY
		goto ah
	}
	fZ = 0
	hX = *(*float64)(unsafe.Add(a, _consts[78]))
	a3 = fZ
	ac = d + c<<3
	a4 = c + 1
	cN = a2
	bK = hX
ai:
	cO = base.I32_trunc_sat_f64_u(bK)
	cP = *(*int32)(unsafe.Add(a, uint32(ac+cO)))
	if cP <= a3 {
		c2 = cO
		a8 = cN
		bL = bK
		goto aj
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[76]))
	cQ = (f1 + 1) << 3
	a5 = *(*int32)(unsafe.Add(a, _consts[89]))
	if cQ <= a5 {
		goto ak
	}
	if a5 != 0 {
		goto al
	}
	Q = float64(4096)
am:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto p
	}
	cR = base.I32_trunc_sat_f64_s(Q)
an:
	g = cR
ao:
	if g < cQ {
		g = g << 1
		goto ao
	}
	if uint32(g) < 8193 {
		goto ap
	}
	f3 = Fn2538(m, g, 0)
	a = m.M
	G = f3
c:
	cT = 2147483647
	if uint32(G) < uint32(cT) {
		goto aq
	}
	a7 = cT
ar:
	e1 = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(e1, float64(0)) != 0 {
		goto q
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[76]))
	cU = gc << 3
	if cU == gb {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cV+a7, cV+base.I32_trunc_sat_f64_u(e1), cU)
q:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, _consts[89])) = g
ak:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[76]))
	e2 = *(*float64)(unsafe.Add(a, _consts[78]))
	cW = base.I32_trunc_sat_f64_u(e2)
	cX = gf<<3 + cW
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto as
	}
	cZ = cY
at:
	c0 = d + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = a3
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[76]))
	c1 = gh + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = c1
	c2 = cW
	a8 = c1
	bL = e2
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+c2+4)))
	c3 = a9 + 1
	if 1114110 < a9 {
		goto au
	}
	if a4 < c+e {
		a3 = c3
		ac = ac + 8
		a4 = a4 + 1
		cN = a8
		bK = bL
		goto ai
	}
au:
	if 1114110 < a9 {
		I = a8
		e5 = bL
		goto av
	}
	c4 = c3
ah:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[76]))
	c5 = (gj + 1) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[89]))
	if c5 <= ba {
		goto aw
	}
	if ba != 0 {
		goto ax
	}
	R = float64(4096)
ay:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto r
	}
	c6 = base.I32_trunc_sat_f64_s(R)
az:
	h = c6
aA:
	if h < c5 {
		h = h << 1
		goto aA
	}
	if uint32(h) < 8193 {
		goto aB
	}
	gl = Fn2538(m, h, 0)
	a = m.M
	H = gl
d:
	c8 = 2147483647
	if uint32(H) < uint32(c8) {
		goto aC
	}
	bc = c8
aD:
	e3 = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(e3, float64(0)) != 0 {
		goto s
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[76]))
	c9 = gv << 3
	if c9 == gu {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, da+bc, da+base.I32_trunc_sat_f64_u(e3), c9)
s:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	gw = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, _consts[89])) = h
aw:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[76]))
	e4 = *(*float64)(unsafe.Add(a, _consts[78]))
	db = gy<<3 + base.I32_trunc_sat_f64_u(e4)
	dc = 2147483647
	if uint32(db) < uint32(dc) {
		goto aE
	}
	dd = dc
aF:
	de = d + dd
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(de))) = c4
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[76]))
	df = gA + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = df
	I = df
	e5 = e4
av:
	if ab < 1 {
		dx = 0
		goto aG
	}
	bd = 0
	af = d + C<<3
	be = C + 1
	bM = e5
	dg = I
aH:
	dh = base.I32_trunc_sat_f64_u(bM)
	di = *(*int32)(unsafe.Add(a, uint32(af+dh)))
	if di <= bd {
		dv = dh
		bN = bM
		bi = dg
		goto aI
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[76]))
	dj = (gC + 1) << 3
	bf = *(*int32)(unsafe.Add(a, _consts[89]))
	if dj <= bf {
		goto aJ
	}
	if bf != 0 {
		goto aK
	}
	S = float64(4096)
aL:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	dk = base.I32_trunc_sat_f64_s(S)
aM:
	i = dk
aN:
	if i < dj {
		i = i << 1
		goto aN
	}
	if uint32(i) < 8193 {
		goto aO
	}
	gE = Fn2538(m, i, 0)
	a = m.M
	J = gE
e:
	dm = 2147483647
	if uint32(J) < uint32(dm) {
		goto aP
	}
	bh = dm
aQ:
	e6 = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(e6, float64(0)) != 0 {
		goto u
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[76]))
	dn = gN << 3
	if dn == gM {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, do+bh, do+base.I32_trunc_sat_f64_u(e6), dn)
u:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	gO = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, _consts[89])) = i
aJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[76]))
	e7 = *(*float64)(unsafe.Add(a, _consts[78]))
	dp = base.I32_trunc_sat_f64_u(e7)
	dq = gQ<<3 + dp
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aR
	}
	ds = dr
aS:
	dt = d + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = di + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = bd
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[76]))
	du = gS + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = du
	dv = dp
	bN = e7
	bi = du
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(af+dv+4)))
	dw = bj + 1
	if 1114110 < bj {
		goto aT
	}
	if be < ab+C {
		bd = dw
		af = af + 8
		be = be + 1
		bM = bN
		dg = bi
		goto aH
	}
aT:
	if 1114110 < bj {
		aw = bN
		k = bi
		goto aU
	}
	dx = dw
aG:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[76]))
	dy = (gU + 1) << 3
	bk = *(*int32)(unsafe.Add(a, _consts[89]))
	if dy <= bk {
		goto aV
	}
	if bk != 0 {
		goto aW
	}
	T = float64(4096)
aX:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto v
	}
	dz = base.I32_trunc_sat_f64_s(T)
aY:
	j = dz
aZ:
	if j < dy {
		j = j << 1
		goto aZ
	}
	if uint32(j) < 8193 {
		goto a0
	}
	gW = Fn2538(m, j, 0)
	a = m.M
	K = gW
f:
	dB = 2147483647
	if uint32(K) < uint32(dB) {
		goto a1
	}
	bm = dB
a2:
	e8 = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto w
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[76]))
	dC = g5 << 3
	if dC == g4 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dD+bm, dD+base.I32_trunc_sat_f64_u(e8), dC)
w:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	g6 = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(bm)
	*(*int32)(unsafe.Add(a, _consts[89])) = j
aV:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[76]))
	e9 = *(*float64)(unsafe.Add(a, _consts[78]))
	dE = g8<<3 + base.I32_trunc_sat_f64_u(e9)
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto a3
	}
	dG = dF
a4:
	dH = d + dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(dH))) = dx
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[76]))
	dI = ha + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = dI
	aw = e9
	k = dI
aU:
	if 1 <= ab {
		goto a5
	}
	z = aw
	v = k
g:
	if e < 1 {
		az = z
		aq = v
		goto h
	}
	d5 = k - I
	if d5 < 1 {
		az = z
		aq = v
		goto h
	}
	d6 = 0
	bu = d6
	bv = d6
	bP = z
	d7 = v
a6:
	d8 = d + base.I32_trunc_sat_f64_u(bP)
	d9 = 3
	ea = d8 + (bu+c)<<(uint(d9)%32)
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = d8 + (bv+I)<<(uint(d9)%32)
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed < eb {
		goto a7
	}
	bw = ed
a8:
	am = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	hu = base.B2i32(am < an)
	if am < an {
		goto a9
	}
	bx = an
ba:
	if bx < bw {
		ay = bP
		ap = d7
		goto bb
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[76]))
	ee = (hw + 1) << 3
	by = *(*int32)(unsafe.Add(a, _consts[89]))
	if ee <= by {
		goto bc
	}
	if by != 0 {
		goto bd
	}
	V = float64(4096)
be:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto x
	}
	ef = base.I32_trunc_sat_f64_s(V)
bf:
	n = ef
bg:
	if n < ee {
		n = n << 1
		goto bg
	}
	if uint32(n) < 8193 {
		goto bh
	}
	hy = Fn2538(m, n, 0)
	a = m.M
	N = hy
i:
	eh = 2147483647
	if uint32(N) < uint32(eh) {
		goto bi
	}
	bA = eh
bj:
	fc = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto y
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[76]))
	ei = hH << 3
	if ei == hG {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ej+bA, ej+base.I32_trunc_sat_f64_u(fc), ei)
y:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	hI = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(bA)
	*(*int32)(unsafe.Add(a, _consts[89])) = n
bc:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[76]))
	fd = *(*float64)(unsafe.Add(a, _consts[78]))
	ek = hK<<3 + base.I32_trunc_sat_f64_u(fd)
	el = 2147483647
	if uint32(ek) < uint32(el) {
		goto bk
	}
	em = el
bl:
	en = d + em
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(en))) = bw
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[76]))
	eo = hM + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = eo
	ay = fd
	ap = eo
bb:
	ep = bu + hu
	if e <= ep {
		az = ay
		aq = ap
		goto h
	}
	eq = bv + base.B2i32(an <= am)
	if eq < d5 {
		bu = ep
		bv = eq
		bP = ay
		d7 = ap
		goto a6
	}
	az = ay
	aq = ap
h:
	ar = aq - k
	er = ar << 3
	if er == 0 {
		goto bm
	}
	es = d + base.I32_trunc_sat_f64_u(az)
	et = 3
	base.MemoryCopy(m, es+c<<(uint(et)%32), es+k<<(uint(et)%32), er)
bm:
	bB = ar + c
	*(*int32)(unsafe.Add(a, _consts[76])) = bB
	if ar < 2 {
		goto bn
	}
	hN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	hY = *(*float64)(unsafe.Add(a, _consts[78]))
	bD = base.I32_trunc_sat_f64_u(hY)
	eu = bC + bD
	x = c + 1
bo:
	bE = x << 3
	ev = eu + bE
	hO = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if x <= c {
		bF = bE
		goto z
	}
	O = bE
	ex = x + -1
bp:
	ey = eu + O
	ez = *(*int32)(unsafe.Add(a, uint32(ey+-8)))
	if ez <= ew {
		bF = O
		goto z
	}
	eA = bD + O
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto bq
	}
	eC = eB
br:
	eD = bC + eC
	hP = *(*int32)(unsafe.Add(a, uint32(ey+-4)))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(eD))) = ez
	eE = O + -8
	eF = ex + -1
	if c <= eF {
		O = eE
		ex = eF
		goto bp
	}
	bF = eE
z:
	eG = bF + bD
	eH = 2147483647
	if uint32(eG) < uint32(eH) {
		goto bs
	}
	eI = eH
bt:
	eJ = bC + eI
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = hO
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ew
	eK = x + 1
	if eK < x {
		goto bu
	}
	bG = eK
bv:
	if bG < bB {
		x = bG
		goto bo
	}
bn:
	if ar < 1 {
		bJ = c
		goto bw
	}
	hQ = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	hZ = *(*float64)(unsafe.Add(a, _consts[78]))
	at = base.I32_trunc_sat_f64_u(hZ)
	eL = as + at
	au = as + (at + c<<3)
	y = c
	eM = c
bx:
	bH = y << 3
	bI = *(*int32)(unsafe.Add(a, uint32(au+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if y <= c {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eL+bH+-4)))
	if eO+1 < eN {
		goto A
	}
	if bI <= eO {
		av = y
		goto B
	}
	eP = bH + -8
	hR = *(*int32)(unsafe.Add(a, uint32(eL+eP)))
	eQ = eP + at
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto by
	}
	eS = eR
bz:
	eT = as + eS
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eT))) = hR
	av = y
B:
	eY = eM + 1
	if eY < bB {
		au = au + 8
		y = av
		eM = eY
		goto bx
	}
	bJ = av
bw:
	*(*int32)(unsafe.Add(a, _consts[76])) = bJ
	eZ = bJ - c
Y:
	m.G0 = b + 16
	return eZ
m:
	ft = Fn2525(m, P)
	a = m.M
	ci = ft
	goto R
P:
	P = base.F64_convert_i32_s(aU)
	goto Q
T:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[54]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[7]))))
	aV = cj * 12
	o = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9])))
	if uint32(fv) <= uint32(o) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8]))) = o + Y
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[10]))
	fy = 254
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(o)>>4)))) = uint8(fy)
	if Y == fw {
		B = o
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fA+o, fz, Y)
	B = o
	goto a
bA:
	fB = Fn2538(m, Y, 0)
	a = m.M
	B = fB
	goto a
U:
	aW = B
	goto V
W:
	cp = cn
	goto X
aa:
	cy = cw
	goto ab
ad:
	cB = -1
	if E == cB {
		F = Z
		p = cB
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn1053(m, D, 1)
	a = m.M
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[76]))
	hV = *(*float64)(unsafe.Add(a, _consts[78]))
	cC = fQ<<3 + base.I32_trunc_sat_f64_u(hV)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bB
	}
	cE = cD
bC:
	cF = cv + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = E
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[76]))
	cG = fS + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = cG
	F = cG
	p = -1
	goto b
ae:
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = Z
	p = fN
	goto b
bB:
	cE = cC
	goto bC
af:
	cK = cI
	goto ag
p:
	f2 = Fn2525(m, Q)
	a = m.M
	cR = f2
	goto an
al:
	Q = base.F64_convert_i32_s(a5)
	goto am
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[54]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[7]))))
	a6 = cS * 12
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[9])))
	if uint32(f4) <= uint32(q) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8]))) = q + ad
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[10]))
	f7 = 254
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(q)>>4)))) = uint8(f7)
	if ad == f5 {
		G = q
		goto c
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, f9+q, f8, ad)
	G = q
	goto c
bD:
	ga = Fn2538(m, ad, 0)
	a = m.M
	G = ga
	goto c
aq:
	a7 = G
	goto ar
as:
	cZ = cX
	goto at
r:
	gk = Fn2525(m, R)
	a = m.M
	c6 = gk
	goto az
ax:
	R = base.F64_convert_i32_s(ba)
	goto ay
aB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[54]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[7]))))
	bb = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	gm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	if uint32(gm) <= uint32(r) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8]))) = r + ae
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[10]))
	gq = 254
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(r)>>4)))) = uint8(gq)
	if ae == gn {
		H = r
		goto d
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gs+r, gr, ae)
	H = r
	goto d
bE:
	gt = Fn2538(m, ae, 0)
	a = m.M
	H = gt
	goto d
aC:
	bc = H
	goto aD
aE:
	dd = db
	goto aF
t:
	gD = Fn2525(m, S)
	a = m.M
	dk = gD
	goto aM
aK:
	S = base.F64_convert_i32_s(bf)
	goto aL
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[54]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[7]))))
	bg = dl * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	gF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[9])))
	if uint32(gF) <= uint32(s) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8]))) = s + ag
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[10]))
	gI = 254
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(s)>>4)))) = uint8(gI)
	if ag == gG {
		J = s
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gK+s, gJ, ag)
	J = s
	goto e
bF:
	gL = Fn2538(m, ag, 0)
	a = m.M
	J = gL
	goto e
aP:
	bh = J
	goto aQ
aR:
	ds = dq
	goto aS
v:
	gV = Fn2525(m, T)
	a = m.M
	dz = gV
	goto aY
aW:
	T = base.F64_convert_i32_s(bk)
	goto aX
a0:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[54]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[7]))))
	bl = dA * 12
	t = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[9])))
	if uint32(gX) <= uint32(t) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8]))) = t + ah
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[10]))
	g0 = 254
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(t)>>4)))) = uint8(g0)
	if ah == gY {
		K = t
		goto f
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g2+t, g1, ah)
	K = t
	goto f
bG:
	g3 = Fn2538(m, ah, 0)
	a = m.M
	K = g3
	goto f
a1:
	bm = K
	goto a2
a3:
	dG = dE
	goto a4
a5:
	dJ = I - a2
	if !(1 <= dJ) {
		z = aw
		v = k
		goto g
	}
	dK = 0
	bn = dK
	bo = dK
	bO = aw
	dL = k
bH:
	dM = d + base.I32_trunc_sat_f64_u(bO)
	dN = 3
	dO = dM + (bn+C)<<(uint(dN)%32)
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = dM + (bo+a2)<<(uint(dN)%32)
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR < dP {
		goto bI
	}
	bp = dR
bJ:
	ai = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	hb = base.B2i32(ai < aj)
	if ai < aj {
		goto bK
	}
	bq = aj
bL:
	if bq < bp {
		ax = bO
		al = dL
		goto bM
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[76]))
	dS = (hd + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[89]))
	if dS <= br {
		goto bN
	}
	if br != 0 {
		goto bO
	}
	U = float64(4096)
bP:
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto C
	}
	dT = base.I32_trunc_sat_f64_s(U)
bQ:
	l = dT
bR:
	if l < dS {
		l = l << 1
		goto bR
	}
	if uint32(l) < 8193 {
		goto bS
	}
	hf = Fn2538(m, l, 0)
	a = m.M
	L = hf
j:
	dV = 2147483647
	if uint32(L) < uint32(dV) {
		goto bT
	}
	bt = dV
bU:
	fa = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto D
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[76]))
	dW = ho << 3
	if dW == hn {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dX+bt, dX+base.I32_trunc_sat_f64_u(fa), dW)
D:
	*(*int64)(unsafe.Add(a, _consts[90])) = 195
	hp = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, _consts[89])) = l
bN:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[76]))
	fb = *(*float64)(unsafe.Add(a, _consts[78]))
	dY = hr<<3 + base.I32_trunc_sat_f64_u(fb)
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto bV
	}
	d0 = dZ
bW:
	d1 = d + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d1))) = bp
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[76]))
	d2 = ht + 1
	*(*int32)(unsafe.Add(a, _consts[76])) = d2
	ax = fb
	al = d2
bM:
	d3 = bn + hb
	if ab <= d3 {
		z = ax
		v = al
		goto g
	}
	d4 = bo + base.B2i32(aj <= ai)
	if d4 < dJ {
		bn = d3
		bo = d4
		bO = ax
		dL = al
		goto bH
	}
	z = ax
	v = al
	goto g
bI:
	bp = dP
	goto bJ
bK:
	bq = ai
	goto bL
C:
	he = Fn2525(m, U)
	a = m.M
	dT = he
	goto bQ
bO:
	U = base.F64_convert_i32_s(br)
	goto bP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[54]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[7]))))
	bs = dU * 12
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[8])))
	hg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[9])))
	if uint32(hg) <= uint32(u) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[8]))) = u + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[10]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(u)>>4)))) = uint8(hj)
	if ak == hh {
		L = u
		goto j
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hl+u, hk, ak)
	L = u
	goto j
bX:
	hm = Fn2538(m, ak, 0)
	a = m.M
	L = hm
	goto j
bT:
	bt = L
	goto bU
bV:
	d0 = dY
	goto bW
a7:
	bw = eb
	goto a8
a9:
	bx = am
	goto ba
x:
	hx = Fn2525(m, V)
	a = m.M
	ef = hx
	goto bf
bd:
	V = base.F64_convert_i32_s(by)
	goto be
bh:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[54]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[7]))))
	bz = eg * 12
	w = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[8])))
	hz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[9])))
	if uint32(hz) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[8]))) = w + ao
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[10]))
	hC = 254
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(w)>>4)))) = uint8(hC)
	if ao == hA {
		N = w
		goto i
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hE+w, hD, ao)
	N = w
	goto i
bY:
	hF = Fn2538(m, ao, 0)
	a = m.M
	N = hF
	goto i
bi:
	bA = N
	goto bj
bk:
	em = ek
	goto bl
bq:
	eC = eA
	goto br
bs:
	eI = eG
	goto bt
bu:
	bG = 2147483647
	goto bv
A:
	eU = bH + at
	eV = 2147483647
	if uint32(eU) < uint32(eV) {
		goto bZ
	}
	eW = eV
b0:
	eX = as + eW
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(eX))) = eN
	av = y + 1
	goto B
by:
	eS = eQ
	goto bz
bZ:
	eW = eU
	goto b0
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, P, Q, R, S, d, c, T, q, r, e, U, V, W, g int32
	var s, h, t, u, v, i, w, X, j, Y, x, y, Z, aa, z, ab int32
	var A, B, ac, ad, ae, C, D, af, k, ag, ah, ai, l, aj, ak, E int32
	var al, am, an, ao, F, ap, G, H, aq, ar int32
	var b float64
	var n, I, J, K, L, f, N, as, O, at, au, av, aw, ax int64
	_, _ = R, T
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + l0
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(l1) < uint32(Q) {
		d = o
		goto h
	}
	R = Fn2612(m, l0, l1+1)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	d = S
h:
	if uint32(l1) < uint32(P) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+l0))) = l1 + 1
i:
	c = *(*int32)(unsafe.Add(a, uint32(d+l0)+4))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	J = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(J) {
		goto k
	}
	K = J
l:
	i = d
	f = K
e:
	w = l1 << 3
	if f == 0 {
		goto m
	}
	N = f
n:
	*(*int64)(unsafe.Add(a, uint32(i+c+w))) = N
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto b
	}
	if c == l0+16 {
		goto o
	}
	X = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if j == X {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(j) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(c) >> 5)
	y = Y + x&134217472 + x&224
	as = *(*int64)(unsafe.Add(a, uint32(y)))
	O = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if as&O == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if at&O != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c+w)>>9)))) = uint8(aa)
p:
	return
c:
	i = d
	f = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	v = d
r:
	i = v
	f = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
k:
	K = 9221120237041090560
	goto l
f:
	T = 0
	q = 4
	r = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(U) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = e + r
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(q)
	g = e
t:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + s
	L = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(b, float64(0))
	if uint64(L) < 4294967296 {
		goto u
	}
	t = 2
v:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	u = g
	v = s
	goto r
s:
	W = Fn2538(m, r, q)
	a = m.M
	g = W
	goto t
u:
	t = 1
	goto v
m:
	N = -2243003720663040
	goto n
b:
	return
o:
	ao = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if F == ao {
		goto b
	}
	if uint32(l0) < uint32(F) {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	G = int32(uint32(l0) >> 5)
	H = ap + G&134217472 + G&224
	aw = *(*int64)(unsafe.Add(a, uint32(H)))
	ax = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(ax^-1) == 0 {
		goto b
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l0)>>9)))) = uint8(ar)
	goto b
a:
	goto p
d:
	if l0 == 0 {
		goto a
	}
	z = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(j) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	A = int32(uint32(l0) >> 5)
	B = ab + A&134217472 + A&224
	au = *(*int64)(unsafe.Add(a, uint32(B)))
	av = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(z))%64))&(av^-1) == 0 {
		goto y
	}
x:
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l0)>>9)))) = uint8(ad)
y:
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	C = ae + z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 72 {
		goto a
	}
	if D == 246 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	k = int32(uint32(l0) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+k))))
	switch ag + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		goto a
	}
g:
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(an)
	goto a
A:
	if l0&8191 != 0 {
		goto a
	}
	goto g
z:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	l = ai + k*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aj&8 == ah {
		E = k
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = ak
B:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	am = base.I32_rem_u_s(l0-E<<13, al)
	if am == 0 {
		goto g
	}
	goto a
	goto a
}
