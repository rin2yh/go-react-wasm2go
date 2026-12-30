package p31

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p30"
	"math"
	"unsafe"
)

func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, a5, a6, a7, a8, a9, ba, aa, bb, bc, ab, ac, bd, be, bf, bg int64
	var i, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, ad, ae, bx, af, by, bz, bA, bB, bC, j, bD, D, ag, bE, bF int64
	var E, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, ah, k, b0, F, ai, b1, b2, G, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, aj, cn, co, ak, l, al, am, cp, cq, cr, cs, ct, cu, H, cv int64
	var cw, cx, cy, cz, cA, cB, cC, an, cD, cE, I, v, ao, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, ap, aq, w, ar, as, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, at, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, au int64
	var dc, b, g, e, x, dd, av, y, de, q, aw, df, dg, ax, dh, ay int32
	var az, di, dj, aA, dk, dl, dm, dn, J, aB, n, aC, K, do, dp, dq int32
	var aD, dr, ds, dt, du, L, aE, o, aF, N, dv, dw, dx, aG, dy, dz int32
	var dA, dB, O, aH, p, aI, P, dC, dD, dE, aJ, dF, dG, dH, dI, aK int32
	var r, dJ, dK, d, aL, Q, dL, dM, dN, aM, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, R, dW, S, z, dX, u, aN, dY, dZ, d0, d1, d2, aO, d3 int32
	var aP, aQ, T, A, d4, d5, d6, d7, B, d8, d9, C, aR, aS, aT, h int32
	var ea, eb, aU, ec, ed, ee, ef, eg, eh int32
	var U, V, W, f, aV, aW, aX, aY, aZ, s, ei, a0, ej, X, a1, t float64
	var ek, a2, el, Y, em, en, a3, a4, eo, ep, eq, er, es, et, eu, ev float64
	var Z float64
	c = 0
	dc = m.G0
	b = dc - 1168
	m.G0 = b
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	U = *(*float64)(unsafe.Add(a, uint32(e)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	av = g + dd
	V = *(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(x) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = U
	if y != 1 {
		goto B
	}
	if x&255 != 1 {
		goto b
	}
	if base.F64_eq(V, U) != 0 {
		goto f
	}
b:
	W = base.F64_convert_i32_u(l1)
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	f = float64(0)
C:
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	aV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aV
	if aa != 72 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aV))))
	aX = base.F64_convert_i32_u(dk)
E:
	if base.F64_lt(f, aX) != 0 {
		goto n
	}
g:
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eh == 0 {
		goto F
	}
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
G:
	m.G0 = b + 1168
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = g + q
	df = 7
	*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[2]))) = uint8(df)
	*(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[1]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(q)
	dg = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	if ax == dg {
		goto o
	}
	if uint32(q) < uint32(ax) {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = int32(uint32(q) >> 5)
	az = dh + ay&134217472 + ay&224
	a9 = *(*int64)(unsafe.Add(a, uint32(az)))
	ba = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(ba^-1) == 0 {
		goto o
	}
H:
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(q)>>9)))) = uint8(dj)
o:
	goto b
B:
	if y&127 != 67 {
		goto I
	}
	if x&127 == 67 {
		goto J
	}
I:
	if y != x&255 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(U) {
		goto f
	}
	goto b
J:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	de = Fn2594(m, b+768, b+752)
	a = m.M
	if de == 0 {
		goto b
	}
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = f
	aY = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aY
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(J)
	if J != 72 {
		goto K
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	n = base.I32_trunc_sat_f64_u(f)
L:
	if 2147483646 < uint32(n) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto q
	}
	aC = base.I32_trunc_sat_f64_u(aY)
	K = g + aC
	do = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(do) <= uint32(n) {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dp) <= uint32(n) {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+dq+n<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bx
	if base.I32_wrap_i64(ae) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aC)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	by = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	Fn1583(m, b+1040, b+592, n)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
N:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bA
j:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bC
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	s = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(L)
	if L != 72 {
		goto O
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto r
	}
	o = base.I32_trunc_sat_f64_u(s)
P:
	if 2147483646 < uint32(o) {
		goto s
	}
	if base.F64_ne(s, base.F64_convert_i32_u(o)) != 0 {
		goto s
	}
	aF = base.I32_trunc_sat_f64_u(aZ)
	N = g + aF
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(dv) <= uint32(o) {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dw) <= uint32(o) {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+dx+o<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	X = base.F64_reinterpret_i64(j)
	E = 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = X
k:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bZ
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ah
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = f
	t = base.F64_add(f, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(O)
	if O != 72 {
		goto R
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto u
	}
	p = base.I32_trunc_sat_f64_u(t)
S:
	if 2147483646 < uint32(p) {
		goto v
	}
	if base.F64_ne(t, base.F64_convert_i32_u(p)) != 0 {
		goto v
	}
	aI = base.I32_trunc_sat_f64_u(a1)
	P = g + aI
	dC = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dC) <= uint32(p) {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dD) <= uint32(p) {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+dE+p<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	Y = base.F64_reinterpret_i64(k)
	G = 1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Y
l:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cm
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	aK = base.I32_wrap_i64(aj)
	if aK == 6 {
		goto x
	}
	if aK != 33 {
		goto U
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	r = b + 880
	dJ = 0
	dK = m.G0
	d = dK - 48
	m.G0 = d
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	em = *(*float64)(unsafe.Add(a, uint32(b+352)))
	Q = aL + base.I32_trunc_sat_f64_u(em)
	dL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dL == dJ {
		goto V
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if dM != 0 {
		goto W
	}
V:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
e:
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	cp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cp
	aM = base.I32_wrap_i64(am)
	if aM == 33 {
		goto X
	}
	if aM != 6 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665034322607079424
y:
	m.G0 = d + 48
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	dO = Fn2593(m, b+336, 7560, 8)
	a = m.M
	if dO != 0 {
		goto x
	}
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = W
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cu
	H = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = H
	if 1 < uint64(H+-1) {
		goto Z
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto m
	}
z:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	Fn753(m, b+864, dQ, b)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if dS != 7 {
		goto g
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(eo) != 0 {
		goto g
	}
	Z = f
A:
	f = base.F64_add(Z, float64(3))
	goto C
aa:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	dm = Fn2606(m, b+720, b+704)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != -1 {
		goto g
	}
	goto n
D:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	Fn1690(m, b+1152, b+736)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aW
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	if ab != ac {
		goto aa
	}
	aX = aW
	goto E
a:
	return
h:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ad
	goto i
K:
	if J&127 != 67 {
		goto ab
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	Fn1086(m, b+1152, b+656, b+640)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bq
	goto j
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ac
	}
	aB = 0
ad:
	n = aB
	goto L
ac:
	aB = -1
	goto ad
q:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	Fn1683(m, b+1056, b+624, b+608)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto j
M:
	if i&4398046511104 != 0 {
		aD = b + 1152
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
ab:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bu
	Fn1683(m, b+1152, b+688, b+672)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bw
	goto j
O:
	if L&127 != 67 {
		goto ae
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn1086(m, b+1152, b+544, b+528)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bR
	goto k
r:
	if base.F64_gt(s, float64(0)) != 0 {
		goto af
	}
	aE = 0
ag:
	o = aE
	goto P
af:
	aE = -1
	goto ag
s:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	Fn1683(m, b+1152, b+512, b+496)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bL
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aF)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	Fn1583(m, b+1152, b+480, o)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	X = ej
	E = bF
	goto t
Q:
	if j&4398046511104 == 0 {
		goto ah
	}
	aG = b + 1152
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a0 = ei
	D = bD
ai:
	if base.I32_wrap_i64(D) != 0 {
		X = a0
		E = D
		goto t
	}
	goto c
ah:
	a0 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	D = int64(uint64(j)>>43) & 255
	goto ai
ae:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	Fn1683(m, b+1152, b+576, b+560)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bX
	goto k
R:
	if O&127 != 67 {
		goto aj
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	Fn1086(m, b+1152, b+432, b+416)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	goto l
u:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ak
	}
	aH = 0
al:
	p = aH
	goto S
ak:
	aH = -1
	goto al
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b6
	Fn1683(m, b+1152, b+400, b+384)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b8
	goto l
d:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aI)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	Fn1583(m, b+1152, b+368, p)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	el = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	Y = el
	G = b2
	goto w
T:
	if k&4398046511104 == 0 {
		goto am
	}
	aJ = b + 1152
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a2 = ek
	F = b0
an:
	if base.I32_wrap_i64(F) != 0 {
		Y = a2
		G = F
		goto w
	}
	goto d
am:
	a2 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	F = int64(uint64(k)>>43) & 255
	goto an
aj:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ci
	Fn1683(m, b+1152, b+464, b+448)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ck
	goto l
x:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	Fn154(m, b+992, dT, b+320)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if dV != 7 {
		goto ao
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(ep) == 0 {
		Z = f
		goto A
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = W
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = an
	eq = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eq
	if an != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = f
	R = Fn2481(m, aA, 72)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	S = g + R
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	z = Fn2481(m, aA, 72)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	u = g + z
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z + 16
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	Fn2575(m, z, aN, b+224)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	I = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	cK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	Fn1234(m, b+1152, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cM
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = W
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cU
	es = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	Fn2612(m, b+976, b+128, 73904, 1188512)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cX
	et = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aO = b + 944
	d3 = 4
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[8]))))
	T = aP * 12
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	if uint32(d4) <= uint32(A) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9]))) = A + aQ
	d5 = *(*int32)(unsafe.Add(a, _consts[11]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(A)>>4)))) = uint8(d6)
	B = A
as:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_convert_i32_u(B)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = d9 + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aR = B + 16
	aS = 2147483647
	if uint32(aR) < uint32(aS) {
		goto at
	}
	aT = aS
au:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aT
	eu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	h = g + base.I32_trunc_sat_f64_u(eu)
	cY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cY)
	ea = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = es
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ev = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = ev
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = et
	eb = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(eb)
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if aU != 0 {
		goto av
	}
	ec = Fn2581(m, 97064)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ec)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	Fn1456(m, b+1152, b+112, 1062872, b+96)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	Fn158(m, b+1152, ef, b+80, b+64, b+48, b+32)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Z = base.F64_add(f, float64(-3))
	goto A
W:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(aL+dN)))
	if l == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = al
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = al
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn2482(m, d+32, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
Y:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665051914793123840
	goto y
X:
	cq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cr
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	en = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(en))
	goto y
m:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cy
	goto z
Z:
	if H == 0 {
		goto m
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	dP = Fn2487(m, b+16)
	a = m.M
	if dP != 0 {
		goto z
	}
	goto m
ap:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	Fn2612(m, b+1152, b+304, 112200, 1471256)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	er = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = er
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	as = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	Fn1689(m, b+1152, b+288, b+272, b+256, b+240)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cS
	goto aq
ar:
	d7 = Fn2503(m, aQ, 7)
	a = m.M
	B = d7
	goto as
at:
	aT = aR
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aU)
	goto aw
F:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto G
}
func Fn263(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, aP, aQ, aR, aS, aT, aU, aV, V, W, X, aW, aX, aY, aZ, a0 int64
	var a1, E, a2, Y, a3, a4, a5, a6, a7, a8, a9, Z, ba, bb, bc, bd int64
	var h, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, aa, ab, bw, ac, bx, by, bz, bA, bB, i, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ad, F, bP, ae, bQ, bR int64
	var af, x, ag, bS, bT, bU, bV, bW, bX, ah, bY, bZ, b0, b1, j, b2 int64
	var G, ai, b3, b4, y, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, z, co, cp, cq, k, cr, H, aj int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, v, cG int64
	var cH, cI, cJ, I, cK, cL, cM, cN, cO, A, cP, cQ, J int64
	var cR, a, f, e, K, cS, r, cT, cU, cV, cW, cX, cY, cZ, ak, L int32
	var al, s, B, am, c0, c1, an, l, c2, c3, c4, ao, c5, c6, c7, c8 int32
	var ap, n, c9, da, db, aq, dc, dd, de, df, ar, as, dg, dh, at, au int32
	var di, av, aw, o, dj, dk, dl, ax, dm, dn, do, dp, dq, ay, az, p int32
	var aA, N, dr, ds, dt, aB, du, dv, dw, dx, aC, aD, dy, dz, dA, aE int32
	var dB, aF, aG, dC, dD int32
	var O, aH, dE, C, P, dF, dG, dH, dI, dJ, dK, aI, dL, d, dM, dN float64
	var D, aJ, dO, aK, dP, aL, g, dQ, t, dR, aM, dS, Q, R, dT, u float64
	var dU, dV, aN, dW, w, S, q, aO, T, U float64
	c = 0
	cR = m.G0
	a = cR - 1008
	m.G0 = a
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
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	e = f + l1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1056)))
	O = *(*float64)(unsafe.Add(b, uint32(e)+1048))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto E
	}
	aH = float64(0)
	if base.F64_gt(O, aH)|base.F64_lt(O, aH) == 1 {
		goto o
	}
p:
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	P = *(*float64)(unsafe.Add(b, uint32(e)+1064))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = P
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1072)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = base.I64_extend_i32_u(r)
	if r != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	cT = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(cT)
G:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	dF = *(*float64)(unsafe.Add(b, uint32(e)+1080))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = dF
	V = 4661551069770285056
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = W
	X = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1088)))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = W
	aW = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aW
	Fn1090(m, a+992, a+704, a+688)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1088)))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aX
	dH = *(*float64)(unsafe.Add(b, uint32(e)+1080))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = dH
	if base.F64_eq(dG, float64(0)) != 0 {
		goto H
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aZ
	Fn2612(m, a+992, a+656, 4392, 1173680)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
I:
	E = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dI = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a2
	Y = E & 4294967295
	if Y != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+880))
	cY = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dJ))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(cY)
K:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 0
	dK = *(*float64)(unsafe.Add(b, uint32(a)+880))
	ak = base.I32_trunc_sat_f64_u(dK)
	L = f + ak
	al = base.I32_trunc_sat_f64_u(P)
	s = f + al
	aI = base.F64_convert_i32_u(al)
	dL = *(*float64)(unsafe.Add(b, uint32(a)+896))
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	B = base.I32_wrap_i64(Y)
	am = 67
	d = float64(0)
L:
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Z
	if a9 != Z {
		goto M
	}
	if base.F64_lt(d, dL) != 0 {
		goto q
	}
b:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if ah == 1 {
		at = a + 896
		goto N
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bZ
	Fn1001(m, a+992, a+336)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	at = a + 992
N:
	dP = *(*float64)(unsafe.Add(b, uint32(at)))
	aL = base.F64_sub(dP, d)
	if base.F64_ge(aL, float64(1)) != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
P:
	aO = float64(0)
	I = 0
Q:
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = I
	cK = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	cO = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = cO
	Fn1709(m, a+992, a+32, a+16, a)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+992))
	A = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*uint8)(unsafe.Add(b, uint32(e)+1056)) = uint8(A)
	*(*float64)(unsafe.Add(b, uint32(e)+1048)) = T
	if uint32(base.I32_wrap_i64(A)) < 3 {
		U = T
		J = A
		goto r
	}
	dA = 0
	aE = *(*int32)(unsafe.Add(b, _consts[4]))
	if aE == dA {
		goto s
	}
	if uint32(l1) < uint32(aE) {
		goto R
	}
	dB = *(*int32)(unsafe.Add(b, _consts[5]))
	aF = int32(uint32(l1) >> 5)
	aG = dB + aF&134217472 + aF&224
	cP = *(*int64)(unsafe.Add(b, uint32(aG)))
	cQ = *(*int64)(unsafe.Add(b, uint32(aG)+16))
	if cP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cQ^-1) == 0 {
		goto s
	}
R:
	dC = *(*int32)(unsafe.Add(b, _consts[6]))
	dD = 1
	*(*uint8)(unsafe.Add(b, uint32(dC+int32(uint32(l1)>>9)))) = uint8(dD)
s:
	U = T
	J = A
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
	*(*float64)(unsafe.Add(b, uint32(l0))) = U
	m.G0 = a + 1008
	return
o:
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1056)))
	dE = *(*float64)(unsafe.Add(b, uint32(e)+1048))
	U = dE
	J = aR
	goto r
