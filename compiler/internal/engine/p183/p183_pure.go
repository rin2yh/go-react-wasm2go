package p183

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p182"
	"unsafe"
)

func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bj, b, bk, bl, Q, c, l, bm, n, x, bn, R, S, T, bo, bp int32
	var bq, br, bs, U, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, V, o int32
	var bD, p, y, bE, W, X, Y, bF, bG, Z, q, bH, r, z, bI, aa int32
	var ab, ac, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ad, s, bU int32
	var t, A, bV, ae, af, ag, bW, ah, u, bX, v, B, bY, ai, aj, ak int32
	var bZ, w, b0, b1, b2, b3, b4 int32
	var d, al, am, C, b5, b6, b7, b8, an, ao, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, ap, cj, aq, ar, as, at, ck, cl, cm, cn, au, av int64
	var aw, ax, ay, co, D, az, aA, aB, aC, cp, E, aD, aE, aF, aG, cq int64
	var F, aH, aI, aJ, aK, cr, G, aL, aM, aN, aO, cs, H, aP, aQ, aR int64
	var aS, ct, I, aT, aU, aV, cu, J, cv, cw, cx, cy, cz, cA, aW, aX int64
	var aY, aZ, a0, cB, cC, K, cD, cE, cF, a1, a2, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, L, N, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, O, P, a3, a4, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, a5, a6, dg, dh, di, dj, dk, dl, dm, dn, a7 int64
	var a8, a9, ba, do, dp, dq, dr, bb, bc, ds, dt, du, dv, dw, dx, dy int64
	var dz, bd, be, dA, dB, dC, dD, dE, dF, bf, bg, dG, dH, dI, dJ, dK int64
	var dL, dM, dN int64
	var dO, dP, dQ, e, f, g, h, i, j, k, dR, bh, bi, dS, dT, dU float64
	var dV, dW, dX, dY, dZ float64
	bj = m.G0
	b = bj - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bk-(b+1168)) < 131073 {
		goto j
	}
	Fn8678(m, b+1168)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
j:
	d = 0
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
	al = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if base.I32_wrap_i64(al) != 0 {
		C = al
		goto z
	}
	am = 2
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
	C = am
z:
	Q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto A
	}
	l = Q
B:
	if l == 0 {
		n = Q
		goto C
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bm
C:
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[2])))
	if int32(uint32(x)>>16) != n {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + bn
	S = x & 65535
	T = S << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b6
	dP = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dP
D:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	Fn9881(m, b+1152, b+776, b+760)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	Fn10157(m, b+1120, b+744, 139696, 2965848)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if br == 0 {
		goto E
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ci
	Fn9166(m, b+1104, b+728, 139696, b+712, 2965920, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	U = c + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	dQ = *(*float64)(unsafe.Add(a, uint32(U)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	Fn10157(m, b+1040, b+696, 376, 2965992)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	Fn8763(m, b+1024, b+680)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	at = 4687656224592756736
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	Fn9218(m, b+1088, b+664, b+648, b+632)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = au
	e = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	aw = av + -1
	if 3 < uint64(aw) {
		goto b
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	ax = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ax) {
		goto G
	}
	ay = ax
H:
	D = ay
l:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto c
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aB = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aB) {
		goto J
	}
	aC = aB
K:
	E = aC
m:
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto d
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	aF = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aF) {
		goto M
	}
	aG = aF
N:
	F = aG
n:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	aH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aI = aH + -1
	if 3 < uint64(aI) {
		goto e
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	aJ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aJ) {
		goto P
	}
	aK = aJ
Q:
	G = aK
o:
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto f
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	aN = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aN) {
		goto S
	}
	aO = aN
T:
	H = aO
p:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	j = *(*float64)(unsafe.Add(a, uint32(l8)))
	aP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto g
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto U
	}
	aR = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aR) {
		goto V
	}
	aS = aR
W:
	I = aS
q:
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	k = *(*float64)(unsafe.Add(a, uint32(l9)))
	aT = C + -1
	if 3 < uint64(aT) {
		goto h
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	aU = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aU) {
		goto Y
	}
	aV = aU
Z:
	J = aV
r:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cx
	Fn9895(m, b+1040, b+616, b+600, b+584, 7, b+936)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aX
	aY = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	Fn8736(m, b+1040, b+568, b+552)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 0 {
		goto s
	}
	if a0 != 7 {
		goto aa
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dR) == 0 {
		goto s
	}
aa:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cC
	Fn10157(m, b+1136, b+536, 127936, 2966064)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cD
	if 1 < uint64(K+-1) {
		goto ab
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto t
	}
i:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cZ
	Z = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto ac
	}
	q = Z
