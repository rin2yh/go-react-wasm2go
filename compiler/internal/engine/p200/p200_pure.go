package p200

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p199"
	"unsafe"
)

func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, z, bk, A, bl int32
	var B, bm, C, bn, D, bo, L, d, j, bp, k, E, bq, N, O, P int32
	var br, Q, R, bs, bt, S, e, l, bu, n, F, bv, T, U, V, bw int32
	var W, X, bx, by, Y, f, o, bz, p, G, bA, Z, aa, ab, bB, ac int32
	var ad, bC, bD, ae, q, r, bE, s, H, bF, af, ag, ah, bG, ai, bH int32
	var aj, g, t, bI, u, I, bJ, ak, al, am, bK, an, ao, bL, bM int32
	var c, ap, bN, bO, aq, bP, bQ, bR, bS, bT, bU, J, bV, bW, bX, bY int64
	var bZ, b0, h, b1, b2, b3, b4, ar, b5, b6, as, b7, b8, b9, ca, at int64
	var cb, cc, au, cd, ce, av, cf, cg, aw, ch, ci, cj, ck, cl, cm, cn int64
	var ax, ay, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, az, aA, cE, aB, aC, cF, cG, cH, cI, cJ, cK, aD, cL, cM int64
	var cN, cO, cP, cQ, cR, aE, aF, cS, aG, aH, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, K, c6, c7, c8, c9, da, aI, db, dc int64
	var dd, de, df, dg, dh, aJ, aK, di, aL, aM, dj, dk, dl, dm, dn, do int64
	var aN int64
	var aO, aP, dp, aQ, v, aR, aS, w, aT, aU, aV, aW, x, aX, aY, i float64
	var aZ, a0, a1, a2, y, a3, a4, a5, a6, a7, a8, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG float64
	a9 = m.G0
	b = a9 - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+800)) < 131073 {
		goto e
	}
	Fn8678(m, b+800)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ap+-1) {
		goto v
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto b
	}
w:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto x
	}
	if aq != 7 {
		goto f
	}
	dp = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dp) != 0 {
		goto f
	}
x:
	Fn10017(m, 42, 96968)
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
c:
	m.G0 = b + 2848
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
v:
	if ap == 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	bc = Fn10003(m, b+624)
	a = m.M
	if bc != 0 {
		goto w
	}
	goto b
f:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bQ
	Fn10157(m, b+768, b+608, 268696, 3085656)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	Fn10157(m, b+736, b+592, 268720, 3085728)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aQ
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	Fn10157(m, b+720, b+576, 268744, 3085800)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b0
	Fn10157(m, b+688, b+560, 268768, 3085872)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	v = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = v
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	Fn10157(m, b+672, b+544, 268800, 3085944)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	ar = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(ar+-1) {
		goto y
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aS = float64(0)
	z = base.F64_gt(aR, aS) | base.F64_lt(aR, aS)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	w = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = w
	aT = float64(0)
	if base.F64_gt(w, aT)|base.F64_lt(w, aT) != 0 {
		x = w
		goto z
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(as+-1) {
		goto A
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aV = float64(0)
	A = base.F64_gt(aU, aV) | base.F64_lt(aU, aV)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	aW = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aW
	x = aW
z:
	aX = float64(0)
	if base.F64_gt(x, aX)|base.F64_lt(x, aX) != 0 {
		i = x
		goto B
	}
	if 1 < uint64(h+-1) {
		goto C
	}
	aY = float64(0)
	B = base.F64_gt(v, aY) | base.F64_lt(v, aY)
i:
	i = base.F64_convert_i32_s(B)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = i
	aZ = float64(0)
	if base.F64_gt(i, aZ)|base.F64_lt(i, aZ) != 0 {
		y = i
		goto D
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(at+-1) {
		goto E
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	a1 = float64(0)
	C = base.F64_gt(a0, a1) | base.F64_lt(a0, a1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	a2 = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a2
	y = a2
D:
	a3 = float64(0)
	if base.F64_gt(y, a3)|base.F64_lt(y, a3) != 0 {
		a6 = y
		goto F
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(au+-1) {
		goto G
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	a5 = float64(0)
	D = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
k:
	a6 = base.F64_convert_i32_s(D)
F:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(av+-1) {
		goto H
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto d
	}
I:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if aw == 0 {
		goto l
	}
	if aw != 7 {
		goto J
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(dq) == 0 {
		goto l
	}
J:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
	L = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto K
	}
	j = L
L:
	if j == 0 {
		k = L
		goto M
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = bp
M:
	if k == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(E)>>16) != k {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	N = d + bq
	O = E & 65535
	P = O << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	Q = N + P + E&65528 + 8
	ax = ck
N:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	ds = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ds
	R = d + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(R)+144)))
	dt = *(*float64)(unsafe.Add(a, uint32(R)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	Fn10157(m, b+656, b+416, 235512, 3086088)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cr
	Fn9876(m, b+640, b+400, b+384, b+368, b+352)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
l:
	if J == 0 {
		goto n
	}
	if J != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto n
	}
O:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cy
	S = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto P
	}
	l = S
Q:
	if l == 0 {
		n = S
		goto R
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = bu
R:
	if n == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[3])))
	if int32(uint32(F)>>16) != n {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	T = e + bv
	U = F & 65535
	V = U << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	W = T + V + F&65528 + 8
	az = cA
S:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	dv = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dv
	X = e + l1
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(X)+144)))
	dw = *(*float64)(unsafe.Add(a, uint32(X)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	cE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cE
	Fn10157(m, b+640, b+320, 234776, 3086232)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	Fn9876(m, b+640, b+304, b+288, b+272, b+256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aD == 0 {
		goto p
	}
	if aD != 7 {
		goto T
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto p
	}
T:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cM
	Y = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cN == 7 {
		goto U
	}
	o = Y
V:
	if o == 0 {
		p = Y
		goto W
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f+o)+6)))
	p = bz
W:
	if p == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(G)>>16) != p {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f+o)+12))
	Z = f + bA
	aa = G & 65535
	ab = aa << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	ac = Z + ab + G&65528 + 8
	aE = cO
X:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	dz = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dz
	ad = f + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+144)))
	dA = *(*float64)(unsafe.Add(a, uint32(ad)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	cS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	Fn10157(m, b+640, b+224, 237728, 3086376)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aH
	cT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	Fn9876(m, b+640, b+208, b+192, b+176, b+160)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
p:
	if h == 0 {
		goto r
	}
	if h != 7 {
		goto Y
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto r
	}
Y:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	ae = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto Z
	}
	r = ae
aa:
	if r == 0 {
		s = ae
		goto ab
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+6)))
	s = bE
