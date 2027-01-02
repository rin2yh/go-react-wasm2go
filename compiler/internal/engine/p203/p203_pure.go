package p203

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p202"
	"unsafe"
)

func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, P, c, Q, t, aW, u, B, aX, R, S, T, aY int32
	var U, v, aZ, w, C, a0, V, W, X, a1, a2, l, x, a3, e, Y int32
	var a4, a5, a6, a7, a8, a9, ba, bb, Z, y, aa, ab, D, ac, g, bc int32
	var bd, be, ad, bf, bg, bh, bi, bj, ae, af, h, bk, bl, bm, ag, bn int32
	var bo, bp, bq, br, E, bs, ah, z, bt, bu, bv, ai, A, aj, ak, F int32
	var bw, bx, n, al, am, by, bz, bA, an, ao, ap, aq, ar, bB, as, at int32
	var bC, bD, bE, bF, bG int32
	var d, bH, bI, bJ, bK, bL, G, bM, bN, bO, bP, bQ, au, av, bR, bS int64
	var aw, bT, bU, bV, bW, ax, bX, bY, bZ, b0, b1, b2, b3, b4, ay, az int64
	var aA, b5, H, aB, aC, aD, b6, I, aE, aF, b7, b8, b9, ca, i, cb int64
	var cc, cd, ce, aG, aH, cf, aI, cg, ch, ci, cj, J, ck, cl, cm, cn int64
	var co, cp, j, cq, K, aJ, cr, cs, L, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, aL, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn int64
	var do, dp, dq, dr, o, ds, p, dt, aM, aN, du, dv, f, q, dw, aO float64
	var dx, N, dy, r, dz, dA, aP, dB, dC, k, s, dD, dE, aQ, O, aR float64
	var aS float64
	aT = m.G0
	b = aT - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+848)) < 131073 {
		goto j
	}
	Fn8678(m, b+848)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = c + l1
	do = *(*float64)(unsafe.Add(a, uint32(Q)+840))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = do
	dp = *(*float64)(unsafe.Add(a, uint32(l3)))
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bI == 7 {
		goto B
	}
	t = P
C:
	if t == 0 {
		u = P
		goto D
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = aW
D:
	if u == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[2])))
	if int32(uint32(B)>>16) != u {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	R = c + aX
	S = B & 65535
	T = S << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	dq = *(*float64)(unsafe.Add(a, uint32(R+T+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dq
E:
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bM
	U = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bN == 7 {
		goto F
	}
	v = U
G:
	if v == 0 {
		w = U
		goto H
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = aZ
H:
	o = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if w == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[3])))
	if int32(uint32(C)>>16) != w {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	V = c + a0
	W = C & 65535
	X = W << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	ds = *(*float64)(unsafe.Add(a, uint32(V+X+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ds
I:
	au = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	Fn10157(m, b+704, b+584, 128016, 3092136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	aw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	p = *(*float64)(unsafe.Add(a, uint32(b)+704))
	l = b + 688
	x = b + 568
	a3 = m.G0
	e = a3 - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Y == 6 {
		goto J
	}
	if Y != 33 {
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bU
	Fn8721(m, e+32, e+16)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bW
	Fn8779(m, l, e)
	a = m.M
m:
	m.G0 = e + 48
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ax+-1) {
		goto L
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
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
B:
	t = base.I32_trunc_sat_f64_u(dp)
	goto C
k:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	Fn9162(m, b+704, b+616, 128016, 3091992)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto E
F:
	v = base.I32_trunc_sat_f64_u(dr)
	goto G
l:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	Fn9162(m, b+704, b+600, 128032, 3092064)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = *(*float64)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(dt))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(a6)>>4) & 1)
	goto m
K:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto m
n:
	Fn9120(m, b+752, 8)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	Fn10157(m, b+736, b+536, 376, 3092208)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	Fn9306(m, b+704, b+520, b+504)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = -2251799813685248
	ay = G + -1
	if 3 < uint64(ay) {
		goto d
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto M
	}
	az = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(az) {
		goto N
	}
	aA = az
O:
	H = aA
p:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	aB = aw + -1
	if 3 < uint64(aB) {
		goto e
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aC = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aC) {
		goto Q
	}
	aD = aC
R:
	I = aD
q:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	Fn9895(m, b+832, b+488, b+472, b+456, 3, b+664)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	Fn9551(m, b+720, b+440)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Z = base.I32_trunc_sat_f64_u(du)
	y = c + Z
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if aa == 0 {
		goto r
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = base.I32_trunc_sat_f64_u(dv)
	D = c + ab
	f = float64(0)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(f)
T:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bc) <= uint32(g) {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bd) <= uint32(g) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+be+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
g:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cf
	if base.I32_wrap_i64(aH) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+648)) = base.F64_convert_i32_u(Z)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cg
	Fn9424(m, b+784, b+392, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
V:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ci
W:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cj
	J = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	q = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bh = Fn10129(m, b+376, 127208, 15)
	a = m.M
	if bh != 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cl
	bi = Fn10129(m, b+360, 127232, 16)
	a = m.M
	if bi != 0 {
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	bj = Fn10129(m, b+344, 127256, 13)
	a = m.M
	if bj != 0 {
		goto b
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cp
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae != 72 {
		goto X
	}
	if J != 1 {
		goto h
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(q)
Y:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(q, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bk) <= uint32(h) {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bl) <= uint32(h) {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bm+h<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto Z
	}
	L = 1
	N = base.F64_reinterpret_i64(j)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = N
i:
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+824)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if br != 1 {
		goto aa
	}
	E = base.I32_wrap_i64(aK)
	if E == 72 {
		goto ab
	}
	if E == 81 {
		goto ac
	}
	if E != 0 {
		goto ad
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ax == 0 {
		goto o
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	a7 = Fn10003(m, b+552)
	a = m.M
	if a7 == 0 {
		goto o
	}
	goto n
d:
	H = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto p
M:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	b5 = Fn9997(m, o)
	a = m.M
	H = b5
	goto p
N:
	aA = 9221120237041090560
	goto O
e:
	I = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto q
P:
	if base.F64_ge(p, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	b6 = Fn9997(m, p)
	a = m.M
	I = b6
	goto q
Q:
	aD = 9221120237041090560
	goto R
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE == 0 {
		goto ah
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ai:
	m.G0 = b + 2896
	return
s:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aj
	}
	ac = 0
ak:
	g = ac
	goto T
aj:
	ac = -1
	goto ak
f:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	goto g
t:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ce
	Fn9290(m, b+800, b+424, b+408)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto W
U:
	if i&4398046511104 != 0 {
		ad = b + 704
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
b:
	aS = base.F64_add(f, float64(1))
	if base.F64_lt(aS, base.F64_convert_i32_u(aa)) != 0 {
		f = aS
		goto S
	}
	goto r
h:
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	Fn9878(m, b+704, b+296, b+280)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cK
	goto i
X:
	if ae&-129 != 67 {
		goto h
	}
	if J != 1 {
		goto h
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	Fn9060(m, b+704, b+328, b+312)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	goto i
u:
	if base.F64_gt(q, float64(0)) != 0 {
		goto al
	}
	af = 0
am:
	h = af
	goto Y
al:
	af = -1
	goto am
v:
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	Fn9878(m, b+704, b+264, b+248)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cy
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = base.F64_convert_i32_u(ab)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	cr = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cr
	Fn9424(m, b+704, b+232, h)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+704))
	L = cs
	N = dx
	goto w
Z:
	if j&4398046511104 == 0 {
		goto an
	}
	ag = b + 704
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+704))
	K = cq
	aO = dw
ao:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		N = aO
		goto w
	}
	goto c
an:
	K = int64(uint64(j)>>43) & 255
	aO = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ao
aa:
	if aK == 0 {
		goto ag
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	Fn9292(m, b+704, b+216, b+200, b+184)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
ad:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	Fn9292(m, b+768, b+72, b+56, b+40)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
ac:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if cV != 1 {
		goto ap
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+784))
	k = dB
aq:
	s = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto x
	}
	A = base.I32_trunc_sat_f64_u(s)
ar:
	if base.F64_ne(s, base.F64_convert_i32_u(A)) != 0 {
		goto y
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aj = c + base.I32_trunc_sat_f64_u(dD)
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != -1 {
		ar = ak
		goto as
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	F = b + 152
	bw = 0
	bx = m.G0
	n = bx - 16
	m.G0 = n
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = *(*float64)(unsafe.Add(a, uint32(F)))
	am = al + base.I32_trunc_sat_f64_u(dE)
	by = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(by-bz+al)))
	if bA&2147483647 == 2147483646 {
		aq = bw
		goto at
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(n))) = c3
	an = Fn9061(m, n)
	a = m.M
	ao = 0
	if ao < an {
		goto au
	}
	ap = ao
av:
	aq = ap
at:
	m.G0 = n + 16
	ar = aq
as:
	if uint32(ar) <= uint32(A) {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ax:
	*(*uint8)(unsafe.Add(a, uint32(c+bB+A)+4)) = uint8(at)
y:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	goto b
ab:
	dy = *(*float64)(unsafe.Add(a, uint32(b)+816))
	r = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto z
	}
	z = base.I32_trunc_sat_f64_u(r)
ay:
	if 2147483646 < uint32(z) {
		goto A
	}
	if base.F64_ne(r, base.F64_convert_i32_u(z)) != 0 {
		goto A
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	Fn10112(m, base.I32_trunc_sat_f64_u(dy), z, b+88)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aL = cN
	aP = dz
az:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aP
	goto b
z:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aA
	}
	ah = 0
aB:
	z = ah
	goto ay
aA:
	ah = -1
	goto aB
A:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	Fn9292(m, b+704, b+136, b+120, b+104)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aL = cU
	aP = dA
	goto az
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bu != 1 {
		goto aC
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cX
aD:
	dC = *(*float64)(unsafe.Add(a, uint32(b)+704))
	k = dC
	goto aq
aC:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	Fn9062(m, b+704, b+168)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto aD
x:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aE
	}
	ai = 0
aF:
	A = ai
	goto ar
aE:
	ai = -1
	goto aF
au:
	ap = an
	goto av
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		as = 0
		goto aG
	}
	aQ = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aQ)), k)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aH
	}
	aR = O
aI:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
aG:
	at = as
	goto ax
aH:
	aR = base.F64_add(O, aQ)
	goto aI
ah:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto ai
}
func Fn2412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aB, b, aC, aD, x, d, e, aE, f, o, aF, y, z, A, aG, aH int32
	var B, g, aI, h, p, aJ, C, D, E, aK, aL, aM, F, aN, aO, aP int32
	var aQ, aR, aS, aT, i, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, G, j, a6, k, q, a7, H, I, J, a8, K, L, a9, ba, bb int32
	var bc, N, l, bd, n, r, be, O, P, Q, bf, bg, R, bh, bi, bj int32
	var bk, bl int32
	var c, bm, bn, bo, bp, s, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, t, u, S, T, bB, bC, U, bD, bE, V, bF, bG, bH, W, X int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, Y, bU, bV, Z int64
	var aa, bW, bX, ab, bY, bZ, b0, ac, ad, b1, b2, b3, b4, ae, af, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, ag, cf, cg, ch, ci, ah, ai int64
	var cj, ck, aj, ak, cl, cm, al, am, cn, co, cp, cq, cr, cs, ct, cu int64
	var an, ao, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, v, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, ap, aq, ar, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, as int64
	var c0, c1, c2, c3, c4, at, au, c5, av, aw, w, c6, ax, ay, c7, c8 float64
	var c9, az, aA, da, db, dc float64
	aB = m.G0
	b = aB - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+1168)) < 131073 {
		goto f
	}
	Fn8678(m, b+1168)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto p
	}
	e = x
q:
	if e == 0 {
		f = x
		goto r
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aE
r:
	if f == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(o)>>16) != f {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	y = d + aF
	z = o & 65535
	A = z << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bn
	c1 = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c1
s:
	s = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = s
	bq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bq
	if s == 0 {
		goto h
	}
	if s != 7 {
		goto t
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto h
	}
t:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bs
	Fn10157(m, b+1120, b+800, 262944, 3195312)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bw
	B = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto u
	}
	g = B
v:
	if g == 0 {
		h = B
		goto w
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aI
w:
	if h == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(p)>>16) != h {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	C = d + aJ
	D = p & 65535
	E = D << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = by
	c4 = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c4
x:
	t = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	S = 4638566878703255552
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bB
	Fn9870(m, b+944, b+768, b+752, b+736)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(U+-1) {
		goto y
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+944))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = w
	i = d + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	c6 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	Fn10157(m, b+1104, b+512, 376, 3195600)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	Fn8763(m, b+848, b+496)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	ad = 4688557549249626112
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	Fn9218(m, b+960, b+480, b+464, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	Fn9933(m, b+960, b+432, b+416, b+400, b+384, b+368)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	Fn10157(m, b+1152, b+352, 135424, 3195672)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(ag+-1) {
		goto z
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto k
	}
b:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 3216
	return
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(c0)
	goto q
g:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	Fn9162(m, b+960, b+816, 245536, 3195240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g = base.I32_trunc_sat_f64_u(c3)
	goto v
i:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	Fn9162(m, b+960, b+784, 267832, 3195384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto x
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	F = d + l1
	c5 = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c5
	V = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	Fn10157(m, b+1056, b+704, 376, 3195456)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bH
	Fn8763(m, b+912, b+688)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	X = 4688557961566486528
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	Fn9218(m, b+1040, b+672, b+656, b+640)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	Fn9876(m, b+880, b+624, b+608, b+592, b+576)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(Y+-1) {
		goto B
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto d
	}
	goto b
y:
	if U == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	aM = Fn10003(m, b+720)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto j
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aS == 0 {
		goto A
	}
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aa
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	Fn9166(m, b+1088, b+544, 135424, b+528, 3195528, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
B:
	if Y == 0 {
		goto d
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	aR = Fn10003(m, b+560)
	a = m.M
	if aR != 0 {
		goto b
	}
	goto d
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ci
	Fn10157(m, b+960, b+320, 97528, 3195744)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	a1 = Fn10129(m, b+304, 99304, 13)
	a = m.M
	if a1 != 0 {
		goto e
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	Fn10157(m, b+960, b+288, 97528, 3195816)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	a3 = Fn10129(m, b+272, 99256, 20)
	a = m.M
	if a3 != 0 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	Fn10157(m, b+960, b+256, 97528, 3195888)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	a5 = Fn10129(m, b+240, 245096, 18)
	a = m.M
	if a5 != 0 {
		goto e
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = co
	G = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto C
	}
	j = G
D:
	if j == 0 {
		k = G
		goto E
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = a6
E:
	if k == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[7])))
	if int32(uint32(q)>>16) != k {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	H = d + a7
	I = q & 65535
	J = I << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cq
	c8 = *(*float64)(unsafe.Add(a, uint32(H+J+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c8
F:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = w
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(K)
	an = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = an
	L = d + K
	c9 = *(*float64)(unsafe.Add(a, uint32(L)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = c9
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(L)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	Fn10157(m, b+1008, b+64, 274840, 3196032)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	Fn9876(m, b+960, b+48, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
z:
	if ag == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	aZ = Fn10003(m, b+336)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto k
e:
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	Fn10157(m, b+960, b+224, 3152, 3196104)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	if 1 < uint64(v+-1) {
		goto G
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto m
	}
	goto b
C:
	j = base.I32_trunc_sat_f64_u(c7)
	goto D
l:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	Fn9162(m, b+960, b+80, 245448, 3195960)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto F
m:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cK
	N = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto H
	}
	l = N
I:
	if l == 0 {
		n = N
		goto J
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = bd
J:
	if n == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[8])))
	if int32(uint32(r)>>16) != n {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	O = d + be
	P = r & 65535
	Q = P << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	db = *(*float64)(unsafe.Add(a, uint32(O+Q+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = db
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	R = d + bg
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(R)+944)))
	dc = *(*float64)(unsafe.Add(a, uint32(R)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	Fn10157(m, b+992, b+176, 274864, 3196248)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	Fn10157(m, b+976, b+160, 3152, 3196320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cU
	Fn9876(m, b+960, b+144, b+128, b+112, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
G:
	if v == 0 {
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	bc = Fn10003(m, b+208)
	a = m.M
	if bc == 0 {
		goto b
	}
	goto m
H:
	l = base.I32_trunc_sat_f64_u(da)
	goto I
n:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cO
	Fn9162(m, b+960, b+192, 245448, 3196176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aV, b, aW, aX, aY, aZ, g, k, a0, e, H, a1, a2, a3, a4, a5 int32
	var l, I, J, w, a6, a7, a8, K, a9, L, x, ba, bb, bc, bd, be int32
	var N, c, h, bf, n, y, bg, O, P, Q, R, bh, S, i, bi, o int32
	var z, bj, T, U, V, W, bk, X, p, bl, q, A, bm, Y, Z, aa int32
	var bn, bo, bp, bq, B, ab, r, br, s, C, bs, ac, ad, ae, bt, bu int32
	var bv, bw, af, t, bx, u, D, by, ag, ah, ai, bz, bA, bB, E, f int32
	var aj, bC, bD, bE, ak, j, bF, v, F, bG, al, am, an, ao, bH, bI int32
	var bJ, bK, bL int32
	var d, ap, bM, bN, aq, bO, bP, bQ, bR, bS, bT, bU, bV, ar, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, as, at, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, au, av, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, aw, cz, cA, cB, cC, cD, cE int64
	var cF, ax, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, ay, az, aA, aB int64
	var aC, cQ, cR, cS, cT, cU, cV, aD, aE, cW, cX, G, cY, cZ, c0, c1 int64
	var c2, c3, c4, aF, aG, c5, c6, c7, c8, c9, da, db, dc, dd, aH, de int64
	var df, dg, dh, aI, di, dj, dk, dl int64
	var aJ, aK, dm, aL, aM, dn, aN, aO, aP, aQ, do, dp, dq, dr, ds, dt float64
	var aR, aS, du, dv, aT, aU, dw, dx, dy, dz, dA, dB float64
	aV = m.G0
	b = aV - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+880)) < 131073 {
		goto h
	}
	Fn8678(m, b+880)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ap+-1) {
		goto x
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 893064)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	Fn8752(m, b+864, b+600)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	g = b + 688
	k = b + 584
	a0 = m.G0
	e = a0 - 48
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if H == 6 {
		goto y
	}
	if H != 33 {
		goto z
	}
	bS = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bT
	Fn8721(m, e+32, e+16)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bV
	Fn8779(m, g, e)
	a = m.M
k:
	m.G0 = e + 48
	ar = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ar+-1) {
		goto A
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243880)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if ap == 0 {
		goto j
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	aY = Fn10003(m, b+616)
	a = m.M
	if aY == 0 {
		goto j
	}
	goto i
y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = *(*float64)(unsafe.Add(a, uint32(k)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(dm))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(a3)>>4) & 1)
	goto k
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
l:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = -2251799813685248
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b3
	Fn9895(m, b+848, b+552, b+536, b+520, 0, b+680)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	l = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if l < 6 {
		goto b
	}
	if l&2147483519 == 67 {
		goto b
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+848))
	I = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dn) != I) == I {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+848))
	at = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if at != 1 {
		goto B
	}
	if as != 1 {
		goto c
	}
	if base.F64_ne(aO, aN) != 0 {
		goto c
	}
b:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be == 0 {
		goto C
	}
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if cy == 7 {
		goto D
	}
	h = N
E:
	if h == 0 {
		n = N
		goto F
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	n = bf
F:
	if n == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[9])))
	if int32(uint32(y)>>16) != n {
		goto n
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	O = c + bg
	P = y & 65535
	Q = 3
	R = P << (uint(Q) % 32)
	dp = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(O+R+y&65528)+8)) = dp
	*(*uint8)(unsafe.Add(a, uint32(O+P+R&524224))) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < uint32(Q) {
		goto o
	}
	Fn10056(m, h)
	a = m.M
o:
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	S = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l0)))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cF == 7 {
		goto G
	}
	i = S
H:
	if i == 0 {
		o = S
		goto I
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	o = bi
I:
	if o == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(z)>>16) != o {
		goto p
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	T = c + bj
	U = z & 65535
	V = 3
	W = U << (uint(V) % 32)
	dr = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(T+W+z&65528)+8)) = dr
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < uint32(V) {
		goto q
	}
	Fn10056(m, i)
	a = m.M