ad:
	if q == 0 {
		r = Z
		goto ae
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bH
ae:
	if r == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[3])))
	if int32(uint32(z)>>16) != r {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aa = c + bI
	ab = z & 65535
	ac = ab << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c1
	dV = *(*float64)(unsafe.Add(a, uint32(aa+ac+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dV
af:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = P
	a3 = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9876(m, b+1056, b+344, b+328, b+312, b+296)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL == 0 {
		goto ag
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = db
	Fn9166(m, b+1040, b+280, 3152, b+264, 2966352, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	bN = Fn10129(m, b+248, 98576, 18)
	a = m.M
	if bN == 0 {
		goto ah
	}
	a5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a6
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	Fn9166(m, b+1040, b+232, 130528, b+216, 2966424, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dj
ah:
	dk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	bP = Fn10129(m, b+200, 98512, 12)
	a = m.M
	if bP == 0 {
		goto ai
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dn
	Fn10157(m, b+1040, b+184, 139696, 2966496)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	bR = Fn10129(m, b+168, 139872, 6)
	a = m.M
	if bR == 0 {
		goto aj
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	ba = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = do
	Fn9166(m, b+1040, b+152, 139696, b+136, 2966568, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dr
aj:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bb
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn9166(m, b+1040, b+120, 140296, b+104, 2966640, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dv
	ad = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto ak
	}
	s = ad
al:
	if s == 0 {
		t = ad
		goto am
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bU
am:
	if t == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[4])))
	if int32(uint32(A)>>16) != t {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ae = c + bV
	af = A & 65535
	ag = af << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dx
	dX = *(*float64)(unsafe.Add(a, uint32(ae+ag+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dX
an:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 4683932453587386368
	w = b + 824
ao:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		m.G0 = b + 3216
		return
	}
a:
	return
A:
	l = base.I32_trunc_sat_f64_u(dO)
	goto B
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	Fn9162(m, b+1040, b+792, 244960, 2965776)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto D
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96968)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
aq:
	co = Fn9997(m, e)
	a = m.M
	D = co
	goto l
G:
	ay = 9221120237041090560
	goto H
c:
	E = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
ar:
	cp = Fn9997(m, f)
	a = m.M
	E = cp
	goto m
J:
	aC = 9221120237041090560
	goto K
d:
	F = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
L:
	if base.F64_ge(g, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
as:
	cq = Fn9997(m, g)
	a = m.M
	F = cq
	goto n
M:
	aG = 9221120237041090560
	goto N
e:
	G = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto o
O:
	if base.F64_ge(h, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
at:
	cr = Fn9997(m, h)
	a = m.M
	G = cr
	goto o
P:
	aK = 9221120237041090560
	goto Q
f:
	H = aL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto p
R:
	if base.F64_ge(i, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
au:
	cs = Fn9997(m, i)
	a = m.M
	H = cs
	goto p
S:
	aO = 9221120237041090560
	goto T
g:
	I = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
U:
	if base.F64_ge(j, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
av:
	ct = Fn9997(m, j)
	a = m.M
	I = ct
	goto q
V:
	aS = 9221120237041090560
	goto W
h:
	J = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
X:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
aw:
	cu = Fn9997(m, k)
	a = m.M
	J = cu
	goto r
Y:
	aV = 9221120237041090560
	goto Z
t:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a1
	a2 = 4683528108186271744
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a2
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	Fn8736(m, b+1040, b+504, b+488)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if bB == 0 {
		goto ap
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	Fn9166(m, b+1040, b+472, 127936, b+456, 2966136, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cN
	V = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto ax
	}
	o = V
ay:
	if o == 0 {
		p = V
		goto az
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bD
az:
	if p == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[5])))
	if int32(uint32(y)>>16) != p {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + bE
	X = y & 65535
	Y = X << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cP
	dT = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dT
aA:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	Fn9876(m, b+1040, b+424, b+408, b+392, b+376)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto i
ab:
	if K == 0 {
		goto i
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cF
	bz = Fn10003(m, b+520)
	a = m.M
	if bz == 0 {
		goto i
	}
	goto t
ax:
	o = base.I32_trunc_sat_f64_u(dS)
	goto ay
w:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cR
	Fn9162(m, b+1040, b+440, 244976, 2966208)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto aA
ac:
	q = base.I32_trunc_sat_f64_u(dU)
	goto ad
u:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	Fn9162(m, b+1040, b+360, 244464, 2966280)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto af
ai:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dB
	ah = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dC == 7 {
		goto aB
	}
	u = ah
aC:
	if u == 0 {
		v = ah
		goto aD
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bX
aD:
	if v == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[6])))
	if int32(uint32(B)>>16) != v {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ai = c + bY
	aj = B & 65535
	ak = aj << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dD
	dZ = *(*float64)(unsafe.Add(a, uint32(ai+ak+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dZ
y:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 4687658973371826176
	w = b + 808
	goto ao
ak:
	s = base.I32_trunc_sat_f64_u(dW)
	goto al
v:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	Fn9162(m, b+1040, b+88, 245008, 2966712)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto an
aB:
	u = base.I32_trunc_sat_f64_u(dY)
	goto aC
x:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	Fn9162(m, b+1040, b+72, 245008, 2966784)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aR, a, aS, aT, aU, n, g, f, h, aV, s, aW, aX, aY, aZ, a0 int32
	var a1, t, d, a2, u, a3, a4, a5, a6, i, o, v, w, a7, a8, p int32
	var a9, ba, bb, bc, j, k, x, bd, y, be, c, z, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var e, A, b0, b1, b2, B, C, b3, b4, b5, b6, D, q, l, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, E, ch, ci, cj, ck, cl, cm, cn int64
	var r, co, F, G, H, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, I, cC, cD, cE, J, cF, K, L, cG, cH, cI, cJ, N, O int64
	var P, cK, cL, cM, Q, R, S, cN, cO, cP, T, U, V, cQ, cR, cS int64
	var W, X, Y, cT, cU, cV, Z, aa, ab, cW, cX, cY, ac, ad, ae, cZ int64
	var c0, c1, af, ag, ah, c2, c3, c4, ai, aj, ak, c5, c6, c7, al, am int64
	var an, c8, c9, da, ao, ap, aq, db, dc, dd, ar, as, at, de, df, dg int64
	var au, av, aw, dh, di, dj, ax, ay, az, dk, dl, dm, aA, aB, aC, dn int64
	var do, dp, aD, aE, aF, dq, dr, ds, aG, aH, aI, dt, du, dv, aJ, aK int64
	var aL, dw, dx, dy, aM, aN, aO, dz, dA, dB, dC, dD, dE, dF, aP int64
	var dG, dH, dI, aQ float64
	aR = m.G0
	a = aR - 4144
	m.G0 = a
	if 33030144 <= uint32(a+2096) {
		goto b
	}
	aS = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aS-(a+2096)) < 131073 {
		goto b
	}
	Fn8678(m, a+2096)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e
	aU = 0
	n = 2
	g = Fn10114(m, aU, n)
	b = m.M
	Fn9120(m, a+2064, n)
	b = m.M
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	dG = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	h = f + base.I32_trunc_sat_f64_u(dG)
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(n)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4607182418800017408
	aV = 1
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(aV)
	s = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[7])))
	if s != 0 {
		goto d
	}
	aW = Fn10115(m, 441272)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(aW)
	A = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = A
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b2
	Fn9394(m, a+2080, a+1296, 2260608, a+1280)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = B
	C = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = C
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = B
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = b6
	Fn9304(m, a+2080, a+1264, a+1248, a+1232)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = D
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = D
	if base.I32_wrap_i64(q) == 0 {
		goto f
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = l
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = l
	Fn9166(m, a+2048, a+1216, 441296, a+1200, 3774624, 1)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if a0 == 0 {
		goto g
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cc
	Fn9166(m, a+1936, a+1184, 6328, a+1168, 3774696, 1)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ce
	t = 5
	Fn9120(m, a+1936, t)
	b = m.M
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cg
	dH = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	d = f + base.I32_trunc_sat_f64_u(dH)
	a2 = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(a2)
	*(*int32)(unsafe.Add(b, uint32(d)+17)) = 16843009
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = -4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = -4609434218613702656
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = -4607182418800017408
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(t)
	u = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[8])))
	if u != 0 {
		goto h
	}
	a3 = Fn10115(m, 441416)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_convert_i32_u(a3)
	E = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = E
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cj
	Fn9394(m, a+1936, a+1152, 2260680, a+1136)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	a5 = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if a5 == 0 {
		goto j
	}
	ck = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cn
	Fn9166(m, a+1936, a+1120, 441296, a+1104, 3774768, 1)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = r
	co = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = co
	dI = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	i = f + g
	*(*uint8)(unsafe.Add(b, uint32(i)+32)) = uint8(r)
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = dI
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto k
	}
	Fn10056(m, g)
	b = m.M
k:
	o = 0
	v = Fn10106(m, o, 2)
	b = m.M
	w = f + v
	*(*int32)(unsafe.Add(b, uint32(w))) = o
	aQ = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = aQ
	a7 = 72
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(a7)
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = aQ
	Fn10056(m, g)
	b = m.M
	a8 = int32(*(*uint8)(unsafe.Add(b, _consts[9])))
	p = o
l:
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(p)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = F
	G = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = G
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = H
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cp
	Fn8883(m, a+1936, a+1088, a+1072)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cr
	ba = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if ba == 0 {
		goto m
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ct
	Fn10157(m, a+2016, a+1056, 111680, 3774840)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cz
	Fn9870(m, a+1936, a+1040, a+1024, a+1008)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
	y = p + 2
	if y != 64 {
		p = y
		goto l
	}
	be = 0
	c = *(*int32)(unsafe.Add(b, _consts[10]))
	z = c + 2923
	bf = Fn10113(m, z, be)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(bf)
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = J
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cF
	Fn10157(m, a+2080, a+944, 376, 3775776)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = K
	L = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = K
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cJ
	Fn9136(m, a+1936, a+928, a+912, a+896, 0)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn10113(m, c+2924, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(bi)
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = N
	O = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = P
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cM
	Fn9430(m, a+1936, a+880, a+864, a+848)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn10113(m, c+2930, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = base.F64_convert_i32_u(bk)
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = Q
	R = 4691335740255109120
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = S
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cP
	Fn9430(m, a+1936, a+832, a+816, a+800)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn10113(m, c+2931, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(bm)
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = T
	U = 4691336290010923008
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cS
	Fn9430(m, a+1936, a+784, a+768, a+752)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, c+2932, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_convert_i32_u(bo)
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = W
	X = 4691336839766736896
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Y
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cV
	Fn9430(m, a+1936, a+736, a+720, a+704)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn10113(m, c+2933, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = base.F64_convert_i32_u(bq)
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = Z
	aa = 4691332441720225792
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ab
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cY
	Fn9430(m, a+1936, a+688, a+672, a+656)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn10113(m, c+2934, g)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(bs)
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ac
	ad = 4691336564888829952
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ae
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c1
	Fn9430(m, a+1936, a+640, a+624, a+608)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn10113(m, c+2935, g)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(bu)
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = af
	ag = 4691336015133016064
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ah
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c4
	Fn9430(m, a+1936, a+592, a+576, a+560)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn10113(m, c+2936, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(bw)
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ai
	aj = 4691337114644643840
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ak
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c7
	Fn9430(m, a+1936, a+544, a+528, a+512)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn10113(m, c+2937, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(by)
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = al
	am = 4691337526961504256
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = an
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = da
	Fn9430(m, a+1936, a+496, a+480, a+464)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn10113(m, c+2938, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(bA)
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ao
	ap = 4691337801839411200
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aq
	db = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dd
	Fn9430(m, a+1936, a+448, a+432, a+416)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn10113(m, c+2939, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(bC)
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ar
	as = 4691338214156271616
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = at
	de = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dg
	Fn9430(m, a+1936, a+400, a+384, a+368)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn10113(m, c+2940, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(bE)
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = au
	av = 4691338489034178560
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aw
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dj
	Fn9430(m, a+1936, a+352, a+336, a+320)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn10113(m, c+2941, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(bG)
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ax
	ay = 4676594587861516288
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = az
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dm
	Fn9430(m, a+1936, a+304, a+288, a+272)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn10113(m, c+2942, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(bI)
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	aB = 4691339176228945920
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aC
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dp
	Fn9430(m, a+1936, a+256, a+240, a+224)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn10113(m, c+2943, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(bK)
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aD
	aE = 4691338763912085504
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aF
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ds
	Fn9430(m, a+1936, a+208, a+192, a+176)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn10113(m, c+2944, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(bM)
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	aH = 4691339588545806336
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aI
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dv
	Fn9430(m, a+1936, a+160, a+144, a+128)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn10113(m, c+2945, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(bO)
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aJ
	aK = 4691340000862666752
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dy
	Fn9430(m, a+1936, a+112, a+96, a+80)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn10113(m, c+2946, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(bQ)
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aM
	aN = 4691340413179527168
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aO
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dB
	Fn9430(m, a+1936, a+64, a+48, a+32)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(b, uint32(a)+2008))
	if bS == 6 {
		goto n
	}
	bT = Fn10113(m, z, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(bT)
n:
	bU = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bU == 0 {
		goto o
	}
	dC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a))) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dF
	Fn9166(m, a+1936, a+16, 6328, a, 3784344, 1)
	b = m.M
	bV = m.ExcPending
	if bV == 0 {
		aP = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aP
		*(*int64)(unsafe.Add(b, uint32(l0))) = aP
		m.G0 = a + 4144
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(s)
	goto e
o:
	Fn10017(m, 42, 96824)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(u)
	goto i
m:
	j = Fn10049(m, a8, 72)
	b = m.M
	k = f + j
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = j + 16
	x = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = x
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cB
	Fn10109(m, j, x, a+992)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(k))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(j)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = I
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cE
	Fn9301(m, a+1936, a+976, a+960)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aE, a, aF, aG, g, n, aH, aI, e, d, aJ, aK, w, x, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, aX, y, aY, z, A int32
	var B, aZ, C, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, h int32
	var br, E, bs int32
	var c, bt, bu, F, G, bv, bw, H, I, J, f, K, bx, by, bz, bA int64
	var bB, bC, bD, i, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, L, bO int64
	var bP, p, bQ, bR, bS, bT, bU, N, O, bV, bW, bX, q, P, Q, R int64
	var S, bY, bZ, b0, b1, j, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var T, cc, cd, U, V, W, X, ce, cf, cg, ch, Y, Z, aa, ab, ci int64
	var cj, ck, cl, ac, cm, cn, co, cp, cq, cr, cs, ct, cu, ad, k, cv int64
	var cw, cx, cy, cz, cA, cB, cC, ae, af, r, s, ag, ah, cD, cE, ai int64
	var aj, cF, cG, cH, cI, cJ, cK, cL, cM, ak, cN, cO, al, am, an, ao int64
	var cP, cQ, cR, cS, cT, cU, ap, aq, t, u, ar, as, cV, cW, cX, cY int64
	var at, au, cZ, c0, c1, c2, c3, c4, av, aw, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, l, dj, dk, dl, dm, dn, ax, do int64
	var dp, dq, dr, ds, dt int64
	var du, dv, dw, v, dx, dy, dz, dA, ay, az, dB, dC, aA, dD, aB, aC float64
	var dE, dF, dG, aD float64
	aE = m.G0
	a = aE - 3728
	m.G0 = a
	if 33030144 <= uint32(a+1680) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aF-(a+1680)) < 131073 {
		goto g
	}
	Fn8678(m, a+1680)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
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
	g = Fn10114(m, l1, 2)
	b = m.M
	bt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bu
	n = 0
	aH = Fn10129(m, a+1120, n, n)
	b = m.M
	if aH == n {
		goto q
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aI == 0 {
		goto r
	}
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = F
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = F
	bv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bw
	Fn10004(m, l0, a+1104, a+1088)
	b = m.M
b:
	m.G0 = a + 3728
	return
a:
	return
q:
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = H
	I = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = I
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + g
	aJ = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	Fn1387(m, a+1664, aJ, a+1072)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = du
	J = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto s
	}
	Fn10056(m, g)
	b = m.M
s:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	x = e + w
	dv = *(*float64)(unsafe.Add(b, uint32(x)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 195
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(w)
	K = int64(*(*uint8)(unsafe.Add(b, uint32(x)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = K
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bz
	Fn9870(m, a+1600, a+1056, a+1040, a+1024)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bB
	Fn9115(m, a+1584, a+1008)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bD
	Fn10116(m, a+992)
	b = m.M
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = i
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bF
	aN = Fn9956(m, a+976, a+960, 0)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(b, _consts[10]))
u:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bH
	Fn9957(m, a+1568, a+944)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bJ
	aR = Fn9958(m, a+928)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto v
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bL
	Fn9477(m, a+1280, a+912)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bN
v:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if L == 0 {
		goto h
	}
	if L != 7 {
		goto w
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		goto h
	}
w:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bP
	Fn10157(m, a+1280, a+896, 97528, 3658416)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	p = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	o = base.I32_wrap_i64(p)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(o)
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = v
	if uint32(o) < 3 {
		goto x
	}
	Fn10056(m, g)
	b = m.M
x:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bR
	Fn10157(m, a+1552, a+880, 3152, 3658488)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = p
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bU
	N = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	Fn8774(m, a+1280, a+864, a+848)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	if base.F64_eq(dy, float64(0)) != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(b, uint32(d)))
	y = e + aX
	dz = *(*float64)(unsafe.Add(b, uint32(y)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = dz
	O = int64(*(*uint8)(unsafe.Add(b, uint32(y)+192)))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = O
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bX
	Fn9888(m, a+1504, a+768, a+752)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if q == 0 {
		goto i
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	z = base.I32_trunc_sat_f64_u(dA)
	if q != 7 {
		goto z
	}
	if z == 0 {
		goto i
	}
z:
	A = Fn10114(m, g, 1)
	b = m.M
	B = e + A
	*(*uint8)(unsafe.Add(b, uint32(B)+16)) = uint8(o)
	*(*float64)(unsafe.Add(b, uint32(B)+8)) = v
	aZ = Fn10113(m, aP+2518, A)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(aZ)
	C = base.I32_wrap_i64(q)
	if C == 81 {
		goto A
	}
	if C != 72 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(e+z)+12))
	if a0 == 0 {
		goto C
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = P
	Fn10157(m, a+1424, a+592, 97256, 3658560)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = R
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = b1
	Fn9870(m, a+1456, a+576, a+560, a+544)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = b9
j:
	D = *(*int32)(unsafe.Add(b, uint32(a)+1480))
	if D == 81 {
		goto E
	}
	if D != 72 {
		goto F
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	bd = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(dD))+12))
	if bd == 0 {
		goto G
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	Fn10157(m, a+1280, a+288, 97264, 3658632)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = s
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ag
	ah = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cE
	Fn9870(m, a+1440, a+272, a+256, a+240)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
H:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cK
k:
	av = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if aw&4294967167 != 67 {
		goto I
	}
	if av&4294967167 != 67 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c8
	Fn10122(m, a+1280, a+96, a+80)
	b = m.M
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = da
l:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = di
J:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	bo = Fn9956(m, a+64, a+48, 0)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto u
	}
t:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if dl != 0 {
		goto K
	}
	dG = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		goto L
	}
K:
	Fn10117(m)
	b = m.M
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dn
	Fn9116(m, a+1280, a+32)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
L:
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if ax&-129 != 67 {
		goto M
	}
	h = -32
N:
	br = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[11])))
	if br != base.I32_trunc_sat_f64_u(aD) {
		goto O
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[12]))) = 0
O:
	E = h + 4
	if E != 0 {
		h = E
		goto N
	}
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ax
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = aD
	bs = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bs == 0 {
		goto P
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dr
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto b
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
m:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cC
	goto j
d:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = k
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = k
	Fn9106(m, a+1280, a+640, a+624, a+608)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cA
	goto m
i:
	Fn10017(m, 42, 97192)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if ac&4294967167 != 67 {
		goto Q
	}
	if N&4294967167 != 67 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cp
	Fn10122(m, a+1280, a+800, a+784)
	b = m.M
R:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	ad = cu
	aA = dC
S:
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = aA
	goto J
B:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = Y
	Fn10157(m, a+1392, a+480, 97256, 6210528)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aa
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cl
	Fn9870(m, a+1472, a+464, a+448, a+432)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto j
A:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cb
	Fn8778(m, a+1248, a+736)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(T+-1) {
		goto T
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto n
	}
	goto d
C:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = j
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	Fn8733(m, a+1280, a+528, a+512, a+496)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = b7
	goto D
n:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = U
	Fn10157(m, a+1376, a+704, 97256, 6210456)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = W
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ch
	Fn9870(m, a+1408, a+688, a+672, a+656)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto m
T:
	if T == 0 {
		goto d
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cd
	a4 = Fn10003(m, a+720)
	b = m.M
	if a4 == 0 {
		goto d
	}
	goto n
e:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ct
	Fn9559(m, a+1280, a+832, a+816)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto R
Q:
	if ac != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	ad = 1
	aA = base.F64_add(dB, dx)
	goto S
o:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c4
	goto k
f:
	at = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = au
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	Fn9179(m, a+1280, a+320, a+304)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c2
	goto o
F:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ap
	Fn10157(m, a+1280, a+192, 97264, 6210672)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = t
	ar = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cW
	Fn9870(m, a+1280, a+176, a+160, a+144)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cY
	goto k
E:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cM
	Fn8778(m, a+1184, a+416)
	b = m.M
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(ak+-1) {
		goto U
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto p
	}
	goto f
G:
	ai = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aj
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aj
	Fn9192(m, a+1280, a+224, a+208)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cI
	goto H
p:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = al
	Fn10157(m, a+1360, a+384, 97264, 6210600)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cS
	Fn9870(m, a+1280, a+368, a+352, a+336)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cU
	goto o
U:
	if ak == 0 {
		goto f
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cO
	bh = Fn10003(m, a+400)
	b = m.M
	if bh == 0 {
		goto f
	}
	goto p
c:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = de
	Fn9559(m, a+1280, a+128, a+112)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dg
	goto l
I:
	if aw != 1 {
		goto c
	}
	if av != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	dF = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(dE, dF)
	goto l
P:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dt
	goto b
}
func Fn2135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, bf, bg, bh, D, E, bi, y, bj, bk, Z, bl, bm, bn, aa int64
	var bo, bp, bq, br, bs, j, ab, z, bt, bu, bv, ac, ad, bw, bx, by int64
	var p, bz, bA, bB, bC, bD, bE, bF, bG, f, bH, bI, bJ, bK, ae, bL int64
	var bM, bN, bO, bP, bQ, bR, af, ag, bS, bT, ah, ai, bU, bV, bW, bX int64
	var bY, bZ, F, b0, b1, b2, b3, aj, b4, b5, b6, b7, G, b8, b9, H int64
	var ca, ak, cb, cc, cd, ce, cf, cg, al, I, ch, ci, cj, ck, cl, k int64
	var am, J, cm, cn, co, cp, cq, q, an, K, cr, cs, ct, cu, cv, r int64
	var cw, cx, cy, cz, cA, cB, ao, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, ap, aq, ar, as, cM, L, at, au, av, cN, N, aw, ax, ay, cO int64
	var O, az, aA, aB, cP, P, aC, aD, aE, cQ, Q, aF, aG, aH, cR, R int64
	var aI, aJ, cS, cT int64
	var cU, b, aK, s, cV, cW, aL, cX, cY, A, cZ, c0, aM, c1, c2, c3 int32
	var c4, aN, c5, c6, c7, aO, c8, c9, aP, S, aQ, da, aR, aS, aT, db int32
	var T, dc, dd, U, B, de, df, dg, dh, di, dj, t, dk, aU, dl, aV int32
	var aW, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aX int32
	var dA, aY, dB, dC, dD, dE, aZ, dF, dG, dH, dI, dJ, dK, u, C, dL int32
	var d, a0, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, V, dW, a1, dX, dY, dZ, d0, l, d1, a2, d2, v, g, a3, d3 float64
	var n, w, a4, d4, a5, a6, d5, d6, W, a7, a8, d7, e, X, a9, ba float64
	var d8, h, Y, bb, bc, d9, i, ea, bd, be, x float64
	_ = c0
	c = 0
	cU = m.G0
	b = cU - 896
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aK != 0 {
		goto K
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= cV {
		goto L
	}
	D = -2251799813685248
M:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
r:
	E = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	V = float64(0)
	y = 2
	aM = base.I32_wrap_i64(E)
	if uint32(aM&-5) < 3 {
		j = y
		l = V
		goto b
	}
	if aM&-129 == 67 {
		j = y
		l = V
		goto b
	}
	if E&4294967295 != 7 {
		goto N
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(dW) == 0 {
		j = y
		l = V
		goto b
	}
N:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	Fn8719(m, b+880, b+592)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a1 = float64(0)
	dX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(dX, a1) != 0 {
		j = y
		l = a1
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if Z == 0 {
		goto O
	}
	if Z != 7 {
		goto s
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(dY) != 0 {
		goto s
	}
O:
	Fn10017(m, 42, 96968)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	de = Fn9956(m, b+480, b+464, U)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	dg = Fn9958(m, b+448)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(di)+148)) = dg
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bG
	Fn9957(m, b+880, b+432)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+888))
	g = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if de == 0 {
		goto P
	}
	if U != 2 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
c:
	m.G0 = b + 896
	return
u:
	S = l1 + 64
R:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aQ
	da = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if da == aQ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bw == 38 {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 1
U:
	T = S
V:
	bx = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	dc = *(*int32)(unsafe.Add(a, _consts[14]))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dd == 1 {
		goto R
	}
	U = dc
	B = aP
	p = ad
	v = a2
	goto t
K:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bg
	if aK != 1 {
		goto W
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	dV = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	aP = cX
	ad = bh
	a2 = dV
	goto u
L:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l1+cW)+168))
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = o
		goto r
	}
	if o&4398046511104 == 0 {
		D = o
		goto M
	}
	aL = b + 880
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	goto r
W:
	cY = m.G0
	A = cY - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(A))) = 33554836
	cZ = *(*int32)(unsafe.Add(a, _consts[13]))
	c0 = Fn9991(m, cZ, 33554854, A)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = c7 + s
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+160)))
	d1 = *(*float64)(unsafe.Add(a, uint32(aO)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d1
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	Fn9870(m, b+832, b+528, b+512, b+496)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if c9 != 1 {
		U = c6
		B = s
		p = j
		v = l
		goto t
	}
	aP = s
	ad = j
	a2 = l
	goto u
a:
	return
s:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bm
	Fn10157(m, b+848, b+576, 517656, 4428096)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(s)
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = c4 + s
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+144)))
	d0 = *(*float64)(unsafe.Add(a, uint32(aN)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	Fn2134(m, b+880, b+560, b+544)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bs
	j = bn
	l = dZ
	goto b
S:
	db = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = db
	goto U
T:
	d2 = *(*float64)(unsafe.Add(a, uint32(S)))
	aR = base.I32_trunc_sat_f64_u(d2)
	if aR != 0 {
		goto X
	}
	aS = 2
Y:
	*(*int32)(unsafe.Add(a, _consts[14])) = aS
	if aR != 0 {
		goto Z
	}
	aT = l1 + 48
aa:
	T = aT
	goto V
X:
	aS = 1
	goto Y
Z:
	aT = S
	goto aa
d:
	Fn10017(m, 42, 243456)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 97192)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	if 1 < uint64(f+-1) {
		goto ab
	}
	a3 = float64(0)
	if base.F64_gt(g, a3)|base.F64_lt(g, a3) != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = g
w:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bO
	Fn10157(m, b+880, b+400, 149184, 4428240)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d3
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	Fn10157(m, b+880, b+384, 511360, 4428312)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = af
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	Fn10157(m, b+880, b+368, 451688, 4428384)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ah
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	Fn10157(m, b+816, b+352, 482320, 4428456)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	Fn10157(m, b+880, b+336, 514464, 4428528)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	n = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = n
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	Fn10157(m, b+880, b+320, 513840, 4428600)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	w = *(*float64)(unsafe.Add(a, uint32(b)+880))
	dv = Fn10129(m, b+304, 514432, 7)
	a = m.M
	if dv == 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p
	if 1 < uint64(p+-1) {
		goto ac
	}
	a4 = float64(0)
	if base.F64_gt(v, a4)|base.F64_lt(v, a4) != 1 {
		goto f
	}
x:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	Fn10157(m, b+880, b+272, 262352, 4428672)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d4
	if 1 < uint64(G+-1) {
		goto ad
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto g
	}
y:
	H = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ca
	if H == 0 {
		goto v
	}
	if H != 7 {
		goto ae
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(d5) == 0 {
		goto v
	}
ae:
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	dC = Fn10113(m, dB+4574, B)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(dC)
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	Fn9892(m, b+880, b+240, b+224)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = dE + B
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	d6 = *(*float64)(unsafe.Add(a, uint32(aZ)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d6
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	al = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(al+-1) {
		goto af
	}
	W = float64(0)
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_gt(a7, W)|base.F64_lt(a7, W) == 1 {
		goto z
	}
	k = 0
	e = W
h:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	am = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(am+-1) {
		goto ag
	}
	X = float64(0)
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(a9, X)|base.F64_lt(a9, X) == 1 {
		goto A
	}
	q = 0
	h = X
i:
	an = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(an+-1) {
		goto ah
	}
	Y = float64(0)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_gt(bb, Y)|base.F64_lt(bb, Y) == 1 {
		goto B
	}
	r = 0
	i = Y
j:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	u = b + 656
	C = b + 112
	dL = m.G0
	d = dL - 48
	m.G0 = d
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if a0 == 6 {
		goto ai
	}
	if a0 != 33 {
		goto aj
	}
	cy = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cz
	Fn8721(m, d+32, d+16)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = cB
	Fn8779(m, u, d)
	a = m.M
C:
	m.G0 = d + 48
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ao+-1) {
		goto ak
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+656))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto D
	}
	goto d
P:
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = p
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = f
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = g
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bI
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = B
	t = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if t == 0 {
		goto k
	}
	dk = 0
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	if aU == dk {
		goto k
	}
	if uint32(t) < uint32(aU) {
		goto al
	}
	dl = *(*int32)(unsafe.Add(a, _consts[17]))
	aV = int32(uint32(t) >> 5)
	aW = dl + aV&134217472 + aV&224
	bJ = *(*int64)(unsafe.Add(a, uint32(aW)))
	bK = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	if bJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(t)>>4)))%64))&(bK^-1) == 0 {
		goto k
	}
al:
	dm = *(*int32)(unsafe.Add(a, _consts[18]))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(t)>>9)))) = uint8(dn)
k:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto c
am:
	Fn10017(m, 42, 96968)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = g
	if f != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto am
	}
	goto w
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ab:
	if f == 0 {
		goto e
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	do = Fn10003(m, b+416)
	a = m.M
	if do != 0 {
		goto an
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ac:
	if p == 0 {
		goto f
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	dw = Fn10003(m, b+288)
	a = m.M
	if dw != 0 {
		goto x
	}
	goto f
g:
	aX = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = Fn10106(m, aX, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA+aY))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aY)
	goto y
ad:
	if G == 0 {
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	dz = Fn10003(m, b+256)
	a = m.M
	if dz != 0 {
		goto y
	}
	goto g
z:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	Fn10157(m, b+880, b+192, 482192, 4428888)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	k = cl
	e = d7
	goto h
af:
	I = 0
	a8 = float64(0)
	if al == I {
		k = I
		e = a8
		goto h
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	dF = Fn10003(m, b+208)
	a = m.M
	if dF == 0 {
		k = I
		e = a8
		goto h
	}
	goto z
A:
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn10157(m, b+880, b+160, 482192, 4428960)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	q = cq
	h = d8
	goto i
ag:
	ba = float64(0)
	J = 0
	if am == J {
		q = J
		h = ba
		goto i
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	dH = Fn10003(m, b+176)
	a = m.M
	if dH == 0 {
		q = J
		h = ba
		goto i
	}
	goto A
B:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	Fn10157(m, b+704, b+128, 482192, 4429032)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	r = cv
	i = d9
	goto j
ah:
	bc = float64(0)
	K = 0
	if an == K {
		r = K
		i = bc
		goto j
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	dJ = Fn10003(m, b+144)
	a = m.M
	if dJ == 0 {
		r = K
		i = bc
		goto j
	}
	goto B
ai:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = *(*float64)(unsafe.Add(a, uint32(C)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+base.I32_trunc_sat_f64_u(ea))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(dO)>>4) & 1)
	goto C
aj:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto C
D:
	Fn9120(m, b+880, 4)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	Fn10157(m, b+688, b+80, 376, 4429104)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	Fn9306(m, b+880, b+64, b+48)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto l
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ao
	}
	ar = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(ar) {
		goto ap
	}
	as = ar
aq:
	L = as
E:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	at = k + -1
	if 3 < uint64(at) {
		goto m
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ar
	}
	au = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(au) {
		goto as
	}
	av = au
at:
	N = av
F:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	aw = q + -1
	if 3 < uint64(aw) {
		goto n
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto au
	}
	ax = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ax) {
		goto av
	}
	ay = ax
aw:
	O = ay
G:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	az = r + -1
	if 3 < uint64(az) {
		goto o
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto ax
	}
	aA = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aA) {
		goto ay
	}
	aB = aA
az:
	P = aB
H:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	aC = F + -1
	if 3 < uint64(aC) {
		goto p
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aA
	}
	aD = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aD) {
		goto aB
	}
	aE = aD
aC:
	Q = aE
I:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	aF = aj + -1
	if 3 < uint64(aF) {
		goto q
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aD
	}
	aG = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(aG) {
		goto aE
	}
	aH = aG
aF:
	R = aH
J:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	aI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	cS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn9895(m, l0, b+32, b+16, b, 6, b+608)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto c
ak:
	if ao == 0 {
		goto d
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	dP = Fn10003(m, b+96)
	a = m.M
	if dP == 0 {
		goto d
	}
	goto D
l:
	L = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto E
ao:
	if base.F64_ge(x, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto l
	}
aG:
	cM = Fn9997(m, x)
	a = m.M
	L = cM
	goto E
ap:
	as = 9221120237041090560
	goto aq
m:
	N = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto F
ar:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto m
	}
aH:
	cN = Fn9997(m, e)
	a = m.M
	N = cN
	goto F
as:
	av = 9221120237041090560
	goto at
n:
	O = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto G
au:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aI
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
aI:
	cO = Fn9997(m, h)
	a = m.M
	O = cO
	goto G
av:
	ay = 9221120237041090560
	goto aw
o:
	P = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto H
ax:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto o
	}
aJ:
	cP = Fn9997(m, i)
	a = m.M
	P = cP
	goto H
ay:
	aB = 9221120237041090560
	goto az
p:
	Q = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto I
aA:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto p
	}
aK:
	cQ = Fn9997(m, n)
	a = m.M
	Q = cQ
	goto I
aB:
	aE = 9221120237041090560
	goto aC
q:
	R = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto J
aD:
	if base.F64_ge(w, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto q
	}
aL:
	cR = Fn9997(m, w)
	a = m.M
	R = cR
	goto J
aE:
	aH = 9221120237041090560
	goto aF
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aM, b, aN, aO, aP, aQ, aR, aS, k, z, t, d, i, A, u, aT int32
	var v, B, g, aU, aV, aW, C, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, l, n, D, ba, bb, bc, bd, be, bf, o, p, E int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, q, r, F, bp, bq, br, G int32
	var bs, bt, H, j, I, bu, bv, bw, bx, by, bz, bA int32
	var c, bB, bC, bD, bE, bF, bG, J, bH, bI, bJ, bK, K, L, bL, bM int64
	var N, bN, bO, O, h, bP, bQ, bR, bS, P, Q, bT, R, bU, bV, bW int64
	var S, T, bX, bY, bZ, b0, U, b1, b2, b3, b4, V, W, X, Y, b5 int64
	var b6, Z, aa, ab, ac, b7, b8, b9, ca, cb, cc, cd, ce, ad, cf, cg int64
	var ae, ch, ci, af, cj, ck, cl, cm, cn, co, cp, ag, ah, cq, cr, ai int64
	var aj, cs, ct, ak, al, cu, cv, cw, cx, cy, cz, am, an, cA, cB, cC int64
	var cD, cE, cF, ao, cG, cH, cI, cJ, cK, cL, cM, ap, aq, cN, cO, ar int64
	var cP, cQ, cR, cS, cT, cU, as, cV, cW, at, au, av, aw, ax, ay, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, az, c5, c6, c7, c8, c9, aA, da, w int64
	var x, s, db, dc, dd, de, df, dg, dh, di, aB, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, e, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF int64
	var aC, aD, aE, f, aF, aG, dG, dH, aH, aI, aJ, aK, y, aL, dI, dJ float64
	var dK, dL float64
	_ = by
	aM = m.G0
	b = aM - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+1648)) < 131073 {
		goto g
	}
	Fn8678(m, b+1648)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	c = 0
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
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bG
	Fn2373(m, b+1632, b+1104, b+1088, b+1072)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(J+-1) {
		goto n
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto d
	}
o:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = L
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bM
	N = 4681413747326058496
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = L
	Fn9900(m, b+1616, b+1040, b+1024)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = 0
	z = 2
	t = Fn10106(m, k, z)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bO
	Fn10109(m, t, k, b+1008)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + d
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = O
	aE = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aE
	A = Fn10106(m, k, z)
	a = m.M
	u = d + A
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(A)
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if aT != 0 {
		goto p
	}
	aL = float64(0)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aL
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if br == 0 {
		goto r
	}
	G = d + l2
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(G)+64)))
	dI = *(*float64)(unsafe.Add(a, uint32(G)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	da = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	Fn10157(m, b+1360, b+240, 453560, 4040232)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = x
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	db = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
	Fn9870(m, b+1488, b+224, b+208, b+192)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = de
	H = 2
	Fn9120(m, b+1360, H)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dg
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	j = d + base.I32_trunc_sat_f64_u(dJ)
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = dK
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dh)
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dL
	di = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(di)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if I != 0 {
		goto s
	}
	bu = Fn10115(m, 453896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bu)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	Fn9394(m, b+1360, b+176, 2268816, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
t:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw == 0 {
		goto u
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	Fn10004(m, l0, b+144, b+128)
	a = m.M
c:
	m.G0 = b + 3696
	return
a:
	return
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR == 0 {
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto c
n:
	if J == 0 {
		goto d
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bI
	aQ = Fn10003(m, b+1056)
	a = m.M
	if aQ != 0 {
		goto o
	}
	goto d
v:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto c
p:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	f = float64(0)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto h
	}
	g = base.I32_trunc_sat_f64_u(f)
x:
	if 2147483646 < uint32(g) {
		goto i
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aU) <= uint32(g) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(aV) <= uint32(g) {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aW+g<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Q
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bT
	if base.I32_wrap_i64(Q) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aE
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = R
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bU
	Fn9424(m, b+1504, b+960, g)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
z:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bW
A:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	Fn10157(m, b+1536, b+944, 105576, 4038792)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	Fn9881(m, b+1328, b+928, b+912)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(U+-1) {
		goto B
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto j
	}
k:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	Fn10157(m, b+1360, b+480, 98144, 4039152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cO
	Fn9881(m, b+1216, b+464, b+448)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(ar+-1) {
		goto C
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto l
	}
b:
	y = base.F64_add(f, float64(1))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(y, base.F64_convert_i32_u(bq)) != 0 {
		f = y
		goto w
	}
	aL = y
	goto q
h:
	if base.F64_gt(f, float64(0)) != 0 {
		goto D
	}
	B = 0
E:
	g = B
	goto x
D:
	B = -1
	goto E
e:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = P
	goto f
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bS
	Fn9290(m, b+1520, b+992, b+976)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto A
y:
	if h&4398046511104 != 0 {
		C = b + 1360
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b4
	Fn10157(m, b+1360, b+880, 214592, 4038864)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	Fn10157(m, b+1360, b+864, 131160, 4038936)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = X
	a4 = Fn10129(m, b+848, 127328, 2)
	a = m.M
	if a4 == 0 {
		goto b
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b6
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dG))+12))
	if a5 == 0 {
		goto F
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	Fn10157(m, b+1440, b+832, 111680, 4039008)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	ac = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	Fn9900(m, b+1424, b+816, b+800)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	Fn9870(m, b+1472, b+784, b+768, b+752)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
G:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cp
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bb = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dH))+12))
	if bb == 0 {
		goto H
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	Fn10157(m, b+1360, b+656, 111680, 4039080)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cr
	ai = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ct
	Fn9900(m, b+1360, b+640, b+624)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = al
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	Fn9870(m, b+1360, b+608, b+592, b+576)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cz
	goto b
B:
	if U == 0 {
		goto k
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b2
	a1 = Fn10003(m, b+896)
	a = m.M
	if a1 == 0 {
		goto k
	}
	goto j
F:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cg
	ae = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	Fn9900(m, b+1456, b+736, b+720)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	l = Fn10049(m, v, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ci
	Fn10109(m, l, D, b+704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(l)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	Fn9301(m, b+1360, b+688, b+672)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cn
	goto G
H:
	am = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = an
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	Fn9900(m, b+1360, b+560, b+544)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cD
	o = Fn10049(m, v, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	Fn10109(m, o, E, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(o)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	Fn9301(m, b+1360, b+512, b+496)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cK
	goto b
l:
	cR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cU
	Fn2374(m, b+1408, l2, b+416, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(as+-1) {
		goto I
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto m
	}
	goto b
C:
	if ar == 0 {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cQ
	bj = Fn10003(m, b+432)
	a = m.M
	if bj == 0 {
		goto b
	}
	goto l
m:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bm == 0 {
		goto J
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = au
	av = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	Fn9303(m, b+1360, b+368, b+352, -378767545)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn9870(m, b+1360, b+336, b+320, b+304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c2
	goto b
I:
	if as == 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	bl = Fn10003(m, b+384)
	a = m.M
	if bl == 0 {
		goto b
	}
	goto m
J:
	q = Fn10049(m, v, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	Fn10109(m, q, F, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(q)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c7
	Fn9301(m, b+1360, b+272, b+256)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c9
	goto b
r:
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	by = Fn10113(m, bx+3455, l2)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dy = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	Fn2372(m, b+1568, b+112, l2, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA == 0 {
		goto K
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dD
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
s:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(I)
	goto t
u:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
	goto c
K:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	goto c
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, d, h, f, ax, ay, az, y, aA, aB, aC, aD, aE int32
	var z, j, aF, aG, aH, A, x, B, g, aI, C, aJ, aK, aL, aM, k int32
	var aN, D, l, aO, E, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, F, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, G, H, i, n, bj, e, I, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, J, o, bx, by, bz, bA int32
	var c, K, L, bB, bC, N, bD, bE, O, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, P, Q, R, bS, bT, bU, bV, bW, bX, S int64
	var bY, bZ, b0, b1, b2, p, b3, b4, b5, b6, b7, b8, T, b9, ca, cb int64
	var q, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, U int64
	var cq, cr, cs, ct, cu, r, cv, s, cw, cx, cy, cz, cA, cB, cC, cD int64
	var V, cE, cF, cG, cH, cI, cJ, cK, cL, cM, W, t, cN, cO, cP, cQ int64
	var cR, cS, cT, X, cU, Y, Z, aa, ab, cV, cW, cX, cY, cZ, c0, ac int64
	var c1, c2, c3, c4, c5, c6, c7, ad, c8, ae, c9, da, db, dc, dd, af int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, ag, ah, do, dp, dq, dr int64
	var u, ds, v, dt, du, dv, dw, dx, dy, dz, dA, ai, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, aj, ak, al, w, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, am, an, dS, ao, dT, dU, dV, dW, dX, dY, ap, dZ, d0, d1 float64
	var d2, d3, aq, d4, d5, d6, d7, ar, as, d8, d9, at, ea, eb float64
	au = m.G0
	b = au - 3728
	m.G0 = b
	if 33030144 <= uint32(b+1680) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+1680)) < 131073 {
		goto d
	}
	Fn8678(m, b+1680)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l1, 2)
	a = m.M
	f = d + h
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = dQ
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto l
	}
	Fn10056(m, h)
	a = m.M
l:
	dR = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dR
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bC
	Fn10157(m, b+1664, b+1192, 751120, 5563104)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(N+-1) {
		goto n
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bR
	Fn10157(m, b+1408, b+1064, 743256, 5563320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = P
	aE = Fn10129(m, b+1048, 683032, 8)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	j = d + z
	ao = base.F64_convert_i32_u(z)
	if aE == 0 {
		goto o
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	dT = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = R
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bS
	Fn10157(m, b+1616, b+1032, 721928, 5563392)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bU
	Fn10157(m, b+1584, b+1016, 244040, 5563464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bW
	Fn10157(m, b+1552, b+1000, 3152, 5563536)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	A = 0
	x = 2
	B = Fn10106(m, A, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+B))) = A
	Fn9120(m, b+1536, x)
	a = m.M
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	g = d + base.I32_trunc_sat_f64_u(dV)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bX)
	aI = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dU
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if C != 0 {
		goto p
	}
	aJ = Fn10115(m, 751136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aJ)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = S
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b0
	Fn9394(m, b+1408, b+984, 2495616, b+968)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
q:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(d+aL)))
	k = d + aM
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b1
	dW = *(*float64)(unsafe.Add(a, uint32(k)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dW
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b2
	dX = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dX
	Fn9120(m, b+1488, 2)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = p
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b8
	Fn9876(m, b+1472, b+952, b+936, b+920, b+904)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = 2
	Fn9120(m, b+1456, D)
	a = m.M
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	l = d + base.I32_trunc_sat_f64_u(dY)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aO)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if E != 0 {
		goto r
	}
	aP = Fn10115(m, 751168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(aP)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cb
	Fn9394(m, b+1408, b+888, 2495688, b+872)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
s:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = q
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ch
	Fn9876(m, b+1440, b+856, b+840, b+824, b+808)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cp
	Fn9876(m, b+1568, b+792, b+776, b+760, b+744)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if aT != 33 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, _consts[23]))
	if aU != 0 {
		ap = float64(87832)
		goto u
	}
	aV = Fn9365(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ap = base.F64_convert_i32_u(aV)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ap
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cs
	Fn9164(m, b+1408, b+712, b+696)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
v:
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_eq(dZ, float64(0)) != 0 {
		goto w
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = r
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cv
	if r == 0 {
		goto g
	}
	if r != 7 {
		goto x
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto g
	}
x:
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = Fn10113(m, a0+6165, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(a1)
	if base.I32_wrap_i64(r) != 32 {
		goto y
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	Fn8768(m, b+1408, b+536, b+520, b+504)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cB
z:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
b:
	m.G0 = b + 3728
	return
a:
	return
c:
	Fn10017(m, 42, 243456)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 97192)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 97192)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	y = d + az
	O = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	dS = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bF
	Fn10157(m, b+1616, b+1160, 721928, 5563176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bH
	Fn10157(m, b+1584, b+1144, 244040, 5563248)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bP
	Fn9876(m, l0, b+1128, b+1112, b+1096, b+1080)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
n:
	if N == 0 {
		goto f
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bE
	ay = Fn10003(m, b+1176)
	a = m.M
	if ay == 0 {
		goto f
	}
	goto e
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	d3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cU
	Fn10157(m, b+1632, b+488, 721928, 5563608)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	Fn10157(m, b+1600, b+472, 244040, 5563680)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	Fn9876(m, b+1424, b+456, b+440, b+424, b+408)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if ba != 33 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, _consts[23]))
	if bb != 0 {
		aq = float64(87832)
		goto B
	}
	bc = Fn9365(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aq = base.F64_convert_i32_u(bc)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aq
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	Fn9164(m, b+1408, b+376, b+360)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
C:
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_eq(d4, float64(0)) != 0 {
		goto D
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c7
	Fn10157(m, b+1408, b+264, 135208, 5563752)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ad
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c8
	if base.I32_wrap_i64(ad) != 2 {
		goto i
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(d5) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(G)
	H = d + G
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[24]))))
	d6 = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
	i = b + 1264
	n = b + 136
	bj = m.G0
	e = bj - 48
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if I == 6 {
		goto E
	}
	if I != 33 {
		goto F
	}
	da = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = db
	Fn8721(m, e+32, e+16)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dd
	Fn8779(m, i, e)
	a = m.M
j:
	m.G0 = e + 48
	af = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(af+-1) {
		goto G
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto k
	}
	goto c
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(C)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(E)
	goto s
t:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cu
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9034(m, b+1408, b+728, 32, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto v
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = d + a5
	W = int64(*(*uint8)(unsafe.Add(a, uint32(F)+64)))
	d2 = *(*float64)(unsafe.Add(a, uint32(F)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = t
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cT
	Fn9933(m, l0, b+680, b+664, b+648, b+632, b+616)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
y:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cD
	Fn10157(m, b+1408, b+600, 54560, 6300312)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = d1
	V = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cI
	Fn9870(m, b+1408, b+584, b+568, b+552)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cK
	goto z
A:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c5
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9034(m, b+1408, b+392, 32, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
D:
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aj
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	at = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = at
	o = d + J
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aj
	ea = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ea
	al = int64(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	eb = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eb
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = al
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dP
	Fn9933(m, l0, b+344, b+328, b+312, b+296, b+280)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ds
	if u == 0 {
		goto h
	}
	if u != 7 {
		goto H
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(d8) == 0 {
		goto h
	}
H:
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	bt = Fn10113(m, bs+6166, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bt)
	if base.I32_wrap_i64(u) != 32 {
		goto I
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = v
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	Fn8768(m, b+1408, b+184, b+168, b+152)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dy
J:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*float64)(unsafe.Add(a, uint32(n)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(d7))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bm)>>4) & 1)
	goto j
F:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto j
k:
	Fn9120(m, b+1408, 2)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	Fn10157(m, b+1584, b+104, 376, 5563824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	Fn9306(m, b+1408, b+88, b+72)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = -2251799813685248
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	do = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn9895(m, b+1248, b+56, b+40, b+24, 0, b+1240)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	Fn10015(m, b+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if af == 0 {
		goto c
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = df
	bn = Fn10003(m, b+120)
	a = m.M
	if bn == 0 {
		goto c
	}
	goto k
I:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	Fn10157(m, b+1408, b+248, 54560, 6300384)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = d9
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dF
	Fn9870(m, b+1408, b+232, b+216, b+200)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dH
	goto J
}
func Fn3962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b0, b, b1, b2, am, c, j, b3, k, C, b4, an, ao, ap, b5, b6 int32
	var aq, l, b7, n, D, b8, ar, as, at, b9, ca, cb, au, av, aw, ax int32
	var ay, az, o, cc, p, E, cd, aA, aB, aC, ce, cf, cg, aD, aE, aF int32
	var aG, q, ch, r, F, ci, aH, aI, aJ, cj, aK, aL, aM, s, ck, t int32
	var G, cl, aN, aO, aP, cm, cn, co, H, cp, aQ, u, cq, v, I, cr int32
	var aR, aS, aT, cs, ct, cu, aU, aV, aW, aX, aY, aZ, w, cv, x, J int32
	var cw, a0, a1, a2, cx, cy, cz, cA, a3, y, cB, z, K, cC, a4, a5 int32
	var a6, cD, cE, cF, a7, a8, a9, cG, cH, ba, bb, bc, bd, A, cI, B int32
	var L, cJ, be, bf, bg, cK, cL, cM int32
	var d, cN, cO, cP, cQ, N, cR, cS, cT, cU, cV, cW, cX, O, cY, bh int64
	var cZ, c0, bi, c1, c2, c3, c4, c5, c6, P, c7, bj, c8, c9, bk, da int64
	var db, dc, dd, de, df, Q, dg, dh, di, dj, dk, dl, dm, bl, bm, dn int64
	var do, R, dp, dq, dr, ds, dt, du, dv, S, dw, bn, bo, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, T, U, V, W, bp, dH, dI, dJ, bq int64
	var dK, dL, br, dM, dN, dO, dP, dQ, X, dR, bs, bt, dS, dT, dU, dV int64
	var dW, dX, bu, bv, bw, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, Y, Z, aa, ab, ea, eb, ec, ed, bx int64
	var ee, ef, by, bz, eg, eh, ei, e, bA, ac, bB, bC, ad, bD, ej, ek float64
	var el, f, bE, ae, bF, bG, af, em, bH, en, ag, bI, bJ, bK, eo, ep float64
	var bL, bM, eq, er, es, g, bN, ah, bO, bP, ai, bQ, et, eu, bR, bS float64
	var bT, ev, ew, ex, h, bU, aj, bV, bW, ak, bX, i, bY, al, bZ, ey float64
	var ez float64
	b0 = m.G0
	b = b0 - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b1-(b+816)) < 131073 {
		goto e
	}
	Fn8678(m, b+816)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
e:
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
	am = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = *(*float64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN == 7 {
		goto s
	}
	j = am
t:
	if j == 0 {
		k = am
		goto u
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = b3
u:
	if k == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(C)>>16) != k {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	an = c + b4
	ao = C & 65535
	ap = ao << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cO
	ef = *(*float64)(unsafe.Add(a, uint32(an+ap+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ef
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	cR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cR
	if 1 < uint64(N+-1) {
		goto w
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto b
	}
x:
	ay = 2
y:
	az = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c3 == 7 {
		goto z
	}
	o = az
A:
	if o == 0 {
		p = az
		goto B
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cc
B:
	if p == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[28])))
	if int32(uint32(E)>>16) != p {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aA = c + cd
	aB = E & 65535
	aC = aB << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c4
	ek = *(*float64)(unsafe.Add(a, uint32(aA+aC+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ek
C:
	P = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	if base.I32_wrap_i64(P) != 4 {
		goto D
	}
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bj
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c9
	bk = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	Fn9070(m, b+784, 6, b+464, b+448)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+784))
	af = el
E:
	aG = 0
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dc == 7 {
		goto F
	}
	q = aG
G:
	if q == 0 {
		r = aG
		goto H
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ch
H:
	bH = float64(0)
	if r == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[29])))
	if int32(uint32(F)>>16) != r {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aH = c + ci
	aI = F & 65535
	aJ = aI << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dd
	en = *(*float64)(unsafe.Add(a, uint32(aH+aJ+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = en
I:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	dg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	if 1 < uint64(Q+-1) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	ag = float64(0)
	bI = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aK = base.F64_gt(bI, ag) | base.F64_lt(bI, ag)
	if aK != 0 {
		goto K
	}
	bJ = float64(1)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bJ
	if aK == 0 {
		goto c
	}
i:
	H = ay | (base.F64_gt(af, bH) | base.F64_lt(af, bH))
	R = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	dp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dp
	if 1 < uint64(R+-1) {
		goto M
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto j
	}
k:
	aQ = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ds == 7 {
		goto N
	}
	u = aQ
O:
	if u == 0 {
		v = aQ
		goto P
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cq
P:
	if v == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[30])))
	if int32(uint32(I)>>16) != v {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aR = c + cr
	aS = I & 65535
	aT = aS << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	er = *(*float64)(unsafe.Add(a, uint32(aR+aT+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = er
Q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	dw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dw
	if base.I32_wrap_i64(S) != 4 {
		goto R
	}
	bn = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	dx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn9070(m, b+704, 6, b+304, b+288)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dA
	es = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ai = es
S:
	bQ = float64(0)
	if base.F64_gt(ai, bQ)|base.F64_lt(ai, bQ) != 0 {
		goto T
	}
	aX = H
U:
	aY = aX
V:
	aZ = 0
	et = *(*float64)(unsafe.Add(a, uint32(l1)))
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dD == 7 {
		goto W
	}
	w = aZ
X:
	if w == 0 {
		x = aZ
		goto Y
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cv
Y:
	if x == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[31])))
	if int32(uint32(J)>>16) != x {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	a0 = c + cw
	a1 = J & 65535
	a2 = a1 << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dE
	eu = *(*float64)(unsafe.Add(a, uint32(a0+a2+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eu
Z:
	T = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	Fn10157(m, b+704, b+256, 214544, 3090264)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aY)
	V = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	dH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dJ
	Fn9870(m, b+704, b+240, b+224, b+208)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(bq+-1) {
		goto aa
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto d
	}
ab:
	bT = float64(514)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bT
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	dM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dM
	a3 = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dN == 7 {
		goto ad
	}
	y = a3
ae:
	if y == 0 {
		z = a3
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cB
af:
	if z == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[32])))
	if int32(uint32(K)>>16) != z {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a4 = c + cC
	a5 = K & 65535
	a6 = a5 << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dO
	ew = *(*float64)(unsafe.Add(a, uint32(a4+a6+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ew
ag:
	X = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	dR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dR
	if base.I32_wrap_i64(X) != 4 {
		goto ah
	}
	bs = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	dS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	Fn9070(m, b+704, 6, b+144, b+128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dV
	ex = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ak = ex
ai:
	bX = float64(0)
	if base.F64_gt(ak, bX)|base.F64_lt(ak, bX) != 1 {
		goto aj
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if base.I32_wrap_i64(bu) != 4 {
		goto ak
	}
	bv = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	dY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn9070(m, b+704, 7, b+96, b+80)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
al:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d5
aj:
	bd = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d6 == 7 {
		goto am
	}
	A = bd
an:
	if A == 0 {
		B = bd
		goto ao
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cI
ao:
	if B == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[33])))
	if int32(uint32(L)>>16) != B {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	be = c + cJ
	bf = L & 65535
	bg = bf << 3
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d7
	ez = *(*float64)(unsafe.Add(a, uint32(be+bg+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ez
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn10157(m, b+704, b+48, 214544, 3090480)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ea = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	Fn9870(m, b+704, b+32, b+16, b)
	a = m.M
	cM = m.ExcPending
	if cM == 0 {
		bx = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
		*(*int64)(unsafe.Add(a, uint32(l0))) = bx
		m.G0 = b + 2864
		return
	}
a:
	return
s:
	j = base.I32_trunc_sat_f64_u(ee)
	goto t
f:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cQ
	Fn9162(m, b+704, b+592, 261352, 3089688)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto v
b:
	aq = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU == 7 {
		goto ap
	}
	l = aq
aq:
	if l == 0 {
		n = aq
		goto ar
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = b7
ar:
	if n == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[34])))
	if int32(uint32(D)>>16) != n {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ar = c + b8
	as = D & 65535
	at = as << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cV
	eh = *(*float64)(unsafe.Add(a, uint32(ar+at+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = eh
as:
	O = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	cY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cY
	if base.I32_wrap_i64(O) != 4 {
		goto at
	}
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	bi = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	Fn9070(m, b+768, 6, b+528, b+512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ad = ei
au:
	bD = float64(0)
	if base.F64_gt(ad, bD)|base.F64_lt(ad, bD) != 0 {
		goto av
	}
	ax = 0
aw:
	ay = ax
	goto y
w:
	if N == 0 {
		goto b
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cT
	b6 = Fn10003(m, b+576)
	a = m.M
	if b6 != 0 {
		goto x
	}
	goto b
ap:
	l = base.I32_trunc_sat_f64_u(eg)
	goto aq
q:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cX
	Fn9162(m, b+704, b+560, 244056, 3089760)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto as
at:
	if O == 1 {
		au = b + 784
		goto ax
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c2
	Fn9067(m, b+704, b+544)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = b + 704
ax:
	e = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
az:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	bC = base.F64_convert_i32_u(aw & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bC
	ad = bC
	goto au
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		av = 0
		goto aA
	}
	bA = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bA)), e)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aB
	}
	bB = ac
aC:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bB))
aA:
	aw = av
	goto az
aB:
	bB = base.F64_add(ac, bA)
	goto aC
av:
	ax = 2
	goto aw
z:
	o = base.I32_trunc_sat_f64_u(ej)
	goto A
g:
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	Fn9162(m, b+704, b+496, 244056, 3089832)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto C
D:
	if P == 1 {
		aD = b + 800
		goto aD
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	Fn9067(m, b+704, b+480)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aD = b + 704
aD:
	f = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	bG = base.F64_convert_i32_u(aF & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bG
	af = bG
	goto E
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aE = 0
		goto aG
	}
	bE = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bE)), f)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aH
	}
	bF = ae
aI:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
aG:
	aF = aE
	goto aF
aH:
	bF = base.F64_add(ae, bE)
	goto aI
F:
	q = base.I32_trunc_sat_f64_u(em)
	goto G
h:
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	Fn9162(m, b+704, b+432, 261352, 3089904)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto I
c:
	aM = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dj == 7 {
		goto aJ
	}
	s = aM
aK:
	if s == 0 {
		t = aM
		goto aL
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ck
aL:
	if t == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[35])))
	if int32(uint32(G)>>16) != t {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aN = c + cl
	aO = G & 65535
	aP = aO << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dk
	ep = *(*float64)(unsafe.Add(a, uint32(aN+aP+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ep
aM:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	Fn10157(m, b+736, b+384, 139232, 3090048)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = do
	co = Fn10129(m, b+368, 268952, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(co)
	goto i
J:
	if Q != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4607182418800017408
	goto c
K:
	bJ = ag
	goto L
aN:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = di
	aL = Fn10003(m, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	if aL != 0 {
		goto aO
	}
	bK = float64(1)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bK
	if aL != 0 {
		goto i
	}
	goto c
aO:
	bK = float64(0)
	goto aP
aJ:
	s = base.I32_trunc_sat_f64_u(eo)
	goto aK
r:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	Fn9162(m, b+704, b+400, 149184, 3089976)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto aM
j:
	aY = H | 4
	goto V
M:
	if R == 0 {
		goto k
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dr
	cp = Fn10003(m, b+352)
	a = m.M
	if cp == 0 {
		goto k
	}
	goto j
N:
	u = base.I32_trunc_sat_f64_u(eq)
	goto O
l:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dv
	Fn9162(m, b+704, b+336, 244056, 3090120)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto Q
R:
	if S == 1 {
		aU = b + 800
		goto aQ
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dC
	Fn9067(m, b+704, b+320)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aU = b + 704
aQ:
	g = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	bP = base.F64_convert_i32_u(aW & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bP
	ai = bP
	goto S
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aV = 0
		goto aT
	}
	bN = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bN)), g)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aU
	}
	bO = ah
aV:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
aT:
	aW = aV
	goto aS
aU:
	bO = base.F64_add(ah, bN)
	goto aV
T:
	aX = H | 4
	goto U
W:
	w = base.I32_trunc_sat_f64_u(et)
	goto X
m:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dG
	Fn9162(m, b+704, b+272, 268136, 3090192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto Z
d:
	bT = float64(1)
	goto ac
aa:
	if bq == 0 {
		goto d
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	cA = Fn10003(m, b+192)
	a = m.M
	if cA != 0 {
		goto ab
	}
	goto d
ad:
	y = base.I32_trunc_sat_f64_u(ev)
	goto ae
n:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	Fn9162(m, b+704, b+176, 244056, 3090336)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ag
ah:
	if X == 1 {
		a7 = b + 800
		goto aW
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	Fn9067(m, b+704, b+160)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a7 = b + 704
aW:
	h = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	bW = base.F64_convert_i32_u(a9 & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bW
	ak = bW
	goto ai
aX:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		a8 = 0
		goto aZ
	}
	bU = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bU)), h)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto a0
	}
	bV = aj
a1:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bV))
aZ:
	a9 = a8
	goto aY
a0:
	bV = base.F64_add(aj, bU)
	goto a1
ak:
	if bu == 1 {
		ba = b + 720
		goto a2
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	Fn9067(m, b+704, b+112)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ba = b + 704
a2:
	i = *(*float64)(unsafe.Add(a, uint32(ba)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(bc | 512)
	goto al
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bb = 0
		goto a5
	}
	bY = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bY)), i)
	if base.F64_lt(al, float64(0)) != 0 {
		goto a6
	}
	bZ = al
a7:
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bZ))
a5:
	bc = bb
	goto a4
a6:
	bZ = base.F64_add(al, bY)
	goto a7
am:
	A = base.I32_trunc_sat_f64_u(ey)
	goto an
o:
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	Fn9162(m, b+704, b+64, 268120, 3090408)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, a2, a3, I, d, e, h, a4, i, w, a5, J, K, L, a6 int32
	var a7, a8, a9, N, O, ba, bb, bc, bd, be, bf, bg, bh, P, j, bi int32
	var k, x, bj, Q, R, S, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, T, U, bw, bx, by, bz, bA, bB, bC, l, n, V, bD, bE int32
	var bF, bG, bH, W, o, p, X, bI, q, r, Y, bJ, bK, bL, Z, s int32
	var bM, t, y, bN, aa, ab, ac, bO, bP, ad, ae, af, ag, f, ah, bQ int32
	var bR, bS int32
	var c, ai, bT, bU, bV, aj, ak, bW, bX, bY, bZ, z, b0, b1, b2, b3 int64
	var b4, b5, b6, u, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, al int64
	var am, ci, cj, an, ck, cl, ao, v, cm, cn, co, cp, cq, ap, cr, cs int64
	var ct, aq, ar, cu, cv, as, at, au, av, A, cw, cx, cy, cz, cA, cB int64
	var cC, cD, aw, ax, cE, cF, ay, az, aA, aB, g, cG, B, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, aC, cP, aD, aE, aF, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, aG, cZ, c0, c1, c2, c3, c4, c5, aH, aI, aJ, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, aK, df, dg, dh, di, dj, aL, dk, dl int64
	var dm, dn, do, C, dp, dq, aM, dr, ds, dt, aN, aO, du, dv, dw, dx int64
	var dy, D, dz, aP, dA, dB, dC, dD, dE, dF, dG, dH, dI, aQ int64
	var aR, dJ, aS, dK, dL, dM, aT, aU, dN, aV, dO, E, aW, F, G, dP float64
	var dQ, dR, H, aX, aY, dS, dT, aZ, a0, dU, dV float64
	a1 = m.G0
	b = a1 - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a2-(b+1264)) < 131073 {
		goto f
	}
	Fn8678(m, b+1264)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	aR = *(*float64)(unsafe.Add(a, uint32(e)+72))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aR
	if ai == 7 {
		goto p
	}
	h = I
q:
	if h == 0 {
		i = I
		goto r
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = a4
r:
	if i == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(w)>>16) != i {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	J = d + a5
	K = w & 65535
	L = K << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bT
	dJ = *(*float64)(unsafe.Add(a, uint32(J+L+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = dJ
s:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bX
	Fn9900(m, b+1248, b+928, b+912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	Fn10157(m, b+3312, b+896, 722080, 5803512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if z == 0 {
		goto h
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if z != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto h
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aS
u:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b5
	O = d + N
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1616)))
	dK = *(*float64)(unsafe.Add(a, uint32(O)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b6
	Fn9120(m, b+1168, 2)
	a = m.M
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	Fn9876(m, b+1184, b+864, b+848, b+832, b+816)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ce
	Fn10157(m, b+3312, b+800, 433968, 5803656)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if bc != 7 {
		goto v
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.I32_trunc_sat_f64_u(dL) == 0 {
		goto d
	}
v:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cg
	Fn10157(m, b+3312, b+784, 433968, 5803728)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ch
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dM
	be = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if be == 0 {
		goto w
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = al
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	Fn9166(m, b+3312, b+768, 433968, b+752, 5803800, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(an+-1) {
		goto x
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto i
	}
b:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	Fn10157(m, b+3312, b+128, 835784, 5804592)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	C = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = H
	if 1 < uint64(C+-1) {
		goto y
	}
	aX = float64(0)
	if base.F64_gt(H, aX)|base.F64_lt(H, aX) != 1 {
		goto e
	}
d:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 3328
	return
a:
	return
p:
	h = base.I32_trunc_sat_f64_u(aR)
	goto q
g:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bV
	Fn9162(m, b+3312, b+944, 457640, 5803440)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto s
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b1
	Fn10157(m, b+1216, b+880, 725912, 5803584)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b3
	goto u
c:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	o = Fn10049(m, W, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = de
	Fn10109(m, o, X, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(o)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	df = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	Fn9309(m, b+3312, b+208, b+192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	q = Fn10049(m, W, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	di = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	Fn10109(m, q, Y, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(q)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	Fn9309(m, b+3312, b+160, b+144)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	dN = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dN
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ao
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	co = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cq
	Fn9876(m, b+3312, b+720, b+704, b+688, b+672)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ap
	aV = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aV
	P = 0
	if ap == 7 {
		goto A
	}
	j = P
B:
	if j == 0 {
		k = P
		goto C
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = bi
C:
	if k == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[37])))
	if int32(uint32(x)>>16) != k {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	Q = d + bj
	R = x & 65535
	S = R << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cr
	dO = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = dO
D:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cv
	Fn9900(m, b+3312, b+640, b+624)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	Fn10157(m, b+1120, b+608, 725912, 5803944)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	Fn10157(m, b+3312, b+592, 837736, 5804016)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	A = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = E
	if 1 < uint64(A+-1) {
		goto E
	}
	aW = float64(0)
	if base.F64_gt(E, aW)|base.F64_lt(E, aW) == 1 {
		goto k
	}
	goto c
x:
	if an == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	bg = Fn10003(m, b+736)
	a = m.M
	if bg == 0 {
		goto b
	}
	goto i
A:
	j = base.I32_trunc_sat_f64_u(aV)
	goto B
j:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ct
	Fn9162(m, b+3312, b+656, 457640, 5803872)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto D
k:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	Fn10157(m, b+1232, b+560, 149488, 5804088)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	bq = Fn10129(m, b+544, 835816, 7)
	a = m.M
	if bq != 0 {
		goto l
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cD
	Fn10157(m, b+3312, b+528, 149488, 5804160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	bs = Fn10129(m, b+512, 835832, 7)
	a = m.M
	if bs != 0 {
		goto l
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	Fn10157(m, b+3312, b+496, 149488, 5804232)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	bu = Fn10129(m, b+480, 835848, 11)
	a = m.M
	if bu == 0 {
		goto c
	}
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	Fn10157(m, b+3312, b+464, 835800, 5804304)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cG
	if g == 0 {
		goto F
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if g != 7 {
		G = F
		B = g
		goto m
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		G = F
		B = g
		goto m
	}
F:
	T = 0
	U = Fn10106(m, T, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+U))) = T
	G = base.F64_convert_i32_u(U)
	B = 72
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = G
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if bw == 0 {
		goto z
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cK
	Fn9166(m, b+3312, b+448, 835800, b+432, 5804376, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	Fn10157(m, b+3312, b+416, 835800, 5804448)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aC
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cP
	if base.I32_wrap_i64(aC) != 72 {
		goto G
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bz = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dP))+12))
	if bz == 0 {
		goto H
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn10157(m, b+3312, b+336, 111680, 5804520)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dQ
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cU
	Fn9870(m, b+3312, b+320, b+304, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
I:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c5
	goto b
E:
	if A == 0 {
		goto c
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	bo = Fn10003(m, b+576)
	a = m.M
	if bo == 0 {
		goto c
	}
	goto k
G:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	Fn10157(m, b+3312, b+400, 111680, 6312048)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dR
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = da
	Fn9870(m, b+3312, b+384, b+368, b+352)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dc
	goto b
H:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	l = Fn10049(m, bC, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	Fn10109(m, l, V, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(l)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	Fn9301(m, b+3312, b+256, b+240)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c3
	goto I
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aM
	aY = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aY
	Z = 0
	if aM == 7 {
		goto J
	}
	s = Z
K:
	if s == 0 {
		t = Z
		goto L
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = bM
L:
	if t == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[38])))
	if int32(uint32(y)>>16) != t {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	aa = d + bN
	ab = y & 65535
	ac = ab << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dr
	dS = *(*float64)(unsafe.Add(a, uint32(aa+ac+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = dS
M:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aN
	du = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dv
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	Fn10157(m, b+3312, b+80, 430584, 5804736)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if D == 0 {
		goto o
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if D != 7 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto o
	}
N:
	af = base.I32_wrap_i64(D)
	a0 = aZ
O:
	ag = 3
	Fn9120(m, b+1072, ag)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	f = d + base.I32_trunc_sat_f64_u(dU)
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dT
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dV
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if ah != 0 {
		goto P
	}
	bQ = Fn10115(m, 837776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bQ)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	Fn9394(m, b+3312, b+64, 2533488, b+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
Q:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	Fn9870(m, b+3312, b+32, b+16, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
y:
	if C == 0 {
		goto e
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	bL = Fn10003(m, b+112)
	a = m.M
	if bL != 0 {
		goto d
	}
	goto e
J:
	s = base.I32_trunc_sat_f64_u(aY)
	goto K
n:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	Fn9162(m, b+3312, b+96, 149944, 5804664)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto M
o:
	ad = 0
	ae = Fn10106(m, ad, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ae))) = ad
	af = 72
	a0 = base.F64_convert_i32_u(ae)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ah)
	goto Q
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aB, b, aC, aD, e, g, c, aE, aF, aG, aH, x, y, p, aI, aJ int32
	var z, h, aK, aL, A, aM, aN, q, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, B, a1, a2, C, D, a3, a4, r, E, i, a5 int32
	var a6, F, a7, a8, G, j, H, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, I, f, bj, J, bk, bl, bm, K, L, l, N, bn, bo, bp int32
	var d, O, P, bq, br, bs, bt, bu, bv, bw, bx, Q, R, n, by, bz int64
	var o, bA, bB, bC, bD, bE, bF, bG, bH, bI, S, bJ, bK, bL, T, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, U, b4, b5, b6, b7, s, t, V, W, b8, b9, u, ca, cb, cc int64
	var cd, ce, cf, cg, ch, X, Y, Z, ci, cj, ck, cl, cm, cn, co, aa int64
	var cp, cq, cr, cs, ab, ac, ad, ae, af, ct, cu, cv, cw, cx, ag, cy int64
	var ah, ai, aj, ak, cz, cA, cB, cC, cD, al, am, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, an, ao, ap, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, aq, ar, c4, c5, c6, c7, c8, c9 int64
	var as, da, at, au, db, dc, dd, de, df, av, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, aw, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB int64
	var dC, dD, v, dE, k, dF, dG, w, dH, ax, dI, dJ, dK, dL, ay, az float64
	var dM, dN, dO, dP, dQ, dR, dS, aA, dT float64
	aB = m.G0
	b = aB - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+1248)) < 131073 {
		goto b
	}
	Fn8678(m, b+1248)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	d = 0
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
	g = Fn10114(m, l2, 8)
	a = m.M
	c = e + g
	dC = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = dC
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto d
	}
	Fn10056(m, g)
	a = m.M
d:
	dD = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dD
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = br
	Fn10157(m, b+1216, b+928, 214592, 4561224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bt
	Fn10157(m, b+1200, b+912, 128088, 4561296)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	Fn10157(m, b+3360, b+896, 214592, 4561368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	Fn10157(m, b+3360, b+880, 128032, 4561440)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = by
	if n == 0 {
		goto f
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if n != 7 {
		o = n
		k = v
		goto c
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		o = n
		k = v
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(x)
	y = e + x
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[40]))))
	dE = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	o = bz
	k = dE
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = o
	p = base.I32_wrap_i64(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(p)
	if uint32(p) < 3 {
		goto g
	}
	Fn10056(m, g)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	Fn10157(m, b+3360, b+864, 593608, 4548408)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	Fn9870(m, b+3344, b+848, b+832, b+816)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	z = 5
	Fn9120(m, b+3344, z)
	a = m.M
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	h = e + base.I32_trunc_sat_f64_u(dG)
	aK = 707
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(aK)
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dF
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = k
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if A != 0 {
		goto h
	}
	aM = Fn10115(m, 594432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(aM)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bL
	Fn9394(m, b+3312, b+800, 2348088, b+784)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	w = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	T = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	q = base.I32_wrap_i64(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = w
	if uint32(q) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	Fn10157(m, b+3360, b+768, 597888, 4561512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	Fn10157(m, b+1168, b+752, 597904, 4561584)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	Fn9881(m, b+1136, b+736, b+720)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	Fn9870(m, b+1152, b+704, b+688, b+672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = dH
	U = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b7
	Fn10157(m, b+3360, b+656, 597888, 4561656)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = s
	V = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	Fn9870(m, b+3360, b+640, b+624, b+608)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	u = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ax
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if aU != 7 {
		goto m
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(dI) == 0 {
		goto n
	}
m:
	ca = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cb
o:
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = dJ
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto p
	}
	Fn10056(m, g)
	a = m.M
p:
	aZ = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	Fn10056(m, g)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	Fn10157(m, b+3360, b+512, 214544, 4561872)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = Fn10113(m, B+7497, g)
	a = m.M
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	ae = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(a1)
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cv
	Fn9876(m, b+1120, b+496, b+480, b+464, b+448)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(C)
	D = e + C
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(D)+1120)))
	dK = *(*float64)(unsafe.Add(a, uint32(D)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	Fn10157(m, b+3360, b+432, 487464, 4562304)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ah
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	dL = *(*float64)(unsafe.Add(a, uint32(c)+104))
	if base.I32_trunc_sat_f64_u(dL) != 0 {
		goto q
	}
	ay = float64(0)
r:
	if a4 == 7 {
		goto s
	}
	az = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = az
	r = Fn10106(m, 0, 2)
	a = m.M
	E = 3
	Fn9120(m, b+1104, E)
	a = m.M
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	i = e + base.I32_trunc_sat_f64_u(dM)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a5)
	a6 = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aj
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if F != 0 {
		goto u
	}
	a7 = Fn10115(m, 598488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(a7)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	Fn9394(m, b+3360, b+416, 2352696, b+400)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
v:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cD
	Fn10112(m, r, 0, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+r))) = 1
	G = 4
	Fn9120(m, b+1088, G)
	a = m.M
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	j = e + base.I32_trunc_sat_f64_u(dN)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 122161091
	al = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693387978708353024
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = al
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if H != 0 {
		goto w
	}
	a9 = Fn10115(m, 598528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(a9)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	Fn9394(m, b+3360, b+368, 2352768, b+352)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
x:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	Fn9876(m, b+3360, b+336, b+320, b+304, b+288)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cS
	Fn10157(m, b+3360, b+272, 598576, 4562376)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = an
	bd = Fn10113(m, B+7498, g)
	a = m.M
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bd)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	Fn9876(m, b+3360, b+256, b+240, b+224, b+208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	Fn10157(m, b+3360, b+192, 599336, 4564320)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aq
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	Fn10157(m, b+3360, b+176, 111736, 4564392)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	da = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = da
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn3492(m, b+3360, bh, b+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dc
	I = 6
	Fn9120(m, b+1072, I)
	a = m.M
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	f = e + base.I32_trunc_sat_f64_u(dP)
	bj = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683538553546735616
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dQ
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dd)
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dR
	de = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = dO
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(as)
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = dS
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = k
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if J != 0 {
		goto y
	}
	bk = Fn10115(m, 599368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bk)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	Fn9394(m, b+3360, b+144, 2353776, b+128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
z:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	Fn9876(m, b+3360, b+112, b+96, b+80, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	aA = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = base.I64_extend_i32_u(K) & 255
	L = 2
	Fn9120(m, b+3360, L)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ds
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	l = e + base.I32_trunc_sat_f64_u(dT)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aA
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	if N != 0 {
		goto A
	}
	bn = Fn10115(m, 599432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bn)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dv
	Fn9394(m, b+3360, b+48, 2353848, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
B:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp == 0 {
		goto C
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dz
	Fn10004(m, l0, b+16, b)
	a = m.M
D:
	m.G0 = b + 3376
	return
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(A)
	goto i
n:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	Fn10157(m, b+1184, b+592, 214544, 4561728)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ch
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = Fn10113(m, aW+7496, g)
	a = m.M
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aX)
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Z
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	Fn9876(m, b+3360, b+576, b+560, b+544, b+528)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = co
	goto o
q:
	ay = float64(1)
	goto r
s:
	az = ay
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(F)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(H)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(N)
	goto B
C:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dB
	goto D
}
func Fn5320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bh, b, bi, bj, W, c, e, bk, f, D, bl, X, Y, Z, bm, bn int32
	var aa, g, bo, h, E, bp, ab, ac, ad, bq, br, ae, i, bs, j, F int32
	var bt, af, ag, ah, bu, bv, k, ai, bw, bx, l, by, n, G, bz, aj int32
	var ak, al, bA, bB, am, o, bC, p, H, bD, an, ao, ap, bE, bF, q int32
	var r, bG, bH, bI, bJ, aq, bK, s, I, bL, ar, as, at, bM, bN, bO int32
	var bP, bQ, t, u, au, bR, bS, bT, bU, bV, bW, v, J, bX, av, aw int32
	var ax, bY, bZ, b0, b1, b2, ay, w, b3, x, K, b4, az, aA, aB, b5 int32
	var b6, aC, y, b7, z, L, b8, aD, aE, aF, b9, ca, aG, A, cb, B int32
	var N, cc, aH, aI, aJ, cd, ce, cf int32
	var d, cg, ch, ci, cj, aK, aL, ck, cl, aM, cm, cn, co, cp, aN, aO int64
	var cq, cr, cs, ct, cu, cv, aP, aQ, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, aR, cI, aS, aT, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, O, P, aU, aV, cT, cU, cV, aW, aX, cW, cX, aY, cY, cZ int64
	var c0, c1, C, c2, c3, c4, c5, aZ, a0, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, a1, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, a2, a3, dt, du, a4, dv, dw, dx, dy, dz, dA, dB, Q, R, a5 int64
	var a6, dC, dD, dE, dF, dG, dH, dI, dJ, S, T, a7, a8, dK, dL, dM int64
	var dN, dO, dP, a9, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, U, V, ba, bb, d3, d4, d5, d6 int64
	var d7, d8, bc, d9, ea, eb, ec, ed, ee, ef, eg, eh, bd, be, ei, ej float64
	var bf, bg, ek, el, em, en, eo, ep, eq float64
	bh = m.G0
	b = bh - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bi-(b+1184)) < 131073 {
		goto e
	}
	Fn8678(m, b+1184)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
e:
	d = 0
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
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cg == 7 {
		goto t
	}
	e = W
u:
	if e == 0 {
		f = W
		goto v
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bk
v:
	if f == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(D)>>16) != f {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + bl
	Y = D & 65535
	Z = Y << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ch
	d8 = *(*float64)(unsafe.Add(a, uint32(X+Z+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d8
w:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cl
	Fn9881(m, b+1024, b+832, b+816)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if aM != 1 {
		goto x
	}
	if base.F64_ne(bc, float64(47)) != 0 {
		goto b
	}
y:
	aa = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cm == 7 {
		goto z
	}
	g = aa
A:
	if g == 0 {
		h = aa
		goto B
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bo
B:
	if h == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(E)>>16) != h {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + bp
	ac = E & 65535
	ad = ac << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cn
	ea = *(*float64)(unsafe.Add(a, uint32(ab+ad+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ea
C:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	Fn9881(m, b+1152, b+784, b+768)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ae = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cs == 7 {
		goto D
	}
	i = ae
E:
	if i == 0 {
		j = ae
		goto F
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bs
F:
	if j == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(F)>>16) != j {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + bt
	ag = F & 65535
	ah = ag << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ct
	ec = *(*float64)(unsafe.Add(a, uint32(af+ah+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ec
G:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aP
	Fn10157(m, b+1120, b+736, 263400, 3144768)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cz
	k = 0
	ai = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ai)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if bw == k {
		goto H
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	Fn9166(m, b+1104, b+720, 135176, b+704, 3144840, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cE == 7 {
		goto I
	}
	l = 0
J:
	if l == 0 {
		n = k
		goto K
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = by
K:
	if n == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[50])))
	if int32(uint32(G)>>16) != n {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aj = c + bz
	ak = G & 65535
	al = ak << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cF
	ee = *(*float64)(unsafe.Add(a, uint32(aj+al+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ee
L:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aR
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cI
	if base.I32_wrap_i64(aR) == 0 {
		goto M
	}
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aS
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aT
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	Fn9166(m, b+1040, b+672, 263400, b+656, 3144984, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cO
	am = 0
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cP == 7 {
		goto N
	}
	o = am
O:
	if o == 0 {
		p = am
		goto P
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bC
P:
	if p == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[51])))
	if int32(uint32(H)>>16) != p {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	an = c + bD
	ao = H & 65535
	ap = ao << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cQ
	eg = *(*float64)(unsafe.Add(a, uint32(an+ap+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eg
Q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	aU = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	Fn9870(m, b+1040, b+624, b+608, b+592)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV == 7 {
		goto R
	}
	q = 0
S:
	r = c + q
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
c:
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	aX = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aX
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	Fn9906(m, b+976, b+576, b+560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aY+-1) {
		goto T
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+976))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto d
	}
U:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dF
	ay = 0
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dG == 7 {
		goto V
	}
	w = ay
W:
	if w == 0 {
		x = ay
		goto X
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b3
X:
	if x == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[52])))
	if int32(uint32(K)>>16) != x {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	az = c + b4
	aA = K & 65535
	aB = aA << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dH
	em = *(*float64)(unsafe.Add(a, uint32(az+aB+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = em
Y:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	a7 = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	Fn9870(m, b+1040, b+512, b+496, b+480)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aC = 0
	en = *(*float64)(unsafe.Add(a, uint32(l1)))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dM == 7 {
		goto Z
	}
	y = aC
aa:
	if y == 0 {
		z = aC
		goto ab
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = b7
ab:
	if z == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[53])))
	if int32(uint32(L)>>16) != z {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aD = c + b8
	aE = L & 65535
	aF = aE << 3
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dN
	eo = *(*float64)(unsafe.Add(a, uint32(aD+aF+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eo
ac:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a9
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	if base.I32_wrap_i64(a9) == 0 {
		goto ad
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	Fn9166(m, b+1040, b+448, 263400, b+432, 3145560, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dY
	aG = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dZ == 7 {
		goto ae
	}
	A = aG
af:
	if A == 0 {
		B = aG
		goto ag
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cb
ag:
	if B == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[54])))
	if int32(uint32(N)>>16) != B {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aH = c + cc
	aI = N & 65535
	aJ = aI << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d0
	eq = *(*float64)(unsafe.Add(a, uint32(aH+aJ+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eq
n:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = V
	ba = 4681853551977168896
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	Fn9876(m, l0, b+400, b+384, b+368, b+352)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
ah:
	m.G0 = b + 3232
	return
a:
	return
t:
	e = base.I32_trunc_sat_f64_u(d7)
	goto u
f:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cj
	Fn9162(m, b+1040, b+848, 278456, 3144552)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto w
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto ah
x:
	if base.I32_wrap_i64(aM) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bc) == 47 {
		goto y
	}
	goto b
z:
	g = base.I32_trunc_sat_f64_u(d9)
	goto A
g:
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	Fn9162(m, b+1040, b+800, 244960, 3144624)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto C
D:
	i = base.I32_trunc_sat_f64_u(eb)
	goto E
h:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cv
	Fn9162(m, b+1040, b+752, 245536, 3144696)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto G
o:
	Fn10017(m, 42, 97192)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	l = base.I32_trunc_sat_f64_u(ed)
	goto J
i:
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	Fn9162(m, b+1040, b+688, 245536, 3144912)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto L
N:
	o = base.I32_trunc_sat_f64_u(ef)
	goto O
j:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cS
	Fn9162(m, b+1040, b+640, 268080, 3145056)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto Q
R:
	q = base.I32_trunc_sat_f64_u(eh)
	goto S
d:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	Fn10157(m, b+1168, b+336, 135176, 3145128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = C
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	if C == 0 {
		goto o
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aq = base.I32_trunc_sat_f64_u(ei)
	if C != 7 {
		goto ai
	}
	if aq == 0 {
		goto o
	}
ai:
	if q != 0 {
		goto aj
	}
	s = 0
ak:
	if s == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3145200+s<<2&28)))
	if int32(uint32(I)>>16) != s {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ar = c + bL
	as = I & 65535
	at = as << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c3
	ej = *(*float64)(unsafe.Add(a, uint32(ar+at+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ej
al:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	Fn9881(m, b+1088, b+304, b+288)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if base.I32_wrap_i64(C) != 72 {
		goto am
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+aq)+12))
	if bO == 0 {
		goto an
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	Fn10157(m, b+1072, b+208, 111680, 3145272)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = df
	Fn9870(m, b+1040, b+192, b+176, b+160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
q:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	a3 = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn9906(m, b+928, b+96, b+80)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(a4+-1) {
		goto ao
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto c
	}
r:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dy
	if q != 0 {
		goto ap
	}
	v = 0
aq:
	if v == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3145344+v<<2&28)))
	if int32(uint32(J)>>16) != v {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = c + bX
	aw = J & 65535
	ax = aw << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	ek = *(*float64)(unsafe.Add(a, uint32(av+ax+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ek
ar:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	a5 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn9870(m, b+1040, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
T:
	if aY == 0 {
		goto d
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cZ
	bI = Fn10003(m, b+544)
	a = m.M
	if bI != 0 {
		goto U
	}
	goto d
aj:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	s = bK
	goto ak
p:
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c5
	Fn9162(m, b+1040, b+320, 278536, 3145200)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto al
am:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	Fn10157(m, b+1056, b+272, 111680, 6201168)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ds
	Fn9870(m, b+1040, b+256, b+240, b+224)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto q
an:
	t = Fn10049(m, bG, 72)
	a = m.M
	u = c + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	Fn10109(m, t, au, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(t)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	di = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	Fn9301(m, b+1040, b+128, b+112)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto q
ao:
	if a4 == 0 {
		goto r
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	bV = Fn10003(m, b+64)
	a = m.M
	if bV != 0 {
		goto c
	}
	goto r
ap:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	v = bW
	goto aq
s:
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	Fn9162(m, b+1040, b+48, 268080, 3145344)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto ar
V:
	w = base.I32_trunc_sat_f64_u(el)
	goto W
k:
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	Fn9162(m, b+1040, b+528, 268080, 3145416)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto Y
Z:
	y = base.I32_trunc_sat_f64_u(en)
	goto aa
l:
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	Fn9162(m, b+1040, b+464, 245536, 3145488)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ac
ae:
	A = base.I32_trunc_sat_f64_u(ep)
	goto af
m:
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d2
	Fn9162(m, b+1040, b+416, 245008, 3145632)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, l, i, g, j, O, c, n, P, Q, R, S, T int32
	var U, V, o, f, W, p, X, Y, h, k, Z, d, q, aa, ab, ac int32
	var ad, r, ae, af, ag, ah, ai, aj, ak, al, am int32
	var e, s, an, ao, ap, aq, ar, t, as, at, au, av, aw, ax, ay, az int64
	var u, v, aA, aB, aC, w, aD, aE, aF, aG, aH, x, aI, aJ, aK, aL int64
	var aM, aN, aO, y, aP, aQ, aR, aS, aT, aU, z, A, aV, aW, B, C int64
	var aX, aY, D, E, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var F, bb, bc, G, H, bd, be, bf, bg, I, J float64
	K = m.G0
	b = K - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	i = l + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1120)))
	bb = *(*float64)(unsafe.Add(a, uint32(i)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	g = b + 464
	j = b + 384
	O = m.G0
	c = O - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if n == 6 {
		goto i
	}
	if n != 33 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	Fn8721(m, c+32, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	Fn8779(m, g, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(t+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+464))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(bc))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+528, 4)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	Fn10157(m, b+512, b+352, 376, 5274888)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	Fn9306(m, b+448, b+336, b+320)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -2251799813685248
	u = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	Fn9895(m, b+496, b+304, b+288, b+272, 0, b+440)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = l + base.I32_trunc_sat_f64_u(bd)
	be = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = be
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aC)
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	if p != 0 {
		goto l
	}
	X = Fn10115(m, 694616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(X)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	Fn9394(m, b+448, b+256, 2456592, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))))
	bf = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bf
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	h = b + 408
	k = b + 224
	Z = m.G0
	d = Z - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if q == 6 {
		goto n
	}
	if q != 33 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aM
	Fn8721(m, d+32, d+16)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	Fn8779(m, h, d)
	a = m.M
g:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if 1 < uint64(y+-1) {
		goto p
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+408))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto b
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if t == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	S = Fn10003(m, b+368)
	a = m.M
	if S == 0 {
		goto f
	}
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(bg))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ac)>>4) & 1)
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
b:
	r = b + 448
	Fn9120(m, r, 4)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	Fn10157(m, r, b+192, 376, 5274960)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	Fn9306(m, b+448, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = -2251799813685248
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9895(m, b+448, b+144, b+128, b+112, 0, b+400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn5620(m, b+448, b+96, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	Fn10157(m, b+560, b+48, 262976, 2456664)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	Fn10157(m, b+544, b+32, 631168, 5275032)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9881(m, l0, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.G0 = b + 2640
	return
p:
	if y == 0 {
		goto h
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	ad = Fn10003(m, b+208)
	a = m.M
	if ad == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn6263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, e, c, aG, v, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var w, f, aP, x, aQ, aR, aS, y, g, aT, z, aU, aV, aW, p, q int32
	var A, aX, aY, B, h, aZ, C, a0, a1, a2, D, E, a3, a4, a5, F int32
	var a6, a7, a8, a9, ba, bb, bc, G, i, H, bd, be, bf, bg, I, j int32
	var J, bh, bi, bj, r, s, K, L, bk, bl, bm, N, k, O, bn, bo int32
	var bp int32
	var d, P, Q, bq, br, bs, bt, bu, bv, bw, bx, R, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, S, bH, bI, T, U, V, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, W, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, X, b6, b7, b8, b9, ca, Y, cb, cc, cd, Z, aa, ce int64
	var cf, cg, ch, ci, cj, ck, cl, ab, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, ac, cx, cy, ad, cz, t, cA, cB, cC, cD, cE, cF, cG int64
	var cH, l, cI, cJ, cK, u, cL, ae, cM, af, ag, cN, cO, cP, cQ, cR int64
	var cS, ah, cT, cU, ai, cV, cW, aj, ak, cX, cY, al, cZ, am, c0, c1 int64
	var an, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, ao, dd, ap, aq int64
	var de, df, ar, dg, dh, di, dj, dk, as, dl, dm, dn, do, dp, at, dq int64
	var dr, ds, au, dt, du, dv, dw, dx, dy, dz, dA, dB, av int64
	var dC, dD, dE, dF, dG, aw, ax, o, ay, dH, dI, dJ, dK, dL, dM, dN float64
	var dO, dP, dQ, dR, dS, n, az, dT, dU, dV, aA, aB, aC, dW, dX, dY float64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7 float64
	aD = m.G0
	b = aD - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1424) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aE-(b+1424)) < 131073 {
		goto c
	}
	Fn8678(m, b+1424)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	v = e + aG
	P = int64(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	dC = *(*float64)(unsafe.Add(a, uint32(v)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = P
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Q
	br = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
	Fn9876(m, b+1408, b+944, b+928, b+912, b+896)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dE
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bv
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	dG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = R
	by = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
	Fn10157(m, b+1328, b+880, 482192, 4414560)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+aI)))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bG
	Fn6261(m, b+3472, aK, b+864, b+848, b+832, b+816)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if 1 < uint64(S+-1) {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto d
	}
b:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 3488
	return
a:
	return
d:
	o = base.F64_convert_i32_u(l1)
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	ay = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ay
	if T != 72 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ay))+12))
	if aN == 0 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	Fn10157(m, b+1264, b+688, 111680, 4414632)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bO
	w = 3
	Fn9120(m, b+1200, w)
	a = m.M
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	f = e + base.I32_trunc_sat_f64_u(dH)
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dI
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bP)
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dJ
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bQ)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if x != 0 {
		goto k
	}
	aQ = Fn10115(m, 514784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aQ)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	Fn9394(m, b+3472, b+672, 2312016, b+656)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
l:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	Fn9870(m, b+3472, b+640, b+624, b+608)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = e + D
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(E)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cv
	dQ = *(*float64)(unsafe.Add(a, uint32(E)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dQ
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ac = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ac
	dR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dR
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	dS = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cz
	Fn10157(m, b+1216, b+512, 511240, 4414776)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = t
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	Fn9933(m, b+3472, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	l = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = n
	if 1 < uint64(l+-1) {
		goto m
	}
	az = float64(0)
	if base.F64_gt(n, az)|base.F64_lt(n, az) == 1 {
		goto f
	}
	goto b
h:
	if S == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bI
	aM = Fn10003(m, b+800)
	a = m.M
	if aM == 0 {
		goto b
	}
	goto d
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Z
	Fn10157(m, b+1232, b+784, 111680, 6249696)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cj
	B = 3
	Fn9120(m, b+1168, B)
	a = m.M
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	h = e + base.I32_trunc_sat_f64_u(dN)
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ck)
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dP
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cl)
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if C != 0 {
		goto n
	}
	a0 = Fn10115(m, 905080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(a0)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	Fn9394(m, b+3472, b+768, 4414704, b+752)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
o:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cu
	Fn9870(m, b+1296, b+736, b+720, b+704)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
j:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b3
	y = 3
	Fn9120(m, b+1248, y)
	a = m.M
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	g = e + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dL
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b4)
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dM
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(b5)
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aT)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	if z != 0 {
		goto p
	}
	aU = Fn10115(m, 514824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aU)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	Fn9394(m, b+3472, b+592, 2312088, b+576)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
q:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	p = Fn10049(m, aW, 72)
	a = m.M
	q = e + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	Fn10109(m, p, A, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(p)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cd
	Fn9301(m, b+3472, b+544, b+528)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto l
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto q
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(C)
	goto o
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = n
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	u = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = u
	dT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = o
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	dU = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cM
	Fn10157(m, b+3472, b+400, 482192, 4414848)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ag
	a7 = *(*int32)(unsafe.Add(a, uint32(e+F)))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	Fn6261(m, b+3472, a7, b+384, b+368, b+352, b+336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if 1 < uint64(ah+-1) {
		goto r
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto g
	}
	goto b
m:
	if l == 0 {
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	a5 = Fn10003(m, b+416)
	a = m.M
	if a5 == 0 {
		goto b
	}
	goto f
g:
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ai
	aC = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aC
	if ai != 72 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aC))+12))
	if ba == 0 {
		goto t
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	Fn10157(m, b+3472, b+192, 111680, 4414920)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aj
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	dW = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cZ
	Fn10157(m, b+3472, b+176, 511240, 4414992)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = am
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c0
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	G = 3
	Fn9120(m, b+1152, G)
	a = m.M
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = e + base.I32_trunc_sat_f64_u(dY)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = n
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dZ
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dX
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	if H != 0 {
		goto u
	}
	bd = Fn10115(m, 514864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bd)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c4
	Fn9394(m, b+3472, b+160, 2312160, b+144)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
v:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	Fn9870(m, b+3472, b+128, b+112, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
r:
	if ah == 0 {
		goto b
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cU
	a9 = Fn10003(m, b+320)
	a = m.M
	if a9 == 0 {
		goto b
	}
	goto g
s:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	Fn10157(m, b+1152, b+304, 111680, 6249768)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = d4
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = at
	d5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dr
	Fn10157(m, b+3472, b+288, 511240, 6249840)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	N = 3
	Fn9120(m, b+1120, N)
	a = m.M
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	k = e + base.I32_trunc_sat_f64_u(d7)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(ds)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = d5
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = d6
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if O != 0 {
		goto w
	}
	bn = Fn10115(m, 905120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bn)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dv
	Fn9394(m, b+3472, b+272, 4415136, b+256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
x:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dB
	Fn9870(m, b+3472, b+240, b+224, b+208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = o
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dc
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	d0 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	Fn10157(m, b+3472, b+80, 511240, 4415064)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	I = 3
	Fn9120(m, b+1184, I)
	a = m.M
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	j = e + base.I32_trunc_sat_f64_u(d1)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = n
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = d2
	de = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(de)
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = d3
	df = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(df)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if J != 0 {
		goto y
	}
	bh = Fn10115(m, 514904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bh)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	Fn9394(m, b+3472, b+64, 2312232, b+48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
z:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	r = Fn10049(m, bj, 72)
	a = m.M
	s = e + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	K = 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + K
	L = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	Fn10109(m, r, L, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(r)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	Fn9301(m, b+3472, b+K, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
u:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(H)
	goto v
y:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(J)
	goto z
w:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(O)
	goto x
}
func Fn8838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dj, dk, b, c, e, dl, a5, a6, T, H, a7, ar, a8, a9, dm, u int32
	var I, dn, do, dp, as, dq, ba, at, U, dr, ds, bb, dt, du, dv, dw int32
	var bc, bd, au, V, dx, dy, dz, be, dA, v, J, dB, dC, dD, av, dE int32
	var bf, aw, W, dF, dG, bg, dH, dI, dJ, dK, K, X, dL, bh, bi, bj int32
	var dM, bk, d, bl, Y, dN, dO, bm, dP, bn, bo, bp, bq, ax, ay, az int32
	var br, dQ, dR, dS, dT, dU, bs, dV, bt, dW, dX, dY, bu, dZ, d0, d1 int32
	var d2, d3, bv, bw, aA, bx, w, aB, by, bz, bA, bB, aC, bC, L, aD int32
	var bD, bE, bF, bG, Z, aE, N, bH, bI, bJ, aF, aG, bK, bL, bM, bN int32
	var bO, aH, aa, bP, bQ, d4, bR, ab, aI, d5, bS, aJ, bT, bU, O, bV int32
	var bW, h, bX, i, ac, aK, aL, x, bY, bZ, b0, b1, ad, b2, d6, d7 int32
	var b3, b4, P, aM, d8, b5, d9, b6, aN, aO, ae, b7, b8, b9, af, aP int32
	var ag, ea, ca, Q, cb, cc, eb, cd, ce, ec, cf, aQ, ed, ee, cg, aR int32
	var ch, ci, R, cj, ef, eg, aS, aT, aU, eh, ck, ei, y, ej, cl, ek int32
	var el, ah, cm, em, en, cn, co, cp, cq, cr, z, eo, aV, aW, ep, cs int32
	var A, aX, ct, cu, ai, aj, aY, eq, cv, ak, aZ, B, er, es, et, eu int32
	var ev, S, cw, al, a0, ew, cx, cy, cz, cA, ex, a1, cB, cC, cD, cE int32
	var cF, cG, cH, ey, cI, cJ, cK, a2, ez, cL, cM, eA, cN, cO, eB, cP int32
	var cQ, cR, eC, eD, eE, cS, eF, eG, eH, cT, cU int32
	var j, eI, eJ, cV, eK, eL, eM, eN, cW, eO, eP, am, cX, eQ, k, cY int64
	var eR, eS, eT, cZ, eU, eV, an, eW, eX, c0, ao, eY, eZ, e0, c1, ap int64
	var e1, e2, e3, e4, e5, e6, e7, l, c2, e8, e9, fa, fb, fc, n, c3 int64
	var fd, fe, ff, c4, fg, c5, fh, fi, fj, c6, o, fk, a3, p, c7, fl int64
	var f, C, c8, fm, fn, c9, fo, fp, da, fq, fr, q, db, fs, ft, fu int64
	var dc, fv, fw, aq, fx, fy, fz, fA, dd, fB, fC, fD, fE, fF, fG, fH int64
	var fI int64
	var r, de, s, D, fJ, fK, df, dg, fL, E, a4, dh, fM, g, F, fN float64
	var t, G, di float64
	_, _, _, _, _, _ = do, dt, dw, dC, dH, dK
	dj = 0
	j = 0
	dk = m.G0
	b = dk - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.F64_mul(base.F64_convert_i32_u(dl), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	if base.F64_gt(r, float64(-2.147483649e+09)) == dj {
		goto q
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto q
	}
	T = base.I32_trunc_sat_f64_s(r)
H:
	if 8 < T {
		goto I
	}
	H = T
J:
	a7 = 9
	if H < a7 {
		goto K
	}
	ar = H * a7
L:
	a8 = ar + 16
	if uint32(a8) < 8193 {
		goto M
	}
	a9 = 7
	dm = m.G0
	u = dm - 32
	m.G0 = u
	I = a8
r:
	dn = *(*int32)(unsafe.Add(a, _consts[16]))
	if dn != 0 {
		goto N
	}
	Fn10023(m)
	a = m.M
	goto r
q:
	if base.F64_lt(r, float64(0)) != 0 {
		goto O
	}
	a5 = 2147483647
P:
	if base.F64_ne(r, r) != 0 {
		goto Q
	}
	a6 = a5
R:
	T = a6
	goto H
O:
	a5 = -2147483648
	goto P
Q:
	a6 = 0
	goto R
f:
	X = c + K
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(H)
	dL = 0
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	bh = K + 16
	bi = 2147483647
	if uint32(bh) < uint32(bi) {
		goto S
	}
	bj = bi
T:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bj
	de = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = de
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eQ
	Fn9306(m, b+768, b+496, b+480)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk == 0 {
		goto U
	}
	d = 0
	s = float64(0)
	bl = bk
V:
	Y = d | 1
	if d == 2147483646 {
		goto W
	}
	if uint32(bl) <= uint32(Y) {
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dN) <= uint32(Y) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dO+Y<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
h:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eV
Y:
	D = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bp = base.I32_trunc_sat_f64_s(D)
Z:
	bq = c + l2 + bp<<3
	ax = *(*int32)(unsafe.Add(a, uint32(bq)))
	if ax == -1 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if ay == -1 {
		goto t
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(fJ, float64(0)) != 0 {
		goto aa
	}
	az = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(ax)
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	eW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eW
	br = b + 768
	Fn10120(m, br, az, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	eX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	Fn10120(m, br, az, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(az)
ab:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e7
	if base.F64_ne(s, base.F64_convert_i32_u(d)) != 0 {
		goto ac
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dS) <= uint32(d) {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dT) <= uint32(d) {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+dU+d<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
j:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fC
ae:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fI
	Fn9136(m, b+768, b+32, b+16, b, 14)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
c:
	cT = d + 2
	di = base.F64_convert_i32_u(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(di, base.F64_convert_i32_u(cU)) != 0 {
		d = cT
		s = di
		bl = cU
		goto V
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = de
	m.G0 = b + 784
	return
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+23)>>3))+uint32(_consts[64]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[65]))))
	au = bc * 12
	V = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	dx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	if uint32(dx) <= uint32(V) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66]))) = V + bd
	dy = *(*int32)(unsafe.Add(a, _consts[68]))
	dz = 7
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(V)>>4)))) = uint8(dz)
	K = V
	goto f
I:
	H = (T + 7) & 2147483640
	goto J
K:
	ar = H<<3 + 8
	goto L
ag:
	K = bb
	goto f
ah:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = du
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	eL = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(eL) >> 20)
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	dw = Fn9991(m, dv, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = u + 32
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66]))) = U + ba
	ds = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(U)>>4)))) = uint8(a9)
	bb = U
	goto u
N:
	do = 0
	eI = *(*int64)(unsafe.Add(a, _consts[71]))
	eJ = *(*int64)(unsafe.Add(a, _consts[72]))
	cV = eI + eJ
	eK = Fn10050(m)
	a = m.M
	if cV < eK {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn10051(m, cV)
	a = m.M
aj:
	if !(uint32(I) < 8193) {
		dp = Fn10052(m, I, a9)
		a = m.M
		bb = dp
		goto u
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[64]))))
	dq = Fn10048(m, as)
	a = m.M
	if dq == 0 {
		goto ah
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[65]))))
	at = as * 12
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
	dr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[67])))
	if uint32(dr) <= uint32(U) {
		I = ba
		goto r
	}
	goto ai
af:
	be = 7
	dA = m.G0
	v = dA - 32
	m.G0 = v
	J = bd
v:
	dB = *(*int32)(unsafe.Add(a, _consts[16]))
	if dB != 0 {
		goto ak
	}
	Fn10023(m)
	a = m.M
	goto v
al:
	K = bg
	goto f
am:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dI
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	eP = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(eP) >> 20)
	dJ = *(*int32)(unsafe.Add(a, _consts[13]))
	dK = Fn9991(m, dJ, 33555012, v)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = v + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66]))) = W + bf
	dG = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(W)>>4)))) = uint8(be)
	bg = W
	goto w
ak:
	dC = 0
	eM = *(*int64)(unsafe.Add(a, _consts[71]))
	eN = *(*int64)(unsafe.Add(a, _consts[72]))
	cW = eM + eN
	eO = Fn10050(m)
	a = m.M
	if cW < eO {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn10051(m, cW)
	a = m.M
ao:
	if !(uint32(J) < 8193) {
		dD = Fn10052(m, J, be)
		a = m.M
		bg = dD
		goto w
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[64]))))
	dE = Fn10048(m, av)
	a = m.M
	if dE == 0 {
		goto am
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[65]))))
	aw = av * 12
	W = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	dF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	if uint32(dF) <= uint32(W) {
		J = bf
		goto v
	}
	goto an
S:
	bj = bh
	goto T
b:
	return
g:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cZ
	goto h
W:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(Y)
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cY
	eR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	eT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eT
	Fn9290(m, b+688, b+464, b+448)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	goto Y
X:
	if k&4398046511104 != 0 {
		bm = b + 768
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
s:
	if base.F64_lt(D, float64(0)) != 0 {
		goto ap
	}
	bn = 2147483647
aq:
	if base.F64_ne(D, D) != 0 {
		goto ar
	}
	bo = bn
as:
	bp = bo
	goto Z
ap:
	bn = -2147483648
	goto aq
ar:
	bo = 0
	goto as
i:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	goto j
t:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fc
	bt = base.F64_ne(s, base.F64_convert_i32_u(d))
	if bt != 0 {
		goto at
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dW) <= uint32(d) {
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dX) <= uint32(d) {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+dY+d<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	fk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fk
	E = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a4 = float64(0)
	a3 = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d1) <= uint32(d) {
		f = o
		g = E
		F = a4
		C = a3
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d2) <= uint32(d) {
		f = o
		g = E
		F = a4
		C = a3
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+d3+d<<3)))
	if p == 0 {
		f = o
		g = E
		F = a4
		C = a3
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto av
	}
	f = o
	g = E
	F = base.F64_reinterpret_i64(p)
	C = 1
d:
	bw = base.I32_wrap_i64(C)
	if bw == 5 {
		h = 0
		goto x
	}
	aA = base.I32_trunc_sat_f64_u(F)
	bx = 2147483647
	if uint32(aA) < uint32(bx) {
		goto aw
	}
	w = bx
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(c+aA)))
	if bw != 67 {
		goto ay
	}
	by = 1
	bz = aB << (uint(by) % 32)
	if by <= bz {
		goto az
	}
	O = 374761393
m:
	bV = (int32(uint32(O)>>15) ^ O) * -2048144777
	bW = (int32(uint32(bV)>>13) ^ bV) * -1028477379
	h = int32(uint32(bW)>>16) ^ bW
x:
	fN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bX = base.I32_trunc_sat_f64_u(fN)
	if bX == 0 {
		goto a
	}
	i = c + bX
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if ac != 0 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = aK * 20
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bY = aL + x
	if base.I32_wrap_i64(f) != 5 {
		goto aB
	}
	if aL < 1 {
		goto a
	}
	bZ = base.I32_trunc_sat_f64_u(g)
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aC
	}
	b1 = b0
aD:
	ad = x
aE:
	b2 = c + ad
	d6 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	if d6 != b1 {
		goto aF
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+18))))
	if d7&255 == 5 {
		y = ad
		goto e
	}
aF:
	b3 = ad + 20
	if b3 < bY {
		ad = b3
		goto aE
	}
a:
	if bt != 0 {
		goto aG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(eC) <= uint32(d) {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eD) <= uint32(d) {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+eE+d<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
o:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fw
aI:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	fx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	Fn9136(m, b+768, b+240, b+224, b+208, 14)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto b
	}
	goto c
aa:
	fK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fK))
	df = base.F64_convert_i32_s(ay)
	dg = base.F64_convert_i32_s(ax)
	if l4 != 195 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = df
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c0
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	eY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	Fn9531(m, b+592, b+144, b+128, b+112)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
aK:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e5
	goto ab
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = df
	c1 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	Fn9566(m, b+592, b+192, b+176, b+160)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	goto aK
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	fa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
	Fn9290(m, b+656, b+64, b+48)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	goto ae
ad:
	if l&4398046511104 != 0 {
		bs = b + 768
		*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
y:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = c7
	g = dh
	F = fM
	C = fl
	goto d
k:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c6
	goto l
at:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = s
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	fd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c3
	ff = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ff
	Fn9290(m, b+768, b+432, b+416)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = s
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c4
	fg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fg
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	fh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fj
	fL = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Fn9290(m, b+768, b+400, b+384)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	c7 = c4
	dh = fL
	goto y
au:
	if n&4398046511104 != 0 {
		bu = b + 768
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
av:
	if p&4398046511104 != 0 {
		bv = b + 768
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		c7 = o
		dh = E
		goto y
	}
	f = o
	g = E
	F = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	C = int64(uint64(p)>>43) & 255
	goto d
aw:
	w = aA
	goto ax
ay:
	aH = aB + w
	if aB < 4 {
		ab = w
		aI = 374761393
		goto aL
	}
	aa = w
	bP = 374761393
aM:
	bQ = aa + 4
	d4 = *(*int32)(unsafe.Add(a, uint32(c+4+aa)))
	bR = base.I32_rotl(d4*-1028477379+bP, int32(17)) * 668265263
	if aa+8 <= aH {
		aa = bQ
		bP = bR
		goto aM
	}
	ab = bQ
	aI = bR
aL:
	if aH == ab {
		aJ = aI
		goto aN
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+ab)+4))
	bS = -1
	aJ = base.I32_rotl(d5&int32(int64(bS<<(uint((aH-ab)<<3)%32))^int64(bS))*-1028477379+aI, int32(17)) * 668265263
aN:
	bT = (int32(uint32(aJ)>>15) ^ aJ) * -2048144777
	bU = (int32(uint32(bT)>>13) ^ bT) * -1028477379
	h = int32(uint32(bU)>>16) ^ bU
	goto x
az:
	bA = bz + w
	bB = 0
	aC = bB
	bC = bB
	L = w + 2
	aD = 374761393
aO:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+L+2))))
	bE = int32(int64(bD&255<<(uint(aC)%32)) | int64(bC))
	bF = aC + 8
	if bF != 32 {
		Z = bF
		aE = bE
		N = aD
		goto aP
	}
	bG = 0
	Z = bG
	aE = bG
	N = base.I32_rotl(bE*-1028477379+aD, int32(17)) * 668265263
aP:
	bH = int32(uint32(bD) >> 8)
	if bH == 0 {
		aF = Z
		aG = aE
		goto aQ
	}
	bI = int32(int64(bH<<(uint(Z)%32)) | int64(aE))
	bJ = Z + 8
	if bJ == 32 {
		goto aR
	}
	aF = bJ
	aG = bI
aQ:
	if bA <= L {
		goto aS
	}
	bM = aF
	bN = aG
	bO = N
aT:
	aC = bM
	bC = bN
	L = L + 2
	aD = bO
	goto aO
aS:
	if aF == 0 {
		O = N
		goto m
	}
	O = base.I32_rotl(aG*-1028477379+N, int32(17)) * 668265263
	goto m
aR:
	bK = base.I32_rotl(bI*-1028477379+N, int32(17)) * 668265263
	bL = 0
	if L < bA {
		bM = bL
		bN = bL
		bO = bK
		goto aT
	}
	O = bK
	goto m
z:
	if cR != 0 {
		goto c
	}
	goto a
A:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aU
	}
	cP = 2147483647
aV:
	if base.F64_ne(G, G) != 0 {
		goto aW
	}
	cQ = cP
aX:
	cR = cQ
	goto z
aA:
	if base.I32_wrap_i64(f) != 5 {
		goto aY
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cl == 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, _consts[73]))
	el = *(*int32)(unsafe.Add(a, uint32(c+ek+ac*24)+8))
	ah = c + 17 + el
	cm = cl
aZ:
	em = *(*int32)(unsafe.Add(a, uint32(ah+-5)))
	if em != base.I32_trunc_sat_f64_u(g) {
		goto a0
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if en&255 == 5 {
		goto c
	}
a0:
	cn = cm + -1
	if cn == 0 {
		goto a
	}
	ah = ah + 12
	cm = cn
	goto aZ
e:
	if y == 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-ej), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cR = base.I32_trunc_sat_f64_s(G)
	goto z
aB:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b4&8 != 0 {
		goto a1
	}
	if aL < 1 {
		goto a
	}
	P = x
a2:
	aM = c + P
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if d8 != h {
		goto a3
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if b5 == base.I32_trunc_sat_f64_u(g) {
		y = P
		goto e
	}
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c8
	fm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fn
	d9 = Fn10130(m, b+304, b+288)
	a = m.M
	if d9 != 0 {
		y = P
		goto e
	}
a3:
	b6 = P + 20
	if b6 < bY {
		P = b6
		goto a2
	}
	goto a
aC:
	b1 = bZ
	goto aD
a1:
	if b4&32 == 0 {
		goto a4
	}
	aN = c + x
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+19)))
	ae = aO & 31
	b7 = int32(1) << (uint(aO) % 32)
	if b7 < 16 {
		af = 0
		goto B
	}
	if 15 < uint32(ae) {
		goto a5
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(ae) % 32))
a6:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto C
	}
	af = base.I32_trunc_sat_f64_s(t)
B:
	aP = int32(int64(aN) + int64(int32(20)<<(uint(aO)%32)))
	if af == 0 {
		goto a7
	}
	base.MemoryFill(m, aP, int32(0), af)
a7:
	if aK < 1 {
		goto a8
	}
	ag = 0
a9:
	ea = *(*int32)(unsafe.Add(a, uint32(aN+ag*20)))
	ca = ea
ba:
	Q = ca & int32(int64(int32(2)<<(uint(ae)%32))+int64(int32(-1)))
	if b7 < 32769 {
		goto bb
	}
	cb = 2
	cc = aP + int32(uint32(Q)>>(uint(cb)%32))*20 + Q<<(uint(cb)%32)&12
	eb = *(*int32)(unsafe.Add(a, uint32(cc)))
	if eb != 0 {
		goto D
	}
	cd = ag + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	aQ = cd
bc:
	if aQ != aK {
		ag = aQ
		goto a9
	}
a8:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ee = ed & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(ee)
a4:
	cg = c + x
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	ch = int32(int64(cg) + int64(int32(20)<<(uint(aR)%32)))
	ci = h
bd:
	R = ci & int32(int64(int32(2)<<(uint(aR)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aR)%32) < 32769 {
		goto be
	}
	cj = 2
	ef = *(*int32)(unsafe.Add(a, uint32(ch+int32(uint32(R)>>(uint(cj)%32))*20+R<<(uint(cj)%32)&12)))
	aS = ef
bf:
	if aS == 0 {
		goto a
	}
	aT = x + -20 + aS*20
	aU = c + aT
	eh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eh != h {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if ck == base.I32_trunc_sat_f64_u(g) {
		y = aT
		goto e
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	fo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fp
	ei = Fn10130(m, b+336, b+320)
	a = m.M
	if ei != 0 {
		y = aT
		goto e
	}
bg:
	ci = R + 1
	goto bd
C:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bh
	}
	b8 = 2147483647
bi:
	if base.F64_ne(t, t) != 0 {
		goto bj
	}
	b9 = b8
bk:
	af = b9
	goto B
a5:
	t = base.F64_convert_i32_s(int32(10) << (uint(ae) % 32))
	goto a6
bh:
	b8 = -2147483648
	goto bi
bj:
	b9 = 0
	goto bk
bl:
	cf = ag + 1
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(cf)
	aQ = cf
	goto bc
D:
	ca = Q + 1
	goto ba
bb:
	ce = aP + Q>>3*20 + Q<<1&14
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if ec == 0 {
		goto bl
	}
	goto D
be:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ch+R>>3*20+R<<1&14))))
	aS = eg
	goto bf
aY:
	if ac == 1 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[73]))
	cp = ac * 24
	cq = co + cp
	cr = c + cq
	z = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+6)))
	if 11 < uint32(z) {
		goto bm
	}
	if z == 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	aV = c + eo + 8
	aW = 0
bn:
	ep = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ep == h {
		goto bo
	}
	cs = aW + 1
	if z != cs {
		aV = aV + 12
		aW = cs
		goto bn
	}
	goto a
E:
	eA = *(*int32)(unsafe.Add(a, uint32(c+cM+cp)+8))
	cN = c + eA + cL*12
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO == base.I32_trunc_sat_f64_u(g) {
		goto c
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(cN+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cO)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	fq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fr
	eB = Fn10130(m, b+368, b+352)
	a = m.M
	if eB == 0 {
		goto a
	}
	goto c
bo:
	cL = aW + 1
	cM = co
	goto E
bm:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = A + cq
	ct = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ai = 32
bp:
	aj = ai << 1
	if ai < z<<1 {
		ai = aj
		goto bp
	}
	aY = ai + -1
	if ct != 0 {
		cB = ct
		goto bq
	}
	if uint32(aj) < 8193 {
		goto br
	}
	eq = Fn10019(m, aj, 0)
	a = m.M
	S = eq
p:
	cw = 2147483647
	if uint32(S) < uint32(cw) {
		goto bs
	}
	al = cw
bt:
	if z < 1 {
		goto bu
	}
	a0 = 0
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(A+cu+8+a0*12)))
	cx = ew
bw:
	cy = cx & aY
	cz = 1
	cA = A + al + cy<<(uint(cz)%32)
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	if ex != 0 {
		cx = cy + cz
		goto bw
	}
	a1 = a0 + 1
	*(*uint16)(unsafe.Add(a, uint32(cA))) = uint16(a1)
	if a1 < z {
		a0 = a1
		goto bv
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = al
	cB = al
bq:
	cC = A + cB
	cD = h & aY
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cC+cD<<1))))
	if cE == 0 {
		goto F
	}
	cF = cE
	cG = cD
bx:
	cH = cF & 65535
	ey = *(*int32)(unsafe.Add(a, uint32(A+cu+-4+cH*12)))
	if ey == h {
		goto by
	}
	cI = 1
	cJ = (cG + cI) & aY
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cC+cJ<<(uint(cI)%32)))))
	if cK == 0 {
		goto F
	}
	cF = cK
	cG = cJ
	goto bx