ab:
	if s == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+s<<2&28)+uint32(_consts[5])))
	if int32(uint32(H)>>16) != s {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	af = q + bF
	ag = H & 65535
	ah = ag << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	ai = af + ah + H&65528 + 8
	K = c2
ac:
	dC = *(*float64)(unsafe.Add(a, uint32(ai)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn9870(m, b+640, b+128, b+112, b+96)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
r:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aI == 0 {
		goto t
	}
	if aI != 7 {
		goto ad
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(dD) == 0 {
		goto t
	}
ad:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dc
	aj = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto ae
	}
	t = aj
af:
	if t == 0 {
		u = aj
		goto ag
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(g+t)+6)))
	u = bI
ag:
	if u == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+u<<2&28)+uint32(_consts[6])))
	if int32(uint32(I)>>16) != u {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g+t)+12))
	ak = g + bJ
	al = I & 65535
	am = al << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	an = ak + am + I&65528 + 8
	aJ = de
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	dF = *(*float64)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dF
	ao = g + l1
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+144)))
	dG = *(*float64)(unsafe.Add(a, uint32(ao)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	di = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	Fn10157(m, b+640, b+64, 235480, 3086592)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	dj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn9876(m, b+640, b+48, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
t:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto c
y:
	if base.B2i32(ar == 0) != 0 {
		z = 0
		goto g
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	bj = Fn10003(m, b+528)
	a = m.M
	z = bj
	goto g
A:
	if base.B2i32(as == 0) != 0 {
		A = 0
		goto h
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b8
	bk = Fn10003(m, b+512)
	a = m.M
	A = bk
	goto h
C:
	if base.B2i32(h == 0) != 0 {
		B = 0
		goto i
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	bl = Fn10003(m, b+496)
	a = m.M
	B = bl
	goto i
E:
	if base.B2i32(at == 0) != 0 {
		C = 0
		goto j
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cc
	bm = Fn10003(m, b+480)
	a = m.M
	C = bm
	goto j
G:
	if base.B2i32(au == 0) != 0 {
		D = 0
		goto k
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	bn = Fn10003(m, b+464)
	a = m.M
	D = bn
	goto k
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = a6
	goto c
H:
	if av == 0 {
		goto d
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	bo = Fn10003(m, b+448)
	a = m.M
	if bo != 0 {
		goto I
	}
	goto d
K:
	j = base.I32_trunc_sat_f64_u(dr)
	goto L
m:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	Fn9162(m, b+640, b+432, 245448, 3086016)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	Q = b + 640
	ax = cn
	goto N
P:
	l = base.I32_trunc_sat_f64_u(du)
	goto Q
o:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	Fn9162(m, b+640, b+336, 245448, 3086160)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	W = b + 640
	az = cD
	goto S
U:
	o = base.I32_trunc_sat_f64_u(dy)
	goto V
q:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	Fn9162(m, b+640, b+240, 245448, 3086304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ac = b + 640
	aE = cR
	goto X
Z:
	r = base.I32_trunc_sat_f64_u(dB)
	goto aa
s:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c4
	Fn9162(m, b+640, b+144, 227976, 3086448)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ai = b + 640
	K = c5
	goto ac
ae:
	t = base.I32_trunc_sat_f64_u(dE)
	goto af
u:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	Fn9162(m, b+640, b+80, 245448, 3086520)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	an = b + 640
	aJ = dh
	goto ah
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, b, aN, aO, C, c, e, aP, f, v, aQ, D, E, F, aR, aS int32
	var g, G, h, aT, i, w, aU, H, I, J, aV, j, aW, k, l, aX int32
	var aY, aZ, a0, n, x, a1, K, L, N, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, o, p, O, bh, bi, q, y, bj int32
	var P, Q, R, bk, bl, S, r, bm, s, z, bn, T, U, V, bo, bp int32
	var bq, br, bs, W, t, bt, u, A, bu, X, Y, Z, bv, bw, bx int32
	var d, by, bz, bA, bB, aa, ab, bC, bD, bE, bF, bG, bH, bI, bJ, ac int64
	var ad, ae, af, bK, bL, bM, ag, ah, bN, bO, ai, bP, bQ, bR, bS, bT int64
	var aj, ak, bU, B, al, bV, bW, bX, bY, bZ, b0, b1, b2, am, b3, b4 int64
	var b5, an, ao, b6, b7, b8, b9, ap, aq, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, ar, cm, cn, co, as, at, cp, cq, cr, cs, au int64
	var av, ct, cu, cv, cw, cx, cy, aw, cz, cA, cB, cC, cD, cE, cF, cG int64
	var ax, ay, cH, cI, cJ, cK, cL, cM, cN, cO, az, aA, aB, aC, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aD, aE, aF, aG int64
	var c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, aH, aI, dc, aJ, aK, aL, dd, de, df, dg, dh float64
	var di, dj, dk float64
	aM = m.G0
	b = aM - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+1200)) < 131073 {
		goto f
	}
	Fn8678(m, b+1200)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto o
	}
	e = C
p:
	if e == 0 {
		f = C
		goto q
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aP
q:
	if f == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[7])))
	if int32(uint32(v)>>16) != f {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	D = c + aQ
	E = v & 65535
	F = E << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bz
	c8 = *(*float64)(unsafe.Add(a, uint32(D+F+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = c8
r:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bD
	Fn9881(m, b+1184, b+800, b+784)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = 0
	G = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+G))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(G)
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bF
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto s
	}
	h = g
t:
	if h == 0 {
		i = g
		goto u
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aT
u:
	if i == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(w)>>16) != i {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	H = c + aU
	I = w & 65535
	J = I << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bH
	da = *(*float64)(unsafe.Add(a, uint32(H+J+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = da
v:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ad
	ae = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	j = c + l1
	Fn9870(m, b+3248, b+752, b+736, b+720)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto w
	}
	k = 0
x:
	l = c + k
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
y:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	Fn9906(m, b+992, b+704, b+688)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ai+-1) {
		goto z
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto b
	}
A:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if bq == 0 {
		goto B
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	Fn9166(m, b+1168, b+656, 130624, b+640, 3494616, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cW
	Fn9907(m, b+3248, b+624)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cY
	W = 0
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto C
	}
	t = W
D:
	if t == 0 {
		u = W
		goto E
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bt
E:
	if u == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[10])))
	if int32(uint32(A)>>16) != u {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	X = c + bu
	Y = A & 65535
	Z = Y << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c0
	dk = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dk
j:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	aG = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	Fn9876(m, l0, b+592, b+576, b+560, b+544)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		m.G0 = b + 3264
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(c7)
	goto p
g:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	Fn9162(m, b+3248, b+816, 244960, 3493968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(c9)
	goto t
h:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	Fn9162(m, b+3248, b+768, 268080, 3494040)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(db)
	goto x
b:
	if k != 0 {
		goto F
	}
	n = 0
G:
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+3494112+n<<2&28)))
	if int32(uint32(x)>>16) != n {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = c + a1
	L = x & 65535
	N = L << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bR
	dc = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dc
H:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	Fn10157(m, b+1136, b+512, 97528, 3494184)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bU
	B = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	Fn1472(m, b+3248, b+496)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(al+-1) {
		goto I
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto c
	}
d:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bY
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dd))+12))
	if a6 == 0 {
		goto J
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	Fn10157(m, b+1120, b+416, 111680, 3494256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b2
	am = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	de = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = am
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	Fn10157(m, b+1056, b+400, 376, 3494328)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	Fn8763(m, b+960, b+384)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	ao = 4688761508656578560
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn9218(m, b+1040, b+368, b+352, b+336)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aq
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	Fn9870(m, b+1024, b+320, b+304, b+288)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	Fn9870(m, b+3248, b+272, b+256, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cl
l:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cK
	S = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto K
	}
	r = S
L:
	if r == 0 {
		s = S
		goto M
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bm
M:
	if s == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3494544+s<<2&28)))
	if int32(uint32(z)>>16) != s {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	T = c + bn
	U = z & 65535
	V = U << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cM
	di = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = di
N:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aA
	aB = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	Fn9870(m, b+3248, b+32, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto y
z:
	if ai == 0 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	aZ = Fn10003(m, b+672)
	a = m.M
	if aZ != 0 {
		goto A
	}
	goto b
F:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	n = a0
	goto G
k:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	Fn9162(m, b+3248, b+528, 245536, 3494112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto H
e:
	if k != 0 {
		goto O
	}
	q = 0
P:
	if q == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+3494472+q<<2&28)))
	if int32(uint32(y)>>16) != q {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = c + bj
	Q = y & 65535
	R = Q << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cE
	dg = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = dg
Q:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cI
	Fn9881(m, b+3248, b+448, b+432)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto l
c:
	if B != 1 {
		goto R
	}
	if base.F64_eq(aJ, float64(135)) != 0 {
		goto d
	}
	goto e
I:
	if al == 0 {
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bW
	a5 = Fn10003(m, b+480)
	a = m.M
	if a5 != 0 {
		goto d
	}
	goto c
R:
	if base.I32_wrap_i64(B) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aJ) != 135 {
		goto e
	}
	goto d
J:
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	df = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	Fn10157(m, b+1104, b+224, 376, 3494400)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	Fn8763(m, b+912, b+208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	at = 4688761508656578560
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	cp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	Fn9218(m, b+1088, b+192, b+176, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn9870(m, b+1072, b+144, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	o = Fn10049(m, aX, 72)
	a = m.M
	p = c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	O = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	Fn10109(m, o, O, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(o)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	Fn9301(m, b+3248, b+80, b+64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cD
	goto l
O:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	q = bi
	goto P
n:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	Fn9162(m, b+3248, b+464, 227976, 3494472)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto Q
K:
	r = base.I32_trunc_sat_f64_u(dh)
	goto L
m:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cO
	Fn9162(m, b+3248, b+48, 264544, 3494544)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto N
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t = base.I32_trunc_sat_f64_u(dj)
	goto D
i:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c2
	Fn9162(m, b+3248, b+608, 245008, 3494688)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, a1, a2, a3, O, f, g, a4, h, x, a5, P int32
	var Q, R, a6, a7, S, i, a8, j, y, a9, T, U, V, ba, bb, W int32
	var bc, bd, X, be, e, Y, k, bf, l, z, bg, Z, aa, ab, bh, bi int32
	var ac, n, bj, o, A, bk, ad, ae, af, bl, bm, c, ag, p, bn, q int32
	var B, bo, ah, ai, aj, bp, bq, ak, r, br, s, C, bs, al, am, an int32
	var bt, bu, ao, t, bv, u, D, bw, ap, aq, ar, bx, by, as, v, bz int32
	var w, E, bA, at, au, av, bB, bC, aw, bD, bE, bF, bG, bH, bI, bJ int32
	var bK int32
	var d, ax, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ay, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, F, G, az, aA, b3, b4, b5, b6, b7, b8, aB int64
	var aC, b9, ca, aD, cb, cc, cd, ce, cf, cg, ch, ci, H, I, aE, aF int64
	var cj, ck, cl, cm, cn, co, aG, aH, cp, cq, cr, cs, ct, cu, cv, cw int64
	var J, K, aI, aJ, cx, cy, cz, cA, cB, cC, aK, aL, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, L, N, cL, cM, cN, cO, cP, cQ, cR, cS, aM, aN int64
	var cT, cU, aO, cV, cW, aP, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, aQ int64
	var dr, aR, aS, ds, dt, du, dv, aT, aU, dw, dx, dy, dz, dA, dB, dC float64
	var dD, dE, dF, dG, dH, dI, aV, aW float64
	aX = m.G0
	b = aX - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+976)) < 131073 {
		goto d
	}
	Fn8678(m, b+976)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
	d = 0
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
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ax == d {
		goto e
	}
	if ax != 7 {
		goto s
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		goto e
	}
s:
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	Fn10157(m, b+960, b+752, 135424, 3853104)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bO
	Fn10157(m, b+928, b+736, 123784, 3853176)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	Fn10157(m, b+896, b+720, 111736, 3853248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bU
	ay = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ay+-1) {
		goto t
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto f
	}
b:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aD+-1) {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		e = W
		goto g
	}
	c = W
c:
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cs
	ag = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l3)))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ct == 7 {
		goto v
	}
	p = ag
w:
	if p == 0 {
		q = ag
		goto x
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bn
x:
	if q == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(B)>>16) != q {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ah = c + bo
	ai = B & 65535
	aj = ai << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	dB = *(*float64)(unsafe.Add(a, uint32(ah+aj+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dB
y:
	J = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	aI = 4683224642977005568
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	Fn9870(m, b+832, b+432, b+416, b+400)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ak = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l3)))
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cz == 7 {
		goto z
	}
	r = ak
A:
	if r == 0 {
		s = ak
		goto B
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = br
B:
	if s == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[12])))
	if int32(uint32(C)>>16) != s {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	al = c + bs
	am = C & 65535
	an = am << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cA
	dD = *(*float64)(unsafe.Add(a, uint32(al+an+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dD
C:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	Fn9881(m, b+832, b+368, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	ao = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l3)))
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cH == 7 {
		goto D
	}
	t = ao
E:
	if t == 0 {
		u = ao
		goto F
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bv
F:
	if u == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[13])))
	if int32(uint32(D)>>16) != u {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bw
	aq = D & 65535
	ar = aq << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	dF = *(*float64)(unsafe.Add(a, uint32(ap+ar+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dF
G:
	L = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	Fn9870(m, b+832, b+320, b+304, b+288)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l3)))
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cP == 7 {
		goto H
	}
	v = as
I:
	if v == 0 {
		w = as
		goto J
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bz
J:
	if w == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[14])))
	if int32(uint32(E)>>16) != w {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	at = c + bA
	au = E & 65535
	av = au << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	dH = *(*float64)(unsafe.Add(a, uint32(at+av+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dH
K:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	Fn9881(m, b+832, b+256, b+240)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	aw = c + l1
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aO
	dI = *(*float64)(unsafe.Add(a, uint32(aw)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dI
	if aO != 6 {
		goto L
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	Fn8778(m, b+768, b+144)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aP+-1) {
		goto M
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto l
	}
m:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn9870(m, b+880, b+32, b+16, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
n:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		goto N
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
O:
	m.G0 = b + 3024
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	O = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bZ == 7 {
		goto P
	}
	g = O
Q:
	if g == 0 {
		h = O
		goto R
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = a4
R:
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[15])))
	if int32(uint32(x)>>16) != h {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	P = f + a5
	Q = x & 65535
	R = Q << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b0
	dt = *(*float64)(unsafe.Add(a, uint32(P+R+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dt
S:
	F = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	az = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	Fn9870(m, b+832, b+672, b+656, b+640)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = 0
	du = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b5 == 7 {
		goto T
	}
	i = S
U:
	if i == 0 {
		j = S
		goto V
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = a8
V:
	if j == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(y)>>16) != j {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	T = f + a9
	U = y & 65535
	V = U << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	dv = *(*float64)(unsafe.Add(a, uint32(T+V+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dv
W:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ca
	Fn9881(m, b+832, b+608, b+592)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
t:
	if ay == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bW
	a3 = Fn10003(m, b+704)
	a = m.M
	if a3 == 0 {
		goto b
	}
	goto f
P:
	g = base.I32_trunc_sat_f64_u(ds)
	goto Q
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	Fn9162(m, b+832, b+688, 444072, 3853320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto S
T:
	i = base.I32_trunc_sat_f64_u(du)
	goto U
p:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	Fn9162(m, b+832, b+624, 444040, 3853392)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto W
g:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	Y = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cf == 7 {
		goto X
	}
	k = Y
Y:
	if k == 0 {
		l = Y
		goto Z
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = bf
Z:
	if l == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[17])))
	if int32(uint32(z)>>16) != l {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	Z = e + bg
	aa = z & 65535
	ab = aa << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	dx = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dx
aa:
	H = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	aE = 4683242784918863872
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	Fn9870(m, b+832, b+544, b+528, b+512)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ac = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cl == 7 {
		goto ab
	}
	n = ac
ac:
	if n == 0 {
		o = ac
		goto ad
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = bj
ad:
	if o == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[18])))
	if int32(uint32(A)>>16) != o {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	ad = e + bk
	ae = A & 65535
	af = ae << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cm
	dz = *(*float64)(unsafe.Add(a, uint32(ad+af+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dz
ae:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	Fn9881(m, b+832, b+480, b+464)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = e
	goto c
u:
	if aD == 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[1]))
		c = bc
		goto c
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cc
	bd = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	be = Fn10003(m, b+576)
	a = m.M
	if be == bd {
		c = X
		goto c
	}
	e = X
	goto g
X:
	k = base.I32_trunc_sat_f64_u(dw)
	goto Y
q:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	Fn9162(m, b+832, b+560, 444072, 3853464)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto aa
ab:
	n = base.I32_trunc_sat_f64_u(dy)
	goto ac
r:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	Fn9162(m, b+832, b+496, 444040, 3853536)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto ae
v:
	p = base.I32_trunc_sat_f64_u(dA)
	goto w
h:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cw
	Fn9162(m, b+832, b+448, 444072, 3853608)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto y
z:
	r = base.I32_trunc_sat_f64_u(dC)
	goto A
i:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	Fn9162(m, b+832, b+384, 444040, 3853680)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto C
D:
	t = base.I32_trunc_sat_f64_u(dE)
	goto E
j:
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	Fn9162(m, b+832, b+336, 443768, 3853752)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto G
H:
	v = base.I32_trunc_sat_f64_u(dG)
	goto I
k:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	Fn9162(m, b+832, b+272, 444040, 3853824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto K
L:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	Fn10157(m, b+848, b+224, 96720, 6220896)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	Fn9876(m, b+832, b+208, b+192, b+176, b+160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto n
l:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	Fn10157(m, b+864, b+112, 96720, 3853896)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	Fn9876(m, b+880, b+96, b+80, b+64, b+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto n
M:
	if aP == 0 {
		goto m
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	bD = Fn10003(m, b+128)
	a = m.M
	if bD == 0 {
		goto m
	}
	goto l
N:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto O
}
func Fn2494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aE, b, aF, aG, aH, aI, e, f, v, w, aJ, k, aK, x, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, y, r, d, z, aY int32
	var aZ, A, a0, s, a1, a2, a3, B, a4, a5, a6, a7, j, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var c, C, bk, bl, bm, bn, bo, bp, bq, D, br, E, bs, bt, bu, bv int64
	var bw, bx, F, by, bz, bA, G, H, l, bB, bC, bD, bE, bF, bG, I int64
	var bH, bI, bJ, bK, t, bL, bM, bN, J, bO, bP, bQ, bR, bS, K, L int64
	var N, g, O, P, Q, R, S, bT, bU, T, bV, U, V, bW, bX, W int64
	var X, h, bY, bZ, b0, b1, i, Y, Z, b2, b3, b4, b5, b6, b7, b8 int64
	var aa, ab, ac, b9, ad, ca, ae, af, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ag, ah, n, ai, aj, ck, cl, cm, cn, ak, co, cp, cq, cr, u int64
	var cs, ct, cu, cv, cw, cx, al, am, o, an, ao, cy, cz, cA, cB, cC int64
	var cD, cE, ap, aq, p, ar, as, cF, cG, cH, cI int64
	var cJ, q, cK, cL, cM, at, au, cN, av, aw, ax, cO, cP, ay, az, cQ float64
	var cR, aA, aB, aC, aD, cS, cT float64
	aE = m.G0
	b = aE - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+1248)) < 131073 {
		goto n
	}
	Fn8678(m, b+1248)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if C == c {
		goto o
	}
	if C != 7 {
		goto r
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto o
	}
r:
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	Fn10157(m, b+1216, b+768, 139696, 2719248)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	Fn10157(m, b+1184, b+752, 143416, 2719320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(v)
	D = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	br = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	w = e + v
	cK = *(*float64)(unsafe.Add(a, uint32(w)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bq
	E = int64(*(*uint8)(unsafe.Add(a, uint32(w)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = E
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	Fn10157(m, b+1136, b+736, 6328, 2719392)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	cL = *(*float64)(unsafe.Add(a, uint32(l6)))
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Fn9120(m, b+1088, 2)
	a = m.M
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	k = e + base.I32_trunc_sat_f64_u(cM)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cL
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aK)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if x != 0 {
		goto s
	}
	aL = Fn10115(m, 143648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aL)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	by = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	Fn9394(m, b+1056, b+720, 2121288, b+704)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
t:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = 4683862634599022592
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	Fn9933(m, b+1168, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(I+-1) {
		goto u
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto p
	}
b:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = T
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bV
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = U
	V = T & 4294967295
	if V == 72 {
		goto v
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	Fn9115(m, b+1056, b+464)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	Fn10116(m, b+448)
	a = m.M
v:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	y = base.I32_trunc_sat_f64_u(cO)
	r = e + y
	d = 0
c:
	if V != 72 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z <= d {
		goto d
	}
	if uint32(z) <= uint32(d) {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aY) <= uint32(d) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aZ+d<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b9
	if base.I32_wrap_i64(ac) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(y)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	Fn9424(m, b+1120, b+384, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
y:
	j = d + 1
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	a8 = Fn10129(m, b+368, 123784, 5)
	a = m.M
	if a8 != 0 {
		goto h
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	a9 = Fn10129(m, b+352, 124288, 3)
	a = m.M
	if a9 != 0 {
		goto h
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	ba = Fn10129(m, b+336, 123776, 3)
	a = m.M
	if ba != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = q
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ch
	cR = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cR
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	Fn10157(m, b+1056, b+80, 111736, 2719752)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	ai = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn9933(m, b+1056, b+64, b+48, b+32, b+16, b)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		d = j
		goto c
	}
a:
	return
o:
	Fn10017(m, 42, 96968)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(x)
	goto t
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if aP != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aQ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cN))))
	av = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = av
	ax = av
A:
	if base.F64_eq(ax, float64(1)) != 0 {
		goto b
	}
q:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	Fn10157(m, b+1056, b+576, 97528, 2719464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = J
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bO
	if J&4294967167 != 67 {
		goto B
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bQ
C:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4684176545168752640
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	Fn10143(m, b+1056, 3, b+976)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = P
	Q = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	Fn9125(m, b+960, b+544, b+528, b+512, b+496)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	Fn10015(m, b+480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if I == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	aO = Fn10003(m, b+608)
	a = m.M
	if aO == 0 {
		goto b
	}
	goto p
D:
	if base.I32_wrap_i64(t) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aw) == 1 {
		goto b
	}
	goto q
z:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	Fn9872(m, b+1056, b+592)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bL
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if t != 1 {
		goto D
	}
	ax = aw
	goto A
B:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bS
	Fn9072(m, b+1056, b+560)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
e:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ab
	goto f
d:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if b4 != 0 {
		goto E
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(cQ) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	Fn9116(m, b+1056, b+400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto G
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
H:
	m.G0 = b + 3296
	return
w:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	Fn9207(m, b+1056, b+432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b1
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	s = e + base.I32_trunc_sat_f64_u(cP)
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(a1) < 3 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(a2) <= 2 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+a3)+16))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(Z+-1) {
		goto J
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+880))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		j = d
		goto g
	}
	goto d
x:
	if h&4398046511104 != 0 {
		A = b + 1056
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
i:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Y
	goto j
I:
	if i&4398046511104 != 0 {
		B = b + 880
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
J:
	if Z == 0 {
		j = d
		goto g
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	a4 = Fn10003(m, b+416)
	a = m.M
	if a4 == 0 {
		j = d
		goto g
	}
	goto d
G:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto H
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(ak+-1) {
		goto K
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = q
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cC
	cT = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cT
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	Fn10157(m, b+1056, b+272, 111736, 2719680)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aq
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	ar = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn9933(m, b+1056, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = j
	goto c
k:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	Fn10157(m, b+1056, b+304, 127168, 2719536)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = u
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cs
	if 1 < uint64(u+-1) {
		goto L
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = q
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cv
	cS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cS
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	Fn10157(m, b+1056, b+176, 111736, 2719608)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = am
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = o
	an = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	Fn9933(m, b+1056, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = j
	goto c
K:
	if ak == 0 {
		goto k
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	bd = Fn10003(m, b+320)
	a = m.M
	if bd != 0 {
		goto l
	}
	goto k
L:
	if u == 0 {
		goto m
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	bf = Fn10003(m, b+288)
	a = m.M
	if bf != 0 {
		goto l
	}
	goto m
	goto m
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aS, b, aT, aU, aV, F, s, aW, aX, G, H, aY, g, q, aZ, d int32
	var I, a0, a1, a2, a3, a4, a5, a6, a7, J, K, h, r, a8, e, L int32
	var a9, ba, bb, bc, bd, be, bf, N, bg, bh, bi, bj, bk, bl, O, P int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var c, i, bA, bB, Q, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, R, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, S, T, U, V, b5, t, W, X, Y, Z, b6, u, aa int64
	var ab, ac, ad, b7, v, w, ae, af, ag, b8, x, ah, ai, b9, ca, aj int64
	var cb, cc, cd, ce, cf, ak, cg, ch, ci, cj, ck, cl, cm, cn, al, am int64
	var an, ao, co, y, ap, aq, ar, cp, z, A, as, at, au, cq, B, av int64
	var aw, cr, cs, C, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, ax, ay, cK, D, az, aA, cL, cM, aB, cN, cO int64
	var aC, aD, E, aE, aF, cP, cQ, aG, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, aH, aI, aJ, c7, c8, c9 int64
	var f, aK, da, db, aL, aM, j, k, l, n, dc, dd, aN, aO, o, p float64
	var de, df, dg, aP, aQ, aR float64
	aS = m.G0
	b = aS - 3008
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+944)) < 131073 {
		goto l
	}
	Fn8678(m, b+944)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	Fn10157(m, b+928, b+656, 487888, 4363656)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+936))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if i != 1 {
		goto D
	}
	if Q != 1 {
		goto b
	}
	if base.F64_eq(f, aK) != 0 {
		goto c
	}
b:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = G + l1
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(H)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bK
	da = *(*float64)(unsafe.Add(a, uint32(H)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = da
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn10157(m, b+864, b+448, 5336, 4363800)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	g = b + 768
	q = b + 432
	aZ = m.G0
	d = aZ - 48
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if I == 6 {
		goto E
	}
	if I != 33 {
		goto F
	}
	bT = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	Fn8721(m, d+32, d+16)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bW
	Fn8779(m, g, d)
	a = m.M
m:
	m.G0 = d + 48
	R = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(R+-1) {
		goto G
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn10017(m, 42, 243456)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	de = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*float64)(unsafe.Add(a, uint32(l0))) = de
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	Fn10157(m, b+2992, b+304, 5336, 4363944)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if bh != 7 {
		goto q
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if base.I32_trunc_sat_f64_u(df) != 0 {
		goto q
	}
	if base.I32_wrap_i64(C) == 0 {
		goto H
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	Fn9166(m, b+2992, b+288, 151160, b+272, 4364016, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cB
q:
	cC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	Fn10157(m, b+2992, b+256, 487968, 4364088)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if bk != 7 {
		goto r
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if base.I32_trunc_sat_f64_u(dg) != 0 {
		goto r
	}
	if base.I32_wrap_i64(C) == 0 {
		goto I
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	Fn9166(m, b+2992, b+240, 487888, b+224, 4364160, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cJ
r:
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_wrap_i64(ax)
	if O != 72 {
		goto J
	}
	P = base.I32_trunc_sat_f64_u(aP)
	bm = *(*int32)(unsafe.Add(a, uint32(N+P)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bm)
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	Fn9067(m, b+2992, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aQ
	if base.I32_wrap_i64(D) != 4 {
		goto K
	}
	az = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9085(m, b+2992, b+80)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
L:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	Fn9558(m, b+2992, b+64, b+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c6
M:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(P)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	Fn9083(m, b+2992, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
N:
	m.G0 = b + 3008
	return
c:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = J + l1
	dc = *(*float64)(unsafe.Add(a, uint32(K)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dc
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(K)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	cb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	h = b + 816
	r = b + 576
	a8 = m.G0
	e = a8 - 48
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if L == 6 {
		goto O
	}
	if L != 33 {
		goto P
	}
	cc = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cd
	Fn8721(m, e+32, e+16)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cf
	Fn8779(m, h, e)
	a = m.M
s:
	m.G0 = e + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(ak+-1) {
		goto Q
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto t
	}
	goto d
D:
	F = base.I32_wrap_i64(Q)
	s = base.I32_wrap_i64(i)
	if s&-129 != 67 {
		goto R
	}
	if F&-129 == 67 {
		goto S
	}
R:
	if s != F {
		goto b
	}
	if s != 4 {
		goto T
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	aW = Fn10146(m, b+640, b+624)
	a = m.M
	if aW == 0 {
		goto c
	}
	goto b
T:
	if base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(aK) {
		goto c
	}
	goto b
S:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	aX = Fn10130(m, b+608, b+592)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	db = *(*float64)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(db))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(a2)>>4) & 1)
	goto m
F:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto m
n:
	Fn9120(m, b+848, 4)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	Fn10157(m, b+832, b+400, 376, 4363872)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	Fn9306(m, b+2992, b+384, b+368)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+896))
	S = *(*int64)(unsafe.Add(a, uint32(b)+904))
	T = S + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto U
	}
	U = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(U) {
		goto V
	}
	V = U
W:
	t = V
u:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	k = *(*float64)(unsafe.Add(a, uint32(b)+880))
	W = *(*int64)(unsafe.Add(a, uint32(b)+888))
	X = W + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto X
	}
	Y = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Y) {
		goto Y
	}
	Z = Y
Z:
	u = Z
v:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	l = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+872))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto g
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aa
	}
	ac = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ac) {
		goto ab
	}
	ad = ac
ac:
	v = ad
w:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = w + -1
	if 3 < uint64(ae) {
		goto h
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ad
	}
	af = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(af) {
		goto ae
	}
	ag = af
af:
	x = ag
x:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn9895(m, b+2992, b+352, b+336, b+320, 4, b+736)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = w
	N = G
	goto p
G:
	if R == 0 {
		goto o
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	a3 = Fn10003(m, b+416)
	a = m.M
	if a3 == 0 {
		goto o
	}
	goto n
e:
	t = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto u
U:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	b5 = Fn9997(m, j)
	a = m.M
	t = b5
	goto u
V:
	V = 9221120237041090560
	goto W
f:
	u = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto v
X:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	b6 = Fn9997(m, k)
	a = m.M
	u = b6
	goto v
Y:
	Z = 9221120237041090560
	goto Z
g:
	v = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto w
aa:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	b7 = Fn9997(m, l)
	a = m.M
	v = b7
	goto w
ab:
	ad = 9221120237041090560
	goto ac
h:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto x
ad:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	b8 = Fn9997(m, n)
	a = m.M
	x = b8
	goto x
ae:
	ag = 9221120237041090560
	goto af
O:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*float64)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+base.I32_trunc_sat_f64_u(dd))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(bb)>>4) & 1)
	goto s
P:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto s
t:
	Fn9120(m, b+896, 4)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	Fn10157(m, b+880, b+544, 376, 4363728)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	Fn9306(m, b+2992, b+528, b+512)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto i
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ak
	}
	an = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(an) {
		goto al
	}
	ao = an
am:
	y = ao
y:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	ap = i + -1
	if 3 < uint64(ap) {
		goto j
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto an
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto ao
	}
	ar = aq
ap:
	z = ar
z:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = A + -1
	if 3 < uint64(as) {
		goto k
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aq
	}
	at = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(at) {
		goto ar
	}
	au = at
as:
	B = au
A:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	cr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	Fn9895(m, b+2992, b+496, b+480, b+464, 4, b+784)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	C = A
	N = J
	goto p
Q:
	if ak == 0 {
		goto d
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ch
	bc = Fn10003(m, b+560)
	a = m.M
	if bc == 0 {
		goto d
	}
	goto t
i:
	y = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto y
ak:
	if base.F64_ge(o, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
at:
	co = Fn9997(m, o)
	a = m.M
	y = co
	goto y
al:
	ao = 9221120237041090560
	goto am
j:
	z = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto z
an:
	if base.F64_ge(f, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
au:
	cp = Fn9997(m, f)
	a = m.M
	z = cp
	goto z
ao:
	ar = 9221120237041090560
	goto ap
k:
	B = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto A
aq:
	if base.F64_ge(p, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
av:
	cq = Fn9997(m, p)
	a = m.M
	B = cq
	goto A
ar:
	au = 9221120237041090560
	goto as
B:
	if O == 0 {
		goto aw
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	Fn9166(m, b+2992, b+128, 352, b+112, 4364232, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto N
C:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	Fn9558(m, b+2992, b+160, b+144)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	goto B
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	Fn9872(m, b+2992, b+208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn9067(m, b+2992, b+192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aP
	E = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aR
	if base.I32_wrap_i64(E) != 4 {
		goto ax
	}
	aE = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn9085(m, b+2992, b+176)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cQ
	goto C
K:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4607182418800017408
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aB
	if D != aB {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(aQ, float64(1))
	goto M
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4607182418800017408
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aG
	if E != aG {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(aR, float64(1))
	goto B
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aR, b, aS, aT, O, c, g, aU, h, w, aV, P, Q, R, aW, aX int32
	var i, S, aY, aZ, j, a0, k, x, a1, T, U, V, a2, a3, W, f int32
	var e, a4, X, a5, l, y, a6, Y, Z, aa, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, ab, bg, n, z, bh, ac, ad, ae, bi, bj, bk, bl, bm int32
	var o, p, af, bn, bo, bp, bq, br, bs, q, A, bt, ag, ah, ai, bu int32
	var bv, bw, bx, aj, r, by, s, B, bz, ak, al, am, bA, bB, an, t int32
	var bC, u, C, bD, ao, ap, aq, bE, bF int32
	var d, bG, bH, bI, bJ, ar, as, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, D, E, at, au, bY, bZ, av, b0, b1, b2, aw int64
	var ax, b3, b4, b5, b6, b7, F, b8, b9, ca, cb, cc, ay, az, cd, ce int64
	var aA, cf, cg, ch, ci, v, cj, ck, cl, cm, aB, aC, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, aD, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, aE, aF, cK, cL, aG, cM, cN, cO, cP, cQ, cR, cS int64
	var G, H, aH, aI, cT, cU, cV, cW, cX, cY, I, J, aJ, aK, cZ, c0 int64
	var c1, c2, c3, c4, K, L, aL, aM, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, N, dg, aN, aO, dh, di, aP, aQ, dj float64
	var dk, dl, dm, dn float64
	aR = m.G0
	b = aR - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1072)) < 131073 {
		goto c
	}
	Fn8678(m, b+1072)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto r
	}
	g = O
s:
	if g == 0 {
		h = O
		goto t
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aU
t:
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(w)>>16) != h {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	P = c + aV
	Q = w & 65535
	R = Q << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bH
	da = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = da
u:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	Fn9881(m, b+1056, b+736, b+720)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bN
	i = 0
	S = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+S))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(S)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aY == i {
		goto v
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bR
	Fn9166(m, b+1008, b+704, 128816, b+688, 3163056, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bT
	db = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto w
	}
	j = 0
x:
	if j == 0 {
		k = i
		goto y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a0
y:
	if k == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[22])))
	if int32(uint32(x)>>16) != k {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + a1
	U = x & 65535
	V = U << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bV
	dc = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dc
z:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = D
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	Fn9870(m, b+3120, b+656, b+640, b+624)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dd = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(dd)
	if av == 7 {
		goto A
	}
	f = 0
B:
	e = c + f
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
C:
	X = 0
	if f == X {
		l = X
		goto D
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	l = a5
D:
	if l == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+3163200+l<<2&28)))
	if int32(uint32(y)>>16) != l {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = c + a6
	Z = y & 65535
	aa = Z << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b0
	de = *(*float64)(unsafe.Add(a, uint32(Y+aa+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = de
E:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	Fn10157(m, b+1024, b+592, 125312, 3163272)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b4
	if av&4294967295 != 72 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+W)))
	F = 1
	N = base.F64_convert_i32_u(a9)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = N
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if b8 != 1 {
		goto g
	}
	if F != 1 {
		goto g
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_lt(dg, N) != 0 {
		goto h
	}
b:
	aj = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV == 7 {
		goto H
	}
	r = aj
I:
	if r == 0 {
		s = aj
		goto J
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = by
J:
	if s == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[23])))
	if int32(uint32(B)>>16) != s {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ak = c + bz
	al = B & 65535
	am = al << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cW
	dl = *(*float64)(unsafe.Add(a, uint32(ak+am+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dl
K:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	aJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn9870(m, b+3120, b+176, b+160, b+144)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 7 {
		goto L
	}
	t = an
M:
	if t == 0 {
		u = an
		goto N
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bC
N:
	if u == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[24])))
	if int32(uint32(C)>>16) != u {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ao = c + bD
	ap = C & 65535
	aq = ap << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c2
	dn = *(*float64)(unsafe.Add(a, uint32(ao+aq+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dn
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = L
	aL = 4681807922244616192
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		m.G0 = b + 3136
		return
	}
a:
	return
r:
	g = base.I32_trunc_sat_f64_u(c9)
	goto s
d:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	Fn9162(m, b+3120, b+752, 244960, 3162984)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto u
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
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = base.I32_trunc_sat_f64_u(db)
	goto x
e:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	Fn9162(m, b+3120, b+672, 268080, 3163128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto z
A:
	f = W
	goto B
f:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	Fn9162(m, b+3120, b+608, 245536, 3163200)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto E
F:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	Fn9872(m, b+3120, b+576)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	df = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	F = b7
	N = df
	goto G
h:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	az = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = az
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	Fn9906(m, b+880, b+528, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aA+-1) {
		goto O
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto b
	}
m:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	Fn10157(m, b+992, b+480, 128816, 3163344)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	cj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cj
	if v == 0 {
		goto l
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ab = base.I32_trunc_sat_f64_u(dh)
	if v != 7 {
		goto P
	}
	if ab == 0 {
		goto l
	}
P:
	if f != 0 {
		goto Q
	}
	n = 0
R:
	if n == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3163416+n<<2&28)))
	if int32(uint32(z)>>16) != n {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = c + bh
	ad = z & 65535
	ae = ad << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ck
	di = *(*float64)(unsafe.Add(a, uint32(ac+ae+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = di
S:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	Fn9881(m, b+944, b+448, b+432)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if base.I32_wrap_i64(v) != 72 {
		goto T
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	if bk == 0 {
		goto U
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	Fn10157(m, b+928, b+352, 111680, 3163488)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	Fn9870(m, b+3120, b+336, b+320, b+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
o:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aE
	aF = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	Fn9906(m, b+832, b+240, b+224)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aG+-1) {
		goto V
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto b
	}
p:
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cP
	if f != 0 {
		goto W
	}
	q = 0
X:
	if q == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3163560+q<<2&28)))
	if int32(uint32(A)>>16) != q {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = c + bt
	ah = A & 65535
	ai = ah << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cQ
	dj = *(*float64)(unsafe.Add(a, uint32(ag+ai+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dj
Y:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	aH = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn9870(m, b+3120, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto C
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	bb = Fn10149(m, b+560, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != -1 {
		goto b
	}
	goto h
O:
	if aA == 0 {
		goto m
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	be = Fn10003(m, b+496)
	a = m.M
	if be != 0 {
		goto b
	}
	goto m
Q:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	n = bg
	goto R
n:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	Fn9162(m, b+3120, b+464, 277048, 3163416)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto S
T:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	Fn10157(m, b+912, b+416, 111680, 6201672)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	Fn9870(m, b+3120, b+400, b+384, b+368)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto o
U:
	o = Fn10049(m, a4, 72)
	a = m.M
	p = c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	cx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	Fn10109(m, o, af, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(o)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	cz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cB
	Fn9301(m, b+3120, b+272, b+256)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto o
V:
	if aG == 0 {
		goto p
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	br = Fn10003(m, b+208)
	a = m.M
	if br != 0 {
		goto b
	}
	goto p
W:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	q = bs
	goto X
q:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	Fn9162(m, b+3120, b+48, 268080, 3163560)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto Y
H:
	r = base.I32_trunc_sat_f64_u(dk)
	goto I
i:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	Fn9162(m, b+3120, b+192, 268080, 3163632)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto K
L:
	t = base.I32_trunc_sat_f64_u(dm)
	goto M
j:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	Fn9162(m, b+3120, b+128, 245008, 3163704)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, d, k, e, aa, g, f, ab, o, h, ac, p int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, q, r, aT, s, t, aU int32
	var aV, aW, aX, aY, aZ int32
	var c, a0, a1, u, a2, a3, a4, v, w, a5, a6, a7, a8, a9, ba, bb int64
	var bc, x, bd, be, bf, bg, bh, y, bi, bj, bk, bl, bm, z, bn, bo int64
	var bp, bq, br, A, bs, bt, bu, bv, bw, B, bx, by, bz, bA, bB, C int64
	var bC, bD, bE, bF, bG, D, bH, bI, bJ, bK, bL, E, bM, bN, bO, bP int64
	var bQ, F, bR, bS, bT, bU, bV, G, bW, bX, bY, bZ, b0, H, b1, b2 int64
	var b3, b4, b5, I, b6, b7, b8, b9, ca, J, cb, cc, cd, ce, cf, K int64
	var cg, ch, ci, cj, ck, L, cl, cm, cn, co, cp, N, cq, cr, cs, ct int64
	var cu, O, cv, cw, cx, cy, cz, P, cA, cB, cC, Q, i, cD, R, j int64
	var cE, S, T, cF, cG, l, cH, cI, cJ, n, cK, cL, cM, U, V int64
	var cN, cO, cP, cQ, cR, cS, cT, cU float64
	W = m.G0
	b = W - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+1232)) < 131073 {
		goto b
	}
	Fn8678(m, b+1232)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	c = 0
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
	Z = 0
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	k = 6
	e = Fn10114(m, l1, k)
	a = m.M
	aa = Fn10113(m, d+3021, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + g
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(aa)
	Fn10056(m, e)
	a = m.M
	ab = Fn10113(m, d+3038, Z)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(f)+88)) = base.F64_convert_i32_u(ab)
	Fn10056(m, e)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a1
	o = 2
	Fn9120(m, b+1200, o)
	a = m.M
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	h = g + base.I32_trunc_sat_f64_u(cN)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ac)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if p != 0 {
		goto d
	}
	ad = Fn10115(m, 444528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ad)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	Fn9394(m, b+848, b+784, 2261832, b+768)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	Fn9304(m, b+848, b+752, b+736, b+720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, d+3028, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 0 {
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	Fn9166(m, b+1216, b+704, 98856, b+688, 3817032, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn10113(m, d+3034, 0)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aj)
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	Fn9166(m, b+848, b+672, 98424, b+656, 3818040, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bh
	al = Fn10113(m, d+3029, e)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(al)
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	Fn9166(m, b+848, b+640, 99384, b+624, 3818256, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bm
	an = Fn10113(m, d+3037, 0)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(an)
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	Fn9166(m, b+848, b+608, 99584, b+592, 3818472, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = br
	ap = Fn10113(m, d+3026, 0)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ap)
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	Fn9166(m, b+848, b+576, 98472, b+560, 3819408, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bw
	ar = Fn10113(m, d+3024, e)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(ar)
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	Fn9166(m, b+848, b+544, 98352, b+528, 3820776, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bB
	at = Fn10113(m, d+3025, e)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(at)
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	Fn9166(m, b+848, b+512, 98400, b+496, 3822144, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bG
	av = Fn10113(m, d+3022, e)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(av)
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	Fn9166(m, b+848, b+480, 98496, b+464, 3823800, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bL
	ax = Fn10113(m, d+3020, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ax)
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	Fn9166(m, b+848, b+448, 99488, b+432, 3825600, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bQ
	az = Fn10113(m, d+3032, 0)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(az)
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	Fn9166(m, b+848, b+416, 105536, b+400, 3826104, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bV
	aB = Fn10113(m, d+3030, e)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aB)
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	Fn9166(m, b+848, b+384, 99408, b+368, 3826320, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b0
	aD = Fn10113(m, d+3036, 0)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aD)
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	Fn9166(m, b+848, b+352, 107288, b+336, 3827256, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b5
	aF = Fn10113(m, d+3035, 0)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aF)
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn9166(m, b+848, b+320, 98600, b+304, 3828120, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ca
	aH = Fn10113(m, d+3031, e)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aH)
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	Fn9166(m, b+848, b+288, 99360, b+272, 3828336, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cf
	aJ = Fn10113(m, d+3033, 0)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aJ)
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn9166(m, b+848, b+256, 107248, b+240, 3829560, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ck
	aL = Fn10113(m, d+3039, e)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aL)
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	Fn9166(m, b+848, b+224, 99680, b+208, 3831288, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cp
	aN = Fn10113(m, d+3040, 0)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aN)
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn9166(m, b+848, b+192, 107264, b+176, 3832296, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cu
	aP = Fn10113(m, d+3023, 0)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aP)
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn9166(m, b+848, b+160, 98376, b+144, 3832944, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cz
	aR = Fn10113(m, d+3019, 0)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aR)
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn9166(m, b+848, b+128, 107304, b+112, 3833592, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(q)
	r = g + q
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+576)))
	cO = *(*float64)(unsafe.Add(a, uint32(r)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cO
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	Fn9881(m, b+880, b+96, b+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(s)
	t = g + s
	R = int64(*(*uint8)(unsafe.Add(a, uint32(t)+2000)))
	cP = *(*float64)(unsafe.Add(a, uint32(t)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	Fn9881(m, b+848, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	S = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cQ
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	T = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if T == 0 {
		goto c
	}
	if T != 7 {
		goto h
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(cR) == 0 {
		goto c
	}
h:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cG
	Fn10157(m, b+848, b+32, 103800, 3833664)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	cH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cH
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = cS
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	Fn10157(m, b+848, b+16, 104192, 3833736)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cK
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cT
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn10157(m, b+848, b, 107328, 3833808)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+848))
	U = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cU
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 3280
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(p)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, al, am, h, c, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var i, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, l, t, e, aI int32
	var aJ, u, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, n, v, f, aU int32
	var aV, w, aW, aX, aY, j, k, x, y, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, o, z, g, a8, a9, A, ba, bb, bc int32
	var d, B, bd, C, be, bf, bg, bh, bi, D, bj, E, bk, bl, bm, bn int64
	var bo, bp, bq, br, F, bs, G, bt, bu, bv, bw, bx, by, bz, H, I int64
	var bA, J, bB, bC, bD, bE, K, bF, bG, bH, L, bI, N, bJ, bK, O int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, P, bU, bV, bW, bX, Q, bY int64
	var bZ, b0, R, b1, p, b2, b3, S, b4, b5, b6, b7, b8, T, b9, ca int64
	var cb, cc, cd, U, ce, cf, cg, ch, ci, V, cj, ck, W, cl, X, cm int64
	var cn, Y, co, cp, cq, cr, cs, ct, cu, cv, cw, Z int64
	var q, cx, aa, ab, cy, cz, ac, cA, cB, cC, ad, cD, r, ae, cE, cF float64
	var cG, cH, cI, cJ, cK, cL, cM, cN, af, ag, cO, cP, cQ, cR, cS, cT float64
	var cU, cV, cW, s, ah, cX, cY, cZ, c0, c1, c2, c3, c4, c5, ai, aj float64
	var c6 float64
	ak = m.G0
	b = ak - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+1056)) < 131073 {
		goto d
	}
	Fn8678(m, b+1056)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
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
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	Fn10157(m, b+1008, b+672, 723208, 5523936)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(C+-1) {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto e
	}
f:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn10157(m, b+3104, b+576, 3152, 5524152)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	br = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	Fn10157(m, b+3104, b+560, 3152, 5524224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	G = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bt != 1 {
		goto g
	}
	if G != 1 {
		goto g
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+976))
	i = base.F64_lt(cD, ad)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	r = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	ae = float64(0)
	if base.F64_gt(r, ae)|base.F64_lt(r, ae) != 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	Fn10157(m, b+1040, b+512, 710344, 5524296)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if ay != 72 {
		goto m
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	az = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(cE))+12))
	if az == 0 {
		goto n
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	Fn10157(m, b+3104, b+320, 111680, 5524368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	bB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	Fn10157(m, b+3104, b+304, 3152, 5524440)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	Fn10157(m, b+912, b+288, 3152, 5524512)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cJ
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+912))
	Fn10157(m, b+3104, b+272, 723208, 5524584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+40))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	Fn10157(m, b+848, b+256, 721672, 5524656)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(N+-1) {
		goto o
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = float64(0)
	l = base.F64_gt(af, ag) | base.F64_lt(af, ag) ^ 1
h:
	t = 7
	Fn9120(m, b+832, t)
	a = m.M
	cO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = h + base.I32_trunc_sat_f64_u(cO)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bH)
	aJ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cG
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cI
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cK
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cL
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = cM
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if u != 0 {
		goto p
	}
	aK = Fn10115(m, 747864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aK)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	Fn9394(m, b+3104, b+224, 2492016, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	Fn9870(m, b+3104, b+192, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 3120
	return
a:
	return
e:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	Fn10157(m, b+3104, b+640, 3152, 5524008)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	Fn10157(m, b+3104, b+624, 3152, 5524080)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	E = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ac
	bk = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bk != 1 {
		goto i
	}
	if E != 1 {
		goto i
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+976))
	i = base.F64_le(cA, ac)
	goto b
l:
	if C == 0 {
		goto f
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	ao = Fn10003(m, b+656)
	a = m.M
	if ao == 0 {
		goto f
	}
	goto e
i:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	ar = Fn10149(m, b+608, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = base.B2i32(ar < 1)
	goto b
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	av = Fn10149(m, b+544, b+528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = base.B2i32(av == -1)
	goto b
m:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn10157(m, b+832, b+496, 111680, 6294120)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cY
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ce
	Fn10157(m, b+3104, b+480, 3152, 6294192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ch
	Fn10157(m, b+3104, b+464, 3152, 6294264)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c2
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	Fn10157(m, b+3104, b+448, 723208, 6294336)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	c4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c4
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	c5 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	cl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cl
	Fn10157(m, b+768, b+432, 721672, 6294408)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(X+-1) {
		goto r
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aj = float64(0)
	o = base.F64_gt(ai, aj) | base.F64_lt(ai, aj) ^ 1
j:
	z = 7
	Fn9120(m, b+752, z)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	g = h + base.I32_trunc_sat_f64_u(c6)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(a1)
	a8 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ck)
	a9 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cZ
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = c0
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = c1
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = c3
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = c5
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if A != 0 {
		goto s
	}
	ba = Fn10115(m, 906272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ba)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	Fn9394(m, b+3104, b+400, 5525016, b+384)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
t:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cw
	Fn9870(m, b+1024, b+368, b+352, b+336)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
n:
	cP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cP
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	Fn10157(m, b+944, b+144, 3152, 5524728)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Fn10157(m, b+928, b+128, 3152, 5524800)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+928))
	Fn10157(m, b+3104, b+112, 723208, 5524872)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cV
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cW = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	Fn10157(m, b+3104, b+96, 721672, 5524944)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	p = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = s
	if 1 < uint64(p+-1) {
		goto u
	}
	ah = float64(0)
	n = base.F64_gt(s, ah) | base.F64_lt(s, ah) ^ 1
k:
	v = 7
	Fn9120(m, b+864, v)
	a = m.M
	cX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	f = h + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aN)
	aU = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(b0)
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cQ
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cR
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cT
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cU
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = cW
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if w != 0 {
		goto v
	}
	aW = Fn10115(m, 747936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aW)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	Fn9394(m, b+3104, b+64, 2492088, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
w:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	j = Fn10049(m, aY, 72)
	a = m.M
	k = h + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn10109(m, j, y, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(j)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	Fn9301(m, b+3104, b+x, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
o:
	if base.B2i32(N == 0) != 0 {
		l = 1
		goto h
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	aH = Fn10003(m, b+240)
	a = m.M
	l = base.B2i32(aH == 0)
	goto h
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto q
u:
	if base.B2i32(p == 0) != 0 {
		n = 1
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	aT = Fn10003(m, b+80)
	a = m.M
	n = base.B2i32(aT == 0)
	goto k
v:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(w)
	goto w
r:
	if base.B2i32(X == 0) != 0 {
		o = 1
		goto j
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	a7 = Fn10003(m, b+416)
	a = m.M
	o = base.B2i32(a7 == 0)
	goto j
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto t
}
func Fn4710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, al, am, h, c, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var i, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, l, t, e, aI int32
	var aJ, u, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, n, v, f, aU int32
	var aV, w, aW, aX, aY, j, k, x, y, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, o, z, g, a8, a9, A, ba, bb, bc int32
	var d, B, bd, C, be, bf, bg, bh, bi, D, bj, E, bk, bl, bm, bn int64
	var bo, bp, bq, br, F, bs, G, bt, bu, bv, bw, bx, by, bz, H, I int64
	var bA, J, bB, bC, bD, bE, K, bF, bG, bH, L, bI, N, bJ, bK, O int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, P, bU, bV, bW, bX, Q, bY int64
	var bZ, b0, R, b1, p, b2, b3, S, b4, b5, b6, b7, b8, T, b9, ca int64
	var cb, cc, cd, U, ce, cf, cg, ch, ci, V, cj, ck, W, cl, X, cm int64
	var cn, Y, co, cp, cq, cr, cs, ct, cu, cv, cw, Z int64
	var q, cx, aa, ab, cy, cz, ac, cA, cB, cC, ad, cD, r, ae, cE, cF float64
	var cG, cH, cI, cJ, cK, cL, cM, cN, af, ag, cO, cP, cQ, cR, cS, cT float64
	var cU, cV, cW, s, ah, cX, cY, cZ, c0, c1, c2, c3, c4, c5, ai, aj float64
	var c6 float64
	ak = m.G0
	b = ak - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+1056)) < 131073 {
		goto d
	}
	Fn8678(m, b+1056)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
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
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bd
	Fn10157(m, b+1008, b+672, 723208, 5526384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(C+-1) {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto e
	}
f:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	Fn10157(m, b+3104, b+576, 3152, 5526600)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	br = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	Fn10157(m, b+3104, b+560, 3152, 5526672)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	G = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bt != 1 {
		goto g
	}
	if G != 1 {
		goto g
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+976))
	i = base.F64_gt(cD, ad)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	r = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	ae = float64(0)
	if base.F64_gt(r, ae)|base.F64_lt(r, ae) != 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	Fn10157(m, b+1040, b+512, 710344, 5526744)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if ay != 72 {
		goto m
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	az = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(cE))+12))
	if az == 0 {
		goto n
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	Fn10157(m, b+3104, b+320, 111680, 5526816)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	bB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	Fn10157(m, b+3104, b+304, 3152, 5526888)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	Fn10157(m, b+912, b+288, 3152, 5526960)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cJ
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+912))
	Fn10157(m, b+3104, b+272, 723208, 5527032)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+40))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	Fn10157(m, b+848, b+256, 721672, 5527104)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(N+-1) {
		goto o
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = float64(0)
	l = base.F64_gt(af, ag) | base.F64_lt(af, ag) ^ 1
h:
	t = 7
	Fn9120(m, b+832, t)
	a = m.M
	cO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = h + base.I32_trunc_sat_f64_u(cO)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bH)
	aJ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cG
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cI
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cK
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cL
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = cM
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if u != 0 {
		goto p
	}
	aK = Fn10115(m, 748048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aK)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	Fn9394(m, b+3104, b+224, 2492160, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	Fn9870(m, b+3104, b+192, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 3120
	return
a:
	return
e:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	Fn10157(m, b+3104, b+640, 3152, 5526456)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	Fn10157(m, b+3104, b+624, 3152, 5526528)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	E = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ac
	bk = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if bk != 1 {
		goto i
	}
	if E != 1 {
		goto i
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+976))
	i = base.F64_ge(cA, ac)
	goto b
l:
	if C == 0 {
		goto f
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	ao = Fn10003(m, b+656)
	a = m.M
	if ao == 0 {
		goto f
	}
	goto e
i:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	ar = Fn10149(m, b+608, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = base.B2i32(uint32(ar) < 2)
	goto b
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	av = Fn10149(m, b+544, b+528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = base.B2i32(av == 1)
	goto b
m:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn10157(m, b+832, b+496, 111680, 6294552)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cY
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ce
	Fn10157(m, b+3104, b+480, 3152, 6294624)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ch
	Fn10157(m, b+3104, b+464, 3152, 6294696)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	c2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c2
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	Fn10157(m, b+3104, b+448, 723208, 6294768)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	c4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c4
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	c5 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	cl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cl
	Fn10157(m, b+768, b+432, 721672, 6294840)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(X+-1) {
		goto r
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aj = float64(0)
	o = base.F64_gt(ai, aj) | base.F64_lt(ai, aj) ^ 1
j:
	z = 7
	Fn9120(m, b+752, z)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	g = h + base.I32_trunc_sat_f64_u(c6)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(a1)
	a8 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ck)
	a9 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cZ
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = c0
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = c1
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = c3
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = c5
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if A != 0 {
		goto s
	}
	ba = Fn10115(m, 906344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ba)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	Fn9394(m, b+3104, b+400, 5527464, b+384)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
t:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cw
	Fn9870(m, b+1024, b+368, b+352, b+336)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
n:
	cP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cP
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = P
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	Fn10157(m, b+944, b+144, 3152, 5527176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Fn10157(m, b+928, b+128, 3152, 5527248)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+928))
	Fn10157(m, b+3104, b+112, 723208, 5527320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cV
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	cW = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	Fn10157(m, b+3104, b+96, 721672, 5527392)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	p = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = s
	if 1 < uint64(p+-1) {
		goto u
	}
	ah = float64(0)
	n = base.F64_gt(s, ah) | base.F64_lt(s, ah) ^ 1
k:
	v = 7
	Fn9120(m, b+864, v)
	a = m.M
	cX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	f = h + base.I32_trunc_sat_f64_u(cX)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aN)
	aU = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(b0)
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cQ
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cR
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cT
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cU
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = cW
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	if w != 0 {
		goto v
	}
	aW = Fn10115(m, 748120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aW)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	Fn9394(m, b+3104, b+64, 2492232, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
w:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	j = Fn10049(m, aY, 72)
	a = m.M
	k = h + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn10109(m, j, y, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(j)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	Fn9301(m, b+3104, b+x, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
o:
	if base.B2i32(N == 0) != 0 {
		l = 1
		goto h
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	aH = Fn10003(m, b+240)
	a = m.M
	l = base.B2i32(aH == 0)
	goto h
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto q
u:
	if base.B2i32(p == 0) != 0 {
		n = 1
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	aT = Fn10003(m, b+80)
	a = m.M
	n = base.B2i32(aT == 0)
	goto k
v:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(w)
	goto w
r:
	if base.B2i32(X == 0) != 0 {
		o = 1
		goto j
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	a7 = Fn10003(m, b+416)
	a = m.M
	o = base.B2i32(a7 == 0)
	goto j
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(A)
	goto t
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var ap, a, aq, ar, as, at, i, A, r, d, B, au, av, C, aw, s int32
	var ax, ay, az, D, aA, aB, aC, aD, aE, aF, aG, aH, aI, j, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var c, bd, be, E, bf, bg, bh, bi, e, bj, bk, bl, bm, f, F, G int64
	var bn, bo, bp, bq, br, bs, bt, H, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, I, J, K, bD, L, bE, k, N, bF, bG, O, P, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, Q, R, bT, bU, bV, bW, S int64
	var T, U, V, W, X, l, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, Y, Z, cc, cd, aa, ce, cf, cg, ch, ab, ac int64
	var ci, cj, ad, ck, cl, n, o, g, cm, cn, ae, af, t, ag, p, co int64
	var cp, ah, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var ai, aj, cE, cF, cG, cH, cI, cJ, cK, cL, ak, al, u, v, cM, cN int64
	var cO, cP int64
	var cQ, cR, am, an, cS, cT, cU, cV, w, cW, x, ao, cX, y, q, h float64
	var cY, z, cZ float64
	ap = m.G0
	a = ap - 3232
	m.G0 = a
	if 33030144 <= uint32(a+1168) {
		goto k
	}
	aq = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aq-(a+1168)) < 131073 {
		goto k
	}
	Fn8678(m, a+1168)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	bd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	E = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1128)))
	if E == 72 {
		goto s
	}
	bf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bg
	Fn9115(m, a+1104, a+832)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bi
	Fn10116(m, a+816)
	b = m.M
s:
	at = 0
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	cQ = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	A = base.I32_trunc_sat_f64_u(cQ)
	r = i + A
	d = at
l:
	if E != 72 {
		goto t
	}
	B = *(*int32)(unsafe.Add(b, uint32(r)))
	if B <= d {
		goto c
	}
	if uint32(B) <= uint32(d) {
		goto d
	}
	au = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(au) <= uint32(d) {
		goto d
	}
	av = *(*int32)(unsafe.Add(b, uint32(r)+4))
	e = *(*int64)(unsafe.Add(b, uint32(i+av+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = e
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = K
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bD
	if base.I32_wrap_i64(K) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(A)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	bE = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bE
	Fn9424(m, a+1072, a+672, d)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
v:
	j = d + 1
f:
	k = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = k
	N = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = k
	if k == 0 {
		goto m
	}
	if k != 7 {
		goto w
	}
	cV = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto m
	}
w:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bG
	Fn10157(m, a+3216, a+656, 139696, 5416512)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = O
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bI
	Fn10157(m, a+1008, a+640, 708576, 5416584)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bM
	Fn10157(m, a+992, a+624, 707416, 5416656)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bQ
	Fn5836(m, a+976, a, a+608, a+592)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bS
	Fn10157(m, a+3216, a+576, 705696, 5416728)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = Q
	bT = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bU
	Fn9887(m, a+3216, a+560, a+544)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bW
	Fn10157(m, a+3216, a+528, 214592, 5416800)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = S
	Fn10157(m, a+3216, a+512, 127048, 5416872)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = U
	Fn10157(m, a+3216, a+496, 97528, 5416944)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = W
	l = 7
	w = float64(0)
	aS = Fn10129(m, a+480, 98232, 14)
	b = m.M
	if aS == 0 {
		g = l
		h = w
		goto b
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bY
	Fn10157(m, a+944, a+464, 214592, 5417016)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b0
	Fn10157(m, a+928, a+448, 127048, 5417088)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b2
	Fn10157(m, a+3216, a+432, 132024, 5417160)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b3
	cW = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = cW
	b4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b5
	Fn10157(m, a+896, a+416, 455032, 5417232)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b9
	Fn5657(m, a+960, l1, a+400, a+384)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cb
	Fn10157(m, a+3216, a+368, 667648, 5417304)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Y
	cc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cd
	Fn9881(m, a+848, a+352, a+336)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(aa+-1) {
		goto x
	}
	x = float64(0)
	ao = *(*float64)(unsafe.Add(b, uint32(a)+848))
	if base.F64_gt(ao, x)|base.F64_lt(ao, x) == 1 {
		goto n
	}
	g = l
	h = x
b:
	if g != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto z
	}
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = h
	p = g
	z = h
A:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cp
	a6 = Fn10129(m, a+208, 439712, 8)
	b = m.M
	if a6 == 0 {
		goto g
	}
	if p == 0 {
		goto g
	}
	if p != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto g
	}
B:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if ah == 0 {
		goto C
	}
	if ah != 7 {
		goto o
	}
	cZ = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.I32_trunc_sat_f64_u(cZ) != 0 {
		goto o
	}
C:
	cq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ct
	Fn5849(m, a+1136, l1, a+192, a+176)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
o:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = z
	cy = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cD
	Fn9886(m, a+3216, a+160, a+144)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aj
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aj
	Fn5828(m, a+3216, l1, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		d = j
		goto l
	}
a:
	return
D:
	Fn10017(m, 42, 96968)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = J
	goto e
c:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if bp != 0 {
		goto E
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.I32_trunc_sat_f64_u(cS) == 0 {
		goto F
	}
E:
	Fn10117(m)
	b = m.M
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = br
	Fn9116(m, a+3216, a+768)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
F:
	aC = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if aC != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cT = *(*float64)(unsafe.Add(b, uint32(l3)))
	aD = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(cT))))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(aD)
H:
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 0
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = H
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if bu != H {
		goto I
	}
	cU = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	if base.F64_gt(cU, float64(0)) != 0 {
		goto p
	}
q:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(l0))) = I
	m.G0 = a + 3232
	return
t:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bk
	Fn9207(m, a+3216, a+800)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bm
	cR = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	s = i + base.I32_trunc_sat_f64_u(cR)
	ax = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(ax) < 3 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(ay) <= 2 {
		goto h
	}
	az = *(*int32)(unsafe.Add(b, uint32(s)+4))
	f = *(*int64)(unsafe.Add(b, uint32(i+az)+16))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f
i:
	G = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if 1 < uint64(G+-1) {
		goto K
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+864))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		j = d
		goto f
	}
	goto c
u:
	if e&4398046511104 != 0 {
		C = a + 3216
		*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
h:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = F
	goto i
J:
	if f&4398046511104 != 0 {
		D = a + 864
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
K:
	if G == 0 {
		j = d
		goto f
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bo
	aA = Fn10003(m, a+784)
	b = m.M
	if aA == 0 {
		j = d
		goto f
	}
	goto c
G:
	bs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bt
	Fn9872(m, a+1120, a+752)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto H
p:
	bz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bC
	Fn1925(m, a+3216, l1, a+704, a+688)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
I:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = by
	aF = Fn10149(m, a+736, a+720)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 1 {
		goto q
	}
	goto p
m:
	goto D
n:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ch
	Fn10157(m, a+3216, a+304, 220952, 5417376)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ab
	ci = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cj
	Fn9881(m, a+1152, a+288, a+272)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if ad == 0 {
		goto j
	}
	if ad != 7 {
		goto L
	}
	cX = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		goto j
	}
L:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cl
	Fn10157(m, a+912, a+256, 703000, 5417448)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if n == 0 {
		goto j
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if n != 7 {
		o = n
		q = y
		goto r
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		o = n
		q = y
		goto r
	}
j:
	o = 7
	q = float64(0)
r:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = q
	g = o
	h = q
	goto b
x:
	if aa == 0 {
		g = l
		h = w
		goto b
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cf
	a0 = Fn10003(m, a+320)
	b = m.M
	if a0 == 0 {
		g = l
		h = w
		goto b
	}
	goto n
z:
	cm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cn
	Fn10157(m, a+3216, a+240, 455032, 5417520)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ae
	Fn10157(m, a+3216, a+224, 703000, 5417592)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = t
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = t
	cY = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	p = t
	z = cY
	goto A
g:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	Fn10157(m, a+3216, a+48, 435256, 5427456)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a))) = cP
	Fn9870(m, a+3216, a+32, a+16, a)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = j
	goto l
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, w, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, x, aY, aZ, a0, y, a1, a2, a3, a4 int32
	var h, a5, a6, i, a7, d, a8, a9, ba, z, bb, bc, bd, A, be, bf int32
	var bg, B, bh, bi, bj, C, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var c, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, D, E, F, G, H int64
	var I, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, j, bP, bQ, bR int64
	var bS, bT, bU, J, K, L, N, O, P, bV, bW, Q, bX, bY, bZ, b0 int64
	var k, l, b1, b2, b3, R, S, b4, b5, T, U, b6, b7, b8, b9, V int64
	var W, X, ca, cb, cc, cd, Y, Z, aa, ce, cf, f, cg, ch, ab, ac int64
	var ad, ci, ae, cj, ck, af, ag, cl, cm, ah, ai, cn, co, aj, ak, cp int64
	var cq, al, cr, cs, ct, cu, n, o, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, am, an, cE, cF, cG, cH, ao, ap, aq, cI, cJ, cK, cL, cM, ar int64
	var as, at, g, au, av, aw, cN, cO, cP, cQ int64
	var cR, cS, p, q, r, ax, ay, az, aA, s, aB, aC, t, e, cT, u float64
	var v float64
	aD = m.G0
	b = aD - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+1248)) < 131073 {
		goto g
	}
	Fn8678(m, b+1248)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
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
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	Fn10157(m, b+1216, b+864, 455032, 5390088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bx
	Fn10157(m, b+1200, b+848, 594824, 5390160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	Fn10157(m, b+1184, b+832, 640784, 5390232)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bD
	Fn10157(m, b+3344, b+816, 214592, 5390304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	Fn10157(m, b+3344, b+800, 127048, 5390376)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	Fn10157(m, b+3344, b+784, 97528, 5390448)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	aM = Fn10129(m, b+768, 98232, 14)
	a = m.M
	if aM == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aN + l1
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bE
	cR = *(*float64)(unsafe.Add(a, uint32(w)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cR
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bG
	Fn10157(m, b+1120, b+752, 214592, 5392824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	Fn10157(m, b+1104, b+736, 127048, 5392896)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	Fn10157(m, b+1088, b+720, 132024, 5392968)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	Fn10157(m, b+1056, b+704, 455032, 5393040)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	Fn9876(m, b+1168, b+688, b+672, b+656, b+640)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	Fn10157(m, b+1136, b+624, 705336, 5393112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bW
	Fn9870(m, b+1024, b+608, b+592, b+576)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if Q == 0 {
		goto e
	}
	if Q != 7 {
		goto p
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(cS) == 0 {
		goto e
	}
p:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	Fn7438(m, b+3344, l1, b+560, b+544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if k == 0 {
		goto q
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if k != 7 {
		l = k
		q = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		l = k
		q = p
		goto h
	}
q:
	l = 195
	q = float64(621512)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = q
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l
c:
	m.G0 = b + 3360
	return
a:
	return
e:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	Fn10157(m, b+3344, b+528, 103928, 5399592)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	Fn9881(m, b+992, b+512, b+496)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(T+-1) {
		goto r
	}
	r = float64(0)
	ax = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_gt(ax, r)|base.F64_lt(ax, r) == 1 {
		goto i
	}
	t = r
j:
	e = t
	f = 7
	h = 0
d:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	Fn10157(m, b+3344, b+368, 455032, 5399952)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	Fn10157(m, b+3344, b+352, 704848, 5400024)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	i = base.I32_wrap_i64(ad)
	if i|128 != 195 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	d = a7 + base.I32_trunc_sat_f64_u(cT)
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a8 + -3 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 3:
		goto u
	case 7:
		goto v
	}
b:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	Fn10157(m, b+3344, b+144, 455032, 5400096)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn10157(m, b+1152, b+128, 704848, 5400168)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	Fn10157(m, b+3344, b+112, 455032, 5400240)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn10157(m, b+3344, b+96, 704848, 5400312)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cI
	if aq&4294967167 != 67 {
		goto w
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cK
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4694308338660278272
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4681425292198150144
	Fn10143(m, b+1072, 3, b+880)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	au = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9118(m, b+3344, b+64, b+48, b+32, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b))) = cQ
	Fn10015(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	Fn10157(m, b+3344, b+464, 214592, 5399736)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	Fn7432(m, b+3344, b+448)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(X+-1) {
		goto x
	}
	y = 1
	az = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != y {
		goto f
	}
	e = float64(637464)
	f = 195
	h = y
	goto d
r:
	ay = float64(0)
	U = 7
	x = 0
	if T == 0 {
		e = ay
		f = U
		h = x
		goto d
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	aY = Fn10003(m, b+480)
	a = m.M
	if aY == 0 {
		e = ay
		f = U
		h = x
		goto d
	}
	goto i
l:
	t = float64(0)
	goto j
m:
	e = aC
	f = 195
	h = 1
	goto d
f:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cd
	Fn10157(m, b+3344, b+416, 214592, 5399880)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn7433(m, b+3344, b+400)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(aa+-1) {
		goto y
	}
	s = float64(0)
	aB = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if base.F64_gt(aB, s)|base.F64_lt(aB, s) != 1 {
		t = s
		goto j
	}
z:
	aC = float64(682288)
	goto m
x:
	if X == 0 {
		goto f
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	a1 = Fn10003(m, b+432)
	a = m.M
	if a1 == 0 {
		goto f
	}
	aC = float64(637464)
	goto m
y:
	if aa == 0 {
		goto l
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cf
	a4 = Fn10003(m, b+384)
	a = m.M
	if a4 == 0 {
		goto l
	}
	goto z
n:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	goto c
A:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cz
	Fn7438(m, b+1184, l1, b+208, b+192)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto n
s:
	if i != 195 {
		goto B
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bi
C:
	if C != 97 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ak
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cq
	al = 4688501749034516480
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	bk = Fn10130(m, b+336, b+320)
	a = m.M
	if bk == 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	Fn7438(m, b+3344, l1, b+304, b+288)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if n == 0 {
		goto D
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if n != 7 {
		o = n
		v = u
		goto o
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		o = n
		v = u
		goto o
	}
D:
	o = 195
	v = float64(621512)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = v
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = o
	goto c
u:
	if i != 195 {
		goto E
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bf
F:
	if B != 115 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	aj = 4692730333315989504
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	bh = Fn10130(m, b+272, b+256)
	a = m.M
	if bh == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	goto c
t:
	if i != 195 {
		goto G
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bc
H:
	if A != 105 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ag
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cm
	ah = 4687790090133438464
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	be = Fn10130(m, b+240, b+224)
	a = m.M
	if be == 0 {
		goto b
	}
	if h|base.B2i32(base.I32_trunc_sat_f64_u(e) != 0) != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	goto n
v:
	if i != 195 {
		goto I
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = a9
J:
	if z != 97 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	af = 4694308201221324800
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	bb = Fn10130(m, b+176, b+160)
	a = m.M
	if bb == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
I:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = ba
	goto J
G:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bd
	goto H
E:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bg
	goto F
B:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bj
	goto C
w:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	Fn9072(m, b+3344, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, bl, b, ai, d, e, g, h, f, L, aj, bm, bn, N, c, B int32
	var bo, C, O, bp, ak, al, am, bq, br, bs, bt, bu, P, an, ao, bv int32
	var bw, bx, by, D, Q, R, ap, aq, i, j, ar, S, l, as, at, E int32
	var bz, F, T, bA, au, av, aw, bB, bC, bD, bE, ax, U, ay, az, z int32
	var V, G, aA, bF, bG, aB, aC, bH, bI, aD, W, X, A, aE, bJ, bK int32
	var aF, bL, aG, bM, aH, aI, p, q, r, s, t, n, aJ, bN, bO, bP int32
	var bQ, aK, aL, H, bR, I, Y, bS, aM, aN, aO, bT, bU, bV, bW, bX int32
	var bY, aP, aQ, aR, aS, aT, aU, bZ, b0, aV, aW, Z, aX, aY, b1, aa int32
	var b2, b3, b4, b5, b6, b7, b8 int32
	var k, b9, ca, cb, cc, aZ, a0, cd, ce, cf, cg, ch, ci, ab, cj, a1 int64
	var a2, ck, cl, cm, cn, co, cp, cq, cr, ac, ad, cs, a3, a4, a5, ct int64
	var cu, cv, cw, a6, cx, cy, cz, cA, cB, J, cC, cD, cE, cF, a7, a8 int64
	var cG, cH, cI, cJ, a9, ba, bb, bc, cK, cL, cM, cN, cO, cP, K, cQ int64
	var cR, cS int64
	var cT, cU, w, bd, ae, be, cV, cW, cX, x, bf, af, bg, u, cY, cZ float64
	var c0, c1, y, bh, ag, bi, v, bj, ah, bk, c2, c3 float64
	_, _, _ = bI, bJ, bP
	o = 0
	bl = m.G0
	b = bl - 2896
	m.G0 = b
	ai = -1
	d = o
	e = o
	g = o
	h = o
	f = o
	L = o
	aj = o
m:
	if ai == 1 {
		p = d
		q = e
		r = g
		s = h
		t = f
		n = L
		aJ = aj
		goto b
	}
	if 33030144 <= uint32(b+816) {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bm-(b+816)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = L
	Fn8678(m, b+816)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 == 7 {
		goto n
	}
	B = N
o:
	if B == 0 {
		C = N
		goto p
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = bo
p:
	if C == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[33])))
	if int32(uint32(O)>>16) != C {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	ak = c + bp
	al = O & 65535
	am = al << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ca
	cU = *(*float64)(unsafe.Add(a, uint32(ak+am+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = cU
q:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	Fn10157(m, b+768, b+368, 267608, 3369552)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cg
	Fn9881(m, b+800, b+352, b+336)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	ch = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	Fn9067(m, b+784, b+320)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bu == 4 {
		goto r
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	an = f
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
t:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(ao ^ -1)
	D = an
	Q = b + 768
e:
	x = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	ap = h
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
v:
	i = ap
	j = D
	u = base.F64_convert_i32_u(aq & 24)
w:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto f
	}
	l = g
	as = base.I32_trunc_sat_f64_s(u)
x:
	if as == 0 {
		aP = d
		aQ = e
		aR = l
		aS = i
		aT = j
		aU = c
		goto g
	}
	at = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co == 7 {
		goto y
	}
	E = at
z:
	if E == 0 {
		F = at
		goto A
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = bz
A:
	if F == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[34])))
	if int32(uint32(T)>>16) != F {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	au = c + bA
	av = T & 65535
	aw = av << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cp
	cZ = *(*float64)(unsafe.Add(a, uint32(au+aw+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = cZ
B:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn10157(m, b+584, b+240, 214544, 3369696)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cs
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = c0
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(a3) != 4 {
		goto C
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	a5 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9070(m, b+568, 7, b+208, b+192)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+568))
	z = d
	v = c1
D:
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	G = e
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
F:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(aA | 16)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	Fn9870(m, b+520, b+176, b+160, b+144)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	aB = *(*int32)(unsafe.Add(a, _consts[35]))
	aC = aB + 1
	*(*int32)(unsafe.Add(a, _consts[35])) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = bG
	bH = *(*int32)(unsafe.Add(a, _consts[36]))
	if aB < bH {
		aG = aC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	bI = 0
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	if aD <= W {
		aE = W
		goto G
	}
	X = W
H:
	if X != 0 {
		goto I
	}
	A = 8
J:
	if A < aD {
		X = A
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = A
	aE = A
G:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[37]))
	aF = Fn8674(m, bK, aE*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = aF
	if aF != 0 {
		goto K
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = b + 2896
	return
j:
	goto L
a:
	b0 = int32(m.ExcTag)
	cS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b0 == 0 {
		goto M
	}
	m.ExcPending = 1
N:
	return
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = aU
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9881(m, l0, b+32, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto j
b:
	if aJ != 0 {
		goto O
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = n
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn9881(m, b+504, b+128, b+112)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = 2
	bO = *(*int32)(unsafe.Add(a, _consts[35]))
	aK = bO
P:
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = aK + -1
	c2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG == 7 {
		goto Q
	}
	H = aL
R:
	if H == 0 {
		I = aL
		goto S
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(n+H)+6)))
	I = bR
S:
	if I == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n+I<<2&28)+uint32(_consts[38])))
	if int32(uint32(Y)>>16) != I {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+H)+12))
	aM = n + bS
	aN = Y & 65535
	aO = aN << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	c3 = *(*float64)(unsafe.Add(a, uint32(aM+aO+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = c3
T:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	Fn10157(m, b+440, b+80, 214584, 3369840)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	cK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	Fn9881(m, b+424, b+64, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bW != 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = n
	cM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn10015(m, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	B = base.I32_trunc_sat_f64_u(cT)
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	Fn9162(m, b+696, b+384, 268136, 3369480)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cV = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Fn9010(m, b+664, 1, float64(0), cV)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cW = *(*float64)(unsafe.Add(a, uint32(b)+664))
	Fn9010(m, b+680, 1, cW, float64(1))
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	cj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cj
	if base.I32_wrap_i64(ab) != 4 {
		goto V
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	a2 = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	Fn9070(m, b+648, 6, b+288, b+272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+648))
	i = h
	j = f
	u = cX
	goto w
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		P = 0
		goto W
	}
	bd = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), bd)), w)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto X
	}
	be = ae
Y:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
W:
	an = P
	ao = P
	goto t
X:
	be = base.F64_add(ae, bd)
	goto Y
V:
	if ab == 1 {
		D = f
		Q = b + 768
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	Fn9067(m, b+616, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	D = f
	Q = b + 616
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		R = 0
		goto Z
	}
	bf = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), bf)), x)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aa
	}
	bg = af
ab:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
Z:
	ap = R
	aq = R
	goto v
aa:
	bg = base.F64_add(af, bf)
	goto ab
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	if base.F64_lt(u, float64(0)) != 0 {
		goto ac
	}
	ar = 2147483647
ad:
	if base.F64_ne(u, u) != 0 {
		goto ae
	}
	S = ar
af:
	l = S
	as = S
	goto x
ac:
	ar = -2147483648
	goto ad
ae:
	S = 0
	goto af
y:
	E = base.I32_trunc_sat_f64_u(cY)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	Fn9162(m, b+600, b+256, 268136, 3369624)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto B
C:
	if a3 != 1 {
		goto ag
	}
	ax = b + 800
ah:
	y = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	ay = d
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aj:
	z = ay
	v = base.F64_convert_i32_s(az | 8)
	goto D
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	cv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	Fn9067(m, b+536, b+224)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = b + 536
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		U = 0
		goto ak
	}
	bh = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), bh)), y)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto al
	}
	bi = ag
am:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
ak:
	ay = U
	az = U
	goto aj
al:
	bi = base.F64_add(ag, bh)
	goto am
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = c
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		V = 0
		goto an
	}
	bj = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), bj)), v)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto ao
	}
	bk = ah
ap:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
an:
	G = V
	aA = V
	goto F
ao:
	bk = base.F64_add(ah, bj)
	goto ap
i:
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	aH = bM + aG*164 + -164
	aI = b + 404
	if aI == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	p = z
	q = G
	r = l
	s = i
	t = j
	n = c
	aJ = 0
	goto b
K:
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	aG = bL
	goto i
I:
	A = X << 1
	goto J
aq:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[35]))
	a7 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = 1
	aK = bQ
	goto P
Q:
	H = base.I32_trunc_sat_f64_u(c2)
	goto R
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2876)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2884)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2888)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2892)) = n
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	Fn9162(m, b+456, b+96, 268136, 3369768)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto T
U:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bY != 2 {
		aP = p
		aQ = q
		aR = r
		aS = s
		aT = t
		aU = n
		goto g
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto j
M:
	aV = int32(cS)
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = b + 404
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aY == 0 {
		goto l
	}
	if aX == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b1 == aX {
		goto ar
	}
	aa = 0
as:
	if aa != 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+2892))
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+2888))
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+2884))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+2880))
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+2876))
		b7 = *(*int32)(unsafe.Add(a, uint32(b)+2872))
		ai = aa
		d = b6
		e = b7
		g = b5
		h = b4
		f = b3
		L = b2
		aj = aW
		goto m
	}
	Fn66(m, Z, aW)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aa = aY
	goto as
}
func Fn8152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aP, b, aQ, aR, aS, d, N, aT, p, O, t, aU, aV, aW, aX, aY int32
	var aZ, u, a0, a1, a2, a3, a4, a5, a6, P, y, v, z, a7, Q, A int32
	var w, g, a8, a9, ba, R, B, bb, bc, bd, be, bf, bg, C, bh, bi int32
	var n, bj, e, S, T, bk, D, bl, U, V, W, h, X, E, bm, bn int32
	var bo, Y, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, Z, bE, F, G, aa, H, f, ab, bF, bG, ac, bH, bI, bJ, bK int32
	var ad, ae, bL, bM, bN, q, x, bO, bP, bQ, af int32
	var c, ag, bR, bS, bT, bU, bV, bW, bX, ah, bY, bZ, b0, b1, i, ai int64
	var aj, b2, b3, b4, b5, b6, b7, ak, b8, b9, ca, cb, cc, cd, r, al int64
	var ce, cf, cg, ch, j, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, am, I, cw, an, cx, cy, ao, ap, cz, cA, aq, cB, J int64
	var cC, cD, cE, K, cF, cG, cH, cI, cJ, cK, cL, cM, L, ar, as, o int64
	var at, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, au, av, aw, c7, c8, c9, da, k, db, dc, l int64
	var ax, ay, dd, de, df, dg, dh, az, aA, di, aB, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var aC, dE, aD, aE, aF, aG, dF, dG, aH, dH, s, dI, dJ, dK, aI, dL float64
	var aJ, aK, aL, aM, dM, aN, aO float64
	_, _, _ = aW, a3, bw
	aP = m.G0
	b = aP - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aQ-(b+1008)) < 131073 {
		goto q
	}
	Fn8678(m, b+1008)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
q:
	c = 0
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
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	aS = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	N = d + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(N)+32)))
	aC = *(*float64)(unsafe.Add(a, uint32(N)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ag
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	Fn10157(m, b+944, b+672, 710072, 5591184)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bT
	Fn9120(m, b+976, 2)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bX
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+984)))
	if ah != 7 {
		u = 0
		goto f
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+976))
	p = base.I32_trunc_sat_f64_u(dE)
	O = d + p
	t = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if t == 0 {
		u = p
		goto f
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	aU = Fn9094(m, b+656)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		u = p
		goto f
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, _consts[41]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aY+t*24)+22)))
	if aZ == 0 {
		goto w
	}
	u = p
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b1
	Fn8826(m, b+960, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aD))))
	P = aS
	aE = aD
	y = u
	v = 65536
	z = a1
x:
	a7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if z == 0 {
		goto y
	}
	Q = d + y
	A = d + base.I32_trunc_sat_f64_u(aE)
	w = P
	g = 0
z:
	if v != 65536 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(a8) <= uint32(g) {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(a9) <= uint32(g) {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+ba+g<<3)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b3
C:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if v == bd {
		goto d
	}
	if ah != 7 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, _consts[42]))
	if be == a7 {
		goto d
	}
D:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b7
	Fn9434(m, b+784, b+624, b+608)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ak+-1) {
		goto E
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto d
	}
b:
	af = g + 1
	if af != z {
		w = w + 12
		g = af
		goto z
	}
y:
	m.G0 = b + 3056
	return
a:
	return
w:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, _consts[41]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5+t*24)+8))
	P = a6 + 8
	aE = aC
	y = p
	v = t
	z = a2
	goto x
g:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	goto h
A:
	B = d + w
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bb&4 == 0 {
		goto b
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if ai == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	bc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bc)
	goto C
B:
	if i&4398046511104 != 0 {
		R = b + 800
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
d:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	C = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if C == 72 {
		goto F
	}
	if C != 7 {
		goto G
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if y != base.I32_trunc_sat_f64_u(dF) {
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if v != bh {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+w)+8)))
	if bi&1 != 0 {
		goto c
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	n = b + 896
	bj = m.G0
	e = bj - 48
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = *(*float64)(unsafe.Add(a, uint32(b+528)))
	T = S + base.I32_trunc_sat_f64_u(dG)
	bk = *(*int32)(unsafe.Add(a, uint32(T)+12))
	D = S + bk
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if bl != 0 {
		goto H
	}
	U = D + g*20
	aH = *(*float64)(unsafe.Add(a, uint32(U)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(U)+17)))
	if r != 58 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	Fn10127(m, e+32, e)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = cf
r:
	m.G0 = e + 48
J:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	Fn10157(m, b+800, b+448, 721928, 5591256)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dL
	aq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	Fn10157(m, b+800, b+432, 473728, 5591328)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	cC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cC
	if 1 < uint64(J+-1) {
		goto K
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto b
	}
L:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	bw = base.B2i32(K != 1)
	if K != 1 {
		goto M
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cI
	Fn9290(m, b+800, b+368, b+352)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
N:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if L == 0 {
		goto s
	}
	if L != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto s
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aL
P:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	Fn10157(m, b+800, b+192, 473728, 5591400)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	aM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aM
	Z = 0
	aw = av & 4294967295
	if aw == 72 {
		F = Z
		goto Q
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	Fn9115(m, b+864, b+176)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	Fn10116(m, b+160)
	a = m.M
	dM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	F = base.I32_trunc_sat_f64_u(dM)
Q:
	G = d + F
	aa = base.I32_trunc_sat_f64_u(aM)
	H = d + aa
	f = Z
R:
	if aw != 72 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab <= f {
		goto i
	}
	if uint32(ab) <= uint32(f) {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bF) <= uint32(f) {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bG+f<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = di
	if base.I32_wrap_i64(aA) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aa)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	dj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dj
	Fn9424(m, b+800, b+96, f)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dl
U:
	q = b + 832
	x = f + 1
l:
	dm = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dn
	if K != 1 {
		goto V
	}
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	Fn9290(m, b+800, b+48, b+32)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dt
W:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dD
	Fn9887(m, b+800, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f = x
	goto R
E:
	if ak == 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	bg = Fn10003(m, b+592)
	a = m.M
	if bg == 0 {
		goto b
	}
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aI
	goto J
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cw
	if base.I32_wrap_i64(I) != 0 {
		ao = I
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(X)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cx
	Fn9424(m, b+880, b+544, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+888))
	ao = cy
X:
	dK = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ap = ao
	aI = dK
	goto t
m:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = am
	goto e
n:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ap = cv
	aI = dJ
	goto t
c:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	Fn9878(m, b+800, b+512, b+496)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto n
G:
	if C&-129 != 67 {
		goto c
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if cm != 1 {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	Fn9060(m, b+800, b+480, b+464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto n
F:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if ch != 1 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(s)
Y:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+992))
	X = base.I32_trunc_sat_f64_u(dI)
	E = d + X
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bm) <= uint32(h) {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bn) <= uint32(h) {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bo+h<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	goto e
H:
	V = g << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(D+g+V&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cg
	dH = *(*float64)(unsafe.Add(a, uint32(D+V+g&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = dH
	goto r
I:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(n))) = aH
	goto r
u:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aa
	}
	W = 0
ab:
	h = W
	goto Y
aa:
	W = -1
	goto ab
v:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cl
	Fn9878(m, b+800, b+576, b+560)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto n
Z:
	if j&4398046511104 != 0 {
		Y = b + 800
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
K:
	if J == 0 {
		goto b
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	bv = Fn10003(m, b+416)
	a = m.M
	if bv == 0 {
		goto b
	}
	goto L
M:
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cM
	Fn9290(m, b+800, b+400, b+384)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto N
s:
	ar = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ar
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	bz = *(*int32)(unsafe.Add(a, uint32(b)+952))
	Fn8869(m, b+848, b+336, b+320, b+304)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 1 {
		goto ac
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	Fn9292(m, b+832, b+240, b+224, b+208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
ad:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c4
	goto P
ac:
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	Fn9292(m, b+800, b+288, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c2
	goto ad
j:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = az
	goto k
i:
	df = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if df != 0 {
		goto ae
	}
	if F == 0 {
		goto b
	}
ae:
	Fn10117(m)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dh
	Fn9116(m, b+800, b+112)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
S:
	db = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	Fn9207(m, b+816, b+144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bI) < 3 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bJ) <= 2 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bK)+16))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ay+-1) {
		goto ag
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		q = b + 816
		x = f
		goto l
	}
	goto i
T:
	if k&4398046511104 != 0 {
		ac = b + 800
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
o:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	goto p
af:
	if l&4398046511104 != 0 {
		ad = b + 688
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
ag:
	ae = b + 816
	if ay == 0 {
		q = ae
		x = f
		goto l
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	bL = Fn10003(m, b+128)
	a = m.M
	if bL == 0 {
		q = ae
		x = f
		goto l
	}
	goto i
V:
	du = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	Fn9290(m, b+800, b+80, b+64)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dz
	goto W
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, x, d, g, aQ, h, p, aR, y, z, A, aS, aT, aU int32
	var B, C, aV, aW, aX, aY, aZ, D, q, a0, a1, E, e, i, a2, j int32
	var r, a3, F, G, H, a4, a5, a6, I, J, a7, a8, a9, ba, bb, bc int32
	var bd, be, K, f, k, bf, l, s, bg, L, N, O, bh, P, Q, bi int32
	var bj int32
	var c, bk, bl, bm, bn, R, bo, bp, bq, S, T, br, bs, bt, bu, bv int64
	var bw, bx, by, U, bz, bA, t, bB, bC, bD, bE, bF, bG, n, bH, bI int64
	var V, W, u, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, X, Y, bS, bT int64
	var Z, aa, bU, bV, bW, bX, bY, bZ, b0, ab, ac, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, ad, ae, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, af, ag, ah, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var ai, aj, cN, cO, ak, al, v, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var am, an, ao, ap, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aq int64
	var ar, c7, as, at, w, c8, c9, o, au, av, da, db, dc, dd, de, df float64
	var dg, dh, aw, ax, di, dj, dk float64
	ay = m.G0
	b = ay - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+960)) < 131073 {
		goto g
	}
	Fn8678(m, b+960)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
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
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bl
	Fn10157(m, b+928, b+752, 139696, 3159672)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	aC = Fn10129(m, b+736, 3120, 3)
	a = m.M
	if aC != 0 {
		goto n
	}
	ar = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ar
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	bo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	Fn10157(m, b+3008, b+720, 3152, 3159744)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	Fn10157(m, b+912, b+704, 135176, 3159816)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aF != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_trunc_sat_f64_u(c7))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aH)
q:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bw
	Fn10157(m, b+864, b+672, 3152, 3159888)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = by
	Fn10157(m, b+848, b+656, 158320, 3159960)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(U+-1) {
		goto r
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+848))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto e
	}
s:
	w = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = w
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bB != t {
		goto u
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	n = t
	o = base.F64_add(c8, w)
v:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	Fn10157(m, b+3008, b+592, 3152, 3160032)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	Fn10157(m, b+3008, b+576, 111704, 3160104)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bJ
	if 1 < uint64(u+-1) {
		goto w
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+912))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto h
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = n
	if n != 1 {
		goto x
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if cd != 1 {
		goto b
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_ne(o, dd) != 0 {
		goto b
	}
c:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	Fn10157(m, b+3008, b+160, 139696, 3160896)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	bb = Fn10129(m, b+144, 3128, 3)
	a = m.M
	if bb == 0 {
		goto d
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	Fn10157(m, b+3008, b+128, 3152, 3160968)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn10157(m, b+3008, b+112, 158320, 3161040)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cP
	if 1 < uint64(v+-1) {
		goto y
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto i
	}
d:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 3024
	return
a:
	return
n:
	ar = float64(0)
	goto o
p:
	br = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bs
	Fn9872(m, b+896, b+688)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto q
e:
	w = float64(0)
	goto t
r:
	if U == 0 {
		goto e
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	aL = Fn10003(m, b+640)
	a = m.M
	if aL != 0 {
		goto s
	}
	goto e
u:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	Fn9558(m, b+3008, b+624, b+608)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	n = bG
	o = c9
	goto v
h:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto z
	}
	g = x
A:
	if g == 0 {
		h = x
		goto B
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aQ
B:
	if h == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[43])))
	if int32(uint32(p)>>16) != h {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	y = d + aR
	z = p & 65535
	A = z << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bP
	db = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = db
C:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn10157(m, b+3008, b+528, 139696, 3160248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	aU = Fn10129(m, b+512, 3120, 3)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	C = d + B
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(C)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	dc = *(*float64)(unsafe.Add(a, uint32(C)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dc
	if aU == 0 {
		goto D
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	Fn10157(m, b+768, b+496, 275384, 3160320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
E:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(B)
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	Fn10157(m, b+800, b+464, 3152, 3160464)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	Fn10157(m, b+784, b+448, 111704, 3160536)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	Fn9876(m, b+3008, b+432, b+416, b+400, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
w:
	if u == 0 {
		goto f
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL
	aP = Fn10003(m, b+560)
	a = m.M
	if aP == 0 {
		goto f
	}
	goto h
z:
	g = base.I32_trunc_sat_f64_u(da)
	goto A
j:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	Fn9162(m, b+3008, b+544, 245448, 3160176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
D:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	Fn10157(m, b+3008, b+480, 275720, 3160392)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	goto E
b:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cn
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto F
	}
	i = E
G:
	if i == 0 {
		j = E
		goto H
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = a2
H:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(r)>>16) != j {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	F = e + a3
	G = r & 65535
	H = G << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cp
	dg = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = dg
I:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	Fn10157(m, b+880, b+288, 139696, 3160680)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	a6 = Fn10129(m, b+272, 3120, 3)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	J = e + I
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	dh = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dh
	if a6 == 0 {
		goto J
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	Fn10157(m, b+3008, b+256, 234136, 3160752)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cA
K:
	af = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(I)
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	Fn9876(m, b+3008, b+224, b+208, b+192, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(b)+952))
	q = base.I32_wrap_i64(n)
	if q&-129 != 67 {
		goto L
	}
	if D&-129 == 67 {
		goto M
	}
L:
	if q != D {
		goto b
	}
	if q != 4 {
		goto N
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	a0 = Fn10146(m, b+368, b+352)
	a = m.M
	if a0 != 0 {
		goto b
	}
	goto c
M:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cl
	a1 = Fn10130(m, b+336, b+320)
	a = m.M
	if a1 != 0 {
		goto c
	}
	goto b
N:
	de = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(de) {
		goto b
	}
	goto c
F:
	i = base.I32_trunc_sat_f64_u(df)
	goto G
k:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	Fn9162(m, b+3008, b+304, 245448, 3160608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto I
J:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	Fn10157(m, b+3008, b+240, 234160, 3160824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
	goto K
i:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cT
	K = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto O
	}
	k = K
P:
	if k == 0 {
		l = K
		goto Q
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = bf
Q:
	if l == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[45])))
	if int32(uint32(s)>>16) != l {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	L = f + bg
	N = s & 65535
	O = N << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cV
	dj = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = dj
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	ao = 37
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(P)
	Q = f + P
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+144)))
	dk = *(*float64)(unsafe.Add(a, uint32(Q)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	cY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	Fn10157(m, b+816, b+64, 234184, 3161184)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	Fn9876(m, b+3008, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
y:
	if v == 0 {
		goto d
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	be = Fn10003(m, b+96)
	a = m.M
	if be == 0 {
		goto d
	}
	goto i
O:
	k = base.I32_trunc_sat_f64_u(di)
	goto P
l:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	Fn9162(m, b+3008, b+80, 245448, 3161112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, as, at, f, d, au, g, c, i, av, aw, ax, w, j int32
	var ay, x, az, aA, aB, aC, aD, aE, aF, aG, aH, y, h, aI, z, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, A, B, aW, C int32
	var D, aX, E, F, aY, G, H, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be int32
	var e, I, bf, bg, bh, J, K, bi, bj, bk, bl, L, bm, k, bn, bo int64
	var bp, bq, br, bs, bt, bu, N, bv, bw, bx, by, bz, bA, bB, O, bC int64
	var bD, bE, P, Q, bF, bG, bH, bI, R, bJ, bK, bL, bM, bN, S, bO int64
	var bP, bQ, T, bR, bS, bT, bU, bV, U, bW, bX, bY, bZ, b0, V, b1 int64
	var b2, b3, W, b4, b5, b6, X, l, b7, Y, Z, n, b8, aa, o, b9 int64
	var ab, p, ca, ac, ad, q, cb, cc, cd, ce, cf, ae, af, r, cg, ch int64
	var ag, ah, s, ci, cj, ck, ai, t, cl, cm, cn, aj, ak, u, co, cp int64
	var cq, cr, cs, al, am, v, ct, cu, an, cv, cw, cx, cy, cz, cA, ao int64
	var cB, cC, ap, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP float64
	var cQ, cR float64
	_ = at
	aq = m.G0
	b = aq - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+1312)) < 131073 {
		goto b
	}
	Fn8678(m, b+1312)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	at = 0
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	d = Fn10114(m, l1, 9)
	a = m.M
	au = Fn10113(m, f+4610, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + g
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(au)
	Fn10056(m, d)
	a = m.M
	av = Fn10113(m, f+4613, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(av)
	Fn10056(m, d)
	a = m.M
	aw = Fn10113(m, f+4617, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(aw)
	Fn10056(m, d)
	a = m.M
	ax = Fn10113(m, f+4620, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(ax)
	Fn10056(m, d)
	a = m.M
	w = 2
	Fn9120(m, b+1280, w)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	j = g + base.I32_trunc_sat_f64_u(cB)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ay)
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if x != 0 {
		goto c
	}
	az = Fn10115(m, 519944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(az)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
	Fn9394(m, b+1296, b+864, 2316048, b+848)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	K = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = K
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	Fn9304(m, b+1296, b+832, b+816, b+800)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bm
	if base.I32_wrap_i64(L) == 0 {
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	Fn9166(m, b+1088, b+784, 504616, b+768, 4439544, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	aD = Fn10113(m, f+4619, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto f
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	Fn9166(m, b+1296, b+752, 519968, b+736, 4439760, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = N
	cC = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cC
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	Fn9166(m, b+1088, b+720, 520000, b+704, 4439976, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bB
	aH = Fn10113(m, f+4609, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	ap = base.F64_convert_i32_u(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ap
	y = 2
	Fn9120(m, b+1248, y)
	a = m.M
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	h = g + base.I32_trunc_sat_f64_u(cD)
	aI = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aI)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	if z != 0 {
		goto g
	}
	aJ = Fn10115(m, 520024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aJ)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bE
	Fn9394(m, b+1088, b+688, 2316120, b+672)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
h:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	Fn9304(m, b+1088, b+656, b+640, b+624)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn10113(m, f+4618, d)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aM)
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	Fn9166(m, b+1088, b+608, 520056, b+592, 4440552, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bN
	aO = Fn10113(m, f+4616, d)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aO)
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	Fn9166(m, b+1088, b+576, 520072, b+560, 4440768, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	cE = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cE
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	Fn9166(m, b+1088, b+544, 520096, b+528, 4440840, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bV
	aR = Fn10113(m, f+4614, d)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aR)
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	Fn9166(m, b+1088, b+512, 517632, b+496, 4441344, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b0
	aT = Fn10113(m, f+4612, d)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aT)
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	Fn9166(m, b+1088, b+480, 520120, b+464, 4441560, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = W
	cF = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cF
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	Fn9166(m, b+1088, b+448, 520152, b+432, 4441632, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(A)
	B = g + A
	X = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3616)))
	cG = *(*float64)(unsafe.Add(a, uint32(B)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	Fn9881(m, b+1088, b+416, b+400)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cH
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(C)
	D = g + C
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(D)+3600)))
	cI = *(*float64)(unsafe.Add(a, uint32(D)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b8
	Fn9881(m, b+1168, b+384, b+368)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(E)
	F = g + E
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(F)+3344)))
	cJ = *(*float64)(unsafe.Add(a, uint32(F)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b9
	Fn9881(m, b+1152, b+352, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(G)
	H = g + G
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(H)+3424)))
	cK = *(*float64)(unsafe.Add(a, uint32(H)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	Fn9881(m, b+1088, b+320, b+304)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cL
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	Fn9881(m, b+1088, b+288, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cf
	Fn10157(m, b+1088, b+256, 517632, 4441704)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn9870(m, b+1088, b+240, b+224, b+208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cN
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cO = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	Fn9881(m, b+1088, b+192, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ck
	a4 = Fn10113(m, f+4615, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(a4)
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ai
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	Fn9870(m, b+1088, b+160, b+144, b+128)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cP
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	cQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ak
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	co = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	Fn9881(m, b+1088, b+112, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	Fn10157(m, b+1088, b+80, 504616, 4441920)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = am
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn9870(m, b+1088, b+64, b+48, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = cR
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cw
	a9 = Fn10113(m, f+4621, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if ba == 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn9166(m, b+1088, b+16, 504616, b, 4442136, 1)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
		*(*int64)(unsafe.Add(a, uint32(l0))) = ao
		m.G0 = b + 3360
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(x)
	goto d
n:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(z)
	goto h
}
func Fn8879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, bF, eh, ei, ej, ek, el, em, en, bG, bH, aJ, eo, ep, bI, bJ int64
	var aK, eq, er, es, et, bK, bL, aL, eu, ev, bM, bN, aM, ew, ex, ey int64
	var ez, bO, bP, aN, eA, eB, bQ, eC, eD, eE, bR, eF, eG, eH, eI, eJ int64
	var bS, eK, eL, eM, eN, eO, eP, eQ, bT, eR, eS, eT, eU, bU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, bV, e7, e8, e9, fa, bW int64
	var fb, fc, fd, fe, ff, fg, fh, fi, bX, fj, fk, fl, fm, bY, fn, fo int64
	var fp, fq, bZ, fr, fs, ft, fu, b0, fv, fw int64
	var fx, b, fy, fz, b1, b2, fA, fB, fC, Y, b3, b4, fD, fE, fF, Z int32
	var b5, b6, fG, fH, fI, aa, b7, b8, fJ, fK, fL, ab, b9, fM, fN, fO int32
	var ca, fP, c, cb, g, cc, fQ, ac, ad, D, cd, ce, E, aO, cf, cg int32
	var aP, ch, ci, cj, f, ck, F, fR, fS, fT, fU, fV, cl, ae, fW, af int32
	var cm, cn, co, fX, i, G, fY, fZ, f0, aQ, f1, cp, aR, ag, f2, f3 int32
	var cq, f4, f5, f6, f7, cr, cs, aS, ah, f8, f9, ga, ct, gb, j, H int32
	var gc, gd, ge, aT, gf, cu, aU, ai, gg, gh, cv, gi, gj, gk, gl, aj int32
	var cw, cx, aV, aW, cy, gm, cz, gn, cA, cB, cC, gp, k, I, gq, gr int32
	var gs, aX, gt, ak, aY, l, gu, gv, gw, gx, gy, aZ, gz, gA, gB, gC int32
	var cD, al, a0, n, gD, gE, gF, gG, gH, o, J, gI, gJ, gK, a1, gL int32
	var am, a2, p, gM, gN, gO, gP, gQ, a3, gR, gS, gT, gU, K, cE, a4 int32
	var a5, cF, a6, an, ao, gV, cG, gW, ap, a7, q, gX, cH, cI, gY, cJ int32
	var aq, a8, r, gZ, g0, g1, g2, g3, L, cK, a9, cL, cM, ba, cN, g4 int32
	var s, cO, bb, N, bc, cP, cQ, cR, bd, O, be, P, ar, cS, bf, bg int32
	var cT, cU, g5, cV, t, u, as, g6, g7, cW, bh, g8, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, Q, c5, g9, ha, c6, c7, hb, hc, c8, c9, da, v int32
	var db, dc, dd, de, bi, df, dg, dh, d, di, bj, dj, at, dk, dl, dm int32
	var hd, dn, w, do, dp, R, dq, dr, ds, au, dt, du, dv, bk, av, he int32
	var hf, hg, dw, hh, x, S, hi, hj, hk, bl, hl, dx, bm, aw, hm, hn int32
	var dy, ho, hp, hq, hr, ax, dz, dA, dB, hs, y, T, ht, hu, hv, bn int32
	var hw, dC, bo, ay, hx, hy, dD, hz, hA, hB, hC, dE, dF, bp, az, hD int32
	var hE, hF, dG, hG, z, U, hH, hI, hJ, bq, hK, dH, br, aA, hL, hM int32
	var dI, hN, hO, hP, hQ, A, dJ, dK, aB, dL, bs, hR, aC, hS, bt, dM int32
	var dN, dO, dP, hT, dQ, hU, B, V, hV, hW, hX, bu, hY, dR, bv, aD int32
	var hZ, h0, aE, h1, h2, h3, h4, dS, dT, bw, dU, bx, dV, by, h5, h6 int32
	var dW, aF, bz, dX, dY, h7 int32
	var h8, dZ, d0, bA, d1, d2, d3, d4, d5, bB, d6, d7, d8, W, d9, ea float64
	var eb, aG, aH, h9, aI, C, e, bC, ia, ib, bD, ic, ec, ed, X, id float64
	var ee, ef, eg, bE float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fZ, f4, f7, gd, gi, gl, gr, gz, gC, gJ, gR, gU, hj, ho, hr, hu
	_, _, _, _, _, _, _, _ = hz, hC, hI, hN, hQ, hW, h1, h4
	h = 0
	fx = m.G0
	b = fx - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fy != 0 {
		goto t
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(h8) != 0 {
		goto t
	}
	aG = float64(768)
	aH = float64(1)
e:
	fP = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = base.I32_trunc_sat_f64_u(h9)
	g = c + cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if cc != -1 {
		f = cc
		goto u
	}
	aI = float64(0)
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c+(fQ-ac)+-4)))
	if ad < 0 {
		e = aI
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= D {
		goto W
	}
	E = 1
f:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < aO {
		goto X
	}
	if ad < ac {
		e = aI
		goto b
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ad-ac), base.F64_convert_i32_u(E)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aP = base.I32_trunc_sat_f64_s(C)
Y:
	if aP < 0 {
		e = aI
		goto b
	}
	ch = aP
Z:
	e = base.F64_convert_i32_u(ch)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto w
	}
	f = base.I32_trunc_sat_f64_s(e)
u:
	if f < 1 {
		ae = fP
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ck|128 != 195 {
		goto aa
	}
	F = 0
ab:
	bC = base.F64_convert_i32_u(F)
	if ck != 195 {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(bC, base.F64_convert_i32_s(fR)) == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g+4+F))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(fS)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aG
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	eK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	eM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	fV = Fn10148(m, b+96, b+80)
	a = m.M
	if fV != -1 {
		ae = F
		goto x
	}
	cl = F + 1
	if f != cl {
		F = cl
		goto ab
	}
	ae = f
x:
	if ae != f {
		goto af
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eO
g:
	m.G0 = b + 496
	return
aa:
	Fn10017(m, 42, 7576)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = bE
	dX = 0
	if dX < aF {
		goto ag
	}
	dY = dX
ah:
	*(*int32)(unsafe.Add(a, uint32(c+bz))) = dY
	goto g
y:
	bx = dU + 8
	dV = dS
	by = bw + c + 4
ai:
	h5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	h6 = int32(uint32(h5) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(h6)
	dW = dV + -1
	if dW != 0 {
		bx = bx + 4
		dV = dW
		by = by + 1
		goto ai
	}
	bE = eg
	aF = dT
	bz = bw
	goto h
aj:
	dQ = 195
	hU = m.G0
	B = hU - 32
	m.G0 = B
	V = dq
z:
	hV = *(*int32)(unsafe.Add(a, _consts[48]))
	if hV != 0 {
		goto ak
	}
	Fn10023(m)
	a = m.M
	goto z
i:
	Fn10017(m, 45, 7544)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eh&4294967167 != 67 {
		goto al
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ej
am:
	em = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l2))) = en
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	bH = 4664981546048946176
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	b1 = Fn10151(m, b+320, b+304)
	a = m.M
	if b1 != 2 {
		Y = b1
		goto j
	}
	b2 = 0
	if base.B2i32(aJ != 2)&base.B2i32(aJ != 1) != 0 {
		Y = b2
		goto j
	}
	if aJ == 2 {
		goto an
	}
	d0 = dZ
ao:
	if base.F64_ne(d0, float64(0)) != 0 {
		Y = b2
		goto j
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[49])))
	Y = base.B2i32(fC == fA)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	bA = base.F64_convert_i32_s(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bA
	d1 = float64(0)
	if base.F64_gt(bA, d1)|base.F64_lt(bA, d1) != 0 {
		goto ap
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = 4664990342141968384
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	b3 = Fn10151(m, b+288, b+272)
	a = m.M
	if b3 != 2 {
		Z = b3
		goto k
	}
	b4 = 0
	if base.B2i32(aK != 2)&base.B2i32(aK != 1) != 0 {
		Z = b4
		goto k
	}
	if aK == 2 {
		goto aq
	}
	d3 = d2
ar:
	if base.F64_ne(d3, float64(0)) != 0 {
		Z = b4
		goto k
	}
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[50])))
	Z = base.B2i32(fF == fD)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(Z)
ap:
	es = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = et
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	bL = 4664999138234990592
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	b5 = Fn10151(m, b+256, b+240)
	a = m.M
	if b5 != 2 {
		aa = b5
		goto l
	}
	b6 = 0
	if base.B2i32(aL != 2)&base.B2i32(aL != 1) != 0 {
		aa = b6
		goto l
	}
	if aL == 2 {
		goto as
	}
	d5 = d4
at:
	if base.F64_ne(d5, float64(0)) != 0 {
		aa = b6
		goto l
	}
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[51])))
	aa = base.B2i32(fI == fG)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	bB = base.F64_convert_i32_s(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bB
	d6 = float64(0)
	if base.F64_gt(bB, d6)|base.F64_lt(bB, d6) != 0 {
		goto au
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	bN = 4664981546048946176
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	b7 = Fn10151(m, b+224, b+208)
	a = m.M
	if b7 != 2 {
		ab = b7
		goto m
	}
	b8 = 0
	if base.B2i32(aM != 2)&base.B2i32(aM != 1) != 0 {
		ab = b8
		goto m
	}
	if aM == 2 {
		goto av
	}
	d8 = d7
aw:
	if base.F64_ne(d8, float64(0)) != 0 {
		ab = b8
		goto m
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[49])))
	ab = base.B2i32(fL == fJ)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(ab)
au:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ez
	W = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_ne(d9, float64(0)) != 0 {
		goto A
	}
	if base.F64_ne(W, float64(0)) != 0 {
		goto A
	}
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	bP = 4665007934328012800
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bP
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	b9 = Fn10151(m, b+192, b+176)
	a = m.M
	if b9 != 2 {
		ca = b9
		goto ax
	}
	if base.B2i32(aN != 2)&base.B2i32(aN != 1) != 0 {
		goto i
	}
	if aN == 2 {
		goto ay
	}
	eb = ea
az:
	if base.F64_ne(eb, float64(0)) != 0 {
		goto i
	}
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[52])))
	ca = base.B2i32(fO == fM)
ax:
	if ca == 0 {
		goto i
	}
A:
	if base.F64_eq(d9, float64(0)) != 0 {
		goto aA
	}
	aG = float64(160)
	aH = W
	goto e
al:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = el
	Fn9072(m, b+480, b+336)
	a = m.M
	fz = m.ExcPending
	if fz == 0 {
		goto am
	}
a:
	return
an:
	d0 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dZ))
	goto ao
aq:
	d3 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d2))
	goto ar
as:
	d5 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d4))
	goto at
av:
	d8 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	goto aw
ay:
	eb = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ea))
	goto az
aA:
	if base.F64_ne(W, float64(0)) == 0 {
		aG = float64(192)
		aH = W
		goto e
	}
	aG = float64(768)
	aH = W
	goto e
W:
	if !(85 <= uint32(D)) {
		E = 2
		goto f
	}
	if !(87 <= uint32(D)) {
		E = 4
		goto f
	}
	if D == 90 {
		goto aB
	}
	cd = 8
aC:
	if D == 89 {
		goto aD
	}
	ce = cd
aE:
	E = ce
	goto f
aB:
	cd = 4
	goto aC
aD:
	ce = 2
	goto aE
v:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aF
	}
	cf = 2147483647
aG:
	if base.F64_ne(C, C) != 0 {
		goto aH
	}
	cg = cf
aI:
	aP = cg
	goto Y
X:
	if aO*E+ac <= ad {
		ch = aO
		goto Z
	}
	e = aI
	goto b
aF:
	cf = -2147483648
	goto aG
aH:
	cg = 0
	goto aI
w:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aJ
	}
	ci = 2147483647
aK:
	if base.F64_ne(e, e) != 0 {
		goto aL
	}
	cj = ci
aM:
	f = cj
	goto u
aJ:
	ci = -2147483648
	goto aK
aL:
	cj = 0
	goto aM
B:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eJ
	goto ae
ac:
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bC
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	Fn8877(m, b+416, b+160, b+144)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto B
ad:
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bC
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	Fn8876(m, b+416, b+128, b+112)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto B
af:
	ia = *(*float64)(unsafe.Add(a, _consts[53]))
	if base.F64_ne(ia, float64(0)) != 0 {
		goto aN
	}
	Fn8855(m, b+480)
	a = m.M
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(cb)
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fW != 195 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = af << 1
	cn = cm + 6
	if uint32(cn) < 8193 {
		goto aO
	}
	co = 67
	fX = m.G0
	i = fX - 32
	m.G0 = i
	G = cn
D:
	fY = *(*int32)(unsafe.Add(a, _consts[48]))
	if fY != 0 {
		goto aP
	}
	Fn10023(m)
	a = m.M
	goto D
C:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e2
	Fn8880(m, b+480, b+64, ae, b+48, b+32)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_eq(ib, float64(0)) != 0 {
		goto aQ
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
	goto g
n:
	cw = c + aj
	*(*int32)(unsafe.Add(a, uint32(cw))) = af
	if af == 0 {
		goto aR
	}
	cx = 4
	aV = g + cx
	aW = cw + cx
	cy = af
aS:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(gm)
	cz = cy + -1
	if cz != 0 {
		aV = aV + 1
		aW = aW + 2
		cy = cz
		goto aS
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aj)
	goto C
aO:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cm+13)>>3))+uint32(_consts[54]))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[55]))))
	aS = cr * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[57])))
	if uint32(f8) <= uint32(ah) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56]))) = ah + cs
	f9 = *(*int32)(unsafe.Add(a, _consts[58]))
	ga = 67
	*(*uint8)(unsafe.Add(a, uint32(f9+int32(uint32(ah)>>4)))) = uint8(ga)
	aj = ah
	goto n
aU:
	aj = cq
	goto n
aV:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = f5
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	eS = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(eS) >> 20)
	f6 = *(*int32)(unsafe.Add(a, _consts[61]))
	f7 = Fn9991(m, f6, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = i + 32
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56]))) = ag + cp
	f3 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(f3+int32(uint32(ag)>>4)))) = uint8(co)
	cq = ag
	goto E
