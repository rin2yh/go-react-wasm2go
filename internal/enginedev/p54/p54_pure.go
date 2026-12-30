package p54

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p53"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aP, b, aQ, aR, f, d, aS, aT, aU, aV, u, O, g, P, v, aW int32
	var aX, aY, Q, aZ, a0, a1, a2, n, a3, R, h, S, w, a4, a5, a6 int32
	var T, a7, a8, a9, ba, r, U, i, V, x, bb, bc, bd, W, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, X, Y, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, y, bA, bB, bC, bD, bE int32
	var c, Z, bF, bG, aa, ab, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ac, ad, b1, ae, b2 int64
	var b3, b4, b5, b6, af, k, b7, b8, b9, ca, z, cb, cc, cd, ce, A int64
	var cf, cg, ch, ci, cj, ck, ag, B, cl, ah, cm, cn, ai, s, co, l int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, aj, ak, cH, al, cI, cJ, cK, t, cL, cM, cN, cO, cP, cQ int64
	var C, cR, cS, cT, am, cU, cV, cW, cX, D, E, cY, cZ, an, ao, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, F, dc, dd, de, df int64
	var dg, G, dh, di, dj, dk, dl, ap, aq, ar, as, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, at, dC, dD, dE, dF int64
	var au, dG, H, I, av, aw, dH, dI, ax int64
	var e, ay, az, aA, aB, o, dJ, dK, dL, dM, J, dN, p, dO, aC, aD float64
	var aE, aF, K, aG, aH, aI, aJ, aK, aL, dP, dQ, aM, q, aN, L, N float64
	var aO, dR float64
	_ = a3
	aP = m.G0
	b = aP - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aQ-(b+1184)) < 131073 {
		goto p
	}
	Fn1427(m, b+1184)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
p:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	e = float64(0)
F:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	ay = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Z
	if Z != 72 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ay))))
	aA = base.F64_convert_i32_u(aS)
H:
	if base.F64_lt(e, aA) != 0 {
		goto q
	}