G:
	if a2 == 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, _consts[73]))
	cL = a2
	cM = ez
	goto E
br:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>3))+uint32(_consts[64]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[65]))))
	aZ = cv * 12
	B = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	er = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
	if uint32(er) <= uint32(B) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66]))) = B + ak
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[68]))
	eu = 254
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(B)>>4)))) = uint8(eu)
	if ak == es {
		S = B
		goto p
	}
	base.MemoryFill(m, A+B, int32(0), ak)
	S = B
	goto p
bz:
	ev = Fn10019(m, ak, 0)
	a = m.M
	S = ev
	goto p
bs:
	al = S
	goto bt
F:
	a2 = 0
	goto G
by:
	a2 = cH
	goto G
aU:
	cP = -2147483648
	goto aV
aW:
	cQ = 0
	goto aX
n:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dc
	goto o
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = s
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = db
	fs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
	fu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fu
	Fn9290(m, b+640, b+272, b+256)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	goto aI
aH:
	if q&4398046511104 != 0 {
		cS = b + 768
		*(*int64)(unsafe.Add(a, uint32(cS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
}
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, Z, k, aa, ab, bB, bC, bD, ac, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, ad, ae, bN, bO, C, af, r, bP, bQ, bR, bS, s, ag, ah int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, ai, aj, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, ak, cg, al, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, am, cw, cx, an, ao int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ap, aq, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, ar, as, at, au, cQ, cR, cS, cT, av, aw, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, ax, ay, c7, c8, c9 int64
	var da, db, az, dc, dd, de, D, df, dg, dh, di int64
	var dj, b, c, aA, dk, dl, E, aB, dm, aC, t, dn, do, aD, aE, dp int32
	var dq, aF, F, u, dr, ds, l, n, dt, aG, v, G, i, du, dv, dw int32
	var dx, dy, o, dz, dA, dB, aH, H, I, dC, aI, dD, aJ, dE, J, aK int32
	var K, aL, aM, aN, dF, aO, aP, w, L, aQ, dG, N, dH, dI, dJ, dK int32
	var dL, aR, aS, f, aT, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aU, dV int32
	var dW, dX, dY, dZ, O, aV, d0, d1, d2, d3, d4, d5, d6, x, aW, P int32
	var d7, d8, p, d9, aX, aY, aZ, ea, eb, ec, a0, a1, a2, a3, ed, Q int32
	var a4, a5, ee, ef, eg, eh, a6, a7, ei, ej, ek, el, em, en, eo, a8 int32
	var a9, ep, eq, er, es, ba, R, et, eu, ev, bb, ew, ex, ey, ez, q int32
	var y, eA, d, bc, eB, eC, eD, eE, eF, eG, eH, S, bd, be, eI, z int32
	var eJ, eK, T, U, bf, bg, bh, eL, eM, eN, eO, eP, eQ, A, eR, eS int32
	var V, W, bi, bj, bk, eT, eU, bl, X, B, eV, eW, eX, bm, bn, bo int32
	var eY, eZ, bp, e0, e1, e2, e3, e4, e5 int32
	var bq, e6, Y, e7, br, e8, e9, bs, bt, bu, j, bv, bw, h, fa, fb float64
	var bx, fc, by, fd, fe, g, bz, bA float64
	_, _, _, _, _, _, _, _, _, _, _ = dp, dA, dM, dY, d0, d1, d6, ef, ej, er, ez
	e = 0
	dj = m.G0
	b = dj - 1232
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = c & 31
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if c != 72 {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+base.I32_trunc_sat_f64_u(bq))+12))
	f = dl
b:
	aT = int32(1) << (uint(aA^16) % 32)
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[74]))
	dO = *(*int32)(unsafe.Add(a, _consts[75]))
	if dN != dO {
		goto c
	}
	if f != 0 {
		goto c
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[76]))
	if dQ&aT == dP {
		goto c
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	ab = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	Fn9303(m, b+1168, b+944, b+928, -1793307432)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if c != 81 {
		goto c
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1176)))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	dS = *(*int32)(unsafe.Add(a, _consts[77]))
	if dS != 0 {
		aU = 87928
		goto t
	}
	dT = Fn9388(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aU = dT
t:
	if bD != 6 {
		goto c
	}
	if aU != base.I32_trunc_sat_f64_u(e7) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4680778779361017856
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	dW = Fn10049(m, dV, 81)
	a = m.M
	br = base.F64_convert_i32_u(dW)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = br
	ac = 81
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn9096(m, b+1200, b+64, b+48, b+32, b+16)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = br
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	dY = Fn10003(m, b)
	a = m.M
f:
	m.G0 = b + 1232
	return
s:
	E = 0
	aB = *(*int32)(unsafe.Add(a, _consts[79]))
	if aB == E {
		f = E
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&28)+uint32(_consts[80])))
	if int32(uint32(dm)>>(uint(aA)%32))&1 == 0 {
		f = E
		goto b
	}
	aC = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = *(*int32)(unsafe.Add(a, uint32(t+aB)))
	if dn == aC {
		f = aC
		goto b
	}
	do = 0
	aD = *(*int32)(unsafe.Add(a, _consts[81]))
	if aD != 0 {
		aJ = aD
		goto u
	}
	aE = b + 1216
	dp = 0
	dq = m.G0
	aF = 16
	F = dq - aF
	m.G0 = F
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*int32)(unsafe.Add(a, _consts[79]))
	ds = *(*int32)(unsafe.Add(a, uint32(u+dr)))
	l = aF