E:
	if K&255 == 0 {
		goto p
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aQ
	cS = Fn2487(m, a+736)
	b = m.M
	if cS == 0 {
		goto p
	}
	goto o
F:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aT
	Fn1690(m, a+960, a+720)
	b = m.M
	cU = m.ExcPending
	if cU == 0 {
		goto G
	}
a:
	return
H:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a1
	Fn2612(m, a+992, a+672, 92872, 1173752)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto I
J:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a4
	Fn1690(m, a+992, a+640)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a6
	goto K
q:
	if r != 72 {
		goto S
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	l = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(l) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto u
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(c2) <= uint32(l) {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(c3) <= uint32(l) {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	h = *(*int64)(unsafe.Add(b, uint32(f+c4+l<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h
i:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ab
	bw = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bw
	if base.I32_wrap_i64(ab) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = aI
	ac = 72
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ac
	bx = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bx
	Fn1583(m, a+944, a+496, l)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
V:
	by = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bz
j:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bB
	if B != 72 {
		goto W
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	n = base.I32_trunc_sat_f64_u(d)
X:
	if 2147483646 < uint32(n) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(n)) != 0 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(c9) <= uint32(n) {
		goto k
	}
	da = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(da) <= uint32(n) {
		goto k
	}
	db = *(*int32)(unsafe.Add(b, uint32(L)+4))
	i = *(*int64)(unsafe.Add(b, uint32(f+db+n<<3)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = i
l:
	F = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = F
	bP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bP
	if base.I32_wrap_i64(F) != 0 {
		af = F
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(ak)
	ae = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ae
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bQ
	Fn1583(m, a+864, a+384, n)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+872))
	af = bR
Z:
	dN = *(*float64)(unsafe.Add(b, uint32(a)+864))
	x = af
	D = dN
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = D
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ag = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if ag != 1 {
		goto ab
	}
	if x != 1 {
		goto b
	}
	if base.F64_ne(aJ, D) != 0 {
		goto b
	}
x:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bX
	dO = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aK = base.F64_add(dO, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = aK
	d = aK
	goto L
M:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bd
	c0 = Fn2606(m, a+624, a+608)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != -1 {
		goto b
	}
	goto q
h:
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aa
	goto i
S:
	if r&127 != am {
		goto ac
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bn
	Fn1086(m, a+992, a+560, a+544)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bp
	goto j
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ad
	}
	an = 0
ae:
	l = an
	goto T
ad:
	an = -1
	goto ae
u:
	be = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bh
	Fn1683(m, a+992, a+528, a+512)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bj
	goto j
U:
	if h&4398046511104 != 0 {
		ao = a + 992
		*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
ac:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bt
	Fn1683(m, a+992, a+592, a+576)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bv
	goto j
k:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ad
	goto l
m:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dM = *(*float64)(unsafe.Add(b, uint32(a)+992))
	x = bO
	D = dM
	goto aa
W:
	if B&-129 != am {
		goto af
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bJ
	Fn1086(m, a+992, a+448, a+432)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto m
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ag
	}
	ap = 0
ah:
	n = ap
	goto X
ag:
	ap = -1
	goto ah
w:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bF
	Fn1683(m, a+992, a+416, a+400)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto m
Y:
	if i&4398046511104 != 0 {
		aq = a + 992
		*(*int64)(unsafe.Add(b, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
af:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bN
	Fn1683(m, a+992, a+480, a+464)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto m
ab:
	ar = base.I32_wrap_i64(x)
	as = base.I32_wrap_i64(ag)
	if as&-129 != 67 {
		goto ai
	}
	if ar&-129 == 67 {
		goto aj
	}
ai:
	if as != ar {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aJ) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto x
aj:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bV
	dg = Fn2594(m, a+368, a+352)
	b = m.M
	if dg == 0 {
		goto b
	}
	goto x
ak:
	aO = base.F64_sub(float64(1), q)
	I = 1
	goto Q
O:
	au = 67
	g = float64(1)
al:
	if ah == 1 {
		av = a + 896
		goto am
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b1
	Fn1001(m, a+992, a+320)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	av = a + 992
am:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	dQ = *(*float64)(unsafe.Add(b, uint32(av)))
	t = base.F64_sub(dQ, g)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = t
	if r != 72 {
		goto an
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto y
	}
	o = base.I32_trunc_sat_f64_u(t)
ao:
	if 2147483646 < uint32(o) {
		goto z
	}
	if base.F64_ne(t, base.F64_convert_i32_u(o)) != 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(dj) <= uint32(o) {
		goto d
	}
	dk = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(dk) <= uint32(o) {
		goto d
	}
	dl = *(*int32)(unsafe.Add(b, uint32(s)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+dl+o<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto ap
	}
	y = 1
	Q = base.F64_reinterpret_i64(j)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = Q
	z = y
aq:
	R = *(*float64)(unsafe.Add(b, uint32(a)+944))
	co = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if co == 1 {
		ay = a + 848
		goto ar
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cq
	Fn1001(m, a+992, a+192)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ay = a + 992
ar:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	dT = *(*float64)(unsafe.Add(b, uint32(ay)))
	u = base.F64_sub(dT, g)
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = u
	if B != 72 {
		goto as
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto B
	}
	p = base.I32_trunc_sat_f64_u(u)
at:
	if 2147483646 < uint32(p) {
		goto C
	}
	if base.F64_ne(u, base.F64_convert_i32_u(p)) != 0 {
		goto C
	}
	dU = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aA = base.I32_trunc_sat_f64_u(dU)
	N = f + aA
	dr = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(dr) <= uint32(p) {
		goto e
	}
	ds = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(ds) <= uint32(p) {
		goto e
	}
	dt = *(*int32)(unsafe.Add(b, uint32(N)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+dt+p<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	w = base.F64_reinterpret_i64(k)
	v = 1
D:
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	if z != 1 {
		goto av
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
		goto ak
	}
	goto P
n:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+952))
	z = cn
	goto aq
an:
	if r&127 != au {
		goto aw
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ce
	Fn1086(m, a+992, a+272, a+256)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cg
	goto n
y:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ax
	}
	aw = 0
ay:
	o = aw
	goto ao
ax:
	aw = -1
	goto ay
z:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b8
	Fn1683(m, a+992, a+240, a+224)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ca
	goto n
d:
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = aI
	ai = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ai
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b3
	Fn1583(m, a+992, a+208, o)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dS = *(*float64)(unsafe.Add(b, uint32(a)+992))
	y = b4
	Q = dS
	goto A
ap:
	if j&4398046511104 == 0 {
		goto az
	}
	ax = a + 992
	*(*int64)(unsafe.Add(b, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dR = *(*float64)(unsafe.Add(b, uint32(a)+992))
	G = b2
	aM = dR
aA:
	if base.I32_wrap_i64(G) != 0 {
		y = G
		Q = aM
		goto A
	}
	goto d
az:
	G = int64(uint64(j)>>43) & 255
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto aA
aw:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ck
	Fn1683(m, a+992, a+304, a+288)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cm
	goto n
g:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dW = *(*float64)(unsafe.Add(b, uint32(a)+992))
	w = dW
	v = cF
	goto D
as:
	if B&-129 != au {
		goto aB
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cA
	Fn1086(m, a+992, a+144, a+128)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto g
B:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aC
	}
	az = 0
aD:
	p = az
	goto at
aC:
	az = -1
	goto aD
C:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cw
	Fn1683(m, a+992, a+112, a+96)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(aA)
	aj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	cs = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cs
	Fn1583(m, a+992, a+80, p)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto g
au:
	if k&4398046511104 == 0 {
		goto aE
	}
	aB = a + 992
	*(*int64)(unsafe.Add(b, uint32(aB)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	dV = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aN = dV
	H = cr
aF:
	if base.I32_wrap_i64(H) != 0 {
		w = aN
		v = H
		goto D
	}
	goto e
aE:
	aN = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	H = int64(uint64(k)>>43) & 255
	goto aF
aB:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cE
	Fn1683(m, a+992, a+176, a+160)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto g
f:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = g
	S = base.F64_add(g, float64(1))
	if base.F64_le(S, aL) != 0 {
		g = S
		goto al
	}
	q = S
	goto c
av:
	aC = base.I32_wrap_i64(v)
	aD = base.I32_wrap_i64(z)
	if aD&-129 != 67 {
		goto aG
	}
	if aC&-129 == 67 {
		goto aH
	}
aG:
	if aD != aC {
		q = g
		goto c
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(w) {
		goto f
	}
	q = g
	goto c
aH:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cJ
	dy = Fn2594(m, a+64, a+48)
	b = m.M
	if dy == 0 {
		q = g
		goto c
	}
	goto f
	goto f
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, ah, bR, bS, bT, ai, n, aj, ak, bU, bV, bW, bX, bY, al, am int64
	var bZ, b0, b1, b2, an, o, ao, ap, b3, b4, b5, b6, b7, aq, ar, as int64
	var at, au, av, aw, b8, b9, ax, p, ay, az, ca, cb, cc, cd, ce, aA int64
	var cf, cg, ch, ci, cj, ck, cl, k, aB, cm, cn, co, cp, cq, l, aC int64
	var cr, cs, ct, aD, aE, aF, cu, cv, cw, cx, cy, aG, q, aH, aI, aJ int64
	var aK, cz, cA, cB, cC, cD, cE, cF, cG, aL, aM, aN, aO, cH, K, aP int64
	var aQ, cI, cJ, aR, aS, aT, aU, L, N, cK, cL, cM, cN, aV, cO, cP int64
	var cQ, cR, aW, cS, cT, aX, cU, cV, cW, aY, r, aZ, a0, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, a1, s, a2, a3, c8, c9, da, db int64
	var dc, dd, de, O, P, a4, a5, a6, df, dg, dh, di, dj, dk, dl, a7 int64
	var dm, dn, a8, a9, Q, R, do, dp, dq, dr, ds, dt, ba int64
	var du, b, dv, dw, dx, bb, t, dy, dz, c, bc, S, dA, dB, dC, bd int32
	var dD, dE, dF, be, u, dG, dH, d, bf, T, dI, dJ, dK, bg, dL, dM int32
	var dN, U, v, dO, dP, e, bh, V, dQ, dR, dS, bi, dT, dU, dV, bj int32
	var dW, A, dX, B, bk, dY, dZ, bl, d0, C, d1, D, bm, d2, d3, W int32
	var bn, d4, bo, bp, X, E, d5, d6, d7, d8, F, d9, ea, G, bq, br int32
	var bs, bt, j, eb, ec, bu, ed, ee, ef, y, Y, eg, i, bv, eh, bw int32
	var Z, ei, ej, ek, el, em, en, eo, bx, ep, by, bz, aa, H, eq, er int32
	var es, et, I, eu, ev, J, bA, bB, bC, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, ab, w, eG, eH, f, bD, ac, eI, eJ, eK, bE, eL, eM int32
	var eN, bF, x, eO, eP, g, bG, ad, eQ, eR, eS, bH, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, bI, ae, e7, e8, af, bJ, bK, z, e9, fa, bL, bM float64
	var bN, bO, fb, fc, ag, fd, fe, bP, bQ, ff float64
	h = 0
	du = m.G0
	b = du - 1408
	m.G0 = b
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
	dv = Fn1360(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(dv)
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bR
	Fn2612(m, b+1376, b+896, 67944, 1052720)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch bb {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 33:
		goto E
	case 67:
		goto n
	default:
	}
	if bb == 195 {
		goto n
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665051914793123840
b:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	dD = Fn2593(m, b+864, 7576, 6)
	a = m.M
	if dD == 0 {
		goto o
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = al
	am = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	Fn1510(m, b+1344, b+848, -199021106)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b0
	Fn2612(m, b+1328, b+832, 67992, 1076120)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if be != 33 {
		goto F
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b2
	u = b + 1184
	dG = 0
	dH = m.G0
	d = dH - 48
	m.G0 = d
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = *(*float64)(unsafe.Add(a, uint32(b+816)))
	T = bf + base.I32_trunc_sat_f64_u(e5)
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if dI == dG {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dJ != 0 {
		goto H
	}
G:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = an
d:
	ap = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b3
	bg = base.I32_wrap_i64(ap)
	if bg == 33 {
		goto I
	}
	if bg != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665034322607079424
p:
	m.G0 = d + 48
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b7
	dL = Fn2593(m, b+800, 7560, 8)
	a = m.M
	ae = base.F64_convert_i32_s(dL)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ae
	if base.F64_eq(ae, float64(0)) != 0 {
		goto o
	}
	aq = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	Fn1510(m, b+1168, b+784, -199021106)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	Fn2612(m, b+1168, b+768, 67992, 1076192)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	U = base.I32_wrap_i64(aw)
	if U != 33 {
		goto L
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b9
	v = b + 1136
	dO = 0
	dP = m.G0
	e = dP - 48
	m.G0 = e
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b+752)))
	V = bh + base.I32_trunc_sat_f64_u(e7)
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if dQ == dO {
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dR != 0 {
		goto N
	}
M:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
e:
	az = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	ca = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	bi = base.I32_wrap_i64(az)
	if bi == 33 {
		goto O
	}
	if bi != 6 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665034322607079424
q:
	m.G0 = e + 48
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	dT = Fn2593(m, b+736, 7576, 6)
	a = m.M
	af = base.F64_convert_i32_s(dT)
Q:
	aA = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = af
	bJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(af, float64(0)) != 0 {
		goto k
	}
	if aA != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto k
	}
R:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	Fn2612(m, b+1168, b+720, 344, 1076264)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ch&4294967167 != 67 {
		goto k
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	Fn2612(m, b+1264, b+704, 344, 1076336)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	A = Fn2481(m, dW, 72)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	B = bj + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	Fn2575(m, A, bk, b+688)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(A)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = co
	Fn1066(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	W = bj
S:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bK
	bn = b + 1248
	d4 = 4
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[8]))))
	X = bo * 12
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	d5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	if uint32(d5) <= uint32(E) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9]))) = E + bp
	d6 = *(*int32)(unsafe.Add(a, _consts[11]))
	d7 = 7
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(E)>>4)))) = uint8(d7)
	F = E
U:
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bn))) = base.F64_convert_i32_u(F)
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ea + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(d4)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(d9)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	bq = F + 16
	br = 2147483647
	if uint32(bq) < uint32(br) {
		goto V
	}
	bs = br
W:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bs
	z = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bt = base.I32_trunc_sat_f64_u(z)
	j = W + bt
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(aD)
	eb = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(eb)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(aA)
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aE
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bK
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = bJ
	ec = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ec)
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	if bu != 0 {
		goto X
	}
	ed = Fn2581(m, 68056)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ed)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	Fn1456(m, b+1168, b+528, 1052792, b+512)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
Y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cy
	y = b + 1008
	Y = b + 496
	eg = m.G0
	i = eg - 48
	m.G0 = i
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if bv == 6 {
		goto Z
	}
	if bv != 33 {
		goto aa
	}
	eh = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = *(*float64)(unsafe.Add(a, uint32(Y)))
	Z = bw + base.I32_trunc_sat_f64_u(e9)
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ei == eh {
		goto ab
	}
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ej != 0 {
		goto ac
	}
ab:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aG
f:
	aI = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(i))) = aJ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aI
	Fn1221(m, y, i)
	a = m.M
r:
	m.G0 = i + 48
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aK+-1) {
		goto ad
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto s
	}
t:
	Fn2501(m, 42, 68104)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4642648265865560064
	goto b
E:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	t = b + 1360
	dy = 0
	dz = m.G0
	c = dz - 48
	m.G0 = c
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b+880)))
	S = bc + base.I32_trunc_sat_f64_u(e3)
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if dA == dy {
		goto ae
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if dB != 0 {
		goto af
	}
ae:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
g:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	bU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	bd = base.I32_wrap_i64(ak)
	if bd == 33 {
		goto ag
	}
	if bd != 6 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665034322607079424
u:
	m.G0 = c + 48
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679407688361181184
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665034322607079424
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4657900691166068736
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679406588849553408
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658340495817179136
	goto b
af:
	dC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(bc+dC)))
	if n == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
		goto g
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto g
	}
	if n&4398046511104 != 0 {
		Fn2482(m, c+32, n)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665051914793123840
	goto u
ag:
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	e4 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e4))
	goto u
c:
	m.G0 = b + 1408
	return
h:
	dm = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	Fn2612(m, b+1392, b+160, 68208, 1076912)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn2612(m, b+1168, b+144, 68008, 1076984)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Q
	do = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	Fn1682(m, b+1168, b+128, b+112, b+96)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 0 {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto c
o:
	cS = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn2612(m, b+1168, b+272, 68160, 1076552)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cU
	ab = base.I32_wrap_i64(aX)
	if ab != 33 {
		goto aj
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	w = b + 944
	eG = 0
	eH = m.G0
	f = eH - 48
	m.G0 = f
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	fb = *(*float64)(unsafe.Add(a, uint32(b+256)))
	ac = bD + base.I32_trunc_sat_f64_u(fb)
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eI == eG {
		goto ak
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if eJ != 0 {
		goto al
	}
ak:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aY
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0
	cX = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cX
	bE = base.I32_wrap_i64(a0)
	if bE == 33 {
		goto am
	}
	if bE != 6 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665034322607079424
v:
	m.G0 = f + 48
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	eL = Fn2593(m, b+240, 7576, 6)
	a = m.M
	ag = base.F64_convert_i32_s(eL)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ag
	if base.F64_eq(ag, float64(0)) != 0 {
		goto h
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	Fn2612(m, b+1312, b+224, 68160, 1076624)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn2612(m, b+1280, b+208, 68176, 1076696)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bF != 33 {
		goto ap
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	x = b + 928
	eO = 0
	eP = m.G0
	g = eP - 48
	m.G0 = g
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(b+192)))
	ad = bG + base.I32_trunc_sat_f64_u(fd)
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eQ == eO {
		goto aq
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if eR != 0 {
		goto ar
	}
aq:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a1
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a3
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c8
	bH = base.I32_wrap_i64(a3)
	if bH == 33 {
		goto as
	}
	if bH != 6 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665034322607079424
w:
	m.G0 = g + 48
	db = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dc
	eT = Fn2593(m, b+176, 7560, 8)
	a = m.M
	bQ = base.F64_convert_i32_s(eT)
au:
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto h
	}
	dd = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	Fn2612(m, b+1168, b+80, 68160, 1076768)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn2612(m, b+1168, b+64, 68176, 1076840)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ff
	a4 = 4679421982012342272
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	df = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	Fn1689(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eX == 0 {
		goto av
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	goto c
F:
	if be == 6 {
		goto aw
	}
	bI = float64(0)
ax:
	ae = bI
	goto K
H:
	dK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(bf+dK)))
	if o == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ao
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ao
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2482(m, d+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665051914793123840
	goto p
I:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b5
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	e6 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e6))
	goto p
aw:
	bI = float64(1)
	goto ax
L:
	af = base.F64_convert_i32_u(base.B2i32(2 < uint32(U&-5)) & base.B2i32(U&-129 != 67))
	goto Q
N:
	dS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bh+dS)))
	if p == 0 {
		ay = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ay
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ay
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn2482(m, e+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
P:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665051914793123840
	goto q
O:
	cb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cc
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	e8 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e8))
	goto q
k:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	C = Fn2481(m, d0, 72)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	D = bl + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	Fn2575(m, C, bm, b+608)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(C)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cr
	Fn1066(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	W = bl
	goto S
T:
	d8 = Fn2503(m, bp, 7)
	a = m.M
	F = d8
	goto U
V:
	bs = bq
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bu)
	goto Y
Z:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = *(*float64)(unsafe.Add(a, uint32(Y)))
	em = *(*int32)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(fa))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(int32(uint32(en)>>4) & 1)
	goto r
aa:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	goto r
ac:
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bw+ek)))
	if q == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = aH
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = aH
		goto f
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = q
		goto f
	}
	if q&4398046511104 != 0 {
		Fn2482(m, i+32, q)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
s:
	bx = b + 1232
	ep = 4
	by = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[8]))))
	aa = by * 12
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	eq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	if uint32(eq) <= uint32(H) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))) = H + bz
	er = *(*int32)(unsafe.Add(a, _consts[11]))
	es = 7
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(H)>>4)))) = uint8(es)
	I = H
az:
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_convert_i32_u(I)
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	J = ev + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(ep)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eu)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	bA = I + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto aA
	}
	bC = bB
aB:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bC
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	Fn2612(m, b+1216, b+464, 328, 1076408)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	Fn1148(m, b+1168, b+448, b+432)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674286680
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto l
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aC
	}
	aN = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(aN) {
		goto aD
	}
	aO = aN
aE:
	K = aO
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn1718(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	aR = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	Fn1510(m, b+1168, b+368, -199021106)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	Fn2612(m, b+1168, b+352, 68136, 1076480)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn1682(m, b+960, b+336, b+320, b+304)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aV+-1) {
		goto aF
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		goto m
	}
	goto h
ad:
	if aK == 0 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	eo = Fn2487(m, b+480)
	a = m.M
	if eo == 0 {
		goto t
	}
	goto s
ay:
	et = Fn2503(m, bz, 7)
	a = m.M
	I = et
	goto az
aA:
	bC = bA
	goto aB
l:
	K = aL<<43 | base.I64_extend_i32_u(bt) | -2251799813685248
	goto x
aC:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto l
	}
aG:
	cH = Fn2603(m, z)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	K = cH
	goto x
aD:
	aO = 9221120237041090560
	goto aE
m:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eE == 0 {
		goto aH
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto c
aF:
	if aV == 0 {
		goto m
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	eD = Fn2487(m, b+288)
	a = m.M
	if eD != 0 {
		goto h
	}
	goto m
aH:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto c
aj:
	ag = base.F64_convert_i32_u(base.B2i32(2 < uint32(ab&-5)) & base.B2i32(ab&-129 != 67))
	goto ao
al:
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bD+eK)))
	if r == 0 {
		aZ = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = aZ
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aZ
		goto i
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
		goto i
	}
	if r&4398046511104 != 0 {
		Fn2482(m, f+32, r)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
an:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665051914793123840
	goto v
am:
	cY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cZ
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	fc = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fc))
	goto v
ap:
	if bF == 6 {
		goto aI
	}
	bP = float64(0)
aJ:
	bQ = bP
	goto au
ar:
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bG+eS)))
	if s == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = a2
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = a2
		goto j
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = s
		goto j
	}
	if s&4398046511104 != 0 {
		Fn2482(m, g+32, s)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
at:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665051914793123840
	goto w
as:
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = da
	Fn1283(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	fe = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fe))
	goto w
aI:
	bP = float64(1)
	goto aJ
av:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto c
ai:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto c
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var l, bi, b, at, u, v, w, x, y, z, A, B, C, J, K, L int32
	var T, bj, au, av, bk, U, bl, bm, bn, bo, aw, V, W, N, ax, bp int32
	var bq, ay, br, az, bs, aA, aB, X, Y, Z, aa, ab, bt, bu, bv, aC int32
	var aD, bw, bx, ac, aE, aF, aG, by, bz, aH, e, f, g, h, c, i int32
	var j, E, F, O, aI, ad, o, n, aJ, ae, r, s, p, bA, aK, bB int32
	var aL, af, q, aM, ag, t, aN, bC, bD, bE, bF, bG, bH, aO, aP, bI int32
	var bJ, aQ, ah, ai, P, aR, bK, bL, aS, bM, aT, bN, aU, aV, aj, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, ak, bW, bX, bY, bZ, G, H, al, aW int32
	var aX, aY, b0, aZ, b1, b2, a0, a1, am, a2, a3, b3, an, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var D, cj, ck, a4, k, I, a5, ao, a6, a7, ap, a8, a9, ba, cl float64
	var d, cm, cn, bb, co, cp, cq, cr, cs, bc, ct, cu, cv, Q, aq, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, ar, as, cP, cQ, bd, cR, cS, R, cT, cU, cV, cW, cX, cY int64
	var S, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, be, bf, bg, c9, da int64
	var db, dc, dd, bh int64
	_, _, _, _, _, _, _, _, _, _ = bj, bo, bp, bw, bH, bJ, bK, bS, bU, ch
	l = 0
	bi = m.G0
	b = bi - 752
	m.G0 = b
	at = -1
	u = l
	v = l
	w = l
	x = l
	y = l
	D = float64(0)
	z = l
	A = l
	B = l
	C = l
	J = l
	K = l
	L = l
	T = l
l:
	switch at + -1 {
	case 0:
		X = T
		goto e
	case 1:
		goto m
	default:
	}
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
	bj = 0
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	av = au + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = av
	bk = *(*int32)(unsafe.Add(a, _consts[18]))
	if au < bk {
		az = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = C
	U = 1
	bl = J & U
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(bl)
	bm = K & U
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(bm)
	bn = L & U
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(bn)
	bo = 0
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	if aw <= V {
		ax = V
		goto n
	}
	W = V
o:
	if W != 0 {
		goto p
	}
	N = 8
q:
	if N < aw {
		W = N
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = N
	ax = N
n:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = Fn906(m, bq, ax*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[19])) = ay
	if ay != 0 {
		goto r
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	m.G0 = b + 752
	return
s:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = ci + -1
	goto g
b:
	goto s
a:
	b2 = int32(m.ExcTag)
	dd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b2 == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
h:
	ad = aH
	o = u
	n = v
	aJ = aI
i:
	switch ad {
	case 0:
		goto v
	default:
	}
	if aJ != 0 {
		goto w
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	aj = 1
	bO = E & aj
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(bO)
	bP = F & aj
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(bP)
	bQ = O & aj
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(bQ)
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn1693(m, b+400, b+72, b+56)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = bT + -1
	G = o
	H = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	al = 1
	aW = E & al
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(aW)
	aX = F & al
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aX)
	aY = O & al
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(aY)
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	Fn2612(m, b+368, b+40, 4208, 1190888)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	ba = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bg = *(*int64)(unsafe.Add(a, uint32(g)))
	if bg != 1 {
		goto x
	}
	if (E|base.F64_ne(ba, k))&1 != 0 {
		goto c
	}
	goto b
m:
	aH = 1
	e = w
	f = x
	g = y
	k = D
	h = z
	c = A
	i = B
	j = C
	E = J
	F = K
	O = L
	aI = T
	goto h
e:
	if X != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = C
	Y = 1
	Z = J & Y
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(Z)
	aa = K & Y
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aa)
	ab = L & Y
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(ab)
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	Fn2612(m, b+656, b+264, 87960, 1190384)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = co
	if base.I32_wrap_i64(bb) != 7 {
		goto z
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(ab)
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	Fn2612(m, b+624, b+248, 88976, 1190456)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cs
B:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bc
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ct
	if base.I32_wrap_i64(bc) != 7 {
		goto C
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		goto b
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(ab)
	cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	Fn2612(m, b+528, b+232, 4208, 1190528)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	aC = base.I32_wrap_i64(Q)
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aD = b + 664
	aH = 0
	e = base.I32_trunc_sat_f64_u(a4)
	f = aC
	g = aD
	k = a4
	h = b + 568
	c = b + 632
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
	j = aD
	E = base.B2i32(Q != 1)
	F = base.B2i32(aC&-129 == 67)
	O = base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18))
	aI = X
	goto h
f:
	bs = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = bs + az*164 + -164
	aB = b + 348
	if aB == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	X = 0
	goto e
r:
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	az = br
	goto f
p:
	N = W << 1
	goto q
D:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = bx + -1
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = B
	cw = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	ac = 1
	aE = J & ac
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(aE)
	aF = K & ac
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aF)
	aG = L & ac
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = C
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	Fn2612(m, b+624, b+328, 4488, 1190960)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(aG)
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	Fn711(m, b+352, l1, b+312, b+296, b+280)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto g
A:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	ae = 1
	r = E & ae
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	s = F & ae
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	p = O & ae
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	cG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	Fn2612(m, b+512, b+216, 87784, 1190600)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(j)))
	if cK == 1 {
		aL = b + 656
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	aK = b + 496
	cL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	Fn1001(m, aK, b+200)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aL = aK
E:
	I = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	q = o
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
G:
	if p == 0 {
		goto H
	}
	t = n
	aN = i
I:
	if base.F64_ne(l2, base.F64_convert_i32_s(aN&aM)) != 0 {
		G = q
		H = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	cN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	Fn2612(m, b+480, b+184, 88912, 1190672)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn2612(m, b+464, b+168, 89088, 1190744)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cQ
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	if base.I32_wrap_i64(bd) != 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		G = q
		H = t
		goto d
	}
J:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cS
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	Fn2501(m, 42, 67560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		af = 0
		goto L
	}
	a5 = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), a5)), I)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto M
	}
	a6 = ao
N:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
L:
	q = af
	aM = af
	goto G
M:
	a6 = base.F64_add(ao, a5)
	goto N
H:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		ag = 0
		goto O
	}
	a7 = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), a7)), l2)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto P
	}
	a8 = ap
Q:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
O:
	t = ag
	aN = ag
	goto I
P:
	a8 = base.F64_add(ap, a7)
	goto Q
K:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn1531(m, b+448, b+152, 89088, b+136, 1190816, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	*(*int64)(unsafe.Add(a, uint32(h))) = bd
	bH = 0
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = aO + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a9
	bI = *(*int32)(unsafe.Add(a, _consts[18]))
	if aO < bI {
		aT = aP
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(p)
	bJ = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	if aQ <= ah {
		aR = ah
		goto R
	}
	ai = ah
S:
	if ai != 0 {
		goto T
	}
	P = 8
U:
	if P < aQ {
		ai = P
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = P
	aR = P
R:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[19]))
	aS = Fn906(m, bL, aR*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[19])) = aS
	if aS != 0 {
		goto V
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bN = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = bN + aT*164 + -164
	aV = b + 348
	if aV == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	ad = 1
	o = q
	n = t
	aJ = 0
	goto i
V:
	bM = *(*int32)(unsafe.Add(a, _consts[17]))
	aT = bM
	goto j
T:
	P = ai << 1
	goto U
W:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = bV + -1
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	ak = 1
	bW = E & ak
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(bW)
	bX = F & ak
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(bX)
	bY = O & ak
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(bY)
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	Fn711(m, b+384, l1, b+120, b+104, b+88)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	G = o
	H = n
	goto d
c:
	ad = 0
	o = G
	n = H
	goto i
x:
	aZ = base.I32_wrap_i64(bg)
	if base.B2i32(aZ&-129 == 67)&F != 0 {
		goto X
	}
	if aZ != f {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ba) != e {
		goto c
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+703)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(b)+747)) = uint8(aY)
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	b1 = Fn2594(m, b+24, b+8)
	a = m.M
	if b1 != 0 {
		goto b
	}
	goto c
t:
	a0 = int32(dd)
	m.G0 = b
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = b + 348
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a3 == 0 {
		goto k
	}
	if a2 == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b3 == a2 {
		goto Y
	}
	an = 0
Z:
	if an != 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+748))
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+747)))
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+740))
		b7 = *(*int32)(unsafe.Add(a, uint32(b)+736))
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+732))
		cl = *(*float64)(unsafe.Add(a, uint32(b)+720))
		b9 = *(*int32)(unsafe.Add(a, uint32(b)+716))
		ca = *(*int32)(unsafe.Add(a, uint32(b)+712))
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+711)))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+704))
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+703)))
		ce = *(*int32)(unsafe.Add(a, uint32(b)+696))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+692))
		at = an
		u = ce
		v = cf
		w = cc
		x = ca
		y = b9
		D = cl
		z = b8
		A = b7
		B = b6
		C = b4
		J = cd
		K = cb
		L = b5
		T = a1
		goto l
	}
	Fn20(m, am, a1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	an = a3
	goto Z
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, ah, bR, bS, bT, ai, n, aj, ak, bU, bV, bW, bX, bY, al, am int64
	var bZ, b0, b1, b2, an, o, ao, ap, b3, b4, b5, b6, b7, aq, ar, as int64
	var at, au, av, aw, b8, b9, ax, p, ay, az, ca, cb, cc, cd, ce, aA int64
	var cf, cg, ch, ci, cj, ck, cl, k, aB, cm, cn, co, cp, cq, l, aC int64
	var cr, cs, ct, aD, aE, aF, cu, cv, cw, cx, cy, aG, q, aH, aI, aJ int64
	var aK, cz, cA, cB, cC, cD, cE, cF, cG, aL, aM, aN, aO, cH, K, aP int64
	var aQ, cI, cJ, aR, aS, aT, aU, L, N, cK, cL, cM, cN, aV, cO, cP int64
	var cQ, cR, aW, cS, cT, aX, cU, cV, cW, aY, r, aZ, a0, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, a1, s, a2, a3, c8, c9, da, db int64
	var dc, dd, de, O, P, a4, a5, a6, df, dg, dh, di, dj, dk, dl, a7 int64
	var dm, dn, a8, a9, Q, R, do, dp, dq, dr, ds, dt, ba int64
	var du, b, dv, dw, dx, bb, t, dy, dz, c, bc, S, dA, dB, dC, bd int32
	var dD, dE, dF, be, u, dG, dH, d, bf, T, dI, dJ, dK, bg, dL, dM int32
	var dN, U, v, dO, dP, e, bh, V, dQ, dR, dS, bi, dT, dU, dV, bj int32
	var dW, A, dX, B, bk, dY, dZ, bl, d0, C, d1, D, bm, d2, d3, W int32
	var bn, d4, bo, bp, X, E, d5, d6, d7, d8, F, d9, ea, G, bq, br int32
	var bs, bt, j, eb, ec, bu, ed, ee, ef, y, Y, eg, i, bv, eh, bw int32
	var Z, ei, ej, ek, el, em, en, eo, bx, ep, by, bz, aa, H, eq, er int32
	var es, et, I, eu, ev, J, bA, bB, bC, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, ab, w, eG, eH, f, bD, ac, eI, eJ, eK, bE, eL, eM int32
	var eN, bF, x, eO, eP, g, bG, ad, eQ, eR, eS, bH, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, bI, ae, e7, e8, af, bJ, bK, z, e9, fa, bL, bM float64
	var bN, bO, fb, fc, ag, fd, fe, bP, bQ, ff float64
	h = 0
	du = m.G0
	b = du - 1408
	m.G0 = b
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
	dv = Fn1360(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(dv)
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bR
	Fn2612(m, b+1376, b+896, 67944, 1057832)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch bb {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 33:
		goto E
	case 67:
		goto n
	default:
	}
	if bb == 195 {
		goto n
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665051914793123840
b:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	dD = Fn2593(m, b+864, 7576, 6)
	a = m.M
	if dD == 0 {
		goto o
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = al
	am = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	Fn1510(m, b+1344, b+848, -199021106)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b0
	Fn2612(m, b+1328, b+832, 67992, 1109528)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if be != 33 {
		goto F
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b2
	u = b + 1184
	dG = 0
	dH = m.G0
	d = dH - 48
	m.G0 = d
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = *(*float64)(unsafe.Add(a, uint32(b+816)))
	T = bf + base.I32_trunc_sat_f64_u(e5)
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if dI == dG {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dJ != 0 {
		goto H
	}
G:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = an
d:
	ap = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b3
	bg = base.I32_wrap_i64(ap)
	if bg == 33 {
		goto I
	}
	if bg != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665034322607079424
p:
	m.G0 = d + 48
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b7
	dL = Fn2593(m, b+800, 7560, 8)
	a = m.M
	ae = base.F64_convert_i32_s(dL)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ae
	if base.F64_eq(ae, float64(0)) != 0 {
		goto o
	}
	aq = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	Fn1510(m, b+1168, b+784, -199021106)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	Fn2612(m, b+1168, b+768, 67992, 1109600)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	U = base.I32_wrap_i64(aw)
	if U != 33 {
		goto L
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b9
	v = b + 1136
	dO = 0
	dP = m.G0
	e = dP - 48
	m.G0 = e
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b+752)))
	V = bh + base.I32_trunc_sat_f64_u(e7)
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if dQ == dO {
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dR != 0 {
		goto N
	}
M:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ax
e:
	az = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	ca = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	bi = base.I32_wrap_i64(az)
	if bi == 33 {
		goto O
	}
	if bi != 6 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665034322607079424
q:
	m.G0 = e + 48
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	dT = Fn2593(m, b+736, 7576, 6)
	a = m.M
	af = base.F64_convert_i32_s(dT)
Q:
	aA = aw & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = af
	bJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(af, float64(0)) != 0 {
		goto k
	}
	if aA != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto k
	}
R:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	Fn2612(m, b+1168, b+720, 344, 1109672)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ch&4294967167 != 67 {
		goto k
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	Fn2612(m, b+1264, b+704, 344, 1109744)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	A = Fn2481(m, dW, 72)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	B = bj + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	Fn2575(m, A, bk, b+688)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(A)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = co
	Fn1066(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	W = bj
S:
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bK
	bn = b + 1248
	d4 = 4
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[8]))))
	X = bo * 12
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9])))
	d5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	if uint32(d5) <= uint32(E) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[9]))) = E + bp
	d6 = *(*int32)(unsafe.Add(a, _consts[11]))
	d7 = 7
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(E)>>4)))) = uint8(d7)
	F = E
U:
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bn))) = base.F64_convert_i32_u(F)
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ea + F
	*(*uint16)(unsafe.Add(a, uint32(G)+2)) = uint16(d4)
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(d9)
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 65536
	bq = F + 16
	br = 2147483647
	if uint32(bq) < uint32(br) {
		goto V
	}
	bs = br
W:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bs
	z = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bt = base.I32_trunc_sat_f64_u(z)
	j = W + bt
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(aD)
	eb = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(eb)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(aA)
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aE
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bK
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = bJ
	ec = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ec)
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	if bu != 0 {
		goto X
	}
	ed = Fn2581(m, 87464)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ed)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	Fn1456(m, b+1168, b+528, 1057904, b+512)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
Y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cy
	y = b + 1008
	Y = b + 496
	eg = m.G0
	i = eg - 48
	m.G0 = i
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if bv == 6 {
		goto Z
	}
	if bv != 33 {
		goto aa
	}
	eh = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = *(*float64)(unsafe.Add(a, uint32(Y)))
	Z = bw + base.I32_trunc_sat_f64_u(e9)
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ei == eh {
		goto ab
	}
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ej != 0 {
		goto ac
	}
ab:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aG
f:
	aI = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(i))) = aJ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aI
	Fn1221(m, y, i)
	a = m.M
r:
	m.G0 = i + 48
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aK+-1) {
		goto ad
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto s
	}
t:
	Fn2501(m, 42, 68104)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4642648265865560064
	goto b
E:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	t = b + 1360
	dy = 0
	dz = m.G0
	c = dz - 48
	m.G0 = c
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b+880)))
	S = bc + base.I32_trunc_sat_f64_u(e3)
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if dA == dy {
		goto ae
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if dB != 0 {
		goto af
	}
ae:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
g:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	bU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	bd = base.I32_wrap_i64(ak)
	if bd == 33 {
		goto ag
	}
	if bd != 6 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665034322607079424
u:
	m.G0 = c + 48
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679407688361181184
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665034322607079424
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4657900691166068736
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679406588849553408
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658340495817179136
	goto b
af:
	dC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(bc+dC)))
	if n == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
		goto g
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto g
	}
	if n&4398046511104 != 0 {
		Fn2482(m, c+32, n)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665051914793123840
	goto u
ag:
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	e4 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e4))
	goto u
c:
	m.G0 = b + 1408
	return
h:
	dm = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	Fn2612(m, b+1392, b+160, 68208, 1110320)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn2612(m, b+1168, b+144, 68008, 1110392)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Q
	do = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	Fn1682(m, b+1168, b+128, b+112, b+96)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 0 {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto c
o:
	cS = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn2612(m, b+1168, b+272, 68160, 1109960)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cU
	ab = base.I32_wrap_i64(aX)
	if ab != 33 {
		goto aj
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	w = b + 944
	eG = 0
	eH = m.G0
	f = eH - 48
	m.G0 = f
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	fb = *(*float64)(unsafe.Add(a, uint32(b+256)))
	ac = bD + base.I32_trunc_sat_f64_u(fb)
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eI == eG {
		goto ak
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if eJ != 0 {
		goto al
	}
ak:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aY
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0
	cX = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cX
	bE = base.I32_wrap_i64(a0)
	if bE == 33 {
		goto am
	}
	if bE != 6 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665034322607079424
v:
	m.G0 = f + 48
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	eL = Fn2593(m, b+240, 7576, 6)
	a = m.M
	ag = base.F64_convert_i32_s(eL)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ag
	if base.F64_eq(ag, float64(0)) != 0 {
		goto h
	}
	c2 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	Fn2612(m, b+1312, b+224, 68160, 1110032)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn2612(m, b+1280, b+208, 68176, 1110104)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bF != 33 {
		goto ap
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	x = b + 928
	eO = 0
	eP = m.G0
	g = eP - 48
	m.G0 = g
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(b+192)))
	ad = bG + base.I32_trunc_sat_f64_u(fd)
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eQ == eO {
		goto aq
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if eR != 0 {
		goto ar
	}
aq:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a1
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a3
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c8
	bH = base.I32_wrap_i64(a3)
	if bH == 33 {
		goto as
	}
	if bH != 6 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665034322607079424
w:
	m.G0 = g + 48
	db = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dc
	eT = Fn2593(m, b+176, 7560, 8)
	a = m.M
	bQ = base.F64_convert_i32_s(eT)
au:
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto h
	}
	dd = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	Fn2612(m, b+1168, b+80, 68160, 1110176)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn2612(m, b+1168, b+64, 68176, 1110248)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ff
	a4 = 4679421982012342272
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	df = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	Fn1689(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eX == 0 {
		goto av
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	goto c
F:
	if be == 6 {
		goto aw
	}
	bI = float64(0)
ax:
	ae = bI
	goto K
H:
	dK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(bf+dK)))
	if o == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ao
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ao
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2482(m, d+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665051914793123840
	goto p
I:
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b5
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	e6 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e6))
	goto p
aw:
	bI = float64(1)
	goto ax
L:
	af = base.F64_convert_i32_u(base.B2i32(2 < uint32(U&-5)) & base.B2i32(U&-129 != 67))
	goto Q
N:
	dS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bh+dS)))
	if p == 0 {
		ay = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ay
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ay
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn2482(m, e+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
P:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665051914793123840
	goto q
O:
	cb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cc
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	e8 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e8))
	goto q
k:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	C = Fn2481(m, d0, 72)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	D = bl + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	Fn2575(m, C, bm, b+608)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(C)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cr
	Fn1066(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	W = bl
	goto S
T:
	d8 = Fn2503(m, bp, 7)
	a = m.M
	F = d8
	goto U
V:
	bs = bq
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bu)
	goto Y
Z:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = *(*float64)(unsafe.Add(a, uint32(Y)))
	em = *(*int32)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(fa))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(int32(uint32(en)>>4) & 1)
	goto r
aa:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	goto r
ac:
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bw+ek)))
	if q == 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = aH
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = aH
		goto f
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = q
		goto f
	}
	if q&4398046511104 != 0 {
		Fn2482(m, i+32, q)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
s:
	bx = b + 1232
	ep = 4
	by = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[8]))))
	aa = by * 12
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	eq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	if uint32(eq) <= uint32(H) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))) = H + bz
	er = *(*int32)(unsafe.Add(a, _consts[11]))
	es = 7
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(H)>>4)))) = uint8(es)
	I = H
az:
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_convert_i32_u(I)
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	J = ev + I
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(ep)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eu)
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = 65536
	bA = I + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto aA
	}
	bC = bB
aB:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bC
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	Fn2612(m, b+1216, b+464, 328, 1109816)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	Fn1148(m, b+1168, b+448, b+432)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674286680
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto l
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aC
	}
	aN = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(aN) {
		goto aD
	}
	aO = aN
aE:
	K = aO
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn1718(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	aR = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	Fn1510(m, b+1168, b+368, -199021106)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	Fn2612(m, b+1168, b+352, 68136, 1109888)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn1682(m, b+960, b+336, b+320, b+304)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aV+-1) {
		goto aF
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		goto m
	}
	goto h
ad:
	if aK == 0 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	eo = Fn2487(m, b+480)
	a = m.M
	if eo == 0 {
		goto t
	}
	goto s
ay:
	et = Fn2503(m, bz, 7)
	a = m.M
	I = et
	goto az
aA:
	bC = bA
	goto aB
l:
	K = aL<<43 | base.I64_extend_i32_u(bt) | -2251799813685248
	goto x
aC:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto l
	}
aG:
	cH = Fn2603(m, z)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	K = cH
	goto x
aD:
	aO = 9221120237041090560
	goto aE
m:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eE == 0 {
		goto aH
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto c
aF:
	if aV == 0 {
		goto m
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	eD = Fn2487(m, b+288)
	a = m.M
	if eD != 0 {
		goto h
	}
	goto m
aH:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto c
aj:
	ag = base.F64_convert_i32_u(base.B2i32(2 < uint32(ab&-5)) & base.B2i32(ab&-129 != 67))
	goto ao
al:
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bD+eK)))
	if r == 0 {
		aZ = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = aZ
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aZ
		goto i
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
		goto i
	}
	if r&4398046511104 != 0 {
		Fn2482(m, f+32, r)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
an:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665051914793123840
	goto v
am:
	cY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cZ
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	fc = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fc))
	goto v
ap:
	if bF == 6 {
		goto aI
	}
	bP = float64(0)
aJ:
	bQ = bP
	goto au
ar:
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bG+eS)))
	if s == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = a2
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = a2
		goto j
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = s
		goto j
	}
	if s&4398046511104 != 0 {
		Fn2482(m, g+32, s)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
at:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665051914793123840
	goto w
as:
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = da
	Fn1283(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	fe = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fe))
	goto w
aI:
	bP = float64(1)
	goto aJ
av:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto c
ai:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto c
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var n, o, bi, bj, L, f, N, O, bk, bl, bm, bn, bo, P, bp, t int64
	var bq, br, bs, u, bt, bu, bv, Q, bw, bx, by, bz, bA, bB, i, R int64
	var bC, bD, bE, bF, S, bG, bH, T, bI, bJ, U, bK, bL, V, W, bM int64
	var bN, bO, bP, bQ, bR, X, Y, bS, bT, bU, bV, bW, bX, Z, aa, bY int64
	var bZ, b0, b1, b2, b3, b4, v, b5, b6, b7, b8, b9, ca, w, cb, ab int64
	var cc, cd, ce, cf, x, cg, ch, ci, cj, ac, ck, cl, cm, cn, co, cp int64
	var ad, cq, cr, cs, ct, ae, y, af, cu, cv, ag, g, ah, ai, cw, cx int64
	var cy, cz, cA, cB, aj, z, cC, cD, cE, ak, cF, cG, cH, cI, cJ, cK int64
	var al, cL, cM, cN, cO, am, an, ao, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, ap, cZ, c0, c1, c2, c3, c4, c5, c6, p, c7, c8, aq, h int64
	var ar, as, c9, da, db, dc, dd, at, de, A, df, dg, dh, B, di, dj int64
	var dk, au, dl, dm, dn, do, dp, dq, dr, ds, dt, du, av int64
	var dv, b, aw, ax, j, dw, dx, c, ay, C, dy, dz, dA, az, dB, aA int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, D, dK, dL, E, dM, dN, dO, dP int32
	var aB, aC, dQ, q, dR, dS, dT, dU, r, F, k, dV, dW, d, aD, G int32
	var dX, dY, dZ, aE, d0, aF, d1, d2, H, d3, d4, d5, d6, d7, I, d8 int32
	var d9, ea, J, eb, ec, aG, aH, l, ed, ee, e, aI, K, ef, eg, eh int32
	var aJ, ei, aK, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, aL, aM, aN, aO, aP, aQ, aR, aS, s, ew, ex, ey, ez float64
	var aT, aU, aV, aW, aX, aY, eA, eB, eC, eD, aZ, a0, a1, a2, a3, a4 float64
	var a5, a6, a7, a8, a9, eE, eF, eG, ba, bb, bc, bd, be, bf, bg, bh float64
	_ = dH
	n = 0
	dv = m.G0
	b = dv - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if o != n {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
s:
	t = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bq
	if 1 < uint64(t+-1) {
		goto R
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto t
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	bt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bt
	if 1 < uint64(u+-1) {
		goto S
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto u
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(Q+-1) {
		goto T
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto v
	}
g:
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dH = base.B2i32(i == 0)
	if i == 0 {
		goto U
	}
	if i != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto h
	}
U:
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if R == 0 {
		goto w
	}
	if R != 7 {
		goto h
	}
	ew = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ew) == 0 {
		goto w
	}
h:
	bC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	dI = Fn2593(m, b+656, 89384, 6)
	a = m.M
	if dI != 0 {
		goto V
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	dJ = Fn2593(m, b+640, 89544, 5)
	a = m.M
	if dJ == 0 {
		goto i
	}
V:
	switch base.I32_wrap_i64(i) {
	case 0:
		goto W
	default:
	case 7:
		goto X
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if S == 0 {
		goto x
	}
	if S != 7 {
		goto Y
	}
	ex = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ex) == 0 {
		goto x
	}
Y:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	Fn726(m, b+928, b+608)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if D < 6 {
		goto j
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ey) == 0) != 0 {
		goto j
	}
	if D|128 == 195 {
		goto j
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	U = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	Fn1127(m, b+912, b+592, b+576)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
Z:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn1168(m, b+944, b+560, b+544)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
aa:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bP
	if i == 0 {
		goto y
	}
	if i != 7 {
		goto ab
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto y
	}
ab:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	Fn726(m, b+928, b+528)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if E < 6 {
		goto k
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ez) == 0) != 0 {
		goto k
	}
	if E|128 == 195 {
		goto k
	}
	X = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	bS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	Fn1127(m, b+880, b+512, b+496)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bV
ac:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	Fn1168(m, b+880, b+480, b+464)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b1
y:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l3))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b4
	v = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = v
	if 1 < uint64(v+-1) {
		goto ad
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l9)))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto l
	}