aP:
	fZ = 0
	eP = *(*int64)(unsafe.Add(a, _consts[62]))
	eQ = *(*int64)(unsafe.Add(a, _consts[63]))
	bT = eP + eQ
	eR = Fn10050(m)
	a = m.M
	if bT < eR {
		goto aX
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bT)
	a = m.M
aX:
	if !(uint32(G) < 8193) {
		f0 = Fn10052(m, G, co)
		a = m.M
		cq = f0
		goto E
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[54]))))
	f1 = Fn10048(m, aQ)
	a = m.M
	if f1 == 0 {
		goto aV
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[55]))))
	aR = aQ * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[57])))
	if uint32(f2) <= uint32(ag) {
		G = cp
		goto D
	}
	goto aW
aT:
	ct = 67
	gb = m.G0
	j = gb - 32
	m.G0 = j
	H = cs
F:
	gc = *(*int32)(unsafe.Add(a, _consts[48]))
	if gc != 0 {
		goto aY
	}
	Fn10023(m)
	a = m.M
	goto F
aZ:
	aj = cv
	goto n
a0:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = gj
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	eW = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(eW) >> 20)
	gk = *(*int32)(unsafe.Add(a, _consts[61]))
	gl = Fn9991(m, gk, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = j + 32
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56]))) = ai + cu
	gh = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(gh+int32(uint32(ai)>>4)))) = uint8(ct)
	cv = ai
	goto G