v:
	if l*3 < ds<<3+8 {
		l = l << 1
		goto v
	}
	n = l << 2
	if uint32(n) < 8193 {
		goto w
	}
	dt = Fn10019(m, n, 0)
	a = m.M
	o = dt
g:
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = o
	if n == dz {
		goto x
	}
	base.MemoryFill(m, u+o, int32(0), n)
x:
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = l
	dB = *(*int32)(unsafe.Add(a, _consts[79]))
	aH = *(*int32)(unsafe.Add(a, uint32(u+dB)))
	if aH < 1 {
		goto y
	}
	H = 0
	I = 8
z:
	dC = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9038(m, F, I+dC, H)
	a = m.M
	aI = H + 1
	if aH != aI {
		H = aI
		I = I + 16
		goto z
	}
y:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(aE))) = Z
	m.G0 = F + 16
	dD = *(*int32)(unsafe.Add(a, _consts[81]))
	aJ = dD
u:
	dE = *(*int32)(unsafe.Add(a, _consts[82]))
	J = base.I32_trunc_sat_f64_u(bq)
	aK = 2147483647
	if uint32(J) < uint32(aK) {
		goto A
	}
	K = aK
B:
	aL = (int32(uint32(K)>>16) ^ K) * 2146121005
	aM = (dE + -1) & (int32(uint32(aL)>>15) ^ c ^ aL)
	aN = *(*int32)(unsafe.Add(a, uint32(t+aJ+aM<<2)))
	if aN == 0 {
		f = do
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, _consts[79]))
	aO = aN
	aP = aM
	w = dF