z:
	x = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	cg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	if 1 < uint64(x+-1) {
		goto ae
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto A
	}
B:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ac == 0 {
		goto af
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	Fn1531(m, b+880, b+368, 4392, b+352, 1201976, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cp
	ad = ac
ag:
	if base.I32_wrap_i64(ad) == 0 {
		goto ah
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ct
	Fn1531(m, b+880, b+336, 93024, b+320, 1202048, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
w:
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ae == 0 {
		goto ai
	}
	if ae != 7 {
		r = l5
		goto C
	}
	eA = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(eA) != 0 {
		r = l5
		goto C
	}
ai:
	r = l6
C:
	y = *(*int64)(unsafe.Add(a, uint32(r)+8))
	af = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = af
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	F = base.I32_wrap_i64(y)
	if F != 33 {
		goto aj
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	k = b + 800
	dV = 0
	dW = m.G0
	d = dW - 48
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*float64)(unsafe.Add(a, uint32(b+304)))
	G = aD + base.I32_trunc_sat_f64_u(eB)
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if dX == dV {
		goto ak
	}
	dY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dY != 0 {
		goto al
	}
ak:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
b:
	ai = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	cw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cw
	aE = base.I32_wrap_i64(ai)
	if aE == 33 {
		goto am
	}
	if aE != 6 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
D:
	m.G0 = d + 48
	cz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	d0 = Fn2593(m, b+288, 7560, 8)
	a = m.M
	aF = base.B2i32(d0 == 0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aF)
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cB
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	eD = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_eq(eD, float64(0)) != 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if F != 5 {
		goto aq
	}
	aZ = float64(0)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aZ
ap:
	z = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	cC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cC
	if 1 < uint64(z+-1) {
		goto as
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto E
	}
m:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cK
	al = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(al+-1) {
		goto at
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l9)))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto F
	}
G:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(ao+-1) {
		goto au
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a7 = float64(0)
	I = base.F64_gt(a6, a7) | base.F64_lt(a6, a7)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(I)
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if d8 == 0 {
		goto aw
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	Fn1531(m, b+880, b+192, 94136, b+176, 1202192, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cY
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ap+-1) {
		goto ax
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a9 = float64(0)
	J = base.F64_gt(a8, a9) | base.F64_lt(a8, a9)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(J)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if eb == 0 {
		goto ay
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	Fn1531(m, b+880, b+144, 93072, b+128, 1202264, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c6
	p = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if p != 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
J:
	A = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A
	df = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = df
	if 1 < uint64(A+-1) {
		goto aA
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto K
	}
n:
	B = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	di = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = di
	if 1 < uint64(B+-1) {
		goto aB
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+928))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto L
	}
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(au+-1) {
		goto aC
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto p
	}
q:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	Fn728(m, b+880, b, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
aD:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 960
	return
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	et = *(*float64)(unsafe.Add(a, uint32(l7)))
	aw = base.B2i32(o != 7) | base.B2i32(base.I32_trunc_sat_f64_u(et) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aw)
	if aw != 1 {
		goto s
	}
	ax = base.I32_wrap_i64(o)
	if ax != 33 {
		goto aE
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	j = b + 896
	dw = 0
	dx = m.G0
	c = dx - 48
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	eu = *(*float64)(unsafe.Add(a, uint32(b+768)))
	C = ay + base.I32_trunc_sat_f64_u(eu)
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if dy == dw {
		goto aF
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dz != 0 {
		goto aG
	}
aF:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
c:
	O = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bk
	az = base.I32_wrap_i64(O)
	if az == 33 {
		goto aH
	}
	if az != 6 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
M:
	m.G0 = c + 48
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	dB = Fn2593(m, b+752, 7560, 8)
	a = m.M
	aA = base.B2i32(dB == 0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aA)
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	bp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bp
	goto s
aE:
	aA = base.B2i32(ax != 6)
	goto aJ
aG:
	dA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = *(*int64)(unsafe.Add(a, uint32(ay+dA)))
	if f == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
aI:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto M
aH:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bm
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	ev = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ev))
	goto M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if base.I32_wrap_i64(o) != 5 {
		goto aK
	}
	aN = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aN
	goto e
R:
	if t == 0 {
		goto e
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	dC = Fn2487(m, b+736)
	a = m.M
	if dC == 0 {
		goto e
	}
	goto t
aK:
	aN = float64(1)
	goto aL
u:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	if base.I32_wrap_i64(o) != 2 {
		goto aM
	}
	aQ = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aQ
	goto f
S:
	if u == 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	dD = Fn2487(m, b+720)
	a = m.M
	if dD == 0 {
		goto f
	}
	goto u
aM:
	aQ = float64(1)
	goto aN
N:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = du
	Fn728(m, b+880, b, b+624)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aD
ah:
	Fn2501(m, 42, 67560)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2501(m, 42, 67560)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn2501(m, 42, 67560)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dF == 0 {
		goto aO
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	Fn1531(m, b+880, b+688, 68448, b+672, 1200968, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto g
T:
	if Q == 0 {
		goto g
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	dE = Fn2487(m, b+704)
	a = m.M
	if dE == 0 {
		goto g
	}
	goto v
a:
	return
W:
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto N
	}
	goto i
X:
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto i
	}
	goto N
x:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	goto aa
j:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bL
	goto Z
k:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	goto ac
l:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	Fn2612(m, b+880, b+432, 4392, 1201904)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cb
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab != 1 {
		goto aP
	}
	q = base.B2i32(w == 1) & base.F64_eq(aV, aW)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(q)
	goto z
ad:
	if v == 0 {
		goto l
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	dO = Fn2487(m, b+448)
	a = m.M
	if dO != 0 {
		goto z
	}
	goto l
aP:
	aB = base.I32_wrap_i64(w)
	aC = base.I32_wrap_i64(ab)
	if aC&-129 != 67 {
		goto aQ
	}
	if aB&-129 == 67 {
		cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
		cd = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(b)+912))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+920))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cf
		dQ = Fn2594(m, b+416, b+400)
		a = m.M
		q = dQ
		goto r
	}
aQ:
	if aC != aB {
		q = 0
		goto r
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(aV) == base.I32_trunc_sat_f64_u(aW))
	goto r
A:
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ad = cj
	goto ag
ae:
	if x == 0 {
		goto B
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	dR = Fn2487(m, b+384)
	a = m.M
	if dR == 0 {
		goto B
	}
	goto A
aj:
	aF = base.B2i32(F != 6)
	goto ao
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aD+dZ)))
	if g == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
an:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto D
am:
	cx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cy
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	eC = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eC))
	goto D
aq:
	aZ = float64(1)
	goto ar
E:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ak+-1) {
		goto aR
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a3 = float64(0)
	H = base.F64_gt(a2, a3) | base.F64_lt(a2, a3)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(H)
	goto m
as:
	if z == 0 {
		goto m
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	d1 = Fn2487(m, b+272)
	a = m.M
	if d1 == 0 {
		goto m
	}
	goto E
aR:
	if base.B2i32(ak == 0) != 0 {
		H = 0
		goto O
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	d2 = Fn2487(m, b+256)
	a = m.M
	H = d2
	goto O
F:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	Fn2612(m, b+880, b+224, 94136, 1202120)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = am
	goto av
at:
	if al == 0 {
		goto G
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	d3 = Fn2487(m, b+240)
	a = m.M
	if d3 == 0 {
		goto G
	}
	goto F
au:
	if base.B2i32(ao == 0) != 0 {
		I = 0
		goto H
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cQ
	d7 = Fn2487(m, b+208)
	a = m.M
	I = d7
	goto H
aS:
	Fn2501(m, 42, 67560)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn2501(m, 42, 67560)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn2501(m, 42, 67560)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if base.B2i32(ap == 0) != 0 {
		J = 0
		goto I
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	ea = Fn2487(m, b+160)
	a = m.M
	J = ea
	goto I
az:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	eE = *(*float64)(unsafe.Add(a, uint32(l8)))
	aG = base.B2i32(p != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eE) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aG)
	if aG != 1 {
		goto J
	}
	aH = base.I32_wrap_i64(p)
	if aH != 33 {
		goto aT
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	l = b + 784
	ed = 0
	ee = m.G0
	e = ee - 48
	m.G0 = e
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*float64)(unsafe.Add(a, uint32(b+112)))
	K = aI + base.I32_trunc_sat_f64_u(eF)
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if ef == ed {
		goto aU
	}
	eg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if eg != 0 {
		goto aV
	}
aU:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aq
d:
	as = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c9
	aJ = base.I32_wrap_i64(as)
	if aJ == 33 {
		goto aW
	}
	if aJ != 6 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
P:
	m.G0 = e + 48
	dc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dd
	ei = Fn2593(m, b+96, 7560, 8)
	a = m.M
	aK = base.B2i32(ei == 0)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aK)
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	de = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	goto J
aT:
	aK = base.B2i32(aH != 6)
	goto aY
aV:
	eh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aI+eh)))
	if h == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ar
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ar
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, e+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
aX:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto P
aW:
	da = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = da
	db = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = db
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	eG = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eG))
	goto P
K:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	if base.I32_wrap_i64(p) != 5 {
		goto aZ
	}
	bc = float64(0)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bc
	goto n
aA:
	if A == 0 {
		goto n
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	ej = Fn2487(m, b+80)
	a = m.M
	if ej == 0 {
		goto n
	}
	goto K
aZ:
	bc = float64(1)
	goto a0
L:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	if base.I32_wrap_i64(p) != 2 {
		goto a1
	}
	bf = float64(0)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bf
	goto o
aB:
	if B == 0 {
		goto o
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	ek = Fn2487(m, b+64)
	a = m.M
	if ek == 0 {
		goto o
	}
	goto L
a1:
	bf = float64(1)
	goto a2
p:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if em == 0 {
		goto aS
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dq
	Fn1531(m, b+880, b+32, 320, b+16, 1202336, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto q
aC:
	if au == 0 {
		goto q
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	el = Fn2487(m, b+48)
	a = m.M
	if el == 0 {
		goto q
	}
	goto p
	goto p
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, S, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, k, C, bi, bj int64
	var bk, D, bl, bm, T, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, E, U, bB, bC, F, bD, bE, bF, V, bG, s, bH, bI int64
	var bJ, bK, g, W, bL, bM, bN, bO, bP, bQ, bR, G, X, bS, bT, bU int64
	var o, bV, bW, bX, bY, bZ, Y, b0, b1, H, Z, b2, b3, b4, p, b5 int64
	var b6, b7, b8, b9, aa, ca, cb, ab, cc, cd, ce, cf, cg, ch, ci, ac int64
	var ad, cj, ck, ae, cl, cm, af, ag, h, ah, ai, aj, cn, ak, al, d int64
	var co, cp, am, an, i, ao, ap, aq, cq, ar, as, e, cr, cs int64
	var ct, b, t, c, u, at, cu, I, cv, cw, cx, cy, au, av, cz, aw int32
	var cA, cB, ax, cC, cD, cE, cF, J, cG, cH, cI, v, cJ, w, ay, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, az, cW, cX, aA, cY int32
	var cZ, aB, c0, aC, aD, c1, c2, K, c3, c4, c5, c6, c7, c8, aE, c9 int32
	var aF, aG, da, db, aH, aI, aJ, L, x, dc, dd, de, q, y, aK, df int32
	var dg, dh, di, aL, aM, aN, N, z, dj, dk, dl, r, A, aO, dm, dn int32
	var do, dp int32
	var l, O, aP, aQ, P, aR, n, aS, aT, dq, aU, dr, Q, aV, aW, aX float64
	var aY, aZ, ds, B, a0, dt, du, a1, a2, a3, dv, dw, dx, a4, a5, a6 float64
	var dy, dz, dA, dB, R, a7, dC, j float64
	_ = cN
	f = 0
	ct = m.G0
	b = ct - 1328
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	O = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = O
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S != 1 {
		goto A
	}
	aQ = float64(0)
	if u != 1 {
		j = aQ
		goto b
	}
	if base.F64_ne(aP, O) != 0 {
		j = aQ
		goto b
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = l
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	P = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto B
	}
	aR = float64(0)
	if base.F64_gt(P, aR)|base.F64_lt(P, aR) != 1 {
		goto e
	}
C:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bh
	Fn2612(m, b+1296, b+832, 87784, 1374200)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	au = base.B2i32(k != 1)
	n = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	av = au | base.F64_ne(n, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(av)
	if av != 1 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(au | base.F64_ne(n, float64(27)))
D:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bi
	if 1 < uint64(C+-1) {
		goto E
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto k
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = F
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bD
	if 1 < uint64(F+-1) {
		goto F
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto l
	}
m:
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	B = ds
	s = bG
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	if 1 < uint64(s+-1) {
		goto H
	}
	a0 = float64(0)
	if base.F64_gt(B, a0)|base.F64_lt(B, a0) == 1 {
		goto n
	}
g:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	Fn228(m, b+1312, l1, b+560)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = base.B2i32(k != 1)
	if k != 1 {
		goto o
	}
	if base.F64_ne(n, float64(13)) != 0 {
		goto o
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	Fn2612(m, b+1312, b+544, 87936, 1374992)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = G
	X = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = X
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l2))) = X
	if base.I32_wrap_i64(G) != 7 {
		goto p
	}
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dt) != 0 {
		goto p
	}
	a1 = float64(0)
	o = 7
I:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = a1
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	if 1 < uint64(o+-1) {
		goto J
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto q
	}
r:
	aL = 72
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[8]))))
	N = aM * 12
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if uint32(dj) <= uint32(z) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9]))) = z + aN
	dk = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(z)>>4)))) = uint8(aL)
	r = z
L:
	A = t + r
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r + 16
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	am = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	Fn2574(m, r, aO, b+480)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
	ao = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(r)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cq
	Fn776(m, b+1312, b+464, b+448, b+432, b+416)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = as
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
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	Fn984(m, b+1088, b+400, b+384, b+368, b+352)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	Fn2499(m, b+336)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = 72
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[8]))))
	L = aI * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	if uint32(dc) <= uint32(x) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9]))) = x + aJ
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(x)>>4)))) = uint8(aH)
	q = x
N:
	y = t + q
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	af = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	Fn2574(m, q, aK, b+256)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h
	ah = 4644284339167690752
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(q)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	Fn776(m, b+1312, b+240, b+224, b+208, b+192)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = al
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
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	Fn984(m, b+944, b+176, b+160, b+144, b+128)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	Fn2499(m, b+112)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 1328
	return
A:
	at = base.I32_wrap_i64(S)
	if at&-129 != 67 {
		goto O
	}
	if u&127 == 67 {
		goto P
	}
O:
	if at == u {
		goto Q
	}
	j = float64(0)
	goto b
P:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	cu = Fn2594(m, b+880, b+864)
	a = m.M
	if cu != 0 {
		goto j
	}
	j = float64(0)
	goto b
Q:
	if base.I32_trunc_sat_f64_u(aP) == base.I32_trunc_sat_f64_u(O) {
		goto j
	}
	j = float64(0)
	goto b
e:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn228(m, b+1312, l1, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2048)) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(c)+2040)) = 4607182418800017408
	j = float64(0)
	goto b
B:
	if I&255 == 0 {
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bd
	cv = Fn2487(m, b+848)
	a = m.M
	if cv != 0 {
		goto C
	}
	goto e
a:
	return
k:
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = D
	aw = base.B2i32(k == 1) & base.F64_eq(n, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aw)
	if aw != 1 {
		goto R
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	Fn2612(m, b+1312, b+800, 68448, 1374272)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dq
	T = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bn
	cB = Fn2593(m, b+784, 94240, 4)
	a = m.M
	if cB != 0 {
		Q = float64(1)
		E = D
		goto s
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bp
	ax = Fn2593(m, b+768, 82976, 6)
	a = m.M
	if ax == 0 {
		goto S
	}
	if ax != 0 {
		goto T
	}
	aU = float64(0)
U:
	Q = aU
	E = D
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = Q
R:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(U+-1) {
		goto V
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aW = float64(0)
	J = base.F64_gt(aV, aW) | base.F64_lt(aV, aW) ^ 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(J)
	goto f
E:
	if C == 0 {
		goto f
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	cz = Fn2487(m, b+816)
	a = m.M
	if cz == 0 {
		goto f
	}
	goto k
S:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = br
	Fn2612(m, b+1264, b+752, 68448, 1374848)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	Fn2612(m, b+1232, b+736, 87976, 1374920)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	Fn200(m, b+1312, b+720, b+704)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	Q = dr
	E = bA
	goto s
T:
	aU = float64(1)
	goto U
V:
	if base.B2i32(U == 0) != 0 {
		J = 1
		goto t
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	cF = Fn2487(m, b+688)
	a = m.M
	J = base.B2i32(cF == 0)
	goto t
l:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = aZ
	B = aZ
	s = V
	goto G
F:
	if F == 0 {
		goto m
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	cG = Fn2487(m, b+672)
	a = m.M
	if cG == 0 {
		goto m
	}
	goto l
n:
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	v = Fn2481(m, cI, 72)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	w = t + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	Fn2575(m, v, ay, b+640)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(v)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	Fn682(m, b+1312, l1, b+624, b+608, b+592, b+576)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto g
H:
	if s == 0 {
		goto g
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	cH = Fn2487(m, b+656)
	a = m.M
	if cH == 0 {
		goto g
	}
	goto n
c:
	j = float64(1)
	goto b
d:
	c8 = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	if aE == c8 {
		goto u
	}
	if uint32(l1) < uint32(aE) {
		goto W
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = int32(uint32(l1) >> 5)
	aG = c9 + aF&134217472 + aF&224
	cl = *(*int64)(unsafe.Add(a, uint32(aG)))
	cm = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if cl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cm^-1) == 0 {
		goto u
	}
W:
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(l1)>>9)))) = uint8(db)
u:
	goto c
o:
	if k != 1 {
		goto v
	}
	if base.F64_ne(n, float64(31)) != 0 {
		goto v
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b1
	Fn2612(m, b+1312, b+320, 87936, 1375496)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = H
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l2))) = Z
	if base.I32_wrap_i64(H) != 7 {
		goto w
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dw) != 0 {
		goto w
	}
	a4 = float64(0)
	p = 7
X:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = a4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p
	if 1 < uint64(p+-1) {
		goto Y
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto x
	}
	goto h
p:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn2612(m, b+1312, b+528, 94056, 1375064)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	du = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a1 = du
	o = bU
	goto I
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = l
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	Fn675(m, b+1312, l1, b+496)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = dv
	if 2 < uint32(base.I32_wrap_i64(Y)) {
		goto d
	}
	goto c
J:
	if o == 0 {
		goto r
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	cQ = Fn2487(m, b+512)
	a = m.M
	if cQ == 0 {
		goto r
	}
	goto q
v:
	if k != 1 {
		goto y
	}
	if base.F64_ne(n, float64(27)) != 0 {
		goto y
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	dz = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	Fn2612(m, b+1312, b+96, 68448, 1375640)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cX = Fn2593(m, b+80, 88264, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = l
	if cX == 0 {
		goto Z
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	cY = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2080)) = uint8(cY)
	dB = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*int64)(unsafe.Add(a, uint32(c)+2072)) = 0
	cZ = 0
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	if aB == cZ {
		goto z
	}
	if uint32(l1) < uint32(aB) {
		goto aa
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = int32(uint32(l1) >> 5)
	aD = c0 + aC&134217472 + aC&224
	cd = *(*int64)(unsafe.Add(a, uint32(aD)))
	ce = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	if cd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ce^-1) == 0 {
		goto z
	}
aa:
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(l1)>>9)))) = uint8(c2)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = dB
	if 2 < uint32(aA) {
		goto d
	}
	goto c
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	Fn2612(m, b+1312, b+304, 94056, 1375568)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a4 = dx
	p = b4
	goto X
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = l
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b9
	Fn675(m, b+1312, l1, b+272)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = dy
	if 2 < uint32(base.I32_wrap_i64(aa)) {
		goto d
	}
	goto c
Y:
	if p == 0 {
		goto h
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	cU = Fn2487(m, b+288)
	a = m.M
	if cU == 0 {
		goto h
	}
	goto x
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto ab
	}
	a7 = float64(0)
	if base.F64_gt(R, a7)|base.F64_lt(R, a7) != 1 {
		goto i
	}
ac:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	Fn2612(m, b+1312, b+48, 87856, 1375712)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn2612(m, b+1248, b+32, 97008, 1375784)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	Fn638(m, b+1312, b+16)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = dC
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto c
	}
	goto d
Z:
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = dz
	if 2 < uint32(az&255) {
		goto d
	}
	goto c
i:
	c4 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(c4)
	*(*int64)(unsafe.Add(a, uint32(c)+2056)) = 0
	goto d