q:
	cK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cL
	X = 0
	ds = *(*float64)(unsafe.Add(a, uint32(l0)))
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cM == 7 {
		goto J
	}
	p = X
K:
	if p == 0 {
		q = X
		goto L
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bl
L:
	if q == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(A)>>16) != q {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Y = c + bm
	Z = A & 65535
	aa = Z << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cN
	dt = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dt
M:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	Fn10157(m, b+2928, b+216, 482320, 6067392)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	Fn10157(m, b+816, b+200, 663512, 6067464)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(aC+-1) {
		goto N
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aS = float64(0)
	B = base.F64_gt(aR, aS) | base.F64_lt(aR, aS) ^ 1
s:
	ab = 0
	du = *(*float64)(unsafe.Add(a, uint32(l0)))
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cS == 7 {
		goto O
	}
	r = ab
P:
	if r == 0 {
		s = ab
		goto Q
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = br
Q:
	if s == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[12])))
	if int32(uint32(C)>>16) != s {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ac = c + bs
	ad = C & 65535
	ae = ad << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cT
	dv = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dv
R:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn10157(m, b+784, b+152, 482320, 6067608)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	Fn10157(m, b+768, b+136, 663512, 6067680)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	cY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	if 1 < uint64(G+-1) {
		goto S
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto f
	}
u:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = da
	E = 2
	Fn9120(m, b+2928, E)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dc
	dy = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = c + base.I32_trunc_sat_f64_u(dy)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	dd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dd)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(B)
	dz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dz
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if aj != 0 {
		goto T
	}
	bC = Fn10115(m, 889688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = base.F64_convert_i32_u(bC)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	de = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	Fn9394(m, b+2928, b+56, 2603688, b+40)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
U:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bE == 0 {
		goto V
	}
	ak = 0
	dA = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if dh == 7 {
		goto W
	}
	j = ak
X:
	if j == 0 {
		v = ak
		goto Y
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	v = bF
Y:
	if v == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[14])))
	if int32(uint32(F)>>16) != v {
		goto v
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	al = c + bG
	am = F & 65535
	an = 3
	ao = am << (uint(an) % 32)
	dB = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(al+ao+F&65528)+8)) = dB
	*(*uint8)(unsafe.Add(a, uint32(al+am+ao&524224))) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < uint32(an) {
		goto g
	}
	Fn10056(m, j)
	a = m.M
g:
	m.G0 = b + 2944
	return
A:
	if ar == 0 {
		goto m
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	a4 = Fn10003(m, b+568)
	a = m.M
	if a4 == 0 {
		goto m
	}
	goto l
c:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	Fn10157(m, b+832, b+440, 376, 6067104)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	K = l + -6
	if 27 < uint32(K) {
		goto d
	}
	if int32(1)<<(uint(K)%32)&134217731 == 0 {
		goto d
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	Fn8763(m, b+664, b+424)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+664))
	au = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	if av != 1 {
		goto Z
	}
	if au != 1 {
		goto e
	}
	if base.F64_eq(aP, aQ) != 0 {
		goto d
	}
e:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cx
	goto b
B:
	J = base.I32_wrap_i64(as)
	w = base.I32_wrap_i64(at)
	if w&-129 != 67 {
		goto aa
	}
	if J&-129 == 67 {
		goto ab
	}