I:
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dz
	Fn3806(m, b+3248, b+816, 3152, 1265696)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+3256))
	if bx != 0 {
		goto J
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	if base.I32_trunc_sat_f64_u(dP) == 0 {
		q = float64(1)
		goto K
	}
J:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dB
	Fn3806(m, b+1168, b+800, 102256, 1265768)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if bz|base.I32_trunc_sat_f64_u(dQ) != 0 {
		goto L
	}
	aM = float64(1)
M:
	q = aM
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = q
	aN = float64(0)
	if base.F64_gt(q, aN)|base.F64_lt(q, aN) == 1 {
		N = q
		goto N
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	L = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = L
	at = base.I64_extend_i32_u(y) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = L
	if 1 < uint32((y+-1)&255) {
		goto O
	}
	N = L
N:
	aO = float64(0)
	if base.F64_gt(N, aO)|base.F64_lt(N, aO) != 1 {
		goto b
	}
r:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 3264
	return
a:
	return
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	aB = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(u)
	if u != 72 {
		goto P
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(e)
Q:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	P = base.I32_trunc_sat_f64_u(aB)
	v = f + P
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aW) <= uint32(g) {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aX) <= uint32(g) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+aY+g<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b1
	if base.I32_wrap_i64(ad) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(P)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b2
	Fn2157(m, b+1104, b+592, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
S:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b4
f:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b6
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a3 = base.B2i32(n != 72)
	if n != 72 {
		goto T
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if af != 1 {
		A = af
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(o)
U:
	if 2147483646 < uint32(h) {
		goto v
	}
	if base.F64_ne(o, base.F64_convert_i32_u(h)) != 0 {
		goto v
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = base.I32_trunc_sat_f64_u(dJ)
	w = f + S
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a4) <= uint32(h) {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a5) <= uint32(h) {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+a6+h<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = k
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cl
	if base.I32_wrap_i64(B) != 0 {
		ai = B
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(S)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	Fn2157(m, b+1136, b+480, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	ai = cn
W:
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	s = ai
	J = dM
	r = 1
w:
	if s == 0 {
		goto j
	}
	if s != 7 {
		goto X
	}
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto j
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	co = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = co
	dN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dN
	if n != 72 {
		goto Y
	}
	if r == 0 {
		goto x
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto y
	}
	i = base.I32_trunc_sat_f64_u(p)
Z:
	if 2147483646 < uint32(i) {
		goto z
	}
	if base.F64_ne(p, base.F64_convert_i32_u(i)) != 0 {
		goto z
	}
	dO = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = base.I32_trunc_sat_f64_u(dO)
	x = f + V
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bb) <= uint32(i) {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bc) <= uint32(i) {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+bd+i<<3)))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = l
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ak
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
	if base.I32_wrap_i64(ak) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(V)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	Fn2157(m, b+1072, b+368, i)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
ab:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cK
m:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cO
	Fn2464(m, b+1088, b+352, b+336, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cQ
	Fn3806(m, b+3248, b+304, 121432, 1265264)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = C
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cR
	if 1 < uint64(C+-1) {
		goto ac
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto A
	}
c:
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	Fn3806(m, b+3248, b+144, 121432, 1265480)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = F
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dc
	if 1 < uint64(F+-1) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	K = float64(0)
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	X = base.F64_gt(aG, K) | base.F64_lt(aG, K)
	if X != 0 {
		goto ae
	}
	aH = float64(1)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aH
	if X == 0 {
		goto n
	}
B:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = G
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	if 1 < uint64(G+-1) {
		goto ag
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto C
	}
o:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dx
j:
	aL = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aL
	e = aL
	goto F
ah:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bK
	aU = Fn3800(m, b+848, b+832)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != -1 {
		goto I
	}
	goto q
G:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	Fn2465(m, b+3248, b+864)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = az
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ab
	if aa != ab {
		goto ah
	}
	aA = az
	goto H
d:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ac
	goto e
P:
	if u&127 != 67 {
		goto ai
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	Fn1679(m, b+3248, b+656, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	goto f
s:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	O = 0
ak:
	g = O
	goto Q
aj:
	O = -1
	goto ak
t:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	Fn2471(m, b+1120, b+624, b+608)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
R:
	if j&4398046511104 != 0 {
		Q = b + 3248
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
ai:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bY
	Fn2471(m, b+3248, b+688, b+672)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b0
	goto f
h:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	goto i
D:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	s = ck
	J = dL
	r = 1
	goto w
g:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ci
	Fn2471(m, b+3248, b+544, b+528)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	s = cj
	J = dK
	r = base.B2i32(A == 1)
	goto w
T:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if n&-129 != 67 {
		A = z
		goto g
	}
	if z != 1 {
		A = z
		goto g
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ce
	Fn1679(m, b+3248, b+576, b+560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto D
u:
	if base.F64_gt(o, float64(0)) != 0 {
		goto al
	}
	R = 0
am:
	h = R
	goto U
al:
	R = -1
	goto am
v:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ca
	Fn2471(m, b+3248, b+512, b+496)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto D
V:
	if k&4398046511104 != 0 {
		T = b + 3248
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
k:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aj
	goto l
x:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cE
	Fn2471(m, b+3248, b+432, b+416)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	goto m
Y:
	if base.B2i32(n&-129 == 67)&r != 1 {
		goto x
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cy
	Fn1679(m, b+3248, b+464, b+448)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cA
	goto m
y:
	if base.F64_gt(p, float64(0)) != 0 {
		goto an
	}
	U = 0
ao:
	i = U
	goto Z
an:
	U = -1
	goto ao
z:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	Fn2471(m, b+3248, b+400, b+384)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cu
	goto m
aa:
	if l&4398046511104 != 0 {
		W = b + 3248
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
A:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(am+-1) {
		goto ap
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto c
	}
E:
	cW = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cX
	Fn3806(m, b+3248, b+256, 84560, 1265336)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	Fn3806(m, b+1056, b+240, 84576, 1265408)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	Fn41(m, b+1024, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	an = 4685055604715159552
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	Fn3633(m, b+3248, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c9
	goto j
ac:
	if C == 0 {
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cT
	bk = Fn3680(m, b+288)
	a = m.M
	if bk == 0 {
		goto c
	}
	goto A
ap:
	if am == 0 {
		goto E
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	bl = Fn3680(m, b+272)
	a = m.M
	if bl != 0 {
		goto c
	}
	goto E
n:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dg
	goto B
ad:
	if F == 0 {
		goto n
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	Y = Fn3680(m, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	if Y != 0 {
		goto aq
	}
	aI = float64(1)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aI
	if Y != 0 {
		goto B
	}
	goto n
ae:
	aH = K
	goto af
aq:
	aI = float64(0)
	goto ar
C:
	dk = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	Fn3806(m, b+1040, b+96, 84560, 1265552)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn3806(m, b+1008, b+80, 84576, 1265624)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn41(m, b+992, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ar = 4685060002761670656
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	Fn3633(m, b+3248, b+64, b+48, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dv
	goto o
ag:
	if G == 0 {
		goto o
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	br = Fn3680(m, b+112)
	a = m.M
	if br == 0 {
		goto o
	}
	goto C
L:
	aM = float64(0)
	goto M
b:
	dE = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dF
	Fn3806(m, b+3248, b+768, 84560, 1265840)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dR
	au = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dG
	Fn3806(m, b+3248, b+752, 84576, 1265912)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = I
	av = 4685063026418647040
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dI
	Fn2464(m, b+3248, b+736, b+720, b+704)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1616)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(d)+1608)) = 4607182418800017408
	goto r
O:
	if y&255 == 0 {
		goto b
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dD
	bA = Fn3680(m, b+784)
	a = m.M
	if bA != 0 {
		goto r
	}
	goto b
	goto b
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aV, b, aW, aX, z, A, aY, B, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, j, a9, ba, bb, k, bc, bd, be, bf, C, D, bg, g, bh int32
	var bi, bj, bk, h, l, bl, E, bm, bn, n, bo, bp, bq, br, bs, o int32
	var bt, bu, bv, p, bw, bx, F, G, by, H, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ int32
	var d, e, bK, bL, bM, bN, I, bO, q, bP, bQ, bR, r, bS, bT, bU int64
	var J, bV, bW, K, L, bX, bY, bZ, b0, b1, b2, c, N, b3, b4, b5 int64
	var b6, O, b7, b8, P, b9, ca, Q, cb, cc, R, S, cd, ce, cf, cg int64
	var ch, ci, T, U, cj, ck, cl, cm, cn, co, V, W, cp, cq, cr, cs int64
	var ct, cu, cv, s, cw, cx, cy, cz, cA, cB, t, cC, X, cD, cE, cF int64
	var cG, u, cH, cI, cJ, cK, Y, cL, cM, cN, cO, cP, cQ, Z, cR, cS int64
	var cT, cU, aa, v, ab, cV, cW, cX, cY, cZ, ac, w, c0, c1, c2, ad int64
	var c3, c4, c5, c6, c7, c8, ae, c9, da, db, dc, af, ag, ah, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, ai, dn, do, dp, dq, dr, ds, dt int64
	var du, f, dv, dw, dx, dy, aj, dz, x, dA, dB, dC, y, dD, dE, dF int64
	var ak, dG, dH, al, am, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, an int64
	var dS, ao, ap, aq, ar, as, at, au, av, i, dT, dU, dV, dW, aw, ax float64
	var ay, az, aA, aB, dX, dY, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL float64
	var aM, dZ, aN, aO, aP, aQ, aR, aS, aT, aU float64
	_ = a5
	aV = m.G0
	b = aV - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1056)) < 131073 {
		goto p
	}
	Fn1427(m, b+1056)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if e != d {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
q:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bP
	if 1 < uint64(q+-1) {
		goto M
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto r
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = r
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
	if 1 < uint64(r+-1) {
		goto N
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto s
	}
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(J+-1) {
		goto O
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto t
	}
d:
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a5 = base.B2i32(c == 0)
	if c == 0 {
		goto P
	}
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto e
	}
P:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if N == 0 {
		goto u
	}
	if N != 7 {
		goto e
	}
	dT = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto u
	}
e:
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	a6 = Fn3786(m, b+688, 101800, 6)
	a = m.M
	if a6 != 0 {
		goto Q
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b6
	a7 = Fn3786(m, b+672, 101784, 5)
	a = m.M
	if a7 == 0 {
		goto f
	}
Q:
	switch base.I32_wrap_i64(c) {
	case 0:
		goto R
	default:
	case 7:
		goto S
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if O == 0 {
		goto v
	}
	if O != 7 {
		goto T
	}
	dU = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dU) == 0 {
		goto v
	}
T:
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	Fn457(m, b+1024, b, b+640)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if j < 6 {
		goto g
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dV) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Fn1765(m, b+1008, b+624, b+608)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
U:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	Fn1710(m, b+1040, b+592, b+576)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
V:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cg
	if c == 0 {
		goto w
	}
	if c != 7 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto w
	}
W:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	Fn457(m, b+1024, b, b+560)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if k < 6 {
		goto h
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dW) == 0) != 0 {
		goto h
	}
	if k|128 == 195 {
		goto h
	}
	T = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = U
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	Fn1765(m, b+960, b+544, b+528)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cm
X:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cq
	Fn1710(m, b+960, b+512, b+496)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cs
w:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	s = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	if 1 < uint64(s+-1) {
		goto Y
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l9)))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto i
	}
x:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cH
	if 1 < uint64(u+-1) {
		goto Z
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto y
	}
z:
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 0 {
		goto aa
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	Fn1559(m, b+960, b+400, 3152, b+384, 1264832, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cQ
	Z = Y
ab:
	if base.I32_wrap_i64(Z) == 0 {
		goto ac
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	Fn1559(m, b+960, b+368, 102256, b+352, 1264904, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
u:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aa == 0 {
		goto ad
	}
	if aa != 7 {
		h = l5
		goto A
	}
	dX = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dX) != 0 {
		h = l5
		goto A
	}
ad:
	h = l6
A:
	v = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ab
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	l = base.I32_wrap_i64(v)
	if l != 33 {
		goto ae
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cW
	Fn1896(m, b+880, b+336)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	bl = Fn3786(m, b+320, 26696, 8)
	a = m.M
	E = base.B2i32(bl == 0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(E)
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cZ
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_eq(dY, float64(0)) != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	if l != 5 {
		goto ah
	}
	aC = float64(0)
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aC
ag:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = w
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c0
	if 1 < uint64(w+-1) {
		goto aj
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto B
	}
j:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	ae = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(ae+-1) {
		goto ak
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l9)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto C
	}
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(ah+-1) {
		goto al
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aK = float64(0)
	o = base.F64_gt(aJ, aK) | base.F64_lt(aJ, aK)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(o)
am:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bt == 0 {
		goto an
	}
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = di
	Fn1559(m, b+960, b+224, 120480, b+208, 1265048, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dm
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ai+-1) {
		goto ao
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l5)))
	aM = float64(0)
	p = base.F64_gt(aL, aM) | base.F64_lt(aL, aM)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(p)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bw == 0 {
		goto ap
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	Fn1559(m, b+960, b+176, 120736, b+160, 1265120, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = du
	f = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if f != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
G:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dA
	if 1 < uint64(x+-1) {
		goto ar
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto H
	}
k:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = y
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dD
	if 1 < uint64(y+-1) {
		goto as
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto I
	}
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(ak+-1) {
		goto at
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto m
	}
n:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	Fn461(m, b+960, l1, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
au:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 3104
	return
a:
	return
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	dS = *(*float64)(unsafe.Add(a, uint32(l7)))
	z = base.B2i32(e != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dS) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(z)
	if z != 1 {
		goto q
	}
	A = base.I32_wrap_i64(e)
	if A != 33 {
		goto av
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bL
	Fn1896(m, b+992, b+832)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	aY = Fn3786(m, b+816, 26696, 8)
	a = m.M
	B = base.B2i32(aY == 0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(B)
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bO
	goto q
av:
	B = base.B2i32(A != 6)
	goto aw
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	if base.I32_wrap_i64(e) != 5 {
		goto ax
	}
	aq = float64(0)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aq
	goto b
M:
	if q == 0 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bR
	aZ = Fn3680(m, b+800)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto r
ax:
	aq = float64(1)
	goto ay
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	if base.I32_wrap_i64(e) != 2 {
		goto az
	}
	at = float64(0)
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = at
	goto c
N:
	if r == 0 {
		goto c
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bU
	a0 = Fn3680(m, b+784)
	a = m.M
	if a0 == 0 {
		goto c
	}
	goto s
az:
	at = float64(1)
	goto aA
J:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	Fn461(m, b+960, l1, b+656)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto au
ac:
	Fn3694(m, 42, 85048)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn3694(m, 42, 85048)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn3694(m, 42, 85048)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	L = 4680685320872656896
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	bX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	Fn449(m, b+960, b, b+752, b+736)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto aB
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b2
	Fn1559(m, b+960, b+720, 86568, b+704, 1263824, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
O:
	if J == 0 {
		goto d
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	a1 = Fn3680(m, b+768)
	a = m.M
	if a1 == 0 {
		goto d
	}
	goto t
R:
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto J
	}
	goto f
S:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto f
	}
	goto J
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
	goto V
g:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
	goto U
h:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = co
	goto X
i:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cB
	Fn3806(m, b+960, b+464, 3152, 1264760)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cC
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X != 1 {
		goto aC
	}
	g = base.B2i32(t == 1) & base.F64_eq(ay, az)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_s(g)
	goto x
Y:
	if s == 0 {
		goto i
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	be = Fn3680(m, b+480)
	a = m.M
	if be != 0 {
		goto x
	}
	goto i
aC:
	C = base.I32_wrap_i64(t)
	D = base.I32_wrap_i64(X)
	if D&-129 != 67 {
		goto aD
	}
	if C&-129 == 67 {
		cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
		bg = Fn3787(m, b+448, b+432)
		a = m.M
		g = bg
		goto o
	}
aD:
	if D != C {
		g = 0
		goto o
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(ay) == base.I32_trunc_sat_f64_u(az))
	goto o
y:
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	Z = cK
	goto ab
Z:
	if u == 0 {
		goto z
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	bh = Fn3680(m, b+416)
	a = m.M
	if bh == 0 {
		goto z
	}
	goto y
ae:
	E = base.B2i32(l != 6)
	goto af
ah:
	aC = float64(1)
	goto ai
B:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ad+-1) {
		goto aE
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l5)))
	aG = float64(0)
	n = base.F64_gt(aF, aG) | base.F64_lt(aF, aG)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(n)
	goto j
aj:
	if w == 0 {
		goto j
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	bm = Fn3680(m, b+304)
	a = m.M
	if bm == 0 {
		goto j
	}
	goto B
aE:
	if base.B2i32(ad == 0) != 0 {
		n = 0
		goto K
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	bn = Fn3680(m, b+288)
	a = m.M
	n = bn
	goto K
C:
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	Fn3806(m, b+960, b+256, 120480, 1264976)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	goto am
ak:
	if ae == 0 {
		goto D
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = da
	bo = Fn3680(m, b+272)
	a = m.M
	if bo == 0 {
		goto D
	}
	goto C
al:
	if base.B2i32(ah == 0) != 0 {
		o = 0
		goto E
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = de
	bs = Fn3680(m, b+240)
	a = m.M
	o = bs
	goto E
aF:
	Fn3694(m, 42, 85048)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3694(m, 42, 85048)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn3694(m, 42, 85048)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if base.B2i32(ai == 0) != 0 {
		p = 0
		goto F
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = do
	bv = Fn3680(m, b+192)
	a = m.M
	p = bv
	goto F
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	dZ = *(*float64)(unsafe.Add(a, uint32(l8)))
	F = base.B2i32(f != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dZ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(F)
	if F != 1 {
		goto G
	}
	G = base.I32_wrap_i64(f)
	if G != 33 {
		goto aG
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dw
	Fn1896(m, b+864, b+144)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dy
	by = Fn3786(m, b+128, 26696, 8)
	a = m.M
	H = base.B2i32(by == 0)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(H)
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dz
	goto G
aG:
	H = base.B2i32(G != 6)
	goto aH
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	if base.I32_wrap_i64(f) != 5 {
		goto aI
	}
	aP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aP
	goto k
ar:
	if x == 0 {
		goto k
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	bz = Fn3680(m, b+112)
	a = m.M
	if bz == 0 {
		goto k
	}
	goto H
aI:
	aP = float64(1)
	goto aJ
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	if base.I32_wrap_i64(f) != 2 {
		goto aK
	}
	aS = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aS
	goto l
as:
	if y == 0 {
		goto l
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dF
	bA = Fn3680(m, b+96)
	a = m.M
	if bA == 0 {
		goto l
	}
	goto I
aK:
	aS = float64(1)
	goto aL
m:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	am = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	dI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn449(m, b+960, b, b+64, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD == 0 {
		goto aF
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dN
	Fn1559(m, b+960, b+32, 368, b+16, 1265192, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto n
at:
	if ak == 0 {
		goto n
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	bB = Fn3680(m, b+80)
	a = m.M
	if bB == 0 {
		goto n
	}
	goto m
	goto m
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bb, b, bc, bd, Z, c, aa, be, bf, l, j, bg, ab, n, o, ac int32
	var bh, bi, bj, bk, bl, A, B, C, bm, bn, p, q, bo, r, D, bp int32
	var bq, br, ad, ae, bs, bt, E, F, G, s, af, bu, bv, bw, bx, t int32
	var ag, by, u, bz, bA, H, I, J, bB, bC, bD, bE, bF, ah, ai, bG int32
	var bH, bI, bJ, bK, bL, aj, ak, al, K, v, bM, bN, bO, k, w, am int32
	var bP, bQ, L, N, O int32
	var d, an, ao, ap, bR, bS, aq, ar, as, bT, bU, bV, bW, at, au, bX int64
	var bY, bZ, b0, av, aw, b1, b2, b3, b4, ax, ay, b5, b6, az, aA, b7 int64
	var b8, b9, ca, cb, cc, cd, aB, ce, cf, cg, ch, ci, aC, cj, ck, cl int64
	var cm, P, cn, aD, co, cp, cq, cr, aE, aF, cs, ct, cu, cv, aG, cw int64
	var cx, cy, aH, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aI int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aJ, aK, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, aL, x, c8, c9, da, db, dc int64
	var dd, de, Q, df, h, dg, dh, R, di, aM, dj, dk, dl, dm, aN, dn int64
	var do, aO, dp, dq, aP, aQ, aR, aS, aT, dr, ds, dt, du, dv, dw, dx int64
	var aU, aV, dy, dz, dA, dB, dC, dD, dE, dF, dG, aW, aX, aY, dH, dI int64
	var dJ, dK, f, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var e, dT, S, y, dU, z, T, dV, U, V, aZ, a0, a1, a2, a3, dW float64
	var dX, W, a4, dY, X, a5, Y, a6, dZ, d0, d1, i, d2, a7, a8, d3 float64
	var a9, ba, d4, d5, d6, g, d7 float64
	bb = m.G0
	b = bb - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+1344)) < 131073 {
		goto m
	}
	Fn1427(m, b+1344)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
m:
	d = 0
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
	e = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Z + l2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = d
	an = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = an
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	ao = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ao
	Fn1978(m, b+1312, b+960, -199021106)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bS
	Fn3806(m, b+1296, b+944, 141552, 1170296)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = dT
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto x
	}
	Fn3723(m, l2)
	a = m.M
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	ar = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ar
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	as = base.I64_extend_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(l) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = S
	if j != 1 {
		goto y
	}
	if l&255 != 1 {
		goto i
	}
	if base.F64_eq(y, S) != 0 {
		goto d
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	dU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	at = base.I64_extend_i32_u(ab) & 255
	z = dU
	n = ab
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = e
	au = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = au
	T = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(o) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = T
	if n&255 != 1 {
		goto A
	}
	if o&255 != 1 {
		goto g
	}
	if base.F64_eq(z, T) != 0 {
		goto d
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bi == 0 {
		goto B
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = av
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aw
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn1559(m, b+3408, b+80, 148512, b+64, 1170368, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b4
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ay
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1559(m, b+1280, b+48, 148528, b+32, 1170440, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl == 0 {
		goto C
	}
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	A = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto n
	}
	if B&2147483519 == 67 {
		goto n
	}
	dV = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dV) != 0) != 0 {
		C = A
		goto D
	}
n:
	C = b
D:
	b9 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
c:
	m.G0 = b + 3424
	return
a:
	return
d:
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	Fn3806(m, b+1328, b+864, 148512, 1170512)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	aB = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aB
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cd
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(p) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = U
	if q != 1 {
		goto E
	}
	r = base.B2i32(p&255 == 1) & base.F64_eq(V, U)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_s(r)
	if r == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aZ
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = base.I64_extend_i32_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(D)
	if uint32(D) < 3 {
		goto j
	}
	Fn3723(m, l2)
	a = m.M
j:
	Fn528(m, b+1104, l2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aC+-1) {
		goto F
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto p
	}
e:
	aG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	dX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dX
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aG
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = W
	a4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aH != 1 {
		goto G
	}
	if s != 1 {
		goto f
	}
	if base.F64_ne(a4, W) != 0 {
		goto f
	}
q:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cE
H:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cI
	Fn3806(m, b+3408, b+688, 148464, 1354472)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	bw = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	X = base.F64_convert_i32_u(base.B2i32(bw != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dY) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = X
	a5 = float64(0)
	if base.F64_gt(X, a5)|base.F64_lt(X, a5) != 0 {
		goto I
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	Fn3806(m, b+1216, b+672, 148488, 1354544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = Y
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if aI != 1 {
		goto J
	}
	u = base.B2i32(t != 1) | base.F64_ne(a6, Y)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(u)
I:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	Fn1094(m, b+1232, l2, b+624, b+608, b+592)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if cV != 1 {
		goto r
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_ne(dZ, float64(0)) != 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA == 0 {
		goto K
	}
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cX
	H = b + 576
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto s
	}
	if I&2147483519 == 67 {
		goto s
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d0) != 0) != 0 {
		J = H
		goto L
	}
s:
	J = b + 560
L:
	cY = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto c
y:
	if j&127 != 67 {
		goto M
	}
	if l&127 == 67 {
		goto N
	}
M:
	if j != l&255 {
		at = as
		z = y
		n = j
		goto z
	}
	if base.I32_trunc_sat_f64_u(y) != base.I32_trunc_sat_f64_u(S) {
		goto i
	}
	goto d
N:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bg = Fn3787(m, b+928, b+912)
	a = m.M
	if bg != 0 {
		goto d
	}
	goto i
A:
	if n&127 != 67 {
		goto O
	}
	if o&127 == 67 {
		goto P
	}
O:
	ac = 255
	if n&ac != o&ac {
		goto g
	}
	if base.I32_trunc_sat_f64_u(z) == base.I32_trunc_sat_f64_u(T) {
		goto d
	}
	goto g
P:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b0
	bh = Fn3787(m, b+896, b+880)
	a = m.M
	if bh != 0 {
		goto d
	}
	goto g
B:
	Fn3694(m, 42, 85048)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
E:
	if q&127 != 67 {
		goto Q
	}
	if p&127 == 67 {
		cf = *(*int64)(unsafe.Add(a, uint32(b)+3400))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(b)+3408))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(b)+3416))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = ci
		bo = Fn3787(m, b+848, b+832)
		a = m.M
		r = bo
		goto o
	}
Q:
	if q != p&255 {
		*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 0
		goto j
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(U))
	goto o
p:
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	Fn3806(m, b+3408, b+800, 148512, 1354400)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = P
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cn
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if P != 1 {
		goto R
	}
	if aD != 1 {
		goto h
	}
	if base.F64_eq(a3, a2) != 0 {
		goto e
	}
h:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt == 0 {
		goto S
	}
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ct
	E = b + 752
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F < 6 {
		goto t
	}
	if F&2147483519 == 67 {
		goto t
	}
	dW = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dW) != 0) != 0 {
		G = E
		goto T
	}
t:
	G = b + 736
T:
	cu = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto c
F:
	if aC == 0 {
		goto e
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	bq = Fn3680(m, b+816)
	a = m.M
	if bq == 0 {
		goto e
	}
	goto p
R:
	ad = base.I32_wrap_i64(aD)
	ae = base.I32_wrap_i64(P)
	if ae&-129 != 67 {
		goto U
	}
	if ad&-129 == 67 {
		goto V
	}
U:
	if ae != ad {
		goto h
	}
	if base.I32_trunc_sat_f64_u(a3) == base.I32_trunc_sat_f64_u(a2) {
		goto e
	}
	goto h
V:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	bs = Fn3787(m, b+784, b+768)
	a = m.M
	if bs != 0 {
		goto e
	}
	goto h
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 0
	goto H
G:
	af = base.I32_wrap_i64(aH)
	if af&-129 != 67 {
		goto W
	}
	if s&127 == 67 {
		goto X
	}
W:
	if af != s {
		goto f
	}
	if base.I32_trunc_sat_f64_u(a4) == base.I32_trunc_sat_f64_u(W) {
		goto q
	}
	goto f
X:
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cC
	bu = Fn3787(m, b+720, b+704)
	a = m.M
	if bu == 0 {
		goto f
	}
	goto q
J:
	ag = base.I32_wrap_i64(aI)
	if ag&-129 != 67 {
		goto Y
	}
	if t&127 == 67 {
		cL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
		cM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = cM
		cN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = cN
		cO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
		by = Fn3787(m, b+656, b+640)
		a = m.M
		u = base.B2i32(by == 0)
		goto k
	}
Y:
	if ag != t {
		u = 1
		goto k
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(a6) != base.I32_trunc_sat_f64_u(Y))
	goto k
r:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	Fn225(m, b+3408, l2, b+544, b+528, b+512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c7
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = d1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c8
	Fn2475(m, b+1280, b+496, b+480)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dc
	Fn228(m, b+3408, l2, b+464, b+448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	Fn3806(m, b+3408, b+432, 148512, 1354616)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	df = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = df
	i = float64(0)
	h = 7
	if Q == 0 {
		g = i
		f = h
		goto b
	}
	if Q != 7 {
		goto Z
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		g = i
		f = h
		goto b
	}
Z:
	dg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dh
	Fn3806(m, b+3408, b+416, 148512, 1354688)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	di = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = di
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if R != 1 {
		goto aa
	}
	if aM != 1 {
		g = i
		f = h
		goto b
	}
	if base.F64_eq(a8, a7) != 0 {
		goto l
	}
	g = i
	f = h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = g
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 0 {
		goto ab
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	L = b + 112
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N < 6 {
		goto u
	}
	if N&2147483519 == 67 {
		goto u
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d7) != 0) != 0 {
		O = L
		goto ac
	}
u:
	O = b + 96
ac:
	dP = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aN
	d3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = d3
	if aN != 6 {
		goto ad
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	Fn1927(m, b+1040, b+288)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aO+-1) {
		goto ae
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto v
	}
w:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[33]))))
	K = aj * 12
	v = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	if uint32(bM) <= uint32(v) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34]))) = v + al
	bN = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(v)>>4)))) = uint8(ak)
	k = v
ag:
	w = Z + k
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dG
	Fn3768(m, k, am, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(k)
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aX
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	Fn1776(m, b+1248, b+160, b+144, b+128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
ah:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	g = d6
	f = dK
	goto b
aa:
	ah = base.I32_wrap_i64(aM)
	ai = base.I32_wrap_i64(R)
	if ai&-129 != 67 {
		goto ai
	}
	if ah&-129 == 67 {
		goto aj
	}
ai:
	if ai != ah {
		g = i
		f = h
		goto b
	}
	if base.I32_trunc_sat_f64_u(a8) == base.I32_trunc_sat_f64_u(a7) {
		goto l
	}
	g = i
	f = h
	goto b
aj:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dm
	bG = Fn3787(m, b+400, b+384)
	a = m.M
	if bG == 0 {
		g = i
		f = h
		goto b
	}
	goto l
ad:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dx
	Fn3806(m, b+1184, b+368, 86128, 1687472)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dD
	Fn2469(m, b+3408, b+352, b+336, b+320, b+304)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	g = d5
	f = dE
	goto b
v:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	Fn3806(m, b+3408, b+256, 86128, 1354760)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d4
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aR
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	Fn2469(m, b+1248, b+240, b+224, b+208, b+192)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ah
ae:
	if aO == 0 {
		goto w
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	bH = Fn3680(m, b+272)
	a = m.M
	if bH == 0 {
		goto w
	}
	goto v
af:
	bO = Fn3696(m, al, ak)
	a = m.M
	k = bO
	goto ag
ab:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
	goto c
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, h, d, e, x, f, g, y, i, j, k, z, A int32
	var l, B, C, D, E, n, F, G int32
	var o, H, I, J, K, p, q, L, c, r, s, N, O, P, Q, R int64
	var S, T, U, V, W, t int64
	var X, Y, Z float64
	u = m.G0
	b = u - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+336)) < 131073 {
		goto b
	}
	Fn1427(m, b+336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if H == 7 {
		goto d
	}
	e = h
e:
	if e == 0 {
		f = h
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = x
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + y
	j = g & 65535
	k = j << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Y = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn3806(m, b+304, b+144, 146088, 1432520)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = d + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Z = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Z
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	D = Fn3674(m, B, 6)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = D + E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 220
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn529(m, b+176, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
i:
	m.G0 = b + 2384
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(X)
	goto e
c:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1554(m, b+288, b+160, 172672, 1432448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto i
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cM, b, cN, cO, al, d, z, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, am, an, c0, ao, c1, A, ap, aq, c2, ar, c3, B, as, at int32
	var c4, au, c5, C, av, aw, c6, ax, c7, D, ay, az, c8, aA, c9, E int32
	var aB, aC, da, aD, db, F, aE, aF, dc, dd, de, aG, aH, df, aI, dg int32
	var G, aJ, aK, dh, aL, di, H, aM, aN, dj, aO, dk, I, aP, aQ, dl int32
	var aR, dm, J, aS, aT, dn, aU, do, K, aV, aW, dp, aX, dq, L, aY int32
	var aZ, dr, ds, a0, a1, a2, N, y, dt, du, dv, e, x, a3, dw, dx int32
	var dy, dz, a4, a5, dA, a6, dB, O, a7, a8, dC, a9, dD, P, ba, bb int32
	var dE, bc, dF, Q, bd, be, dG, bf, dH, R, bg, bh, dI, bi, dJ, S int32
	var bj, bk, dK int32
	var c, dL, dM, dN, dO, dP, dQ, dR, dS, bl, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, bm, d7, d8, bn, bo, d9, ea, eb int64
	var bp, bq, br, bs, bt, bu, T, bv, bw, bx, by, bz, U, bA, bB, bC int64
	var bD, bE, V, bF, bG, bH, bI, bJ, W, bK, bL, bM, X, bN, bO, bP int64
	var Y, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, bQ, bR, bS, bT int64
	var bU, bV, Z, bW, bX, bY, bZ, b0, aa, b1, b2, b3, b4, b5, ab, b6 int64
	var b7, b8, b9, ca, ac, cb, cc, cd, ad, ce, cf, cg, ae, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, ch, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var ci, cj, eV, eW, ck, cl, cm, cn, co, cp, af, cq, cr, cs, ct, cu int64
	var ag, cv, cw, cx, cy, cz, ah, cA, cB, cC, ai, cD, cE, cF, aj, eX int64
	var eY, eZ, e0, e1, e2, cG int64
	var ak, cH, e3, e4, cI, cJ, cK, cL, e5, f, g, h, i, j, k, e6 float64
	var l, n, o, p, q, r, e7, e8, e9, s, t, u, v, w float64
	cM = m.G0
	b = cM - 3040
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cN-(b+976)) < 131073 {
		goto n
	}
	Fn1427(m, b+976)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
n:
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	d = al + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ak = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto ad
	}
	cH = float64(0)
	if base.F64_gt(ak, cH)|base.F64_lt(ak, cH) == 1 {
		goto o
	}
b:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	m.G0 = b + 3040
	return
a:
	return
o:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dN != 1 {
		goto p
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dO != 1 {
		goto p
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(e3, e4) == 0 {
		goto q
	}
	goto b
ad:
	if z&255 == 0 {
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dM
	cP = Fn3680(m, b+560)
	a = m.M
	if cP == 0 {
		goto b
	}
	goto o
q:
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bl+-1) {
		goto ae
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l5)))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto r
	}
s:
	eT = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	Fn3806(m, b+960, b+64, 84560, 1478096)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	Fn3806(m, b+928, b+48, 135360, 1478168)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	eV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	s = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	t = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto c
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto af
	}
	cn = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cn) {
		goto ag
	}
	co = cn
ah:
	af = co
t:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = cq + -1
	if 3 < uint64(cr) {
		goto d
	}
	switch base.I32_wrap_i64(cr) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ai
	}
	cs = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cs) {
		goto aj
	}
	ct = cs
ak:
	ag = ct
u:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cw = cv + -1
	if 3 < uint64(cw) {
		goto e
	}
	switch base.I32_wrap_i64(cw) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto al
	}
	cx = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(cx) {
		goto am
	}
	cy = cx
an:
	ah = cy
v:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	switch a4 + -1 {
	case 0:
		goto ao
	default:
	case 3:
		goto ap
	}
aq:
	ai = base.I64_extend_i32_u(a4)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
w:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	switch a5 + -1 {
	case 0:
		goto ar
	default:
	case 3:
		goto as
	}
at:
	aj = base.I64_extend_i32_u(a5)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
x:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	eX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e2
	Fn2513(m, b+3024, b+32, b+16, b, 6, b+576)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
p:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dS
	cQ = Fn3800(m, b+544, b+528)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ < 1 {
		goto b
	}
	goto q
r:
	dV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dY
	Fn3806(m, b+944, b+496, 145608, 1477664)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d2
	Fn3806(m, b+912, b+480, 84560, 1477736)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d4
	Fn3806(m, b+896, b+464, 135360, 1477808)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if cW != 6 {
		goto au
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d6
	Fn1927(m, b+800, b+368)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(bm+-1) {
		goto av
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto y
	}
z:
	et = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = et
	eu = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eu
	Fn3806(m, b+864, b+256, 84560, 1478024)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ev
	e7 = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e7
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ew
	e8 = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e8
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	a1 = 72
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[33]))))
	N = a0 * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	dt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	if uint32(dt) <= uint32(y) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34]))) = y + a2
	du = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(y)>>4)))) = uint8(a1)
	e = y
ax:
	x = al + e
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ey
	Fn3768(m, e, a3, b+240)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eA
	Fn3768(m, e, 1, b+224)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eC
	Fn3768(m, e, 2, b+208)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eE
	Fn3768(m, e, 3, b+192)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eG
	Fn3768(m, e, 4, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 6
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = -536561674195632
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(e)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	eH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eL
	Fn1776(m, b+3024, b+160, b+144, b+128)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
ay:
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e9
az:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	Fn2464(m, b+3024, b+112, b+96, b+80)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
ae:
	if bl == 0 {
		goto s
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dU
	cS = Fn3680(m, b+512)
	a = m.M
	if cS == 0 {
		goto s
	}
	goto r
au:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	Fn3806(m, b+3024, b+448, 86128, 1693664)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ek
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e6
	el = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	em = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = em
	Fn3806(m, b+3024, b+432, 84560, 1693736)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	l = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	n = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	o = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto f
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aA
	}
	bT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bT) {
		goto aB
	}
	bU = bT
aC:
	Z = bU
A:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bX = bW + -1
	if 3 < uint64(bX) {
		goto g
	}
	switch base.I32_wrap_i64(bX) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aD
	}
	bY = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bY) {
		goto aE
	}
	bZ = bY
aF:
	aa = bZ
B:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aa
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto h
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aG
	}
	b3 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(b3) {
		goto aH
	}
	b4 = b3
aI:
	ab = b4
C:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b7 = b6 + -1
	if 3 < uint64(b7) {
		goto i
	}
	switch base.I32_wrap_i64(b7) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aJ
	}
	b8 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(b8) {
		goto aK
	}
	b9 = b8
aL:
	ac = b9
D:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	switch aH + -1 {
	case 0:
		goto aM
	default:
	case 3:
		goto aN
	}
aO:
	ad = base.I64_extend_i32_u(aH)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	switch aG + -1 {
	case 0:
		goto aP
	default:
	case 3:
		goto aQ
	}
aR:
	ae = base.I64_extend_i32_u(aG)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	en = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = es
	Fn2513(m, b+880, b+416, b+400, b+384, 7, b+640)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto az
y:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn3806(m, b+3024, b+336, 86128, 1477880)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d9
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e5
	ea = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	eb = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eb
	Fn3806(m, b+3024, b+320, 84560, 1477952)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bp
	f = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	g = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	h = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	br = bq + -1
	if 3 < uint64(br) {
		goto j
	}
	switch base.I32_wrap_i64(br) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aS
	}
	bs = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bs) {
		goto aT
	}
	bt = bs
aU:
	T = bt
G:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bw = bv + -1
	if 3 < uint64(bw) {
		goto k
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aV
	}
	bx = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bx) {
		goto aW
	}
	by = bx
aX:
	U = by
H:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = U
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = bA + -1
	if 3 < uint64(bB) {
		goto l
	}
	switch base.I32_wrap_i64(bB) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aY
	}
	bC = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bC) {
		goto aZ
	}
	bD = bC