ab:
	if K&255 == 0 {
		goto i
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	c3 = Fn2487(m, b+64)
	a = m.M
	if c3 != 0 {
		goto ac
	}
	goto i
M:
	de = Fn2503(m, aJ, aH)
	a = m.M
	q = de
	goto N
K:
	dl = Fn2503(m, aN, aL)
	a = m.M
	r = dl
	goto L
}
func Fn1008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, bf, x, P, ag, i, ah, bg, bh, ai, aj, bi, bj, Q, ak int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, al, am, an, n, ao, j int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, ap, bI int64
	var bJ, bK, bL, o, bM, bN, aq, bO, bP, bQ, bR, bS, ar, B, bT, bU int64
	var bV, bW, as, bX, bY, at, bZ, b0, b1, b2, b3, b4, b5, b6, k, au int64
	var b7, b8, b9, ca, cb, av, cc, cd, ce, cf, cg, ch, ci, cj, aw, ck int64
	var cl, cm, cn, co, ax, ay, cp, cq, az, cr int64
	var cs, b, d, p, ct, cu, cv, aA, cw, cx, cy, aB, cz, C, cA, cB int32
	var cC, e, aC, l, aD, cD, D, E, aE, aF, y, R, aG, aH, S, aI int32
	var aJ, aK, F, aL, aM, T, G, cE, cF, cG, cH, q, cI, aN, H, aO int32
	var cJ, U, aP, r, cK, cL, cM, aQ, cN, cO, cP, V, aR, cQ, cR, aS int32
	var cS, cT, cU, cV, W, aT, cW, cX, cY, cZ, c0, I, c1, c2, aU, aV int32
	var z, c3, A, s, aW, t, c4, c5, c6, aX, c7, c8, X, aY, c9, da int32
	var aZ, db, dc, J, dd, de, a0, a1, a2, a3, K, a4, Y, df, a5, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, L, Z, a6, ds, dt, du, N, u, f, a7, aa, dv, ab, a8 float64
	var ac, ad, g, ae, a9, dw, ba, bb, dx, v, af, bc, w, dy, dz, O float64
	var dA, dB, bd, be float64
	c = 0
	cs = m.G0
	b = cs - 912
	m.G0 = b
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = d + base.I32_trunc_sat_f64_u(dq)
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ct) < 2 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cu) < 2 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+cv)+8))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	Z = base.F64_reinterpret_i64(h)
	P = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Z
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if cw == 0 {
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cx != 0 {
		goto H
	}
G:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
c:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	ai = 4675458792350023680
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	Fn1271(m, b+896, b+608, b+592)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	ak = Q & 4294967295
	if ak != 0 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if C&-129 == 67 {
		goto g
	}
	if C < 6 {
		goto g
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ds) == 0) != 0 {
		goto g
	}
	if C != 33 {
		goto I
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn1008(m, b+896, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	dt = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dt))
K:
	m.G0 = b + 912
	return
b:
	Fn2501(m, 42, 7248)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if h&4398046511104 == 0 {
		goto L
	}
	aA = b + 896
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+896))
	L = dr
	x = bf
M:
	if x == 0 {
		goto b
	}
	if x != 7 {
		Z = L
		P = x
		goto p
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto b
	}
	Z = L
	P = x
	goto p
L:
	L = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	x = int64(uint64(h)>>43) & 255
	goto M
H:
	cy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cy)))
	if i == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = ah
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		aB = b + 896
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
g:
	Fn2501(m, 42, 31696)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 48008)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 48080)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2501(m, 42, 48128)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2501(m, 42, 48200)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 31696)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2501(m, 42, 48416)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2501(m, 42, 48336)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2501(m, 42, 48256)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if ak != 6 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	Fn1682(m, b+784, b+576, b+560, b+544)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
	al = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = al
	e = base.I32_wrap_i64(al)
	if e&-129 == 67 {
		goto h
	}
	if e < 6 {
		goto h
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aC = base.I32_trunc_sat_f64_u(du)
	if base.B2i32(e == 7)&base.B2i32(aC == 0) != 0 {
		goto h
	}
	l = d + aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD != -1 {
		F = aD
		goto r
	}
	N = float64(0)
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d+(cD-D)+-4)))
	if E < 0 {
		f = N
		goto d
	}
	if 83 <= uint32(e) {
		goto T
	}
	y = 1
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < R {
		goto U
	}
	if E < D {
		f = N
		goto d
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(y)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto s
	}
	S = base.I32_trunc_sat_f64_s(u)
V:
	if S < 0 {
		f = N
		goto d
	}
	aI = S
W:
	f = base.F64_convert_i32_u(aI)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto t
	}
	F = base.I32_trunc_sat_f64_s(f)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	a7 = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a7
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[8]))))
	T = aL * 12
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	if uint32(cE) <= uint32(G) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9]))) = G + aM
	cF = *(*int32)(unsafe.Add(a, _consts[11]))
	cG = 72
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(G)>>4)))) = uint8(cG)
	q = G
Y:
	cI = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aN + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aO = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aN+aO, int32(0), int32(32))
	am = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	aa = float64(0)
	Fn1369(m, b+896, b+528, b+512, b+496)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = base.I32_trunc_sat_f64_u(dv)
	ab = base.F64_convert_i32_u(U)
	a8 = float64(0)
	if F != 0 {
		goto Z
	}
	ac = a8
aa:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto ab
	}
	ad = ac
ac:
	if base.F64_gt(ad, float64(0)) == 0 {
		goto ad
	}
	g = float64(0)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	switch e + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4:
		goto af
	case 5:
		goto ag
	default:
	}
	if e == 195 {
		goto u
	}
af:
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	Fn1121(m, b+896, b+416, b+400)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bD
v:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+768))
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	V = base.I32_wrap_i64(o)
	if V == 5 {
		goto w
	}
	if V == 67 {
		goto w
	}
	if V != 195 {
		goto O
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ae
	aR = *(*int32)(unsafe.Add(a, uint32(d+U)+8))
	if aR == 0 {
		goto x
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	cQ = Fn1376(m, b+384)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(cQ)
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	aS = Fn1377(m, b+368, b+352, b+336)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if aS == -1 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+aR+aS<<2)))
	if cT != 0 {
		goto P
	}
x:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ae
	ar = 11
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	Fn987(m, b+880, b+320, b+304, b+288)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	Fn2586(m, b+896, q, b+272)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a9 = base.F64_add(g, float64(1))
	if base.F64_lt(a9, ad) != 0 {
		g = a9
		goto ae
	}
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if W&-129 == 67 {
		w = aa
		goto k
	}
	if W < 6 {
		w = aa
		goto k
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dw) == 0) != 0 {
		w = aa
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bW
	as = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	aT = base.I32_wrap_i64(as)
	if aT == 7 {
		goto y
	}
	if aT != 33 {
		goto ah
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	Fn1245(m, b+896, b+256)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(at+-1) {
		goto ai
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bb = float64(0)
	v = base.F64_convert_i32_u(base.F64_gt(ba, bb) | base.F64_lt(ba, bb) ^ 1)
e:
	af = float64(0)
	if base.F64_gt(v, af)|base.F64_lt(v, af) != 0 {
		goto aj
	}
	bc = float64(1)
ak:
	w = bc
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if I&-129 == 67 {
		goto i
	}
	if I < 6 {
		goto i
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dy) == 0) != 0 {
		goto i
	}
	if I != 33 {
		goto al
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	Fn1008(m, b+896, b+192)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	dz = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aU = base.I32_trunc_sat_f64_u(dz)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(d+q)))
	z = d + aU
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c3 == 0 {
		a5 = aV
		goto an
	}
	A = 0
	O = float64(0)
	s = aV
ao:
	if -1 < A {
		t = A
		goto ap
	}
	if base.F64_gt(O, float64(0)) != 0 {
		goto aq
	}
	aW = 0
ar:
	t = aW
ap:
	if 2147483646 < uint32(t) {
		goto z
	}
	if base.F64_ne(O, base.F64_convert_i32_u(t)) != 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(c4) <= uint32(t) {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(c5) <= uint32(t) {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+c6+t<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
m:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cd
at:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	Fn1141(m, b+720, b+144, b+128)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ab
	X = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d+U)+8))
	if aY == X {
		J = X
		goto A
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	c9 = Fn1376(m, b+112)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(c9)
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	aZ = Fn1377(m, b+96, b+80, b+64)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if aZ == -1 {
		J = X
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d+aY+aZ<<2)))
	J = base.B2i32(dc != 0)
A:
	ax = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1139(m, b+896, b+48, b+32, 378559351)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	cr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	if base.I32_wrap_i64(az) != 2 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+728))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if de|base.I32_trunc_sat_f64_u(dA) == 0 {
		goto n
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto n
	}
	if J == 0 {
		goto S
	}
	a0 = -2147483648
	if s == a0 {
		goto au
	}
	a1 = s + -1
av:
	K = a1
B:
	a4 = A + 1
	if a4 < A {
		goto aw
	}
	Y = a4
ax:
	bd = base.F64_convert_i32_s(Y)
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(bd, base.F64_convert_i32_u(df)) != 0 {
		A = Y
		O = bd
		s = K
		goto ao
	}
	a5 = K
an:
	be = float64(0)
	if base.F64_gt(w, be)|base.F64_lt(w, be) != 0 {
		goto ay
	}
	if a5 != 0 {
		goto Q
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto K
I:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn1146(m, b+896, b+16, 3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto J
T:
	if !(85 <= uint32(e)) {
		y = 2
		goto j
	}
	if !(87 <= uint32(e)) {
		y = 4
		goto j
	}
	if e == 90 {
		goto az
	}
	aE = 8
aA:
	if e == 89 {
		goto aB
	}
	aF = aE
aC:
	y = aF
	goto j
az:
	aE = 4
	goto aA
aB:
	aF = 2
	goto aC
s:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aD
	}
	aG = 2147483647
aE:
	if base.F64_ne(u, u) != 0 {
		goto aF
	}
	aH = aG
aG:
	S = aH
	goto V
U:
	if R*y+D <= E {
		aI = R
		goto W
	}
	f = N
	goto d
aD:
	aG = -2147483648
	goto aE
aF:
	aH = 0
	goto aG
t:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aH
	}
	aJ = 2147483647
aI:
	if base.F64_ne(f, f) != 0 {
		goto aJ
	}
	aK = aJ
aK:
	F = aK
	goto r
aH:
	aJ = -2147483648
	goto aI
aJ:
	aK = 0
	goto aK
X:
	cH = Fn2503(m, aM, 72)
	a = m.M
	q = cH
	goto Y
Z:
	ac = a7
	goto aa
ab:
	ad = a8
	goto ac
C:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	goto v
f:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	goto C
o:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ap
	goto f
u:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	Fn1086(m, b+768, b+480, b+464)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto v
ag:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto D
	}
	r = base.I32_trunc_sat_f64_u(g)
aL:
	if 2147483646 < uint32(r) {
		goto E
	}
	if base.F64_ne(g, base.F64_convert_i32_u(r)) != 0 {
		goto E
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cK) <= uint32(r) {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cL) <= uint32(r) {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cM+r<<3)))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j
	goto f
D:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aN
	}
	aP = 0
aO:
	r = aP
	goto aL
aN:
	aP = -1
	goto aO
E:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	Fn1121(m, b+752, b+448, b+432)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto C
aM:
	if j&4398046511104 != 0 {
		aQ = b + 896
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
y:
	dx = *(*float64)(unsafe.Add(a, uint32(b)+880))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dx))+4)))
	v = base.F64_convert_i32_u(c0 & 1)
	goto e
ah:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn1129(m, b+880, b+224)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cZ != 7 {
		v = float64(0)
		goto e
	}
	goto y
ai:
	if base.B2i32(at == 0) != 0 {
		v = base.F64_convert_i32_u(int32(1))
		goto e
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	cX = Fn2487(m, b+240)
	a = m.M
	v = base.F64_convert_i32_u(base.B2i32(cX == 0))
	goto e
aj:
	bc = af
	goto ak
al:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	Fn1146(m, b+896, b+208, 3)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto am
aq:
	aW = -1
	goto ar
l:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = av
	goto m
z:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = O
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	Fn1121(m, b+896, b+176, b+160)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cb
	goto at
as:
	if k&4398046511104 != 0 {
		aX = b + 896
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
n:
	if base.F64_ne(w, float64(0)) != 0 {
		K = s
		goto B
	}
	if J == 0 {
		goto R
	}
	a2 = -2147483648
	if s == a2 {
		goto aP
	}
	a3 = s + -1
aQ:
	K = a3
	goto B
au:
	a1 = a0
	goto av
aP:
	a3 = a2
	goto aQ
aw:
	Y = 2147483647
	goto ax
}
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, bz, dl, dm, dn, do, dp, ap, dq, dr, ds, bA, aq, dt, du, bB int64
	var bC, ar, bD, as, bE, bF, H, bG, bH, bI, dv, dw, dx, bJ, at, dy int64
	var dz, bK, bL, au, bM, av, bN, bO, I, bP, bQ, bR, dA, bS, J, dB int64
	var dC, dD, dE, j, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, aw, bT, dS, dT, dU, dV, bU, dW, dX, dY, bV, bW, dZ, ax, d0 int64
	var d1, d2, d3, K, d4, d5, d6, d7, bX, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, bY, eh, ei, ej, L, ek, el, em, en, bZ, eo, N, ep, eq int64
	var er, es, b0, et, eu, ev, b1, b2, ew, ex, ey, ez, k, b3, eA, eB int64
	var b4, eC, eD, eE, O, eF, eG, eH, eI, b5, eJ, P, eK, eL, eM, eN int64
	var b6, eO int64
	var eP, b, b7, eQ, eR, eS, l, ay, n, b8, b9, ca, eT, o, x, eU int32
	var eV, eW, az, eX, cb, aA, Q, eY, eZ, cc, e0, e1, e2, e3, cd, ce int32
	var aB, R, e4, e5, e6, cf, e7, p, y, e8, e9, fa, aC, fb, cg, aD int32
	var S, fc, fd, ch, fe, ff, fg, fh, q, ci, cj, aE, aF, T, U, V int32
	var fi, ck, fj, cl, fk, fl, aG, aH, cm, aI, aJ, cn, fm, co, r, cp int32
	var fn, cq, fo, cr, fp, cs, ct, aK, W, fq, fr, fs, ft, c, fu, cu int32
	var X, cv, cw, fv, Y, Z, aL, aM, aN, cx, cy, fw, cz, fx, aO, aa int32
	var ab, aP, aQ, aR, cA, cB, fy, fz, aS, fA, cC, fB, fC, ac, ad, aT int32
	var aU, aV, cD, cE, fD, cF, fE, aW, ae, aX, g, h, cG, fF, af, ag int32
	var z, cH, cI, A, aY, cJ, cK, aZ, cL, cM, cN, e, cO, cP, a0, a1 int32
	var a2, fG, fH, cQ, a3, cR, fI, fJ, fK, fL, fM, cS, cT, cU, a4, a5 int32
	var B, ah, a6, fN, fO, cV, s, ai, a7, a8, a9, cW, cX, fP, fQ, ba int32
	var fR, fS, bb, bc, cY, bd, fT, fU, fV, be, bf, cZ, c0, c1, c2, c3 int32
	var C, D, E, F, bg, fW, fX, fY, fZ, c4, c5, c6, f0, c7, c8, bh int32
	var f1, c9, t, aj, bi, bj, bk, da, db, f2, f3, bl, f4, f5, dc, bm int32
	var dd, bn, ak, bo, f6, f7, f, de, u, al, bp, bq, br, df, dg, f8 int32
	var f9, bs, ga int32
	var gb, gc, gd, bt, bu, bv, dh, bw, di, bx, dj, am, G, v, ge, gf float64
	var an, w, d, gg, gh, gi, i, gj, gk, dk, gl, gm, gn, gp, ao, gq float64
	var gr, gs, gt float64
	_, _, _, _, _, _ = eV, e0, e3, e9, fe, fh
	by = 0
	eP = m.G0
	b = eP - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b7 = base.I32_wrap_i64(bz)
	switch b7 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6:
		goto p
	case 7:
		goto N
	default:
	}
	if b7 == 67 {
		J = bz
		goto g
	}
p:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dl&4294967167 != 67 {
		goto O
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dn
P:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	dq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dq
	if base.I32_wrap_i64(ap) != 195 {
		J = ap
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	gc = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(gc)
	n = *(*int32)(unsafe.Add(a, uint32(l+ay)))
	b8 = n << 1
	b9 = b8 + 6
	if uint32(b9) < 8193 {
		goto Q
	}
	ca = 67
	eT = m.G0
	o = eT - 32
	m.G0 = o
	x = b9
q:
	eU = *(*int32)(unsafe.Add(a, _consts[4]))
	if eU != 0 {
		goto R
	}
	Fn2505(m)
	a = m.M
	goto q
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r&-129 == 67 {
		goto c
	}
	if r < 6 {
		goto c
	}
	gd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = 0
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gd) != cp) == cp {
		goto c
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dC
	dD = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dE
	Fn1164(m, b+960, b+688, b+672)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if j == 1 {
		goto h
	}
	if base.I32_wrap_i64(j) != 6 {
		goto S
	}
	cq = base.I32_trunc_sat_f64_u(bt)
	if cq != 62856 {
		cr = cq
		goto r
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	Fn1212(m, l0, b+96, b+80, b+64)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
i:
	m.G0 = b + 976
	return
N:
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(gb) != 0 {
		goto p
	}
	Fn2501(m, 42, 38160)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 38160)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
O:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dp
	Fn982(m, b+960, b+704)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto P
j:
	*(*int32)(unsafe.Add(a, uint32(l+q))) = n
	if n == 0 {
		goto s
	}
	ci = n & 3
	if uint32(n) < 4 {
		aH = 0
		goto T
	}
	cj = 0
	aE = q
	aF = ay
U:
	T = l + aE
	U = 4
	V = l + aF
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	*(*uint16)(unsafe.Add(a, uint32(T+U))) = uint16(fi)
	ck = 6
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	*(*uint16)(unsafe.Add(a, uint32(T+ck))) = uint16(fj)
	cl = 8
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(V+ck))))
	*(*uint16)(unsafe.Add(a, uint32(T+cl))) = uint16(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	*(*uint16)(unsafe.Add(a, uint32(T+10))) = uint16(fl)
	aG = cj + U
	if n&-4 != aG {
		cj = aG
		aE = aE + cl
		aF = aF + U
		goto U
	}
	if ci == 0 {
		goto s
	}
	aH = aG
T:
	cm = 4
	aI = aH + ay + l + cm
	aJ = q + aH<<1 + l + cm
	cn = ci
V:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fm)
	co = cn + -1
	if co != 0 {
		aI = aI + 1
		aJ = aJ + 2
		cn = co
		goto V
	}
s:
	bS = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bS
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(q)
	J = bS
	goto g
Q:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b8+13)>>3))+uint32(_consts[26]))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[8]))))
	aB = cd * 12
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	if uint32(e4) <= uint32(R) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9]))) = R + ce
	e5 = *(*int32)(unsafe.Add(a, _consts[11]))
	e6 = 67
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(R)>>4)))) = uint8(e6)
	q = R
	goto j
X:
	q = cc
	goto j
Y:
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = e1
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	dv = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(dv) >> 20)
	e2 = *(*int32)(unsafe.Add(a, _consts[29]))
	e3 = Fn2475(m, e2, 16784746, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = o + 32
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9]))) = Q + cb
	eZ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(eZ+int32(uint32(Q)>>4)))) = uint8(ca)
	cc = Q
	goto t
R:
	eV = 0
	dr = *(*int64)(unsafe.Add(a, _consts[30]))
	ds = *(*int64)(unsafe.Add(a, _consts[31]))
	bA = dr + ds
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	dt = *(*int64)(unsafe.Add(a, _consts[33]))
	if dt < 51 {
		as = aq
		goto aa
	}
	du = *(*int64)(unsafe.Add(a, _consts[34]))
	bB = du << 1
	bC = 134217728
	if bB < bC {
		goto ab
	}
	ar = bC
ac:
	if aq < ar {
		goto ad
	}
	bD = aq
ae:
	as = bD
aa:
	bE = 134217728
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	if uint64(bF) < uint64(bE) {
		goto af
	}
	H = 0
ag:
	bG = 1048576
	if uint64(bG) < uint64(H) {
		goto ah
	}
	bH = bG
ai:
	if uint64(H) < uint64(as) {
		goto aj
	}
	bI = as
ak:
	if bA < bI {
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	Fn2524(m, bA)
	a = m.M
al:
	if uint32(x) < 8193 {
		goto am
	}
	eW = Fn2525(m, x, ca)
	a = m.M
	cc = eW
	goto t
ab:
	ar = bB
	goto ac
ad:
	bD = ar
	goto ae
af:
	H = int64(uint64(bE-bF) >> 2)
	goto ag
ah:
	bH = H
	goto ai
aj:
	bI = bH
	goto ak
am:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[26]))))
	eX = Fn2523(m, az)
	a = m.M
	if eX == 0 {
		goto Y
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[8]))))
	aA = az * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	eY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	if uint32(eY) <= uint32(Q) {
		x = cb
		goto q
	}
	goto Z
W:
	cf = 67
	e7 = m.G0
	p = e7 - 32
	m.G0 = p
	y = ce
u:
	e8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if e8 != 0 {
		goto an
	}
	Fn2505(m)
	a = m.M
	goto u
ao:
	q = ch
	goto j
ap:
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ff
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	dA = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dA) >> 20)
	fg = *(*int32)(unsafe.Add(a, _consts[29]))
	fh = Fn2475(m, fg, 16784746, p)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = p + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9]))) = S + cg
	fd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(fd+int32(uint32(S)>>4)))) = uint8(cf)
	ch = S
	goto v
an:
	e9 = 0
	dw = *(*int64)(unsafe.Add(a, _consts[30]))
	dx = *(*int64)(unsafe.Add(a, _consts[31]))
	bJ = dw + dx
	at = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	dy = *(*int64)(unsafe.Add(a, _consts[33]))
	if dy < 51 {
		av = at
		goto ar
	}
	dz = *(*int64)(unsafe.Add(a, _consts[34]))
	bK = dz << 1
	bL = 134217728
	if bK < bL {
		goto as
	}
	au = bL
at:
	if at < au {
		goto au
	}
	bM = at
av:
	av = bM
ar:
	bN = 134217728
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	if uint64(bO) < uint64(bN) {
		goto aw
	}
	I = 0