aa:
	if w != J {
		goto c
	}
	if w != 4 {
		goto ac
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b9
	a6 = Fn10146(m, b+504, b+488)
	a = m.M
	if a6 != 0 {
		goto c
	}
	goto b
ab:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	a7 = Fn10130(m, b+472, b+456)
	a = m.M
	if a7 != 0 {
		goto b
	}
	goto c
ac:
	if base.I32_trunc_sat_f64_u(aO) != base.I32_trunc_sat_f64_u(aN) {
		goto c
	}
	goto b
d:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	Fn8763(m, b+648, b+344)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	Fn9299(m, b+2928, b+328, b+312)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
Z:
	L = base.I32_wrap_i64(au)
	x = base.I32_wrap_i64(av)
	if x&-129 != 67 {
		goto ad
	}
	if L&-129 == 67 {
		goto ae
	}
ad:
	if x != L {
		goto e
	}
	if x != 4 {
		goto af
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	ba = Fn10146(m, b+408, b+392)
	a = m.M
	if ba == 0 {
		goto d
	}
	goto e
ae:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cp
	bb = Fn10130(m, b+376, b+360)
	a = m.M
	if bb == 0 {
		goto e
	}
	goto d
af:
	if base.I32_trunc_sat_f64_u(aP) == base.I32_trunc_sat_f64_u(aQ) {
		goto d
	}
	goto e
V:
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 43, 262008)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	h = base.I32_trunc_sat_f64_u(do)
	goto E
n:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	Fn9166(m, b+2928, b+296, 316048, b+280, 6067176, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto o
G:
	i = base.I32_trunc_sat_f64_u(dq)
	goto H
p:
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	Fn9166(m, b+2928, b+264, 245536, b+248, 6067248, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto q
J:
	p = base.I32_trunc_sat_f64_u(ds)
	goto K
r:
	cO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cP
	Fn9162(m, b+2928, b+232, 316048, 6067320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto M
N:
	if base.B2i32(aC == 0) != 0 {
		B = 1
		goto s
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	bq = Fn10003(m, b+184)
	a = m.M
	B = base.B2i32(bq == 0)
	goto s
O:
	r = base.I32_trunc_sat_f64_u(du)
	goto P
t:
	cU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	Fn9162(m, b+2928, b+168, 316048, 6067536)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto R
f:
	af = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if c1 == 7 {
		goto ag
	}
	t = af
ah:
	if t == 0 {
		u = af
		goto ai
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bx
ai:
	if u == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[15])))
	if int32(uint32(D)>>16) != u {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ag = c + by
	ah = D & 65535
	ai = ah << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c2
	dx = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dx
aj:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn10157(m, b+720, b+88, 482320, 6067824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	Fn10157(m, b+704, b+72, 631424, 6067896)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c8
	goto u
S:
	if G == 0 {
		goto f
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	bw = Fn10003(m, b+120)
	a = m.M
	if bw != 0 {
		goto u
	}
	goto f
ag:
	t = base.I32_trunc_sat_f64_u(dw)
	goto ah
w:
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn9162(m, b+2928, b+104, 316048, 6067752)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aj
T:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aj)
	goto U
W:
	j = base.I32_trunc_sat_f64_u(dA)
	goto X
v:
	di = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	Fn9166(m, b+2928, b+24, 149184, b+8, 6067968, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, b, aY, aZ, J, c, g, a0, h, u, a1, K, L, N, a2, a3 int32
	var a4, O, i, a5, j, v, a6, P, Q, R, a7, a8, S, k, a9, l int32
	var w, ba, T, U, V, bb, bc, bd, W, e, be, n, x, bf, X, Y int32
	var Z, aa, bg, ab, o, bh, p, y, bi, ac, ad, ae, bj, bk, af, q int32
	var bl, r, z, bm, ag, ah, ai, bn, bo, bp, bq, br, aj, f, bs, s int32
	var A, bt, ak, al, am, bu, bv, an, ao, bw, bx, by, bz, bA, ap, bB int32
	var aq, bC, bD, bE, bF, bG, bH, ar, bI, as, bJ, bK, bL, bM int32
	var d, bN, bO, bP, bQ, B, bR, bS, bT, t, bU, bV, at, bW, bX, bY int64
	var bZ, au, av, b0, b1, b2, b3, b4, b5, b6, b7, aw, ax, C, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, D, ch, ci, cj, ck, cl, cm, cn, ay int64
	var co, az, aA, cp, cq, aB, cr, cs, ct, cu, cv, cw, cx, aC, E, cy int64
	var F, aD, aE, aF, cz, G, aG, cA, cB, cC, cD, cE, cF, cG, cH, aH int64
	var aI, aJ, cI, cJ, cK, cL, cM, aK, aL, H, aM, aN, aO, cN, aP, I int64
	var aQ, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5 int64
	var c6, c7, aR, aS, c8, c9, da, db, aT, dc, dd, de, aU, aV, df, dg float64
	var dh, aW, di, dj, dk, dl float64
	aX = m.G0
	b = aX - 2896
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto o
	}
	g = J
p:
	if g == 0 {
		h = J
		goto q
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a0
q:
	if h == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != h {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + a1
	L = u & 65535
	N = L << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bO
	c7 = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = c7
r:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	if 1 < uint64(B+-1) {
		goto s
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto b
	}
t:
	O = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto u
	}
	i = O
v:
	if i == 0 {
		j = O
		goto w
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a5
w:
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(v)>>16) != j {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + a6
	Q = v & 65535
	R = Q << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bX
	c9 = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = c9
x:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	Fn10157(m, b+752, b+528, 3152, 4354728)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	S = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto y
	}
	k = S
z:
	if k == 0 {
		l = S
		goto A
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a9
A:
	if l == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[18])))
	if int32(uint32(w)>>16) != l {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	T = c + ba
	U = w & 65535
	V = U << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b5
	db = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = db
B:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	Fn10157(m, b+2880, b+496, 487968, 4354872)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bd == 0 {
		goto C
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = aT
	W = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto D
	}
	e = W
E:
	if e == 0 {
		n = W
		goto F
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	n = be
F:
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(x)>>16) != n {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + bf
	Y = x & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+x&65528)+8)) = aT
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(Z) {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	ab = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto G
	}
	o = ab
H:
	if o == 0 {
		p = ab
		goto I
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bh
I:
	if p == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[20])))
	if int32(uint32(y)>>16) != p {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + bi
	ad = y & 65535
	ae = ad << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ce
	de = *(*float64)(unsafe.Add(a, uint32(ac+ae+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = de
J:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ch
	if 1 < uint64(D+-1) {
		goto K
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto k
	}
l:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 0
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aB
	aj = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == aB {
		goto M
	}
	f = aj
N:
	if f == 0 {
		s = aj
		goto O
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	s = bs
O:
	if s == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(A)>>16) != s {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ak = c + bt
	al = A & 65535
	am = al << 3
	*(*int64)(unsafe.Add(a, uint32(ak+am+A&65528)+8)) = 0
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))) = uint8(bu)
	Fn10056(m, f)
	a = m.M
P:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
Q:
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = base.I32_wrap_i64(aC)
	if an != 72 {
		goto R
	}
	ao = base.I32_trunc_sat_f64_u(aW)
	bw = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bw)
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cy
	Fn9067(m, b+2880, b+192)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	if base.I32_wrap_i64(F) != 4 {
		goto S
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	aF = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn9085(m, b+720, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	G = cz
T:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if base.I32_wrap_i64(aG) == 4 {
		goto U
	}
	if G&4294967295 != 4 {
		goto V
	}
U:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	Fn9070(m, b+704, 1, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
W:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ao)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	Fn9083(m, b+2880, b+96, b+80, b+64)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
X:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == 0 {
		goto Y
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2896
	return
a:
	return
o:
	g = base.I32_trunc_sat_f64_u(c6)
	goto p
e:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bQ
	Fn9162(m, b+2880, b+576, 151160, 4354584)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto r
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto aa
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
s:
	if B == 0 {
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	a3 = Fn10003(m, b+560)
	a = m.M
	if a3 != 0 {
		goto t
	}
	goto b
aa:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
u:
	i = base.I32_trunc_sat_f64_u(c8)
	goto v
f:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	Fn9162(m, b+2880, b+544, 151160, 4354656)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto x
y:
	k = base.I32_trunc_sat_f64_u(da)
	goto z
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	Fn9162(m, b+2880, b+512, 151160, 4354800)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto B
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	e = base.I32_trunc_sat_f64_u(dc)
	goto E
h:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	Fn9166(m, b+2880, b+480, 151160, b+464, 4354944, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto i
G:
	o = base.I32_trunc_sat_f64_u(dd)
	goto H
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	Fn9162(m, b+2880, b+448, 151160, 4355016)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto J
k:
	af = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto ac
	}
	q = af
ad:
	if q == 0 {
		r = af
		goto ae
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bl
ae:
	if r == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[22])))
	if int32(uint32(z)>>16) != r {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + bm
	ah = z & 65535
	ai = ah << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cl
	dg = *(*float64)(unsafe.Add(a, uint32(ag+ai+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dg
af:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	co = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	if base.I32_wrap_i64(ay) == 0 {
		goto ab
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = az
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	cp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn9166(m, b+2880, b+400, 5336, b+384, 4355160, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Q
K:
	if D == 0 {
		goto l
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cj
	bk = Fn10003(m, b+432)
	a = m.M
	if bk == 0 {
		goto l
	}
	goto k
ac:
	q = base.I32_trunc_sat_f64_u(df)
	goto ad
n:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	Fn9162(m, b+2880, b+416, 151160, 4355088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto af
M:
	f = base.I32_trunc_sat_f64_u(dh)
	goto N
m:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	Fn9166(m, b+2880, b+368, 487888, b+352, 4355232, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto P
R:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cM
	Fn9872(m, b+2880, b+336)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn9067(m, b+2880, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	if base.I32_wrap_i64(H) != 4 {
		goto ag
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn9085(m, b+704, b+304)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	I = cN
ah:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if base.I32_wrap_i64(aQ) == 4 {
		goto ai
	}
	if I&4294967295 != 4 {
		goto aj
	}
ai:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	Fn9070(m, b+688, 1, b+256, b+240)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
ak:
	if an == 0 {
		goto Z
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn9166(m, b+2880, b+224, 352, b+208, 4355304, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto X
S:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4607182418800017408
	G = E
	goto T
V:
	if aG == 1 {
		ap = b + 736
		goto al
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	Fn9067(m, b+2880, b+160)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = b + 2880
al:
	di = *(*float64)(unsafe.Add(a, uint32(ap)))
	if G == 1 {
		aq = b + 720
		goto am
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	Fn9067(m, b+2848, b+144)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aq = b + 2848
am:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	dj = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_sub(di, dj)
	goto W
ag:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4607182418800017408
	I = aP
	goto ah
aj:
	if aQ == 1 {
		ar = b + 720
		goto an
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	Fn9067(m, b+2880, b+288)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ar = b + 2880
an:
	dk = *(*float64)(unsafe.Add(a, uint32(ar)))
	if I == 1 {
		as = b + 704
		goto ao
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	Fn9067(m, b+2848, b+272)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	as = b + 2848
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	dl = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_sub(dk, dl)
	goto ak
Y:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto c
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, c, D, u, e, E, aR, aS, F int32
	var aT, v, aU, aV, aW, G, aX, aY, H, n, aZ, o, w, a0, I, J int32
	var K, a1, a2, a3, a4, p, k, a5, L, x, j, a6, a7, a8, N, O int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, P, bj, Q, bk, bl, bm int32
	var bn, q, R, r, bo, s, y, bp, S, T, U, bq, br, V, l, bs int32
	var W, bt, bu, bv int32
	var d, bw, bx, by, bz, X, Y, bA, bB, bC, bD, f, bE, bF, bG, bH int64
	var g, Z, aa, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, ab, ac, bX, bY, bZ, b0, b1, b2, ad, ae, af, b3, ag, b4 int64
	var b5, z, ah, ai, b6, b7, aj, ak, A, al, t, h, B, am, b8, b9 int64
	var an, ca, cb, cc, cd, ce, cf, ao, ap, cg, ch, ci, cj, aq, ar, ck int64
	var cl, cm, cn, as, at, co, cp, cq, cr, au, av, cs, aw, ct, cu, cv int64
	var i, ax, ay, cw, az, cx, cy, cz, C, cA, cB, aA, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, aB, aC, cK, cL, cM, cN, aD, aE, aF, cO, aG, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, aH, aI, c0, c1, c2, c3, c4, c5, c6, aJ, c7 float64
	aK = m.G0
	b = aK - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+992)) < 131073 {
		goto l
	}
	Fn8678(m, b+992)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	Fn10157(m, b+976, b+624, 268120, 6032256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	Fn10157(m, b+960, b+608, 143416, 6032328)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	cY = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+968)))
	if Y == 72 {
		goto t
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bB
	Fn9115(m, b+944, b+592)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	Fn10116(m, b+576)
	a = m.M
t:
	aQ = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	D = base.I32_trunc_sat_f64_u(cY)
	u = c + D
	e = aQ
u:
	if Y != 72 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E <= e {
		goto b
	}
	if uint32(E) <= uint32(e) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aR) <= uint32(e) {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aS+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
d:
	af = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = af
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b3
	if base.I32_wrap_i64(af) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(D)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	Fn9424(m, b+912, b+416, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
x:
	p = e + 1
e:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b5
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ah
	k = base.I32_wrap_i64(ah)
	if uint32(k+-80) < 12 {
		B = z
		goto m
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ai = 0
	if k == 72 {
		t = ai
		goto n
	}
	if k == 195 {
		t = ai
		goto n
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	Fn9115(m, b+800, b+400)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	Fn10116(m, b+384)
	a = m.M
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	L = base.I32_trunc_sat_f64_u(c4)
	A = *(*int64)(unsafe.Add(a, uint32(b)+920))
	al = A & 4294967295
	if al != 0 {
		goto o
	}
	if L != 0 {
		goto o
	}
	t = A
n:
	if k != 72 {
		B = t
		goto m
	}
	x = base.I32_trunc_sat_f64_u(c3)
	j = c + x
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a7 == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+a8)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
g:
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cs
	if base.I32_wrap_i64(av) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(x)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	Fn9424(m, b+880, b+368, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
z:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cv
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bg) < 2 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bh) <= 1 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bi)+8))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
i:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cw
	if base.I32_wrap_i64(ay) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(x)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	Fn9424(m, b+864, b+352, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
B:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	C = t
p:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cB
	Q = 0
	aA = C
C:
	if aA != 0 {
		goto D
	}
	if Q == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	Fn9116(m, b+800, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
E:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cF
	Fn10157(m, b+800, b+160, 626656, 6032400)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	Fn10157(m, b+800, b+144, 183536, 6032472)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn10157(m, b+848, b+128, 593888, 6032544)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	q = 0
	R = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+R))) = q
	c5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto F
	}
	r = q
G:
	if r == 0 {
		s = q
		goto H
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bo
H:
	if s == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+6032616+s<<2&28)))
	if int32(uint32(y)>>16) != s {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	S = c + bp
	T = y & 65535
	U = T << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cL
	c6 = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c6
I:
	aJ = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aJ
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aE
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	cO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	Fn9212(m, b+800, b+96, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	V = 2
	Fn9120(m, b+816, V)
	a = m.M
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	l = c + base.I32_trunc_sat_f64_u(c7)
	bs = 584
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if W != 0 {
		goto J
	}
	bt = Fn10115(m, 885208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bt)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	cP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn9394(m, b+800, b+64, 2598504, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
K:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	Fn9901(m, b+800, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		e = p
		goto u
	}
a:
	return
c:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	goto d
b:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bK != 0 {
		goto L
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(c0) == 0 {
		goto M
	}
L:
	Fn10117(m)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	Fn9116(m, b+800, b+528)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
M:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	H = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto N
	}
	n = H
O:
	if n == 0 {
		o = H
		goto P
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aZ
P:
	if o == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(w)>>16) != o {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	I = c + a0
	J = w & 65535
	K = J << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	c2 = *(*float64)(unsafe.Add(a, uint32(I+K+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c2
Q:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	Fn10157(m, b+800, b+496, 622176, 6032760)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	Fn9876(m, b+800, b+480, b+464, b+448, b+432)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 3040
	return
v:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bF
	Fn9207(m, b+800, b+560)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bH
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	v = c + base.I32_trunc_sat_f64_u(cZ)
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aU) < 3 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aV) <= 2 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aW)+16))
	if g == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(g) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
k:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aa+-1) {
		goto S
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		p = e
		goto e
	}
	goto b
w:
	if f&4398046511104 != 0 {
		F = b + 800
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	goto k
R:
	if g&4398046511104 != 0 {
		G = b + 768
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto k
S:
	if aa == 0 {
		p = e
		goto e
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	aX = Fn10003(m, b+544)
	a = m.M
	if aX == 0 {
		p = e
		goto e
	}
	goto b
N:
	n = base.I32_trunc_sat_f64_u(c1)
	goto O
r:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	Fn9162(m, b+800, b+512, 692704, 6032688)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto Q
f:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = au
	goto g
s:
	if O != 67 {
		goto T
	}
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	ck = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9060(m, b+800, b+208, b+192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
	C = B
	goto p
U:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	cg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn9060(m, b+800, b+272, b+256)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cj
	goto s
o:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	Fn9207(m, b+800, b+336)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	Fn9207(m, b+800, b+320)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cf
	Q = base.B2i32(al == 0) | base.B2i32(L != 0)
	aA = A
	goto C
m:
	O = k & -129
	if O == 67 {
		goto U
	}
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn9878(m, b+896, b+304, b+288)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto s
y:
	if h&4398046511104 != 0 {
		N = b + 800
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	Fn9878(m, b+800, b+240, b+224)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	C = B
	goto p
h:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	goto i
A:
	if i&4398046511104 != 0 {
		P = b + 800
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
F:
	r = base.I32_trunc_sat_f64_u(c5)
	goto G
q:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	Fn9162(m, b+800, b+112, 677776, 6032616)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(W)
	goto K
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, aN, L, c, e, aO, f, v, aP, N, O, P, aQ, aR int32
	var Q, g, aS, h, w, aT, R, S, T, aU, aV, aW, aX, U, i, aY int32
	var j, x, aZ, V, W, X, a0, a1, y, z, a2, a3, k, l, a4, a5 int32
	var n, A, a6, Y, Z, aa, a7, a8, a9, ba, ab, bb, o, B, bc, ac int32
	var ad, ae, bd, be, bf, bg, bh, p, q, af, bi, bj, bk, bl, bm, ag int32
	var r, bn, s, C, bo, ah, ai, aj, bp, bq, br, ak, t, bs, u, D int32
	var bt, al, am, an, bu, bv int32
	var d, bw, bx, by, bz, ao, ap, bA, bB, bC, bD, bE, bF, bG, bH, aq int64
	var ar, bI, bJ, bK, bL, as, at, bM, bN, au, bO, bP, bQ, bR, bS, bT int64
	var E, F, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, G, H, av, aw, cc, cd, ax, ce, cf, cg, ch, I int64
	var ci, cj, ck, ay, az, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, aA, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, aB, aC, cO, cP, aD, aE, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, J, K, aF, aG, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, aH, aI, c8, c9, da, db, aJ, aK, dc, dd, de, df float64
	var dg, dh float64
	aL = m.G0
	b = aL - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aM-(b+1040)) < 131073 {
		goto c
	}
	Fn8678(m, b+1040)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	d = 0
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
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto q
	}
	e = L
r:
	if e == 0 {
		f = L
		goto s
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aO
s:
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(v)>>16) != f {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + aP
	O = v & 65535
	P = O << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	c5 = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c5
t:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	Fn10157(m, b+992, b+720, 262944, 3279624)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	Q = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE == 7 {
		goto u
	}
	g = Q
v:
	if g == 0 {
		h = Q
		goto w
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aS
w:
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(w)>>16) != h {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + aT
	S = w & 65535
	T = S << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bF
	c7 = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c7
x:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	Fn9870(m, b+976, b+688, b+672, b+656)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	at = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = as
	Fn9906(m, b+832, b+640, b+624)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(au+-1) {
		goto y
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto f
	}
g:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
z:
	m.G0 = b + 3088
	return
a:
	return
q:
	e = base.I32_trunc_sat_f64_u(c4)
	goto r
d:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bz
	Fn9162(m, b+848, b+736, 245536, 3279552)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
u:
	g = base.I32_trunc_sat_f64_u(c6)
	goto v
e:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	Fn9162(m, b+848, b+704, 279880, 3279696)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto x
f:
	U = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bQ == 7 {
		goto A
	}
	i = U
B:
	if i == 0 {
		j = U
		goto C
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aY
C:
	if j == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(x)>>16) != j {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + aZ
	W = x & 65535
	X = W << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bR
	c9 = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c9
D:
	E = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	Fn9870(m, b+944, b+576, b+560, b+544)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bZ
	y = 0
	z = Fn10106(m, y, 2)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	Fn10109(m, z, y, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+z))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(z)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if a2 == y {
		goto E
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	Fn9166(m, b+960, b+512, 127112, b+496, 3279840, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 7 {
		goto F
	}
	k = 0
G:
	l = c + k
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
b:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	if k != 0 {
		goto H
	}
	n = 0
I:
	if n == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3279912+n<<2&28)))
	if int32(uint32(A)>>16) != n {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = c + a6
	Z = A & 65535
	aa = Z << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b9
	db = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = db
J:
	G = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	av = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	Fn9870(m, b+800, b+464, b+448, b+432)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ax+-1) {
		goto K
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto j
	}
k:
	ag = 0
	de = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto L
	}
	r = ag
M:
	if r == 0 {
		s = ag
		goto N
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bn
N:
	if s == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[29])))
	if int32(uint32(C)>>16) != s {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ah = c + bo
	ai = C & 65535
	aj = ai << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	df = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = df
O:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	cO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	Fn10157(m, b+848, b+128, 127112, 3280272)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aE
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	Fn9870(m, b+848, b+112, b+96, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU == 7 {
		goto P
	}
	t = ak
Q:
	if t == 0 {
		u = ak
		goto R
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bs
R:
	if u == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
	if int32(uint32(D)>>16) != u {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	al = c + bt
	am = D & 65535
	an = am << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cV
	dh = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dh
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = K
	aF = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto z
y:
	if au == 0 {
		goto g
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	aX = Fn10003(m, b+608)
	a = m.M
	if aX == 0 {
		goto g
	}
	goto f
A:
	i = base.I32_trunc_sat_f64_u(c8)
	goto B
h:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bT
	Fn9162(m, b+848, b+592, 269176, 3279768)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto D
o:
	Fn10017(m, 42, 97192)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = base.I32_trunc_sat_f64_u(da)
	goto G
H:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	n = a5
	goto I
i:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	Fn9162(m, b+848, b+480, 264544, 3279912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto J
j:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ch
	Fn10157(m, b+928, b+400, 127112, 3279984)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if I == 0 {
		goto o
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ab = base.I32_trunc_sat_f64_u(dc)
	if I != 7 {
		goto S
	}
	if ab == 0 {
		goto o
	}
S:
	if k != 0 {
		goto T
	}
	o = 0
U:
	if o == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+3280056+o<<2&28)))
	if int32(uint32(B)>>16) != o {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ac = c + bc
	ad = B & 65535
	ae = ad << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ci
	dd = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dd
V:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	Fn9870(m, b+896, b+368, b+352, b+336)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if base.I32_wrap_i64(I) != 72 {
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	if bf == 0 {
		goto X
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	Fn10157(m, b+880, b+256, 111680, 3280128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cw
	Fn9870(m, b+848, b+240, b+224, b+208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
K:
	if ax == 0 {
		goto k
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	a9 = Fn10003(m, b+416)
	a = m.M
	if a9 == 0 {
		goto k
	}
	goto j
T:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	o = bb
	goto U
p:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	Fn9162(m, b+848, b+384, 279880, 3280056)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto V
W:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	Fn10157(m, b+864, b+320, 111680, 6203544)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	Fn9870(m, b+848, b+304, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
X:
	p = Fn10049(m, a4, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	cx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cy
	Fn10109(m, p, af, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(p)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	cz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn9301(m, b+848, b+176, b+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
L:
	r = base.I32_trunc_sat_f64_u(de)
	goto M
l:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	Fn9162(m, b+848, b+144, 269504, 3280200)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto O
P:
	t = base.I32_trunc_sat_f64_u(dg)
	goto Q
m:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	Fn9162(m, b+848, b+64, 245008, 3280344)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a5, b, a6, a7, G, c, e, a8, f, x, a9, H, I, J, ba, bb int32
	var bc, K, g, bd, h, y, be, L, N, O, bf, bg, bh, bi, bj, P int32
	var i, bk, j, z, bl, Q, R, S, bm, T, k, bn, l, A, bo, U int32
	var V, W, bp, bq, br, bs, bt, bu, X, n, bv, o, B, bw, Y, Z int32
	var aa, bx, by, ab, p, bz, q, C, bA, ac, ad, ae, bB, bC, bD, af int32
	var r, bE, s, D, bF, ag, ah, ai, bG, bH, aj, t, bI, u, E, bJ int32
	var ak, al, am, bK, bL, an, v, bM, w, F, bN, ao, ap, aq, bO, bP int32
	var d, bQ, bR, bS, bT, ar, as, bU, bV, bW, bX, bY, bZ, b0, b1, at int64
	var au, av, b2, b3, aw, ax, b4, b5, ay, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, az, aA, ck, cl, cm, cn, aB, aC, co int64
	var cp, cq, cr, cs, ct, cu, cv, aD, aE, cw, cx, aF, cy, cz, cA, cB int64
	var cC, cD, aG, aH, aI, aJ, cE, cF, cG, cH, cI, cJ, aK, aL, aM, aN int64
	var cK, cL, aO, cM, cN, cO, cP, cQ, cR, aP, aQ, cS, cT, cU, cV, cW int64
	var cX, aR, aS, aT, aU, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aV int64
	var aW, c8, c9, da, db int64
	var dc, dd, de, df, aX, aY, aZ, a0, dg, dh, di, dj, a1, a2, dk, dl float64
	var dm, dn, a3, a4, do, dp, dq, dr, ds, dt float64
	a5 = m.G0
	b = a5 - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a6-(b+1008)) < 131073 {
		goto e
	}
	Fn8678(m, b+1008)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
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
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bQ == 7 {
		goto s
	}
	e = G
t:
	if e == 0 {
		f = G
		goto u
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a8
u:
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(x)>>16) != f {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + a9
	I = x & 65535
	J = I << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bR
	dd = *(*float64)(unsafe.Add(a, uint32(H+J+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dd
v:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	Fn9881(m, b+992, b+688, b+672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	Fn9907(m, b+864, b+656)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	K = 0
	de = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto w
	}
	g = K
x:
	if g == 0 {
		h = K
		goto y
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bd
y:
	if h == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(y)>>16) != h {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + be
	N = y & 65535
	O = N << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bZ
	df = *(*float64)(unsafe.Add(a, uint32(L+O+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = df
z:
	at = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	Fn10157(m, b+960, b+624, 267640, 3324768)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(av+-1) {
		goto A
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto h
	}
b:
	an = 0
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto B
	}
	v = an
C:
	if v == 0 {
		w = an
		goto D
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bM
D:
	if w == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[33])))
	if int32(uint32(F)>>16) != w {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ao = c + bN
	ap = F & 65535
	aq = ap << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c5
	dt = *(*float64)(unsafe.Add(a, uint32(ao+aq+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dt
j:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
E:
	m.G0 = b + 3056
	return
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(dc)
	goto t
f:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	Fn9162(m, b+864, b+704, 244960, 3324624)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto v
w:
	g = base.I32_trunc_sat_f64_u(de)
	goto x
g:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b1
	Fn9162(m, b+864, b+640, 268136, 3324696)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto z
h:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	ax = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	Fn9906(m, b+848, b+592, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(ay+-1) {
		goto F
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto b
	}
G:
	P = 0
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b8 == 7 {
		goto H
	}
	i = P
I:
	if i == 0 {
		j = P
		goto J
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bk
J:
	if j == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(z)>>16) != j {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + bl
	R = z & 65535
	S = R << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b9
	dh = *(*float64)(unsafe.Add(a, uint32(Q+S+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dh
K:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	T = 0
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cg == 7 {
		goto L
	}
	k = T
M:
	if k == 0 {
		l = T
		goto N
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bn
N:
	if l == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(A)>>16) != l {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + bo
	V = A & 65535
	W = V << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	dj = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dj
O:
	az = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ck
	Fn9870(m, b+880, b+512, b+496, b+480)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	aC = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aC
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	cs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	Fn9876(m, b+944, b+464, b+448, b+432, b+416)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn9907(m, b+864, b+400)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	aE = 4637018766331346944
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	Fn9906(m, b+800, b+384, b+368)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aF+-1) {
		goto P
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto m
	}
n:
	ab = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG == 7 {
		goto Q
	}
	p = ab
R:
	if p == 0 {
		q = ab
		goto S
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bz
S:
	if q == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[36])))
	if int32(uint32(C)>>16) != q {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + bA
	ad = C & 65535
	ae = ad << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cH
	dn = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dn
T:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aM
	aN = 4688754636708904960
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	Fn9870(m, b+752, b+256, b+240, b+224)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(aO+-1) {
		goto U
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto c
	}
d:
	aj = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU == 7 {
		goto V
	}
	t = aj
W:
	if t == 0 {
		u = aj
		goto X
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bI
X:
	if u == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[37])))
	if int32(uint32(E)>>16) != u {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ak = c + bJ
	al = E & 65535
	am = al << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	dr = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dr
Y:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	aU = 4684376106529193984
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn9933(m, l0, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto E
A:
	if av == 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	bh = Fn10003(m, b+608)
	a = m.M
	if bh == 0 {
		goto b
	}
	goto h
F:
	if ay == 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b7
	bj = Fn10003(m, b+560)
	a = m.M
	if bj == 0 {
		goto b
	}
	goto G
H:
	i = base.I32_trunc_sat_f64_u(dg)
	goto I
k:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	Fn9162(m, b+864, b+544, 278256, 3324840)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto K
L:
	k = base.I32_trunc_sat_f64_u(di)
	goto M
l:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cj
	Fn9162(m, b+864, b+528, 244376, 3324912)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto O
m:
	X = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cA == 7 {
		goto Z
	}
	n = X
aa:
	if n == 0 {
		o = X
		goto ab
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bv
ab:
	if o == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[38])))
	if int32(uint32(B)>>16) != o {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + bw
	Z = B & 65535
	aa = Z << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	dl = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dl
ac:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aH
	aI = 4688754636708904960
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	Fn9870(m, b+864, b+320, b+304, b+288)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
P:
	if aF == 0 {
		goto n
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	bu = Fn10003(m, b+352)
	a = m.M
	if bu == 0 {
		goto n
	}
	goto m
Z:
	n = base.I32_trunc_sat_f64_u(dk)
	goto aa
q:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	Fn9162(m, b+864, b+336, 265360, 3324984)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto ac
Q:
	p = base.I32_trunc_sat_f64_u(dm)
	goto R
o:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	Fn9162(m, b+864, b+272, 245184, 3325056)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto T
c:
	af = 0
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cO == 7 {
		goto ad
	}
	r = af
ae:
	if r == 0 {
		s = af
		goto af
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bE
af:
	if s == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[39])))
	if int32(uint32(D)>>16) != s {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + bF
	ah = D & 65535
	ai = ah << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cP
	dp = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dp
ag:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	Fn9881(m, b+864, b+176, b+160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto d
U:
	if aO == 0 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	bD = Fn10003(m, b+208)
	a = m.M
	if bD != 0 {
		goto d
	}
	goto c
ad:
	r = base.I32_trunc_sat_f64_u(do)
	goto ae
r:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	Fn9162(m, b+864, b+192, 227976, 3325128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ag
V:
	t = base.I32_trunc_sat_f64_u(dq)
	goto W
p:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cX
	Fn9162(m, b+864, b+144, 291696, 3325200)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto Y
B:
	v = base.I32_trunc_sat_f64_u(ds)
	goto C
i:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	Fn9162(m, b+864, b+48, 291720, 3325272)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, c, w, e, f, a1, g, x, a2, G, H, I int32
	var a3, a4, J, h, a5, i, y, a6, K, L, N, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, O, j, bh, k, z, bi, P, Q, R, bj, S int32
	var bk, T, bl, bm, bn, U, l, bo, n, A, bp, V, W, X, bq, br int32
	var bs, Y, o, bt, p, B, bu, Z, aa, ab, bv, bw, bx, by, ac, bz int32
	var ad, C, bA, bB, ae, q, bC, r, D, bD, af, ag, ah, bE, bF, ai int32
	var s, bG, t, E, bH, aj, ak, al, bI, bJ, am, u, bK, v, F, bL int32
	var an, ao, ap, bM, bN int32
	var d, aq, bO, bP, bQ, bR, ar, as, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, at, au, av, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, aw, cf, cg, ch, ci, cj, ck, ax, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, ay, az, aA, cy, cz, cA, cB, cC, cD int64
	var aB, aC, cE, cF, cG, cH, aD, cI, aE, aF, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, aG, aH, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var aI, aJ, aK, aL, c3, c4, c5, c6, c7, c8, c9, da, aM, aN, aO, aP int64
	var db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, aQ, aR, aS, dl, dm, dn, do, dp, aT, aU float64
	var dq, dr, ds, aV, aW, dt, du, dv, dw, dx, dy float64
	aX = m.G0
	b = aX - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+848)) < 131073 {
		goto e
	}
	Fn8678(m, b+848)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	a0 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn10114(m, l1, 1)
	a = m.M
	e = c + w
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = df
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto q
	}
	Fn10056(m, w)
	a = m.M
q:
	dg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto r
	}
	f = 0
s:
	if f == 0 {
		g = a0
		goto t
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a1
t:
	if g == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(x)>>16) != g {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	G = c + a2
	H = x & 65535
	I = H << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	dh = *(*float64)(unsafe.Add(a, uint32(G+I+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dh
u:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	Fn9881(m, b+832, b+608, b+592)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	J = 0
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto v
	}
	h = J
w:
	if h == 0 {
		i = J
		goto x
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a5
x:
	if i == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(y)>>16) != i {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	K = c + a6
	L = y & 65535
	N = L << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	dj = *(*float64)(unsafe.Add(a, uint32(K+N+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dj
y:
	at = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	a9 = Fn10113(m, a8+2336, w)
	a = m.M
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = av
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(a9)
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	Fn9870(m, b+736, b+560, b+544, b+528)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bb == 0 {
		goto z
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ca
	Fn9166(m, b+672, b+512, 135176, b+496, 3555240, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cc
	Fn10157(m, b+816, b+480, 135176, 3555312)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if be != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bf = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dk))))
	aQ = base.F64_convert_i32_u(bf)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aQ
	aS = aQ
B:
	if base.F64_eq(aS, float64(0)) != 0 {
		goto h
	}
i:
	U = 0
	do = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto C
	}
	l = U
D:
	if l == 0 {
		n = U
		goto E
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bo
E:
	if n == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[43])))
	if int32(uint32(A)>>16) != n {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + bp
	W = A & 65535
	X = W << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cv
	dp = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dp
F:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	Fn10157(m, b+768, b+432, 263400, 3555600)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aA+-1) {
		goto G
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto d
	}
b:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cY
	ai = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto H
	}
	s = ai
I:
	if s == 0 {
		t = ai
		goto J
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bG
J:
	if t == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[44])))
	if int32(uint32(E)>>16) != t {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + bH
	ak = E & 65535
	al = ak << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c0
	dw = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dw
K:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	aK = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c3
	Fn9870(m, b+672, b+112, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c6
	am = 0
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto L
	}
	u = am
M:
	if u == 0 {
		v = am
		goto N
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bK
N:
	if v == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[45])))
	if int32(uint32(F)>>16) != v {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	an = c + bL
	ao = F & 65535
	ap = ao << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c8
	dy = *(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dy
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	aP = 4682329640511995904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		m.G0 = b + 2896
		return
	}
a:
	return
r:
	f = base.I32_trunc_sat_f64_u(dg)
	goto s
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	Fn9162(m, b+672, b+624, 244960, 3554736)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto u
v:
	h = base.I32_trunc_sat_f64_u(di)
	goto w
g:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b1
	Fn9162(m, b+672, b+576, 307448, 3554808)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto y
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = 0
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto O
	}
	j = O
P:
	if j == 0 {
		k = O
		goto Q
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bh
Q:
	if k == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[46])))
	if int32(uint32(z)>>16) != k {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	P = c + bi
	Q = z & 65535
	R = Q << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	dm = *(*float64)(unsafe.Add(a, uint32(P+R+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dm
R:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	bk = *(*int32)(unsafe.Add(a, uint32(c+S)))
	T = c + bk
	dn = *(*float64)(unsafe.Add(a, uint32(T)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dn
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(T)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	cl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	Fn10157(m, b+704, b+208, 301672, 3555456)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	Fn9876(m, b+672, b+192, b+176, b+160, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
S:
	if base.I32_wrap_i64(aw) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		goto i
	}
	goto h
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	Fn9872(m, b+800, b+464)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if aw != 1 {
		goto S
	}
	aS = aR
	goto B
O:
	j = base.I32_trunc_sat_f64_u(dl)
	goto P
n:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	Fn9162(m, b+672, b+224, 245448, 3555384)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto R
C:
	l = base.I32_trunc_sat_f64_u(do)
	goto D
j:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	Fn9162(m, b+672, b+448, 245536, 3555528)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto F
d:
	Y = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto T
	}
	o = Y
U:
	if o == 0 {
		p = Y
		goto V
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bt
V:
	if p == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[47])))
	if int32(uint32(B)>>16) != p {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bu
	aa = B & 65535
	ab = aa << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cB
	dr = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = dr
W:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	Fn9881(m, b+672, b+384, b+368)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	ac = c + by
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+320)))
	ds = *(*float64)(unsafe.Add(a, uint32(ac)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	Fn10157(m, b+688, b+352, 245976, 3555744)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aF != 1 {
		goto X
	}
	if aE != 1 {
		goto b
	}
	if base.F64_eq(aV, aW) != 0 {
		goto c
	}
	goto b
G:
	if aA == 0 {
		goto d
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	bs = Fn10003(m, b+416)
	a = m.M
	if bs != 0 {
		goto b
	}
	goto d
T:
	o = base.I32_trunc_sat_f64_u(dq)
	goto U
o:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cD
	Fn9162(m, b+672, b+400, 264592, 3555672)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto W
c:
	ae = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto Y
	}
	q = ae
Z:
	if q == 0 {
		r = ae
		goto aa
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bC
aa:
	if r == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[48])))
	if int32(uint32(D)>>16) != r {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bD
	ag = D & 65535
	ah = ag << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	du = *(*float64)(unsafe.Add(a, uint32(af+ah+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = du
ab:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	Fn9881(m, b+672, b+256, b+240)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
X:
	ad = base.I32_wrap_i64(aE)
	C = base.I32_wrap_i64(aF)
	if C&-129 != 67 {
		goto ac
	}
	if ad&-129 == 67 {
		goto ad
	}
ac:
	if C != ad {
		goto b
	}
	if C != 4 {
		goto ae
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	bA = Fn10146(m, b+336, b+320)
	a = m.M
	if bA == 0 {
		goto c
	}
	goto b
ad:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	bB = Fn10130(m, b+304, b+288)
	a = m.M
	if bB == 0 {
		goto b
	}
	goto c
ae:
	if base.I32_trunc_sat_f64_u(aV) == base.I32_trunc_sat_f64_u(aW) {
		goto c
	}
	goto b
Y:
	q = base.I32_trunc_sat_f64_u(dt)
	goto Z
p:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	Fn9162(m, b+672, b+272, 278472, 3555816)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto ab
H:
	s = base.I32_trunc_sat_f64_u(dv)
	goto I
k:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	Fn9162(m, b+672, b+128, 268080, 3555888)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto K
L:
	u = base.I32_trunc_sat_f64_u(dx)
	goto M
l:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	Fn9162(m, b+672, b+64, 245008, 3555960)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn6958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, ar, b, t, I, A, B, C, J, as, at, r, q, au, av, aw int32
	var K, L, ax, ay, N, D, E, u, O, az, aA, P, aB, Q, aC, R int32
	var S, h, i, j, T, aD, aE, w, x, U, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, c, d, e, aN, aO, aP, aQ, aR, aS, aT, V, k, aU, W int32
	var aV, aW, aX, aY, aZ, X, l, a0, Y, a1, a2, a3, y, z, Z, a4 int32
	var a5, a6, a7, aa, n, a8, ab, a9, ba, bb, bc, ac, ad, F, ae, af int32
	var bd, G, be, bf, bg, bh int32
	var H, s, bi, ag, ah, o, f, bj, bk, bl, bm, bn, bo, bp, bq, br float64
	var bs, bt, bu float64
	var g, ai, bv, aj, bw, bx, by, bz, bA, bB, bC, bD, ak, p, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, al, am int64
	var bU, bV, bW, an, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, ao, cd, ce, cf, cg, ch, ap, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, aq, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE int64
	_, _, _, _, _ = aw, ay, az, aJ, aL
	v = 0
	ar = m.G0
	b = ar - 3040
	m.G0 = b
	t = b + 952
	I = -1
	A = v
	B = v
	C = v
	H = float64(0)
	J = v
i:
	if I == 1 {
		h = A
		i = B
		j = C
		o = H
		T = J
		goto e
	}
	if 33030144 <= uint32(b+960) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+960)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = H
	Fn8678(m, b+960)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	q = r + l1
	bi = *(*float64)(unsafe.Add(a, uint32(q)+8))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	Fn10157(m, b+912, b+504, 469552, 5565336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aj+-1) {
		goto j
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
k:
	aw = 0
	K = *(*int32)(unsafe.Add(a, _consts[49]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = L
	ax = *(*int32)(unsafe.Add(a, _consts[50]))
	if K < ax {
		Q = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = s
	ay = 0
	N = *(*int32)(unsafe.Add(a, _consts[49]))
	D = *(*int32)(unsafe.Add(a, _consts[50]))
	if N <= D {
		O = D
		goto l
	}
	E = D
m:
	if E != 0 {
		goto n
	}
	u = 8
o:
	if u < N {
		E = u
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = u
	O = u
l:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[51]))
	P = Fn8674(m, aA, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[51])) = P
	if P != 0 {
		goto p
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	m.G0 = b + 3040
	return
b:
	goto q
a:
	bc = int32(m.ExcTag)
	cC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bc == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	Fn10157(m, b+944, b+344, 3152, 5565552)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	if bN&4294967167 == 67 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	Fn10157(m, b+720, b+328, 710344, 5565624)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bR
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP != 72 {
		goto t
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bj))+12))
	if aQ == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	bS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	Fn10157(m, b+704, b+200, 111680, 5565696)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	Fn10157(m, b+688, b+184, 3152, 5565768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+24))
	V = 4
	Fn9120(m, b+816, V)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+816))
	k = c + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(bW)
	aU = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4658498825491578880
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = bk
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = bl
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if W != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	aV = Fn10115(m, 751368)
	a = m.M
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn9394(m, b+656, b+168, 2496120, b+152)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	Fn9870(m, b+640, b+136, b+120, b+104)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b7
	goto b
c:
	c = r
	d = q
	e = t
	f = s
	goto d
e:
	if T != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = o
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	Fn10157(m, b+880, b+472, 3152, 5565408)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = o
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	w = Fn10049(m, aE, 72)
	a = m.M
	x = h + w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	U = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = o
	bC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	Fn10109(m, w, U, b+456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(w)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	Fn9185(m, b+864, b+440, b+424, b+408, b+392)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if aG != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = o
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if aj == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = s
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	av = Fn10003(m, b+488)
	a = m.M
	if av == 0 {
		goto c
	}
	goto k
g:
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	R = aC + Q*164 + -164
	S = b + 524
	if S == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	h = r
	i = q
	j = t
	o = s
	T = 0
	goto e
p:
	aB = *(*int32)(unsafe.Add(a, _consts[49]))
	Q = aB
	goto g
n:
	u = E << 1
	goto o
z:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = aM + -1
	c = h
	d = i
	e = j
	f = o
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = o
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	Fn9166(m, b+736, b+376, 3152, b+360, 5565480, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = aK + -1
	c = h
	d = i
	e = j
	f = o
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	cn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	Fn10157(m, b+560, b+312, 111680, 6300528)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cp
	bq = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	Fn10157(m, b+816, b+296, 3152, 6300600)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	br = *(*float64)(unsafe.Add(a, uint32(d)+24))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aa = 4
	Fn9120(m, b+800, aa)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(b)+800))
	n = c + base.I32_trunc_sat_f64_u(bt)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(cs)
	a8 = 50115
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(a8)
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4658498825491578880
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = bs
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = br
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if ab != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	a9 = Fn10115(m, 907360)
	a = m.M
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	Fn9394(m, b+528, b+280, 5565912, b+264)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	cw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cB
	Fn9870(m, b+928, b+248, b+232, b+216)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn10157(m, b+896, b+88, 3152, 5565840)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bn = *(*float64)(unsafe.Add(a, uint32(d)+24))
	X = 4
	Fn9120(m, b+848, X)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+848))
	l = c + base.I32_trunc_sat_f64_u(bo)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4658498825491578880
	a0 = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(a0)
	bp = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = bp
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = bn
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if Y != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	a1 = Fn10115(m, 751416)
	a = m.M
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	Fn9394(m, b+608, b+72, 2496192, b+56)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	y = Fn10049(m, a3, 72)
	a = m.M
	z = c + y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn10109(m, y, Z, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3028)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = f
	ci = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn9301(m, b+592, b+24, b+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cm
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(W)
	goto w
C:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(Y)
	goto D
A:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ab)
	goto B
r:
	ac = int32(cC)
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = b + 524
	af = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if af == 0 {
		goto h
	}
	if ae == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if bd == ae {
		goto E
	}
	G = 0
F:
	if G != 0 {
		bu = *(*float64)(unsafe.Add(a, uint32(b)+3032))
		be = *(*int32)(unsafe.Add(a, uint32(b)+3028))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+3024))
		bg = *(*int32)(unsafe.Add(a, uint32(b)+3020))
		I = G
		A = bf
		B = bg
		C = be
		H = bu
		J = ad
		goto i
	}
	Fn66(m, F, ad)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	G = af
	goto F
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, p, k, af, h, l, ag, e, s, ah, ai, aj, ak int32
	var al, am, an, i, n, ao, f, t, ap, aq, ar, as, u, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, v, c int32
	var w, aK, aL, aM, aN int32
	var d, aO, aP, aQ, aR, aS, aT, aU, aV, aW, x, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, y, z, A, B, a5, q, C, D, a6, a7, o, E, a8 int64
	var a9, ba, bb, bc, F, bd, be, bf, bg, bh, bi, G, H, bj, bk, I int64
	var J, K, bl, r, L, N, bm, bn, O, P, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, Q, R, bQ, bR, S, bS, bT, bU, T, U int64
	var bV, bW, V, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var W, ca, cb, cc int64
	var X, cd, ce, Y, Z, j, g, cf, cg, aa, ab, ch, ci, cj, ck, cl float64
	var cm, cn, co, cp, cq float64
	ac = m.G0
	b = ac - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+816)) < 131073 {
		goto d
	}
	Fn8678(m, b+816)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	X = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	k = p + l1
	cd = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cd
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	Fn10157(m, b+768, b+576, 127048, 5265528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	h = b + 656
	l = b + 560
	ag = m.G0
	e = ag - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if s == 6 {
		goto m
	}
	if s != 33 {
		goto n
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU
	Fn8721(m, e+32, e+16)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aW
	Fn8779(m, h, e)
	a = m.M
e:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(x+-1) {
		goto o
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*float64)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(ce))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto e
f:
	Fn9120(m, b+752, 4)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	Fn10157(m, b+736, b+528, 376, 5265600)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	Fn9306(m, b+640, b+512, b+496)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+768))
	y = *(*int64)(unsafe.Add(a, uint32(b)+776))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	A = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(A) {
		goto q
	}
	B = A
r:
	q = B
h:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	Fn9895(m, b+640, b+480, b+464, b+448, 1, b+632)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = X
	o = *(*int64)(unsafe.Add(a, uint32(b)+648))
	g = *(*float64)(unsafe.Add(a, uint32(b)+640))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[57]))))
	cf = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	i = b + 616
	n = b + 432
	ao = m.G0
	f = ao - 48
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if t == 6 {
		goto s
	}
	if t != 33 {
		goto t
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ba
	Fn8721(m, f+32, f+16)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bc
	Fn8779(m, i, f)
	a = m.M
i:
	m.G0 = f + 48
	F = *(*int64)(unsafe.Add(a, uint32(b)+624))
	if 1 < uint64(F+-1) {
		goto u
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+616))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if x == 0 {
		goto g
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	ak = Fn10003(m, b+544)
	a = m.M
	if ak == 0 {
		goto g
	}
	goto f
b:
	q = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto h
p:
	if base.F64_ge(j, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	a5 = Fn9997(m, j)
	a = m.M
	q = a5
	goto h
q:
	B = 9221120237041090560
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*float64)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+base.I32_trunc_sat_f64_u(cg))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(ar)>>4) & 1)
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto i
j:
	u = b + 640
	Fn9120(m, u, 4)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	Fn10157(m, u, b+400, 376, 5265672)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	Fn9306(m, b+640, b+384, b+368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = o + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto x
	}
	K = J
y:
	r = K
l:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	Fn9895(m, b+720, b+352, b+336, b+320, 1, b+608)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	Fn10157(m, b+784, b+304, 692520, 5265744)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	Fn10157(m, b+640, b+288, 142488, 5265816)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	Fn10157(m, b+704, b+272, 127048, 5265888)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	Fn10157(m, b+688, b+256, 622488, 5265960)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn9870(m, b+672, b+240, b+224, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn9870(m, b+640, b+192, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	Fn10157(m, b+800, b+144, 128032, 5266032)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	Fn10157(m, b+640, b+128, 111736, 5266104)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	Fn10157(m, b+640, b+112, 470784, 5266176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	ci = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	Fn10157(m, b+640, b+96, 135176, 5266248)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	Fn10157(m, b+640, b+80, 135192, 5266320)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	bX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	cj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	Fn10157(m, b+640, b+64, 135208, 5266392)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+640))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn10157(m, b+640, b+48, 316048, 5266464)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+640))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	Fn10157(m, b+640, b+32, 132024, 5266536)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+640))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	v = 9
	Fn9120(m, l0, v)
	a = m.M
	cn = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = p + base.I32_trunc_sat_f64_u(cn)
	co = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = co
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(b7)
	cp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = cp
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ci
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(S)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = cq
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(b6)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cj
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ck
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ch
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = cl
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = cm
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	if w != 0 {
		goto z
	}
	aK = Fn10115(m, 692544)
	a = m.M
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aK)
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9394(m, b+640, b+16, 2454720, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
A:
	m.G0 = b + 2864
	return
u:
	if F == 0 {
		goto k
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	as = Fn10003(m, b+416)
	a = m.M
	if as == 0 {
		goto k
	}
	goto j
c:
	r = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
w:
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	bl = Fn9997(m, g)
	a = m.M
	r = bl
	goto l
x:
	K = 9221120237041090560
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto A
}
func Fn7367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, k, n, l, o, ap, d, x, aq int32
	var ar, as, at, au, av, aw, p, ax, ay, az, aA, aB, y, g, z, t int32
	var aC, aD, aE, A, aF, aG, aH, aI, aJ, aK, B, q, r, aL, aM, aN int32
	var aO, aP, C, h, aQ, aR, aS, D, aT, aU, aV, aW, aX, aY, aZ, E int32
	var a0, a1, a2, a3, a4 int32
	var c, F, a5, a6, G, H, I, a7, a8, J, a9, ba, bb, bc, bd, K int64
	var be, bf, bg, bh, bi, bj, bk, bl, L, N, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, i, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, O, P, bO, Q, bP, bQ, bR, bS, bT int64
	var R, S, u, v, T, bU, bV, bW, U, w, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, j, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, V, W, cn, X, co, cp, cq, cr, cs, s, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, Y int64
	var Z, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, aa, ab, ac, ad, cU, cV, ae, af, e, cW, cX, cY, cZ, c0, c1 float64
	var f, c2, c3, ag, c4, ah, c5 float64
	_, _ = ax, aL
	ai = m.G0
	b = ai - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+1008)) < 131073 {
		goto i
	}
	Fn8678(m, b+1008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	c = 0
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
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if F != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(cT))))
	aa = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aa
	ac = aa
x:
	if base.F64_eq(ac, float64(0)) != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ad
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	n = k + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(n)+336)))
	cU = *(*float64)(unsafe.Add(a, uint32(n)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	l = b + 816
	o = b + 712
	ap = m.G0
	d = ap - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if x == 6 {
		goto y
	}
	if x != 33 {
		goto z
	}
	ba = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bb
	Fn8721(m, d+32, d+16)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	Fn8779(m, l, d)
	a = m.M
l:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(K+-1) {
		goto A
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+816))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 3056
	return
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto B
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
C:
	if base.I32_wrap_i64(G) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		goto k
	}
	goto j
w:
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	Fn9872(m, b+992, b+728)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+992))
	G = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if G != 1 {
		goto C
	}
	ac = ab
	goto x
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = *(*float64)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(cV))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(as)>>4) & 1)
	goto l
z:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto l
m:
	Fn9120(m, b+944, 4)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	Fn10157(m, b+928, b+680, 376, 3748416)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	Fn9306(m, b+800, b+664, b+648)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = -2251799813685248
	L = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	Fn9895(m, b+976, b+632, b+616, b+600, 0, b+792)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = base.I32_wrap_i64(F)
	ax = base.B2i32(p != 72)
	e = float64(0)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e
	if p != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	cW = *(*float64)(unsafe.Add(a, uint32(l4)))
	ay = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(cW))))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ay)
F:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if bq != 1 {
		goto o
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if br != 1 {
		goto o
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_lt(cX, cY) != 0 {
		goto p
	}
G:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	Fn10157(m, b+800, b+536, 436000, 3748560)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cK
	Fn9881(m, b+800, b+520, b+504)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto H
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	Fn10004(m, l0, b+488, b+472)
	a = m.M
	goto b
A:
	if K == 0 {
		goto n
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	at = Fn10003(m, b+696)
	a = m.M
	if at == 0 {
		goto n
	}
	goto m
E:
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	Fn9872(m, b+960, b+584)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto F
p:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = e
	if p != 72 {
		goto I
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_u(e)
J:
	if 2147483646 < uint32(g) {
		goto r
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto r
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = base.I32_trunc_sat_f64_u(cZ)
	t = k + z
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aC) <= uint32(g) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aD) <= uint32(g) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(k+aE+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	bO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bO
	if base.I32_wrap_i64(P) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(z)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	Fn9424(m, b+896, b+360, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
L:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bR
e:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bT
	if base.F64_gt(e, float64(0)) == 0 {
		goto M
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	Fn10157(m, b+800, b+344, 435984, 3748488)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = v
	T = int64(*(*uint8)(unsafe.Add(a, uint32(n)+384)))
	c0 = *(*float64)(unsafe.Add(a, uint32(n)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	bU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	Fn9870(m, b+800, b+328, b+312, b+296)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
M:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	B = base.I32_trunc_sat_f64_u(c1)
	q = k + B
	r = *(*int32)(unsafe.Add(a, uint32(b)+920))
	f = float64(0)
	w = U
N:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	aL = base.B2i32(r != 72)
	if r != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aM)
P:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if b1 != 1 {
		goto s
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if b2 != 1 {
		goto s
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_lt(c2, c3) != 0 {
		goto t
	}
Q:
	e = base.F64_add(e, float64(1))
	goto D
o:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	aA = Fn10149(m, b+568, b+552)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto G
	}
	goto p
c:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	goto d
I:
	if p&-129 != 67 {
		goto R
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	Fn9060(m, b+800, b+424, b+408)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bH
	goto e
q:
	if base.F64_gt(e, float64(0)) != 0 {
		goto S
	}
	y = 0
T:
	g = y
	goto J
S:
	y = -1
	goto T
r:
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	Fn9878(m, b+800, b+392, b+376)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bB
	goto e
K:
	if i&4398046511104 != 0 {
		A = b + 800
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
R:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	Fn9878(m, b+800, b+456, b+440)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bN
	goto e
O:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	Fn9872(m, b+800, b+280)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b0
	goto P
t:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = f
	if r != 72 {
		goto U
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(f)
V:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aQ) <= uint32(h) {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aR) <= uint32(h) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(k+aS+h<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = W
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	if base.I32_wrap_i64(W) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(B)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	co = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	Fn9424(m, b+864, b+136, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
X:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cq
h:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cs
	ag = *(*float64)(unsafe.Add(a, uint32(b)+880))
	s = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if base.I32_wrap_i64(s) == 4 {
		goto Y
	}
	if w&4294967295 != 4 {
		goto Z
	}
Y:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	Fn9070(m, b+800, 1, b+88, b+72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
aa:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	Fn7360(m, b+800, l1, b+56, b+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ag
	f = base.F64_add(f, float64(1))
	w = s
	goto N
s:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	aO = Fn10149(m, b+264, b+248)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != -1 {
		goto Q
	}
	goto t
f:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = V
	goto g
U:
	if r&-129 != 67 {
		goto ab
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	Fn9060(m, b+800, b+200, b+184)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	goto h
u:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ac
	}
	C = 0
ad:
	h = C
	goto V
ac:
	C = -1
	goto ad
v:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ca
	Fn9878(m, b+880, b+168, b+152)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
W:
	if j&4398046511104 != 0 {
		D = b + 800
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
ab:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	Fn9878(m, b+800, b+232, b+216)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	goto h
Z:
	if s == 1 {
		ah = ag
		goto ae
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	Fn9067(m, b+800, b+120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ah = c4
ae:
	if w == 1 {
		E = b + 848
		goto af
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	Fn9067(m, b+744, b+104)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	E = b + 744
af:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	c5 = *(*float64)(unsafe.Add(a, uint32(E)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_sub(ah, c5)
	goto aa
H:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	goto b
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, b, aY, aZ, J, c, g, a0, h, u, a1, K, L, N, a2, a3 int32
	var a4, O, i, a5, j, v, a6, P, Q, R, a7, a8, S, k, a9, l int32
	var w, ba, T, U, V, bb, bc, bd, W, e, be, n, x, bf, X, Y int32
	var Z, aa, bg, ab, o, bh, p, y, bi, ac, ad, ae, bj, bk, af, q int32
	var bl, r, z, bm, ag, ah, ai, bn, bo, bp, bq, br, aj, f, bs, s int32
	var A, bt, ak, al, am, bu, bv, an, ao, bw, bx, by, bz, bA, ap, bB int32
	var aq, bC, bD, bE, bF, bG, bH, ar, bI, as, bJ, bK, bL, bM int32
	var d, bN, bO, bP, bQ, B, bR, bS, bT, t, bU, bV, at, bW, bX, bY int64
	var bZ, au, av, b0, b1, b2, b3, b4, b5, b6, b7, aw, ax, C, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, D, ch, ci, cj, ck, cl, cm, cn, ay int64
	var co, az, aA, cp, cq, aB, cr, cs, ct, cu, cv, cw, cx, aC, E, cy int64
	var F, aD, aE, aF, cz, G, aG, cA, cB, cC, cD, cE, cF, cG, cH, aH int64
	var aI, aJ, cI, cJ, cK, cL, cM, aK, aL, H, aM, aN, aO, cN, aP, I int64
	var aQ, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5 int64
	var c6, c7, aR, aS, c8, c9, da, db, aT, dc, dd, de, aU, aV, df, dg float64
	var dh, aW, di, dj, dk, dl float64
	aX = m.G0
	b = aX - 2896
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto o
	}
	g = J
p:
	if g == 0 {
		h = J
		goto q
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a0
q:
	if h == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[60])))
	if int32(uint32(u)>>16) != h {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + a1
	L = u & 65535
	N = L << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bO
	c7 = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = c7
r:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	if 1 < uint64(B+-1) {
		goto s
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto b
	}
t:
	O = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto u
	}
	i = O
v:
	if i == 0 {
		j = O
		goto w
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a5
w:
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(v)>>16) != j {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + a6
	Q = v & 65535
	R = Q << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bX
	c9 = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = c9
x:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	Fn10157(m, b+752, b+528, 3152, 4355664)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	S = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto y
	}
	k = S
z:
	if k == 0 {
		l = S
		goto A
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a9
A:
	if l == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(w)>>16) != l {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	T = c + ba
	U = w & 65535
	V = U << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b5
	db = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = db
B:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	Fn10157(m, b+2880, b+496, 5336, 4355808)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bd == 0 {
		goto C
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = aT
	W = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto D
	}
	e = W
E:
	if e == 0 {
		n = W
		goto F
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	n = be
F:
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[63])))
	if int32(uint32(x)>>16) != n {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + bf
	Y = x & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+x&65528)+8)) = aT
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(Z) {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	ab = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto G
	}
	o = ab
H:
	if o == 0 {
		p = ab
		goto I
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bh
I:
	if p == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[64])))
	if int32(uint32(y)>>16) != p {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + bi
	ad = y & 65535
	ae = ad << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ce
	de = *(*float64)(unsafe.Add(a, uint32(ac+ae+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = de
J:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ch
	if 1 < uint64(D+-1) {
		goto K
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto k
	}
l:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 0
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aB
	aj = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == aB {
		goto M
	}
	f = aj
N:
	if f == 0 {
		s = aj
		goto O
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	s = bs
O:
	if s == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[65])))
	if int32(uint32(A)>>16) != s {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ak = c + bt
	al = A & 65535
	am = al << 3
	*(*int64)(unsafe.Add(a, uint32(ak+am+A&65528)+8)) = 0
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))) = uint8(bu)
	Fn10056(m, f)
	a = m.M
P:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
Q:
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = base.I32_wrap_i64(aC)
	if an != 72 {
		goto R
	}
	ao = base.I32_trunc_sat_f64_u(aW)
	bw = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bw)
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cy
	Fn9067(m, b+2880, b+192)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	if base.I32_wrap_i64(F) != 4 {
		goto S
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	aF = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn9085(m, b+720, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	G = cz
T:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if base.I32_wrap_i64(aG) == 4 {
		goto U
	}
	if G&4294967295 != 4 {
		goto V
	}
U:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	Fn9070(m, b+704, 1, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
W:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ao)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	Fn9083(m, b+2880, b+96, b+80, b+64)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
X:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == 0 {
		goto Y
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2896
	return
a:
	return
o:
	g = base.I32_trunc_sat_f64_u(c6)
	goto p
e:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bQ
	Fn9162(m, b+2880, b+576, 487888, 4355520)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto r
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto aa
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
s:
	if B == 0 {
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	a3 = Fn10003(m, b+560)
	a = m.M
	if a3 != 0 {
		goto t
	}
	goto b
aa:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
u:
	i = base.I32_trunc_sat_f64_u(c8)
	goto v
f:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	Fn9162(m, b+2880, b+544, 487888, 4355592)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto x
y:
	k = base.I32_trunc_sat_f64_u(da)
	goto z
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	Fn9162(m, b+2880, b+512, 487888, 4355736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto B
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	e = base.I32_trunc_sat_f64_u(dc)
	goto E
h:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	Fn9166(m, b+2880, b+480, 487888, b+464, 4355880, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto i
G:
	o = base.I32_trunc_sat_f64_u(dd)
	goto H
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	Fn9162(m, b+2880, b+448, 487888, 4355952)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto J
k:
	af = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto ac
	}
	q = af
ad:
	if q == 0 {
		r = af
		goto ae
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bl
ae:
	if r == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[66])))
	if int32(uint32(z)>>16) != r {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + bm
	ah = z & 65535
	ai = ah << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cl
	dg = *(*float64)(unsafe.Add(a, uint32(ag+ai+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dg
af:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	co = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	if base.I32_wrap_i64(ay) == 0 {
		goto ab
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = az
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	cp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn9166(m, b+2880, b+400, 487968, b+384, 4356096, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Q
K:
	if D == 0 {
		goto l
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cj
	bk = Fn10003(m, b+432)
	a = m.M
	if bk == 0 {
		goto l
	}
	goto k
ac:
	q = base.I32_trunc_sat_f64_u(df)
	goto ad
n:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	Fn9162(m, b+2880, b+416, 487888, 4356024)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto af
M:
	f = base.I32_trunc_sat_f64_u(dh)
	goto N
m:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	Fn9166(m, b+2880, b+368, 151160, b+352, 4356168, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto P
R:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cM
	Fn9872(m, b+2880, b+336)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn9067(m, b+2880, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	if base.I32_wrap_i64(H) != 4 {
		goto ag
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn9085(m, b+704, b+304)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	I = cN
ah:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if base.I32_wrap_i64(aQ) == 4 {
		goto ai
	}
	if I&4294967295 != 4 {
		goto aj
	}
ai:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	Fn9070(m, b+688, 1, b+256, b+240)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
ak:
	if an == 0 {
		goto Z
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn9166(m, b+2880, b+224, 352, b+208, 4356240, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto X
S:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4607182418800017408
	G = E
	goto T
V:
	if aG == 1 {
		ap = b + 736
		goto al
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	Fn9067(m, b+2880, b+160)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = b + 2880
al:
	di = *(*float64)(unsafe.Add(a, uint32(ap)))
	if G == 1 {
		aq = b + 720
		goto am
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	Fn9067(m, b+2848, b+144)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aq = b + 2848
am:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	dj = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_sub(di, dj)
	goto W
ag:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4607182418800017408
	I = aP
	goto ah
aj:
	if aQ == 1 {
		ar = b + 720
		goto an
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	Fn9067(m, b+2880, b+288)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ar = b + 2880
an:
	dk = *(*float64)(unsafe.Add(a, uint32(ar)))
	if I == 1 {
		as = b + 704
		goto ao
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	Fn9067(m, b+2848, b+272)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	as = b + 2848
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	dl = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_sub(dk, dl)
	goto ak
Y:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto c
}
func Fn8087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a6, b, a7, a8, a9, ba, bb, bc, c, j, l, r, bd, f, N, be int32
	var bf, bg, bh, bi, bj, O, bk, d, bl, s, D, bm, P, Q, R, S int32
	var bn, n, t, bo, g, T, bp, bq, br, bs, U, bt, bu, V, bv, bw int32
	var u, E, bx, W, X, Y, Z, by, v, aa, bz, w, F, bA, ab, ac int32
	var ad, bB, bC, x, ae, bD, y, G, bE, af, ag, ah, bF, bG, ai, o int32
	var bH, z, H, bI, aj, ak, al, am, bJ, an, p, bK, A, I, bL, ao int32
	var ap, aq, ar, bM, q, B, bN, h, as, bO, bP, bQ, bR, at, bS, bT int32
	var au, bU, bV, C, J, bW, av, aw, ax, ay, bX, bY, bZ, b0, b1, b2 int32
	var b3 int32
	var e, az, b4, b5, b6, b7, aA, b8, b9, aB, aC, ca, cb, cc, cd, i int64
	var aD, ce, cf, cg, ch, ci, aE, cj, ck, cl, cm, cn, co, cp, cq, aF int64
	var aG, cr, cs, aH, ct, cu, cv, cw, aI, cx, cy, cz, cA, cB, aJ, cC int64
	var cD, cE, cF, cG, cH, aK, aL, cI, cJ, aM, aN, cK, cL, K, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aO, c2 int64
	var c3, c4, c5, c6, aP, c7, c8, c9, da, aQ, db, dc, dd, de, df, aR int64
	var dg, dh, di, dj, dk, dl, aS, aT, dm, dn, aU, aV, do, dp, L, dq int64
	var dr, ds, dt, du, dv, dw int64
	var aW, aX, dx, dy, k, dz, aY, aZ, dA, dB, dC, a0, a1, dD, a2, a3 float64
	var dE, dF, dG, dH, dI, dJ, a4, a5, dK float64
	a6 = m.G0
	b = a6 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+864)) < 131073 {
		goto e
	}
	Fn8678(m, b+864)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(az+-1) {
		goto A
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 440600)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ba != 0 {
		goto B
	}
	Fn9120(m, b+848, 2)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l4))) = b7
B:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aA == 0 {
		goto h
	}
	if aA != 7 {
		goto C
	}
	dx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto h
	}
C:
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b9
	Fn10157(m, b+2960, b+632, 182856, 3769800)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	Fn10157(m, b+800, b+616, 437960, 3769872)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + l1
	dy = *(*float64)(unsafe.Add(a, uint32(j)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dy
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cd
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(j)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ce
	l = b + 720
	r = b + 600
	bd = m.G0
	f = bd - 48
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if N == 6 {
		goto D
	}
	if N != 33 {
		goto E
	}
	cf = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cg
	Fn8721(m, f+32, f+16)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = ci
	Fn8779(m, l, f)
	a = m.M
i:
	m.G0 = f + 48
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(aE+-1) {
		goto F
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if az == 0 {
		goto g
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	a9 = Fn10003(m, b+648)
	a = m.M
	if a9 == 0 {
		goto g
	}
	goto f
b:
	Fn10017(m, 42, 243456)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 243456)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	dz = *(*float64)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(dz))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bg)>>4) & 1)
	goto i
E:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto i
j:
	Fn9120(m, b+768, 2)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	Fn10157(m, b+752, b+568, 376, 3769944)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	Fn9306(m, b+2960, b+552, b+536)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -2251799813685248
	aF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	cr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	O = 0
	Fn9895(m, b+736, b+520, b+504, b+488, O, b+712)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if i == 7 {
		goto H
	}
	d = 0
I:
	if d == 0 {
		s = O
		goto J
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = bl
J:
	if s == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[67])))
	if int32(uint32(D)>>16) != s {
		goto l
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bm = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	P = c + bm
	Q = D & 65535
	R = 3
	S = Q << (uint(R) % 32)
	dA = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(P+S+D&65528)+8)) = dA
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < uint32(R) {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	dB = *(*float64)(unsafe.Add(a, uint32(j)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dB
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(j)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	cx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	n = b + 696
	t = b + 440
	bo = m.G0
	g = bo - 48
	m.G0 = g
	T = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if T == 6 {
		goto K
	}
	if T != 33 {
		goto L
	}
	cy = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cz
	Fn8721(m, g+32, g+16)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = cB
	Fn8779(m, n, g)
	a = m.M
n:
	m.G0 = g + 48
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	if 1 < uint64(aJ+-1) {
		goto M
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+696))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto o
	}
	goto b
F:
	if aE == 0 {
		goto k
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	bh = Fn10003(m, b+584)
	a = m.M
	if bh == 0 {
		goto k
	}
	goto j
H:
	d = base.I32_trunc_sat_f64_u(k)
	goto I
l:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cw
	Fn9166(m, b+2960, b+472, 439800, b+456, 3770016, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto m
K:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = *(*float64)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(dC))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(br)>>4) & 1)
	goto n
L:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto n
o:
	U = b + 2960
	Fn9120(m, U, 2)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cH
	Fn10157(m, U, b+408, 376, 3770088)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aL
	cI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Fn9306(m, b+2960, b+392, b+376)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = -2251799813685248
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	V = 0
	Fn9895(m, b+2960, b+360, b+344, b+328, V, b+688)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if d == 0 {
		u = V
		goto N
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = bw
N:
	if u == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[68])))
	if int32(uint32(E)>>16) != u {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	W = c + bx
	X = E & 65535
	Y = 3
	Z = X << (uint(Y) % 32)
	dD = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(W+Z+E&65528)+8)) = dD
	*(*uint8)(unsafe.Add(a, uint32(W+X+Z&524224))) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < uint32(Y) {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	v = 0
	aa = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aa))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	a2 = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if d == v {
		w = v
		goto O
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = bz
O:
	if w == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[69])))
	if int32(uint32(F)>>16) != w {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ab = c + bA
	ac = F & 65535
	ad = ac << 3
	*(*float64)(unsafe.Add(a, uint32(ab+ad+F&65528)+8)) = a2
	bB = 72
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))) = uint8(bB)
	Fn10056(m, d)
	a = m.M
P:
	x = 0
	ae = Fn10106(m, x, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ae))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 72
	a3 = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if d == x {
		y = x
		goto Q
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	y = bD
Q:
	if y == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[70])))
	if int32(uint32(G)>>16) != y {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	af = c + bE
	ag = G & 65535
	ah = ag << 3
	*(*float64)(unsafe.Add(a, uint32(af+ah+G&65528)+8)) = a3
	bF = 72
	*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))) = uint8(bF)
	Fn10056(m, d)
	a = m.M
R:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c0
	ai = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l3)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c1 == 7 {
		goto S
	}
	o = ai
T:
	if o == 0 {
		z = ai
		goto U
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	z = bH
U:
	if z == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[71])))
	if int32(uint32(H)>>16) != z {
		goto t
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bI = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aj = c + bI
	ak = H & 65535
	al = 3
	am = ak << (uint(al) % 32)
	dF = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(aj+am+H&65528)+8)) = dF
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(al) {
		goto u
	}
	Fn10056(m, o)
	a = m.M
u:
	an = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l3)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c6 == 7 {
		goto V
	}
	p = an
W:
	if p == 0 {
		A = an
		goto X
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	A = bK
X:
	if A == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[72])))
	if int32(uint32(I)>>16) != A {
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	bL = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ao = c + bL
	ap = I & 65535
	aq = 3
	ar = ap << (uint(aq) % 32)
	dH = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(ao+ar+I&65528)+8)) = dH
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+ar&524224))) = uint8(aP)
	if uint32(base.I32_wrap_i64(aP)) < uint32(aq) {
		goto w
	}
	Fn10056(m, p)
	a = m.M