C:
	L = t + w + aO<<4
	k = *(*int64)(unsafe.Add(a, uint32(L+-8)))
	if 18444492273895866367 < uint64(k) {
		goto D
	}
	Y = base.F64_reinterpret_i64(k)
	N = w
i:
	if base.I32_trunc_sat_f64_u(Y) != J {
		goto j
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(L+4))))
	if c != dH {
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(L)))
	f = dI
	goto b
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[64]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[65]))))
	G = aG * 12
	i = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	if uint32(du) <= uint32(i) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66]))) = i + v
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[68]))
	dx = 254
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(i)>>4)))) = uint8(dx)
	if v == dv {
		o = i
		goto g
	}
	base.MemoryFill(m, u+i, int32(0), v)
	o = i
	goto g
E:
	dy = Fn10019(m, v, 0)
	a = m.M
	o = dy
	goto g
A:
	K = J
	goto B
F:
	f = dJ
	goto b
D:
	if k&4398046511104 != 0 {
		aQ = b + 1216
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		dG = *(*int32)(unsafe.Add(a, _consts[79]))
		e6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
		Y = e6
		N = dG
		goto i
	}
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	N = w
	goto i
j:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[81]))
	dL = *(*int32)(unsafe.Add(a, _consts[82]))
	aR = (dL + -1) & (aP + 1)
	aS = *(*int32)(unsafe.Add(a, uint32(t+dK+aR<<2)))
	if aS != 0 {
		aO = aS
		aP = aR
		w = N
		goto C
	}
	goto F