ax:
	bP = 1048576
	if uint64(bP) < uint64(I) {
		goto ay
	}
	bQ = bP
az:
	if uint64(I) < uint64(av) {
		goto aA
	}
	bR = av
aB:
	if bJ < bR {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	Fn2524(m, bJ)
	a = m.M
aC:
	if uint32(y) < 8193 {
		goto aD
	}
	fa = Fn2525(m, y, cf)
	a = m.M
	ch = fa
	goto v
as:
	au = bK
	goto at
au:
	bM = au
	goto av
aw:
	I = int64(uint64(bN-bO) >> 2)
	goto ax
ay:
	bQ = I
	goto az
aA:
	bR = bQ
	goto aB
aD:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[26]))))
	fb = Fn2523(m, aC)
	a = m.M
	if fb == 0 {
		goto ap
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[8]))))
	aD = aC * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
	fc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	if uint32(fc) <= uint32(S) {
		y = cg
		goto u
	}
	goto aq
aE:
	Fn2501(m, 42, 38224)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[8]))))
	aK = cs * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	fq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10])))
	if uint32(fq) <= uint32(W) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9]))) = W + ct
	fr = *(*int32)(unsafe.Add(a, _consts[11]))
	fs = 72
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(W)>>4)))) = uint8(fs)
	c = W
aG:
	fu = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	X = cu + c
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	cv = c + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, cu+cv, int32(0), int32(32))
	bu = base.F64_convert_i32_u(c)
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bT = aw & 4294967295
	if bT != 0 {
		goto aH
	}
	cw = base.I32_trunc_sat_f64_u(bv)
	if cw == 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bv
	if cw == 0 {
		goto aJ
	}
aK:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dV
	Fn989(m, b+960, b+656)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
aL:
	dh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(dh)&9223372036854775807 {
		am = float64(0)
		goto aM
	}
	bw = base.F64_trunc(dh)
	di = float64(4.294967296e+09)
	bx = base.F64_copysign(base.F64_sub(bw, base.F64_mul(base.F64_trunc(base.F64_mul(bw, float64(2.3283064365386963e-10))), di)), bw)
	if base.F64_lt(bx, float64(0)) != 0 {
		goto aN
	}
	dj = bx
aO:
	am = dj
aM:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = am
	if r != 0 {
		v = am
		goto w
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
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
		goto aP
	}
	cx = aN
aQ:
	cy = (cx - Y) << 3
	if cy == 0 {
		goto aR
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cz = 0
	base.MemoryFill(m, Z+fw+cz, cz, cy)
aR:
	fx = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = fx
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bu
	goto i
h:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j
	dL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	Fn1689(m, l0, b+48, b+32, b+16, b)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto i
r:
	if j != 7 {
		goto h
	}
	if cr == 0 {
		goto c
	}
	goto h
S:
	if j == 0 {
		goto c
	}
	cr = base.I32_trunc_sat_f64_u(bt)
	goto r
aF:
	ft = Fn2503(m, ct, 72)
	a = m.M
	c = ft
	goto aG
y:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d3
	if base.F64_ne(v, float64(0)) != 0 {
		goto aS
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = ad + c
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aU) <= uint32(ac) {
		aW = ad
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aV) <= uint32(ac) {
		aW = ad
		goto z
	}
	if uint32(aU) < uint32(aV) {
		goto aT
	}
	cD = aV
aU:
	cE = (cD - ac) << 3
	if cE == 0 {
		goto aV
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cF = 0
	base.MemoryFill(m, ad+fD+cF, cF, cE)
aV:
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = fE
z:
	*(*int32)(unsafe.Add(a, uint32(aW+c))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aW:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d1
	Fn982(m, b+960, b+640)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto y
l:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	fB = *(*int32)(unsafe.Add(a, uint32(cC+c)+4))
	*(*int64)(unsafe.Add(a, uint32(cC+fB))) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = bu
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto i
m:
	ax = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto l
aX:
	if base.F64_ge(G, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto m
	}
aY:
	dZ = Fn2603(m, G)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ax = dZ
	goto l
aZ:
	bV = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(bV) {
		goto a0
	}
	bW = bV
a1:
	ax = bW
	goto l
w:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dW&4294967167 != 67 {
		goto aW
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dY
	goto y
k:
	aa = 1
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = ab + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(aa) {
		aS = ab
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(aa) {
		aS = ab
		goto A
	}
	if uint32(aQ) < uint32(aR) {
		goto a2
	}
	cA = aR
a3:
	cB = (cA - aa) << 3
	if cB == 0 {
		goto a4
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, ab+fy+8, int32(0), cB)
a4:
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = fz
A:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = aa
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = J + -1
	if 3 < uint64(bU) {
		goto m
	}
	switch base.I32_wrap_i64(bU) {
	default:
		goto aZ
	case 1, 2:
		goto m
	case 3:
		goto aX
	}
B:
	v = float64(4.294967295e+09)
	goto w
aI:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if r == 0 {
		goto k
	}
	goto B
aJ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if r != 0 {
		goto B
	}
	goto k
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bv
	if bT != 1 {
		goto aK
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dT
	goto aL
aN:
	dj = base.F64_add(bx, di)
	goto aO
aP:
	cx = aM
	goto aQ
a2:
	cA = aQ
	goto a3
a0:
	bW = 9221120237041090560
	goto a1
aS:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	ge = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = ae + base.I32_trunc_sat_f64_u(ge)
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = ae + base.I32_trunc_sat_f64_u(gf)
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if cG != -1 {
		e = cG
		goto C
	}
	an = float64(0)
	fF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(fF-af)+-4)))
	if ag < 0 {
		d = an
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= z {
		goto a5
	}
	A = 1
n:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < aY {
		goto a6
	}
	if ag < af {
		d = an
		goto e
	}
	w = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(A)))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto D
	}
	aZ = base.I32_trunc_sat_f64_s(w)
a7:
	if aZ < 0 {
		d = an
		goto e
	}
	cL = aZ
a8:
	d = base.F64_convert_i32_u(cL)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto E
	}
	e = base.I32_trunc_sat_f64_s(d)
C:
	switch e {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	if e <= g {
		goto bb
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ev
	Fn2586(m, b+960, c, b+112)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gn)
b:
	de = 0
	if de < f {
		goto bc
	}
	u = de
bd:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = al + c
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(bq) <= uint32(u) {
		bs = al
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(br) <= uint32(u) {
		bs = al
		goto F
	}
	if uint32(bq) < uint32(br) {
		goto be
	}
	df = br
bf:
	dg = (df - u) << 3
	if dg == 0 {
		goto bg
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	base.MemoryFill(m, al+f8+u<<3, int32(0), dg)
bg:
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = f9
F:
	*(*int32)(unsafe.Add(a, uint32(bs+c))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aT:
	cD = aU
	goto aU
a5:
	if !(85 <= uint32(z)) {
		A = 2
		goto n
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto n
	}
	if z == 90 {
		goto bh
	}
	cH = 8
bi:
	if z == 89 {
		goto bj
	}
	cI = cH
bk:
	A = cI
	goto n
bh:
	cH = 4
	goto bi
bj:
	cI = 2
	goto bk
D:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bl
	}
	cJ = 2147483647
bm:
	if base.F64_ne(w, w) != 0 {
		goto bn
	}
	cK = cJ
bo:
	aZ = cK
	goto a7
a6:
	if aY*A+af <= ag {
		cL = aY
		goto a8
	}
	d = an
	goto e
bl:
	cJ = -2147483648
	goto bm
bn:
	cK = 0
	goto bo
E:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bp
	}
	cM = 2147483647
bq:
	if base.F64_ne(d, d) != 0 {
		goto br
	}
	cN = cM
bs:
	e = cN
	goto C
bp:
	cM = -2147483648
	goto bq
br:
	cN = 0
	goto bs
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 67 {
		goto bt
	}
	if cR != 195 {
		goto bu
	}
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	if fI < 1 {
		goto bv
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	i = base.F64_convert_i32_u(fJ)
bw:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto G
	}
	cU = base.I32_trunc_sat_f64_s(i)
bx:
	if 1 <= g {
		goto by
	}
	bd = 0
	dk = float64(0)
bz:
	if base.F64_gt(v, base.F64_convert_i32_s(bd)) == 0 {
		f = bd
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(g)
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	es = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ep
	Fn1111(m, b+960, b+400, b+384, b+368)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b0
	et = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = et
	Fn2586(m, b+960, c, b+352)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gm)
	goto b
a9:
	cO = 0
	if g < 1 {
		f = cO
		goto b
	}
	if base.F64_gt(v, float64(0)) == 0 {
		f = cO
		goto b
	}
	cP = 0
	a0 = cP
	a1 = cP
bA:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a0)
	a2 = a0 + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a2)
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn1111(m, b+960, b+624, b+608, b+592)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d8
	Fn2586(m, b+960, c, b+576)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if g <= a2 {
		goto bB
	}
	cQ = a1 + 1
	if cQ < a1 {
		goto bC
	}
	a3 = cQ
bD:
	if base.F64_gt(v, base.F64_convert_i32_s(a3)) != 0 {
		a0 = a2
		a1 = a3
		goto bA
	}
bB:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gh)
	goto b
bC:
	a3 = 2147483647
	goto bD
H:
	gi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	i = gi
	goto bw
bt:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eg
	Fn1063(m, b+960, b+560, b+544)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto H
bu:
	Fn2501(m, 42, 38224)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ec
	Fn1559(m, b+960, b+528, b+512)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto H
G:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bE
	}
	cS = 2147483647
bF:
	if base.F64_ne(i, i) != 0 {
		goto bG
	}
	cT = cS
bH:
	cU = cT
	goto bx
bE:
	cS = -2147483648
	goto bF
bG:
	cT = 0
	goto bH
by:
	a4 = 0
	a5 = aX + 4
	B = a4
	ah = a4
	a6 = a4
bI:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if cU != fN {
		bb = B
		bc = a6
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(B)
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	eh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ej
	fO = Fn2605(m, b+496, b+480)
	a = m.M
	if 1 < uint32(fO) {
		goto bJ
	}
	cV = 0
	if cV < B {
		goto bK
	}
	s = cV
bL:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = ai + c
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(a8) <= uint32(s) {
		ba = ai
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(a9) <= uint32(s) {
		ba = ai
		goto J
	}
	if uint32(a8) < uint32(a9) {
		goto bM
	}
	cW = a9
bN:
	cX = (cW - s) << 3
	if cX == 0 {
		goto bO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	base.MemoryFill(m, ai+fP+s<<3, int32(0), cX)
bO:
	fQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = fQ
J:
	*(*int32)(unsafe.Add(a, uint32(ba+c))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
bP:
	bd = bb
	dk = base.F64_convert_i32_s(bc)
	goto bz
I:
	cY = ah + 1
	if cY < g {
		a5 = a5 + 2
		B = bb
		ah = cY
		a6 = bc
		goto bI
	}
	goto bP
bJ:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(a6)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ah)
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	em = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	en = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ek
	Fn1111(m, b+960, b+464, b+448, b+432)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	eo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	Fn2586(m, b+960, c, b+416)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bb = base.I32_trunc_sat_f64_s(gk)
	bc = ah + 1
	goto I
bK:
	s = B
	goto bL
bM:
	cW = a8
	goto bN
bb:
	be = 0
	bf = g - e
	if bf < be {
		ak = be
		bo = be
		goto o
	}
	cZ = 1
	if cZ < e {
		goto bQ
	}
	c0 = cZ
bR:
	c1 = 4
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = c2
	D = c2
bS:
	E = D
bT:
	if 1 <= e {
		goto bU
	}
	bh = D
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(C)
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b4
	eC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eE
	f1 = Fn2605(m, b+272, b+256)
	a = m.M
	if 1 < uint32(f1) {
		goto bW
	}
	c9 = 0
	if c9 < C {
		goto bX
	}
	t = c9
bY:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = aj + c
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(bj) <= uint32(t) {
		bl = aj
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(bk) <= uint32(t) {
		bl = aj
		goto K
	}
	if uint32(bj) < uint32(bk) {
		goto bZ
	}
	da = bk
b0:
	db = (da - t) << 3
	if db == 0 {
		goto b1
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	base.MemoryFill(m, aj+f2+t<<3, int32(0), db)
b1:
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = f3
K:
	*(*int32)(unsafe.Add(a, uint32(bl+c))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
o:
	if base.F64_gt(v, base.F64_convert_i32_s(ak)) == 0 {
		f = ak
		goto b
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bo)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(g)
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eL = *(*int64)(unsafe.Add(a, uint32(l1)))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	eN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eK
	Fn1111(m, b+960, b+176, b+160, b+144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	eO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	Fn2586(m, b+960, c, b+128)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gt)
	goto b
bQ:
	c0 = e
	goto bR
b2:
	ak = C
	bo = D
	goto o
f:
	dd = E + 1
	if dd < E {
		goto b3
	}
	bn = dd
b4:
	if bn <= bf {
		E = bn
		goto bT
	}
	goto b2
bU:
	if base.B2i32(c3|128 == 195) == 0 {
		goto aE
	}
	F = 0
	bg = aX + c1 + E<<1
b5:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if c3 != 195 {
		goto b6
	}
	b1 = 1
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	if fX <= F {
		k = b1
		ao = math.Float64frombits(uint64(0x7ff8000000000000))
		goto L
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(h+c1+F))))
	k = b1
	ao = base.F64_convert_i32_u(fY)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ao
	c4 = fW & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(c4)
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b3
	eA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	c5 = Fn2607(m, b+304, b+288)
	a = m.M
	if c5 != 2 {
		c7 = c5
		goto b7
	}
	if base.I32_wrap_i64(k) == 2 {
		goto f
	}
	if k&4294967167 != 67 {
		goto f
	}
	if c4 != 0 {
		goto f
	}
	c6 = base.I32_trunc_sat_f64_u(ao)
	if c6 == 0 {
		goto b8
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ae+c6)))
	c7 = base.B2i32(f0 == 0)
b7:
	if c7 == 0 {
		goto f
	}
b8:
	c8 = F + 1
	if c0 != c8 {
		F = c8
		bg = bg + 2
		goto b5
	}
	bh = E
	goto bV
b6:
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(F)
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	Fn1063(m, b+960, b+336, b+320)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = ez
	ao = gp
	goto L
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(D)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bh)
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	eI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn1111(m, b+960, b+240, b+224, b+208)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	Fn2586(m, b+960, c, b+192)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dc = base.I32_trunc_sat_f64_s(gr)
	bm = bh + e
	if bm <= bf {
		C = dc
		D = bm
		goto bS
	}
	ak = dc
	bo = bm
	goto o
bX:
	t = C
	goto bY
bZ:
	da = bj
	goto b0
b3:
	bn = 2147483647
	goto b4
bc:
	u = f
	goto bd
be:
	df = bq
	goto bf
}
func Fn1065(m *base.Module, l0 int32, l1 int32) {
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
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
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
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[35]))))
	if av == eC {
		goto au
	}
	dE = a1
av:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[36]))))
	if X == eD {
		goto aw
	}
	dF = a1
ax:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[37]))))
	if eE == T {
		goto ay
	}
	a2 = a1
az:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[38]))))
	if av == eF {
		goto aA
	}
	dG = a2
aB:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[39]))))
	if X == eG {
		goto aC
	}
	dH = a2
aD:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[40]))))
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
	Fn1060(m, b+352, b+192, b+176, b+160)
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
	Fn1628(m, b+352, b+144, b+128, b+112, b+96)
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
	Fn1040(m, l0, b+16)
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
	Fn1001(m, b+352, b+80)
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
	Fn1001(m, b+336, b+64)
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
	Fn1001(m, b+352, b+48)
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
	Fn1001(m, b+336, b+32)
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
	Fn1040(m, l0, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto c
	}
	goto b
cA:
	e4 = Fn2496(m, aj, 0)
	a = m.M
	d9 = base.F64_sub(aj, e4)
	goto cB
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, cj, ck, cl, cm, n, aF, aG, cn, co, o, cp, cq, cr, cs, aH int64
	var aI, ct, cu, p, aJ, aK, cv, cw, q, cx, cy, cz, cA, aL, cB, cC int64
	var cD, ac, cE, cF, cG, r, aM, aN, cH, cI, s, cJ, cK, cL, cM, aO int64
	var aP, cN, cO, aQ, cP, cQ, aR, aS, aT, cR, cS, aU, aV, cT, cU, aW int64
	var cV, cW, aX, aY, cX, cY, aZ, cZ, c0, c1, c2, c3, t, a0, c4, a1 int64
	var c5, c6, c7, c8, a2, a3, c9, da, a4, a5 int64
	var db, b, ad, e, dc, a6, dd, de, df, a7, dg, dh, di, dj, a8, G int32
	var dk, H, I, a9, u, ba, bb, v, ae, bc, bd, af, ag, be, bf, bg int32
	var dl, bh, dm, f, dn, bi, J, do, dp, dq, bj, ah, dr, ds, dt, du int32
	var dv, bk, bl, bm, ai, dw, dx, dy, dz, dA, dB, dC, bn, aj, bo, k int32
	var K, ak, bp, bq, br, bs, al, bt, w, am, bu, bv, bw, bx, L, an int32
	var x, by, bz, bA, ao, ap, bB, bC, bD, bE, bF, aq, N, bG, bH, dD int32
	var bI, O, ar, dE, bJ, as, bK, bL, y, bM, bN, z, bO, g, at, dF int32
	var au, A, bP, bQ, bR, bS, P, bT, dG, dH, bU, bV, B, av, dI, bW int32
	var dJ, bX, bY, dK, bZ, Q, dL, aw, ax, R, b0, b1, dM, S, ay, T int32
	var dN, b2, C, b3, b4, dO, b5, b6, dP, b7, az, dQ, dR, b8, aA, b9 int32
	var ca, D, cb, dS, dT, aB, aC, aD, dU, cc, dV, h, d, dW, dX, dY int32
	var i, cd, dZ, d0, d1, ce, d2, cf, d3, d4, d5, d6, d7 int32
	var d8, U, d9, V, ea, W, eb, X, Y, ec, j, Z, ed, l, c, aa float64
	var ee, ab, cg, ef, ch, eg, eh, ci, E, ei, F, ej float64
	_ = dZ
	aE = 0
	db = m.G0
	b = db - 576
	m.G0 = b
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = base.I32_trunc_sat_f64_u(d8)
	if ad == 0 {
		goto E
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if e != 33 {
		goto F
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+464))
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(n) != 7 {
		V = U
		o = n
		goto m
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		V = U
		o = n
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	aF = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	cn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	Fn1127(m, b+528, b+64, b+48)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	V = d9
	o = co
m:
	a6 = base.I32_wrap_i64(o)
	if a6 != 5 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = V
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1143(m, b+560, b+16, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = b + 576
	return
o:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c3
	bn = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bn == 5 {
		z = 0
		goto p
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aj = base.I32_trunc_sat_f64_u(eh)
	bo = 2147483647
	if uint32(aj) < uint32(bo) {
		goto I
	}
	k = bo
J:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(K+aj)))
	if bn != 67 {
		goto K
	}
	bp = 1
	bq = ak << (uint(bp) % 32)
	if bp <= bq {
		goto L
	}
	y = 374761393
h:
	bM = (int32(uint32(y)>>15) ^ y) * -2048144777
	bN = (int32(uint32(bM)>>13) ^ bM) * -1028477379
	z = int32(uint32(bN)>>16) ^ bN
p:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bO = base.I32_trunc_sat_f64_u(ci)
	if bO == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+504))
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	Fn1504(m, b+560, b+176)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	at = g + bO
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	au = dF * 20
	A = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bP = au + A
	if base.I32_wrap_i64(t) != 5 {
		goto M
	}
	if au < 1 {
		goto d
	}
	bQ = base.I32_trunc_sat_f64_u(E)
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto N
	}
	bS = bR
O:
	P = A
P:
	bT = g + P
	dG = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if dG != bS {
		goto Q
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bT+18))))
	if dH&255 == 5 {
		h = P
		goto e
	}