w:
	dI = *(*float64)(unsafe.Add(a, uint32(j)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dI
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(j)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	db = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	q = b + 672
	B = b + 152
	bN = m.G0
	h = bN - 48
	m.G0 = h
	as = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if as == 6 {
		goto Y
	}
	if as != 33 {
		goto Z
	}
	dc = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dd
	Fn8721(m, h+32, h+16)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = df
	Fn8779(m, q, h)
	a = m.M
x:
	m.G0 = h + 48
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aR+-1) {
		goto aa
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto y
	}
	goto c
M:
	if aJ == 0 {
		goto b
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	bs = Fn10003(m, b+424)
	a = m.M
	if bs == 0 {
		goto b
	}
	goto o
p:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	Fn9166(m, b+2960, b+312, 439760, b+296, 3770160, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto q
r:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	Fn9166(m, b+2960, b+280, 439776, b+264, 3770232, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto P
s:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	Fn9166(m, b+2960, b+248, 439744, b+232, 3770304, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto R
S:
	o = base.I32_trunc_sat_f64_u(dE)
	goto T
t:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn9166(m, b+2960, b+216, 182856, b+200, 3770376, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto u
V:
	p = base.I32_trunc_sat_f64_u(dG)
	goto W
v:
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	Fn9166(m, b+2960, b+184, 437960, b+168, 3770448, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto w
Y:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*float64)(unsafe.Add(a, uint32(B)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+base.I32_trunc_sat_f64_u(dJ))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(bQ)>>4) & 1)
	goto x
Z:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto x
y:
	at = b + 2960
	Fn9120(m, at, 2)
	a = m.M
	di = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dl
	Fn10157(m, at, b+120, 376, 3770520)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	dm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn9306(m, b+2960, b+104, b+88)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = -2251799813685248
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	do = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	au = 0
	Fn9895(m, b+2960, b+72, b+56, b+40, au, b+664)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	if d == 0 {
		C = au
		goto ab
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	C = bV
ab:
	if C == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[73])))
	if int32(uint32(J)>>16) != C {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	av = c + bW
	aw = J & 65535
	ax = 3
	ay = aw << (uint(ax) % 32)
	dK = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(av+ay+J&65528)+8)) = dK
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ay&524224))) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < uint32(ax) {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	m.G0 = b + 2976
	return
aa:
	if aR == 0 {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dh
	bR = Fn10003(m, b+136)
	a = m.M
	if bR == 0 {
		goto c
	}
	goto y
z:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	Fn9166(m, b+2960, b+24, 440024, b+8, 3770592, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, e, c, z, ar, as, at, au, av, aw, ax, ay int32
	var az, A, f, aA, B, aB, aC, aD, aE, C, g, aF, D, aG, aH, aI int32
	var j, k, E, F, aJ, aK, aL, G, h, aM, H, aN, aO, aP, q, aQ int32
	var r, aR, aS, aT, aU, s, aV, aW, aX, aY, t, aZ, I, J, a0, a1 int32
	var a2 int32
	var d, K, a3, L, a4, a5, u, N, l, a6, a7, O, a8, a9, ba, bb int64
	var P, Q, bc, bd, be, R, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, S, br, bs, bt, bu, bv, T, bw, bx, by, bz, bA, U, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, V, bQ int64
	var bR, bS, W, bT, bU, bV, bW, X, bX, Y, bY, n, bZ, b0, b1, b2 int64
	var Z, aa, o, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ab, ac int64
	var ad, ae, ce, cf, cg, ch, ci, cj, ck, cl, cm, af, p, cn, co, cp int64
	var cq, cr int64
	var i, cs, ct, cu, ag, cv, ah, ai, cw, cx, cy, cz, cA, cB, cC, cD float64
	var cE, v, aj, w, ak, cF, cG, cH, x, al, cI, cJ, cK, cL, y, am float64
	var cM, cN, cO float64
	an = m.G0
	b = an - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+1072)) < 131073 {
		goto h
	}
	Fn8678(m, b+1072)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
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
	i = base.F64_convert_i32_u(l1)
	aq = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if z == aq {
		goto i
	}
	if z != 7 {
		goto m
	}
	cs = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		goto i
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	Fn10157(m, b+3120, b+736, 3152, 5595144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ag
	u = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	cv = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cv
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	Fn9870(m, b+896, b+720, b+704, b+688)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(O+-1) {
		goto n
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto d
	}
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto p
	}
	aj = float64(0)
	if base.F64_gt(v, aj)|base.F64_lt(v, aj) == 1 {
		goto k
	}
b:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	cO = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cO
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	Fn9876(m, l0, b+336, b+320, b+304, b+288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	m.G0 = b + 3136
	return
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ct = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a3
	Fn10157(m, b+1008, b+752, 3152, 5595072)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cu
	L = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
	goto j
d:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	Fn10157(m, b+1040, b+272, 710344, 5595216)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aw != 72 {
		goto q
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ax = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cw))+12))
	if ax == 0 {
		goto r
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn10157(m, b+976, b+160, 111680, 5595288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bd
	cx = *(*float64)(unsafe.Add(a, uint32(c)+72))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	A = 4
	Fn9120(m, b+928, A)
	a = m.M
	cy = *(*float64)(unsafe.Add(a, uint32(b)+928))
	f = e + base.I32_trunc_sat_f64_u(cy)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4682409355105009664
	aA = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aA)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cz
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cx
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	if B != 0 {
		goto s
	}
	aB = Fn10115(m, 755032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aB)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn9394(m, b+3120, b+144, 2499864, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
t:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn9870(m, b+1024, b+112, b+96, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto e
n:
	if O == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a9
	au = Fn10003(m, b+672)
	a = m.M
	if au != 0 {
		goto o
	}
	goto d
q:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	Fn10157(m, b+944, b+256, 111680, 6305208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(c)+72))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	G = 4
	Fn9120(m, b+912, G)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+912))
	h = e + base.I32_trunc_sat_f64_u(cE)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(u)
	aM = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aM)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4682409355105009664
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = ag
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = cD
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	if H != 0 {
		goto u
	}
	aN = Fn10115(m, 908440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aN)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn9394(m, b+3120, b+240, 5595360, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	Fn9870(m, b+3120, b+208, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto l
r:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bp
	cA = *(*float64)(unsafe.Add(a, uint32(c)+72))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	C = 4
	Fn9120(m, b+944, C)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = e + base.I32_trunc_sat_f64_u(cB)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4682409355105009664
	aF = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aF)
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cC
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cA
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	if D != 0 {
		goto w
	}
	aG = Fn10115(m, 755080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aG)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn9394(m, b+3120, b+64, 2499936, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
x:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	j = Fn10049(m, aI, 72)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	E = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	bu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn10109(m, j, F, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(j)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9301(m, b+1024, b+E, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto l
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto t
w:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(D)
	goto x
u:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(H)
	goto v
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(r) & 255
	if 1 < uint32((r+-1)&255) {
		goto y
	}
	ak = float64(0)
	if base.F64_gt(w, ak)|base.F64_lt(w, ak) != 1 {
		goto b
	}
z:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 0 {
		goto b
	}
	if V != 7 {
		goto A
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		goto b
	}
A:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bR
	Fn10157(m, b+1040, b+624, 135208, 5595432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bS
	W = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	if base.I32_wrap_i64(W) != 2 {
		goto b
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	Fn10157(m, b+1056, b+608, 755016, 5595504)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if aU != 2 {
		goto B
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(cH) == 1 {
		goto b
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = i
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto C
	}
	al = float64(0)
	if base.F64_gt(x, al)|base.F64_lt(x, al) != 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = i
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	cL = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	Fn9876(m, b+3120, b+512, b+496, b+480, b+464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto D
	}
	am = float64(0)
	if base.F64_gt(y, am)|base.F64_lt(y, am) != 1 {
		goto c
	}
E:
	ab = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = i
	I = 0
	J = Fn10106(m, I, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+J))) = I
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(J)
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	cM = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	cm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	Fn8625(m, l0, a0, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
p:
	if q&255 == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	aQ = Fn10003(m, b+656)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto k
y:
	if r&255 == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bP
	aR = Fn10003(m, b+640)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto z
f:
	X = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = i
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bX
	cI = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = i
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	Fn10157(m, b+960, b+576, 710072, 5595576)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b2
	Fn9870(m, b+944, b+560, b+544, b+528)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = cK
	Z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto g
	}
	Fn10056(m, l1)
	a = m.M
	goto g
C:
	if s&255 == 0 {
		goto f
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	aV = Fn10003(m, b+592)
	a = m.M
	if aV != 0 {
		goto g
	}
	goto f
c:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto e
D:
	if t&255 == 0 {
		goto c
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cb
	aZ = Fn10003(m, b+448)
	a = m.M
	if aZ != 0 {
		goto E
	}
	goto c
	goto c
}
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, ck, cl, cm, cn, aB, T, aC, aD, co, cp, cq, k, cr, cs, ct int64
	var cu, aE, aF, cv, cw, U, aG, aH, cx, cy, cz, l, cA, cB, cC, cD int64
	var aI, cE, aJ, cF, cG, aK, cH, cI, cJ, cK, cL, V, aL, aM, cM, cN int64
	var cO, n, cP, cQ, cR, cS, aN, aO, cT, W, cU, aP, aQ, aR, cV, cW int64
	var aS, aT, cX, cY, aU, cZ, c0, aV, aW, c1, c2, aX, c3, c4, c5, c6 int64
	var c7, o, aY, c8, c9, da, db, dc, aZ, a0, dd, de, df, dg, a1, a2 int64
	var dh, di, a3, a4 int64
	var dj, b, p, c, dk, a5, dl, dm, dn, a6, do, dp, dq, dr, a7, ds int32
	var e, dt, a8, C, du, dv, dw, a9, X, dx, dy, dz, dA, ba, bb, Y int32
	var dB, dC, dD, dE, dF, dG, dH, dI, bc, Z, bd, j, D, aa, be, bf int32
	var bg, bh, bi, ab, q, ac, bj, bk, bl, bm, ad, E, r, bn, bo, bp int32
	var ae, af, bq, br, bs, bt, bu, ag, F, bv, bw, dJ, bx, G, ah, dK int32
	var by, ai, bz, bA, s, bB, bC, t, bD, bE, aj, dL, dM, u, H, f int32
	var ak, bF, dN, dO, dP, dQ, dR, dS, bG, dT, al, bH, am, I, J, dU int32
	var bI, dV, bJ, dW, dX, bK, dY, bL, bM, dZ, bN, bO, d0, d1, d2, bP int32
	var g, an, d3, ao, v, bQ, bR, bS, bT, K, bU, d4, d5, bV, bW, w int32
	var ap, d6, bX, d7, bY, bZ, d8, b0, L, d9, aq, ar, N, b1, b2, ea int32
	var O, as, P, eb, b3, x, b4, b5, ec, b6, b7, ed, b8, at, ee, ef int32
	var b9, au, ca, cb, y, cc, eg, eh, av, aw, ax, ei, cd, ej, h, d int32
	var ek, el, em, i, ce, en, eo, ep, cf, eq, cg, er, es, et, eu, ev int32
	var ew, ay, ex, Q, ey, az, ez, R, eA, aA, eB, S, ch, ci, eC, eD float64
	var cj, z, eE, eF, A, eG float64
	_, _ = dO, en
	B = 0
	dj = m.G0
	b = dj - 608
	m.G0 = b
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	ew = *(*float64)(unsafe.Add(a, uint32(b)+464))
	p = base.I32_trunc_sat_f64_u(ew)
	if p == 0 {
		goto y
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	c = base.I32_wrap_i64(aB)
	if c != 33 {
		goto z
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		k = T
		Q = ay
		goto l
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		k = T
		Q = ay
		goto l
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn9293(m, b+576, b+64, b+48)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	k = cq
	Q = ex
l:
	a5 = base.I32_wrap_i64(k)
	if a5 != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = Q
m:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9307(m, b+592, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_eq(ey, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = b + 608
	return
n:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c7
	bc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bc == 5 {
		t = 0
		goto o
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Z = base.I32_trunc_sat_f64_u(eD)
	bd = 2147483647
	if uint32(Z) < uint32(bd) {
		goto C
	}
	j = bd
D:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(D+Z)))
	if bc != 67 {
		goto E
	}
	be = 1
	bf = aa << (uint(be) % 32)
	if be <= bf {
		goto F
	}
	s = 374761393
h:
	bB = (int32(uint32(s)>>15) ^ s) * -2048144777
	bC = (int32(uint32(bB)>>13) ^ bB) * -1028477379
	t = int32(uint32(bC)>>16) ^ bC
o:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bD = base.I32_trunc_sat_f64_u(cj)
	if bD == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+536))
	z = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cj
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	bE = b + 592
	aj = b + 192
	dL = 0
	dM = m.G0
	u = dM - 16
	m.G0 = u
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	eE = *(*float64)(unsafe.Add(a, uint32(aj)))
	f = base.I32_trunc_sat_f64_u(eE)
	ak = H + f
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+6)))
	if bF == dL {
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if dN&16 == 0 {
		goto G
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = dP + 1
G:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[78]))
	dS = *(*int32)(unsafe.Add(a, uint32(H+dR+bF*24)+8))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	c9 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(u))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = da
	dT = Fn9161(m, u)
	a = m.M
	if bG == dQ {
		goto H
	}
	al = dS
	bH = bG
	am = dT
I:
	I = H + am
	J = H + al
	dU = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	bI = 12
	dV = *(*int32)(unsafe.Add(a, uint32(J+bI)))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = dV
	bJ = 16
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(J+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(I+bJ))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(J+17))))
	*(*uint8)(unsafe.Add(a, uint32(I+18))) = uint8(dX)
	bK = bH + -1
	if bK != 0 {
		al = al + bI
		bH = bK
		am = am + 20
		goto I
	}