k:
	Fn10017(m, 42, 53464)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 53408)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 53312)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 53176)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 53176)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 53208)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ae
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	Fn9303(m, b+1216, b+912, b+896, -1793307432)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = C
	af = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = C
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	O = base.I32_trunc_sat_f64_u(e8)
	r = C & 4294967295
	if r != 0 {
		goto K
	}
	if O == 0 {
		goto l
	}
K:
	aV = base.I32_wrap_i64(r)
	if aV&-129 == 67 {
		goto h
	}
	if aV < 6 {
		goto h
	}
	if base.B2i32(r == 7)&base.B2i32(O == 0) != 0 {
		goto h
	}
	d0 = 8
	*(*int64)(unsafe.Add(a, _consts[83])) = 2
	d1 = 0
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bS
	Fn9290(m, b+1216, b+880, b+864)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ag
	if s == 0 {
		goto l
	}
	if s != 7 {
		goto m
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(e9) != 0 {
		goto m
	}
l:
	if c != 81 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4680778779361017856
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	d4 = Fn10049(m, d3, 81)
	a = m.M
	bs = base.F64_convert_i32_u(d4)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = bs
	ah = 81
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	Fn9096(m, b+1200, b+144, b+128, b+112, b+96)
	a = m.M
	d5 = m.ExcPending
	if d5 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
		*(*float64)(unsafe.Add(a, uint32(l0))) = bs
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
		d6 = Fn10003(m, b+80)
		a = m.M
		goto f
	}