aY:
	gd = 0
	eT = *(*int64)(unsafe.Add(a, _consts[62]))
	eU = *(*int64)(unsafe.Add(a, _consts[63]))
	bU = eT + eU
	eV = Fn10050(m)
	a = m.M
	if bU < eV {
		goto a2
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bU)
	a = m.M
a2:
	if !(uint32(H) < 8193) {
		ge = Fn10052(m, H, ct)
		a = m.M
		cv = ge
		goto G
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[54]))))
	gf = Fn10048(m, aT)
	a = m.M
	if gf == 0 {
		goto a0
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[55]))))
	aU = aT * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56])))
	gg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[57])))
	if uint32(gg) <= uint32(ai) {
		H = cu
		goto F
	}
	goto a1
aQ:
	cA = f + 16
	cB = cA << 2
	cC = cB + 8
	if uint32(cC) < 8193 {
		goto a3
	}
	gp = m.G0
	k = gp - 32
	m.G0 = k
	I = cC
H:
	gq = *(*int32)(unsafe.Add(a, _consts[48]))
	if gq != 0 {
		goto a4
	}
	Fn10023(m)
	a = m.M
	goto H
c:
	cE = 2147483647
	if uint32(K) < uint32(cE) {
		goto a5
	}
	a4 = cE
a6:
	a5 = c + a4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cA
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = cF
	if f < 1 {
		cP = cF
		cQ = a5
		goto I
	}
	a6 = 0
	an = a4