H:
	if f == 0 {
		goto e
	}
	dY = 0
	bL = *(*int32)(unsafe.Add(a, _consts[79]))
	if bL == dY {
		goto e
	}
	bM = int32(uint32(f) >> 4)
	if uint32(f) < uint32(bL) {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[80]))
	bN = int32(uint32(f) >> 5)
	bO = dZ + bN&134217472 + bN&224
	db = *(*int64)(unsafe.Add(a, uint32(bO)))
	dc = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if db&(int64(1)<<(uint(base.I64_extend_i32_u(bM))%64))&(dc^-1) == 0 {
		goto K
	}
J:
	d0 = *(*int32)(unsafe.Add(a, _consts[81]))
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(f)>>9)))) = uint8(d1)
K:
	d2 = *(*int32)(unsafe.Add(a, _consts[82]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d2+bM))))
	if bP == 7 {
		goto e
	}
	if bP == 246 {
		goto e
	}
	Fn10053(m, f, 7)
	a = m.M
e:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(bE))) = aZ
	m.G0 = u + 16
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	an = g + bD
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = d3 * 20
	v = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bQ = ao + v
	if base.I32_wrap_i64(o) != 5 {
		goto L
	}
	if ao < 1 {
		goto c
	}
	bR = base.I32_trunc_sat_f64_u(z)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto M
	}
	bT = bS