a:
	return
m:
	x = base.B2i32(f == 0)
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if aj != 1 {
		goto L
	}
	if base.B2i32(ai != 1)|base.F64_ne(bt, bu) != 0 {
		goto d
	}
	p = x
e:
	d9 = 0
	j = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_gt(j, float64(-2.147483649e+09)) == d9 {
		goto n
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aZ = base.I32_trunc_sat_f64_s(j)
M:
	if c != 81 {
		h = float64(0)
		goto N
	}
	ea = *(*int32)(unsafe.Add(a, _consts[77]))
	if ea != 0 {
		a0 = 87928
		goto O
	}
	eb = Fn9388(m)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	a0 = eb
O:
	if a0 == O {
		goto P
	}
	bv = float64(0)
Q:
	if r == 6 {
		goto R
	}
	bw = float64(0)
S:
	h = bw
N:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto o
	}
	a3 = base.I32_trunc_sat_f64_s(h)
T:
	if p&aZ&a3 == 0 {
		goto U
	}
	Fn9435(m, b+1216, c)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cb
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a4 = Q + base.I32_trunc_sat_f64_u(fa)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if a5&16 != 0 {
		goto V
	}
	ee = a5 | 16
	*(*uint8)(unsafe.Add(a, uint32(a4)+4)) = uint8(ee)
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = eg + 1
V:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cd
	Fn9295(m, b+1216, b+784)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cf
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a6 = Q + base.I32_trunc_sat_f64_u(fb)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if a7&16 != 0 {
		goto W
	}
	ei = a7 | 16
	*(*uint8)(unsafe.Add(a, uint32(a6)+4)) = uint8(ei)
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = ek + 1
W:
	el = *(*int32)(unsafe.Add(a, _consts[87]))
	if el != 0 {
		bx = float64(87912)
		goto X
	}
	em = Fn9384(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bx = base.F64_convert_i32_u(em)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bx
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cg
	Fn9295(m, b+1120, b+768)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a8 = Q + base.I32_trunc_sat_f64_u(fc)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if a9&16 == 0 {
		goto Y
	}
	ep = *(*int32)(unsafe.Add(a, _consts[75]))
	R = ep
Z:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = R
	ev = *(*int32)(unsafe.Add(a, _consts[76]))
	if eu == R {
		goto aa
	}
	bb = et
ab:
	*(*int32)(unsafe.Add(a, _consts[76])) = int32(int64(aT) | int64(bb))
	if c != 81 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4680778779361017856
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	ex = Fn10049(m, ew, 81)
	a = m.M
	by = base.F64_convert_i32_u(ex)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = by
	al = 81
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	Fn9096(m, b+1200, b+752, b+736, b+720, b+704)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = by
	co = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cp
	ez = Fn10003(m, b+688)
	a = m.M
	goto f
d:
	p = 0
	goto e
L:
	aW = base.I32_wrap_i64(ai)
	P = base.I32_wrap_i64(aj)
	if P&-129 != 67 {
		goto ac
	}
	if aW&-129 == 67 {
		goto ad
	}
ac:
	if P != aW {
		goto d
	}
	if P != 4 {
		goto ae
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b5
	d7 = Fn10146(m, b+848, b+832)
	a = m.M
	if d7 != 0 {
		goto d
	}
	p = x
	goto e
ad:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	d8 = Fn10130(m, b+816, b+800)
	a = m.M
	if d8 != 0 {
		p = x
		goto e
	}
	goto d
ae:
	if base.I32_trunc_sat_f64_u(bt) != base.I32_trunc_sat_f64_u(bu) {
		goto d
	}
	p = x
	goto e
n:
	if base.F64_lt(j, float64(0)) != 0 {
		goto af
	}
	aX = 2147483647
ag:
	if base.F64_ne(j, j) != 0 {
		goto ah
	}
	aY = aX
ai:
	aZ = aY
	goto M
af:
	aX = -2147483648
	goto ag
ah:
	aY = 0
	goto ai
P:
	bv = float64(1)
	goto Q
R:
	bw = bv
	goto S
o:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aj
	}
	a1 = 2147483647
ak:
	if base.F64_ne(h, h) != 0 {
		goto al
	}
	a2 = a1
am:
	a3 = a2
	goto T
aj:
	a1 = -2147483648
	goto ak
al:
	a2 = 0
	goto am
U:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cr
	q = b + 1216
	y = b + 672
	eA = m.G0
	d = eA - 48
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bc == 6 {
		goto an
	}
	if bc != 33 {
		goto ao
	}
	cs = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ct
	Fn8721(m, d+32, d+16)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = cv
	Fn8779(m, q, d)
	a = m.M
p:
	m.G0 = d + 48
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto H
	}
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if am == 1 {
		goto ap
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eE != 0 {
		goto aq
	}
	Fn9120(m, b+1216, 4)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cx
	an = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	Fn9303(m, b+1120, b+544, b+528, 132808088)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	Fn9306(m, b+1216, b+512, b+496)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = 2
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88]))) = bd
	*(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[89]))) = 9009810594856960
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cF
	be = 2097744
	Fn10109(m, be, eH, b+480)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	Fn10109(m, be, 1, b+464)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[89]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4701759282285117440
	B = b + 1008