a7:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	ao = Fn8881(m, b+16, a6)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	cG = a6 + base.B2i32(65535 < ao)
	if 159 < ao {
		goto a8
	}
	gW = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = ap + an
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	gX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if q != gX {
		ba = an
		goto a9
	}
	cH = q << 3
	cI = cH + 8
	if uint32(cI) < 8193 {
		goto ba
	}
	gY = Fn10019(m, cI, 0)
	a = m.M
	L = gY
o:
	cK = 2147483647
	if uint32(L) < uint32(cK) {
		goto bb
	}
	a9 = cK
bc:
	cL = ap + a9
	cM = q<<2 + 8
	if cM == 0 {
		goto bd
	}
	base.MemoryCopy(m, cL, a7, cM)
bd:
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = q << 1
	ba = a9
a9:
	cN = ap + ba
	*(*int32)(unsafe.Add(a, uint32(cN))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(cN+q<<2)+8)) = ao<<8 | gW
	s = ba
be:
	cO = cG + 1
	if cO < cG {
		goto bf
	}
	bb = cO
bg:
	if bb < f {
		a6 = bb
		an = s
		goto a7
	}
	N = c + s
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.F64_ne(aH, float64(0)) != 0 {
		goto bh
	}
	d = bc
bi:
	if d < 1 {
		R = d
		goto bj
	}
	di = c + s
	bj = di + 8
	dj = 0
	at = d
	dk = d