N:
	K = v
O:
	bU = g + K
	d4 = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if d4 != bT {
		goto P
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bU+18))))
	if d5&255 == 5 {
		h = K
		goto f
	}
P:
	bV = K + 20
	if bV < bQ {
		K = bV
		goto O
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
d:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	Fn9295(m, b+592, b+208)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c3
	if base.I32_wrap_i64(aX) == 7 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
y:
	Fn10017(m, 42, 3320)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 11 < uint32(c+-80) {
		goto Q
	}
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(U) != 7 {
		l = U
		R = az
		goto p
	}
	if base.I32_trunc_sat_f64_u(az) == 0 {
		l = U
		R = az
		goto p
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn9293(m, b+576, b+272, b+256)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	l = cz
	R = ez
p:
	a6 = base.I32_wrap_i64(l)
	if a6 != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = R
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	cE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	if aI&4294967167 == 67 {
		goto S
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
T:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	cH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	if base.I32_wrap_i64(aK) != 1 {
		goto d
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	Fn9227(m, b+592, b+96, b+80)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(eA, float64(0)) != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Q
	if a5&-129 == 67 {
		cr = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
		goto m
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	Fn9072(m, b+576, b+32)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto m
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Q:
	if 66 < c {
		goto V
	}
	if c == 7 {
		goto n
	}
	if c == 36 {
		goto i
	}
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = R
	if a6&-129 == 67 {
		cA = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
		goto q
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cD
	Fn9072(m, b+576, b+240)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto q
S:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	Fn8938(m, b+592, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+p)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	Y = Fn9209(m, b+448)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if Y == -1 {
		goto W
	}
	if Y < bb {
		goto X
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
g:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dG != 0 {
		goto Y
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(eC) == 0 {
		goto d
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
V:
	if c == 67 {
		goto i
	}
	if c == 195 {
		goto i
	}
	if c != 72 {
		goto d
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(V) != 7 {
		n = V
		S = aA
		goto r
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		n = V
		S = aA
		goto r
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	aM = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn9293(m, b+576, b+336, b+320)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+576))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	n = cO
	S = eB
r:
	a7 = base.I32_wrap_i64(n)
	if a7 != 5 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = S
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	e = Fn9209(m, b+288)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if e == -1 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = a8 + p
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(du) <= uint32(e) {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(dv) <= uint32(e) {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cT = *(*int64)(unsafe.Add(a, uint32(a8+dw+e<<3)))
	if cT == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	X = a9 + p
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(dx) <= uint32(e) {
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dy) <= uint32(e) {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int64)(unsafe.Add(a, uint32(a9+dz+e<<3))) = 0
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = S
	if a7&-129 == 67 {
		cP = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = cQ
		goto s
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cS
	Fn9072(m, b+576, b+304)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto s
j:
	dA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dA != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
W:
	if base.I32_wrap_i64(W) != 195 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ch
	dE = *(*int32)(unsafe.Add(a, uint32(ba+base.I32_trunc_sat_f64_u(ch))))
	if dE != 6 {
		goto k
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	aV = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	dF = Fn10130(m, b+368, b+352)
	a = m.M
	if dF == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(bb)
	goto g
X:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(p)
	ci = base.F64_convert_i32_s(Y)
	if aB&4294967295 != 195 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ci
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	cV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	cW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	Fn9060(m, b+496, b+400, b+384)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto g
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ci
	aS = 67
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	cX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	cY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cY
	Fn9060(m, b+496, b+432, b+416)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto g
k:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	goto g
C:
	j = Z
	goto D
E:
	ag = j + aa
	if aa < 4 {
		G = j
		ah = 374761393
		goto ab
	}
	F = j
	bv = 374761393
ac:
	bw = F + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(D+4+F)))
	bx = base.I32_rotl(dJ*-1028477379+bv, int32(17)) * 668265263
	if F+8 <= ag {
		F = bw
		bv = bx
		goto ac
	}
	G = bw
	ah = bx
ab:
	if ag == G {
		ai = ah
		goto ad
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D+G)+4))
	by = -1
	ai = base.I32_rotl(dK&int32(int64(by<<(uint((ag-G)<<3)%32))^int64(by))*-1028477379+ah, int32(17)) * 668265263
ad:
	bz = (int32(uint32(ai)>>15) ^ ai) * -2048144777
	bA = (int32(uint32(bz)>>13) ^ bz) * -1028477379
	t = int32(uint32(bA)>>16) ^ bA
	goto o
F:
	bg = bf + j
	bh = 0
	bi = bh
	ab = bh
	q = j + 2
	ac = 374761393
ae:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D+q+2))))
	bk = int32(int64(bj&255<<(uint(ab)%32)) | int64(bi))
	bl = ab + 8
	if bl != 32 {
		ad = bk
		E = bl
		r = ac
		goto af
	}
	bm = 0
	ad = bm
	E = bm
	r = base.I32_rotl(bk*-1028477379+ac, int32(17)) * 668265263
af:
	bn = int32(uint32(bj) >> 8)
	if bn == 0 {
		ae = ad
		af = E
		goto ag
	}
	bo = int32(int64(bn<<(uint(E)%32)) | int64(ad))
	bp = E + 8
	if bp == 32 {
		goto ah
	}
	ae = bo
	af = bp
ag:
	if bg <= q {
		goto ai
	}
	bs = ae
	bt = af
	bu = r
aj:
	bi = bs
	ab = bt
	q = q + 2
	ac = bu
	goto ae
ai:
	if af == 0 {
		s = r
		goto h
	}
	s = base.I32_rotl(ae*-1028477379+r, int32(17)) * 668265263
	goto h
ah:
	bq = base.I32_rotl(bo*-1028477379+r, int32(17)) * 668265263
	br = 0
	if q < bg {
		bs = br
		bt = br
		bu = bq
		goto aj
	}
	s = bq
	goto h
ak:
	d = g + h
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ek&2 != 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	if h != 0 {
		goto ak
	}
	goto c
L:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if bW&8 != 0 {
		goto am
	}
	if ao < 1 {
		goto c
	}
	w = v
an:
	ap = g + w
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if d6 != t {
		goto ao
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bX == base.I32_trunc_sat_f64_u(z) {
		h = w
		goto f
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(bX)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	dd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	d7 = Fn10130(m, b+128, b+112)
	a = m.M
	if d7 != 0 {
		h = w
		goto f
	}
ao:
	bY = w + 20
	if bY < bQ {
		w = bY
		goto an
	}
	goto c
M:
	bT = bR
	goto N
am:
	if bW&32 == 0 {
		goto ap
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	bZ = b + 592
	d8 = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	eF = *(*float64)(unsafe.Add(a, uint32(b+176)))
	L = b0 + base.I32_trunc_sat_f64_u(eF)
	d9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aq = b0 + d9
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+19)))
	N = ar & 31
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = int32(1) << (uint(ar) % 32)
	if b2 < 16 {
		O = d8
		goto u
	}
	if 15 < uint32(N) {
		goto aq
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(N) % 32))
ar:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	O = base.I32_trunc_sat_f64_s(A)
u:
	as = int32(int64(aq) + int64(int32(20)<<(uint(ar)%32)))
	if O == 0 {
		goto as
	}
	base.MemoryFill(m, as, int32(0), O)
as:
	if b1 < 1 {
		goto at
	}
	P = 0
au:
	eb = *(*int32)(unsafe.Add(a, uint32(aq+P*20)))
	b3 = eb
av:
	x = b3 & int32(int64(int32(2)<<(uint(N)%32))+int64(int32(-1)))
	if b2 < 32769 {
		goto aw
	}
	b4 = 2
	b5 = as + int32(uint32(x)>>(uint(b4)%32))*20 + x<<(uint(b4)%32)&12
	ec = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ec != 0 {
		goto w
	}
	b6 = P + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	at = b6
ax:
	if at != b1 {
		P = at
		goto au
	}
at:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(bZ))) = a1
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = a1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	ef = ee & 223
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(ef)
ap:
	b9 = g + v
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+19)))
	ca = int32(int64(b9) + int64(int32(20)<<(uint(au)%32)))
	cb = t