a0:
	V = bD
I:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto m
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a1
	}
	bH = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bH) {
		goto a2
	}
	bI = bH
a3:
	W = bI
J:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	switch am + -1 {
	case 0:
		goto a4
	default:
	case 3:
		goto a5
	}
a6:
	X = base.I64_extend_i32_u(am)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
K:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	switch an + -1 {
	case 0:
		goto a7
	default:
	case 3:
		goto a8
	}
a9:
	Y = base.I64_extend_i32_u(an)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
L:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = -536561674195632
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Y
	ec = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eh
	Fn2513(m, b+3024, b+304, b+288, b+272, 7, b+728)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ay
av:
	if bm == 0 {
		goto z
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d8
	cX = Fn3680(m, b+352)
	a = m.M
	if cX == 0 {
		goto z
	}
	goto y
j:
	T = bq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto G
aS:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
ba:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bb:
	T = base.I64_extend_i32_u(aq) | -2212217395085312
	goto G
aT:
	bt = 9221120237041090560
	goto aU
M:
	c0 = 0
	ao = Fn3674(m, c0, 4)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ao + c1
	bu = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(bu) < 4294967296 {
		goto bc
	}
	ap = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	aq = ao
	goto bb
bc:
	ap = 1
	goto bd
k:
	U = bv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto H
aV:
	if base.F64_ge(i, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
be:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bf:
	U = base.I64_extend_i32_u(at) | -2212217395085312
	goto H
aW:
	by = 9221120237041090560
	goto aX
N:
	c2 = 0
	ar = Fn3674(m, c2, 4)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ar + c3
	bz = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(i, float64(0))
	if uint64(bz) < 4294967296 {
		goto bg
	}
	as = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	at = ar
	goto bf
bg:
	as = 1
	goto bh
l:
	V = bA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto I
aY:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto l
	}
bi:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bj:
	V = base.I64_extend_i32_u(aw) | -2212217395085312
	goto I
aZ:
	bD = 9221120237041090560
	goto a0
O:
	c4 = 0
	au = Fn3674(m, c4, 4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = au + c5
	bE = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(j, float64(0))
	if uint64(bE) < 4294967296 {
		goto bk
	}
	av = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	aw = au
	goto bj
bk:
	av = 1
	goto bl
m:
	W = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto J
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto m
	}
bm:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bn:
	W = base.I64_extend_i32_u(az) | -2212217395085312
	goto J
a2:
	bI = 9221120237041090560
	goto a3
P:
	c6 = 0
	ax = Fn3674(m, c6, 4)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ax + c7
	bJ = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(k, float64(0))
	if uint64(bJ) < 4294967296 {
		goto bo
	}
	ay = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ay
	az = ax
	goto bn
bo:
	ay = 1
	goto bp
a5:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto a6
	}
bq:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	aC = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
br:
	X = base.I64_extend_i32_u(aC) | -2212217395085312
	goto K
a4:
	bK = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bK) {
		goto bs
	}
	bL = bK
bt:
	X = bL
	goto K
bs:
	bL = 9221120237041090560
	goto bt
Q:
	c8 = 0
	aA = Fn3674(m, c8, 4)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aA + c9
	bM = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(bM) < 4294967296 {
		goto bu
	}
	aB = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aB
	aC = aA
	goto br
bu:
	aB = 1
	goto bv
a8:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto a9
	}
bw:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bx:
	Y = base.I64_extend_i32_u(aF) | -2212217395085312
	goto L
a7:
	bN = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bN) {
		goto by
	}
	bO = bN
bz:
	Y = bO
	goto L
by:
	bO = 9221120237041090560
	goto bz
R:
	da = 0
	aD = Fn3674(m, da, 4)
	a = m.M
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aD + db
	bP = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(g, float64(0))
	if uint64(bP) < 4294967296 {
		goto bA
	}
	aE = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aE
	aF = aD
	goto bx
bA:
	aE = 1
	goto bB
f:
	Z = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto A
aA:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
bC:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bD:
	Z = base.I64_extend_i32_u(aK) | -2212217395085312
	goto A
aB:
	bU = 9221120237041090560
	goto aC
S:
	df = 0
	aI = Fn3674(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aI + dg
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(l, float64(0))
	if uint64(bV) < 4294967296 {
		goto bE
	}
	aJ = 2
bF:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	aK = aI
	goto bD
bE:
	aJ = 1
	goto bF
g:
	aa = bW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto B
aD:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
bG:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bH:
	aa = base.I64_extend_i32_u(aN) | -2212217395085312
	goto B
aE:
	bZ = 9221120237041090560
	goto aF
T:
	dh = 0
	aL = Fn3674(m, dh, 4)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aL + di
	b0 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(p, float64(0))
	if uint64(b0) < 4294967296 {
		goto bI
	}
	aM = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aM
	aN = aL
	goto bH
bI:
	aM = 1
	goto bJ
h:
	ab = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto C
aG:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto h
	}
bK:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bL:
	ab = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto C
aH:
	b4 = 9221120237041090560
	goto aI
U:
	dj = 0
	aO = Fn3674(m, dj, 4)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aO + dk
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(q, float64(0))
	if uint64(b5) < 4294967296 {
		goto bM
	}
	aP = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aP
	aQ = aO
	goto bL
bM:
	aP = 1
	goto bN
i:
	ac = b6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto D
aJ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto i
	}
bO:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	aT = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bP:
	ac = base.I64_extend_i32_u(aT) | -2212217395085312
	goto D
aK:
	b9 = 9221120237041090560
	goto aL
V:
	dl = 0
	aR = Fn3674(m, dl, 4)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aR + dm
	ca = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(r, float64(0))
	if uint64(ca) < 4294967296 {
		goto bQ
	}
	aS = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aS
	aT = aR
	goto bP
bQ:
	aS = 1
	goto bR
aN:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto aO
	}
bS:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	aW = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bT:
	ad = base.I64_extend_i32_u(aW) | -2212217395085312
	goto E
aM:
	cb = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cb) {
		goto bU
	}
	cc = cb
bV:
	ad = cc
	goto E
bU:
	cc = 9221120237041090560
	goto bV
W:
	dn = 0
	aU = Fn3674(m, dn, 4)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aU + do
	cd = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(o, float64(0))
	if uint64(cd) < 4294967296 {
		goto bW
	}
	aV = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aV
	aW = aU
	goto bT
bW:
	aV = 1
	goto bX
aQ:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto aR
	}
bY:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bZ:
	ae = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto F
aP:
	ce = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ce) {
		goto b0
	}
	cf = ce
b1:
	ae = cf
	goto F
b0:
	cf = 9221120237041090560
	goto b1
X:
	dp = 0
	aX = Fn3674(m, dp, 4)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	L = aX + dq
	cg = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(n, float64(0))
	if uint64(cg) < 4294967296 {
		goto b2
	}
	aY = 2
b3:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aY
	aZ = aX
	goto bZ
b2:
	aY = 1
	goto b3
aw:
	dv = Fn3696(m, a2, a1)
	a = m.M
	e = dv
	goto ax
c:
	af = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto t
af:
	if base.F64_ge(u, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto c
	}
b4:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
b5:
	af = base.I64_extend_i32_u(a8) | -2212217395085312
	goto t
ag:
	co = 9221120237041090560
	goto ah
Y:
	dA = 0
	a6 = Fn3674(m, dA, 4)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a6 + dB
	cp = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(u, float64(0))
	if uint64(cp) < 4294967296 {
		goto b6
	}
	a7 = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	a8 = a6
	goto b5
b6:
	a7 = 1
	goto b7
d:
	ag = cq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto u
ai:
	if base.F64_ge(v, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto d
	}
b8:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
b9:
	ag = base.I64_extend_i32_u(bb) | -2212217395085312
	goto u
aj:
	ct = 9221120237041090560
	goto ak
Z:
	dC = 0
	a9 = Fn3674(m, dC, 4)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	P = a9 + dD
	cu = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(v, float64(0))
	if uint64(cu) < 4294967296 {
		goto ca
	}
	ba = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ba
	bb = a9
	goto b9
ca:
	ba = 1
	goto cb
e:
	ah = cv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto v
al:
	if base.F64_ge(w, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto e
	}
cc:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	be = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
cd:
	ah = base.I64_extend_i32_u(be) | -2212217395085312
	goto v
am:
	cy = 9221120237041090560
	goto an
aa:
	dE = 0
	bc = Fn3674(m, dE, 4)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bc + dF
	cz = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(w, float64(0))
	if uint64(cz) < 4294967296 {
		goto ce
	}
	bd = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bd
	be = bc
	goto cd
ce:
	bd = 1
	goto cf
ap:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cg
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto aq
	}
cg:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	bh = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
ch:
	ai = base.I64_extend_i32_u(bh) | -2212217395085312
	goto w
ao:
	cA = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cA) {
		goto ci
	}
	cB = cA
cj:
	ai = cB
	goto w
ci:
	cB = 9221120237041090560
	goto cj
ab:
	dG = 0
	bf = Fn3674(m, dG, 4)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bf + dH
	cC = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(s, float64(0))
	if uint64(cC) < 4294967296 {
		goto ck
	}
	bg = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bg
	bh = bf
	goto ch
ck:
	bg = 1
	goto cl
as:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto at
	}
cm:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cn:
	aj = base.I64_extend_i32_u(bk) | -2212217395085312
	goto x
ar:
	cD = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cD) {
		goto co
	}
	cE = cD
cp:
	aj = cE
	goto x
co:
	cE = 9221120237041090560
	goto cp
ac:
	dI = 0
	bi = Fn3674(m, dI, 4)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bi + dJ
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(t, float64(0))
	if uint64(cF) < 4294967296 {
		goto cq
	}
	bj = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bj
	bk = bi
	goto cn
cq:
	bj = 1
	goto cr
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, aS, aT, aU, h, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, K, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, z, bs, bt, bu, bv, bw, bx, by int32
	var l, L, bz, bA, n, N, O, bB, P, o, Q, bC, p, bD, q, R int32
	var bE, r, bF, s, S, bG, t, bH, bI int32
	var c, bJ, bK, T, e, bL, bM, i, bN, bO, bP, U, bQ, bR, V, W int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, X, b0, b1, Y, b2, b3, b4, Z int64
	var b5, b6, aa, ab, b7, b8, b9, ca, cb, cc, cd, ce, ac, ad, cf, cg int64
	var ch, ci, ae, af, u, ag, cj, ck, cl, cm, cn, co, cp, cq, ah, ai int64
	var cr, cs, ct, cu, cv, cw, v, aj, cx, cy, cz, cA, cB, cC, cD, cE int64
	var ak, al, am, an, cF, cG, cH, cI, cJ, cK, cL, cM, ao, ap, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, A, cY, cZ, c0, c1, aq, c2 int64
	var c3, c4, c5, ar, c6, c7, c8, c9, B, da, db, dc, as, dd, de, df int64
	var dg, C, dh, di, dj, at, dk, dl, dm, dn, D, do, dp, dq, f, dr int64
	var ds, dt, du, w, au int64
	var E, d, j, dv, av, aw, dw, ax, ay, az, aA, aB, aC, aD, dx, F float64
	var G, k, x, aE, aF, H, aG, aH, aI, I, aJ, aK, aL, J, aM, aN float64
	var aO, aP, g, aQ, y float64
	_, _ = bv, bB
	aR = m.G0
	b = aR - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1072)) < 131073 {
		goto q
	}
	Fn1427(m, b+1072)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
q:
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
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bJ
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aU + l1
	E = base.F64_convert_i32_u(l1)
	e = T
	d = float64(0)
r:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	Fn3806(m, b+3120, b+816, 161648, 1289600)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	j = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = j
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bO
	Fn3806(m, b+3120, b+800, 96928, 1289672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if bP != 1 {
		goto s
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.F64_ne(dv, float64(1)) != 0 {
		goto s
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(U+-1) {
		goto F
	}
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto t
	}
u:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cs
	Fn3806(m, b+1024, b+656, 99032, 1290104)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	Fn3806(m, b+3120, b+640, 172600, 1290176)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	if 1 < uint64(v+-1) {
		goto G
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto f
	}
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bo == 0 {
		goto H
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cC
	Fn1559(m, b+3120, b+608, 122544, b+592, 1290248, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cE
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	Fn3806(m, b+928, b+576, 157944, 1290320)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	an = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	cF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	Fn2464(m, b+880, b+560, b+544, b+528)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cK
	z = 0
	bs = Fn3786(m, b+512, z, z)
	a = m.M
	if bs == z {
		goto d
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	Fn3806(m, b+912, b+496, 150856, 1290392)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ao = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cQ
	Fn2464(m, b+3120, b+480, b+464, b+448)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
d:
	bv = base.B2i32(1 < uint64(i+-1))
	if 1 < uint64(i+-1) {
		goto I
	}
	aD = float64(0)
	if base.F64_gt(j, aD)|base.F64_lt(j, aD) == 1 {
		goto w
	}
	f = e
	g = d
b:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ds
	if 1 < uint64(i+-1) {
		goto J
	}
	aQ = float64(0)
	if base.F64_gt(j, aQ)|base.F64_lt(j, aQ) == 1 {
		e = f
		d = g
		goto r
	}
	w = f
	y = g
g:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l2))) = y
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 3136
	return
a:
	return
x:
	w = f
	y = g
	goto g
y:
	f = 1
	g = aP
	goto b
c:
	k = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = k
	x = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if aq != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	N = base.B2i32(n != 1) | base.F64_ne(x, k)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(N)
	if N != 0 {
		goto e
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	da = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = da
	if 1 < uint64(B+-1) {
		goto L
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto z
	}
i:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dh
	if 1 < uint64(C+-1) {
		goto M
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto A
	}
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = D
	do = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = do
	if 1 < uint64(D+-1) {
		goto N
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto k
	}
	f = e
	g = d
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ah
	goto d
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn3806(m, b+3120, b+320, 172624, 1290752)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	if 1 < uint64(u+-1) {
		goto P
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto m
	}
C:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bi == 0 {
		goto O
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	Fn1559(m, b+3120, b+288, 150840, b+272, 1290824, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cq
	goto B
Q:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	Fn3694(m, 42, 85048)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	Fn3806(m, b+3120, b+432, 96928, 1290464)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	K = base.B2i32(b4 == 1) & base.F64_eq(dw, float64(3))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(K)
	if K != 1 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Z+-1) {
		goto U
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto D
	}
	goto l
t:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	Fn3806(m, b+1008, b+768, 99032, 1289744)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	Fn3806(m, b+992, b+752, 122544, 1289816)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if a0 == 0 {
		goto T
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	Fn1559(m, b+976, b+736, 172600, b+720, 1289888, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	Fn3806(m, b+960, b+704, 99032, 1289960)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a3 == 0 {
		goto S
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = X
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	Y = 4685169679046541312
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	Fn1559(m, b+944, b+688, 122544, b+672, 1290032, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
F:
	if U == 0 {
		goto u
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	aX = Fn3680(m, b+784)
	a = m.M
	if aX == 0 {
		goto u
	}
	goto t
D:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	Fn3806(m, b+3120, b+400, 150840, 1290536)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b8
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if a8 == 0 {
		goto R
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	Fn1559(m, b+3120, b+384, 172624, b+368, 1290608, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if ba == 0 {
		goto Q
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn1559(m, b+3120, b+352, 150840, b+336, 1290680, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ci
	goto B
U:
	if Z == 0 {
		goto l
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	a6 = Fn3680(m, b+416)
	a = m.M
	if a6 == 0 {
		goto l
	}
	goto D
m:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	goto C
P:
	if u == 0 {
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	bh = Fn3680(m, b+304)
	a = m.M
	if bh != 0 {
		goto C
	}
	goto m
f:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 0
	goto v
G:
	if v == 0 {
		goto f
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cy
	bn = Fn3680(m, b+624)
	a = m.M
	if bn != 0 {
		goto v
	}
	goto f
w:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	Fn3806(m, b+3120, b+240, 96928, 1290896)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if cV != 1 {
		f = e
		g = d
		goto b
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.F64_ne(dx, float64(8)) != 0 {
		f = e
		g = d
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	Fn3806(m, b+3120, b+224, 101320, 1290968)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	F = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = F
	G = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = G
	if A != 1 {
		goto V
	}
	if l != 1 {
		goto c
	}
	if base.F64_ne(F, G) != 0 {
		goto c
	}
E:
	if base.F64_eq(d, float64(0)) != 0 {
		w = e
		y = d
		goto g
	}
	aP = base.F64_add(d, float64(-1))
	goto y
I:
	if i == 0 {
		f = e
		g = d
		goto b
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	bw = Fn3680(m, b+256)
	a = m.M
	if bw == 0 {
		f = e
		g = d
		goto b
	}
	goto w
V:
	L = base.I32_wrap_i64(A)
	if L&-129 != 67 {
		goto W
	}
	if l&127 == 67 {
		goto X
	}
W:
	if L != l {
		goto c
	}
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(G) {
		goto E
	}
	goto c
X:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c1
	bz = Fn3787(m, b+208, b+192)
	a = m.M
	if bz == 0 {
		goto c
	}
	goto E
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	H = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = H
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if ar != 1 {
		goto Y
	}
	p = base.B2i32(o != 1) | base.F64_ne(aG, H)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(p)
	goto h
K:
	O = base.I32_wrap_i64(aq)
	if O&-129 != 67 {
		goto Z
	}
	if n&127 == 67 {
		goto aa
	}
Z:
	if O == n {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4607182418800017408
	goto e
aa:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	P = Fn3787(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	if P != 0 {
		goto ac
	}
	aF = float64(1)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aF
	if P != 0 {
		goto h
	}
	goto e
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	bB = base.B2i32(base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(k))
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(k) {
		goto ae
	}
	aE = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aE
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(k) {
		goto e
	}
	goto h
ae:
	aE = float64(1)
	goto af
ac:
	aF = float64(0)
	goto ad
Y:
	Q = base.I32_wrap_i64(ar)
	if Q&-129 != 67 {
		goto ag
	}
	if o&127 == 67 {
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c7
		c8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c8
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
		bC = Fn3787(m, b+144, b+128)
		a = m.M
		p = base.B2i32(bC == 0)
		goto n
	}
ag:
	if Q != o {
		p = 1
		goto n
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aG) != base.I32_trunc_sat_f64_u(H))
	goto n
z:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = I
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if as != 1 {
		goto ah
	}
	r = base.B2i32(q != 1) | base.F64_ne(aJ, I)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(r)
	goto i
L:
	if B == 0 {
		goto i
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dc
	bD = Fn3680(m, b+112)
	a = m.M
	if bD == 0 {
		goto i
	}
	goto z
ah:
	R = base.I32_wrap_i64(as)
	if R&-129 != 67 {
		goto ai
	}
	if q&127 == 67 {
		dd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(b)+1056))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
		df = *(*int64)(unsafe.Add(a, uint32(b)+3120))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
		bE = Fn3787(m, b+96, b+80)
		a = m.M
		r = base.B2i32(bE == 0)
		goto o
	}
ai:
	if R != q {
		r = 1
		goto o
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(aJ) != base.I32_trunc_sat_f64_u(I))
	goto o
A:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = J
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if at != 1 {
		goto aj
	}
	t = base.B2i32(s != 1) | base.F64_ne(aM, J)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(t)
	goto j
M:
	if C == 0 {
		goto j
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	bF = Fn3680(m, b+64)
	a = m.M
	if bF == 0 {
		goto j
	}
	goto A
aj:
	S = base.I32_wrap_i64(at)
	if S&-129 != 67 {
		goto ak
	}
	if s&127 == 67 {
		dk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(b)+3120))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(b)+3128))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
		bG = Fn3787(m, b+48, b+32)
		a = m.M
		t = base.B2i32(bG == 0)
		goto p
	}
ak:
	if S != s {
		t = 1
		goto p
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(aM) != base.I32_trunc_sat_f64_u(J))
	goto p
k:
	aP = base.F64_add(d, float64(1))
	goto y
N:
	if D == 0 {
		goto k
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	bH = Fn3680(m, b+16)
	a = m.M
	if bH != 0 {
		f = e
		g = d
		goto b
	}
	goto k
J:
	if i == 0 {
		w = f
		y = g
		goto g
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	bI = Fn3680(m, b)
	a = m.M
	if bI != 0 {
		e = f
		d = g
		goto r
	}
	goto x
	goto x
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, ba, bb, X, e, p, bc, q, A, bd, Y, Z, aa, be, ab int32
	var r, bf, s, B, bg, ac, ad, ae, bh, bi, af, t, bj, ag, bk, bl int32
	var bm, ah, ai, C, u, bn, bo, bp, bq, n, br, aj, v, ak, al, am int32
	var f, bs, bt, bu, bv, bw, bx, an, g, ao, D, by, bz, bA, ap, bB int32
	var bC, bD, bE, bF, aq, bG, ar, as, bH, w, bI, at, au, bJ, x, bK int32
	var bL, bM, av, h, aw, E, bN, bO, bP, ax, bQ, bR, bS, ay, i, az int32
	var F, bT, bU, bV, aA, bW, bX, bY, bZ, aB, aC, G, y, b0, b1, b2 int32
	var o, z, aD, aE, b3, b4, b5, b6, H, I, J int32
	var c, b7, b8, b9, ca, aF, aG, cb, cc, cd, ce, aH, aI, aJ, aK, cf int64
	var aL, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, K, cs, ct int64
	var cu, cv, j, cw, L, aM, cx, cy, N, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aN, cT, cU int64
	var O, cV, aO, cW, cX, cY, cZ, c0, c1, c2, c3, P, aP, c4, c5, c6 int64
	var c7, Q, c8, c9, aQ, aR, da, db, k, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, l, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aS, aT, dK, aU int64
	var dL, dM, dN, dO, dP, aV, dQ, dR, dS, aW, aX, dT, aY, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, d, eh, ei, R, ej, ek, aZ, el, S, a0 float64
	var T, a1, a2, a3, U, a4, V, a5, a6, a7, W, a8, em, en, eo float64
	_, _ = bs, bt
	a9 = m.G0
	b = a9 - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+1088)) < 131073 {
		goto m
	}
	Fn1427(m, b+1088)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
m:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	X = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto z
	}
	p = X
A:
	if p == 0 {
		q = X
		goto B
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(e+p)+6)))
	q = bc
B:
	if q == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[52])))
	if int32(uint32(A)>>16) != q {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	Y = e + bd
	Z = A & 65535
	aa = Z << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = b8
	ec = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ec
C:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aF
	ab = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto D
	}
	r = ab
E:
	if r == 0 {
		s = ab
		goto F
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = bf
F:
	if s == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[53])))
	if int32(uint32(B)>>16) != s {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	ac = e + bg
	ad = B & 65535
	ae = ad << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cc
	ee = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ee
G:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	Fn3806(m, b+3136, b+736, 196752, 1427480)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cf
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ef
	af = 2
	Fn1511(m, b+992, af)
	a = m.M
	eg = *(*float64)(unsafe.Add(a, uint32(b)+992))
	t = e + base.I32_trunc_sat_f64_u(eg)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4607182418800017408
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bj)
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if ag != 0 {
		goto H
	}
	bk = Fn3774(m, 196792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bk)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aL
	cg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ci
	Fn2020(m, b+3136, b+720, 1076408, b+704)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
I:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = co
	Fn2464(m, b+1024, b+688, b+672, b+656)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[33]))))
	C = ah * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	if uint32(bn) <= uint32(u) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34]))) = u + ai
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	bp = 72
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(u)>>4)))) = uint8(bp)
	n = u