bk:
	dl = at + 1
	if dl < at {
		goto bl
	}
	dm = dl
bm:
	hd = *(*int32)(unsafe.Add(a, uint32(bj)))
	dn = hd >> 8
	if 65535 < dn {
		goto bn
	}
	w = at
bo:
	do = dn | dj
	dp = dk + -1
	if dp != 0 {
		bj = bj + 4
		dj = do
		at = w
		dk = dp
		goto bk
	}
	if 255 < do {
		goto bp
	}
	R = w
bj:
	dq = R + 6
	if 8193 <= uint32(dq) {
		goto aj
	}
	dr = base.B2i32(0 < d)
	ds = d
	au = R
	dt = N
bq:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+13)>>3))+uint32(_consts[54]))))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du<<1)+uint32(_consts[55]))))
	bk = du * 12
	av = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[56])))
	he = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	if uint32(he) <= uint32(av) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[56]))) = av + dv
	hf = *(*int32)(unsafe.Add(a, _consts[58]))
	hg = 195
	*(*uint8)(unsafe.Add(a, uint32(hf+int32(uint32(av)>>4)))) = uint8(hg)
	ax = av
bs:
	ee = base.F64_convert_i32_u(ax)
	if dr == 0 {
		bE = ee
		aF = au
		bz = ax
		goto h
	}
	dS = ds
	eg = ee
	dT = au
	bw = ax
	dU = dt
	goto y