Q:
	bU = P + 20
	if bU < bP {
		P = bU
		goto P
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
c:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	Fn1129(m, b+560, b+192)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	if base.I32_wrap_i64(aZ) == 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = base.I32_trunc_sat_f64_u(ef)
	bm = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	ai = Fn1083(m, b+432)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if ai == -1 {
		goto R
	}
	if ai < bm {
		goto S
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
f:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if dB != 0 {
		goto T
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto c
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
E:
	Fn2501(m, 42, 3136)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 11 < uint32(e+-80) {
		goto U
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+464))
	p = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(p) != 7 {
		X = W
		q = p
		goto q
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		X = W
		q = p
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	aJ = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	Fn1127(m, b+528, b+256, b+240)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	X = eb
	q = cw
q:
	a7 = base.I32_wrap_i64(q)
	if a7 != 5 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = X
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	cB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	if aL&4294967167 != 67 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	Fn1605(m, b+560, b+208)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(ac) != 1 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	if ac == 1 {
		j = Y
		goto W
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	Fn1001(m, b+560, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+560))
	j = ec
W:
	if base.F64_gt(j, float64(0)) == 0 {
		goto s
	}
	if base.F64_le(j, float64(2.147483647e+09)) == 0 {
		goto s
	}
	if base.F64_eq(j, base.F64_trunc(j)) != 0 {
		goto X
	}
s:
	if base.F64_ne(base.F64_sub(j, base.F64_trunc(j)), float64(0)) != 0 {
		goto t
	}
X:
	Z = float64(0)
	dj = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = a8 + base.I32_trunc_sat_f64_u(ed)
	dk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(a8+(dk-H)+-4)))
	if I < dj {
		c = Z
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < a9 {
		ag = a9
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(cG)
	if 83 <= u {
		goto Y
	}
	v = 1
j:
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ae {
		goto Z
	}
	if I < H {
		c = Z
		goto g
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(v)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto v
	}
	af = base.I32_trunc_sat_f64_s(l)
aa:
	if af < 0 {
		c = Z
		goto g
	}
	ag = af
u:
	c = base.F64_convert_i32_u(ag)
g:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bg = base.I32_trunc_sat_f64_s(c)
ab:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(Y, base.F64_convert_i32_s(bg)) != 0 {
		goto ac
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
a:
	return
G:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = V
	if a6&-129 == 67 {
		cp = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
		goto n
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn982(m, b+544, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto n
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
U:
	if 66 < e {
		goto ad
	}
	if e == 7 {
		goto o
	}
	if e != 36 {
		goto c
	}
	goto i
V:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	if a7&-129 == 67 {
		cx = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
		goto r
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn982(m, b+544, b+224)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto r
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	if !(85 <= uint32(u)) {
		v = 2
		goto j
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto j
	}
	if u == 90 {
		goto ae
	}
	ba = 8
af:
	if u == 89 {
		goto ag
	}
	bb = ba
ah:
	v = bb
	goto j
ae:
	ba = 4
	goto af
ag:
	bb = 2
	goto ah
v:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ai
	}
	bc = 2147483647
aj:
	if base.F64_ne(l, l) != 0 {
		goto ak
	}
	bd = bc
al:
	af = bd
	goto aa
Z:
	if ae*v+H <= I {
		ag = ae
		goto u
	}
	c = Z
	goto g
ai:
	bc = -2147483648
	goto aj
ak:
	bd = 0
	goto al
w:
	if base.F64_lt(c, float64(0)) != 0 {
		goto am
	}
	be = 2147483647
an:
	if base.F64_ne(c, c) != 0 {
		goto ao
	}
	bf = be
ap:
	bg = bf
	goto ab
am:
	be = -2147483648
	goto an
ao:
	bf = 0
	goto ap
ad:
	switch e + -67 {
	case 0:
		goto i
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto aq
	default:
	}
	if e == 195 {
		goto i
	}
	goto c
aq:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(r) != 7 {
		ab = aa
		s = r
		goto x
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		ab = aa
		s = r
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	aM = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	cH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	Fn1127(m, b+528, b+320, b+304)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+528))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	ab = ee
	s = cI
x:
	bh = base.I32_wrap_i64(s)
	if bh != 5 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ab
y:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	f = Fn1083(m, b+272)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bi + ad
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(do) <= uint32(f) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(dp) <= uint32(f) {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int64)(unsafe.Add(a, uint32(bi+dq+f<<3)))
	if cN == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bj + ad
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dr) <= uint32(f) {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(ds) <= uint32(f) {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int64)(unsafe.Add(a, uint32(bj+dt+f<<3))) = 0
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ab
	if bh&-129 == 67 {
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
		cK = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cK
		goto y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	Fn982(m, b+544, b+288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto y
k:
	du = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
R:
	if base.I32_wrap_i64(aQ) != 195 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cg
	dz = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(cg))))
	if dz != 6 {
		goto l
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	cV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	aX = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	dA = Fn2594(m, b+352, b+336)
	a = m.M
	if dA == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bm)
	goto f
S:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bl)
	ch = base.F64_convert_i32_s(ai)
	if cO != 195 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	cR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cS
	Fn1086(m, b+480, b+384, b+368)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto f
as:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
	aU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	cT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	Fn1086(m, b+480, b+416, b+400)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto f
l:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	goto f
I:
	k = aj
	goto J
K:
	aq = k + ak
	if ak < 4 {
		O = k
		ar = 374761393
		goto at
	}
	N = k
	bG = 374761393
au:
	bH = N + 4
	dD = *(*int32)(unsafe.Add(a, uint32(K+4+N)))
	bI = base.I32_rotl(dD*-1028477379+bG, int32(17)) * 668265263
	if N+8 <= aq {
		N = bH
		bG = bI
		goto au
	}
	O = bH
	ar = bI
at:
	if aq == O {
		as = ar
		goto av
	}
	dE = *(*int32)(unsafe.Add(a, uint32(K+O)+4))
	bJ = -1
	as = base.I32_rotl(dE&int32(int64(bJ<<(uint((aq-O)<<3)%32))^int64(bJ))*-1028477379+ar, int32(17)) * 668265263
av:
	bK = (int32(uint32(as)>>15) ^ as) * -2048144777
	bL = (int32(uint32(bK)>>13) ^ bK) * -1028477379
	z = int32(uint32(bL)>>16) ^ bL
	goto p
L:
	br = bq + k
	bs = 0
	al = bs
	bt = bs
	w = k + 2
	am = 374761393
aw:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(K+w+2))))
	bv = int32(int64(bu&255<<(uint(al)%32)) | int64(bt))
	bw = al + 8
	if bw != 32 {
		L = bw
		an = bv
		x = am
		goto ax
	}
	bx = 0
	L = bx
	an = bx
	x = base.I32_rotl(bv*-1028477379+am, int32(17)) * 668265263
ax:
	by = int32(uint32(bu) >> 8)
	if by == 0 {
		ao = L
		ap = an
		goto ay
	}
	bz = int32(int64(by<<(uint(L)%32)) | int64(an))
	bA = L + 8
	if bA == 32 {
		goto az
	}
	ao = bA
	ap = bz
ay:
	if br <= w {
		goto aA
	}
	bD = ao
	bE = ap
	bF = x
aB:
	al = bD
	bt = bE
	w = w + 2
	am = bF
	goto aw
aA:
	if ao == 0 {
		y = x
		goto h
	}
	y = base.I32_rotl(ap*-1028477379+x, int32(17)) * 668265263
	goto h
az:
	bB = base.I32_rotl(bz*-1028477379+x, int32(17)) * 668265263
	bC = 0
	if w < br {
		bD = bC
		bE = bC
		bF = bB
		goto aB
	}
	y = bB
	goto h
aC:
	d = g + h
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dW&2 != 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	if h != 0 {
		goto aC
	}
	goto d
M:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bV&8 != 0 {
		goto aE
	}
	if au < 1 {
		goto d
	}
	B = A
aF:
	av = g + B
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if dI != z {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if bW == base.I32_trunc_sat_f64_u(E) {
		h = B
		goto e
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(av+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(bW)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	dJ = Fn2594(m, b+112, b+96)
	a = m.M
	if dJ != 0 {
		h = B
		goto e
	}
aG:
	bX = B + 20
	if bX < bP {
		B = bX
		goto aF
	}
	goto d
N:
	bS = bQ
	goto O
aE:
	if bV&32 == 0 {
		goto aH
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	bY = b + 560
	dK = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*float64)(unsafe.Add(a, uint32(b+160)))
	Q = bZ + base.I32_trunc_sat_f64_u(ei)
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aw = bZ + dL
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	R = ax & 31
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = int32(1) << (uint(ax) % 32)
	if b1 < 16 {
		S = dK
		goto A
	}
	if 15 < uint32(R) {
		goto aI
	}
	F = base.F64_convert_i32_u(int32(5) << (uint(R) % 32))
aJ:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto B
	}
	S = base.I32_trunc_sat_f64_s(F)
A:
	ay = int32(int64(aw) + int64(int32(20)<<(uint(ax)%32)))
	if S == 0 {
		goto aK
	}
	base.MemoryFill(m, ay, int32(0), S)
aK:
	if b0 < 1 {
		goto aL
	}
	T = 0
aM:
	dN = *(*int32)(unsafe.Add(a, uint32(aw+T*20)))
	b2 = dN
aN:
	C = b2 & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if b1 < 32769 {
		goto aO
	}
	b3 = 2
	b4 = ay + int32(uint32(C)>>(uint(b3)%32))*20 + C<<(uint(b3)%32)&12
	dO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dO != 0 {
		goto C
	}
	b5 = T + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	az = b5
aP:
	if az != b0 {
		T = az
		goto aM
	}
aL:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(bY))) = a2
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = a2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	dR = dQ & 223
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(dR)
aH:
	b8 = g + A
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+19)))
	b9 = int32(int64(b8) + int64(int32(20)<<(uint(aA)%32)))
	ca = z
aQ:
	D = ca & int32(int64(int32(2)<<(uint(aA)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aA)%32) < 32769 {
		goto aR
	}
	cb = 2
	dS = *(*int32)(unsafe.Add(a, uint32(b9+int32(uint32(D)>>(uint(cb)%32))*20+D<<(uint(cb)%32)&12)))
	aB = dS
aS:
	if aB == 0 {
		goto d
	}
	aC = A + -20 + aB*20
	aD = g + aC
	dU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dU != z {
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cc == base.I32_trunc_sat_f64_u(E) {
		h = aC
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(cc)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	dV = Fn2594(m, b+144, b+128)
	a = m.M
	if dV != 0 {
		h = aC
		goto e
	}
aT:
	ca = D + 1
	goto aQ
B:
	dM = Fn2490(m, F)
	a = m.M
	S = dM
	goto A
aI:
	F = base.F64_convert_i32_s(int32(10) << (uint(R) % 32))
	goto aJ
aU:
	b7 = T + 1
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(b7)
	az = b7
	goto aP
C:
	b2 = C + 1
	goto aN
aO:
	b6 = ay + C>>3*20 + C<<1&14
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if dP == 0 {
		goto aU
	}
	goto C
aR:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b9+D>>3*20+D<<1&14))))
	aB = dT
	goto aS
aD:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = dY + 1
	ej = *(*float64)(unsafe.Add(a, uint32(b)+448))
	i = g + base.I32_trunc_sat_f64_u(ej)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cd&16 == dX {
		ce = cd
		goto aV
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = d0 + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ce = d1
aV:
	if ce&8 != 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = d2 + -1
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h != cf*20+d3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+15)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
D:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	d4 = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(d4)
	d5 = 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	d7 = d6 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(d7)
	goto aW
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, K, k, bD, bE, bF, bG, af, ag, bH, bI, bJ, bK, ah, bL, bM int64
	var bN, bO, bP, ai, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aj, bZ, b0 int64
	var b1, b2, b3, L, ak, al, b4, b5, b6, b7, b8, b9, ca, am, cb, cc int64
	var cd, an, ao, ap, ce, aq, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, ar, as, at, cs, ct, cu, au, cv, cw, cx, av, aw, cy int64
	var cz, cA, cB, cC, cD, cE, cF, ax, cG, cH, cI, cJ, cK, l, ay, az int64
	var aA, cL, cM, cN, cO, aB, cP, cQ, cR, cS, cT int64
	var cU, b, N, cV, cW, cX, cY, j, aC, z, n, cZ, c0, c1, c2, i int32
	var c3, h, aD, aE, aF, O, aG, aH, A, B, c4, c5, aI, aJ, aK, c6 int32
	var p, P, c7, c8, aL, aM, Q, w, aN, aO, q, aP, aQ, o, aR, aS int32
	var aT, aU, aV, aW, aX, aY, C, c9, aZ, da, a0, a1, db, a2, a3, dc int32
	var dd, de, a4, df, dg, R, dh, di, dj, S, dk, dl, a5, dm, dn, do int32
	var a6, a7, a8, a9, dp, ba, dq, bb, bc, dr, bd, be, ds, dt, du, bf int32
	var dv, dw, T, dx, dy, dz, U, dA, dB, bg, dC, dD, dE, bh, r, D int32
	var V, W, X, bi, bj, dF, dG, Y, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, E, Z, dW, dX, dY, bk, dZ, bl, d0 int32
	var d1, d2, e, d3, d4, s, aa, bm, bn, F, G, bo, c, d5, d6, d7 float64
	var t, ab, bp, bq, x, br, bs, ac, bt, f, y, g, d8, d9, ea, eb float64
	var u, v, H, bu, ec, bv, bw, I, bx, ed, by, bz, J, bA, ee, bB float64
	var bC, ad, ae float64
	d = 0
	cU = m.G0
	b = cU - 912
	m.G0 = b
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
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == d {
		goto k
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if K != 7 {
		goto A
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		goto k
	}
A:
	N = base.I32_wrap_i64(K)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto B
	}
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	Fn1365(m, b+704, b+688, b+672, b+656)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
C:
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	Fn1122(m, b+896, b+640)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	e = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cX != 1 {
		goto D
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = d3
E:
	aa = float64(0)
	if base.F64_gt(s, aa)|base.F64_lt(s, aa) != 1 {
		G = aa
		goto m
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = s
		goto F
	}
	bm = float64(0)
	bn = base.F64_trunc(s)
	if base.F64_eq(bn, bm) != 0 {
		G = bm
		goto m
	}
	F = bn
F:
	if base.F64_lt(F, float64(0)) != 0 {
		goto G
	}
	G = F
m:
	if base.F64_gt(G, e) == 0 {
		c = G
		goto g
	}
	c = e
g:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = base.I32_trunc_sat_f64_u(d1)
	z = j + aC
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	d5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(d5))))
	switch cZ {
	case 0:
		f = float64(0)
		goto n
	case 1:
		goto H
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 != 1 {
		goto I
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = d6
J:
	ab = float64(0)
	if base.F64_gt(t, ab)|base.F64_lt(t, ab) != 1 {
		x = ab
		goto h
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	x = t
h:
	br = base.F64_sub(e, c)
	bs = float64(0)
	if base.F64_lt(x, bs) != 0 {
		goto L
	}
	ac = x
M:
	if base.F64_gt(ac, br) != 0 {
		goto N
	}
	bt = ac
O:
	f = bt
n:
	y = base.F64_convert_i32_s(n)
	g = base.F64_sub(base.F64_add(e, y), f)
	if base.F64_gt(g, float64(9.007199254740991e+15)) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	Fn1220(m, b+800, b+592, b+576)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if base.F64_le(g, float64(2.147483647e+09)) == 0 {
		goto d
	}
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	if bO != 72 {
		goto d
	}
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if bP != 72 {
		goto d
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = base.I32_trunc_sat_f64_u(d8)
	c3 = *(*int32)(unsafe.Add(a, uint32(j+i)+12))
	if c3 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = base.I32_trunc_sat_f64_u(d9)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	aD = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if aD != 1 {
		goto Q
	}
	O = base.I32_trunc_sat_f64_s(c)
R:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	A = base.I32_trunc_sat_f64_s(e)
S:
	ea = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = j + base.I32_trunc_sat_f64_u(ea)
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if c4 < A {
		goto d
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	Fn1134(m, b+896, b+560)
	a = m.M
	eb = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ne(eb, float64(0)) != 0 {
		goto T
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	Fn1155(m, b+896, b+544)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aK = base.I32_trunc_sat_f64_s(u)
U:
	if A <= O {
		w = 1
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	p = O
V:
	P = 0
	if uint32(c6) <= uint32(p) {
		w = P
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(c7) <= uint32(p) {
		w = P
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(j+c8+p<<3)))
	if bU == 0 {
		w = P
		goto f
	}
	aL = 1
	aM = p + aL
	if aM < p {
		goto W
	}
	Q = aM
X:
	if Q < A {
		p = Q
		goto V
	}
	w = aL
f:
	if w&aK == 0 {
		goto d
	}
T:
	if aD == 0 {
		goto Y
	}
	q = base.I32_trunc_sat_f64_s(c)
Z:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(f)
aa:
	v = base.F64_sub(base.F64_sub(e, base.F64_convert_i32_s(q)), base.F64_convert_i32_s(o))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aT = base.I32_trunc_sat_f64_s(v)
ab:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aW = base.I32_trunc_sat_f64_s(g)
ac:
	aX = Fn2577(m, h, aW)
	a = m.M
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto ad
	}
	C = aY
ae:
	if o < 1 {
		goto b
	}
	c9 = Fn2577(m, i, o)
	a = m.M
	aZ = o << 3
	if aZ == 0 {
		goto af
	}
	base.MemoryCopy(m, j+c9, j+C+q<<3, aZ)
af:
	if i == 0 {
		goto b
	}
	da = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a0 == da {
		goto b
	}
	a1 = int32(uint32(i) >> 4)
	if uint32(i) < uint32(a0) {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = int32(uint32(i) >> 5)
	a3 = db + a2&134217472 + a2&224
	bV = *(*int64)(unsafe.Add(a, uint32(a3)))
	bW = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(a1))%64))&(bW^-1) == 0 {
		goto ah
	}
ag:
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(i)>>9)))) = uint8(dd)
ah:
	de = *(*int32)(unsafe.Add(a, _consts[11]))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(de+a1))))
	if a4 == 72 {
		goto b
	}
	if a4 == 246 {
		goto b
	}
	df = 72
	dg = *(*int32)(unsafe.Add(a, _consts[43]))
	R = int32(uint32(i) >> 13)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+R))))
	switch dh + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
b:
	if n == o {
		goto t
	}
	a6 = aT << 3
	if a6 == 0 {
		goto t
	}
	a7 = j + C
	a8 = 3
	base.MemoryCopy(m, a7+(q+n)<<(uint(a8)%32), a7+(o+q)<<(uint(a8)%32), a6)
t:
	if n < 1 {
		goto u
	}
	a9 = 0
	dp = Fn2577(m, aC, a9)
	a = m.M
	ba = n << 3
	if ba == a9 {
		goto u
	}
	base.MemoryCopy(m, j+C+q<<3, j+dp, ba)
u:
	if h == 0 {
		goto c
	}
	dq = 0
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	if bb == dq {
		goto c
	}
	bc = int32(uint32(h) >> 4)
	if uint32(h) < uint32(bb) {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = int32(uint32(h) >> 5)
	be = dr + bd&134217472 + bd&224
	bX = *(*int64)(unsafe.Add(a, uint32(be)))
	bY = *(*int64)(unsafe.Add(a, uint32(be)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(bc))%64))&(bY^-1) == 0 {
		goto al
	}
ak:
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(h)>>9)))) = uint8(dt)
al:
	du = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(du+bc))))
	if bf == 72 {
		goto c
	}
	if bf == 246 {
		goto c
	}
	dv = 72
	dw = *(*int32)(unsafe.Add(a, _consts[43]))
	T = int32(uint32(h) >> 13)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+T))))
	switch dx + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
c:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto v
	}
	r = base.I32_trunc_sat_f64_u(g)
ao:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	V = D + h
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(r) {
		Y = D
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(r) {
		Y = D
		goto w
	}
	if uint32(W) < uint32(X) {
		goto ap
	}
	bi = X
aq:
	bj = (bi - r) << 3
	if bj == 0 {
		goto ar
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, D+dF+r<<3, int32(0), bj)
ar:
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = dG
w:
	*(*int32)(unsafe.Add(a, uint32(Y+h))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
as:
	m.G0 = b + 912
	return
e:
	if n < 1 {
		goto at
	}
	E = 0
	Z = j
	ae = float64(0)
au:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(c, ae)
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(dW) <= uint32(E) {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dX) <= uint32(E) {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = *(*int64)(unsafe.Add(a, uint32(Z+dY)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn1137(m, b+896, b+64, b+48, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bl = E + 1
	if n != bl {
		E = bl
		Z = Z + 8
		ae = base.F64_add(ae, float64(1))
		goto au
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = g
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	Fn1506(m, b+896, b+16, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto as
x:
	if base.F64_gt(e, g) == 0 {
		goto e
	}
	bC = e
aw:
	ad = base.F64_add(bC, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ad
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn1228(m, b+896, b+96, b+80)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if base.F64_gt(ad, g) != 0 {
		bC = ad
		goto aw
	}
	goto e
P:
	Fn2501(m, 42, 38432)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 5200)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	goto C
a:
	return
D:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	Fn989(m, b+896, b+624)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = d4
	goto E
G:
	bo = base.F64_add(e, F)
	if base.F64_lt(bo, float64(0)) == 0 {
		c = bo
		goto g
	}
	c = float64(0)
	goto g
H:
	f = base.F64_sub(e, c)
	goto n
I:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	Fn989(m, b+896, b+608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	t = d7
	goto J
K:
	bp = float64(0)
	bq = base.F64_trunc(t)
	if base.F64_eq(bq, bp) != 0 {
		x = bp
		goto h
	}
	x = bq
	goto h
L:
	ac = bs
	goto M
N:
	bt = br
	goto O
d:
	if base.F64_gt(f, float64(0)) == 0 {
		goto ax
	}
	H = float64(0)
ay:
	bu = base.F64_add(c, H)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bu
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	Fn1123(m, b+896, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bu
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = H
	ak = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	Fn1124(m, b+736, b+496, b+480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	Fn1125(m, b+896, b+464, b+448, b+432)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
az:
	bv = base.F64_add(H, float64(1))
	if base.F64_lt(bv, f) != 0 {
		H = bv
		goto ay
	}
ax:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn1506(m, b+896, b+416, b+400)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if base.F64_gt(f, y) == 0 {
		goto aA
	}
	bw = base.F64_sub(e, f)
	if base.F64_lt(c, bw) == 0 {
		goto x
	}
	I = c
aB:
	bx = base.F64_add(f, I)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bx
	an = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	Fn1123(m, b+896, b+240, b+224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(I, y)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ed, float64(0)) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bx
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	Fn1124(m, b+720, b+176, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	Fn1137(m, b+896, b+144, b+128, b+112)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aD:
	by = base.F64_add(I, float64(1))
	if base.F64_lt(by, bw) != 0 {
		I = by
		goto aB
	}
	goto x
Q:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aE
	}
	aE = 2147483647
aF:
	if base.F64_ne(c, c) != 0 {
		goto aG
	}
	aF = aE
aH:
	O = aF
	goto R
aE:
	aE = -2147483648
	goto aF
aG:
	aF = 0
	goto aH
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aI
	}
	aG = 2147483647
aJ:
	if base.F64_ne(e, e) != 0 {
		goto aK
	}
	aH = aG
aL:
	A = aH
	goto S
aI:
	aG = -2147483648
	goto aJ
aK:
	aH = 0
	goto aL
p:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aM
	}
	aI = 2147483647
aN:
	if base.F64_ne(u, u) != 0 {
		goto aO
	}
	aJ = aI
aP:
	aK = aJ
	goto U
aM:
	aI = -2147483648
	goto aN
aO:
	aJ = 0
	goto aP
W:
	Q = 2147483647
	goto X
Y:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aQ
	}
	aN = 2147483647
aR:
	if base.F64_ne(c, c) != 0 {
		goto aS
	}
	aO = aN
aT:
	q = aO
	goto Z
aQ:
	aN = -2147483648
	goto aR
aS:
	aO = 0
	goto aT
q:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aU
	}
	aP = 2147483647
aV:
	if base.F64_ne(f, f) != 0 {
		goto aW
	}
	aQ = aP
aX:
	o = aQ
	goto aa
aU:
	aP = -2147483648
	goto aV
aW:
	aQ = 0
	goto aX
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aY
	}
	aR = 2147483647
aZ:
	if base.F64_ne(v, v) != 0 {
		goto a0
	}
	aS = aR
a1:
	aT = aS
	goto ab
aY:
	aR = -2147483648
	goto aZ
a0:
	aS = 0
	goto a1
s:
	if base.F64_lt(g, float64(0)) != 0 {
		goto a2
	}
	aU = 2147483647
a3:
	if base.F64_ne(g, g) != 0 {
		goto a4
	}
	aV = aU
a5:
	aW = aV
	goto ac
a2:
	aU = -2147483648
	goto a3
a4:
	aV = 0
	goto a5
ad:
	C = aX
	goto ae
y:
	do = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(i)>>4)))) = uint8(df)
	goto b
aj:
	if i&8191 != 0 {
		goto b
	}
	goto y
ai:
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[44]))
	S = dj + R*12
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if dk&8 == di {
		a5 = R
		goto a6
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	a5 = dl
a6:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	dn = base.I32_rem_u_s(i-a5<<13, dm)
	if dn == 0 {
		goto y
	}
	goto b
z:
	dE = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(h)>>4)))) = uint8(dv)
	goto c