ar:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 72
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	c8 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c9
	Fn9894(m, b+1104, b+448, b+432, b+416, b+400)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	eW = Fn9097(m, b+384)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	g = base.F64_convert_i32_u(eW)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = g
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto q
	}
	bo = base.I32_trunc_sat_f64_s(g)
at:
	if am != 1 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(bo)
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	dc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	eY = Fn10148(m, b+208, b+192)
	a = m.M
	if eY == -1 {
		goto G
	}
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if uint32(eZ+-87) < 2 {
		goto av
	}
	bz = float64(0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bz
	if uint32(c+-87) < 2 {
		goto ax
	}
	bA = float64(0)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = bA
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	df = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dg
	bp = Fn10151(m, b+176, b+160)
	a = m.M
	if bp != 2 {
		goto az
	}
	goto k
Y:
	eq = a9 | 16
	*(*uint8)(unsafe.Add(a, uint32(a8)+4)) = uint8(eq)
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[75]))
	ba = es + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = ba
	R = ba
	goto Z
aa:
	bb = ev
	goto ab
an:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(y)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+base.I32_trunc_sat_f64_u(fd))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(eD)>>4) & 1)
	goto p
ao:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto p
aq:
	eQ = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	eR = 7
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	V = Fn10049(m, eS, eR)
	a = m.M
	W = A + V
	*(*int64)(unsafe.Add(a, uint32(W))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eQ
	bi = V + 16
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto aA
	}
	bk = bj
aB:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bk
	av = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(V)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	Fn9303(m, b+1120, b+656, b+640, 132808088)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	Fn9306(m, b+1216, b+624, b+608)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bl = 3
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91]))) = bl
	*(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[92]))) = 9009948033810432
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c1
	X = 2097776
	Fn10109(m, X, 0, b+592)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	Fn10109(m, X, 1, b+576)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c5
	Fn10109(m, X, 2, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4701759351004594176
	B = b + 976
	goto ar
ap:
	eI = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = 7
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	T = Fn10049(m, eK, eJ)
	a = m.M
	U = z + T
	*(*int64)(unsafe.Add(a, uint32(U))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = eI
	bf = T + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto aC
	}
	bh = bg
aD:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bh
	ap = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	Fn9303(m, b+1120, b+368, b+352, 132808088)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cN
	Fn9306(m, b+1216, b+336, b+320)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93]))) = 2
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[94]))) = 9009673155903488
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	Fn10109(m, 2097712, 0, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94]))) = 1
	ar = 4701759213565640704
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ar
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	Fn9894(m, b+1104, b+288, b+272, b+256, b+240)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cT
	eO = Fn9099(m, b+224)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	g = base.F64_convert_i32_u(eO)
	goto as
aC:
	bh = bf
	goto aD
aA:
	bk = bi
	goto aB
q:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aE
	}
	bm = 2147483647
aF:
	if base.F64_ne(g, g) != 0 {
		goto aG
	}
	bn = bm
aH:
	bo = bn
	goto at
aE:
	bm = -2147483648
	goto aF
aG:
	bn = 0
	goto aH
av:
	bz = float64(1)
	goto aw
ax:
	bA = float64(1)
	goto ay
r:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto f
az:
	if bp == 0 {
		goto k
	}
	goto r
	goto r
}