a3:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cB+15)>>3))+uint32(_consts[54]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[55]))))
	a0 = cD * 12
	n = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	gD = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[57])))
	if uint32(gD) <= uint32(n) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[56]))) = n + al
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[58]))
	gG = 254
	*(*uint8)(unsafe.Add(a, uint32(gF+int32(uint32(n)>>4)))) = uint8(gG)
	if al == gE {
		K = n
		goto c
	}
	base.MemoryFill(m, c+n, int32(0), al)
	K = n
	goto c
bu:
	K = aZ
	goto c
bv:
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = gA
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	e8 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(e8) >> 20)
	gB = *(*int32)(unsafe.Add(a, _consts[61]))
	gC = Fn9991(m, gB, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = k + 32
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56]))) = l + ak
	gv = *(*int32)(unsafe.Add(a, _consts[58]))
	gw = -2
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(l)>>4)))) = uint8(gw)
	if ak == 0 {
		aZ = l
		goto p
	}
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gy+l, gx, ak)
	aZ = l
	goto p
a4:
	gr = 0
	e5 = *(*int64)(unsafe.Add(a, _consts[62]))
	e6 = *(*int64)(unsafe.Add(a, _consts[63]))
	bV = e5 + e6
	e7 = Fn10050(m)
	a = m.M
	if bV < e7 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bV)
	a = m.M