K:
	br = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	v = aj + n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	ak = n + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, aj+ak, int32(0), int32(32))
	al = e + n
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(n)
	am = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	bs = base.B2i32(f != 72)
	bt = base.B2i32(f&-129 != 67)
	d = float64(0)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d
	if f != 72 {
		goto L
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bu = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eh))))
	K = 1
	R = base.F64_convert_i32_u(bu)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = K
	if K != 1 {
		goto N
	}
	if base.F64_lt(d, R) != 0 {
		goto q
	}
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 0 {
		goto P
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d6
	H = b + 592
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto r
	}
	if I&2147483519 == 67 {
		goto r
	}
	eo = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eo) != 0) != 0 {
		J = H
		goto Q
	}
r:
	J = b + 576
Q:
	d7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
R:
	m.G0 = b + 3152
	return
a:
	return
z:
	p = base.I32_trunc_sat_f64_u(eb)
	goto A
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	Fn1554(m, b+3136, b+768, 174504, 1427336)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto C
D:
	r = base.I32_trunc_sat_f64_u(ed)
	goto E
o:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	Fn1554(m, b+3136, b+752, 174520, 1427408)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ag)
	goto I
J:
	bq = Fn3696(m, ai, 72)
	a = m.M
	n = bq
	goto K
L:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cq
	Fn2465(m, b+3136, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	K = cr
	R = ei
	goto M
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d
	if f != 72 {
		goto S
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ao = base.I32_trunc_sat_f64_u(ej)
	D = e + ao
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(by) <= uint32(g) {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bz) <= uint32(g) {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bA+g<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto U
	}
	N = 1
	S = base.F64_reinterpret_i64(j)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = S
d:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	Fn3806(m, b+3136, b+448, 196816, 1427552)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aN
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = a0
	if base.I32_wrap_i64(aN) == 7 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4607182418800017408
W:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cU
	Fn3806(m, b+3136, b+432, 121952, 1427624)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = O
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if O != 1 {
		goto X
	}
	w = base.B2i32(aO == 1) & base.F64_eq(a2, a1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	a3 = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = a3
	U = a3
Y:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c1
	a4 = float64(0)
	if base.F64_gt(U, a4)|base.F64_lt(U, a4) != 1 {
		goto Z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c3
	Fn3806(m, b+3136, b+384, 136416, 1427696)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	P = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = V
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if P != 1 {
		goto aa
	}
	x = base.B2i32(aP == 1) & base.F64_eq(V, a5)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	a6 = base.F64_convert_i32_s(x)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a6
	W = a6
ab:
	a8 = float64(0)
	if base.F64_gt(W, a8)|base.F64_lt(W, a8) != 1 {
		goto c
	}
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if bL == 0 {
		goto ad
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	Fn3806(m, b+928, b+320, 88560, 1427768)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	da = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = db
	if f != 72 {
		goto ae
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	h = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(h) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto w
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aw = base.I32_trunc_sat_f64_u(em)
	E = e + aw
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bN) <= uint32(h) {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bO) <= uint32(h) {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bP+h<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = k
h:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dT
	if base.I32_wrap_i64(aX) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aw)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	dU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	Fn2157(m, b+864, b+208, h)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
ah:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dW
i:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	Fn2464(m, b+3136, b+192, b+176, b+160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto p
N:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	bw = Fn3800(m, b+624, b+608)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != -1 {
		goto O
	}
	goto q
S:
	if f&-129 != 67 {
		goto ai
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	Fn1679(m, b+3136, b+528, b+512)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cK
	goto d
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	an = 0
ak:
	g = an
	goto T
aj:
	an = -1
	goto ak
t:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	Fn2471(m, b+3136, b+496, b+480)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cE
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ao)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cx
	Fn2157(m, b+3136, b+464, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	el = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	N = cy
	S = el
	goto u
U:
	if j&4398046511104 == 0 {
		goto al
	}
	ap = b + 3136
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	L = cw
	aZ = ek
am:
	if base.I32_wrap_i64(L) != 0 {
		N = L
		S = aZ
		goto u
	}
	goto b
al:
	L = int64(uint64(j)>>43) & 255
	aZ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto am
ai:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cO
	Fn2471(m, b+3136, b+560, b+544)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cQ
	goto d
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	aq = base.I32_trunc_sat_f64_u(a0)
	if aq != 0 {
		goto an
	}
	T = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = T
	if aq == 0 {
		U = T
		goto Y
	}
	goto W
an:
	T = float64(1)
	goto ao
X:
	ar = base.I32_wrap_i64(aO)
	as = base.I32_wrap_i64(O)
	if as&-129 != 67 {
		goto ap
	}
	if ar&-129 == 67 {
		cW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
		cX = *(*int64)(unsafe.Add(a, uint32(b)+992))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = cZ
		bH = Fn3787(m, b+416, b+400)
		a = m.M
		w = bH
		goto e
	}
ap:
	if as != ar {
		w = 0
		goto e
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(a2) == base.I32_trunc_sat_f64_u(a1))
	goto e
g:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aW
	goto h
c:
	d = base.F64_add(d, float64(1))
	goto p
Z:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = a7
	if uint64(Q+-1) < 2 {
		W = a7
		goto ab
	}
	if Q == 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	bK = Fn3680(m, b+336)
	a = m.M
	if bK == 0 {
		goto c
	}
	goto ac
aa:
	at = base.I32_wrap_i64(aP)
	au = base.I32_wrap_i64(P)
	if au&-129 != 67 {
		goto aq
	}
	if at&-129 == 67 {
		c4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
		bJ = Fn3787(m, b+368, b+352)
		a = m.M
		x = bJ
		goto f
	}
aq:
	if au != at {
		x = 0
		goto f
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(a5))
	goto f
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	if f != 72 {
		goto ar
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	i = base.I32_trunc_sat_f64_u(d)
as:
	if 2147483646 < uint32(i) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto y
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	az = base.I32_trunc_sat_f64_u(en)
	F = e + az
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bT) <= uint32(i) {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bU) <= uint32(i) {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bV+i<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = l
k:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aT
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dK
	if base.I32_wrap_i64(aT) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(az)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	dL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	Fn2157(m, b+912, b+48, i)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
au:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dN
l:
	aB = 72
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[33]))))
	G = am * 12
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	if uint32(b0) <= uint32(y) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34]))) = y + aC
	b1 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(y)>>4)))) = uint8(aB)
	o = y
aw:
	z = e + o
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	aD = 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o + aD
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	dO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	Fn3768(m, o, aE, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(o)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	Fn1774(m, b+3136, b+aD, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto c
ae:
	if f&-129 != 67 {
		goto ax
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dj
	Fn1679(m, b+3136, b+272, b+256)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dl
	goto i
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ay
	}
	av = 0
az:
	h = av
	goto af
ay:
	av = -1
	goto az
w:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = df
	Fn2471(m, b+880, b+240, b+224)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto i
ag:
	if k&4398046511104 != 0 {
		ax = b + 3136
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
ax:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	Fn2471(m, b+3136, b+304, b+288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dr
	goto i
j:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aS
	goto k
ar:
	if f&-129 != 67 {
		goto aA
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	Fn1679(m, b+3136, b+112, b+96)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dD
	goto l
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aB
	}
	ay = 0
aC:
	i = ay
	goto as
aB:
	ay = -1
	goto aC
y:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	Fn2471(m, b+3136, b+80, b+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dx
	goto l
at:
	if l&4398046511104 != 0 {
		aA = b + 3136
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
aA:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	Fn2471(m, b+3136, b+144, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dJ
	goto l
av:
	b2 = Fn3696(m, aC, aB)
	a = m.M
	o = b2
	goto aw
P:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto R
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, bg, b, V, q, r, s, t, u, x, y, z, W, bh, bi, X int32
	var Y, L, A, bj, bk, bl, bm, l, bn, Z, bo, aa, bp, n, p, bq int32
	var ab, N, B, C, D, E, F, br, bs, bt, O, bu, ac, bv, bw, ad int32
	var ae, bx, by, af, P, Q, v, ag, bz, bA, ah, bB, ai, bC, aj, ak int32
	var e, f, g, h, i, d, c, j, al, bD, am, R, bE, bF, an, bG int32
	var ao, ap, bH, bI, aq, bJ, ar, bK, bL, bM, bN, bO, bP, as, at, au int32
	var bQ, bR, bS, bT, bU, av, aw, ax, S, G, bV, bW, bX, w, H, ay int32
	var bY, bZ, b0, b1, b2, b3, az, b4, b5, b6, b7, b8, b9, ca, aA, aB int32
	var aC, cb, cc, cd, ce, aD, aE, cf, aF, cg, ch, ci, cj, aG, ck, cl int32
	var cm, aH, aI, T, aJ, aK, cn, U, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx int32
	var k, aL, aM, cy, cz, cA, cB, cC, cD, aN, cE, aO, I, cF, cG, cH int64
	var cI, cJ, aP, cK, cL, cM, aQ, aR, aS, aT, cN, cO, cP, cQ, cR, cS int64
	var cT, aU, cU, cV, cW, cX, aV, aW, aX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, aY, dd, de, df, dg, dh, aZ, a0 int64
	var di, a1, a2, a3, dj, a4, dk, a5, a6, a7, a8, a9, dl, ba, bb, dm int64
	var dn, bc, J, do, dp, dq, K, bd, dr, ds, dt, du, dv, dw, be int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, bf, dG, dH, dI, dJ, dK, dL float64
	var dM, dN float64
	_, _, _, _, _ = bw, by, bz, bL, bN
	o = 0
	bg = m.G0
	b = bg - 3200
	m.G0 = b
	V = -1
	q = o
	r = o
	s = o
	t = o
	u = o
	x = o
	y = o
	z = o
	W = o
k:
	if V == 1 {
		e = q
		f = r
		g = s
		h = t
		i = u
		d = x
		c = y
		j = z
		al = W
		goto c
	}
	if 33030144 <= uint32(b+1104) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bh-(b+1104)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = z
	Fn1427(m, b+1104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = z
	X = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[33]))))
	L = X * 12
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	if uint32(bj) <= uint32(A) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34]))) = A + Y
	bk = *(*int32)(unsafe.Add(a, _consts[36]))
	bl = 37
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(A)>>4)))) = uint8(bl)
	l = A
m:
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bn+l))) = l1
	Z = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bo + l + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(Z)
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bp+l)+4)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	p = n + l
	dx = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = dx
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aL)
	if uint32(base.I32_wrap_i64(aL)) < 3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = l
	Fn3723(m, l)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = p
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(n+bq)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ab)
	N = n + ab
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(N)+64)))
	dy = *(*float64)(unsafe.Add(a, uint32(N)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aM
	B = b + 1032
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = B
	C = b + 1048
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	D = b + 1064
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = D
	E = b + 1080
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = E
	F = b + 1096
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = F
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = l
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	Fn844(m, b+912, br, b+568, b+552)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	O = n + bt
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	ac = n + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+64)))
	if bv != 1 {
		goto e
	}
	dz = *(*float64)(unsafe.Add(a, uint32(ac)+56))
	if base.F64_ne(dz, float64(0)) != 0 {
		goto e
	}
	bw = 0
	ad = *(*int32)(unsafe.Add(a, _consts[57]))
	ae = ad + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = ae
	bx = *(*int32)(unsafe.Add(a, _consts[58]))
	if ad < bx {
		ai = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = l
	by = 0
	af = *(*int32)(unsafe.Add(a, _consts[57]))
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	if af <= P {
		ag = P
		goto o
	}
	Q = P
p:
	if Q != 0 {
		goto q
	}
	v = 8
r:
	if v < af {
		Q = v
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = v
	ag = v
o:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	ah = Fn1423(m, bA, ag*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = ah
	if ah != 0 {
		goto s
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cx == 0 {
		goto u
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
v:
	m.G0 = b + 3200
	return
b:
	goto t
a:
	cm = int32(m.ExcTag)
	du = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cm == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bd
	dN = *(*float64)(unsafe.Add(a, uint32(O)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	Fn2464(m, b+592, b+536, b+520, b+504)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
c:
	if al != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(c+bD)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(am)
	R = c + am
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(R)+80)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cB
	dA = *(*float64)(unsafe.Add(a, uint32(R)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dA
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cD
	Fn846(m, b+896, bE, b+296)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aN = 37
	*(*int64)(unsafe.Add(a, uint32(f))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aN
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(an)
	bG = *(*int32)(unsafe.Add(a, uint32(c+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+bG)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(ao)
	ap = c + ao
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+640)))
	dB = *(*float64)(unsafe.Add(a, uint32(ap)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[40]))
	aq = Fn3674(m, bH, 6)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = aq + bJ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 79
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aO
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn2464(m, b+864, b+280, b+264, b+248)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bM + -1
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(c+b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c+b2)))
	az = c + b3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(az)+336)))
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	dG = *(*float64)(unsafe.Add(a, uint32(az)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c6
	Fn3806(m, b+800, b+232, 85888, 1100960)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c8
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5 != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dH))))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(b6)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aY
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if dd != aY {
		goto B
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_gt(dI, float64(0)) != 0 {
		goto h
	}
	goto b
l:
	bm = Fn3696(m, Y, 37)
	a = m.M
	l = bm
	goto m
f:
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	aj = bC + ai*164 + -164
	ak = b + 588
	if ak == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	e = C
	f = B
	g = D
	h = E
	i = F
	d = p
	c = n
	j = l
	al = 0
	goto c
s:
	bB = *(*int32)(unsafe.Add(a, _consts[57]))
	ai = bB
	goto f
q:
	v = Q << 1
	goto r
C:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cI = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cI
	bN = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cJ
	aP = 37
	*(*int64)(unsafe.Add(a, uint32(i))) = aP
	bO = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bO + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = aP
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(c+bP)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(as)
	at = *(*int32)(unsafe.Add(a, uint32(c+as)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(at)
	au = c + at
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(au)+336)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	dC = *(*float64)(unsafe.Add(a, uint32(au)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dC
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	Fn3806(m, b+1040, b+488, 85888, 1100816)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR != 72 {
		goto D
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bS = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dD))+12))
	if bS == 0 {
		goto E
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	Fn3806(m, b+992, b+408, 88560, 1100888)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	Fn2464(m, b+848, b+392, b+376, b+360)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aV = cR
	bf = dE
F:
	*(*int64)(unsafe.Add(a, uint32(f))) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bf
	goto g
D:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	Fn3806(m, b+928, b+472, 88560, 1669832)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	cY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c3
	Fn2464(m, b+1024, b+456, b+440, b+424)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	av = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	aw = 72
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[33]))))
	S = av * 12
	G = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	if uint32(bV) <= uint32(G) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34]))) = G + ax
	bW = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(G)>>4)))) = uint8(aw)
	w = G