ay:
	y = cb & int32(int64(int32(2)<<(uint(au)%32))+int64(int32(-1)))
	if int32(1)<<(uint(au)%32) < 32769 {
		goto az
	}
	cc = 2
	eg = *(*int32)(unsafe.Add(a, uint32(ca+int32(uint32(y)>>(uint(cc)%32))*20+y<<(uint(cc)%32)&12)))
	av = eg
aA:
	if av == 0 {
		goto c
	}
	aw = v + -20 + av*20
	ax = g + aw
	ei = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ei != t {
		goto aB
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if cd == base.I32_trunc_sat_f64_u(z) {
		h = aw
		goto f
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	dh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	ej = Fn10130(m, b+160, b+144)
	a = m.M
	if ej != 0 {
		h = aw
		goto f
	}
aB:
	cb = y + 1
	goto ay
v:
	ea = Fn10005(m, A)
	a = m.M
	O = ea
	goto u
aq:
	A = base.F64_convert_i32_s(int32(10) << (uint(N) % 32))
	goto ar
aC:
	b8 = P + 1
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(b8)
	at = b8
	goto ax
w:
	b3 = x + 1
	goto av
aw:
	b7 = as + x>>3*20 + x<<1&14
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if ed == 0 {
		goto aC
	}
	goto w
az:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(ca+y>>3*20+y<<1&14))))
	av = eh
	goto aA
al:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = em + 1
	eG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	i = g + base.I32_trunc_sat_f64_u(eG)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ce&16 == el {
		cf = ce
		goto aD
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = eo + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cf = ep
aD:
	if cf&8 != 0 {
		goto x
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = eq + -1
	er = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h != cg*20+er {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+15)) = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(d))) = a3
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
x:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	es = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(es)
	et = 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(et)
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ev = eu | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(ev)
	goto aE
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var av, a, aw, ax, ay, s, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, t, aK, aL, n, d, u, o, aM, aN, aO, v, aP, aQ, w, x int32
	var e, y, p, aR, aS, aT, z, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, A, a4, a5, f int32
	var c, a6, a7, a8, a9, ba, q, B, bb, bc, C, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, D, E, F int64
	var bv, bw, G, i, H, I, J, K, bx, by, L, j, N, O, P, Q int64
	var bz, bA, bB, bC, R, bD, g, bE, bF, bG, bH, S, T, bI, U, bJ int64
	var bK, bL, bM, h, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, V, W, b6, X, b7, b8, b9, Y, ca int64
	var cb, Z, cc, cd, aa, ab, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, ac, ad, ae, cs, ct, af, k, ag, ah, ai, aj, cu int64
	var cv, cw, cx int64
	var ak, al, am, an, ao, ap, r, cy, l, cz, aq, ar, as, at, au float64
	av = m.G0
	a = av - 3344
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto j
	}
	aw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aw-(a+1280)) < 131073 {
		goto j
	}
	Fn8678(m, a+1280)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	a6 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a7
	a8 = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a8
	a9 = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a9
	Fn9290(m, a+1248, a+848, a+832)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ba
	q = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = q
	ak = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	s = base.I32_wrap_i64(q)
	if s == 7 {
		goto t
	}
	if s != 0 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto k
	}
v:
	bB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bC
	aJ = Fn10129(m, a+816, 2856, 6)
	b = m.M
	if aJ != 0 {
		goto w
	}
	t = 1141168
x:
	aK = Fn10115(m, t)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(aK)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = R
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bD
	aL = 0
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	d = aL
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	r = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = r
	if base.F64_ne(r, r) != 0 {
		goto z
	}
	cy = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	u = base.I32_trunc_sat_f64_u(cy)
	o = n + u
	aM = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aM) <= uint32(d) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aN) <= uint32(d) {
		goto c
	}
	aO = *(*int32)(unsafe.Add(b, uint32(o)+4))
	g = *(*int64)(unsafe.Add(b, uint32(n+aO+d<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = g
d:
	T = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = T
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bI
	if base.I32_wrap_i64(T) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(u)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = U
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bJ
	Fn9424(m, a+1216, a+704, d)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
B:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bL
C:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w != 72 {
		goto D
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if bM != 1 {
		goto e
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(l)
E:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(l, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	cz = *(*float64)(unsafe.Add(b, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(cz)
	p = n + y
	aR = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aR) <= uint32(e) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aS) <= uint32(e) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(b, uint32(p)+4))
	h = *(*int64)(unsafe.Add(b, uint32(n+aT+e<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = h
g:
	W = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = W
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = b6
	if base.I32_wrap_i64(W) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(y)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = X
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b7
	Fn9424(m, a+1200, a+592, e)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
G:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b9
h:
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 2
	Y = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1224)))
	if Y == 6 {
		goto H
	}
	aq = float64(0)
I:
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = aq
	if Y != 6 {
		goto i
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cb
	Fn8778(m, a+944, a+576)
	b = m.M
	Z = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(Z+-1) {
		goto J
	}
	ar = *(*float64)(unsafe.Add(b, uint32(a)+944))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto n
	}
o:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cp
	Fn9881(m, a+3328, a+480, a+464)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cr
K:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ac
	Fn9670(m, a+3328, a+448)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	if 1 < uint64(ae+-1) {
		goto L
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+3328))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto i
	}
	f = a + 1216
b:
	cw = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cx
	m.G0 = a + 3344
	return
a:
	return
p:
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = L
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = j
	N = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = N
	O = 4697651541203484672
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = j
	Q = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	Fn9125(m, a+1152, a+64, a+48, a+32, a+16)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a))) = bA
	Fn10015(m, a)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 2
	B = q & 4294967295
	if B != 6 {
		goto M
	}
	al = float64(0)
N:
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = al
	if B != 6 {
		goto p
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bc
	Fn8778(m, a+1072, a+336)
	b = m.M
	C = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(C+-1) {
		goto O
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto q
	}
r:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bu
	Fn9870(m, a+1232, a+224, a+208, a+192)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
P:
	D = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	Fn9670(m, a+3328, a+176)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	if 1 < uint64(F+-1) {
		goto Q
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+3328))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto s
	}
	f = a + 1232
	goto b
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = 4607182418800017408
	goto p
t:
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto v
	}
	goto k
M:
	al = float64(1)
	goto N
q:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	Fn10157(m, a+1200, a+304, 1141080, 6340272)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bo
	Fn9876(m, a+1232, a+288, a+272, a+256, a+240)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto P
O:
	if C == 0 {
		goto r
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = be
	az = Fn10003(m, a+320)
	b = m.M
	if az == 0 {
		goto r
	}
	goto q
s:
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = G
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = i
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = H
	I = 4697651747361914880
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = i
	K = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	Fn9125(m, a+1056, a+144, a+128, a+112, a+96)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = by
	Fn10015(m, a+80)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if F == 0 {
		f = a + 1232
		goto b
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bw
	aE = Fn10003(m, a+160)
	b = m.M
	if aE != 0 {
		goto s
	}
	f = a + 1232
	goto b
w:
	t = 1141136
	goto x
R:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = af
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = k
	ag = 7
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ag
	ah = 4697651747361914880
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	aj = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = k
	Fn9125(m, a+928, a+416, a+400, a+384, a+368)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cv
	Fn10015(m, a+352)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = S
	goto d
z:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bH
	Fn9878(m, a+1232, a+736, a+720)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto C
A:
	if g&4398046511104 != 0 {
		v = a + 3328
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
f:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = V
	goto g
e:
	b0 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b3
	Fn9878(m, a+3328, a+656, a+640)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b5
	goto h
D:
	if w&-129 != 67 {
		goto e
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if bT != 1 {
		goto e
	}
	bU = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bX
	Fn9060(m, a+3328, a+688, a+672)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bZ
	goto h
l:
	if base.F64_gt(l, float64(0)) != 0 {
		goto S
	}
	x = 0
T:
	e = x
	goto E
S:
	x = -1
	goto T
m:
	bN = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bQ
	Fn9878(m, a+3328, a+624, a+608)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bS
	goto h
F:
	if h&4398046511104 != 0 {
		z = a + 3328
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
H:
	aq = float64(1)
	goto I
i:
	A = 1
	if d&A == 0 {
		d = A
		goto y
	}
	goto R
n:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aa
	Fn10157(m, a+1184, a+544, 1141080, 6340344)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cj
	Fn9870(m, a+3328, a+528, a+512, a+496)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cl
	goto K
J:
	if Z == 0 {
		goto o
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cd
	aY = Fn10003(m, a+560)
	b = m.M
	if aY == 0 {
		goto o
	}
	goto n
L:
	if ae == 0 {
		f = a + 1216
		goto b
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ct
	a3 = Fn10003(m, a+432)
	b = m.M
	if a3 != 0 {
		goto i
	}
	f = a + 1216
	goto b
}
func Fn9804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, b, as, at, d, p, au, av, aw, ax, ay, r, az, aA, w, f int32
	var x, s, aB, aC, aD, y, aE, aF, aG, aH, aI, aJ, n, z, t, aK int32
	var aL, aM, A, aN, aO, aP, aQ, B, u, aR, aS, aT, C, aU, D, v int32
	var aV, aW, aX, aY, E, aZ, a0, a1, a2, F, k, G, a3, a4, H, l int32
	var a5, I, a6, a7, o int32
	var c, a8, a9, J, ba, bb, bc, bd, be, bf, bg, K, L, bh, bi, bj int64
	var bk, N, bl, bm, O, g, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, P, Q, bD, R, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, h, S, bT, bU, T, U int64
	var V, bV, bW, bX, bY, W, X, bZ, Y, b0, b1, b2, b3, b4, Z, i int64
	var aa, ab, b5, ac, b6, b7, b8, b9, ca, ad, ae, af, cb, cc, cd, ce int64
	var j, ag, ah, cf, ai, cg, ch, ci, cj, ck, aj, ak, cl, cm, cn, co int64
	var cp, cq, al, cr, cs, am, an, ct, cu, ao, cv, cw, cx, cy, cz, cA int64
	var ap, cB, cC, cD, cE, cF, cG, aq, cH, cI, cJ, cK, cL int64
	var e, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 float64
	_ = au
	ar = m.G0
	b = ar - 3040
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+976)) < 131073 {
		goto k
	}
	Fn8678(m, b+976)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	au = base.B2i32(p != 72)
	e = float64(0)
s:
	if p != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cM))))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(av)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = e
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if ba != J {
		goto v
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_lt(e, cN) != 0 {
		goto l
	}
w:
	cZ = *(*float64)(unsafe.Add(a, _consts[86]))
	cE = *(*int64)(unsafe.Add(a, _consts[87]))
	H = 2
	Fn9120(m, b+3024, H)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = d + base.I32_trunc_sat_f64_u(c0)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cE)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cZ
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if I != 0 {
		goto x
	}
	a6 = Fn10115(m, 1197272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(a6)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cJ
	Fn9394(m, b+3024, b+544, 6331632, b+528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	o = b + 960
d:
	cK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	m.G0 = b + 3040
	return
a:
	return
t:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	Fn9872(m, b+960, b+592)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto u
l:
	bf = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bg
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r < 6 {
		goto e
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cO) == 0) != 0 {
		goto e
	}
	if r|128 == 195 {
		goto e
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	L = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	Fn9293(m, b+912, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
y:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	O = 4697529495412801536
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	Fn9233(m, b+896, b+480, b+464)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	if p != 72 {
		goto z
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(e)
A:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = base.I32_trunc_sat_f64_u(cP)
	s = d + x
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aB) <= uint32(f) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aC) <= uint32(f) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aD+f<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Q
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
	if base.I32_wrap_i64(Q) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(x)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	bE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	Fn9424(m, b+848, b+352, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
C:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bH != 1 {
		goto o
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bI != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cQ, cR)
D:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	Fn9870(m, b+944, b+304, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if n != 72 {
		goto E
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+944))
	z = base.I32_trunc_sat_f64_u(cS)
	t = d + z
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aL == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aM)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h
j:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bZ
	if base.I32_wrap_i64(X) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(z)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	Fn9424(m, b+3024, b+192, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b2
G:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b4
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if aQ != 0 {
		goto H
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto I
	}
H:
	if n != 72 {
		goto J
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+944))
	B = base.I32_trunc_sat_f64_u(cU)
	u = d + B
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if aR == 0 {
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aS != 0 {
		goto L
	}
K:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = Z
b:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b5
	if base.I32_wrap_i64(ab) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(B)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	Fn9424(m, b+3024, b+48, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b8
M:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ca
	cV = *(*float64)(unsafe.Add(a, uint32(b)+944))
	D = base.I32_trunc_sat_f64_u(cV)
	v = d + D
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aV) < 2 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 < uint32(aW) {
		goto O
	}
N:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ad
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cf
	if base.I32_wrap_i64(ah) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(D)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	Fn9424(m, b+3024, b+32, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ci
P:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ck
q:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cw
	F = 2
	Fn9120(m, b+3024, F)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	cW = *(*float64)(unsafe.Add(a, uint32(b)+848))
	k = d + base.I32_trunc_sat_f64_u(cW)
	cX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cX
	cz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cz)
	cY = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = cY
	cA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(cA)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if G != 0 {
		goto Q
	}
	a3 = Fn10115(m, 1197240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(a3)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	Fn9394(m, b+3024, b+16, 6331560, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	o = b + 848
	goto d
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	ax = Fn10149(m, b+576, b+560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != -1 {
		goto w
	}
	goto l
e:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bk
	goto y
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = P
	goto g
z:
	if p&-129 != 67 {
		goto R
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	Fn9060(m, b+3024, b+416, b+400)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	goto h
m:
	if base.F64_gt(e, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	f = w
	goto A
S:
	w = -1
	goto T
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	Fn9878(m, b+864, b+384, b+368)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
B:
	if g&4398046511104 != 0 {
		y = b + 3024
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
R:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	Fn9878(m, b+3024, b+448, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bC
	goto h
o:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	Fn9558(m, b+3024, b+336, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
	goto D
i:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = W
	goto j
E:
	if n&-129 != 67 {
		goto U
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn9060(m, b+928, b+224, b+208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
F:
	if h&4398046511104 != 0 {
		A = b + 3024
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
U:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	bV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	Fn9878(m, b+3024, b+256, b+240)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	goto p
I:
	e = base.F64_add(e, float64(1))
	goto s
r:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	if n&-129 != 67 {
		goto V
	}
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	cr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn9060(m, b+880, b+80, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto q
W:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9878(m, b+3024, b+176, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = co
	goto r
O:
	aY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+aY)+8))
	if j != 0 {
		goto X
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ag
	goto c
J:
	if n&-129 != 67 {
		goto W
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	cb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9060(m, b+3024, b+144, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ce
	goto r
L:
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aT)))
	if i == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aa
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aa
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		C = b + 3024
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
X:
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		E = b + 3024
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
V:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = an
	ct = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn9878(m, b+880, b+112, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto q
Q:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(G)
	o = b + 848
	goto d
x:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(I)
	o = b + 960
	goto d
}