bx:
	if !(uint32(I) < 8193) {
		gs = Fn10052(m, I, 0)
		a = m.M
		aZ = gs
		goto p
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[54]))))
	gt = Fn10048(m, aX)
	a = m.M
	if gt == 0 {
		goto bv
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[55]))))
	aY = aX * 12
	l = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	gu = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	if uint32(gu) <= uint32(l) {
		I = ak
		goto H
	}
	goto bw
bt:
	gH = m.G0
	o = gH - 32
	m.G0 = o
	J = al
J:
	gI = *(*int32)(unsafe.Add(a, _consts[48]))
	if gI != 0 {
		goto by
	}
	Fn10023(m)
	a = m.M
	goto J
bz:
	K = a3
	goto c
bA:
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = gS
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	fc = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(fc) >> 20)
	gT = *(*int32)(unsafe.Add(a, _consts[61]))
	gU = Fn9991(m, gT, 33555012, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto bz
bB:
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56]))) = p + am
	gN = *(*int32)(unsafe.Add(a, _consts[58]))
	gO = -2
	*(*uint8)(unsafe.Add(a, uint32(gN+int32(uint32(p)>>4)))) = uint8(gO)
	if am == 0 {
		a3 = p
		goto q
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gQ+p, gP, am)
	a3 = p
	goto q
by:
	gJ = 0
	e9 = *(*int64)(unsafe.Add(a, _consts[62]))
	fa = *(*int64)(unsafe.Add(a, _consts[63]))
	bW = e9 + fa
	fb = Fn10050(m)
	a = m.M
	if bW < fb {
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bW)
	a = m.M
bC:
	if !(uint32(J) < 8193) {
		gK = Fn10052(m, J, 0)
		a = m.M
		a3 = gK
		goto q
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[54]))))
	gL = Fn10048(m, a1)
	a = m.M
	if gL == 0 {
		goto bA
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[55]))))
	a2 = a1 * 12
	p = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	gM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[57])))
	if uint32(gM) <= uint32(p) {
		J = am
		goto J
	}
	goto bB
a5:
	a4 = K
	goto a6
bp:
	dz = w << 1
	dA = dz + 6
	if uint32(dA) < 8193 {
		goto bD
	}
	dB = 67
	hs = m.G0
	y = hs - 32
	m.G0 = y
	T = dA
K:
	ht = *(*int32)(unsafe.Add(a, _consts[48]))
	if ht != 0 {
		goto bE
	}
	Fn10023(m)
	a = m.M
	goto K
bF:
	bd = 0
	O = bd
	be = c + s + 8
	P = bd
	ar = bd
	cS = bc
bG:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 255
	if P == 0 {
		goto r
	}
	cT = 0
	if base.B2i32(ar == cT)|base.B2i32(uint32(ar) < uint32(bg)) == cT {
		goto r
	}
	cU = c + P
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	cV = 8
	t = g5 >> (uint(cV) % 32)
	u = bf >> (uint(cV) % 32)
	if 18 < uint32(t+-4352) {
		goto L
	}
	if 20 < uint32(u+-4449) {
		goto L
	}
	v = (t*21+u)*28 + -2639516
d:
	if v == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = v << 8
	bi = O
	df = P
	dg = ar
bH:
	dh = cS + -1
	if dh != 0 {
		O = bi
		be = be + 4
		P = df
		ar = dg
		cS = dh
		goto bG
	}
	d = bi
	goto bi
I:
	cR = 0
	dr = cP
	ds = cR
	au = cR
	dt = cQ
	goto bq
a8:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	g4 = Fn9095(m, an, ao, b)
	a = m.M
	s = g4
	goto be
ba:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cH+15)>>3))+uint32(_consts[54]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[55]))))
	a8 = cJ * 12
	r = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[56])))
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[57])))
	if uint32(gZ) <= uint32(r) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[56]))) = r + aq
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[58]))
	g2 = 254
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(r)>>4)))) = uint8(g2)
	if aq == g0 {
		L = r
		goto o
	}
	base.MemoryFill(m, ap+r, int32(0), aq)
	L = r
	goto o
bI:
	g3 = Fn10019(m, aq, 0)
	a = m.M
	L = g3
	goto o
bb:
	a9 = L
	goto bc
bf:
	bb = 2147483647
	goto bg
bh:
	if 1 <= bc {
		goto bF
	}
	cP = 0
	cQ = N
	goto I
r:
	db = O << 2
	*(*int32)(unsafe.Add(a, uint32(N+db)+8)) = bf
	dc = O + 1
	if dc < O {
		goto bJ
	}
	dd = dc
bK:
	if bg != 0 {
		goto bL
	}
	de = db + s
bM:
	bi = dd
	df = de
	dg = bg
	goto bH
L:
	as = t + -44032
	if 11171 < uint32(as) {
		goto M
	}
	if 26 < uint32(u+-4520) {
		goto M
	}
	bD = base.F64_convert_i32_u(as)
	if as == 0 {
		goto N
	}
	if base.F64_ne(bD, bD) != 0 {
		goto N
	}
	g6 = base.I32_rem_u_s(as&65535, int32(28))
	ec = base.F64_convert_i32_u(g6)
bN:
	ed = float64(0)
	if base.F64_eq(ec, ed) != 0 {
		goto bO
	}
	X = ed
bP:
	if base.F64_gt(X, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(X, float64(2.147483648e+09)) == 0 {
		goto O
	}
	v = base.I32_trunc_sat_f64_s(X)
	goto d
M:
	cW = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	g8 = *(*int32)(unsafe.Add(a, _consts[64]))
	cX = bh + g8
	cY = (u*3 + t*67) & 2047
	cZ = *(*int32)(unsafe.Add(a, uint32(cX+cY<<2)))
	if cZ == cW {
		da = cW
		goto P
	}
	id = *(*float64)(unsafe.Add(a, _consts[53]))
	c0 = base.I32_trunc_sat_f64_u(id)
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto bQ
	}
	c2 = c1
bR:
	c3 = bh + c2
	c4 = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = cZ
	c5 = cY
bS:
	if 196607 < Q {
		c6 = c4
		goto bT
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+Q>>8))))
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(c3+768+g9<<9+Q<<1&510))))
	c6 = ha<<2 + c4
bT:
	c7 = bh + c6
	hb = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if hb != t {
		goto bU
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if hc == u {
		da = Q
		goto P
	}
bU:
	c8 = (c5 + 1) & 2047
	c9 = *(*int32)(unsafe.Add(a, uint32(cX+c8<<2)))
	if c9 != 0 {
		Q = c9
		c5 = c8
		goto bS
	}
	v = 0
	goto d
N:
	ic = Fn17962(m, bD, float64(28))
	a = m.M
	ec = ic
	goto bN
O:
	g7 = Fn10005(m, X)
	a = m.M
	v = g7
	goto d
bO:
	X = base.F64_convert_i32_u(t + u + -4519)
	goto bP
P:
	v = da
	goto d
bQ:
	c2 = c0
	goto bR
bJ:
	dd = 2147483647
	goto bK
bL:
	de = P
	goto bM
bl:
	dm = 2147483647
	goto bm
bn:
	w = dm
	goto bo
br:
	dw = 195
	hh = m.G0
	x = hh - 32
	m.G0 = x
	S = dv
Q:
	hi = *(*int32)(unsafe.Add(a, _consts[48]))
	if hi != 0 {
		goto bV
	}
	Fn10023(m)
	a = m.M
	goto Q
bW:
	ax = dy
	goto bs
bX:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	fk = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(fk) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[61]))
	hr = Fn9991(m, hq, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = x + 32
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56]))) = aw + dx
	hn = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(aw)>>4)))) = uint8(dw)
	dy = aw
	goto R
bV:
	hj = 0
	fh = *(*int64)(unsafe.Add(a, _consts[62]))
	fi = *(*int64)(unsafe.Add(a, _consts[63]))
	bX = fh + fi
	fj = Fn10050(m)
	a = m.M
	if bX < fj {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bX)
	a = m.M
bZ:
	if !(uint32(S) < 8193) {
		hk = Fn10052(m, S, dw)
		a = m.M
		dy = hk
		goto R
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[54]))))
	hl = Fn10048(m, bl)
	a = m.M
	if hl == 0 {
		goto bX
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[55]))))
	bm = bl * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	hm = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[57])))
	if uint32(hm) <= uint32(aw) {
		S = dx
		goto Q
	}
	goto bY
s:
	dJ = 2147483647
	if uint32(A) < uint32(dJ) {
		goto b0
	}
	dK = dJ
b1:
	aB = dK
	dL = d
	bs = di + 8
b2:
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	aC = hR >> 8
	if aC < 65536 {
		bt = aB
		dM = aC
		goto b3
	}
	hS = int32(uint32(aC+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(c+aB)+4)) = uint16(hS)
	bt = aB + 2
	dM = aC&1023 | 56320
b3:
	*(*uint16)(unsafe.Add(a, uint32(c+bt)+4)) = uint16(dM)
	dN = dL + -1
	if dN != 0 {
		aB = bt + 2
		dL = dN
		bs = bs + 4
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	dO = 0
	if dO < w {
		goto b4
	}
	dP = dO
b5:
	*(*int32)(unsafe.Add(a, uint32(c+A))) = dP
	goto g
bD:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dz+13)>>3))+uint32(_consts[54]))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[55]))))
	bp = dE * 12
	az = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[56])))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[57])))
	if uint32(hD) <= uint32(az) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[56]))) = az + dF
	hE = *(*int32)(unsafe.Add(a, _consts[58]))
	hF = 67
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(az)>>4)))) = uint8(hF)
	A = az
	goto s
b7:
	A = dD
	goto s
b8:
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = hA
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	fo = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(fo) >> 20)
	hB = *(*int32)(unsafe.Add(a, _consts[61]))
	hC = Fn9991(m, hB, 33555012, y)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = y + 32
	goto b7
b9:
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[56]))) = ay + dC
	hy = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(hy+int32(uint32(ay)>>4)))) = uint8(dB)
	dD = ay
	goto S
bE:
	hu = 0
	fl = *(*int64)(unsafe.Add(a, _consts[62]))
	fm = *(*int64)(unsafe.Add(a, _consts[63]))
	bY = fl + fm
	fn = Fn10050(m)
	a = m.M
	if bY < fn {
		goto ca
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bY)
	a = m.M
ca:
	if !(uint32(T) < 8193) {
		hv = Fn10052(m, T, dB)
		a = m.M
		dD = hv
		goto S
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[54]))))
	hw = Fn10048(m, bn)
	a = m.M
	if hw == 0 {
		goto b8
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[55]))))
	bo = bn * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[56])))
	hx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[57])))
	if uint32(hx) <= uint32(ay) {
		T = dC
		goto K
	}
	goto b9
b6:
	dG = 67
	hG = m.G0
	z = hG - 32
	m.G0 = z
	U = dF
T:
	hH = *(*int32)(unsafe.Add(a, _consts[48]))
	if hH != 0 {
		goto cb
	}
	Fn10023(m)
	a = m.M
	goto T
cc:
	A = dI
	goto s
cd:
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hO
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	fs = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fs) >> 20)
	hP = *(*int32)(unsafe.Add(a, _consts[61]))
	hQ = Fn9991(m, hP, 33555012, z)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = z + 32
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[56]))) = aA + dH
	hM = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(aA)>>4)))) = uint8(dG)
	dI = aA
	goto U
cb:
	hI = 0
	fp = *(*int64)(unsafe.Add(a, _consts[62]))
	fq = *(*int64)(unsafe.Add(a, _consts[63]))
	bZ = fp + fq
	fr = Fn10050(m)
	a = m.M
	if bZ < fr {
		goto cf
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, bZ)
	a = m.M
cf:
	if !(uint32(U) < 8193) {
		hJ = Fn10052(m, U, dG)
		a = m.M
		dI = hJ
		goto U
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[54]))))
	hK = Fn10048(m, bq)
	a = m.M
	if hK == 0 {
		goto cd
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[55]))))
	br = bq * 12
	aA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[56])))
	hL = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[57])))
	if uint32(hL) <= uint32(aA) {
		U = dH
		goto T
	}
	goto ce
b0:
	dK = A
	goto b1
b4:
	dP = w
	goto b5
cg:
	ef = base.F64_convert_i32_u(aE)
	if d <= 0 {
		bE = ef
		aF = R
		bz = aE
		goto h
	}
	dS = d
	eg = ef
	dT = R
	bw = aE
	dU = N
	goto y
ch:
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = h2
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	fw = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(fw) >> 20)
	h3 = *(*int32)(unsafe.Add(a, _consts[61]))
	h4 = Fn9991(m, h3, 33555012, B)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = B + 32
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[56]))) = aD + dR
	h0 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(aD)>>4)))) = uint8(dQ)
	aE = aD
	goto V
ak:
	hW = 0
	ft = *(*int64)(unsafe.Add(a, _consts[62]))
	fu = *(*int64)(unsafe.Add(a, _consts[63]))
	b0 = ft + fu
	fv = Fn10050(m)
	a = m.M
	if b0 < fv {
		goto cj
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn10051(m, b0)
	a = m.M
cj:
	if !(uint32(V) < 8193) {
		hX = Fn10052(m, V, dQ)
		a = m.M
		aE = hX
		goto V
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[54]))))
	hY = Fn10048(m, bu)
	a = m.M
	if hY == 0 {
		goto ch
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[55]))))
	bv = bu * 12
	aD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[56])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[57])))
	if uint32(hZ) <= uint32(aD) {
		V = dR
		goto z
	}
	goto ci
ag:
	dY = aF
	goto ah
}
func Fn9577(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, E, F, G int64
	var H, b, p, q, I, J, K, r, L, N, s, t, f, u, v, w int32
	var O, x, g, y, h, i, P, Q, z, A, j, R, c, k, B, C int32
	var D, S, T int32
	var U, V, d, W, e float64
	l = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	p = Fn10151(m, b+16, b)
	a = m.M
	if p != 2 {
		r = p
		goto d
	}
	if o == 2 {
		goto b
	}
	if o&4294967167 != 67 {
		goto b
	}
	q = base.I32_trunc_sat_f64_u(U)
	if q != 0 {
		goto h
	}
	d = float64(0)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_s(d)
i:
	if 1 <= f {
		goto j
	}
	D = 0
k:
	m.G0 = b + 48
	return D
b:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(V))))
	d = base.F64_convert_i32_s(N)
	goto e
d:
	if r != 0 {
		d = float64(0)
		goto e
	}
	goto b
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+q)))
	r = base.B2i32(K == I)
	goto d
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto l
	}
	s = 2147483647
m:
	if base.F64_ne(d, d) != 0 {
		goto n
	}
	t = s
o:
	f = t
	goto i
l:
	s = -2147483648
	goto m
n:
	t = 0
	goto o
p:
	Fn10017(m, 44, 26384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 44, 26384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = base.I32_trunc_sat_f64_u(W)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto r
	}
	w = v
s:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	x = w + O + 4
	g = 0
	y = f
	h = x
	i = x
t:
	if G != 67 {
		goto u
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = base.F64_convert_i32_u(P)
v:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	j = base.I32_trunc_sat_f64_s(e)
w:
	switch j + -100 {
	case 0:
		goto x
	case 1, 2, 4, 6, 7, 8:
		goto y
	case 3:
		c = 1
		goto a
	case 5:
		goto z
	case 9:
		goto A
	default:
	}
	switch j + -115 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 3:
		goto D
	case 6:
		goto E
	}
y:
	Fn10017(m, 44, 26384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	w = u
	goto s
F:
	C = 144
	if k&C == C {
		goto p
	}
	D = k
	goto k
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = base.F64_convert_i32_u(Q)
	goto v
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto G
	}
	z = 2147483647
H:
	if base.F64_ne(e, e) != 0 {
		goto I
	}
	A = z
J:
	j = A
	goto w
G:
	z = -2147483648
	goto H
I:
	A = 0
	goto J
a:
	if c&g != 0 {
		goto q
	}
	k = c | g
	B = y + -1
	if B != 0 {
		g = k
		y = B
		h = h + 2
		i = i + 1
		goto t
	}
	goto F
z:
	c = 2
	goto a
D:
	c = 128
	goto a
x:
	c = 64
	goto a
E:
	c = 32
	goto a
C:
	c = 16
	goto a
B:
	c = 8
	goto a
A:
	c = 4
	goto a
c:
	return 0
}