H:
	H = c + w
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	cS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cT
	Fn3768(m, w, ay, b+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(w)
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	Fn1774(m, b+832, b+328, b+312)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aV = cX
	bf = dF
	goto F
G:
	bX = Fn3696(m, ax, aw)
	a = m.M
	w = bX
	goto H
z:
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = da
	Fn2465(m, b+784, b+216)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dc
	goto A
h:
	aZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aZ
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+ca)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(c+aA)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aB)
	aC = c + aB
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+336)))
	dJ = *(*float64)(unsafe.Add(a, uint32(aC)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	di = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	Fn3806(m, b+768, b+168, 85888, 1101032)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	Fn843(m, b+944, b+152)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+cd)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+ce)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aD)
	aE = c + aD
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+336)))
	dK = *(*float64)(unsafe.Add(a, uint32(aE)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	dj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	Fn3806(m, b+752, b+136, 85888, 1101104)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a4
	dk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dk
	aF = base.I32_wrap_i64(a4)
	if aF == 72 {
		goto I
	}
	if aF != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	Fn3694(m, 42, 85048)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	de = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	b8 = Fn3800(m, b+200, b+184)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != -1 {
		goto b
	}
	goto h
i:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = c + cj
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	dM = *(*float64)(unsafe.Add(a, uint32(aG)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dM
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	do = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	Fn2464(m, b+624, b+40, b+24, b+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
J:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	dm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	Fn1559(m, b+672, b+72, 352, b+56, 1101176, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto i
I:
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	a9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a9
	dL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dL))
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	dl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn1677(m, b+688, b+120, b+104, b+88)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto i
w:
	aH = int32(du)
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = b + 588
	aK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aK == 0 {
		goto j
	}
	if aJ == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if cn == aJ {
		goto K
	}
	U = 0
L:
	if U != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+3196))
		cp = *(*int32)(unsafe.Add(a, uint32(b)+3192))
		cq = *(*int32)(unsafe.Add(a, uint32(b)+3188))
		cr = *(*int32)(unsafe.Add(a, uint32(b)+3184))
		cs = *(*int32)(unsafe.Add(a, uint32(b)+3180))
		ct = *(*int32)(unsafe.Add(a, uint32(b)+3176))
		cu = *(*int32)(unsafe.Add(a, uint32(b)+3172))
		cv = *(*int32)(unsafe.Add(a, uint32(b)+3168))
		V = U
		q = cu
		r = cv
		s = ct
		t = cs
		u = cr
		x = cq
		y = cp
		z = co
		W = aI
		goto k
	}
	Fn21(m, T, aI)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	U = aK
	goto L
u:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto v
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aV, b, aW, aX, d, k, aY, aZ, a0, u, v, w, n, a1, x, o int32
	var U, V, y, a2, z, A, B, a3, a4, W, p, X, a5, a6, C, D int32
	var E, F, G, Y, H, I, Z, e, a7, a8, a9, aa, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, ab, f, bl, bm, bn, ac, bo, bp, bq int32
	var br, q, ad, g, bs, bt, bu, ae, bv, bw, bx, by, bz, bA, bB, J int32
	var K, L, bC, bD, N, O, P int32
	var c, af, bE, bF, bG, bH, bI, ag, bJ, bK, ah, ai, bL, bM, bN, bO int64
	var aj, bP, bQ, bR, bS, ak, bT, bU, bV, bW, al, am, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, an, ao, b5, b6, b7, b8, h, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ap, aq, cp, ar, cq int64
	var cr, cs, ct, cu, as, cv, cw, at, cx, cy, au, av, aw, ax, cz, cA int64
	var cB, cC, cD, cE, ay, az, aA, aB, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, Q, cR, cS, cT, R, i, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, aC, aD, dc, aE int64
	var dd, de, df, dg, dh, j, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, aF, aG, dA, aH, dB, dC, dD, t int64
	var dE, dF, dG, dH, dI, dJ, aI, dK, dL, aJ, aK, dM, dN, dO, dP, dQ int64
	var dR, aL, aM, dS, dT, dU, dV int64
	var dW, aN, aO, dX, dY, aP, dZ, d0, d1, d2, d3, l, d4, aQ, aR, S float64
	var aS, d5, r, s, aT, aU, d6, d7, T, d8 float64
	aV = m.G0
	b = aV - 3472
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1408)) < 131073 {
		goto o
	}
	Fn1427(m, b+1408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
o:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	k = d + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2592)))
	dW = *(*float64)(unsafe.Add(a, uint32(k)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bI
	Fn2469(m, b+1232, b+992, b+976, b+960, b+944)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(ag+-1) {
		goto M
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto p
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = base.I32_wrap_i64(aj)
	if n != 33 {
		goto N
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	Fn1896(m, b+1184, b+880)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	a1 = Fn3786(m, b+864, 26712, 6)
	a = m.M
	if a1 != 0 {
		goto r
	}
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto O
	}
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	z = b + 16
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A < 6 {
		goto s
	}
	if A&2147483519 == 67 {
		goto s
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.B2i32(A != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d0) != 0) != 0 {
		B = z
		goto P
	}
s:
	B = b
P:
	bZ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
b:
	m.G0 = b + 3472
	return
a:
	return
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto Q
	}
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ah
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	u = b + 912
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto t
	}
	if v&2147483519 == 67 {
		goto t
	}
	dX = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dX) != 0) != 0 {
		w = u
		goto R
	}
t:
	w = b + 896
R:
	bN = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto b
M:
	if ag == 0 {
		goto q
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bK
	aZ = Fn3680(m, b+928)
	a = m.M
	if aZ == 0 {
		goto q
	}
	goto p
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
u:
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b2
	Fn2040(m, b+1376, b+816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b4
	Fn2040(m, b+1360, b+800)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	W = base.I32_trunc_sat_f64_u(d1)
	p = d + W
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d2))))
	if X == a5 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto T
	}
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b6
	C = b + 784
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto v
	}
	if D&2147483519 == 67 {
		goto v
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d3) != 0) != 0 {
		E = C
		goto U
	}
v:
	E = b + 768
U:
	b7 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto b
r:
	dY = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = base.I32_trunc_sat_f64_u(dY)
	if aj&4294967295 != 7 {
		goto V
	}
	if x == 0 {
		goto c
	}
V:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = base.I32_wrap_i64(ak)
	if o == 33 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	U = base.B2i32(uint32(o&-5) < 3) | base.B2i32(o&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(U)
	if U == 0 {
		goto w
	}
	goto c
N:
	if uint32(n&-5) < 3 {
		goto c
	}
	if n&-129 == 67 {
		goto c
	}
	goto r
w:
	dZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	y = base.I32_trunc_sat_f64_u(dZ)
	if ak&4294967295 != 7 {
		goto u
	}
	if y != 0 {
		goto u
	}
	goto c
W:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	Fn1896(m, b+1168, b+848)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	V = Fn3786(m, b+832, 26712, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	if V != 0 {
		goto X
	}
	aP = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aP
	if V == 0 {
		goto c
	}
	goto w
X:
	aP = float64(0)
	goto Y
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	if X == 0 {
		goto x
	}
	F = d + y
	G = d + x
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	H = -129
	I = 67
	l = float64(0)
Z:
	if Y != 72 {
		goto aa
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto y
	}
	e = base.I32_trunc_sat_f64_u(l)
ab:
	if 2147483646 < uint32(e) {
		goto z
	}
	if base.F64_ne(l, base.F64_convert_i32_u(e)) != 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(a7) <= uint32(e) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(a8) <= uint32(e) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+a9+e<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = h
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cp
	if base.I32_wrap_i64(aq) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(W)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	Fn2157(m, b+1328, b+656, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
ad:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cs
g:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cu
	as = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1408)))
	d4 = *(*float64)(unsafe.Add(a, uint32(k)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = as
	if as != 6 {
		goto ae
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cw
	Fn1927(m, b+1104, b+560)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(at+-1) {
		goto af
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto A
	}
B:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l5)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cN
	Fn2464(m, b+3456, b+448, b+432, b+416)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
C:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	S = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = Q
	if 1 < uint64(Q+-1) {
		goto ag
	}
	aS = float64(0)
	if base.F64_gt(S, aS)|base.F64_lt(S, aS) == 1 {
		goto D
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB == 0 {
		goto ah
	}
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	J = b + 80
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto E
	}
	if K&2147483519 == 67 {
		goto E
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d6) != 0) != 0 {
		L = J
		goto ai
	}
E:
	L = b + 64
ai:
	dO = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
x:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD == 0 {
		goto aj
	}
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	N = b + 48
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 6 {
		goto F
	}
	if O&2147483519 == 67 {
		goto F
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d8) != 0) != 0 {
		P = N
		goto ak
	}
F:
	P = b + 32
ak:
	dU = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	goto b
e:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ap
	goto f