an:
	if h&8191 != 0 {
		goto c
	}
	goto z
am:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[44]))
	U = dz + T*12
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if dA&8 == dy {
		bg = T
		goto a7
	}
	dB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bg = dB
a7:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	dD = base.I32_rem_u_s(h-bg<<13, dC)
	if dD == 0 {
		goto z
	}
	goto c
v:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a8
	}
	bh = 0
a9:
	r = bh
	goto ao
a8:
	bh = -1
	goto a9
ap:
	bi = W
	goto aq
aA:
	if base.F64_lt(f, y) == 0 {
		goto e
	}
	bz = base.F64_sub(e, f)
	if base.F64_gt(bz, c) == 0 {
		goto e
	}
	J = bz
ba:
	bA = base.F64_add(base.F64_add(f, J), float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bA
	ar = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	Fn1123(m, b+896, b+384, b+368)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(base.F64_add(J, y), float64(-1))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	ee = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ee, float64(0)) != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bA
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	Fn1124(m, b+896, b+320, b+304)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn1137(m, b+896, b+288, b+272, b+256)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
bc:
	bB = base.F64_add(J, float64(-1))
	if base.F64_gt(bB, c) != 0 {
		J = bB
		goto ba
	}
	goto e
aC:
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	Fn1228(m, b+896, b+208, b+192)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aD
bb:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	Fn1228(m, b+896, b+352, b+336)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bc
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ay
	goto j
av:
	if l&4398046511104 != 0 {
		bk = b + 896
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
}
func Fn1254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, D, h, k, p, d, q, E, F, r, s, G, H, l, t int64
	var I, J, K, L, N, O, P, u, Q, R, S, T int64
	var U, b, n, f, V, W, X, v, Y, Z, aa, w, ab, ac, ad, ae int32
	var i, af, x, y, z, ag, ah, ai int32
	var aj, ak, j, o, A, B, C, g float64
	e = 0
	U = m.G0
	b = U - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = n + base.I32_trunc_sat_f64_u(aj)
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(V) < 2 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(W) < 2 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(n+X)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	o = base.F64_reinterpret_i64(c)
	k = 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z != 0 {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	r = 4675433503582584832
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn1271(m, b+208, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	t = l & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn1272(m, l0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	m.G0 = b + 224
	return
l:
	Fn2501(m, 42, 56856)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 56784)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 7248)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if c&4398046511104 == 0 {
		goto n
	}
	v = b + 208
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = ak
	h = D
o:
	if h == 0 {
		goto b
	}
	if h != 7 {
		o = j
		k = h
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
	o = j
	k = h
	goto d
n:
	j = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = int64(uint64(c)>>43) & 255
	goto o
j:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+aa)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		w = b + 208
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
e:
	if t != 6 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn1682(m, b+160, b+80, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(u+-1) {
		goto p
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+160))
	C = float64(0)
	i = base.F64_gt(B, C) | base.F64_lt(B, C)
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn1241(m, b+208, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_s(g)
q:
	if z&i != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
	goto k
p:
	if base.B2i32(u == 0) != 0 {
		i = 0
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	ae = Fn2487(m, b+32)
	a = m.M
	i = ae
	goto f
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	x = 2147483647
s:
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	y = x
u:
	z = y
	goto q
r:
	x = -2147483648
	goto s
t:
	y = 0
	goto u
}
func Fn1272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, i, j, d, k, D, E, F, l, n, G, H, o, e, f int32
	var c, p, I, J, q, K, r, L, s, t, u, v, N, O, P, w int32
	var Q, R, S, T, U, x, y, g, z, A, V, h, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	var ae, af, B, ag, ah, ai, aj, ak, al int64
	_, _, _, _, _ = F, H, I, X, Z
	C = m.G0
	b = C - 96
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto e
	}
	if d < 6 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == k) == k {
		goto i
	}
e:
	Fn2501(m, 42, 37808)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = aa + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = Y + -1
	goto b
a:
	U = int32(m.ExcTag)
	al = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
d:
	if u != 0 {
		goto k
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	v = base.I32_wrap_i64(B)
	if v == 33 {
		goto n
	}
	if v == 7 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1129(m, b+64, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 7 {
		goto c
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+64))
	w = P + base.I32_trunc_sat_f64_u(ac)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	R = Q | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(R)
	goto c
i:
	if d != 33 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn1254(m, l0, b+40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
p:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = n
	G = *(*int32)(unsafe.Add(a, _consts[18]))
	if l < G {
		r = n
		goto f
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	e = *(*int32)(unsafe.Add(a, _consts[18]))
	if o <= e {
		p = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < o {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	p = c
q:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	q = Fn906(m, J, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[19])) = q
	if q != 0 {
		goto u
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	s = L + r*164 + -164
	t = b + 60
	if t == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto d
u:
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	r = K
	goto f
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn1254(m, b+80, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ad, float64(0)) != 0 {
		goto c
	}
	Fn2501(m, 42, 56936)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
l:
	x = int32(al)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 60
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == z {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn20(m, g, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = A
	goto x
}
func Fn1336(m *base.Module) int32 {
	b := m.M
	var a6, a, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var x, y, z, A, B, c, bx, by, bz, bA, C, D, E, d, F, bB int64
	var bC, G, H, I, e, J, bD, bE, K, L, N, O, f, bF, bG, P int64
	var Q, R, S, g, bH, bI, T, U, V, W, h, bJ, bK, X, Y, Z int64
	var aa, i, bL, bM, ab, ac, ad, ae, j, bN, bO, af, ag, ah, ai, k int64
	var bP, bQ, aj, ak, al, am, l, bR, bS, an, ao, ap, aq, n, bT, bU int64
	var ar, as, at, au, o, bV, bW, av, aw, ax, ay, p, bX, bY, az, aA int64
	var aB, aC, q, bZ, b0, aD, aE, aF, aG, r, b1, b2, aH, aI, aJ, aK int64
	var s, b3, b4, aL, aM, aN, aO, b5, b6, aP, b7, b8, b9, ca, cb, aQ int64
	var aR, aS, aT, t, cc, cd, aU, aV, aW, aX, u, ce, cf, aY, aZ, a0 int64
	var a1, v, cg, ch, a2, a3, a4, a5, w, ci, cj int64
	a6 = m.G0
	a = a6 - 2448
	m.G0 = a
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = x
	a7 = *(*int32)(unsafe.Add(b, _consts[45]))
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = 1
	y = 4678156993884585984
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = z
	Fn1129(m, a+2432, a+1376)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = A
	B = 4678861780837990400
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = B
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = by
	bz = *(*int64)(unsafe.Add(b, _consts[46]))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bz
	bA = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bA
	Fn1519(m, a+2368, a+1360, a+1344, a+1328, a+1312, 3)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	C = 4674215244699009024
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = D
	E = 4678863979861245952
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = E
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	F = 4678865079372873728
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bC
	Fn1519(m, a+2368, a+1296, a+1280, a+1264, a+1248, 3)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = 4676358192861544448
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = H
	I = 4678859581814734848
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = I
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e
	J = 4678860681326362624
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bE
	Fn1519(m, a+2368, a+1232, a+1216, a+1200, a+1184, 3)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = 4676359292373172224
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = L
	N = 4678866178884501504
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = O
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = f
	Fn1519(m, a+2368, a+1168, a+1152, a+1136, a+1120, 3)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = 4676361491396427776
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = Q
	R = 4678867278396129280
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = S
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	Fn1519(m, a+2368, a+1104, a+1088, a+1072, a+1056, 3)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = 4676363690419683328
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = U
	V = 4678868377907757056
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = h
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bK
	Fn1519(m, a+2368, a+1040, a+1024, a+1008, a+992, 3)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = 4676365889442938880
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	Z = 4678888169117057024
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bM
	Fn1519(m, a+2368, a+976, a+960, a+944, a+928, 3)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = 4676368088466194432
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ac
	ad = 4678849686210084864
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ae
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bO
	Fn1519(m, a+2368, a+912, a+896, a+880, a+864, 3)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = 4676369187977822208
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ag
	ah = 4678850785721712640
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ai
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bQ
	Fn1519(m, a+2368, a+848, a+832, a+816, a+800, 3)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = 4676370287489449984
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ak
	al = 4678851885233340416
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = am
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = l
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bS
	Fn1519(m, a+2368, a+784, a+768, a+752, a+736, 3)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = 4676371387001077760
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ao
	ap = 4678852984744968192
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aq
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bU
	Fn1519(m, a+2368, a+720, a+704, a+688, a+672, 3)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = 4676372486512705536
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = as
	at = 4678854084256595968
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = au
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bW
	Fn1519(m, a+2368, a+656, a+640, a+624, a+608, 3)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = 4676373586024333312
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aw
	ax = 4678855183768223744
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ay
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bY
	Fn1519(m, a+2368, a+592, a+576, a+560, a+544, 3)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	az = 4676374685535961088
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aA
	aB = 4678856283279851520
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aC
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b0
	Fn1519(m, a+2368, a+528, a+512, a+496, a+480, 3)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = 4676375785047588864
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aE
	aF = 4678857382791479296
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aG
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b2
	Fn1519(m, a+2368, a+464, a+448, a+432, a+416, 3)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aH = 4676376884559216640
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aI
	aJ = 4678858482303107072
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aK
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b4
	Fn1519(m, a+2368, a+400, a+384, a+368, a+352, 3)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aL = 4676017344256933888
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aM
	aN = 4678862880349618176
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aO
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	Fn1516(m, a+2368, a+336, a+320, a+304, 10)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4644477853214179328
	bq = Fn1337(m)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(bq)
	aP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	Fn1516(m, a+2368, a+288, a+272, a+256, 0)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aQ = 4676377984070844416
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	aS = 4678866178884501504
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aT
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cd
	Fn1519(m, a+2368, a+240, a+224, a+208, a+192, 3)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aU = 4676379083582472192
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aV
	aW = 4678867278396129280
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aX
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cf
	Fn1519(m, a+2368, a+176, a+160, a+144, a+128, 3)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aY = 4676380183094099968
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	a0 = 4678868377907757056
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ch
	Fn1519(m, a+2368, a+112, a+96, a+80, a+64, 3)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	a2 = 4676381282605727744
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a3
	a4 = 4678888169117057024
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a5
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cj
	Fn1519(m, a+2368, a+48, a+32, a+16, a, 3)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = a + 2448
	return 57656
a:
	return 0
}
func Fn1716(m *base.Module) {
	a := m.M
	var w, ar, b, as, x, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, D, E, C, y, aY, aZ, a0, a1, z, a2, F int32
	var a3, G, a4, a5, a6, a7, a8, a9 int32
	var i, H, I, ba, bb, j, J, K, bc, bd, k, L, N, be, bf, l int64
	var O, P, bg, bh, n, Q, R, bi, bj, o, S, T, bk, bl, p, U int64
	var V, bm, bn, A, d, e, W, X, Y, bo, bp, q, Z, aa, bq, br int64
	var r, ab, ac, ad, f, bs, bt, ae, af, g, bu, bv, ag, ah, B, h int64
	var bw, bx, ai, by, bz, bA, s, aj, ak, bB, bC, t, al, am, bD, bE int64
	var u, an, ao, bF, bG, v, ap, aq, bH, bI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = au, aw, aA, aC, aF, aH, aJ, aL, aP, aR, aT, aV
	w = 0
	ar = m.G0
	b = ar - 1648
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[42])) = w
	*(*int32)(unsafe.Add(a, _consts[48])) = w
	*(*int32)(unsafe.Add(a, _consts[49])) = w
	*(*int32)(unsafe.Add(a, _consts[50])) = w
	*(*int32)(unsafe.Add(a, _consts[51])) = w
	*(*int32)(unsafe.Add(a, _consts[52])) = w
	*(*int32)(unsafe.Add(a, _consts[53])) = w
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
	Fn1371(m, b+1632, b+800, b+784, b+768)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = 0
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[54])) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[55])) = bb
	*(*int32)(unsafe.Add(a, _consts[56])) = x
	*(*int32)(unsafe.Add(a, _consts[57])) = x
	*(*int32)(unsafe.Add(a, _consts[58])) = x
	*(*int32)(unsafe.Add(a, _consts[59])) = x
	*(*int32)(unsafe.Add(a, _consts[41])) = x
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
	Fn1371(m, b+1632, b+752, b+736, b+720)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[60])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[61])) = bd
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	L = 4679034404163551232
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	Fn1371(m, b+1632, b+704, b+688, b+672)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	be = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[62])) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[63])) = bf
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
	Fn1371(m, b+1632, b+656, b+640, b+624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[64])) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[65])) = bh
	*(*int32)(unsafe.Add(a, _consts[66])) = ay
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
	Fn1371(m, b+1632, b+608, b+592, b+576)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[47])) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[46])) = bj
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o
	S = 4679181738721673216
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	Fn1371(m, b+1632, b+560, b+544, b+528)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[67])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[68])) = bl
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	U = 4679188335791439872
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	Fn1371(m, b+1632, b+512, b+496, b+480)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = 0
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[69])) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[70])) = bn
	A = 2
	*(*int64)(unsafe.Add(a, _consts[71])) = A
	d = 0
	*(*int64)(unsafe.Add(a, _consts[72])) = d
	e = 1
	*(*int64)(unsafe.Add(a, _consts[73])) = e
	*(*int64)(unsafe.Add(a, _consts[74])) = d
	*(*int64)(unsafe.Add(a, _consts[75])) = A
	*(*int64)(unsafe.Add(a, _consts[76])) = d
	*(*int64)(unsafe.Add(a, _consts[77])) = e
	*(*int64)(unsafe.Add(a, _consts[78])) = d
	*(*int64)(unsafe.Add(a, _consts[79])) = d
	*(*int64)(unsafe.Add(a, _consts[80])) = e
	*(*int64)(unsafe.Add(a, _consts[81])) = d
	*(*int64)(unsafe.Add(a, _consts[82])) = e
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	*(*int32)(unsafe.Add(a, _consts[85])) = c
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int32)(unsafe.Add(a, _consts[89])) = c
	*(*int32)(unsafe.Add(a, _consts[90])) = c
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	*(*int64)(unsafe.Add(a, _consts[93])) = e
	*(*int64)(unsafe.Add(a, _consts[94])) = d
	*(*int64)(unsafe.Add(a, _consts[95])) = e
	*(*int64)(unsafe.Add(a, _consts[96])) = d
	*(*int64)(unsafe.Add(a, _consts[97])) = e
	*(*int64)(unsafe.Add(a, _consts[98])) = d
	*(*int64)(unsafe.Add(a, _consts[99])) = e
	*(*int64)(unsafe.Add(a, _consts[100])) = d
	*(*int64)(unsafe.Add(a, _consts[101])) = e
	*(*int64)(unsafe.Add(a, _consts[102])) = d
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	*(*int64)(unsafe.Add(a, _consts[109])) = e
	*(*int64)(unsafe.Add(a, _consts[110])) = d
	*(*int32)(unsafe.Add(a, _consts[111])) = c
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	*(*int64)(unsafe.Add(a, _consts[113])) = e
	*(*int64)(unsafe.Add(a, _consts[114])) = d
	*(*int64)(unsafe.Add(a, _consts[115])) = e
	*(*int64)(unsafe.Add(a, _consts[116])) = d
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	*(*int64)(unsafe.Add(a, _consts[119])) = e
	*(*int64)(unsafe.Add(a, _consts[120])) = d
	*(*int32)(unsafe.Add(a, _consts[121])) = c
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	*(*int64)(unsafe.Add(a, _consts[123])) = e
	*(*int64)(unsafe.Add(a, _consts[124])) = d
	*(*int64)(unsafe.Add(a, _consts[125])) = e
	*(*int64)(unsafe.Add(a, _consts[126])) = d
	*(*int64)(unsafe.Add(a, _consts[127])) = e
	*(*int64)(unsafe.Add(a, _consts[128])) = d
	*(*int32)(unsafe.Add(a, _consts[129])) = c
	*(*int64)(unsafe.Add(a, _consts[130])) = A
	*(*int64)(unsafe.Add(a, _consts[131])) = d
	*(*int64)(unsafe.Add(a, _consts[132])) = e
	*(*int64)(unsafe.Add(a, _consts[133])) = d
	*(*int64)(unsafe.Add(a, _consts[134])) = A
	*(*int64)(unsafe.Add(a, _consts[135])) = d
	*(*int64)(unsafe.Add(a, _consts[136])) = e
	*(*int64)(unsafe.Add(a, _consts[137])) = d
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	*(*int32)(unsafe.Add(a, _consts[139])) = c
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*int64)(unsafe.Add(a, _consts[142])) = e
	*(*int64)(unsafe.Add(a, _consts[143])) = d
	*(*int32)(unsafe.Add(a, _consts[144])) = c
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	*(*int32)(unsafe.Add(a, _consts[146])) = c
	*(*int64)(unsafe.Add(a, _consts[147])) = e
	*(*int64)(unsafe.Add(a, _consts[148])) = d
	*(*int32)(unsafe.Add(a, _consts[149])) = c
	*(*int64)(unsafe.Add(a, _consts[150])) = e
	*(*int64)(unsafe.Add(a, _consts[151])) = d
	*(*int64)(unsafe.Add(a, _consts[152])) = e
	*(*int64)(unsafe.Add(a, _consts[153])) = d
	*(*int32)(unsafe.Add(a, _consts[154])) = c
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	*(*int32)(unsafe.Add(a, _consts[156])) = c
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	*(*int64)(unsafe.Add(a, _consts[158])) = 72
	*(*int64)(unsafe.Add(a, _consts[159])) = 4697255029822717952
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	X = 4678149297303191552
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
	Fn986(m, b+1632, b+464, b+448, b+432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[160])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[161])) = bp
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q
	Z = 4674545098187341824
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	Fn1371(m, b+1632, b+416, b+400, b+384)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[162])) = -1
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[163])) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[164])) = br
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	ab = 4674896941908230144
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	Fn1371(m, b+1632, b+368, b+352, b+336)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	ad = 1
	*(*int64)(unsafe.Add(a, _consts[165])) = ad
	f = 0
	*(*int64)(unsafe.Add(a, _consts[166])) = f
	*(*int64)(unsafe.Add(a, _consts[167])) = ad
	*(*int64)(unsafe.Add(a, _consts[168])) = f
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[25])) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[24])) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	ae = 4675334547536084992
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	Fn1371(m, b+1632, b+320, b+304, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	g = 0
	*(*int64)(unsafe.Add(a, _consts[169])) = g
	*(*int64)(unsafe.Add(a, _consts[170])) = g
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[171])) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[172])) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g
	ag = 4676194365629005824
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn1371(m, b+1632, b+272, b+256, b+240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	B = 195
	*(*int64)(unsafe.Add(a, _consts[173])) = B
	h = 0
	*(*int64)(unsafe.Add(a, _consts[174])) = h
	*(*int64)(unsafe.Add(a, _consts[175])) = B
	*(*int64)(unsafe.Add(a, _consts[176])) = h
	*(*int64)(unsafe.Add(a, _consts[177])) = 1
	*(*int64)(unsafe.Add(a, _consts[178])) = h
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[179])) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[180])) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int32)(unsafe.Add(a, _consts[181])) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	ai = 4676398874791772160
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	by = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn1371(m, b+1632, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[182])) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[183])) = bA
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	aj = 4676404372349911040
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1371(m, b+1632, b+176, b+160, b+144)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[184])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[185])) = bC
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	al = 4676418666001072128
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1371(m, b+1632, b+128, b+112, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[186])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[187])) = bE
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	an = 4676424163559211008
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1371(m, b+1632, b+80, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[188])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[189])) = bG
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	ap = 4676429661117349888
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn1371(m, b+1632, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[190])) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[191])) = bI
	D = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[8]))))
	C = D * 12
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if uint32(aY) <= uint32(y) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = y + E
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	a0 = 37
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(y)>>4)))) = uint8(a0)
	z = y
c:
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a2+z))) = aX
	F = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a3 + z + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(F)
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a4+z)+4)) = 1
	Fn959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn960(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn961(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn291(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn1007(m, b+1632)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = b + 1648
		return
	}
a:
	return
b:
	a1 = Fn2503(m, E, 37)
	a = m.M
	z = a1
	goto c
}