aa:
	if Y&H != I {
		goto al
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	Fn1679(m, b+3456, b+720, b+704)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ci
	goto g
y:
	if base.F64_gt(l, float64(0)) != 0 {
		goto am
	}
	Z = 0
an:
	e = Z
	goto ab
am:
	Z = -1
	goto an
z:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	Fn2471(m, b+1392, b+688, b+672)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto g
ac:
	if h&4398046511104 != 0 {
		aa = b + 3456
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
al:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	Fn2471(m, b+3456, b+752, b+736)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = co
	goto g
ae:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	Fn3806(m, b+1264, b+640, 84024, 1676384)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aB
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aA
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	Fn2469(m, b+3456, b+624, b+608, b+592, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto C
A:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	Fn3806(m, b+1296, b+528, 84024, 1206440)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ax
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cE
	Fn2469(m, b+3456, b+512, b+496, b+480, b+464)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
af:
	if at == 0 {
		goto B
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	be = Fn3680(m, b+544)
	a = m.M
	if be == 0 {
		goto B
	}
	goto A
G:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	T = base.F64_add(d7, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = T
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(T, base.F64_convert_i32_u(bC)) != 0 {
		l = T
		goto Z
	}
	goto x
D:
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cT
	d5 = *(*float64)(unsafe.Add(a, uint32(k)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = d5
	R = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if n != 72 {
		goto ao
	}
	if R != 1 {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto H
	}
	f = base.I32_trunc_sat_f64_u(r)
ap:
	if 2147483646 < uint32(f) {
		goto I
	}
	if base.F64_ne(r, base.F64_convert_i32_u(f)) != 0 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bl) <= uint32(f) {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bm) <= uint32(f) {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bn+f<<3)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = i
j:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aD
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dc
	if base.I32_wrap_i64(aD) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(x)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dd
	Fn2157(m, b+1280, b+288, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
ar:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = df
	q = 1
k:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dh
	if o != 72 {
		goto as
	}
	if q == 0 {
		goto J
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto K
	}
	g = base.I32_trunc_sat_f64_u(s)
at:
	if 2147483646 < uint32(g) {
		goto L
	}
	if base.F64_ne(s, base.F64_convert_i32_u(g)) != 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bs) <= uint32(g) {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bt) <= uint32(g) {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bu+g<<3)))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = j
m:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aG
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dA
	if base.I32_wrap_i64(aG) != 0 {
		goto av
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(y)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	Fn2157(m, b+1248, b+176, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
av:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dD
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dJ
	Fn2469(m, b+1056, b+160, b+144, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aI+-1) {
		goto aw
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto d
	}
	goto G
ag:
	if Q == 0 {
		goto d
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	bk = Fn3680(m, b+400)
	a = m.M
	if bk == 0 {
		goto d
	}
	goto D
i:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aC
	goto j
h:
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	Fn2471(m, b+3456, b+352, b+336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = db
	q = base.B2i32(R == 1)
	goto k
ao:
	if n&H != I {
		goto h
	}
	if R != 1 {
		goto h
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	Fn1679(m, b+3456, b+384, b+368)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c5
	q = 1
	goto k
H:
	if base.F64_gt(r, float64(0)) != 0 {
		goto ax
	}
	ab = 0
ay:
	f = ab
	goto ap
ax:
	ab = -1
	goto ay
I:
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cX
	Fn2471(m, b+3456, b+320, b+304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cZ
	q = 1
	goto k
aq:
	if i&4398046511104 != 0 {
		ac = b + 3456
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
l:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aF
	goto m
J:
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dx
	Fn2471(m, b+3456, b+240, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dz
	goto n
as:
	if base.B2i32(o&H == I)&q != 1 {
		goto J
	}
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dr
	Fn1679(m, b+3456, b+272, b+256)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	goto n
K:
	if base.F64_gt(s, float64(0)) != 0 {
		goto az
	}
	ad = 0
aA:
	g = ad
	goto at
az:
	ad = -1
	goto aA
L:
	di = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	Fn2471(m, b+3456, b+208, b+192)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	goto n
au:
	if j&4398046511104 != 0 {
		ae = b + 3456
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
aw:
	if aI == 0 {
		goto d
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	bA = Fn3680(m, b+96)
	a = m.M
	if bA != 0 {
		goto G
	}
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var y, bn, b, F, ac, j, k, G, ad, bo, bp, g, H, q, bq, br int32
	var bs, ae, bt, bu, bv, bw, af, bx, ag, l, r, ah, ai, aj, z, A int32
	var ak, by, bz, al, am, bA, bB, an, I, J, v, ao, bC, bD, ap, bE int32
	var aq, bF, ar, as, c, d, e, at, bG, bH, K, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, au, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, L, b4, b5, N, b6, b7, s, t, i, O, av, aw, h, ax int32
	var b8, b9, ca, P, Q, R, cb, ay, az, S, aA, aB, cc, T, cd, ce int32
	var cf, cg int32
	var f, aC, n, aD, aE, ch, aF, aG, ci, aH, cj, aI, o, ck, U, V int64
	var B, aJ, cl, C, aK, aL, cm, cn, co, cp, cq, cr, aM, aN, aO, cs int64
	var ct, cu, cv, aP, aQ, cw, cx, aR, aS, W, cy, cz, cA, cB, aT, cC int64
	var cD, aU, aV, aW, u, cE, cF, cG, cH, cI, cJ, w, aX, aY, cK, cL int64
	var cM, cN, cO, cP, cQ, x, cR, cS, aZ, a0, cT, cU, cV, cW, cX, cY int64
	var cZ, a1, a2, a3, c0, c1, c2, c3, a4, a5, c4, c5, a6, a7, c6, c7 int64
	var c8, c9, da, db, a8, a9, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, ba, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var bb, dA, dB, dC, bc, X, D, Y, bd, Z, be, dD, dE, dF, dG, dH float64
	var bf, bg, dI, dJ, bh, dK, p, bi, aa, E, bj, bk, dL, ab, bl, bm float64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU float64
	_, _, _, _, _ = bz, bB, bC, bK, bM
	y = 0
	bn = m.G0
	b = bn - 7328
	m.G0 = b
	F = 33030144
	ac = -1
	j = y
	k = y
	G = y
	ad = y
z:
	if ac != 1 {
		goto A
	}
	c = j
	d = k
	e = G
	at = ad
B:
	if at != 0 {
		goto C
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if uint32(F) <= uint32(b+3136) {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bG-(b+3136)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	Fn1427(m, b+3136)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
k:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aM
	K = base.I32_wrap_i64(cr)
	if K < 6 {
		goto e
	}
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dE) == 0) != 0 {
		goto e
	}
	if K|128 == 195 {
		goto e
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aN
	aO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	Fn1765(m, b+3120, b+488, b+472)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
D:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	Fn1710(m, b+800, b+456, b+440)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bL + -1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aR
	dF = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
E:
	dH = *(*float64)(unsafe.Add(a, uint32(b)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dH
	W = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	if 1 < uint64(W+-1) {
		goto F
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto l
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < 6 {
		goto g
	}
	if base.B2i32(N == 7)&base.B2i32(d == 0) != 0 {
		goto g
	}
	if N|128 == 195 {
		goto g
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn1765(m, b+640, b+120, b+104)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c9
G:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	dc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	Fn1710(m, b+1008, b+88, b+72)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	s = c
	t = d
	i = e
	O = c
m:
	av = i + l1
	de = int64(*(*uint8)(unsafe.Add(a, uint32(av)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = de
	dN = *(*float64)(unsafe.Add(a, uint32(av)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = s
	df = *(*int64)(unsafe.Add(a, uint32(O)))
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dj
	dO = *(*float64)(unsafe.Add(a, uint32(l5)))
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	aw = 5
	Fn1511(m, b+928, aw)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	h = i + base.I32_trunc_sat_f64_u(dQ)
	dR = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dR
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dP
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(df)
	dS = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dS
	dm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = dO
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(dk)
	dT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = dT
	dn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(dn)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	if ax != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	b8 = Fn3774(m, 97040)
	a = m.M
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(b8)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	do = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn2020(m, b+576, b+56, 1058624, b+40)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
I:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ca == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	dr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	P = b + 24
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q < 6 {
		goto n
	}
	if Q&2147483519 == 67 {
		goto n
	}
	dU = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dU) != 0) != 0 {
		R = P
		goto K
	}
n:
	R = b + 8
K:
	dv = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
L:
	m.G0 = b + 7328
	return
J:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto L
a:
	cb = int32(m.ExcTag)
	dx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cb == 0 {
		goto M
	}
	m.ExcPending = 1
N:
	return
A:
	if uint32(F) <= uint32(b+1024) {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+1024)) < 131073 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = G
	Fn1427(m, b+1024)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
o:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	aC = 7
	bb = float64(0)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = *(*float64)(unsafe.Add(a, uint32(l7)))
	H = base.I32_trunc_sat_f64_u(dA)
	q = g + H
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bq) < 4 {
		B = aC
		D = bb
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(br) <= 3 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+bs)+24))
	if n == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(n) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aE
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ch
	aF = aE & 4294967295
	if aF != 0 {
		aI = aF
		goto P
	}
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	Fn2157(m, b+880, b+552, 3)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	cj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cj
	aI = aH & 4294967295
P:
	if base.I32_wrap_i64(aI) != 0 {
		goto Q
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(dB) == 0 {
		B = aC
		D = bb
		goto p
	}
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bu) < 4 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bv) < 4 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	o = *(*int64)(unsafe.Add(a, uint32(g+bw)+24))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto R
	}
	V = 1
	X = base.F64_reinterpret_i64(o)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = X
	B = V
	D = X
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = D
	l = b + 1016
	aK = B
	bd = D
T:
	r = base.I32_trunc_sat_f64_u(bd)
	if aK != 7 {
		goto r
	}
	if r != 0 {
		goto r
	}
	ah = l
	ai = l
	aj = r
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	s = ai
	t = aj
	i = g
	O = ah
	goto m
r:
	z = g + l1
	Z = *(*float64)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = Z
	be = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if aL != 1 {
		goto V
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(be, Z) != 0 {
		goto b
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(l1)
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cq
	dD = *(*float64)(unsafe.Add(a, uint32(z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dD
	s = l
	t = r
	i = g
	O = l
	goto m
c:
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aJ
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	Fn2157(m, b+832, b+536, 3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	Y = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Y
	ag = b + 1016
	if C == 0 {
		ah = ag
		ai = j
		aj = k
		goto U
	}
	l = ag
	aK = C
	bd = Y
	goto T
q:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aD
	goto h
O:
	if n&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
		ae = b + 896
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
R:
	if o&4398046511104 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
	af = b + 848
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	dC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	U = ck
	bc = dC
X:
	if base.I32_wrap_i64(U) == 0 {
		goto c
	}
	V = U
	X = bc
	goto S
W:
	U = int64(uint64(o)>>43) & 255
	bc = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto X
b:
	bz = 0
	al = *(*int32)(unsafe.Add(a, _consts[57]))
	am = al + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = am
	bA = *(*int32)(unsafe.Add(a, _consts[58]))
	if al < bA {
		aq = am
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
	bB = 0
	an = *(*int32)(unsafe.Add(a, _consts[57]))
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	if an <= I {
		ao = I
		goto Y
	}
	J = I
Z:
	if J != 0 {
		goto aa
	}
	v = 8
ab:
	if v < an {
		J = v
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = v
	ao = v
Y:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[59]))
	ap = Fn1423(m, bD, ao*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = ap
	if ap != 0 {
		goto ac
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ak = base.I32_wrap_i64(aL)
	if ak&-129 != 67 {
		goto ad
	}
	if A&127 == 67 {
		goto ae
	}
ad:
	if ak != A {
		goto b
	}
	if base.I32_trunc_sat_f64_u(be) == base.I32_trunc_sat_f64_u(Z) {
		goto s
	}
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = g
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	by = Fn3787(m, b+520, b+504)
	a = m.M
	if by == 0 {
		goto b
	}
	goto s
t:
	bF = *(*int32)(unsafe.Add(a, _consts[59]))
	ar = bF + aq*164 + -164
	as = b + 572
	if as == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	c = l
	d = r
	e = g
	at = 0
	goto B
ac:
	bE = *(*int32)(unsafe.Add(a, _consts[57]))
	aq = bE
	goto t
aa:
	v = J << 1
	goto ab
af:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bN + -1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 4607182418800017408
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aS
	dG = *(*float64)(unsafe.Add(a, uint32(b)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aS
	goto E
e:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cv
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cA = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cB
	Fn3806(m, b+768, b+408, 84560, 1129184)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	dI = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cC
	Fn3806(m, b+752, b+392, 84576, 1129256)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cD
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dJ
	bR = *(*int32)(unsafe.Add(a, _consts[66]))
	if bR != 0 {
		bh = float64(73824)
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	bS = Fn1842(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bh = base.F64_convert_i32_u(bS)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bh
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	bU = 8
	au = Fn3786(m, b+376, 26696, bU)
	a = m.M
	dK = *(*float64)(unsafe.Add(a, _consts[67]))
	aW = *(*int64)(unsafe.Add(a, _consts[68]))
	if au != 0 {
		goto ah
	}
	u = 2
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = u
	if au != 0 {
		goto aj
	}
	p = float64(0)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = p
	if 1 < uint64(u+-1) {
		goto al
	}
	bi = float64(0)
	if base.F64_gt(p, bi)|base.F64_lt(p, bi) == 0 {
		aX = u
		E = p
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	cI = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cI
	cJ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	Fn1759(m, b+720, b+344, b+328)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+720))
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aa
	if 1 < uint64(w+-1) {
		goto ao
	}
	aX = w
	E = aa
am:
	bj = float64(0)
	if base.F64_gt(E, bj)|base.F64_lt(E, bj) != 1 {
		goto d
	}
	x = aX
	ab = E
u:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	if 1 < uint64(x+-1) {
		goto ap
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto i
	}
v:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	a0 = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	Fn2469(m, b+672, b+248, b+232, b+216, b+200)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if uint32(F) <= uint32(b+5264) {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b2-(b+5264)) < 131073 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	Fn1427(m, b+5264)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
w:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a1
	L = base.I32_wrap_i64(cZ)
	if L < 6 {
		goto j
	}
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dM) == 0) != 0 {
		goto j
	}
	if L|128 == 195 {
		goto j
	}
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = a2
	a3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn1765(m, b+5248, b+184, b+168)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
aq:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	Fn1710(m, b+656, b+152, b+136)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto f
F:
	if W == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	bO = Fn3680(m, b+424)
	a = m.M
	if bO == 0 {
		goto f
	}
	goto l
ah:
	u = aW
	goto ai
aj:
	p = dK
	goto ak
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cN
	Fn3806(m, b+912, b+296, 80, 1129328)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cP
	Fn3806(m, b+704, b+280, 368, 1129400)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+704))
	x = cQ
	ab = dL
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	bX = Fn3680(m, b+312)
	a = m.M
	if bX != 0 {
		x = aY
		ab = bk
		goto u
	}
	goto d
ao:
	if w == 0 {
		goto d
	}
	aY = w
	bk = aa
	goto x
al:
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cF
	bV = Fn3680(m, b+360)
	a = m.M
	if bV != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = p
	aY = aW
	bk = p
	goto x
i:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4680766134977298432
	goto v
ap:
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	cR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	b0 = Fn3680(m, b+264)
	a = m.M
	if b0 != 0 {
		goto v
	}
	goto i
j:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c3
	goto aq
g:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = db
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ax)
	goto I
M:
	ay = int32(dx)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 572
	aB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aB == 0 {
		goto y
	}
	if aA == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if cc == aA {
		goto ar
	}
	T = 0
as:
	if T != 0 {
		cd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
		ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		ac = T
		j = ce
		k = cf
		G = cd
		ad = az
		goto z
	}
	Fn21(m, S, az)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	T = aB
	goto as
}
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, aT, b, X, l, j, u, v, w, Y, aU, aV, aW, aX, aY, aZ int32
	var k, Z, n, o, a0, aa, N, ab, r, a1, O, F, ac, a2, a3, ad int32
	var ae, a4, a5, af, P, Q, G, ag, a6, a7, ah, a8, ai, a9, aj, ak int32
	var x, y, z, A, B, al, ba, bb, bc, bd, g, h, d, e, c, be int32
	var bf, bg, bh, bi, am, bj, bk, an, bl, ao, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, ap, aq, R int32
	var ar, as, bF, S, bG, bH, bI, bJ, bK, bL int32
	var C, at, p, D, au, T, av, bM, s, aw, U, ax, E, f, bN, ay float64
	var H, az, V, bO, aA, aB, bP, aC, bQ, bR, bS float64
	var i, bT, bU, aD, aE, bV, bW, J, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var aF, b5, b6, b7, b8, b9, aG, aH, ca, cb, K, cc, cd, ce, cf, cg int64
	var ch, ci, cj, aI, aJ, aK, aL, ck, cl, cm, cn, aM, q, co, cp, cq int64
	var I, cr, cs, W, aN, ct, cu, cv, aO, cw, cx, aP, cy, cz, cA, cB int64
	var cC, cD, cE, aQ, aR, cF, cG, cH, cI, cJ, cK, cL, cM, cN, L, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, aS int64
	_, _, _, _, _ = a3, a5, a6, bb, bf
	t = 0
	aT = m.G0
	b = aT - 3328
	m.G0 = b
	X = -1
	l = t
	j = t
	u = t
	v = t
	w = t
	C = float64(0)
	Y = t
o:
	if X == 1 {
		x = l
		y = j
		z = u
		A = v
		B = w
		E = C
		al = Y
		goto g
	}
	if 33030144 <= uint32(b+1232) {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+1232)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	Fn1427(m, b+1232)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bU
	Fn3806(m, b+1200, b+680, 149152, 1616840)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bW
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = J
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	Fn2469(m, b+1040, b+664, b+648, b+632, b+616)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	Fn3806(m, b+1008, b+600, 123240, 1616912)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b5
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aZ + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3344)))
	at = *(*float64)(unsafe.Add(a, uint32(k)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = base.I64_extend_i32_u(Z) & 255
	n = b + 1208
	o = b + 1176
	p = base.F64_convert_i32_u(l1)
	if aF != 1 {
		goto p
	}
	aa = b + 1200
q:
	D = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
	r = l
s:
	if Z&255 == 1 {
		s = at
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	Fn1523(m, b+976, b+568)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+976))
	s = bM
t:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	F = j
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
v:
	if ac&ab == 0 {
		g = r
		h = F
		d = n
		e = o
		c = k
		f = p
		goto i
	}
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aG
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	Fn1331(m, b+944, l1, b+552)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[57]))
	ae = ad + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = ae
	a4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if ad < a4 {
		ai = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	a5 = 0
	af = *(*int32)(unsafe.Add(a, _consts[57]))
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	if af <= P {
		ag = P
		goto w
	}
	Q = P
x:
	if Q != 0 {
		goto y
	}
	G = 8
z:
	if G < af {
		Q = G
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = G
	ag = G
w:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[59]))
	ah = Fn1423(m, a7, ag*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = ah
	if ah != 0 {
		goto A
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	m.G0 = b + 3328
	return
d:
	goto B
a:
	bE = int32(m.ExcTag)
	dj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bE == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return
b:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	switch bu {
	case 0:
		goto E
	default:
	case 7:
		goto F
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	Fn1511(m, b+1136, 2)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	Fn3633(m, b+768, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cX
G:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c1
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	Fn3694(m, 42, 85048)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
I:
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	am = base.I32_trunc_sat_f64_u(bN)
	if am != 0 {
		goto J
	}
	ay = float64(1)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ay
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	an = Fn3674(m, bj, 6)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = an + bl
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk + 231
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(an)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	Fn355(m, b+864, b+424, l1, b+408, b+392, b+376)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+864))
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = H
	if 1 < uint64(I+-1) {
		goto L
	}
	az = float64(0)
	if base.F64_gt(H, az)|base.F64_lt(H, az) != 1 {
		goto e
	}
	W = I
	V = H
l:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(l3))) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	bO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bO
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	Fn2483(m, b+1104, b+344, b+328)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aO+-1) {
		goto M
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto f
	}
	goto b
N:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bg + -1
	aK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	ck = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	Fn1331(m, b+880, l1, b+536)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	Fn3692(m, b+520)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if be == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
	goto b
g:
	if al != 0 {
		goto N
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cb
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ce
	Fn2469(m, b+928, b+504, b+488, b+472, b+456)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bc + -1
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn1331(m, b+880, l1, b+440)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = x
	h = y
	d = z
	e = A
	c = B
	f = E
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	Fn1523(m, b+992, b+584)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = b + 992
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		N = 0
		goto O
	}
	au = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), au)), D)
	if base.F64_lt(T, float64(0)) != 0 {
		goto P
	}
	av = T
Q:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
O:
	ab = N
	r = N
	goto s
P:
	av = base.F64_add(T, au)
	goto Q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		O = 0
		goto R
	}
	aw = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), aw)), s)
	if base.F64_lt(U, float64(0)) != 0 {
		goto S
	}
	ax = U
T:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
R:
	F = O
	ac = O
	goto v
S:
	ax = base.F64_add(U, aw)
	goto T
j:
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
	aj = a9 + ai*164 + -164
	ak = b + 700
	if ak == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	x = r
	y = F
	z = n
	A = o
	B = k
	E = p
	al = 0
	goto g
A:
	a8 = *(*int32)(unsafe.Add(a, _consts[57]))
	ai = a8
	goto j
y:
	G = Q << 1
	goto z
U:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ay = float64(0)
	goto K
e:
	W = 195
	V = float64(89192)
	goto l
L:
	if I == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	bn = Fn3680(m, b+360)
	a = m.M
	if bn != 0 {
		W = I
		V = H
		goto l
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aP
	bP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	Fn2492(m, b+816, b+296, b+280)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cB = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	Fn3806(m, b+1072, b+264, 84560, 1616984)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	Fn3806(m, b+1056, b+248, 84576, 1617056)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aQ
	aR = 4686945940081213440
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	Fn2469(m, b+800, b+232, b+216, b+200, b+184)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cM
	goto b
M:
	if aO == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	bp = Fn3680(m, b+312)
	a = m.M
	if bp != 0 {
		goto b
	}
	goto f
m:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	goto G
F:
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto m
	}
	goto k
E:
	if base.I32_trunc_sat_f64_u(aC) != 0 {
		goto k
	}
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	Fn1559(m, b+736, b+88, 149152, b+72, 1617128, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	Fn3806(m, b+720, b+56, 148216, 1617200)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(d)))
	if dc != 1 {
		goto d
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_ne(bR, float64(0)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	Fn3806(m, b+1168, b+40, 147224, 1617272)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	Fn3694(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	df = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	Fn1559(m, b+704, b+24, 158224, b+8, 1617344, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
C:
	ap = int32(dj)
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	R = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = b + 700
	as = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as == 0 {
		goto n
	}
	if ar == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if bF == ar {
		goto W
	}
	S = 0
X:
	if S != 0 {
		bS = *(*float64)(unsafe.Add(a, uint32(b)+3320))
		bG = *(*int32)(unsafe.Add(a, uint32(b)+3316))
		bH = *(*int32)(unsafe.Add(a, uint32(b)+3312))
		bI = *(*int32)(unsafe.Add(a, uint32(b)+3308))
		bJ = *(*int32)(unsafe.Add(a, uint32(b)+3304))
		bK = *(*int32)(unsafe.Add(a, uint32(b)+3300))
		X = S
		l = bJ
		j = bK
		u = bI
		v = bH
		w = bG
		C = bS
		Y = aq
		goto o
	}
	Fn21(m, R, aq)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	S = as
	goto X
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dk, dl, b, c, e, dm, a3, a4, Q, F, a5, ap, a6, a7, dn, u int32
	var G, do, dp, dq, aq, dr, a8, ar, R, ds, dt, a9, du, dv, dw, dx int32
	var ba, bb, as, S, dy, dz, dA, bc, dB, v, H, dC, dD, dE, at, dF int32
	var bd, au, T, dG, dH, be, dI, dJ, dK, dL, I, U, dM, bf, bg, bh int32
	var dN, bi, d, bj, V, dO, dP, bk, dQ, bl, bm, bn, bo, av, aw, bp int32
	var bq, ax, W, dR, dS, dT, dU, w, dV, br, X, bs, bt, dW, dX, dY int32
	var dZ, d0, bu, d1, bv, d2, d3, d4, bw, d5, d6, d7, d8, d9, bx, by int32
	var ay, bz, x, az, bA, bB, bC, bD, aA, bE, J, aB, bF, bG, bH, bI int32
	var Y, aC, K, bJ, bK, bL, aD, aE, bM, bN, bO, bP, bQ, aF, Z, bR int32
	var bS, ea, bT, aa, aG, eb, bU, aH, bV, bW, L, bX, bY, j, bZ, h int32
	var ab, aI, aJ, y, b0, b1, b2, b3, ac, b4, ec, ed, b5, b6, N, aK int32
	var ee, b7, ef, b8, aL, aM, ad, b9, ca, cb, ae, aN, af, eg, cc, O int32
	var cd, ce, eh, cf, cg, ei, ch, aO, ej, ek, ci, aP, cj, ck, P, cl int32
	var el, em, aQ, aR, aS, en, cm, eo, z, ep, cn, eq, er, ag, co, es int32
	var et, cp, cq, cr, cs, ct, ah, eu, aT, aU, ev, cu, cv, ew, cw, cx int32
	var ex, cy, cz, ey, cA, cB, cC, ez, eA, eB, cD, eC, eD, eE, cE, cF int32
	var i, eF, eG, cG, aV, eH, eI, cH, cI, aW, cJ, aX, cK, cL, ai, cM int64
	var cN, cO, eJ, eK, eL, cP, aY, eM, eN, cQ, cR, aZ, cS, a0, cT, cU int64
	var aj, cV, cW, cX, eO, ak, cY, eP, k, cZ, eQ, eR, eS, c0, eT, eU int64
	var al, eV, eW, c1, am, eX, eY, eZ, c2, an, e0, e1, e2, e3, e4, e5 int64
	var e6, l, c3, e7, e8, e9, fa, fb, n, c4, fc, fd, fe, c5, ff, c6 int64
	var fg, fh, fi, c7, o, fj, a1, p, c8, fk, f, A, c9, fl, fm, da int64
	var fn, fo, db, fp, fq, q, dc, fr, fs, ft, dd, fu, fv, ao, fw, fx int64
	var fy, fz, de, fA, fB, fC, fD, fE, fF, fG, fH int64
	var r, df, s, B, fI, fJ, dg, dh, fK, C, a2, di, fL, g, D, fM float64
	var t, E, dj float64
	_, _, _, _, _, _ = dp, du, dx, dD, dI, dL
	dk = 0
	i = 0
	dl = m.G0
	b = dl - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.F64_mul(base.F64_convert_i32_u(dm), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	if base.F64_gt(r, float64(-2.147483649e+09)) == dk {
		goto p
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto p
	}
	Q = base.I32_trunc_sat_f64_s(r)
E:
	if 8 < Q {
		goto F
	}
	F = Q
G:
	a5 = 9
	if F < a5 {
		goto H
	}
	ap = F * a5
I:
	a6 = ap + 16
	if uint32(a6) < 8193 {
		goto J
	}
	a7 = 7
	dn = m.G0
	u = dn - 32
	m.G0 = u
	G = a6
q:
	do = *(*int32)(unsafe.Add(a, _consts[81]))
	if do != 0 {
		goto K
	}
	Fn3698(m)
	a = m.M
	goto q
p:
	if base.F64_lt(r, float64(0)) != 0 {
		goto L
	}
	a3 = 2147483647
M:
	if base.F64_ne(r, r) != 0 {
		goto N
	}
	a4 = a3
O:
	Q = a4
	goto E
L:
	a3 = -2147483648
	goto M
N:
	a4 = 0
	goto O
f:
	U = c + I
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(F)
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	bf = I + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto P
	}
	bh = bg
Q:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bh
	df = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = df
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	eP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eP
	Fn1786(m, b+768, b+496, b+480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi == 0 {
		goto R
	}
	d = 0
	s = float64(0)
	bj = bi
S:
	V = d | 1
	if d == 2147483646 {
		goto T
	}
	if uint32(bj) <= uint32(V) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dO) <= uint32(V) {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dP+V<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
h:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
V:
	B = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bn = base.I32_trunc_sat_f64_s(B)
W:
	bo = c + l2 + bn<<3
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if av == -1 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if aw == -1 {
		goto s
	}
	fI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(fI, float64(0)) != 0 {
		goto X
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[33]))))
	ax = bp * 12
	W = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
	dR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	if uint32(dR) <= uint32(W) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34]))) = W + bq
	dS = *(*int32)(unsafe.Add(a, _consts[36]))
	dT = 72
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(W)>>4)))) = uint8(dT)
	w = W
Z:
	dV = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	X = br + w
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	bs = w + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, br+bs, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(av)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	eV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	bt = b + 768
	Fn3779(m, bt, w, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	eW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	Fn3779(m, bt, w, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(w)
aa:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	if base.F64_ne(s, base.F64_convert_i32_u(d)) != 0 {
		goto ab
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dY) <= uint32(d) {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dZ) <= uint32(d) {
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+d0+d<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
j:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fB
ad:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fH
	Fn1531(m, b+768, b+32, b+16, b, 14)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
c:
	cE = d + 2
	dj = base.F64_convert_i32_u(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(dj, base.F64_convert_i32_u(cF)) != 0 {
		d = cE
		s = dj
		bj = cF
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = df
	m.G0 = b + 784
	return
J:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+23)>>3))+uint32(_consts[82]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[33]))))
	as = ba * 12
	S = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	if uint32(dy) <= uint32(S) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34]))) = S + bb
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
	dA = 7
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(S)>>4)))) = uint8(dA)
	I = S
	goto f
F:
	F = (Q + 7) & 2147483640
	goto G
H:
	ap = F<<3 + 8
	goto I
af:
	I = a9
	goto f
ag:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	eJ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(eJ) >> 20)
	dw = *(*int32)(unsafe.Add(a, _consts[85]))
	dx = Fn3668(m, dw, 33562026, u)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = u + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[34]))) = R + a8
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(R)>>4)))) = uint8(a7)
	a9 = R
	goto t
K:
	dp = 0
	eF = *(*int64)(unsafe.Add(a, _consts[86]))
	eG = *(*int64)(unsafe.Add(a, _consts[87]))
	cG = eF + eG
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	eH = *(*int64)(unsafe.Add(a, _consts[89]))
	if eH < 51 {
		aX = aV
		goto ai
	}
	eI = *(*int64)(unsafe.Add(a, _consts[90]))
	cH = eI << 1
	cI = 134217728
	if cH < cI {
		goto aj
	}
	aW = cI
ak:
	if aV < aW {
		goto al
	}
	cJ = aV
am:
	aX = cJ
ai:
	cK = 134217728
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	if uint64(cL) < uint64(cK) {
		goto an
	}
	ai = 0
ao:
	cM = 1048576
	if uint64(cM) < uint64(ai) {
		goto ap
	}
	cN = cM
aq:
	if uint64(ai) < uint64(aX) {
		goto ar
	}
	cO = aX
as:
	if cG < cO {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn3717(m, cG)
	a = m.M
at:
	if uint32(G) < 8193 {
		goto au
	}
	dq = Fn3718(m, G, a7)
	a = m.M
	a9 = dq
	goto t
aj:
	aW = cH
	goto ak
al:
	cJ = aW
	goto am
an:
	ai = int64(uint64(cK-cL) >> 2)
	goto ao
ap:
	cN = ai
	goto aq
ar:
	cO = cN
	goto as
au:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[82]))))
	dr = Fn3716(m, aq)
	a = m.M
	if dr == 0 {
		goto ag
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[33]))))
	ar = aq * 12
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[34])))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	if uint32(ds) <= uint32(R) {
		G = a8
		goto q
	}
	goto ah
ae:
	bc = 7
	dB = m.G0
	v = dB - 32
	m.G0 = v
	H = bb
u:
	dC = *(*int32)(unsafe.Add(a, _consts[81]))
	if dC != 0 {
		goto av
	}
	Fn3698(m)
	a = m.M
	goto u
aw:
	I = be
	goto f
ax:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	eO = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(eO) >> 20)
	dK = *(*int32)(unsafe.Add(a, _consts[85]))
	dL = Fn3668(m, dK, 33562026, v)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = v + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34]))) = T + bd
	dH = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(T)>>4)))) = uint8(bc)
	be = T
	goto v
av:
	dD = 0
	eK = *(*int64)(unsafe.Add(a, _consts[86]))
	eL = *(*int64)(unsafe.Add(a, _consts[87]))
	cP = eK + eL
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	eM = *(*int64)(unsafe.Add(a, _consts[89]))
	if eM < 51 {
		a0 = aY
		goto az
	}
	eN = *(*int64)(unsafe.Add(a, _consts[90]))
	cQ = eN << 1
	cR = 134217728
	if cQ < cR {
		goto aA
	}
	aZ = cR
aB:
	if aY < aZ {
		goto aC
	}
	cS = aY
aD:
	a0 = cS
az:
	cT = 134217728
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	if uint64(cU) < uint64(cT) {
		goto aE
	}
	aj = 0
aF:
	cV = 1048576
	if uint64(cV) < uint64(aj) {
		goto aG
	}
	cW = cV
aH:
	if uint64(aj) < uint64(a0) {
		goto aI
	}
	cX = a0
aJ:
	if cP < cX {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn3717(m, cP)
	a = m.M
aK:
	if uint32(H) < 8193 {
		goto aL
	}
	dE = Fn3718(m, H, bc)
	a = m.M
	be = dE
	goto v
aA:
	aZ = cQ
	goto aB
aC:
	cS = aZ
	goto aD
aE:
	aj = int64(uint64(cT-cU) >> 2)
	goto aF
aG:
	cW = aj
	goto aH
aI:
	cX = cW
	goto aJ
aL:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[82]))))
	dF = Fn3716(m, at)
	a = m.M
	if dF == 0 {
		goto ax
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[33]))))
	au = at * 12
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	dG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	if uint32(dG) <= uint32(T) {
		H = bd
		goto u
	}
	goto ay
P:
	bh = bf
	goto Q
b:
	return
g:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	goto h
T:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(V)
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	eS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eS
	Fn1759(m, b+688, b+464, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	goto V
U:
	if k&4398046511104 != 0 {
		bk = b + 768
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
r:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aM
	}
	bl = 2147483647
aN:
	if base.F64_ne(B, B) != 0 {
		goto aO
	}
	bm = bl
aP:
	bn = bm
	goto W
aM:
	bl = -2147483648
	goto aN
aO:
	bm = 0
	goto aP
i:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = de
	goto j
s:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fb
	bv = base.F64_ne(s, base.F64_convert_i32_u(d))
	if bv != 0 {
		goto aQ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d2) <= uint32(d) {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d3) <= uint32(d) {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+d4+d<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	fj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fj
	C = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a2 = float64(0)
	a1 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d7) <= uint32(d) {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d8) <= uint32(d) {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+d9+d<<3)))
	if p == 0 {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto aS
	}
	f = o
	g = C
	D = base.F64_reinterpret_i64(p)
	A = 1
d:
	by = base.I32_wrap_i64(A)
	if by == 5 {
		j = 0
		goto w
	}
	ay = base.I32_trunc_sat_f64_u(D)
	bz = 2147483647
	if uint32(ay) < uint32(bz) {
		goto aT
	}
	x = bz
aU:
	az = *(*int32)(unsafe.Add(a, uint32(c+ay)))
	if by != 67 {
		goto aV
	}
	bA = 1
	bB = az << (uint(bA) % 32)
	if bA <= bB {
		goto aW
	}
	L = 374761393
m:
	bX = (int32(uint32(L)>>15) ^ L) * -2048144777
	bY = (int32(uint32(bX)>>13) ^ bX) * -1028477379
	j = int32(uint32(bY)>>16) ^ bY
w:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bZ = base.I32_trunc_sat_f64_u(fM)
	if bZ == 0 {
		goto a
	}
	h = c + bZ
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if ab != 0 {
		goto aX
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = aI * 20
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = aJ + y
	if base.I32_wrap_i64(f) != 5 {
		goto aY
	}
	if aJ < 1 {
		goto a
	}
	b1 = base.I32_trunc_sat_f64_u(g)
	b2 = 2147483647
	if uint32(b1) < uint32(b2) {
		goto aZ
	}
	b3 = b2
a0:
	ac = y
a1:
	b4 = c + ac
	ec = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if ec != b3 {
		goto a2
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	if ed&255 == 5 {
		z = ac
		goto e
	}
a2:
	b5 = ac + 20
	if b5 < b0 {
		ac = b5
		goto a1
	}
a:
	if bv != 0 {
		goto a3
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ez) <= uint32(d) {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eA) <= uint32(d) {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+eB+d<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
o:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fv
a5:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	fw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn1531(m, b+768, b+240, b+224, b+208, 14)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto b
	}
	goto c
X:
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fJ))
	dg = base.F64_convert_i32_s(aw)
	dh = base.F64_convert_i32_s(av)
	if l4 != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = am
	eX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	eY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	Fn2108(m, b+592, b+144, b+128, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
a7:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	goto aa
Y:
	dU = Fn3696(m, bq, 72)
	a = m.M
	w = dU
	goto Z
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c2 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e2
	Fn2165(m, b+592, b+192, b+176, b+160)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	goto a7
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e9
	Fn1759(m, b+656, b+64, b+48)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	goto ad
ac:
	if l&4398046511104 != 0 {
		bu = b + 768
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
x:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = c8
	g = di
	D = fL
	A = fk
	goto d
k:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	goto l
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = s
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	fc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	fe = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fe
	Fn1759(m, b+768, b+432, b+416)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = s
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	ff = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ff
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	fg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fi
	fK = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Fn1759(m, b+768, b+400, b+384)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	c8 = c5
	di = fK
	goto x
aR:
	if n&4398046511104 != 0 {
		bw = b + 768
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
aS:
	if p&4398046511104 != 0 {
		bx = b + 768
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		c8 = o
		di = C
		goto x
	}
	f = o
	g = C
	D = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	A = int64(uint64(p)>>43) & 255
	goto d
aT:
	x = ay
	goto aU
aV:
	aF = az + x
	if az < 4 {
		aa = x
		aG = 374761393
		goto a8
	}
	Z = x
	bR = 374761393
a9:
	bS = Z + 4
	ea = *(*int32)(unsafe.Add(a, uint32(c+4+Z)))
	bT = base.I32_rotl(ea*-1028477379+bR, int32(17)) * 668265263
	if Z+8 <= aF {
		Z = bS
		bR = bT
		goto a9
	}
	aa = bS
	aG = bT
a8:
	if aF == aa {
		aH = aG
		goto ba
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+aa)+4))
	bU = -1
	aH = base.I32_rotl(eb&int32(int64(bU<<(uint((aF-aa)<<3)%32))^int64(bU))*-1028477379+aG, int32(17)) * 668265263
ba:
	bV = (int32(uint32(aH)>>15) ^ aH) * -2048144777
	bW = (int32(uint32(bV)>>13) ^ bV) * -1028477379
	j = int32(uint32(bW)>>16) ^ bW
	goto w
aW:
	bC = bB + x
	bD = 0
	aA = bD
	bE = bD
	J = x + 2
	aB = 374761393
bb:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+J+2))))
	bG = int32(int64(bF&255<<(uint(aA)%32)) | int64(bE))
	bH = aA + 8
	if bH != 32 {
		Y = bH
		aC = bG
		K = aB
		goto bc
	}
	bI = 0
	Y = bI
	aC = bI
	K = base.I32_rotl(bG*-1028477379+aB, int32(17)) * 668265263
bc:
	bJ = int32(uint32(bF) >> 8)
	if bJ == 0 {
		aD = Y
		aE = aC
		goto bd
	}
	bK = int32(int64(bJ<<(uint(Y)%32)) | int64(aC))
	bL = Y + 8
	if bL == 32 {
		goto be
	}
	aD = bL
	aE = bK
bd:
	if bC <= J {
		goto bf
	}
	bO = aD
	bP = aE
	bQ = K
bg:
	aA = bO
	bE = bP
	J = J + 2
	aB = bQ
	goto bb
bf:
	if aD == 0 {
		L = K
		goto m
	}
	L = base.I32_rotl(aE*-1028477379+K, int32(17)) * 668265263
	goto m
be:
	bM = base.I32_rotl(bK*-1028477379+K, int32(17)) * 668265263
	bN = 0
	if J < bC {
		bO = bN
		bP = bN
		bQ = bM
		goto bg
	}
	L = bM
	goto m
y:
	if cC != 0 {
		goto c
	}
	goto a
z:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bh
	}
	cA = 2147483647
bi:
	if base.F64_ne(E, E) != 0 {
		goto bj
	}
	cB = cA
bk:
	cC = cB
	goto y
aX:
	if base.I32_wrap_i64(f) != 5 {
		goto bl
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cn == 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[91]))
	er = *(*int32)(unsafe.Add(a, uint32(c+eq+ab*24)+8))
	ag = c + 17 + er
	co = cn
bm:
	es = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	if es != base.I32_trunc_sat_f64_u(g) {
		goto bn
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if et&255 == 5 {
		goto c
	}
bn:
	cp = co + -1
	if cp == 0 {
		goto a
	}
	ag = ag + 12
	co = cp
	goto bm
e:
	if z == 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = base.F64_add(base.F64_div(base.F64_convert_i32_s(z-ep), float64(20)), float64(1))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cC = base.I32_trunc_sat_f64_s(E)
	goto y
aY:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b6&8 != 0 {
		goto bo
	}
	if aJ < 1 {
		goto a
	}
	N = y
bp:
	aK = c + N
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ee != j {
		goto bq
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if b7 == base.I32_trunc_sat_f64_u(g) {
		z = N
		goto e
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	fl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	ef = Fn3787(m, b+304, b+288)
	a = m.M
	if ef != 0 {
		z = N
		goto e
	}
bq:
	b8 = N + 20
	if b8 < b0 {
		N = b8
		goto bp
	}
	goto a
aZ:
	b3 = b1
	goto a0
bo:
	if b6&32 == 0 {
		goto br
	}
	aL = c + y
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	ad = aM & 31
	b9 = int32(1) << (uint(aM) % 32)
	if b9 < 16 {
		ae = 0
		goto A
	}
	if 15 < uint32(ad) {
		goto bs
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(ad) % 32))
bt:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ae = base.I32_trunc_sat_f64_s(t)
A:
	aN = int32(int64(aL) + int64(int32(20)<<(uint(aM)%32)))
	if ae == 0 {
		goto bu
	}
	base.MemoryFill(m, aN, int32(0), ae)
bu:
	if aI < 1 {
		goto bv
	}
	af = 0
bw:
	eg = *(*int32)(unsafe.Add(a, uint32(aL+af*20)))
	cc = eg
bx:
	O = cc & int32(int64(int32(2)<<(uint(ad)%32))+int64(int32(-1)))
	if b9 < 32769 {
		goto by
	}
	cd = 2
	ce = aN + int32(uint32(O)>>(uint(cd)%32))*20 + O<<(uint(cd)%32)&12
	eh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if eh != 0 {
		goto C
	}
	cf = af + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	aO = cf
bz:
	if aO != aI {
		af = aO
		goto bw
	}
bv:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ek = ej & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ek)
br:
	ci = c + y
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+19)))
	cj = int32(int64(ci) + int64(int32(20)<<(uint(aP)%32)))
	ck = j
bA:
	P = ck & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aP)%32) < 32769 {
		goto bB
	}
	cl = 2
	el = *(*int32)(unsafe.Add(a, uint32(cj+int32(uint32(P)>>(uint(cl)%32))*20+P<<(uint(cl)%32)&12)))
	aQ = el
bC:
	if aQ == 0 {
		goto a
	}
	aR = y + -20 + aQ*20
	aS = c + aR
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	if en != j {
		goto bD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cm == base.I32_trunc_sat_f64_u(g) {
		z = aR
		goto e
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cm)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	fn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	eo = Fn3787(m, b+336, b+320)
	a = m.M
	if eo != 0 {
		z = aR
		goto e
	}
bD:
	ck = P + 1
	goto bA
B:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bE
	}
	ca = 2147483647
bF:
	if base.F64_ne(t, t) != 0 {
		goto bG
	}
	cb = ca
bH:
	ae = cb
	goto A
bs:
	t = base.F64_convert_i32_s(int32(10) << (uint(ad) % 32))
	goto bt
bE:
	ca = -2147483648
	goto bF
bG:
	cb = 0
	goto bH
bI:
	ch = af + 1
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(ch)
	aO = ch
	goto bz
C:
	cc = O + 1
	goto bx
by:
	cg = aN + O>>3*20 + O<<1&14
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if ei == 0 {
		goto bI
	}
	goto C
bB:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(cj+P>>3*20+P<<1&14))))
	aQ = em
	goto bC
bl:
	if ab == 1 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[91]))
	cr = ab * 24
	cs = cq + cr
	ct = c + cs
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+6)))
	if 11 < uint32(ah) {
		goto bJ
	}
	if ah == 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	aT = c + eu + 8
	aU = 0
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ev == j {
		goto bL
	}
	cu = aU + 1
	if ah != cu {
		aT = aT + 12
		aU = cu
		goto bK
	}
	goto a
D:
	ex = *(*int32)(unsafe.Add(a, uint32(c+cx+cr)+8))
	cy = c + ex + cw*12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == base.I32_trunc_sat_f64_u(g) {
		goto c
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(cy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	fp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fq
	ey = Fn3787(m, b+368, b+352)
	a = m.M
	if ey == 0 {
		goto a
	}
	goto c
bL:
	cw = aU + 1
	cx = cq
	goto D
bJ:
	cv = Fn2050(m, cs, ah, j)
	a = m.M
	if cv == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, _consts[91]))
	cw = cv
	cx = ew
	goto D
bh:
	cA = -2147483648
	goto bi
bj:
	cB = 0
	goto bk
n:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	goto o
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = s
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	fr = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	ft = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ft
	Fn1759(m, b+640, b+272, b+256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	goto a5
a4:
	if q&4398046511104 != 0 {
		cD = b + 768
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ad, ae, af, bL, bM, O, bN, ag, bO, bP, ah, ai, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, aj, ak, al, bY, bZ, am, j, an, ao, b0, ap int64
	var b1, b2, aq, b3, b4, b5, b6, b7, b8, b9, ar, ca, as, k, at, au int64
	var cb, cc, cd, ce, cf, av, l, aw, ax, cg, ch, ci, cj, ck, ay, n int64
	var az, aA, cl, cm, cn, co, cp, aB, o, aC, aD, cq, cr, cs, ct, cu int64
	var aE, p, aF, aG, cv, cw, cx, cy, cz, aH, q, aI, aJ, cA, cB, cC int64
	var cD, cE, aK, r, aL, aM, cF, cG, cH, cI, cJ, P, cK, aN, x, cL int64
	var cM, cN, aO, s, cO, cP, cQ, f, cR, cS, Q, cT, cU, R, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, aP, c3, aQ, c4, c5, aR, aS, c6, c7, c8 int64
	var c9, da, db int64
	var dc, b, dd, S, de, E, df, aT, dg, dh, di, dj, T, aU, dk, e int32
	var c, t, U, dl, F, dm, aV, dn, do, dp, dq, aW, dr, ds, dt, du int32
	var dv, dw, dx, aX, dy, dz, dA, dB, aY, dC, dD, dE, dF, aZ, dG, dH int32
	var dI, dJ, a0, dK, dL, dM, dN, a1, dO, dP, dQ, dR, a2, dS, dT, dU int32
	var dV, a3, dW, G, u, dX, g, a4, dY, V, a5, a6, W, a7, a8, dZ int32
	var d0, d1, h, d2, d3, a9, d4, d5, ba, d6, d7, bb, d8, d9, bc, bd int32
	var be, X, H, ea, eb, ec, Y, ed, ee, Z, bf, ef int32
	var bg, bh, eg, eh, ei, ej, ek, el, bi, v, em, I, J, bj, K, bk float64
	var bl, bm, aa, bn, bo, en, y, z, A, B, C, bp, bq, D, br, eo float64
	var ab, bs, bt, i, bu, bv, bw, L, N, ep, eq, bx, by, bz, er, es float64
	var bA, bB, bC, bD, ac, bE, w, bF, et, bG, eu, bH, bI, bJ, bK, ev float64
	var ew float64
	_ = dY
	d = 0
	dc = m.G0
	b = dc - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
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
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dd != 0 {
		goto u
	}
	S = b + 768
	de = m.G0
	E = de - 16
	m.G0 = E
	df = *(*int32)(unsafe.Add(a, _consts[92]))
	aT = Fn1635(m, df, 1, E+8)
	a = m.M
	if aT == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = aT
w:
	m.G0 = E + 16
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dh = base.I32_div_s(dg, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bM), float64(1000)), base.F64_convert_i32_s(dh))
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn1648(m, b+688, b+80)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(O) < uint64(ag+-1) {
		goto x
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto p
	}
b:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
y:
	m.G0 = b + 784
	return
u:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(ei)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dw != 0 {
		goto B
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = as
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	if base.I32_wrap_i64(au) != 1 {
		goto C
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
D:
	v = *(*float64)(unsafe.Add(a, uint32(b)+768))
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dz) < 2 {
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(dA) {
		goto F
	}
E:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	if base.I32_wrap_i64(ax) != 1 {
		goto G
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
H:
	em = *(*float64)(unsafe.Add(a, uint32(b)+768))
	I = float64(0)
	if t < 3 {
		y = float64(1)
		z = I
		A = I
		B = I
		C = I
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dD) < 3 {
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(dE) {
		goto J
	}
I:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
h:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	if base.I32_wrap_i64(aA) != 1 {
		goto K
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
L:
	J = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 3 {
		goto M
	}
	bj = float64(0)
	bk = bj
	bl = bj
N:
	bm = float64(0)
	y = J
	z = bk
	A = bl
	B = bm
	C = bm
g:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = v
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	cK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
	G = b + 768
	u = b + 368
	dX = m.G0
	g = dX - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	if aN == P {
		goto O
	}
	bp = float64(0)
P:
	*(*float64)(unsafe.Add(a, uint32(G))) = bp
	if aN != 1 {
		goto Q
	}
	bq = *(*float64)(unsafe.Add(a, uint32(u)))
	x = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	cL = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cN
	a4 = Fn3801(m, g+16, g)
	a = m.M
	if a4 != 2 {
		h = a4
		goto c
	}
	dY = base.B2i32(base.I32_wrap_i64(x) == 2)
	if base.I32_wrap_i64(x) == 2 {
		goto R
	}
	D = bq
S:
	if base.I32_wrap_i64(x) == 2 {
		goto T
	}
	aO = x
U:
	V = base.I32_wrap_i64(aO)
	a5 = V & -129
	if a5 != 67 {
		goto q
	}
	if V != 1 {
		goto q
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto V
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	if h != 0 {
		goto W
	}
	br = float64(1)
X:
	*(*float64)(unsafe.Add(a, uint32(G))) = br
Q:
	m.G0 = g + 32
	eo = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(eo, float64(0)) != 0 {
		bw = math.Float64frombits(uint64(0x7ff8000000000000))
		goto Y
	}
	ab = float64(0)
	if base.F64_gt(v, ab)|base.F64_lt(v, ab) != 1 {
		i = ab
		goto n
	}
	if base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Z
	}
	i = v
n:
	if base.F64_le(i, float64(99)) != 0 {
		goto aa
	}
	bu = i
ab:
	if base.F64_ge(i, float64(0)) != 0 {
		goto ac
	}
	bv = i
ad:
	bw = bv
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = em
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	cO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cQ
	Fn1651(m, b+768, b+352, b+336, b+320)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = B
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	cR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	L = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	cT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	cU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	Fn2232(m, b+768, b+304, b+288, b+272, b+256)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+776))
	N = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a9 = 1
	if base.I32_wrap_i64(Q) != a9 {
		ba = a9
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	if Q != 1 {
		goto af
	}
	bx = L
	by = L
ag:
	bz = base.F64_sub(by, bx)
	ba = base.F64_ne(bz, bz)
ae:
	if base.I32_wrap_i64(R) != 1 {
		bb = 1
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	if R != 1 {
		goto ai
	}
	bA = N
	bB = N
aj:
	bC = base.F64_sub(bB, bA)
	bb = base.F64_ne(bC, bC)
ah:
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
	if bb|ba != 0 {
		w = bD
		goto r
	}
	ac = base.F64_add(base.F64_mul(L, float64(8.64e+07)), N)
	bE = base.F64_sub(ac, ac)
	if base.F64_ne(bE, bE) != 0 {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	w = ac
r:
	bF = base.F64_sub(w, w)
	if base.F64_ne(bF, bF) != 0 {
		bG = bD
		goto ak
	}
	et = Fn3689(m, w, 0)
	a = m.M
	bG = base.F64_sub(w, et)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bG
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	Fn1631(m, b+768, b+176)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
al:
	eu = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bH = eu
am:
	d9 = 1
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	bd = 10
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<(uint(d9)%32))+uint32(_consts[33]))))
	X = bc * 12
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	ea = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	if uint32(ea) <= uint32(H) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34]))) = H + be
	eb = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(H)>>4)))) = uint8(bd)
	Y = H
ao:
	*(*float64)(unsafe.Add(a, uint32(e+Y))) = bH
	bI = base.F64_convert_i32_u(Y)
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aQ+-1) {
		goto ap
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto o
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*float64)(unsafe.Add(a, uint32(l0))) = bI
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(E)+8))
	ae = 1000000000
	af = base.I64_div_u_s(ad, ae)
	*(*int64)(unsafe.Add(a, uint32(S))) = af
	bL = ad - af*ae
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(bL)
	goto w
p:
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eg) == 73712 {
		goto b
	}
	ah = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn1777(m, b+768, b+48, b+32, 132808088)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if T&-129 == 67 {
		goto b
	}
	if T < 6 {
		goto b
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aU = 0
	if base.B2i32(T != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eh) != aU) == aU {
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn1786(m, b+736, b+16, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
x:
	if ag == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	di = Fn3680(m, b+64)
	a = m.M
	if di == 0 {
		goto b
	}
	goto p
a:
	return
A:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp != 0 {
		goto aq
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = am
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b0
	if base.I32_wrap_i64(ao) != 10 {
		goto ar
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ek = *(*float64)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ej))))
	bi = ek
as:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bi
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	Fn1631(m, b+768, b+496)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto al
z:
	U = b + 768
	dl = m.G0
	F = dl - 16
	m.G0 = F
	dm = *(*int32)(unsafe.Add(a, _consts[92]))
	aV = Fn1635(m, dm, 1, F+8)
	a = m.M
	if aV == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = aV
au:
	m.G0 = F + 16
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+776))
	do = base.I32_div_s(dn, int32(1000000))
	bH = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bZ), float64(1000)), base.F64_convert_i32_s(do))
	goto am
at:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	aj = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ak = 1000000000
	al = base.I64_div_u_s(aj, ak)
	*(*int64)(unsafe.Add(a, uint32(U))) = al
	bY = aj - al*ak
	*(*uint32)(unsafe.Add(a, uint32(U)+8)) = uint32(bY)
	goto au
aq:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+dq)))
	if j == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = an
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
		goto i
	}
	if j&4398046511104 != 0 {
		aW = b + 768
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
ar:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	aq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	Fn1765(m, b+672, b+560, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if b3&4294967167 != 67 {
		goto av
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b5
	Fn1649(m, b+768, b+512)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
s:
	el = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bi = el
	goto as
av:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dt == 1 {
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = b7
		goto s
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	Fn1514(m, b+768, b+528)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto s
B:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+dx)))
	if k == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
		goto e
	}
	if k&4398046511104 != 0 {
		aX = b + 768
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
C:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	Fn1514(m, b+768, b+480)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto D
F:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dB)+8))
	if l == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		aY = b + 768
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
G:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	Fn1514(m, b+768, b+464)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto H
J:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+dF)+16))
	if n == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
		goto h
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
		goto h
	}
	if n&4398046511104 != 0 {
		aZ = b + 768
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
K:
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	Fn1514(m, b+768, b+448)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto L
aw:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dL) < 5 {
		goto ax
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(dM) {
		goto ay
	}
ax:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cv
	if base.I32_wrap_i64(aG) != 1 {
		goto az
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
aA:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 5 {
		goto aB
	}
	bn = float64(0)
	y = J
	z = bn
	A = K
	B = aa
	C = bn
	goto g
M:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dH) < 4 {
		goto aC
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(dI) {
		goto aD
	}
aC:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cq
	if base.I32_wrap_i64(aD) != 1 {
		goto aE
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
aF:
	K = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 5 <= uint32(t) {
		goto aw
	}
	bk = float64(0)
	bl = K
	goto N
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dJ)+24))
	if o == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
		goto k
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
		goto k
	}
	if o&4398046511104 != 0 {
		a0 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aE:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cu
	Fn1514(m, b+768, b+432)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto aF
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+dN)+32))
	if p == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
		goto j
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
		goto j
	}
	if p&4398046511104 != 0 {
		a1 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
az:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	Fn1514(m, b+768, b+416)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aA
aB:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dP) < 6 {
		goto aG
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 < uint32(dQ) {
		goto aH
	}
aG:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	if base.I32_wrap_i64(aJ) != 1 {
		goto aI
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
aJ:
	bo = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 7 <= uint32(t) {
		goto aK
	}
	y = J
	z = bo
	A = K
	B = aa
	C = float64(0)
	goto g
aH:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+dR)+40))
	if q == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
		goto l
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
		goto l
	}
	if q&4398046511104 != 0 {
		a2 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
aI:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	Fn1514(m, b+768, b+400)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aJ
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dT) < 7 {
		goto aL
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(dU) {
		goto aM
	}
aL:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	cF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cF
	if base.I32_wrap_i64(aM) != 1 {
		goto aN
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cH
aO:
	en = *(*float64)(unsafe.Add(a, uint32(b)+768))
	y = J
	z = bo
	A = K
	B = aa
	C = en
	goto g
aM:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+dV)+48))
	if r == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
		goto m
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
		goto m
	}
	if r&4398046511104 != 0 {
		a3 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
aN:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cJ
	Fn1514(m, b+768, b+384)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto aO
O:
	bp = float64(1)
	goto P
R:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bq))
	goto S
t:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+a8)))
	h = base.B2i32(d1 == dZ)
	goto c
q:
	W = 0
	if V != 1 {
		h = W
		goto c
	}
	if a5 != 67 {
		h = W
		goto c
	}
	if base.F64_ne(D, float64(0)) != 0 {
		h = W
		goto c
	}
	a7 = base.I32_trunc_sat_f64_u(D)
	if a7 != 0 {
		a8 = a7
		goto t
	}
	h = 1
	goto c
T:
	aO = 1
	goto U
V:
	a6 = base.I32_trunc_sat_f64_u(D)
	if a6 != 0 {
		a8 = a6
		goto t
	}
	h = 1
	goto c
W:
	br = float64(0)
	goto X
Z:
	bs = float64(0)
	bt = base.F64_trunc(v)
	if base.F64_eq(bt, bs) != 0 {
		i = bs
		goto n
	}
	i = bt
	goto n
aa:
	bu = base.F64_add(i, float64(1900))
	goto ab
ac:
	bv = bu
	goto ad
af:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	Fn1523(m, b+768, b+240)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	ep = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1523(m, b+752, b+224)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bx = eq
	by = ep
	goto ag
ai:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	Fn1523(m, b+768, b+208)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	er = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1523(m, b+752, b+192)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bA = es
	bB = er
	goto aj
an:
	ec = Fn3696(m, be, bd)
	a = m.M
	Y = ec
	goto ao
o:
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ev) == 73712 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 10
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
	aR = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	Fn1777(m, b+768, b+144, b+128, 132808088)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if Z&-129 == 67 {
		goto d
	}
	if Z < 6 {
		goto d
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bf = 0
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ew) != bf) == bf {
		goto d
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	Fn1786(m, b+736, b+112, b+96)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto d
ap:
	if aQ == 0 {
		goto d
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c5
	ed = Fn3680(m, b+160)
	a = m.M
	if ed == 0 {
		goto d
	}
	goto o
	goto o
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aQ, a, aR, aS, aT, aU, u, Q, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, d, e, a7, a8, a9, ba, R, bb, bc, S, f, T int32
	var v, bd, be, bf, U, bg, bh, bi, bj, bk, bl, bm, bn, bo, V, bp int32
	var W, r, bq, X, g, br, bs, bt, Y, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, w, Z, x, aa, ab, y, ac, h, bE, bF, bG, ad, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP int32
	var c, ae, af, bQ, bR, bS, bT, ag, ah, ai, bU, bV, aj, bW, ak, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, al, cb, cc int64
	var q, am, cd, ce, an, cf, cg, ch, ci, cj, ck, cl, cm, cn, ao, i int64
	var co, z, ap, cp, cq, A, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, aq, j, cY, B, ar, cZ, c0, C, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, as, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, at, du, dv int64
	var dw, D, au, av, aw, k, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, ax, ay, dP, az, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, E, F, aA, G, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, aB, aC, ec, ed, ee, ef int64
	var aD, eg, eh, ei, ej, ek, el, aE, aF, n, em, en, aG, eo, H, ep float64
	var eq, I, er, aH, aI, o, es, aJ, et, J, eu, ev, ew, s, aK, ex float64
	var K, aL, L, l, aM, N, aN, p, ey, ez, t, O, P, aO, aP float64
	_, _ = a7, a8
	aQ = m.G0
	a = aQ - 3360
	m.G0 = a
	if 33030144 <= uint32(a+1248) {
		goto l
	}
	aR = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aR-(a+1248)) < 131073 {
		goto l
	}
	Fn1427(m, a+1248)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ae
	af = 4692241325519536128
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = af
	bQ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = af
	Fn2272(m, a+1232, a+960, a+944)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bT
	Fn2267(m, a+1216, a+928)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if ag != 1 {
		goto B
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.F64_eq(aD, aD) != 0 {
		goto d
	}
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = 0
C:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aj
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = 0
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ak
	if aj != ak {
		goto D
	}
	eg = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.F64_lt(eg, float64(0)) == 0 {
		goto n
	}
e:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
E:
	m.G0 = a + 3360
	return
a:
	return
d:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bV
	Fn1674(m, a+1200, a+880)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto C
B:
	u = base.I32_wrap_i64(ag)
	Q = u & -129
	if Q != 67 {
		goto F
	}
	if Q == 67 {
		goto G
	}
F:
	if u != u {
		goto m
	}
	goto d
G:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ah
	aV = Fn3787(m, a+912, a+896)
	b = m.M
	if aV != 0 {
		goto d
	}
	goto m
o:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cc
	Fn3806(m, a+3344, a+768, 494656, 1718656)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = q
	am = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = am
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = base.I32_wrap_i64(q)
	a7 = base.B2i32(e == 72)
	a8 = base.B2i32(e&-129 != 67)
H:
	if e == 72 {
		goto I
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ce
	Fn2465(m, a+3344, a+752)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = an
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cf
	if an == 1 {
		R = a + 1200
		goto J
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ch
	Fn1523(m, a+3344, a+736)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	R = a + 3344
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 1
	ek = *(*float64)(unsafe.Add(b, uint32(R)))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_add(ek, float64(-1))
	if e&-129 != 67 {
		goto K
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cl
	Fn1679(m, a+3344, a+688, a+672)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cn
f:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if cD != 1 {
		goto p
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if cE != 1 {
		goto p
	}
	ep = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	eq = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.F64_le(ep, eq) != 0 {
		goto q
	}
L:
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = 0
	if e != 72 {
		goto M
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	bB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ev))))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(bB)
	w = a + 1200
r:
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = D
	ew = *(*float64)(unsafe.Add(b, uint32(w)))
	s = base.F64_add(ew, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = s
	au = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.F64_gt(s, float64(1)) == 0 {
		aA = D
		G = au
		aO = s
		aP = aK
		goto N
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	Z = base.I32_trunc_sat_f64_u(ex)
	x = d + Z
	av = D
	aw = au
	K = s
	aL = aK
	L = float64(0)
O:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	l = base.F64_add(L, K)
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = l
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	y = ab >> 1
	p = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = p
	if e != 72 {
		goto R
	}
	if -1 < y {
		h = y
		goto S
	}
	if base.F64_gt(p, float64(0)) != 0 {
		goto T
	}
	ac = 0
U:
	h = ac
S:
	if 2147483646 < uint32(h) {
		goto s
	}
	if base.F64_ne(p, base.F64_convert_i32_u(h)) != 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(bE) <= uint32(h) {
		goto g
	}
	bF = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bF) <= uint32(h) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(b, uint32(x)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bG+h<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = k
h:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ay
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dP
	if base.I32_wrap_i64(ay) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(Z)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = az
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dQ
	Fn2157(m, a+3344, a+144, h)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dS
W:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dU
i:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if dV != 1 {
		goto t
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if dW != 1 {
		goto t
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	ez = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	if base.F64_le(ey, ez) == 0 {
		goto j
	}
X:
	E = av
	F = 1
	t = K
	O = p
	P = p
Y:
	if base.F64_gt(base.F64_sub(t, P), float64(1)) != 0 {
		av = E
		aw = F
		K = t
		aL = O
		L = P
		goto O
	}
	aA = E
	G = F
	aO = t
	aP = O
N:
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aA
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = G
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d5
	Fn2471(m, a+3344, a+96, a+80)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eb
	Fn2471(m, a+3344, a+64, a+48)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aC
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ef
	*(*int64)(unsafe.Add(b, uint32(a))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aB
	Fn2401(m, l0, a+32, a+16, a)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto E
n:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = b2
	Fn3806(m, a+1184, a+832, 2856, 1718584)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(a)+1192))
	if a0 != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 1
	a1 = *(*int32)(unsafe.Add(b, _consts[1]))
	eh = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	a2 = *(*int32)(unsafe.Add(b, uint32(a1+base.I32_trunc_sat_f64_u(eh))))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(a2)
aa:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if b5 != 1 {
		goto u
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if b6 != 1 {
		goto u
	}
	ei = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	ej = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	if base.F64_ge(ei, ej) != 0 {
		goto e
	}
	goto o
D:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b0
	aX = Fn3800(m, a+864, a+848)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto e
	}
	goto n
Z:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b4
	Fn2465(m, a+1168, a+816)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto aa
u:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ca
	a4 = Fn3800(m, a+800, a+784)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 1 < uint32(a4) {
		goto o
	}
	goto e
K:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cA
	Fn2471(m, a+3344, a+720, a+704)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cC
	goto f
I:
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ao
	el = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	bc = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(el))))
	aE = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = aE
	aF = float64(-1)
	n = base.F64_add(aE, aF)
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = n
	if base.F64_gt(n, aF) == 0 {
		goto v
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto v
	}
	f = base.I32_trunc_sat_f64_u(n)
ab:
	if 2147483646 < uint32(f) {
		goto w
	}
	if base.F64_ne(n, base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	em = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	T = base.I32_trunc_sat_f64_u(em)
	v = d + T
	bd = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(bd) <= uint32(f) {
		goto b
	}
	be = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(be) <= uint32(f) {
		goto b
	}
	bf = *(*int32)(unsafe.Add(b, uint32(v)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bf+f<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto ac
	}
	A = 1
	H = base.F64_reinterpret_i64(i)
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = H
	goto f
v:
	if base.F64_gt(n, float64(0)) != 0 {
		goto ad
	}
	S = 0
ae:
	f = S
	goto ab
ad:
	S = -1
	goto ae
w:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cu
	Fn2471(m, a+3344, a+656, a+640)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cw
	goto f
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(T)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ap
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cp
	Fn2157(m, a+3344, a+624, f)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	eo = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	A = cq
	H = eo
	goto x
ac:
	if i&4398046511104 == 0 {
		goto af
	}
	U = a + 3344
	*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	en = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	z = co
	aG = en
ag:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		H = aG
		goto x
	}
	goto b
af:
	z = int64(uint64(i)>>43) & 255
	aG = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ag
q:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cK
	I = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	Fn3806(m, a+1136, a+576, 371064, 1718728)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cM
	Fn3806(m, a+1120, a+560, 2856, 1718800)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if e == 72 {
		goto ah
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cO
	Fn2465(m, a+1104, a+544)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if cP == 1 {
		V = a + 1104
		goto ai
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cR
	Fn1523(m, a+3344, a+528)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	V = a + 3344
ai:
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 1
	er = *(*float64)(unsafe.Add(b, uint32(V)))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_add(er, float64(-1))
	if e&-129 != 67 {
		goto aj
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cV
	Fn1679(m, a+3344, a+480, a+464)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cX
k:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = di
	Fn2469(m, a+3344, a+400, a+384, a+368, a+352)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+3296)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = dj
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = eu
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = as
	if q&4294967295 != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = 1
	by = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(I))))
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = base.F64_convert_i32_u(by)
al:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dr
	Fn2466(m, a+3328, a+320, a+304, a+288)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto H
p:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cI
	bj = Fn3800(m, a+608, a+592)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 < bj {
		goto L
	}
	goto q
aj:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c8
	Fn2471(m, a+3344, a+512, a+496)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = da
	goto k
ah:
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aq
	W = base.I32_trunc_sat_f64_u(I)
	r = d + W
	bq = *(*int32)(unsafe.Add(b, uint32(r)))
	aH = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = aH
	aI = float64(-1)
	o = base.F64_add(aH, aI)
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = o
	if base.F64_gt(o, aI) == 0 {
		goto y
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto y
	}
	g = base.I32_trunc_sat_f64_u(o)
am:
	if 2147483646 < uint32(g) {
		goto z
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto z
	}
	br = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(br) <= uint32(g) {
		goto c
	}
	bs = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(bs) <= uint32(g) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(b, uint32(r)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bt+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto an
	}
	C = 1
	J = base.F64_reinterpret_i64(j)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = J
	goto k
y:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ao
	}
	X = 0
ap:
	g = X
	goto am
ao:
	X = -1
	goto ap
z:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c4
	Fn2471(m, a+1072, a+448, a+432)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
c:
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(W)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ar
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cZ
	Fn2157(m, a+3344, a+416, g)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	et = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	C = c0
	J = et
	goto A
an:
	if j&4398046511104 == 0 {
		goto aq
	}
	Y = a + 3344
	*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	es = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	B = cY
	aJ = es
ar:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		J = aJ
		goto A
	}
	goto c
aq:
	B = int64(uint64(j)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ar
ak:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dl
	Fn2465(m, a+3344, a+336)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto al
M:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dt
	Fn2465(m, a+3344, a+272)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = at
	du = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = du
	if at == 1 {
		w = a + 1200
		goto r
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dw
	Fn1523(m, a+3344, a+256)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	w = a + 3344
	goto r
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aa = 0
		goto as
	}
	aM = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aM)), l)
	if base.F64_lt(N, float64(0)) != 0 {
		goto at
	}
	aN = N
au:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
as:
	ab = aa
	goto Q
at:
	aN = base.F64_add(N, aM)
	goto au
g:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ax
	goto h
R:
	if e&-129 != 67 {
		goto av
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dG
	Fn1679(m, a+3344, a+208, a+192)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dI
	goto i
T:
	ac = -1
	goto U
s:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dA
	Fn2471(m, a+3344, a+176, a+160)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dC
	goto i
V:
	if k&4398046511104 != 0 {
		ad = a + 3344
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
av:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dM
	Fn2471(m, a+3344, a+240, a+224)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dO
	goto i
j:
	E = 1
	F = aw
	t = p
	O = aL
	P = L
	goto Y
t:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d0
	bL = Fn3800(m, a+128, a+112)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL < 1 {
		goto X
	}
	goto j
	goto j
}
